package core

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

var (
	ErrUninstallCS2Running     = errors.New("close Counter-Strike 2 before uninstalling the upstream patch")
	ErrUninstallRequiresOnline = errors.New("switch to Online mode before uninstalling the upstream patch")
	ErrComponentHasDependents  = errors.New("component is required by another installed component")
	ErrUninstallIncomplete     = errors.New("upstream patch uninstall incomplete")
)

var componentUninstallStepHook func(stage, rel string) error

type UpstreamPatchUninstallInspection struct {
	ManifestOwned     bool     `json:"manifest_owned"`
	Tag               string   `json:"tag"`
	CS2Running        bool     `json:"cs2_running"`
	Online            bool     `json:"online"`
	Dependents        []string `json:"dependents"`
	LocalSkinsPresent bool     `json:"local_skins_present"`
	Eligible          bool     `json:"eligible"`
}

type UpstreamPatchUninstallRequest struct {
	CSGO     string
	StateDir string
}

type ComponentUninstallResult struct {
	Tag            string   `json:"tag,omitempty"`
	Removed        []string `json:"removed"`
	Restored       []string `json:"restored"`
	BackedUp       []string `json:"backed_up"`
	SkippedUnowned []string `json:"skipped_unowned"`
	Residuals      []string `json:"residuals"`
	BackupArchive  string   `json:"backup_archive,omitempty"`
	BackupDir      string   `json:"backup_dir,omitempty"`
	Incomplete     bool     `json:"incomplete"`
}

type UpstreamPatchUninstallResult = ComponentUninstallResult
type LocalSkinPluginUninstallResult = ComponentUninstallResult

func callUninstallHook(stage, rel string) error {
	if componentUninstallStepHook == nil {
		return nil
	}
	return componentUninstallStepHook(stage, rel)
}

type componentUninstallOptions struct {
	componentID   string
	gate          func(string, string) error
	incompleteErr error
	extraRemoved  func(string) []string
}

func gateUpstreamUninstall(csgo, stateDir string) error {
	if upstreamCS2Running() {
		return ErrUninstallCS2Running
	}
	if readMode(csgo, "", false).Current != "online" {
		return ErrUninstallRequiresOnline
	}
	dependents, err := upstreamDependents(stateDir)
	if err != nil {
		return err
	}
	if len(dependents) > 0 {
		return fmt.Errorf("%w: %s", ErrComponentHasDependents, strings.Join(dependents, ", "))
	}
	return nil
}

func upstreamDependents(stateDir string) ([]string, error) {
	manifests, err := ListComponentManifests(stateDir)
	if err != nil {
		return nil, err
	}
	dependents := make([]string, 0)
	for _, m := range manifests {
		if m.Component == UpstreamPatchComponentID || m.Component == LocalSkinPluginComponentID {
			continue
		}
		for _, dep := range m.Dependencies {
			if dep == UpstreamPatchComponentID {
				dependents = append(dependents, m.Component)
				break
			}
		}
	}
	return dependents, nil
}

func InspectUpstreamUninstall(csgo, stateDir string) UpstreamPatchUninstallInspection {
	inspection := UpstreamPatchUninstallInspection{}
	m, ok, err := LoadComponentManifest(stateDir, UpstreamPatchComponentID)
	if err != nil || !ok {
		return inspection
	}
	inspection.ManifestOwned = true
	inspection.Tag = m.Tag
	if inspection.Tag == "" {
		inspection.Tag = m.Version
	}
	inspection.CS2Running = upstreamCS2Running()
	if csgo != "" {
		inspection.Online = readMode(csgo, "", inspection.CS2Running).Current == "online"
	}
	dependents, depErr := upstreamDependents(stateDir)
	inspection.Dependents = dependents
	if _, ok, err := LoadComponentManifest(stateDir, LocalSkinPluginComponentID); err != nil {
		log.Printf("inspect local skin manifest for upstream uninstall: %v", err)
		inspection.LocalSkinsPresent = true
	} else if ok {
		inspection.LocalSkinsPresent = true
	}
	inspection.Eligible = inspection.ManifestOwned && !inspection.CS2Running && inspection.Online && depErr == nil && len(inspection.Dependents) == 0
	return inspection
}

func uninstallTargetPaths(m ComponentManifest) ([]string, error) {
	seen := map[string]bool{}
	rels := make([]string, 0, len(m.OwnedFiles)+len(m.GeneratedFiles)+len(m.Backups))
	add := func(rel string) error {
		if err := ValidateRelativePath(rel); err != nil {
			return fmt.Errorf("unsafe uninstall target %q: %w", rel, err)
		}
		key := strings.ToLower(rel)
		if !seen[key] {
			seen[key] = true
			rels = append(rels, rel)
		}
		return nil
	}
	for _, f := range m.OwnedFiles {
		if err := add(f.Path); err != nil {
			return nil, err
		}
	}
	for _, f := range m.GeneratedFiles {
		if err := add(f.Path); err != nil {
			return nil, err
		}
	}
	for _, b := range m.Backups {
		if err := add(b.Path); err != nil {
			return nil, err
		}
	}
	sort.Slice(rels, func(i, j int) bool {
		return strings.ToLower(rels[i]) < strings.ToLower(rels[j])
	})
	return rels, nil
}

func readVerifiedBackup(stateDir, component string, b ManifestBackup) ([]byte, error) {
	if err := ValidateRelativePath(b.Backup); err != nil {
		return nil, fmt.Errorf("unsafe backup path %q: %w", b.Backup, err)
	}
	backupAbs := filepath.Join(ComponentDir(stateDir, component), filepath.FromSlash(b.Backup))
	info, err := os.Lstat(backupAbs)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("component backup is not a regular file: %s", b.Backup)
	}
	data, err := os.ReadFile(backupAbs)
	if err != nil {
		return nil, err
	}
	if b.Size >= 0 && int64(len(data)) != b.Size {
		return nil, fmt.Errorf("component backup size mismatch: %s", b.Backup)
	}
	if b.SHA256 != "" {
		sum := sha256.Sum256(data)
		if hex.EncodeToString(sum[:]) != b.SHA256 {
			return nil, fmt.Errorf("component backup checksum mismatch: %s", b.Backup)
		}
	}
	return data, nil
}

func fileContentSum(data []byte) (int64, string) {
	sum := sha256.Sum256(data)
	return int64(len(data)), hex.EncodeToString(sum[:])
}

func writeUninstallFileBackup(files []preInstallFileBackupFile, tag string) (string, string, error) {
	if len(files) == 0 {
		return "", "", nil
	}
	sort.Slice(files, func(i, j int) bool { return files[i].path < files[j].path })
	dir, err := preInstallFileBackupDir()
	if err != nil {
		return "", "", fmt.Errorf("resolve uninstall file backup directory: %w", err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", "", fmt.Errorf("create uninstall file backup directory: %w", err)
	}
	now := time.Now().UTC()
	baseName := "uninstall-file-backup-" + now.Format(preInstallFileBackupTimestampFmt) + "-" + sanitizePreInstallFileBackupTag(tag) + ".zip"
	var archivePath string
	var out *os.File
	for suffix := 0; ; suffix++ {
		name := baseName
		if suffix > 0 {
			name = fmt.Sprintf("%s-%d.zip", strings.TrimSuffix(baseName, ".zip"), suffix)
		}
		candidate := filepath.Join(dir, name)
		f, err := os.OpenFile(candidate, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if errors.Is(err, os.ErrExist) {
			continue
		}
		if err != nil {
			return "", "", fmt.Errorf("create uninstall file backup archive: %w", err)
		}
		archivePath = candidate
		out = f
		break
	}
	if err := writePreInstallFileBackupArchive(out, now, files); err != nil {
		_ = out.Close()
		_ = os.Remove(archivePath)
		return "", "", err
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(archivePath)
		return "", "", fmt.Errorf("close uninstall file backup archive: %w", err)
	}
	return archivePath, dir, nil
}

func removeCreatedDirectories(csgo string, dirs []string, targetSet map[string]bool) (residuals, skipped []string, err error) {
	list := append([]string(nil), dirs...)
	sort.Slice(list, func(i, j int) bool {
		di := strings.Count(list[i], "/")
		dj := strings.Count(list[j], "/")
		if di != dj {
			return di > dj
		}
		return len(list[i]) > len(list[j])
	})
	residualSet := map[string]bool{}
	skippedSet := map[string]bool{}
	for _, rel := range list {
		abs := filepath.Join(csgo, filepath.FromSlash(rel))
		removeErr := os.Remove(abs)
		if removeErr == nil || errors.Is(removeErr, os.ErrNotExist) {
			continue
		}
		if !isDirectoryNotEmpty(removeErr) {
			return nil, nil, removeErr
		}
		walkErr := filepath.Walk(abs, func(p string, info os.FileInfo, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if p == abs {
				return nil
			}
			relative, err := filepath.Rel(csgo, p)
			if err != nil {
				return err
			}
			relSlash := filepath.ToSlash(relative)
			if info.IsDir() {
				return nil
			}
			if !targetSet[strings.ToLower(relSlash)] {
				residualSet[relSlash] = true
				skippedSet[relSlash] = true
			}
			return nil
		})
		if walkErr != nil {
			return nil, nil, walkErr
		}
	}
	for rel := range residualSet {
		residuals = append(residuals, rel)
	}
	sort.Strings(residuals)
	for rel := range skippedSet {
		skipped = append(skipped, rel)
	}
	sort.Strings(skipped)
	return residuals, skipped, nil
}

func collectSkippedUnowned(csgo string, rels []string, createdDirs []string, targetSet map[string]bool) ([]string, error) {
	dirSet := map[string]bool{}
	dirs := make([]string, 0)
	addDir := func(rel string) {
		if rel == "" || rel == "." || rel == "/" {
			return
		}
		if err := ValidateRelativePath(rel); err != nil {
			return
		}
		if !dirSet[rel] {
			dirSet[rel] = true
			dirs = append(dirs, rel)
		}
	}
	for _, rel := range rels {
		addDir(path.Dir(rel))
	}
	for _, rel := range createdDirs {
		addDir(rel)
	}
	sort.Strings(dirs)
	skippedSet := map[string]bool{}
	for _, relDir := range dirs {
		abs := filepath.Join(csgo, filepath.FromSlash(relDir))
		entries, err := os.ReadDir(abs)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			rel := path.Join(relDir, entry.Name())
			if targetSet[strings.ToLower(rel)] {
				continue
			}
			skippedSet[rel] = true
		}
	}
	skipped := make([]string, 0, len(skippedSet))
	for rel := range skippedSet {
		skipped = append(skipped, rel)
	}
	sort.Strings(skipped)
	return skipped, nil
}

func UninstallUpstreamPatchWithProgress(ctx context.Context, csgo, stateDir string, progress func(int64, int64)) (result UpstreamPatchUninstallResult, err error) {
	var saved savedPatchSettings
	saveSettings := false
	if strings.TrimSpace(csgo) != "" && strings.TrimSpace(stateDir) != "" {
		if _, ok, loadErr := LoadComponentManifest(stateDir, UpstreamPatchComponentID); loadErr != nil {
			return result, loadErr
		} else if ok {
			if err := gateUpstreamUninstall(csgo, stateDir); err != nil {
				return result, err
			}
			if err := RemoveLocalSkinPluginForUpstream(ctx, csgo, stateDir); err != nil {
				return result, err
			}
			captured, captureErr := capturePatchSettings(csgo, stateDir, "")
			if captureErr != nil {
				return result, captureErr
			}
			saved = captured
			saveSettings = true
		}
	}
	if saveSettings {
		if err := writeSavedPatchSettings(stateDir, saved); err != nil {
			return result, err
		}
	}
	result, err = uninstallComponentWithProgress(ctx, csgo, stateDir, componentUninstallOptions{
		componentID:   UpstreamPatchComponentID,
		gate:          gateUpstreamUninstall,
		incompleteErr: ErrUninstallIncomplete,
	}, progress)
	if err != nil {
		return result, err
	}
	return result, nil
}

func uninstallComponentWithProgress(ctx context.Context, csgo, stateDir string, opts componentUninstallOptions, progress func(int64, int64)) (result ComponentUninstallResult, err error) {
	if err := ctx.Err(); err != nil {
		return result, err
	}
	if strings.TrimSpace(csgo) == "" {
		return result, errors.New("CS2 directory not set")
	}
	if strings.TrimSpace(stateDir) == "" {
		return result, errors.New("state directory not set")
	}
	if _, ok, err := LoadComponentManifest(stateDir, opts.componentID); err != nil {
		return result, err
	} else if !ok {
		return result, nil
	}
	lock, err := acquireComponentLock(stateDir)
	if err != nil {
		return result, err
	}
	defer func() {
		if releaseErr := lock.release(); releaseErr != nil {
			err = errors.Join(err, releaseErr)
		}
	}()
	m, ok, err := LoadComponentManifest(stateDir, opts.componentID)
	if err != nil {
		return result, err
	}
	if !ok {
		return result, nil
	}
	result.Tag = m.Tag
	if result.Tag == "" {
		result.Tag = m.Version
	}
	if err := opts.gate(csgo, stateDir); err != nil {
		return result, err
	}
	rels, err := uninstallTargetPaths(m)
	if err != nil {
		return result, err
	}
	targetSet := map[string]bool{}
	residualTargets := make([]string, 0)
	for _, rel := range rels {
		key := strings.ToLower(rel)
		targetSet[key] = true
		parts := strings.Split(rel, "/")
		cur := csgo
		for i, seg := range parts {
			cur = filepath.Join(cur, seg)
			info, statErr := os.Lstat(cur)
			if errors.Is(statErr, os.ErrNotExist) {
				break
			}
			if statErr != nil {
				return result, statErr
			}
			if info.Mode()&os.ModeSymlink != 0 {
				return result, fmt.Errorf("unsafe uninstall target %q: refusing symlink: %s", rel, cur)
			}
			if i == len(parts)-1 {
				if !info.Mode().IsRegular() {
					residualTargets = append(residualTargets, rel)
				}
			} else if !info.IsDir() {
				return result, fmt.Errorf("unsafe uninstall target %q: parent is not a directory: %s", rel, cur)
			}
		}
	}
	if len(residualTargets) > 0 {
		sort.Strings(residualTargets)
		result.Incomplete = true
		result.Residuals = residualTargets
		return result, fmt.Errorf("%w: %s", opts.incompleteErr, strings.Join(residualTargets, ", "))
	}
	originalBackupByRel := map[string]ManifestBackup{}
	modifiedBackupByRel := map[string]ManifestBackup{}
	for _, b := range m.Backups {
		key := strings.ToLower(b.Path)
		if b.Kind == ManifestBackupKindModifiedOwned {
			modifiedBackupByRel[key] = b
		} else {
			originalBackupByRel[key] = b
		}
	}
	expectedHash := map[string]ManifestFile{}
	for _, f := range m.OwnedFiles {
		expectedHash[strings.ToLower(f.Path)] = f
	}
	for _, f := range m.GeneratedFiles {
		expectedHash[strings.ToLower(f.Path)] = f
	}
	compDir := ComponentDir(stateDir, opts.componentID)
	snapDir, err := os.MkdirTemp(compDir, ".uninstall-*")
	if err != nil {
		return result, err
	}
	snap, err := snapshotInto(csgo, rels, snapDir)
	if err != nil {
		return result, errors.Join(err, os.RemoveAll(snapDir))
	}
	createdExisted := map[string]bool{}
	for _, rel := range m.CreatedDirectories {
		abs := filepath.Join(csgo, filepath.FromSlash(rel))
		_, statErr := os.Lstat(abs)
		if statErr != nil && !errors.Is(statErr, os.ErrNotExist) {
			return result, errors.Join(statErr, snap.restore())
		}
		createdExisted[abs] = statErr == nil
	}
	var backupArchive string
	rollback := func(cause error) error {
		var errs []error
		if cause != nil {
			errs = append(errs, cause)
		}
		if restartErr := snap.restore(); restartErr != nil {
			errs = append(errs, restartErr)
		}
		for abs, existed := range createdExisted {
			if existed {
				if mkErr := os.MkdirAll(abs, 0o755); mkErr != nil {
					errs = append(errs, mkErr)
				}
			}
		}
		if backupArchive != "" {
			if rmErr := os.Remove(backupArchive); rmErr != nil && !errors.Is(rmErr, os.ErrNotExist) {
				errs = append(errs, rmErr)
			}
		}
		return errors.Join(errs...)
	}

	type uninstallAction struct {
		rel      string
		target   string
		exists   bool
		original *ManifestBackup
		modified *ManifestBackup
	}
	actions := make([]uninstallAction, 0, len(rels))
	modifiedByKey := map[string]preInstallFileBackupFile{}
	addModified := func(rel string, data []byte) {
		size, sum := fileContentSum(data)
		modifiedByKey[strings.ToLower(rel)] = preInstallFileBackupFile{path: rel, data: data, size: size, sha256: sum}
	}
	for _, rel := range rels {
		key := strings.ToLower(rel)
		target := filepath.Join(csgo, filepath.FromSlash(rel))
		info, statErr := os.Lstat(target)
		exists := false
		if statErr == nil {
			if !info.Mode().IsRegular() {
				return result, rollback(fmt.Errorf("uninstall target is not a regular file: %s", rel))
			}
			exists = true
		} else if !errors.Is(statErr, os.ErrNotExist) {
			return result, rollback(statErr)
		}
		action := uninstallAction{rel: rel, target: target, exists: exists}
		if b, has := originalBackupByRel[key]; has {
			backup := b
			action.original = &backup
		}
		if b, has := modifiedBackupByRel[key]; has {
			backup := b
			action.modified = &backup
		}
		if key != "gameinfo.gi" {
			var currentData []byte
			var currentSize int64
			var currentSum string
			if exists {
				data, readErr := os.ReadFile(target)
				if readErr != nil {
					return result, rollback(readErr)
				}
				currentData = data
				currentSize, currentSum = fileContentSum(data)
			}
			if action.modified != nil {
				backupData, backupErr := readVerifiedBackup(stateDir, opts.componentID, *action.modified)
				if backupErr != nil {
					return result, rollback(backupErr)
				}
				bSize, bSum := fileContentSum(backupData)
				useCurrent := false
				if exists {
					if expected, hasExpected := expectedHash[key]; hasExpected {
						useCurrent = expected.Size != currentSize || expected.SHA256 != currentSum
					} else {
						useCurrent = currentSize != bSize || currentSum != bSum
					}
				}
				if useCurrent {
					addModified(rel, currentData)
				} else {
					addModified(rel, backupData)
				}
			}
			if exists && action.original != nil {
				backupData, backupErr := readVerifiedBackup(stateDir, opts.componentID, *action.original)
				if backupErr != nil {
					return result, rollback(backupErr)
				}
				bSize, bSum := fileContentSum(backupData)
				if currentSize != bSize || currentSum != bSum {
					modified := true
					if expected, hasExpected := expectedHash[key]; hasExpected {
						modified = expected.Size != currentSize || expected.SHA256 != currentSum
					}
					if modified && action.modified == nil {
						addModified(rel, currentData)
					}
				}
			} else if exists && action.original == nil && action.modified == nil {
				if expected, hasExpected := expectedHash[key]; !hasExpected || expected.Size != currentSize || expected.SHA256 != currentSum {
					addModified(rel, currentData)
				}
			}
		}
		actions = append(actions, action)
	}
	if gameInfoModified, hasModified := modifiedBackupByRel[strings.ToLower("gameinfo.gi")]; hasModified {
		target := filepath.Join(csgo, "gameinfo.gi")
		data, readErr := os.ReadFile(target)
		backupData, backupErr := readVerifiedBackup(stateDir, opts.componentID, gameInfoModified)
		if backupErr != nil {
			return result, rollback(backupErr)
		}
		if readErr == nil {
			size, sum := fileContentSum(data)
			if expected, hasExpected := expectedHash[strings.ToLower("gameinfo.gi")]; hasExpected && (expected.Size != size || expected.SHA256 != sum) {
				addModified("gameinfo.gi", data)
			} else {
				addModified("gameinfo.gi", backupData)
			}
		} else if errors.Is(readErr, os.ErrNotExist) {
			addModified("gameinfo.gi", backupData)
		} else {
			return result, rollback(readErr)
		}
	}
	if gameInfoBackup, hasGameInfoBackup := originalBackupByRel[strings.ToLower("gameinfo.gi")]; hasGameInfoBackup {
		target := filepath.Join(csgo, "gameinfo.gi")
		data, readErr := os.ReadFile(target)
		if readErr == nil {
			size, sum := fileContentSum(data)
			backupData, backupErr := readVerifiedBackup(stateDir, opts.componentID, gameInfoBackup)
			if backupErr != nil {
				return result, rollback(backupErr)
			}
			bSize, bSum := fileContentSum(backupData)
			if size != bSize || sum != bSum {
				modified := true
				if expected, hasExpected := expectedHash[strings.ToLower("gameinfo.gi")]; hasExpected {
					modified = expected.Size != size || expected.SHA256 != sum
				}
				if modified && modifiedBackupByRel[strings.ToLower("gameinfo.gi")].Kind == "" {
					addModified("gameinfo.gi", data)
				}
			}
		} else if !errors.Is(readErr, os.ErrNotExist) {
			return result, rollback(readErr)
		}
	}
	modifiedFiles := make([]preInstallFileBackupFile, 0, len(modifiedByKey))
	for _, f := range modifiedByKey {
		modifiedFiles = append(modifiedFiles, f)
	}
	sort.Slice(modifiedFiles, func(i, j int) bool { return modifiedFiles[i].path < modifiedFiles[j].path })
	if len(modifiedFiles) > 0 {
		archive, dir, backupErr := writeUninstallFileBackup(modifiedFiles, m.Tag)
		if backupErr != nil {
			return result, rollback(backupErr)
		}
		backupArchive = archive
		result.BackupArchive = archive
		result.BackupDir = dir
		for _, f := range modifiedFiles {
			result.BackedUp = append(result.BackedUp, f.path)
		}
		if hookErr := callUninstallHook("backed-up", archive); hookErr != nil {
			return result, rollback(hookErr)
		}
	}

	total := int64(len(actions) + 1)
	done := int64(0)
	reportProgress := func() {
		done++
		if progress != nil {
			progress(done, total)
		}
	}
	restoredBackupRel := map[string]bool{}
	for _, action := range actions {
		key := strings.ToLower(action.rel)
		if key == "gameinfo.gi" {
			if action.original != nil {
				backupData, backupErr := readVerifiedBackup(stateDir, opts.componentID, *action.original)
				if backupErr != nil {
					return result, rollback(backupErr)
				}
				restored := string(backupData)
				if detectMode(backupData, csgo) != "online" {
					restored = stripBotLines(restored)
				}
				if detectMode([]byte(restored), csgo) != "online" {
					return result, rollback(errors.New("gameinfo.gi backup is not valid Online mode"))
				}
				if writeErr := WriteFileAtomic(action.target, []byte(restored), 0o644); writeErr != nil {
					return result, rollback(writeErr)
				}
				if hookErr := callUninstallHook("restored", action.rel); hookErr != nil {
					return result, rollback(hookErr)
				}
				restoredBackupRel[key] = true
				result.Restored = append(result.Restored, action.rel)
			} else if action.exists {
				data, readErr := os.ReadFile(action.target)
				if readErr != nil {
					return result, rollback(readErr)
				}
				if detectMode(data, csgo) != "online" {
					return result, rollback(errors.New("gameinfo.gi is not valid Online mode"))
				}
			}
			reportProgress()
			continue
		}
		if action.original != nil {
			backupData, backupErr := readVerifiedBackup(stateDir, opts.componentID, *action.original)
			if backupErr != nil {
				return result, rollback(backupErr)
			}
			if writeErr := WriteFileAtomic(action.target, backupData, 0o644); writeErr != nil {
				return result, rollback(writeErr)
			}
			if hookErr := callUninstallHook("restored", action.rel); hookErr != nil {
				return result, rollback(hookErr)
			}
			restoredBackupRel[key] = true
			result.Restored = append(result.Restored, action.rel)
			reportProgress()
			continue
		}
		if action.exists {
			if rmErr := os.Remove(action.target); rmErr != nil && !errors.Is(rmErr, os.ErrNotExist) {
				return result, rollback(rmErr)
			}
			if hookErr := callUninstallHook("removed", action.rel); hookErr != nil {
				return result, rollback(hookErr)
			}
			result.Removed = append(result.Removed, action.rel)
		}
		reportProgress()
	}

	residuals, residualSkipped, dirErr := removeCreatedDirectories(csgo, m.CreatedDirectories, targetSet)
	if dirErr != nil {
		return result, rollback(dirErr)
	}
	for _, rel := range rels {
		if strings.EqualFold(rel, "gameinfo.gi") {
			continue
		}
		if restoredBackupRel[strings.ToLower(rel)] {
			continue
		}
		if _, statErr := os.Lstat(filepath.Join(csgo, filepath.FromSlash(rel))); statErr == nil {
			residuals = append(residuals, rel)
		}
	}
	residualSet := map[string]bool{}
	for _, rel := range residuals {
		residualSet[rel] = true
	}
	residuals = residuals[:0]
	for rel := range residualSet {
		residuals = append(residuals, rel)
	}
	sort.Strings(residuals)
	skippedUnowned, skipErr := collectSkippedUnowned(csgo, rels, m.CreatedDirectories, targetSet)
	if skipErr != nil {
		return result, rollback(skipErr)
	}
	skippedSet := map[string]bool{}
	for _, rel := range append(skippedUnowned, residualSkipped...) {
		skippedSet[rel] = true
	}
	result.SkippedUnowned = make([]string, 0, len(skippedSet))
	for rel := range skippedSet {
		result.SkippedUnowned = append(result.SkippedUnowned, rel)
	}
	sort.Strings(result.SkippedUnowned)
	result.Residuals = residuals
	sort.Strings(result.Removed)
	sort.Strings(result.Restored)
	sort.Strings(result.BackedUp)
	if len(residuals) > 0 {
		result.Incomplete = true
		incomplete := fmt.Errorf("%w: %s", opts.incompleteErr, strings.Join(residuals, ", "))
		return result, errors.Join(incomplete, os.RemoveAll(snapDir))
	}
	if hookErr := callUninstallHook("removed", uninstallManifestHookRel); hookErr != nil {
		return result, rollback(hookErr)
	}
	var extraRemoved []string
	if opts.extraRemoved != nil {
		extraRemoved = opts.extraRemoved(stateDir)
	}
	if err := os.RemoveAll(compDir); err != nil {
		return result, rollback(err)
	}
	for _, rel := range extraRemoved {
		result.Removed = append(result.Removed, rel)
	}
	sort.Strings(result.Removed)
	if err := os.RemoveAll(snapDir); err != nil && !errors.Is(err, os.ErrNotExist) {
		return result, err
	}
	done = total
	if progress != nil {
		progress(done, total)
	}
	return result, nil
}

const uninstallManifestHookRel = "manifest.json"
