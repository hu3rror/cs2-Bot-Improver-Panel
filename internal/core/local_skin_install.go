package core

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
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
	LocalSkinPluginConfigRelPath  = "addons/counterstrikesharp/configs/plugins/InventorySimulator/InventorySimulator.json"
	LocalSkinRuntimeInventoryName = "inventories.json"
	LocalSkinOfflineRemoteURL     = "http://127.0.0.1:9"
	LocalSkinPluginRuntimeSubdir  = "runtime"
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
	ConfigPath           string   `json:"config_path,omitempty"`
	RuntimeInventoryPath string   `json:"runtime_inventory_path,omitempty"`
	InstalledFiles       []string `json:"installed_files,omitempty"`
	CreatedDirectories   []string `json:"created_directories,omitempty"`
}

type LocalSkinPluginOfflineConfig struct {
	URL                        string `json:"invsim_url"`
	APIKey                     string `json:"invsim_apikey"`
	File                       string `json:"invsim_file"`
	WsEnabled                  bool   `json:"invsim_ws_enabled"`
	WsImmediately              bool   `json:"invsim_ws_immediately"`
	WsCooldown                 int    `json:"invsim_ws_cooldown"`
	ChatPrefix                 string `json:"invsim_chat_prefix"`
	WsURLPrintFormat           string `json:"invsim_ws_url_print_format"`
	WsLogin                    bool   `json:"invsim_wslogin"`
	PersistInventory           bool   `json:"invsim_persist_inventory"`
	RequireInventory           bool   `json:"invsim_require_inventory"`
	SprayEnabled               bool   `json:"invsim_spray_enabled"`
	SprayOnUse                 bool   `json:"invsim_spray_on_use"`
	SprayCooldown              int    `json:"invsim_spray_cooldown"`
	SprayChangerEnabled        bool   `json:"invsim_spraychanger_enabled"`
	PublicAPIStatTrakIncrement bool   `json:"invsim_public_api_stattrak_increment"`
	PublicAPISprayConsume      bool   `json:"invsim_public_api_spray_consume"`
	StatTrakIgnoreBots         bool   `json:"invsim_stattrak_ignore_bots"`
	FallbackTeam               bool   `json:"invsim_fallback_team"`
	LoadoutEnabled             bool   `json:"invsim_loadout_enabled"`
	MinModels                  int    `json:"invsim_minmodels"`
	PetEnabled                 bool   `json:"invsim_pet_enabled"`
	PetImmortal                bool   `json:"invsim_pet_immortal"`
	PetFreeRoam                bool   `json:"invsim_pet_free_roam"`
	PetRespawn                 bool   `json:"invsim_pet_respawn"`
	PetRespawnWarmupOnly       bool   `json:"invsim_pet_respawn_warmup_only"`
}

func LocalSkinRuntimeInventoryPath(stateDir string) string {
	return filepath.Join(ComponentDir(stateDir, LocalSkinPluginComponentID), LocalSkinPluginRuntimeSubdir, LocalSkinRuntimeInventoryName)
}

func LocalSkinPluginConfigPath(csgo string) string {
	return filepath.Join(csgo, filepath.FromSlash(LocalSkinPluginConfigRelPath))
}

func LocalSkinOfflineConfig(stateDir string) LocalSkinPluginOfflineConfig {
	return LocalSkinPluginOfflineConfig{
		URL:                        LocalSkinOfflineRemoteURL,
		APIKey:                     "",
		File:                       LocalSkinRuntimeInventoryPath(stateDir),
		WsEnabled:                  false,
		WsImmediately:              false,
		WsCooldown:                 30,
		ChatPrefix:                 "",
		WsURLPrintFormat:           "{Host}",
		WsLogin:                    false,
		PersistInventory:           false,
		RequireInventory:           false,
		SprayEnabled:               false,
		SprayOnUse:                 false,
		SprayCooldown:              30,
		SprayChangerEnabled:        false,
		PublicAPIStatTrakIncrement: false,
		PublicAPISprayConsume:      false,
		StatTrakIgnoreBots:         true,
		FallbackTeam:               false,
		LoadoutEnabled:             true,
		MinModels:                  0,
		PetEnabled:                 true,
		PetImmortal:                false,
		PetFreeRoam:                false,
		PetRespawn:                 false,
		PetRespawnWarmupOnly:       true,
	}
}

func marshalLocalSkinOfflineConfig(stateDir string) ([]byte, error) {
	if strings.TrimSpace(stateDir) == "" {
		return nil, errors.New("state directory not set")
	}
	cfg := LocalSkinOfflineConfig(stateDir)
	if !filepath.IsAbs(cfg.File) {
		abs, err := filepath.Abs(cfg.File)
		if err != nil {
			return nil, err
		}
		cfg.File = abs
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode local skin plugin config: %w", err)
	}
	return append(data, 0x0a), nil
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

func regenerateLocalSkinRuntimeInventory(stateDir string) error {
	if stateDir == "" {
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
	data, err := LocalSkinRuntimeInventoryBytes(store)
	if err != nil {
		return err
	}
	return WriteFileAtomic(LocalSkinRuntimeInventoryPath(stateDir), data, 0o644)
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

func preflightLocalSkinPluginInstall(csgo, stateDir string, archive []byte) ([]localSkinBundleFile, []byte, error) {
	if strings.TrimSpace(csgo) == "" {
		return nil, nil, errors.New("CS2 directory not set")
	}
	if strings.TrimSpace(stateDir) == "" {
		return nil, nil, errors.New("state directory not set")
	}
	if upstreamCS2Running() {
		return nil, nil, ErrLocalSkinCS2Running
	}
	if legacy := inspectLegacyLocalSkinInventories(csgo); legacy.Detected {
		return nil, nil, fmt.Errorf("%w: %w (%s): legacy relative inventories.json files exist; upstream prefers them over the Panel absolute invsim_file. Migrate or remove the legacy files before enabling Local skins.", ErrLocalSkinPluginBlocked, ErrLegacyLocalSkinInventories, strings.Join(legacy.Files, ", "))
	}
	payload := InspectLocalSkinPluginPayload(archive)
	if payload.ChecksumStatus != LocalSkinPluginChecksumVerified {
		return nil, nil, ErrLocalSkinPluginChecksum
	}
	compatibility := InspectLocalSkinCompatibility(csgo, stateDir)
	blocking := make([]string, 0, len(compatibility.BlockingReasons))
	_, priorFound, priorErr := LoadComponentManifest(stateDir, LocalSkinPluginComponentID)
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
		return nil, nil, fmt.Errorf("%w: %s", ErrLocalSkinPluginBlocked, strings.Join(blocking, "; "))
	}
	if !compatibility.Compatible && len(compatibility.BlockingReasons) == 0 {
		return nil, nil, fmt.Errorf("%w: local skin compatibility checks failed", ErrLocalSkinPluginBlocked)
	}
	files, err := readLocalSkinBundle(archive)
	if err != nil {
		return nil, nil, err
	}
	configData, err := marshalLocalSkinOfflineConfig(stateDir)
	if err != nil {
		return nil, nil, err
	}
	return files, configData, nil
}

func buildLocalSkinManifest(csgo string, files []localSkinBundleFile, configPath string, tx *componentTransaction, createdDirs map[string]bool) (ComponentManifest, error) {
	owned := make([]ManifestFile, 0, len(files))
	for _, f := range files {
		if err := checkInstallTarget(csgo, f.Rel); err != nil {
			return ComponentManifest{}, err
		}
		target := filepath.Join(csgo, filepath.FromSlash(f.Rel))
		size, sum, err := fileChecksum(target)
		if err != nil {
			return ComponentManifest{}, fmt.Errorf("installed file verification failed for local skin plugin %s: %v", f.Rel, err)
		}
		if size != f.Size || sum != f.SHA256 {
			return ComponentManifest{}, fmt.Errorf("installed file verification failed for local skin plugin %s", f.Rel)
		}
		owned = append(owned, ManifestFile{Path: f.Rel, Size: size, SHA256: sum})
	}
	generated := []ManifestFile{}
	if err := checkInstallTarget(csgo, configPath); err != nil {
		return ComponentManifest{}, err
	}
	configTarget := filepath.Join(csgo, filepath.FromSlash(configPath))
	configSize, configSum, err := fileChecksum(configTarget)
	if err != nil {
		return ComponentManifest{}, fmt.Errorf("generated file verification failed for local skin plugin config: %v", err)
	}
	generated = append(generated, ManifestFile{Path: configPath, Size: configSize, SHA256: configSum})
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
		Enabled:            true,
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
	files, configData, err := preflightLocalSkinPluginInstall(csgo, stateDir, archive)
	if err != nil {
		return result, err
	}
	if err := ctx.Err(); err != nil {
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
	if hasPrior && prior.Enabled && !localSkinManifestOutdated(prior) && len(prior.OwnedFiles) > 0 {
		verified := true
		for _, f := range append(append([]ManifestFile{}, prior.OwnedFiles...), prior.GeneratedFiles...) {
			size, sum, err := fileChecksum(filepath.Join(csgo, filepath.FromSlash(f.Path)))
			if err != nil || size != f.Size || sum != f.SHA256 {
				verified = false
				break
			}
		}
		if verified {
			if err := regenerateLocalSkinRuntimeInventory(stateDir); err != nil {
				return result, err
			}
			result.Installed = true
			result.Enabled = true
			result.ManifestPath = ComponentManifestPath(stateDir, LocalSkinPluginComponentID)
			result.ConfigPath = LocalSkinPluginConfigPath(csgo)
			result.RuntimeInventoryPath = LocalSkinRuntimeInventoryPath(stateDir)
			return result, nil
		}
	}
	targets := make([]string, 0, len(files)+1)
	for _, f := range files {
		targets = append(targets, f.Rel)
	}
	targets = append(targets, LocalSkinPluginConfigRelPath)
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
	runtimePath := LocalSkinRuntimeInventoryPath(stateDir)
	runtimeExisted := false
	var priorRuntime []byte
	if info, statErr := os.Lstat(runtimePath); statErr == nil {
		if !info.Mode().IsRegular() {
			cause := fmt.Errorf("local skin runtime inventory write: %s is not a regular file", runtimePath)
			return result, errors.Join(cause, tx.rollback(cause, createdDirs))
		}
		data, readErr := os.ReadFile(runtimePath)
		if readErr != nil {
			cause := fmt.Errorf("local skin runtime inventory write: %w", readErr)
			return result, errors.Join(cause, tx.rollback(cause, createdDirs))
		}
		runtimeExisted = true
		priorRuntime = data
	} else if !errors.Is(statErr, os.ErrNotExist) {
		return result, errors.Join(statErr, tx.rollback(statErr, createdDirs))
	}
	rollback := func(cause error) error {
		var runtimeErr error
		if runtimeExisted {
			if err := WriteFileAtomic(runtimePath, priorRuntime, 0o644); err != nil {
				runtimeErr = err
			}
		} else if err := os.Remove(runtimePath); err != nil && !errors.Is(err, os.ErrNotExist) {
			runtimeErr = err
		}
		return errors.Join(cause, tx.rollback(cause, createdDirs), runtimeErr)
	}
	total := int64(len(configData))
	for _, f := range files {
		total += f.Size
	}
	var done int64
	for _, f := range files {
		if err := ctx.Err(); err != nil {
			return result, rollback(err)
		}
		if err := callLocalSkinInstallHook("write", f.Rel); err != nil {
			return result, rollback(err)
		}
		target := filepath.Join(csgo, filepath.FromSlash(f.Rel))
		if err := ensureInstallDirs(csgo, path.Dir(f.Rel), createdDirs); err != nil {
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
	if err := callLocalSkinInstallHook("config", LocalSkinPluginConfigRelPath); err != nil {
		return result, rollback(err)
	}
	if err := ensureInstallDirs(csgo, path.Dir(LocalSkinPluginConfigRelPath), createdDirs); err != nil {
		return result, rollback(err)
	}
	configTarget := filepath.Join(csgo, filepath.FromSlash(LocalSkinPluginConfigRelPath))
	if err := WriteFileAtomic(configTarget, configData, 0o644); err != nil {
		return result, rollback(err)
	}
	done += int64(len(configData))
	if progress != nil {
		progress(done, total)
	}
	if upstreamCS2Running() {
		return result, rollback(ErrLocalSkinCS2Running)
	}
	if err := callLocalSkinInstallHook("inventory", LocalSkinRuntimeInventoryName); err != nil {
		return result, rollback(err)
	}
	store, err := LoadSkinStore(stateDir)
	if err != nil {
		return result, rollback(err)
	}
	inventoryData, err := LocalSkinRuntimeInventoryBytes(store)
	if err != nil {
		return result, rollback(err)
	}
	if err := WriteFileAtomic(runtimePath, inventoryData, 0o644); err != nil {
		return result, rollback(err)
	}
	if err := callLocalSkinInstallHook("manifest", LocalSkinPluginComponentID); err != nil {
		return result, rollback(err)
	}
	manifest, err := buildLocalSkinManifest(csgo, files, LocalSkinPluginConfigRelPath, tx, createdDirs)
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
	result.Enabled = true
	result.ManifestPath = ComponentManifestPath(stateDir, LocalSkinPluginComponentID)
	result.ConfigPath = configTarget
	result.RuntimeInventoryPath = runtimePath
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
