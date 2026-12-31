package core

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

var (
	ErrLegacyLocalSkinRequiresConfirmation = errors.New("legacy skin inventory migration requires explicit confirmation")
	ErrLegacyLocalSkinNotDetected          = errors.New("legacy skin inventory not detected")
	ErrLegacyLocalSkinParse                = errors.New("legacy skin inventory parse")
	ErrLegacyLocalSkinInvalid              = errors.New("legacy skin inventory invalid")
	ErrLegacyLocalSkinRead                 = errors.New("legacy skin inventory read")
	ErrLegacyLocalSkinBackup               = errors.New("legacy skin inventory backup")
	ErrLegacyLocalSkinRemove               = errors.New("legacy skin inventory remove")
	ErrLegacyLocalSkinPath                 = errors.New("legacy skin inventory path")
	ErrLegacyLocalSkinInventories          = errors.New("legacy relative Local skin inventories present")
)

type LocalSkinLegacyInspection struct {
	Detected bool     `json:"detected"`
	Files    []string `json:"files"`
}

type LocalSkinLegacyMigrationRequest struct {
	CSGO     string
	StateDir string
	Confirm  bool
}

type LocalSkinLegacyMigrationResult struct {
	BackedUp  []string `json:"backed_up,omitempty"`
	Imported  []string `json:"imported,omitempty"`
	Removed   []string `json:"removed,omitempty"`
	StorePath string   `json:"store_path,omitempty"`
}

var legacyLocalSkinInventoryRelPaths = []string{
	"addons/counterstrikesharp/configs/plugins/InventorySimulator/" + LocalSkinRuntimeInventoryName,
	LocalSkinRuntimeInventoryName,
}

func inspectLegacyLocalSkinInventories(csgo, stateDir string) LocalSkinLegacyInspection {
	inspection := LocalSkinLegacyInspection{Files: []string{}}
	if csgo == "" {
		return inspection
	}
	owned := map[string]bool{}
	var manifest ComponentManifest
	hiddenStore := false
	if stateDir != "" {
		loaded, found, err := LoadComponentManifest(stateDir, LocalSkinPluginComponentID)
		if err == nil && found && localSkinManifestUsesHiddenStore(loaded) {
			manifest = loaded
			hiddenStore = true
			for _, files := range [][]ManifestFile{manifest.OwnedFiles, manifest.GeneratedFiles} {
				for _, f := range files {
					owned[strings.ToLower(filepath.ToSlash(f.Path))] = true
				}
			}
		}
	}
	isOwned := func(rel string) bool {
		if !hiddenStore {
			return false
		}
		candidate := filepath.ToSlash(rel)
		if owned[strings.ToLower(candidate)] {
			return true
		}
		for _, spec := range localSkinLinkSpecs() {
			var mapped string
			if spec.Dir {
				prefix := spec.LinkRel + "/"
				if !strings.HasPrefix(candidate, prefix) {
					continue
				}
				mapped = spec.TargetRel + strings.TrimPrefix(candidate, spec.LinkRel)
			} else {
				if !strings.EqualFold(candidate, spec.LinkRel) {
					continue
				}
				mapped = spec.TargetRel
			}
			if owned[strings.ToLower(mapped)] &&
				localSkinPathLinked(filepath.Join(csgo, filepath.FromSlash(spec.LinkRel)), filepath.Join(csgo, filepath.FromSlash(spec.TargetRel))) {
				return true
			}
		}
		return false
	}
	for _, rel := range legacyLocalSkinInventoryRelPaths {
		if isOwned(rel) {
			continue
		}
		info, err := os.Lstat(filepath.Join(csgo, filepath.FromSlash(rel)))
		if err == nil && info.Mode().IsRegular() {
			inspection.Files = append(inspection.Files, rel)
		}
	}
	inspection.Detected = len(inspection.Files) > 0
	return inspection
}

func MigrateLegacyLocalSkinsContext(ctx context.Context, request LocalSkinLegacyMigrationRequest, progress func(int64, int64)) (LocalSkinLegacyMigrationResult, error) {
	return migrateLegacyLocalSkinsContext(ctx, request, progress, os.Remove)
}

func migrateLegacyLocalSkinsContext(ctx context.Context, request LocalSkinLegacyMigrationRequest, progress func(int64, int64), remove func(string) error) (result LocalSkinLegacyMigrationResult, err error) {
	if err := ctx.Err(); err != nil {
		return result, err
	}
	csgo := request.CSGO
	stateDir := request.StateDir
	if csgo == "" {
		return result, errors.New("CS2 directory not set")
	}
	if stateDir == "" {
		return result, errors.New("state directory not set")
	}
	if !request.Confirm {
		return result, ErrLegacyLocalSkinRequiresConfirmation
	}
	lock, err := acquireComponentLock(stateDir)
	if err != nil {
		return result, err
	}
	lockHeld := true
	defer func() {
		if lockHeld {
			if releaseErr := lock.release(); releaseErr != nil {
				err = errors.Join(err, releaseErr)
			}
		}
	}()

	inspection := inspectLegacyLocalSkinInventories(csgo, stateDir)
	if !inspection.Detected {
		return result, ErrLegacyLocalSkinNotDetected
	}
	paths := make([]string, 0, len(inspection.Files))
	for _, rel := range inspection.Files {
		path := filepath.Join(csgo, filepath.FromSlash(rel))
		info, statErr := os.Lstat(path)
		if statErr != nil {
			return result, fmt.Errorf("%w: %w", ErrLegacyLocalSkinRead, statErr)
		}
		if !info.Mode().IsRegular() {
			return result, fmt.Errorf("%w: not a regular file: %s", ErrLegacyLocalSkinPath, rel)
		}
		paths = append(paths, path)
	}

	const totalSteps = int64(3)
	reportMigrationProgress(progress, 1, totalSteps)
	for _, path := range paths {
		if err := BackupOnce(path); err != nil {
			return result, fmt.Errorf("%w: %w", ErrLegacyLocalSkinBackup, err)
		}
		backup, err := backupPath(path)
		if err != nil {
			return result, fmt.Errorf("%w: %w", ErrLegacyLocalSkinBackup, err)
		}
		result.BackedUp = append(result.BackedUp, backup)
	}

	store, err := LoadSkinStore(stateDir)
	if err != nil {
		return result, err
	}
	imported := map[string]bool{}
	for i := len(paths) - 1; i >= 0; i-- {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		data, readErr := os.ReadFile(paths[i])
		if readErr != nil {
			return result, fmt.Errorf("%w: %w", ErrLegacyLocalSkinRead, readErr)
		}
		var ids []string
		store, ids, err = mergeSkinRecordImport(store, data)
		if err != nil {
			return result, err
		}
		for _, id := range ids {
			imported[id] = true
		}
	}
	result.Imported = make([]string, 0, len(imported))
	for id := range imported {
		result.Imported = append(result.Imported, id)
	}
	sort.Strings(result.Imported)
	reportMigrationProgress(progress, 2, totalSteps)
	result.StorePath = SkinStorePath(stateDir)
	if info, statErr := os.Stat(result.StorePath); statErr == nil && !info.IsDir() {
		if backupErr := BackupOnce(result.StorePath); backupErr != nil {
			return result, fmt.Errorf("%w: %w", ErrLegacyLocalSkinBackup, backupErr)
		}
		backup, backupErr := backupPath(result.StorePath)
		if backupErr != nil {
			return result, fmt.Errorf("%w: %w", ErrLegacyLocalSkinBackup, backupErr)
		}
		result.BackedUp = append(result.BackedUp, backup)
	} else if statErr != nil && !errors.Is(statErr, os.ErrNotExist) {
		return result, fmt.Errorf("%w: %w", ErrLegacyLocalSkinRead, statErr)
	}
	if _, err := SaveSkinStoreForGame(csgo, stateDir, store); err != nil {
		return result, err
	}
	for i, path := range paths {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		if err := remove(path); err != nil {
			return result, fmt.Errorf("%w: %w", ErrLegacyLocalSkinRemove, err)
		}
		result.Removed = append(result.Removed, inspection.Files[i])
	}
	reportMigrationProgress(progress, totalSteps, totalSteps)
	return result, nil
}

func reportMigrationProgress(progress func(int64, int64), done, total int64) {
	if progress != nil {
		progress(done, total)
	}
}
