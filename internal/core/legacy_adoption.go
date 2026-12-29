package core

import (
	"archive/zip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

const (
	LegacyAdoptionFileMatching = "matching"
	LegacyAdoptionFileModified = "modified"
	LegacyAdoptionFileMissing  = "missing"
)

var (
	ErrLegacyAdoptionRequiresConfirmation = errors.New("legacy upstream patch adoption requires explicit confirmation")
	ErrLegacyAdoptionNotDetected          = errors.New("legacy upstream patch installation not detected")
	ErrLegacyAdoptionOwnedByManifest      = errors.New("upstream patch is already owned by a component manifest")
)

type LegacyAdoptionFile struct {
	Path                    string `json:"path"`
	State                   string `json:"state"`
	OriginalBackupAvailable bool   `json:"original_backup_available"`
}

type LegacyAdoptionInspection struct {
	ManifestOwned          bool                 `json:"manifest_owned"`
	LegacyDetected         bool                 `json:"legacy_detected"`
	Tag                    string               `json:"tag,omitempty"`
	CS2Running             bool                 `json:"cs2_running"`
	Online                 bool                 `json:"online"`
	Dependents             []string             `json:"dependents"`
	Eligible               bool                 `json:"eligible"`
	Files                  []LegacyAdoptionFile `json:"files"`
	MissingOriginalBackups []string             `json:"missing_original_backups"`
}

type LegacyUpstreamPatchAdoptionRequest struct {
	CSGO       string
	StateDir   string
	Catalog    Catalog
	Confirm    bool
	BackupOnly bool
}

type LegacyUpstreamPatchAdoptionResult struct {
	Tag             string                       `json:"tag,omitempty"`
	SnapshotArchive string                       `json:"snapshot_archive,omitempty"`
	ManifestPath    string                       `json:"manifest_path,omitempty"`
	Uninstall       UpstreamPatchUninstallResult `json:"uninstall"`
}

func legacyCatalogEntry(catalog Catalog, tag, csgo string) (CatalogEntry, bool) {
	platform := DetectCS2Platform(csgo)
	for _, e := range catalog.Entries {
		ep, err := NormalizePlatform(e.Platform)
		if err != nil || ep != platform {
			continue
		}
		if e.Tag == tag {
			return e, true
		}
	}
	return CatalogEntry{}, false
}

func loadLegacyOriginals(tag string) map[string]preInstallFileBackupFile {
	originals := map[string]preInstallFileBackupFile{}
	dir, err := preInstallFileBackupDir()
	if err != nil {
		log.Printf("legacy adoption backup directory: %v", err)
		return originals
	}
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return originals
	}
	if err != nil {
		log.Printf("legacy adoption backups: %v", err)
		return originals
	}
	names := make([]string, 0, len(entries))
	suffix := "-" + sanitizePreInstallFileBackupTag(tag) + ".zip"
	for _, entry := range entries {
		if entry.Type().IsRegular() && isPreInstallFileBackupArchiveName(entry.Name()) && strings.HasSuffix(entry.Name(), suffix) {
			names = append(names, entry.Name())
		}
	}
	sortPreInstallFileBackupNamesNewestFirst(names)
	for _, name := range names {
		archivePath := filepath.Join(dir, name)
		if err := collectLegacyOriginals(archivePath, originals); err != nil {
			log.Printf("legacy adoption backup %s: %v", name, err)
		}
	}
	return originals
}

func collectLegacyOriginals(archivePath string, originals map[string]preInstallFileBackupFile) error {
	zr, err := zip.OpenReader(archivePath)
	if err != nil {
		return err
	}
	defer zr.Close()
	files := map[string]*zip.File{}
	var manifestFile *zip.File
	for _, f := range zr.File {
		if f.Name == preInstallFileBackupManifestName {
			manifestFile = f
			continue
		}
		files[f.Name] = f
	}
	if manifestFile == nil {
		return errors.New("backup manifest missing")
	}
	rc, err := manifestFile.Open()
	if err != nil {
		return err
	}
	manifestData, err := io.ReadAll(rc)
	rc.Close()
	if err != nil {
		return err
	}
	var manifest preInstallFileBackupManifest
	if err := json.Unmarshal(manifestData, &manifest); err != nil {
		return err
	}
	for _, mf := range manifest.Files {
		key := strings.ToLower(mf.Path)
		if _, exists := originals[key]; exists {
			continue
		}
		if err := ValidateRelativePath(mf.Path); err != nil {
			log.Printf("legacy adoption backup %s: invalid path %q: %v", archivePath, mf.Path, err)
			continue
		}
		zf := files[mf.Path]
		if zf == nil {
			for name, candidate := range files {
				if strings.EqualFold(name, mf.Path) {
					zf = candidate
					break
				}
			}
		}
		if zf == nil {
			continue
		}
		rc, err := zf.Open()
		if err != nil {
			log.Printf("legacy adoption backup %s: open %s: %v", archivePath, mf.Path, err)
			continue
		}
		data, readErr := io.ReadAll(rc)
		rc.Close()
		if readErr != nil {
			log.Printf("legacy adoption backup %s: read %s: %v", archivePath, mf.Path, readErr)
			continue
		}
		size, sum := fileContentSum(data)
		if size != mf.Size || (mf.SHA256 != "" && sum != mf.SHA256) {
			continue
		}
		originals[key] = preInstallFileBackupFile{path: mf.Path, data: data, size: size, sha256: sum}
	}
	return nil
}

func inspectLegacyAdoption(csgo, stateDir string, catalog Catalog) (LegacyAdoptionInspection, *CatalogEntry, map[string]preInstallFileBackupFile) {
	inspection := LegacyAdoptionInspection{
		Files:                  []LegacyAdoptionFile{},
		MissingOriginalBackups: []string{},
		Dependents:             []string{},
	}
	if csgo == "" || stateDir == "" || !IsCSGO(csgo) {
		return inspection, nil, nil
	}
	m, ok, err := LoadComponentManifest(stateDir, UpstreamPatchComponentID)
	if err != nil {
		log.Printf("legacy adoption manifest check: %v", err)
		return inspection, nil, nil
	}
	if ok {
		inspection.ManifestOwned = true
		inspection.Tag = m.Tag
		if inspection.Tag == "" {
			inspection.Tag = m.Version
		}
		return inspection, nil, nil
	}
	detected := DetectInstalledPatch(csgo, catalog)
	if detected.State != InstalledStateInstalled || detected.Tag == "" {
		return inspection, nil, nil
	}
	entry, ok := legacyCatalogEntry(catalog, detected.Tag, csgo)
	if !ok {
		return inspection, nil, nil
	}
	inspection.LegacyDetected = true
	inspection.Tag = entry.Tag
	originals := loadLegacyOriginals(entry.Tag)
	missingOriginals := make([]string, 0)
	expectedByKey := map[string]ManifestFile{}
	for _, cf := range entry.Files {
		expectedByKey[strings.ToLower(cf.Path)] = ManifestFile{Path: cf.Path, Size: cf.Size, SHA256: cf.SHA256}
	}
	for _, rel := range legacyManagedPaths(entry) {
		key := strings.ToLower(rel)
		file := LegacyAdoptionFile{Path: rel}
		orig, hasOrig := originals[key]
		if hasOrig {
			file.OriginalBackupAvailable = true
		} else {
			missingOriginals = append(missingOriginals, rel)
		}
		target := filepath.Join(csgo, filepath.FromSlash(rel))
		info, err := os.Lstat(target)
		switch {
		case errors.Is(err, os.ErrNotExist):
			file.State = LegacyAdoptionFileMissing
		case err != nil:
			file.State = LegacyAdoptionFileModified
		case info.Mode().IsRegular():
			size, sum, sumErr := fileChecksum(target)
			if sumErr != nil {
				file.State = LegacyAdoptionFileModified
				break
			}
			if cf, hasExpected := expectedByKey[key]; hasExpected {
				if size == cf.Size && strings.EqualFold(sum, cf.SHA256) {
					file.State = LegacyAdoptionFileMatching
				} else {
					file.State = LegacyAdoptionFileModified
				}
			} else if hasOrig && size == orig.size && strings.EqualFold(sum, orig.sha256) {
				file.State = LegacyAdoptionFileMatching
			} else {
				file.State = LegacyAdoptionFileModified
			}
		default:
			file.State = LegacyAdoptionFileModified
		}
		inspection.Files = append(inspection.Files, file)
	}
	sort.Strings(missingOriginals)
	inspection.MissingOriginalBackups = missingOriginals
	inspection.CS2Running = upstreamCS2Running()
	inspection.Online = readMode(csgo, "", inspection.CS2Running).Current == "online"
	dependents, depErr := upstreamDependents(stateDir)
	if depErr != nil {
		log.Printf("legacy adoption dependents check: %v", depErr)
	}
	inspection.Dependents = dependents
	inspection.Eligible = inspection.LegacyDetected && !inspection.CS2Running && inspection.Online && depErr == nil && len(inspection.Dependents) == 0
	return inspection, &entry, originals
}

func InspectLegacyAdoption(csgo, stateDir string, catalog Catalog) LegacyAdoptionInspection {
	inspection, _, _ := inspectLegacyAdoption(csgo, stateDir, catalog)
	return inspection
}

func legacyManagedPaths(entry CatalogEntry) []string {
	seen := map[string]bool{}
	paths := make([]string, 0, len(entry.Files)+len(patchSettingPaths))
	for _, cf := range entry.Files {
		key := strings.ToLower(cf.Path)
		if !seen[key] {
			seen[key] = true
			paths = append(paths, cf.Path)
		}
	}
	for _, rel := range patchSettingPaths {
		key := strings.ToLower(rel)
		if !seen[key] {
			seen[key] = true
			paths = append(paths, rel)
		}
	}
	sort.Strings(paths)
	return paths
}

func snapshotLegacyCurrentFiles(csgo string, entry CatalogEntry, tag string) (string, error) {
	files := make([]preInstallFileBackupFile, 0)
	for _, rel := range legacyManagedPaths(entry) {
		target := filepath.Join(csgo, filepath.FromSlash(rel))
		info, err := os.Lstat(target)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		if !info.Mode().IsRegular() {
			continue
		}
		data, err := os.ReadFile(target)
		if err != nil {
			return "", err
		}
		size, sum := fileContentSum(data)
		files = append(files, preInstallFileBackupFile{path: rel, data: data, size: size, sha256: sum})
	}
	archivePath, _, err := writeUninstallFileBackup(files, tag)
	if err != nil {
		return "", err
	}
	return archivePath, nil
}

func buildLegacyAdoptedManifest(stateDir, csgo string, entry CatalogEntry, originals map[string]preInstallFileBackupFile) (ComponentManifest, []string, error) {
	platform, err := NormalizePlatform(entry.Platform)
	if err != nil {
		return ComponentManifest{}, nil, err
	}
	owned := make([]ManifestFile, 0, len(entry.Files))
	for _, cf := range entry.Files {
		owned = append(owned, ManifestFile{Path: cf.Path, Size: cf.Size, SHA256: cf.SHA256})
	}
	sort.Slice(owned, func(i, j int) bool { return strings.ToLower(owned[i].Path) < strings.ToLower(owned[j].Path) })
	generated := make([]ManifestFile, 0)
	for _, rel := range patchSettingPaths {
		target := filepath.Join(csgo, filepath.FromSlash(rel))
		info, err := os.Lstat(target)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return ComponentManifest{}, nil, err
		}
		if !info.Mode().IsRegular() {
			continue
		}
		size, sum, err := fileChecksum(target)
		if err != nil {
			return ComponentManifest{}, nil, err
		}
		generated = append(generated, ManifestFile{Path: rel, Size: size, SHA256: sum})
	}
	manifest := ComponentManifest{
		SchemaVersion:      ComponentManifestVersion,
		Component:          UpstreamPatchComponentID,
		Platform:           platform,
		Version:            entry.Tag,
		Tag:                entry.Tag,
		PayloadSHA256:      entry.Asset.SHA256,
		OwnedFiles:         owned,
		GeneratedFiles:     generated,
		CreatedDirectories: []string{},
		Backups:            []ManifestBackup{},
		Dependencies:       []string{},
		Enabled:            true,
		LegacyAdopted:      true,
	}
	created := make([]string, 0)
	compDir := ComponentDir(stateDir, UpstreamPatchComponentID)
	backupDir := ComponentBackupDir(stateDir, UpstreamPatchComponentID)
	if err := os.MkdirAll(backupDir, 0o755); err != nil {
		return ComponentManifest{}, nil, err
	}
	created = append(created, compDir, backupDir)
	managedKeys := map[string]bool{}
	for _, rel := range legacyManagedPaths(entry) {
		managedKeys[strings.ToLower(rel)] = true
	}
	type preservedBackup struct {
		path   string
		data   []byte
		size   int64
		sha256 string
	}
	preserved := map[string]preservedBackup{}
	for key, orig := range originals {
		if managedKeys[key] {
			preserved[key] = preservedBackup{path: orig.path, data: orig.data, size: orig.size, sha256: orig.sha256}
		}
	}
	for _, f := range generated {
		key := strings.ToLower(f.Path)
		if _, has := preserved[key]; has || !managedKeys[key] {
			continue
		}
		data, err := os.ReadFile(filepath.Join(csgo, filepath.FromSlash(f.Path)))
		if err != nil {
			return ComponentManifest{}, created, err
		}
		preserved[key] = preservedBackup{path: f.Path, data: data, size: f.Size, sha256: f.SHA256}
	}
	backupRels := make([]string, 0, len(preserved))
	for key := range preserved {
		backupRels = append(backupRels, key)
	}
	sort.Strings(backupRels)
	for _, key := range backupRels {
		orig := preserved[key]
		backupRel := path.Join("backups", orig.path)
		if err := WriteFileAtomic(filepath.Join(compDir, filepath.FromSlash(backupRel)), orig.data, 0o644); err != nil {
			return ComponentManifest{}, created, err
		}
		manifest.Backups = append(manifest.Backups, ManifestBackup{
			Path:   orig.path,
			Backup: backupRel,
			Size:   orig.size,
			SHA256: orig.sha256,
		})
	}
	if err := ValidateComponentManifest(manifest); err != nil {
		return ComponentManifest{}, created, err
	}
	return manifest, created, nil
}

func AdoptLegacyUpstreamPatchWithProgress(ctx context.Context, request LegacyUpstreamPatchAdoptionRequest, progress func(int64, int64)) (result LegacyUpstreamPatchAdoptionResult, err error) {
	if err := ctx.Err(); err != nil {
		return result, err
	}
	csgo := strings.TrimSpace(request.CSGO)
	stateDir := strings.TrimSpace(request.StateDir)
	if csgo == "" {
		return result, errors.New("CS2 directory not set")
	}
	if stateDir == "" {
		return result, errors.New("state directory not set")
	}
	if !request.BackupOnly && !request.Confirm {
		return result, ErrLegacyAdoptionRequiresConfirmation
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
	inspection, entry, originals := inspectLegacyAdoption(csgo, stateDir, request.Catalog)
	if inspection.ManifestOwned {
		return result, ErrLegacyAdoptionOwnedByManifest
	}
	if !inspection.LegacyDetected || entry == nil {
		return result, ErrLegacyAdoptionNotDetected
	}
	result.Tag = entry.Tag
	if request.BackupOnly {
		snapshot, err := snapshotLegacyCurrentFiles(csgo, *entry, entry.Tag)
		if err != nil {
			return result, err
		}
		result.SnapshotArchive = snapshot
		return result, nil
	}
	if inspection.CS2Running {
		return result, ErrUninstallCS2Running
	}
	if !inspection.Online {
		return result, ErrUninstallRequiresOnline
	}
	if len(inspection.Dependents) > 0 {
		return result, fmt.Errorf("%w: %s", ErrComponentHasDependents, strings.Join(inspection.Dependents, ", "))
	}
	snapshot, err := snapshotLegacyCurrentFiles(csgo, *entry, entry.Tag)
	if err != nil {
		return result, err
	}
	result.SnapshotArchive = snapshot
	manifest, created, err := buildLegacyAdoptedManifest(stateDir, csgo, *entry, originals)
	if err != nil {
		for _, dir := range created {
			_ = os.RemoveAll(dir)
		}
		return result, err
	}
	if err := SaveComponentManifest(stateDir, manifest); err != nil {
		for _, dir := range created {
			_ = os.RemoveAll(dir)
		}
		return result, err
	}
	result.ManifestPath = ComponentManifestPath(stateDir, UpstreamPatchComponentID)
	if err := lock.release(); err != nil {
		lockHeld = false
		return result, err
	}
	lockHeld = false
	uninstallResult, err := UninstallUpstreamPatchWithProgress(ctx, csgo, stateDir, progress)
	result.Uninstall = uninstallResult
	return result, err
}
