package core

import (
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
	ComponentManifestVersion        = 1
	UpstreamPatchComponentID        = "upstream-patch"
	ManifestBackupKindModifiedOwned = "modified-owned"
)

var (
	ErrInvalidComponentManifest   = errors.New("invalid component manifest")
	ErrComponentOwnershipConflict = errors.New("component file ownership conflict")
	ErrComponentLocked            = errors.New("another component operation is already running")
)

type ManifestFile struct {
	Path   string `json:"path"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

type ManifestBackup struct {
	Path   string `json:"path"`
	Backup string `json:"backup"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
	Kind   string `json:"kind,omitempty"`
}

type ComponentManifest struct {
	SchemaVersion      int              `json:"schema_version"`
	Component          string           `json:"component"`
	Platform           string           `json:"platform"`
	Version            string           `json:"version"`
	Tag                string           `json:"tag,omitempty"`
	PayloadSHA256      string           `json:"payload_sha256"`
	OwnedFiles         []ManifestFile   `json:"owned_files"`
	GeneratedFiles     []ManifestFile   `json:"generated_files"`
	CreatedDirectories []string         `json:"created_directories"`
	Backups            []ManifestBackup `json:"backups"`
	Dependencies       []string         `json:"dependencies"`
	Enabled            bool             `json:"enabled"`
	LegacyAdopted      bool             `json:"legacy_adopted"`
}

func ComponentDir(stateDir, component string) string {
	return filepath.Join(stateDir, "components", component)
}

func ComponentManifestPath(stateDir, component string) string {
	return filepath.Join(ComponentDir(stateDir, component), "manifest.json")
}

func ComponentBackupDir(stateDir, component string) string {
	return filepath.Join(ComponentDir(stateDir, component), "backups")
}

func componentLockPath(stateDir string) string {
	return filepath.Join(stateDir, "components", "lock")
}

func ValidateComponentManifest(m ComponentManifest) error {
	if m.SchemaVersion != ComponentManifestVersion {
		return fmt.Errorf("%w: unsupported schema version %d", ErrInvalidComponentManifest, m.SchemaVersion)
	}
	if err := ValidateRelativePath(m.Component); err != nil || strings.Contains(m.Component, "/") {
		return fmt.Errorf("%w: invalid component %q", ErrInvalidComponentManifest, m.Component)
	}
	if m.Platform == "" {
		return fmt.Errorf("%w: platform is required", ErrInvalidComponentManifest)
	}
	platform, err := NormalizePlatform(m.Platform)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidComponentManifest, err)
	}
	if platform != m.Platform {
		return fmt.Errorf("%w: platform %q is not normalized", ErrInvalidComponentManifest, m.Platform)
	}
	if strings.TrimSpace(m.Version) == "" {
		return fmt.Errorf("%w: version is required", ErrInvalidComponentManifest)
	}
	if !isSHA256(m.PayloadSHA256) {
		return fmt.Errorf("%w: invalid payload checksum", ErrInvalidComponentManifest)
	}
	if err := validateManifestFiles("owned", m.OwnedFiles); err != nil {
		return err
	}
	if err := validateManifestFiles("generated", m.GeneratedFiles); err != nil {
		return err
	}
	if err := validateRelativePaths("created directory", m.CreatedDirectories); err != nil {
		return err
	}
	seenPaths := map[string]bool{}
	seenBackups := map[string]bool{}
	for _, b := range m.Backups {
		if err := ValidateRelativePath(b.Path); err != nil {
			return fmt.Errorf("%w: unsafe backup target %q: %v", ErrInvalidComponentManifest, b.Path, err)
		}
		if err := ValidateRelativePath(b.Backup); err != nil {
			return fmt.Errorf("%w: unsafe backup path %q: %v", ErrInvalidComponentManifest, b.Backup, err)
		}
		if b.Kind != "" && b.Kind != ManifestBackupKindModifiedOwned {
			return fmt.Errorf("%w: invalid backup kind %q for %q", ErrInvalidComponentManifest, b.Kind, b.Path)
		}
		pathKey := strings.ToLower(b.Path) + "\x00" + b.Kind
		if seenPaths[pathKey] {
			return fmt.Errorf("%w: duplicate backup target %q", ErrInvalidComponentManifest, b.Path)
		}
		seenPaths[pathKey] = true
		backupKey := strings.ToLower(b.Backup)
		if seenBackups[backupKey] {
			return fmt.Errorf("%w: duplicate backup path %q", ErrInvalidComponentManifest, b.Backup)
		}
		seenBackups[backupKey] = true
		if b.Size < 0 {
			return fmt.Errorf("%w: invalid backup size for %q", ErrInvalidComponentManifest, b.Path)
		}
		if b.SHA256 != "" && !isSHA256(b.SHA256) {
			return fmt.Errorf("%w: invalid backup checksum for %q", ErrInvalidComponentManifest, b.Path)
		}
	}
	seenDeps := map[string]bool{}
	for _, dep := range m.Dependencies {
		if err := ValidateRelativePath(dep); err != nil || strings.Contains(dep, "/") {
			return fmt.Errorf("%w: invalid dependency %q", ErrInvalidComponentManifest, dep)
		}
		if dep == m.Component {
			return fmt.Errorf("%w: component depends on itself", ErrInvalidComponentManifest)
		}
		if seenDeps[dep] {
			return fmt.Errorf("%w: duplicate dependency %q", ErrInvalidComponentManifest, dep)
		}
		seenDeps[dep] = true
	}
	return nil
}

func validateManifestFiles(kind string, files []ManifestFile) error {
	seen := map[string]bool{}
	for _, f := range files {
		if err := ValidateRelativePath(f.Path); err != nil {
			return fmt.Errorf("%w: unsafe %s path %q: %v", ErrInvalidComponentManifest, kind, f.Path, err)
		}
		key := strings.ToLower(f.Path)
		if seen[key] {
			return fmt.Errorf("%w: duplicate %s path %q", ErrInvalidComponentManifest, kind, f.Path)
		}
		seen[key] = true
		if f.Size < 0 {
			return fmt.Errorf("%w: invalid %s size for %q", ErrInvalidComponentManifest, kind, f.Path)
		}
		if !isSHA256(f.SHA256) {
			return fmt.Errorf("%w: invalid %s checksum for %q", ErrInvalidComponentManifest, kind, f.Path)
		}
	}
	return nil
}

func validateRelativePaths(kind string, paths []string) error {
	seen := map[string]bool{}
	for _, p := range paths {
		if err := ValidateRelativePath(p); err != nil {
			return fmt.Errorf("%w: unsafe %s %q: %v", ErrInvalidComponentManifest, kind, p, err)
		}
		key := strings.ToLower(p)
		if seen[key] {
			return fmt.Errorf("%w: duplicate %s %q", ErrInvalidComponentManifest, kind, p)
		}
		seen[key] = true
	}
	return nil
}

func LoadComponentManifest(stateDir, component string) (ComponentManifest, bool, error) {
	if err := ValidateRelativePath(component); err != nil || strings.Contains(component, "/") {
		return ComponentManifest{}, false, fmt.Errorf("%w: invalid component %q", ErrInvalidComponentManifest, component)
	}
	data, err := os.ReadFile(ComponentManifestPath(stateDir, component))
	if errors.Is(err, os.ErrNotExist) {
		return ComponentManifest{}, false, nil
	}
	if err != nil {
		return ComponentManifest{}, false, err
	}
	var m ComponentManifest
	if err := json.Unmarshal(data, &m); err != nil {
		return ComponentManifest{}, false, fmt.Errorf("%w: %v", ErrInvalidComponentManifest, err)
	}
	classifyLegacyModifiedBackups(&m)
	if err := ValidateComponentManifest(m); err != nil {
		return ComponentManifest{}, false, err
	}
	return m, true, nil
}

func classifyLegacyModifiedBackups(m *ComponentManifest) {
	if len(m.CreatedDirectories) == 0 || len(m.Backups) == 0 {
		return
	}
	created := make(map[string]bool, len(m.CreatedDirectories))
	for _, rel := range m.CreatedDirectories {
		created[strings.ToLower(rel)] = true
	}
	for i := range m.Backups {
		if m.Backups[i].Kind != "" {
			continue
		}
		for dir := path.Dir(m.Backups[i].Path); dir != "." && dir != "/" && dir != ""; dir = path.Dir(dir) {
			if created[strings.ToLower(dir)] {
				m.Backups[i].Kind = ManifestBackupKindModifiedOwned
				break
			}
		}
	}
}

func ListComponentManifests(stateDir string) ([]ComponentManifest, error) {
	entries, err := os.ReadDir(filepath.Join(stateDir, "components"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var manifests []ComponentManifest
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		m, ok, err := LoadComponentManifest(stateDir, entry.Name())
		if err != nil {
			return nil, err
		}
		if ok {
			manifests = append(manifests, m)
		}
	}
	sort.Slice(manifests, func(i, j int) bool {
		return manifests[i].Component < manifests[j].Component
	})
	return manifests, nil
}

func SaveComponentManifest(stateDir string, m ComponentManifest) error {
	if err := ValidateComponentManifest(m); err != nil {
		return err
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return WriteFileAtomic(ComponentManifestPath(stateDir, m.Component), data, 0o644)
}

func CheckComponentOwnership(stateDir string, m ComponentManifest) error {
	if err := ValidateComponentManifest(m); err != nil {
		return err
	}
	owned := map[string]string{}
	for _, f := range m.OwnedFiles {
		owned[strings.ToLower(f.Path)] = f.Path
	}
	for _, f := range m.GeneratedFiles {
		owned[strings.ToLower(f.Path)] = f.Path
	}
	manifests, err := ListComponentManifests(stateDir)
	if err != nil {
		return err
	}
	for _, other := range manifests {
		if other.Component == m.Component {
			continue
		}
		theirs := map[string]string{}
		for _, f := range other.OwnedFiles {
			theirs[strings.ToLower(f.Path)] = f.Path
		}
		for _, f := range other.GeneratedFiles {
			theirs[strings.ToLower(f.Path)] = f.Path
		}
		keys := make([]string, 0, len(owned))
		for key := range owned {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			if otherPath, exists := theirs[key]; exists {
				return fmt.Errorf("%w: %s overlaps %s owned by %s", ErrComponentOwnershipConflict, owned[key], otherPath, other.Component)
			}
		}
	}
	return nil
}

func CheckComponentTargetOwnership(stateDir, component string, targets []string) error {
	seen := map[string]bool{}
	for _, rel := range targets {
		if seen[strings.ToLower(rel)] {
			return fmt.Errorf("duplicate component target %q", rel)
		}
		seen[strings.ToLower(rel)] = true
	}
	manifests, err := ListComponentManifests(stateDir)
	if err != nil {
		return err
	}
	for _, other := range manifests {
		if other.Component == component {
			continue
		}
		theirs := map[string]string{}
		for _, f := range other.OwnedFiles {
			theirs[strings.ToLower(f.Path)] = f.Path
		}
		for _, f := range other.GeneratedFiles {
			theirs[strings.ToLower(f.Path)] = f.Path
		}
		for _, rel := range targets {
			if otherPath, exists := theirs[strings.ToLower(rel)]; exists {
				return fmt.Errorf("%w: %s overlaps %s owned by %s", ErrComponentOwnershipConflict, rel, otherPath, other.Component)
			}
		}
	}
	return nil
}

type componentLock struct {
	path string
}

func acquireComponentLock(stateDir string) (*componentLock, error) {
	lockPath := componentLockPath(stateDir)
	if err := os.MkdirAll(filepath.Dir(lockPath), 0o755); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(lockPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, os.ErrExist) {
		return nil, ErrComponentLocked
	}
	if err != nil {
		return nil, err
	}
	if err := f.Close(); err != nil {
		return nil, errors.Join(err, os.Remove(lockPath))
	}
	return &componentLock{path: lockPath}, nil
}

func (l *componentLock) release() error {
	if l == nil {
		return nil
	}
	err := os.Remove(l.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

func fileChecksum(filePath string) (int64, string, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return 0, "", err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return 0, "", err
	}
	return n, hex.EncodeToString(h.Sum(nil)), nil
}
