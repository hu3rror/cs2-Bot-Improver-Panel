package core

import (
	"crypto/ed25519"
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"path"
	"sort"
	"strconv"
	"strings"
)

const CatalogVersion = 1

const catalogPublicKeyBase64 = "h+RcmdyEv+FRJkhRdFo50AEk84MiRPJIXZI0uj47kIg="

type Catalog struct {
	Version int            `json:"version"`
	Entries []CatalogEntry `json:"entries"`
}

type CatalogEntry struct {
	Tag          string        `json:"tag"`
	Platform     string        `json:"platform,omitempty"`
	Asset        CatalogAsset  `json:"asset"`
	ArchiveRoot  string        `json:"archive_root,omitempty"`
	Files        []CatalogFile `json:"files"`
	Markers      []CatalogFile `json:"markers"`
	IgnoredFiles []string      `json:"ignored_files,omitempty"`
	ArchiveOnly  []string      `json:"archive_only,omitempty"`
	Ignore       []string      `json:"ignore,omitempty"`
	Probes       []Probe       `json:"probes"`
	Verification Verification  `json:"verification"`
}

const (
	PlatformWindows = "windows"
	PlatformLinux   = "linux"
)

func NormalizePlatform(platform string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(platform)) {
	case "", PlatformWindows:
		return PlatformWindows, nil
	case PlatformLinux:
		return PlatformLinux, nil
	default:
		return "", fmt.Errorf("unsupported platform %q", platform)
	}
}

func (e CatalogEntry) IgnoredPaths() []string {
	seen := map[string]bool{}
	var out []string
	for _, group := range [][]string{e.IgnoredFiles, e.ArchiveOnly, e.Ignore} {
		for _, p := range group {
			if !seen[p] {
				seen[p] = true
				out = append(out, p)
			}
		}
	}
	return out
}

func normalizeEntry(e *CatalogEntry) error {
	platform, err := NormalizePlatform(e.Platform)
	if err != nil {
		return err
	}
	e.Platform = platform
	e.IgnoredFiles = e.IgnoredPaths()
	e.ArchiveOnly = nil
	e.Ignore = nil
	return nil
}

func normalizeCatalog(c *Catalog) error {
	for i := range c.Entries {
		if err := normalizeEntry(&c.Entries[i]); err != nil {
			return err
		}
	}
	return nil
}

type CatalogAsset struct {
	Name   string `json:"name"`
	URL    string `json:"url"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

type CatalogFile struct {
	Path   string `json:"path"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

type Probe struct {
	Name             string `json:"name"`
	Module           string `json:"module"`
	Pattern          string `json:"pattern"`
	ExpectedOriginal string `json:"expected_original,omitempty"`
	Patch            string `json:"patch,omitempty"`
	Offset           int    `json:"offset,omitempty"`
}

type Verification struct {
	BuildID        string `json:"build_id"`
	PatchVersion   string `json:"patch_version,omitempty"`
	SourceRevision string `json:"source_revision,omitempty"`
	ProbeSetSHA256 string `json:"probe_set_sha256"`
}

//go:embed catalog_seed.json
var seedCatalogJSON []byte

func SeedCatalog() (Catalog, error) {
	var c Catalog
	if err := json.Unmarshal(seedCatalogJSON, &c); err != nil {
		return Catalog{}, fmt.Errorf("load seed catalog: %w", err)
	}
	if err := normalizeCatalog(&c); err != nil {
		return Catalog{}, fmt.Errorf("seed catalog: %w", err)
	}
	if err := ValidateCatalog(c); err != nil {
		return Catalog{}, fmt.Errorf("seed catalog: %w", err)
	}
	return c, nil
}

func ParseCatalog(data []byte) (Catalog, error) {
	var c Catalog
	if err := json.Unmarshal(data, &c); err != nil {
		return Catalog{}, fmt.Errorf("parse catalog: %w", err)
	}
	if err := normalizeCatalog(&c); err != nil {
		return Catalog{}, err
	}
	if err := ValidateCatalog(c); err != nil {
		return Catalog{}, err
	}
	return c, nil
}

func MarshalCatalog(c Catalog) ([]byte, error) {
	if err := normalizeCatalog(&c); err != nil {
		return nil, err
	}
	if err := ValidateCatalog(c); err != nil {
		return nil, err
	}
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

func ValidateCatalog(c Catalog) error {
	if c.Version != CatalogVersion {
		return fmt.Errorf("unsupported catalog version %d", c.Version)
	}
	if len(c.Entries) == 0 {
		return errors.New("catalog has no entries")
	}
	seen := map[string]bool{}
	for _, e := range c.Entries {
		platform, err := NormalizePlatform(e.Platform)
		if err != nil {
			return fmt.Errorf("%s: %w", e.Tag, err)
		}
		if err := validateCatalogEntry(e); err != nil {
			return err
		}
		key := strings.ToLower(e.Tag) + "\x00" + platform
		if seen[key] {
			return fmt.Errorf("duplicate catalog tag %q for platform %q", e.Tag, platform)
		}
		seen[key] = true
	}
	return nil
}

func validateCatalogEntry(e CatalogEntry) error {
	if strings.TrimSpace(e.Tag) == "" {
		return errors.New("catalog entry has no tag")
	}
	if strings.TrimSpace(e.Asset.Name) == "" {
		return fmt.Errorf("%s: asset name is empty", e.Tag)
	}
	u, err := url.Parse(e.Asset.URL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("%s: invalid asset URL", e.Tag)
	}
	if e.Asset.Size <= 0 || !isSHA256(e.Asset.SHA256) {
		return fmt.Errorf("%s: invalid asset size or hash", e.Tag)
	}
	if e.ArchiveRoot != "" {
		root := strings.TrimSuffix(e.ArchiveRoot, "/")
		if err := ValidateRelativePath(root); err != nil {
			return fmt.Errorf("%s: invalid archive root: %w", e.Tag, err)
		}
	}
	if len(e.Files) == 0 {
		return fmt.Errorf("%s: catalog entry has no files", e.Tag)
	}
	seenPaths := map[string]CatalogFile{}
	for _, f := range e.Files {
		if err := validateCatalogFile(f); err != nil {
			return fmt.Errorf("%s: %w", e.Tag, err)
		}
		key := strings.ToLower(f.Path)
		if _, exists := seenPaths[key]; exists {
			return fmt.Errorf("%s: duplicate file %q", e.Tag, f.Path)
		}
		seenPaths[key] = f
	}
	seenIgnored := map[string]bool{}
	for _, ignored := range e.IgnoredPaths() {
		if err := ValidateRelativePath(ignored); err != nil {
			return fmt.Errorf("%s: invalid ignored file %q: %w", e.Tag, ignored, err)
		}
		key := strings.ToLower(ignored)
		if seenIgnored[key] {
			return fmt.Errorf("%s: duplicate ignored file %q", e.Tag, ignored)
		}
		if _, exists := seenPaths[key]; exists {
			return fmt.Errorf("%s: ignored file %q is also cataloged", e.Tag, ignored)
		}
		seenIgnored[key] = true
	}
	if len(e.Markers) == 0 {
		return fmt.Errorf("%s: catalog entry has no markers", e.Tag)
	}
	seenMarkers := map[string]bool{}
	for _, f := range e.Markers {
		if err := validateCatalogFile(f); err != nil {
			return fmt.Errorf("%s: marker %w", e.Tag, err)
		}
		file, exists := seenPaths[strings.ToLower(f.Path)]
		if !exists {
			return fmt.Errorf("%s: marker %q is not in archive files", e.Tag, f.Path)
		}
		if file.Path != f.Path || file.Size != f.Size || file.SHA256 != f.SHA256 {
			return fmt.Errorf("%s: marker %q does not match its archive file", e.Tag, f.Path)
		}
		if seenMarkers[strings.ToLower(f.Path)] {
			return fmt.Errorf("%s: duplicate marker %q", e.Tag, f.Path)
		}
		seenMarkers[strings.ToLower(f.Path)] = true
	}
	if strings.TrimSpace(e.Verification.BuildID) == "" {
		return fmt.Errorf("%s: build id is empty", e.Tag)
	}
	if len(e.Probes) == 0 {
		return fmt.Errorf("%s: catalog entry has no probes", e.Tag)
	}
	seenProbes := map[string]bool{}
	for _, p := range e.Probes {
		if err := validateProbe(p); err != nil {
			return fmt.Errorf("%s: %w", e.Tag, err)
		}
		key := strings.ToLower(p.Name)
		if seenProbes[key] {
			return fmt.Errorf("%s: duplicate probe %q", e.Tag, p.Name)
		}
		seenProbes[key] = true
	}
	wantHash := ProbeSetHash(e.Probes)
	if e.Verification.ProbeSetSHA256 != wantHash {
		return fmt.Errorf("%s: probe set hash mismatch", e.Tag)
	}
	return nil
}

func validateCatalogFile(f CatalogFile) error {
	if err := ValidateRelativePath(f.Path); err != nil {
		return fmt.Errorf("invalid file path %q: %w", f.Path, err)
	}
	if f.Size < 0 || !isSHA256(f.SHA256) {
		return fmt.Errorf("invalid file size or hash for %q", f.Path)
	}
	return nil
}

func validateProbe(p Probe) error {
	if strings.TrimSpace(p.Name) == "" {
		return errors.New("probe has no name")
	}
	switch p.Module {
	case "server.dll", "engine2.dll", "libserver.so", "libengine2.so":
	default:
		return fmt.Errorf("probe %q uses unsupported module %q", p.Name, p.Module)
	}
	pat, err := ParseSignaturePattern(p.Pattern)
	if err != nil {
		return fmt.Errorf("probe %q pattern: %w", p.Name, err)
	}
	if len(pat) == 0 {
		return fmt.Errorf("probe %q has empty pattern", p.Name)
	}
	if _, _, err := pat.anchor(); err != nil {
		return fmt.Errorf("probe %q pattern: %w", p.Name, err)
	}
	hasOriginal := strings.TrimSpace(p.ExpectedOriginal) != ""
	hasPatch := strings.TrimSpace(p.Patch) != ""
	if hasOriginal != hasPatch {
		return fmt.Errorf("probe %q must set both expected_original and patch", p.Name)
	}
	if hasOriginal {
		orig, err := ParseSignaturePattern(p.ExpectedOriginal)
		if err != nil {
			return fmt.Errorf("probe %q expected_original: %w", p.Name, err)
		}
		if _, _, err := orig.anchor(); err != nil {
			return fmt.Errorf("probe %q expected_original: %w", p.Name, err)
		}
		patch, err := ParseSignaturePattern(p.Patch)
		if err != nil {
			return fmt.Errorf("probe %q patch: %w", p.Name, err)
		}
		if len(orig) == 0 || len(orig) != len(patch) {
			return fmt.Errorf("probe %q patch length does not match expected_original", p.Name)
		}
		if p.Offset < 0 {
			return fmt.Errorf("probe %q has negative offset", p.Name)
		}
	} else if p.Offset != 0 {
		return fmt.Errorf("probe %q has offset without patch", p.Name)
	}
	return nil
}

func ValidateRelativePath(rel string) error {
	if rel == "" || strings.ContainsRune(rel, '\\') || strings.ContainsRune(rel, 0) {
		return errors.New("empty or invalid path separator")
	}
	if strings.HasPrefix(rel, "/") {
		return errors.New("absolute path")
	}
	clean := path.Clean(rel)
	if clean != rel || clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return errors.New("path traversal")
	}
	for _, seg := range strings.Split(rel, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return errors.New("invalid path segment")
		}
		if strings.ContainsRune(seg, ':') {
			return errors.New("drive or alternate stream path")
		}
	}
	return nil
}

func isSHA256(s string) bool {
	if len(s) != sha256.Size*2 {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil
}

func MergeCatalogs(base, update Catalog) (Catalog, error) {
	entries := map[string]CatalogEntry{}
	order := map[string]bool{}
	for _, c := range []Catalog{base, update} {
		if c.Version == 0 && len(c.Entries) == 0 {
			continue
		}
		if err := ValidateCatalog(c); err != nil {
			return Catalog{}, err
		}
		for _, e := range c.Entries {
			if err := normalizeEntry(&e); err != nil {
				return Catalog{}, err
			}
			key := strings.ToLower(e.Tag) + "\x00" + e.Platform
			entries[key] = e
			order[key] = true
		}
	}
	out := Catalog{Version: CatalogVersion}
	for key := range order {
		out.Entries = append(out.Entries, entries[key])
	}
	sort.Slice(out.Entries, func(i, j int) bool {
		cmp := compareTags(out.Entries[i].Tag, out.Entries[j].Tag)
		if cmp != 0 {
			return cmp > 0
		}
		left := strings.ToLower(out.Entries[i].Tag) + "\x00" + out.Entries[i].Platform
		right := strings.ToLower(out.Entries[j].Tag) + "\x00" + out.Entries[j].Platform
		return left < right
	})
	if len(out.Entries) == 0 {
		return Catalog{}, errors.New("catalog has no entries")
	}
	if err := ValidateCatalog(out); err != nil {
		return Catalog{}, err
	}
	return out, nil
}

func compareTags(a, b string) int {
	parse := func(s string) []int {
		s = strings.TrimPrefix(strings.TrimSpace(s), "v")
		if i := strings.IndexAny(s, "-+"); i >= 0 {
			s = s[:i]
		}
		parts := strings.Split(s, ".")
		out := make([]int, len(parts))
		for i, p := range parts {
			n, err := strconv.Atoi(p)
			if err != nil {
				return nil
			}
			out[i] = n
		}
		return out
	}
	pa, pb := parse(a), parse(b)
	if len(pa) == 0 || len(pb) == 0 {
		return strings.Compare(a, b)
	}
	for i := 0; i < len(pa) || i < len(pb); i++ {
		va, vb := 0, 0
		if i < len(pa) {
			va = pa[i]
		}
		if i < len(pb) {
			vb = pb[i]
		}
		if va < vb {
			return -1
		}
		if va > vb {
			return 1
		}
	}
	return 0
}

func ProbeSetHash(probes []Probe) string {
	sorted := append([]Probe(nil), probes...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Name < sorted[j].Name })
	b, _ := json.Marshal(sorted)
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func SignCatalog(data []byte, priv ed25519.PrivateKey) ([]byte, error) {
	if len(priv) != ed25519.PrivateKeySize {
		return nil, errors.New("invalid Ed25519 private key")
	}
	sig := ed25519.Sign(priv, data)
	out := base64.StdEncoding.EncodeToString(sig) + "\n"
	return []byte(out), nil
}

func VerifyCatalog(data, sig []byte, pub ed25519.PublicKey) (Catalog, error) {
	if len(pub) != ed25519.PublicKeySize {
		return Catalog{}, errors.New("invalid Ed25519 public key")
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(sig)))
	if err != nil {
		return Catalog{}, fmt.Errorf("decode catalog signature: %w", err)
	}
	if len(raw) != ed25519.SignatureSize || !ed25519.Verify(pub, data, raw) {
		return Catalog{}, errors.New("invalid catalog signature")
	}
	return ParseCatalog(data)
}
