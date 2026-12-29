package core

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

type componentTransaction struct {
	stateDir          string
	component         string
	compDir           string
	txnDir            string
	snap              *installSnapshot
	prior             ComponentManifest
	hasPrior          bool
	backups           []ManifestBackup
	createdBackupFile []string
	createdBackupDirs map[string]bool
	createdStateDirs  map[string]bool
}

func beginComponentTransaction(stateDir, component, csgo string, relList []string, prior ComponentManifest, hasPrior bool) (*componentTransaction, error) {
	tx := &componentTransaction{
		stateDir:          stateDir,
		component:         component,
		compDir:           ComponentDir(stateDir, component),
		prior:             prior,
		hasPrior:          hasPrior,
		createdBackupDirs: map[string]bool{},
		createdStateDirs:  map[string]bool{},
	}
	if err := mkdirAllTracked(stateDir, path.Join("components", component), tx.createdStateDirs); err != nil {
		return nil, err
	}
	txnDir, err := os.MkdirTemp(tx.compDir, ".txn-*")
	if err != nil {
		return nil, errors.Join(err, removeTrackedDirs(tx.createdStateDirs))
	}
	tx.txnDir = txnDir
	snap, err := snapshotInto(csgo, relList, txnDir)
	if err != nil {
		return nil, errors.Join(err, tx.cleanupWithoutSnapshot())
	}
	tx.snap = snap
	if err := tx.snapshotExistingFiles(csgo, relList); err != nil {
		if rollbackErr := tx.rollback(err, nil); rollbackErr != nil {
			return nil, rollbackErr
		}
		return nil, err
	}
	return tx, nil
}

func (tx *componentTransaction) snapshotExistingFiles(csgo string, relList []string) error {
	usedBackupPaths := map[string]bool{}
	priorBackups := map[string]bool{}
	for _, b := range tx.prior.Backups {
		usedBackupPaths[strings.ToLower(b.Backup)] = true
		priorBackups[strings.ToLower(b.Path)] = true
		tx.backups = append(tx.backups, b)
	}
	priorOwned := map[string]ManifestFile{}
	priorBackupIndex := map[string]int{}
	if tx.hasPrior {
		for _, f := range tx.prior.OwnedFiles {
			priorOwned[strings.ToLower(f.Path)] = f
		}
		for _, f := range tx.prior.GeneratedFiles {
			priorOwned[strings.ToLower(f.Path)] = f
		}
		for i, b := range tx.prior.Backups {
			priorBackupIndex[strings.ToLower(b.Path)] = i
		}
	}
	for i, entry := range tx.snap.entries {
		if !entry.existed {
			continue
		}
		rel := relList[i]
		key := strings.ToLower(rel)
		expected, isPriorOwned := priorOwned[key]
		if isPriorOwned && tx.hasPrior {
			actualSize, actualSum, err := fileChecksum(entry.target)
			if err != nil {
				return err
			}
			if actualSize == expected.Size && strings.EqualFold(actualSum, expected.SHA256) {
				continue
			}
		}
		if idx, hasPriorBackup := priorBackupIndex[key]; hasPriorBackup {
			if !isPriorOwned {
				continue
			}
			backupRel := tx.uniqueBackupPath(rel, usedBackupPaths)
			if err := mkdirAllTracked(tx.compDir, path.Dir(backupRel), tx.createdBackupDirs); err != nil {
				return err
			}
			backupAbs := filepath.Join(tx.compDir, filepath.FromSlash(backupRel))
			if err := CopyFileAtomic(entry.target, backupAbs); err != nil {
				return err
			}
			tx.createdBackupFile = append(tx.createdBackupFile, backupAbs)
			size, sum, err := fileChecksum(backupAbs)
			if err != nil {
				return err
			}
			tx.backups[idx] = ManifestBackup{Path: tx.backups[idx].Path, Backup: backupRel, Size: size, SHA256: sum}
			continue
		}
		backupRel := tx.uniqueBackupPath(rel, usedBackupPaths)
		if err := mkdirAllTracked(tx.compDir, path.Dir(backupRel), tx.createdBackupDirs); err != nil {
			return err
		}
		backupAbs := filepath.Join(tx.compDir, filepath.FromSlash(backupRel))
		if err := CopyFileAtomic(entry.target, backupAbs); err != nil {
			return err
		}
		tx.createdBackupFile = append(tx.createdBackupFile, backupAbs)
		size, sum, err := fileChecksum(backupAbs)
		if err != nil {
			return err
		}
		tx.backups = append(tx.backups, ManifestBackup{Path: rel, Backup: backupRel, Size: size, SHA256: sum})
	}
	sort.Slice(tx.backups, func(i, j int) bool {
		return tx.backups[i].Path < tx.backups[j].Path
	})
	return nil
}

func (tx *componentTransaction) uniqueBackupPath(rel string, used map[string]bool) string {
	base := path.Join("backups", rel)
	candidate := base
	for i := 1; ; i++ {
		key := strings.ToLower(candidate)
		if !used[key] {
			if _, err := os.Lstat(filepath.Join(tx.compDir, filepath.FromSlash(candidate))); errors.Is(err, os.ErrNotExist) {
				used[key] = true
				return candidate
			}
		}
		candidate = fmt.Sprintf("%s.%d", base, i)
	}
}

func (tx *componentTransaction) finish() {
	if tx == nil {
		return
	}
	if err := os.RemoveAll(tx.txnDir); err != nil {
		log.Printf("remove component transaction: %v", err)
	}
}

func (tx *componentTransaction) rollback(cause error, createdInstallDirs map[string]bool) error {
	var errs []error
	if cause != nil {
		errs = append(errs, cause)
	}
	if tx.snap != nil {
		if err := tx.snap.restore(); err != nil {
			errs = append(errs, err)
		}
	} else if tx.txnDir != "" {
		if err := os.RemoveAll(tx.txnDir); err != nil {
			errs = append(errs, err)
		}
	}
	if createdInstallDirs != nil {
		if err := removeTrackedDirs(createdInstallDirs); err != nil {
			errs = append(errs, err)
		}
	}
	for i := len(tx.createdBackupFile) - 1; i >= 0; i-- {
		if err := os.Remove(tx.createdBackupFile[i]); err != nil && !errors.Is(err, os.ErrNotExist) {
			errs = append(errs, err)
		}
	}
	if err := removeTrackedDirs(tx.createdBackupDirs); err != nil {
		errs = append(errs, err)
	}
	if err := removeTrackedDirs(tx.createdStateDirs); err != nil {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

func (tx *componentTransaction) cleanupWithoutSnapshot() error {
	var errs []error
	if tx.txnDir != "" {
		if err := os.RemoveAll(tx.txnDir); err != nil {
			errs = append(errs, err)
		}
	}
	for _, f := range tx.createdBackupFile {
		if err := os.Remove(f); err != nil && !errors.Is(err, os.ErrNotExist) {
			errs = append(errs, err)
		}
	}
	if err := removeTrackedDirs(tx.createdBackupDirs); err != nil {
		errs = append(errs, err)
	}
	if err := removeTrackedDirs(tx.createdStateDirs); err != nil {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

func patchTargets(entry CatalogEntry) []string {
	seen := map[string]bool{}
	for _, f := range entry.Files {
		seen[f.Path] = true
	}
	for _, rel := range patchSettingPaths {
		seen[rel] = true
	}
	targets := make([]string, 0, len(seen))
	for rel := range seen {
		targets = append(targets, rel)
	}
	sort.Strings(targets)
	return targets
}

func validatePatchTargets(entry CatalogEntry) error {
	seen := map[string]string{}
	add := func(rel string) error {
		if err := ValidateRelativePath(rel); err != nil {
			return err
		}
		key := strings.ToLower(rel)
		if previous, exists := seen[key]; exists && previous != rel {
			return fmt.Errorf("duplicate patch target %q conflicts with %q", rel, previous)
		}
		seen[key] = rel
		return nil
	}
	for _, f := range entry.Files {
		if err := add(f.Path); err != nil {
			return err
		}
	}
	for _, rel := range patchSettingPaths {
		if err := add(rel); err != nil {
			return err
		}
	}
	return nil
}

func plannedInstallDirs(csgo string, relList []string) (map[string]bool, error) {
	created := map[string]bool{}
	for _, rel := range relList {
		relDir := path.Dir(rel)
		if relDir == "." {
			continue
		}
		cur := csgo
		missing := false
		for _, seg := range strings.Split(relDir, "/") {
			cur = filepath.Join(cur, seg)
			if missing {
				created[cur] = true
				continue
			}
			info, err := os.Lstat(cur)
			if errors.Is(err, os.ErrNotExist) {
				missing = true
				created[cur] = true
				continue
			}
			if err != nil {
				return nil, err
			}
			if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
				return nil, fmt.Errorf("install parent is not a directory: %s", cur)
			}
		}
	}
	return created, nil
}

func mkdirAllTracked(base, rel string, created map[string]bool) error {
	if rel == "." || rel == "" {
		return nil
	}
	if err := ValidateRelativePath(rel); err != nil {
		return err
	}
	cur := base
	for _, seg := range strings.Split(rel, "/") {
		cur = filepath.Join(cur, seg)
		info, err := os.Lstat(cur)
		if errors.Is(err, os.ErrNotExist) {
			if err := os.Mkdir(cur, 0o755); err != nil {
				return err
			}
			created[cur] = true
			continue
		}
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
			return fmt.Errorf("component directory is not a directory: %s", cur)
		}
	}
	return nil
}

func removeTrackedDirs(dirs map[string]bool) error {
	list := make([]string, 0, len(dirs))
	for dir := range dirs {
		list = append(list, dir)
	}
	sort.Slice(list, func(i, j int) bool {
		di := strings.Count(filepath.Clean(list[i]), string(filepath.Separator))
		dj := strings.Count(filepath.Clean(list[j]), string(filepath.Separator))
		if di != dj {
			return di > dj
		}
		return len(list[i]) > len(list[j])
	})
	var errs []error
	for _, dir := range list {
		if err := os.Remove(dir); err != nil && !errors.Is(err, os.ErrNotExist) {
			if !errors.Is(err, os.ErrExist) && !isDirectoryNotEmpty(err) {
				errs = append(errs, err)
			}
		}
	}
	return errors.Join(errs...)
}

func isDirectoryNotEmpty(err error) bool {
	return errors.Is(err, os.ErrExist) || strings.Contains(strings.ToLower(err.Error()), "directory not empty") || strings.Contains(strings.ToLower(err.Error()), "not empty")
}

func buildUpstreamManifest(csgo string, entry CatalogEntry, tx *componentTransaction, createdDirs map[string]bool) (ComponentManifest, error) {
	settings := map[string]bool{}
	for _, rel := range patchSettingPaths {
		settings[strings.ToLower(rel)] = true
	}
	ownedFiles := make([]ManifestFile, 0, len(entry.Files))
	entryFiles := append([]CatalogFile(nil), entry.Files...)
	sort.Slice(entryFiles, func(i, j int) bool {
		return entryFiles[i].Path < entryFiles[j].Path
	})
	for _, f := range entryFiles {
		if err := checkInstallTarget(csgo, f.Path); err != nil {
			return ComponentManifest{}, err
		}
		target := filepath.Join(csgo, filepath.FromSlash(f.Path))
		info, err := os.Lstat(target)
		if err != nil {
			return ComponentManifest{}, fmt.Errorf("installed file verification failed for %s: %v", f.Path, err)
		}
		if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
			return ComponentManifest{}, fmt.Errorf("installed file verification failed for %s: not a regular file", f.Path)
		}
		size, sum, err := fileChecksum(target)
		if err != nil {
			return ComponentManifest{}, err
		}
		if !settings[strings.ToLower(f.Path)] && (size != f.Size || sum != f.SHA256) {
			return ComponentManifest{}, fmt.Errorf("installed file verification failed for %s", f.Path)
		}
		ownedFiles = append(ownedFiles, ManifestFile{Path: f.Path, Size: size, SHA256: sum})
	}
	generatedFiles := make([]ManifestFile, 0, len(patchSettingPaths))
	generatedSeen := map[string]bool{}
	for _, rel := range patchSettingPaths {
		key := strings.ToLower(rel)
		if generatedSeen[key] {
			continue
		}
		generatedSeen[key] = true
		if err := checkInstallTarget(csgo, rel); err != nil {
			return ComponentManifest{}, err
		}
		target := filepath.Join(csgo, filepath.FromSlash(rel))
		info, err := os.Lstat(target)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return ComponentManifest{}, err
		}
		if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
			return ComponentManifest{}, fmt.Errorf("generated file verification failed for %s: not a regular file", rel)
		}
		size, sum, err := fileChecksum(target)
		if err != nil {
			return ComponentManifest{}, err
		}
		generatedFiles = append(generatedFiles, ManifestFile{Path: rel, Size: size, SHA256: sum})
	}
	sort.Slice(generatedFiles, func(i, j int) bool {
		return generatedFiles[i].Path < generatedFiles[j].Path
	})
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
	platform, err := NormalizePlatform(entry.Platform)
	if err != nil {
		return ComponentManifest{}, err
	}
	manifest := ComponentManifest{
		SchemaVersion:      ComponentManifestVersion,
		Component:          UpstreamPatchComponentID,
		Platform:           platform,
		Version:            entry.Tag,
		Tag:                entry.Tag,
		PayloadSHA256:      entry.Asset.SHA256,
		OwnedFiles:         ownedFiles,
		GeneratedFiles:     generatedFiles,
		CreatedDirectories: created,
		Backups:            append([]ManifestBackup(nil), tx.backups...),
		Dependencies:       []string{},
		Enabled:            true,
		LegacyAdopted:      tx.hasPrior && tx.prior.LegacyAdopted,
	}
	if err := ValidateComponentManifest(manifest); err != nil {
		return ComponentManifest{}, err
	}
	return manifest, nil
}

func commitManagedInstall(stateDir, csgo string, entry CatalogEntry, tx *componentTransaction, createdDirs map[string]bool) error {
	if stateDir == "" {
		return nil
	}
	if tx == nil {
		return errors.New("missing component transaction")
	}
	manifest, err := buildUpstreamManifest(csgo, entry, tx, createdDirs)
	if err != nil {
		return err
	}
	if err := CheckComponentOwnership(stateDir, manifest); err != nil {
		return err
	}
	return SaveComponentManifest(stateDir, manifest)
}
