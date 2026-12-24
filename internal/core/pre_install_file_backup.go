package core

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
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

const (
	preInstallFileBackupPrefix        = "pre-install-file-backup-"
	preInstallFileBackupManifestName  = "pre-install-file-backup-manifest.json"
	preInstallFileBackupTimestampFmt  = "20060102T150405.000000000Z"
	preInstallFileBackupRetentionKeep = 3
)

type PreInstallFileBackupListing struct {
	Count  int    `json:"count"`
	Latest string `json:"latest"`
	Dir    string `json:"dir"`
}

type preInstallFileBackupManifest struct {
	Files []preInstallFileBackupManifestFile `json:"files"`
}

type preInstallFileBackupManifestFile struct {
	Path   string `json:"path"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

type preInstallFileBackupFile struct {
	path   string
	data   []byte
	size   int64
	sha256 string
}

func preInstallFileBackupDir() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "com.cs2botimprover.panel", "backups", "upstream"), nil
}

func isBinaryPatchPath(rel string) bool {
	switch strings.ToLower(path.Ext(rel)) {
	case ".dll", ".exe", ".pdb", ".so":
		return true
	default:
		return false
	}
}

func sanitizePreInstallFileBackupTag(tag string) string {
	if tag == "" {
		return "unknown"
	}
	var b strings.Builder
	for _, r := range tag {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '.', r == '_', r == '-':
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	if b.Len() == 0 {
		return "unknown"
	}
	return b.String()
}

func backupPreInstallFiles(csgo string, entry CatalogEntry, installedEntry *CatalogEntry) (PatchInstallResult, error) {
	result, err := createPreInstallFileBackup(csgo, entry, installedEntry)
	if err != nil {
		return PatchInstallResult{}, fmt.Errorf("pre-install file backup: %w", err)
	}
	return result, nil
}

func createPreInstallFileBackup(csgo string, entry CatalogEntry, installedEntry *CatalogEntry) (PatchInstallResult, error) {
	baseline := entry
	if installedEntry != nil {
		baseline = *installedEntry
	}
	baseByPath := make(map[string]CatalogFile, len(baseline.Files))
	for _, f := range baseline.Files {
		baseByPath[strings.ToLower(f.Path)] = f
	}

	files := make([]preInstallFileBackupFile, 0)
	for _, f := range entry.Files {
		if isBinaryPatchPath(f.Path) {
			continue
		}
		target := filepath.Join(csgo, filepath.FromSlash(f.Path))
		info, err := os.Stat(target)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return PatchInstallResult{}, fmt.Errorf("stat patch file for backup: %w", err)
		}
		if !info.Mode().IsRegular() {
			return PatchInstallResult{}, fmt.Errorf("patch file is not regular: %s", f.Path)
		}
		data, err := os.ReadFile(target)
		if err != nil {
			return PatchInstallResult{}, fmt.Errorf("read patch file for backup: %w", err)
		}
		sum := sha256.Sum256(data)
		digest := hex.EncodeToString(sum[:])
		if base, ok := baseByPath[strings.ToLower(f.Path)]; ok && int64(len(data)) == base.Size && digest == base.SHA256 {
			continue
		}
		files = append(files, preInstallFileBackupFile{
			path:   f.Path,
			data:   data,
			size:   int64(len(data)),
			sha256: digest,
		})
	}
	if len(files) == 0 {
		return PatchInstallResult{}, nil
	}
	sort.Slice(files, func(i, j int) bool { return files[i].path < files[j].path })

	dir, err := preInstallFileBackupDir()
	if err != nil {
		return PatchInstallResult{}, fmt.Errorf("resolve pre-install file backup directory: %w", err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return PatchInstallResult{}, fmt.Errorf("create pre-install file backup directory: %w", err)
	}

	oldTag := "unknown"
	if installedEntry != nil && installedEntry.Tag != "" {
		oldTag = installedEntry.Tag
	}
	now := time.Now().UTC()
	baseName := preInstallFileBackupPrefix + now.Format(preInstallFileBackupTimestampFmt) + "-" + sanitizePreInstallFileBackupTag(oldTag) + "-" + sanitizePreInstallFileBackupTag(entry.Tag) + ".zip"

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
			return PatchInstallResult{}, fmt.Errorf("create pre-install file backup archive: %w", err)
		}
		archivePath = candidate
		out = f
		break
	}
	err = writePreInstallFileBackupArchive(out, now, files)
	if err != nil {
		_ = out.Close()
		_ = os.Remove(archivePath)
		return PatchInstallResult{}, err
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(archivePath)
		return PatchInstallResult{}, fmt.Errorf("close pre-install file backup archive: %w", err)
	}

	if err := cleanupOldPreInstallFileBackups(dir); err != nil {
		log.Printf("cleanup pre-install file backups: %v", err)
	}
	return PatchInstallResult{BackupCount: len(files), BackupDir: dir}, nil
}

func writePreInstallFileBackupArchive(out *os.File, modified time.Time, files []preInstallFileBackupFile) error {
	zw := zip.NewWriter(out)
	manifest := preInstallFileBackupManifest{Files: make([]preInstallFileBackupManifestFile, 0, len(files))}
	for _, f := range files {
		header := &zip.FileHeader{Name: f.path, Method: zip.Deflate, Modified: modified}
		w, err := zw.CreateHeader(header)
		if err != nil {
			return fmt.Errorf("create pre-install file backup entry: %w", err)
		}
		if _, err := w.Write(f.data); err != nil {
			return fmt.Errorf("write pre-install file backup entry: %w", err)
		}
		manifest.Files = append(manifest.Files, preInstallFileBackupManifestFile{
			Path:   f.path,
			Size:   f.size,
			SHA256: f.sha256,
		})
	}
	manifestData, err := json.Marshal(manifest)
	if err != nil {
		return err
	}
	header := &zip.FileHeader{Name: preInstallFileBackupManifestName, Method: zip.Deflate, Modified: modified}
	w, err := zw.CreateHeader(header)
	if err != nil {
		return fmt.Errorf("create pre-install file backup manifest: %w", err)
	}
	if _, err := w.Write(manifestData); err != nil {
		return fmt.Errorf("write pre-install file backup manifest: %w", err)
	}
	if err := zw.Close(); err != nil {
		return fmt.Errorf("finish pre-install file backup archive: %w", err)
	}
	return nil
}

func isPreInstallFileBackupArchiveName(name string) bool {
	return strings.HasPrefix(name, preInstallFileBackupPrefix) && strings.HasSuffix(name, ".zip")
}

func preInstallFileBackupArchiveTimestamp(name string) time.Time {
	rest := strings.TrimPrefix(name, preInstallFileBackupPrefix)
	sep := strings.IndexByte(rest, '-')
	if sep < 0 {
		return time.Time{}
	}
	ts, err := time.Parse(preInstallFileBackupTimestampFmt, rest[:sep])
	if err != nil {
		return time.Time{}
	}
	return ts
}

func sortPreInstallFileBackupNamesNewestFirst(names []string) {
	sort.Slice(names, func(i, j int) bool {
		ti := preInstallFileBackupArchiveTimestamp(names[i])
		tj := preInstallFileBackupArchiveTimestamp(names[j])
		if !ti.Equal(tj) {
			return ti.After(tj)
		}
		return names[i] > names[j]
	})
}

func cleanupOldPreInstallFileBackups(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if isPreInstallFileBackupArchiveName(entry.Name()) {
			names = append(names, entry.Name())
		}
	}
	sortPreInstallFileBackupNamesNewestFirst(names)
	if len(names) <= preInstallFileBackupRetentionKeep {
		return nil
	}
	var errs []error
	for _, name := range names[preInstallFileBackupRetentionKeep:] {
		if err := os.Remove(filepath.Join(dir, name)); err != nil {
			errs = append(errs, fmt.Errorf("remove %s: %w", name, err))
		}
	}
	return errors.Join(errs...)
}

func ListPreInstallFileBackups() (PreInstallFileBackupListing, error) {
	var listing PreInstallFileBackupListing
	dir, err := preInstallFileBackupDir()
	if err != nil {
		return listing, err
	}
	listing.Dir = dir
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return listing, nil
	}
	if err != nil {
		return listing, err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !isPreInstallFileBackupArchiveName(entry.Name()) {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			return listing, err
		}
		if !info.Mode().IsRegular() {
			continue
		}
		names = append(names, entry.Name())
	}
	sortPreInstallFileBackupNamesNewestFirst(names)
	listing.Count = len(names)
	if len(names) > 0 {
		listing.Latest = names[0]
	}
	return listing, nil
}
