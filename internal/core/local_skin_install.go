package core

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

const (
	LocalSkinPluginInventoryRelPath = "addons/counterstrikesharp/configs/plugins/InventorySimulator/inventories.json"
	LocalSkinRuntimeInventoryName   = "inventories.json"
)

var (
	ErrLocalSkinCS2Running     = errors.New("close Counter-Strike 2 before installing the local skin plugin")
	ErrLocalSkinPluginBlocked  = errors.New("local skin plugin is blocked")
	ErrLocalSkinPluginChecksum = errors.New("local skin plugin payload checksum mismatch")
)

var localSkinInstallStepHook func(stage, rel string) error

func callLocalSkinInstallHook(stage, rel string) error {
	if localSkinInstallStepHook == nil {
		return nil
	}
	return localSkinInstallStepHook(stage, rel)
}

type LocalSkinPluginEnableRequest struct {
	CSGO     string
	StateDir string
}

type LocalSkinPluginInstallRequest = LocalSkinPluginEnableRequest

type LocalSkinPluginInstallResult struct {
	Component            string   `json:"component"`
	Version              string   `json:"version"`
	Installed            bool     `json:"installed"`
	Enabled              bool     `json:"enabled"`
	ManifestPath         string   `json:"manifest_path,omitempty"`
	RuntimeInventoryPath string   `json:"runtime_inventory_path,omitempty"`
	InstalledFiles       []string `json:"installed_files,omitempty"`
	CreatedDirectories   []string `json:"created_directories,omitempty"`
}

func LocalSkinRuntimeInventoryBytes(store SkinRecordStore) ([]byte, error) {
	projection, err := ProjectSkinInventory(store)
	if errors.Is(err, ErrNoActiveSkinRecord) {
		return []byte("{}\n"), nil
	}
	if err != nil {
		return nil, err
	}
	return append([]byte(nil), projection.JSON...), nil
}

func manifestOwnsGeneratedFile(manifest ComponentManifest, rel string) bool {
	for _, f := range manifest.GeneratedFiles {
		if strings.EqualFold(filepath.ToSlash(f.Path), rel) {
			return true
		}
	}
	return false
}

func syncLocalSkinPluginInventory(csgo, stateDir string, store SkinRecordStore) error {
	if strings.TrimSpace(csgo) == "" || stateDir == "" {
		return nil
	}
	manifest, found, err := LoadComponentManifest(stateDir, LocalSkinPluginComponentID)
	if err != nil {
		return err
	}
	inventoryRel := localSkinStoreRel(LocalSkinPluginInventoryRelPath)
	if !found || !manifestOwnsGeneratedFile(manifest, inventoryRel) {
		return nil
	}
	data, err := LocalSkinRuntimeInventoryBytes(store)
	if err != nil {
		return err
	}
	target := LocalSkinPluginInventoryPath(csgo)
	if err := WriteFileAtomic(target, data, 0o644); err != nil {
		return err
	}
	size, sum, err := fileChecksum(target)
	if err != nil {
		return err
	}
	for i := range manifest.GeneratedFiles {
		if strings.EqualFold(filepath.ToSlash(manifest.GeneratedFiles[i].Path), inventoryRel) {
			manifest.GeneratedFiles[i].Size = size
			manifest.GeneratedFiles[i].SHA256 = sum
		}
	}
	if err := ValidateComponentManifest(manifest); err != nil {
		return err
	}
	return SaveComponentManifest(stateDir, manifest)
}

func regenerateLocalSkinRuntimeInventory(csgo, stateDir string) error {
	if csgo == "" || stateDir == "" {
		return nil
	}
	_, found, err := LoadComponentManifest(stateDir, LocalSkinPluginComponentID)
	if err != nil {
		return err
	}
	if !found {
		return nil
	}
	store, err := LoadSkinStore(stateDir)
	if err != nil {
		return err
	}
	return syncLocalSkinPluginInventory(csgo, stateDir, store)
}

type localSkinBundleFile struct {
	Rel    string
	Data   []byte
	Size   int64
	SHA256 string
}

func readLocalSkinBundle(archive []byte) ([]localSkinBundleFile, error) {
	zr, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return nil, fmt.Errorf("local skin plugin archive open: %w", err)
	}
	seen := map[string]bool{}
	files := make([]localSkinBundleFile, 0, len(zr.File))
	for _, zf := range zr.File {
		if zf.Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("local skin plugin archive contains symlink %q", zf.Name)
		}
		name, err := normalizeZipName(zf.Name)
		if err != nil {
			return nil, err
		}
		if zf.FileInfo().IsDir() {
			continue
		}
		if !zf.Mode().IsRegular() {
			return nil, fmt.Errorf("local skin plugin archive contains non-regular file %q", zf.Name)
		}
		if err := ValidateRelativePath(name); err != nil {
			return nil, fmt.Errorf("unsafe local skin plugin path %q: %w", name, err)
		}
		if !strings.HasPrefix(name, "addons/counterstrikesharp/plugins/InventorySimulator/") &&
			name != "addons/counterstrikesharp/gamedata/inventory-simulator.json" {
			return nil, fmt.Errorf("local skin plugin archive contains unowned file %q", name)
		}
		key := strings.ToLower(name)
		if seen[key] {
			return nil, fmt.Errorf("local skin plugin archive duplicate entry %q", name)
		}
		seen[key] = true
		rc, err := zf.Open()
		if err != nil {
			return nil, fmt.Errorf("local skin plugin archive entry open %s: %w", name, err)
		}
		data, err := io.ReadAll(rc)
		closeErr := rc.Close()
		if err != nil {
			return nil, fmt.Errorf("local skin plugin archive entry read %s: %w", name, err)
		}
		if closeErr != nil {
			return nil, fmt.Errorf("local skin plugin archive entry close %s: %w", name, closeErr)
		}
		if int64(len(data)) != int64(zf.UncompressedSize64) {
			return nil, fmt.Errorf("local skin plugin archive entry size mismatch %s", name)
		}
		sum := sha256.Sum256(data)
		files = append(files, localSkinBundleFile{
			Rel:    name,
			Data:   data,
			Size:   int64(len(data)),
			SHA256: hex.EncodeToString(sum[:]),
		})
	}
	if len(files) == 0 {
		return nil, errors.New("local skin plugin archive is empty")
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Rel < files[j].Rel })
	return files, nil
}

func preflightLocalSkinPluginInstall(csgo, stateDir string, archive []byte) ([]localSkinBundleFile, error) {
	if strings.TrimSpace(csgo) == "" {
		return nil, errors.New("CS2 directory not set")
	}
	if strings.TrimSpace(stateDir) == "" {
		return nil, errors.New("state directory not set")
	}
	if upstreamCS2Running() {
		return nil, ErrLocalSkinCS2Running
	}
	if legacy := inspectLegacyLocalSkinInventories(csgo, stateDir); legacy.Detected {
		return nil, fmt.Errorf("%w: %w (%s): legacy inventories.json files exist; migrate or remove the legacy files before enabling Local skins.", ErrLocalSkinPluginBlocked, ErrLegacyLocalSkinInventories, strings.Join(legacy.Files, ", "))
	}
	payload := InspectLocalSkinPluginPayload(archive)
	if payload.ChecksumStatus != LocalSkinPluginChecksumVerified {
		return nil, ErrLocalSkinPluginChecksum
	}
	compatibility := InspectLocalSkinCompatibility(csgo, stateDir)
	blocking := make([]string, 0, len(compatibility.BlockingReasons))
	priorManifest, priorFound, priorErr := LoadComponentManifest(stateDir, LocalSkinPluginComponentID)
	if priorFound && priorErr == nil && !localSkinManifestUsesHiddenStore(priorManifest) {
		return nil, fmt.Errorf("%w: legacy addons plugin layout; turn Local skins off then on again", ErrLocalSkinPluginBlocked)
	}
	for _, reason := range compatibility.BlockingReasons {
		if reason.Code == LocalSkinCompatibilityReasonPluginStateInvalid && priorFound && priorErr == nil {
			continue
		}
		if strings.TrimSpace(reason.Message) != "" {
			blocking = append(blocking, reason.Message)
			continue
		}
		blocking = append(blocking, reason.Code)
	}
	if !compatibility.Compatible && len(blocking) > 0 {
		return nil, fmt.Errorf("%w: %s", ErrLocalSkinPluginBlocked, strings.Join(blocking, "; "))
	}
	if !compatibility.Compatible && len(compatibility.BlockingReasons) == 0 {
		return nil, fmt.Errorf("%w: local skin compatibility checks failed", ErrLocalSkinPluginBlocked)
	}
	files, err := readLocalSkinBundle(archive)
	if err != nil {
		return nil, err
	}
	return files, nil
}

func buildLocalSkinManifest(csgo string, files []localSkinBundleFile, generatedRel string, tx *componentTransaction, createdDirs map[string]bool) (ComponentManifest, error) {
	owned := make([]ManifestFile, 0, len(files))
	for _, f := range files {
		storedRel := localSkinStoreRel(f.Rel)
		if err := checkInstallTarget(csgo, storedRel); err != nil {
			return ComponentManifest{}, err
		}
		target := filepath.Join(csgo, filepath.FromSlash(storedRel))
		size, sum, err := fileChecksum(target)
		if err != nil {
			return ComponentManifest{}, fmt.Errorf("installed file verification failed for local skin plugin %s: %v", storedRel, err)
		}
		if size != f.Size || sum != f.SHA256 {
			return ComponentManifest{}, fmt.Errorf("installed file verification failed for local skin plugin %s", storedRel)
		}
		owned = append(owned, ManifestFile{Path: storedRel, Size: size, SHA256: sum})
	}
	generated := []ManifestFile{}
	if err := checkInstallTarget(csgo, generatedRel); err != nil {
		return ComponentManifest{}, err
	}
	generatedTarget := filepath.Join(csgo, filepath.FromSlash(generatedRel))
	generatedSize, generatedSum, err := fileChecksum(generatedTarget)
	if err != nil {
		return ComponentManifest{}, fmt.Errorf("generated file verification failed for local skin plugin inventory: %v", err)
	}
	generated = append(generated, ManifestFile{Path: generatedRel, Size: generatedSize, SHA256: generatedSum})
	createdSet := map[string]bool{}
	for abs := range createdDirs {
		info, err := os.Lstat(abs)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return ComponentManifest{}, err
		}
		if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
			continue
		}
		rel, err := filepath.Rel(csgo, abs)
		if err != nil {
			return ComponentManifest{}, err
		}
		rel = filepath.ToSlash(rel)
		if err := ValidateRelativePath(rel); err != nil {
			return ComponentManifest{}, err
		}
		createdSet[rel] = true
	}
	for _, rel := range tx.prior.CreatedDirectories {
		info, err := os.Lstat(filepath.Join(csgo, filepath.FromSlash(rel)))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return ComponentManifest{}, err
		}
		if info.IsDir() && info.Mode()&os.ModeSymlink == 0 {
			createdSet[rel] = true
		}
	}
	created := make([]string, 0, len(createdSet))
	for rel := range createdSet {
		created = append(created, rel)
	}
	sort.Strings(created)
	platform := DetectCS2Platform(csgo)
	manifest := ComponentManifest{
		SchemaVersion:      ComponentManifestVersion,
		Component:          LocalSkinPluginComponentID,
		Platform:           platform,
		Version:            LocalSkinPluginVersion,
		Tag:                LocalSkinPluginVersion,
		PayloadSHA256:      LocalSkinPluginArchiveSHA256,
		OwnedFiles:         owned,
		GeneratedFiles:     generated,
		CreatedDirectories: created,
		Backups:            append([]ManifestBackup(nil), tx.backups...),
		Dependencies:       []string{UpstreamPatchComponentID},
		Enabled:            false,
		LegacyAdopted:      tx.hasPrior && tx.prior.LegacyAdopted,
	}
	if err := ValidateComponentManifest(manifest); err != nil {
		return ComponentManifest{}, err
	}
	return manifest, nil
}

func InstallLocalSkinPluginWithProgress(ctx context.Context, csgo, stateDir string, progress func(int64, int64)) (LocalSkinPluginInstallResult, error) {
	if strings.TrimSpace(stateDir) != "" {
		abs, err := filepath.Abs(stateDir)
		if err != nil {
			return LocalSkinPluginInstallResult{}, fmt.Errorf("local skin state directory: %w", err)
		}
		stateDir = abs
	}
	return installLocalSkinPluginArchive(ctx, csgo, stateDir, bundledLocalSkinPluginArchive(), progress)
}

func installLocalSkinPluginArchive(ctx context.Context, csgo, stateDir string, archive []byte, progress func(int64, int64)) (LocalSkinPluginInstallResult, error) {
	result := LocalSkinPluginInstallResult{
		Component: LocalSkinPluginComponentID,
		Version:   LocalSkinPluginVersion,
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return result, err
	}
	files, err := preflightLocalSkinPluginInstall(csgo, stateDir, archive)
	if err != nil {
		return result, err
	}
	if err := ctx.Err(); err != nil {
		return result, err
	}
	if err := UnlinkLocalSkinPlugin(csgo, stateDir); err != nil {
		if errors.Is(err, ErrLocalSkinLinkCS2Running) {
			return result, ErrLocalSkinCS2Running
		}
		return result, err
	}
	lock, err := acquireComponentLock(stateDir)
	if err != nil {
		return result, err
	}
	defer lock.release()
	prior, hasPrior, err := LoadComponentManifest(stateDir, LocalSkinPluginComponentID)
	if err != nil {
		return result, err
	}
	if hasPrior && localSkinManifestUsesHiddenStore(prior) && !localSkinManifestOutdated(prior) && len(prior.OwnedFiles) > 0 {
		verified := true
		for _, f := range append(append([]ManifestFile{}, prior.OwnedFiles...), prior.GeneratedFiles...) {
			size, sum, err := fileChecksum(filepath.Join(csgo, filepath.FromSlash(f.Path)))
			if err != nil || size != f.Size || sum != f.SHA256 {
				verified = false
				break
			}
		}
		if verified {
			if err := hideLocalSkinStorePath(csgo); err != nil {
				return result, err
			}
			if err := regenerateLocalSkinRuntimeInventory(csgo, stateDir); err != nil {
				return result, err
			}
			result.Installed = true
			result.ManifestPath = ComponentManifestPath(stateDir, LocalSkinPluginComponentID)
			result.RuntimeInventoryPath = LocalSkinPluginInventoryPath(csgo)
			return result, nil
		}
	}
	store, err := LoadSkinStore(stateDir)
	if err != nil {
		return result, err
	}
	inventoryData, err := LocalSkinRuntimeInventoryBytes(store)
	if err != nil {
		return result, err
	}
	if ctx.Err() != nil {
		return result, ctx.Err()
	}
	targets := make([]string, 0, len(files)+1)
	for _, f := range files {
		targets = append(targets, localSkinStoreRel(f.Rel))
	}
	inventoryRel := localSkinStoreRel(LocalSkinPluginInventoryRelPath)
	targets = append(targets, inventoryRel)
	sort.Strings(targets)
	if err := CheckComponentTargetOwnership(stateDir, LocalSkinPluginComponentID, targets); err != nil {
		return result, err
	}
	for _, rel := range targets {
		if err := checkInstallTarget(csgo, rel); err != nil {
			return result, err
		}
	}
	plannedDirs, err := plannedInstallDirs(csgo, targets)
	if err != nil {
		return result, err
	}
	createdDirs := map[string]bool{}
	for dir := range plannedDirs {
		createdDirs[dir] = true
	}
	tx, err := beginComponentTransaction(stateDir, LocalSkinPluginComponentID, csgo, targets, prior, hasPrior)
	if err != nil {
		return result, errors.Join(err, removeTrackedDirs(createdDirs))
	}
	rollback := func(cause error) error {
		return tx.rollback(cause, createdDirs)
	}
	total := int64(len(inventoryData))
	for _, f := range files {
		total += f.Size
	}
	var done int64
	for _, f := range files {
		if err := ctx.Err(); err != nil {
			return result, rollback(err)
		}
		storedRel := localSkinStoreRel(f.Rel)
		if err := callLocalSkinInstallHook("write", storedRel); err != nil {
			return result, rollback(err)
		}
		target := filepath.Join(csgo, filepath.FromSlash(storedRel))
		if err := ensureInstallDirs(csgo, path.Dir(storedRel), createdDirs); err != nil {
			return result, rollback(err)
		}
		if err := WriteFileAtomic(target, f.Data, 0o644); err != nil {
			return result, rollback(err)
		}
		done += f.Size
		if progress != nil {
			progress(done, total)
		}
	}
	if upstreamCS2Running() {
		return result, rollback(ErrLocalSkinCS2Running)
	}
	if err := callLocalSkinInstallHook("inventory", inventoryRel); err != nil {
		return result, rollback(err)
	}
	if err := ensureInstallDirs(csgo, path.Dir(inventoryRel), createdDirs); err != nil {
		return result, rollback(err)
	}
	inventoryTarget := LocalSkinPluginInventoryPath(csgo)
	if err := WriteFileAtomic(inventoryTarget, inventoryData, 0o644); err != nil {
		return result, rollback(err)
	}
	done += int64(len(inventoryData))
	if progress != nil {
		progress(done, total)
	}
	if err := hideLocalSkinStorePath(csgo); err != nil {
		return result, rollback(err)
	}
	if err := callLocalSkinInstallHook("manifest", LocalSkinPluginComponentID); err != nil {
		return result, rollback(err)
	}
	manifest, err := buildLocalSkinManifest(csgo, files, inventoryRel, tx, createdDirs)
	if err != nil {
		return result, rollback(err)
	}
	if err := CheckComponentOwnership(stateDir, manifest); err != nil {
		return result, rollback(err)
	}
	if err := SaveComponentManifest(stateDir, manifest); err != nil {
		return result, rollback(err)
	}
	tx.finish()
	result.Installed = true
	result.ManifestPath = ComponentManifestPath(stateDir, LocalSkinPluginComponentID)
	result.RuntimeInventoryPath = inventoryTarget
	result.CreatedDirectories = append([]string(nil), manifest.CreatedDirectories...)
	for _, f := range manifest.OwnedFiles {
		result.InstalledFiles = append(result.InstalledFiles, f.Path)
	}
	return result, nil
}

func InstallLocalSkinPlugin(ctx context.Context, request LocalSkinPluginInstallRequest, progress func(int64, int64)) (LocalSkinPluginInstallResult, error) {
	return InstallLocalSkinPluginWithProgress(ctx, request.CSGO, request.StateDir, progress)
}

func EnableLocalSkinPlugin(ctx context.Context, request LocalSkinPluginEnableRequest, progress func(int64, int64)) (LocalSkinPluginInstallResult, error) {
	return InstallLocalSkinPluginWithProgress(ctx, request.CSGO, request.StateDir, progress)
}

func (s componentLifecycleService) EnableLocalSkinPlugin(ctx context.Context, request LocalSkinPluginEnableRequest, progress func(int64, int64)) (LocalSkinPluginInstallResult, error) {
	return InstallLocalSkinPluginWithProgress(ctx, request.CSGO, request.StateDir, progress)
}
