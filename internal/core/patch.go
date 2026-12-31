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
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

var (
	ErrCS2Running                    = errors.New("close Counter-Strike 2 before installing the upstream patch")
	ErrPatchNotCompatible            = errors.New("upstream patch is not verified for this CS2 build")
	ErrBotsModeRequiresUpstreamPatch = errors.New("install the upstream patch before switching to Bot mode")
)

var upstreamCS2Running = CS2Running

type ArchiveInspection struct {
	ArchiveRoot  string        `json:"archive_root"`
	Files        []CatalogFile `json:"files"`
	Markers      []CatalogFile `json:"markers"`
	IgnoredFiles []string      `json:"ignored_files,omitempty"`
	Probes       []Probe       `json:"probes"`
}

type zipFile struct {
	name string
	rel  string
	size int64
}

func normalizeZipName(name string) (string, error) {
	name = strings.ReplaceAll(name, "\\", "/")
	if strings.HasSuffix(name, "/") {
		name = strings.TrimSuffix(name, "/")
	}
	if err := ValidateRelativePath(name); err != nil {
		return "", fmt.Errorf("unsafe archive path %q: %w", name, err)
	}
	return name, nil
}

func isMarkerFile(rel string) bool {
	return isMarkerFileForPlatform(rel, PlatformWindows)
}

func isMarkerFileForPlatform(rel, platform string) bool {
	lower := strings.ToLower(rel)
	switch platform {
	case PlatformLinux:
		for _, prefix := range []string{"addons/botcontroller/bin/linuxsteamrt64/", "addons/bothider/bin/linuxsteamrt64/", "addons/botvision/bin/linuxsteamrt64/", "addons/metamod/bin/linuxsteamrt64/"} {
			if strings.HasPrefix(lower, prefix) && strings.HasSuffix(lower, ".so") {
				return true
			}
		}
		if strings.HasPrefix(lower, "addons/counterstrikesharp/plugins/") || strings.HasPrefix(lower, "addons/counterstrikesharp/shared/") {
			return strings.HasSuffix(lower, ".dll")
		}
		return lower == "addons/counterstrikesharp/bin/linuxsteamrt64/counterstrikesharp.so"
	default:
		if !strings.HasSuffix(lower, ".dll") {
			return false
		}
		for _, prefix := range []string{"addons/botcontroller/bin/win64/", "addons/bothider/bin/win64/", "addons/botvision/bin/win64/"} {
			if strings.HasPrefix(lower, prefix) {
				return true
			}
		}
		if strings.HasPrefix(lower, "addons/counterstrikesharp/plugins/") || strings.HasPrefix(lower, "addons/counterstrikesharp/shared/") {
			return true
		}
		return lower == "addons/counterstrikesharp/bin/win64/counterstrikesharp.dll" ||
			lower == "addons/metamod/bin/win64/metamod.2.cs2.dll"
	}
}

func isIgnoredArchiveFile(rel, platform string) bool {
	return platform == PlatformLinux && rel == "Commands.txt"
}

func detectArchiveRoot(files []zipFile) (string, error) {
	return detectArchiveRootForPlatform(files, PlatformWindows)
}

func detectArchiveRootForPlatform(files []zipFile, platform string) (string, error) {
	candidates := map[string]bool{}
	addCandidate := func(root string) {
		root = strings.TrimSuffix(root, "/")
		if root == "." {
			root = ""
		}
		candidates[root] = true
	}
	for _, f := range files {
		lower := strings.ToLower(f.name)
		if path.Base(lower) == "gameinfo.gi" {
			addCandidate(path.Dir(f.name))
		}
		for _, anchor := range []string{"addons/", "cfg/"} {
			idx := strings.Index(lower, anchor)
			for idx >= 0 {
				if idx == 0 || lower[idx-1] == '/' {
					addCandidate(strings.TrimSuffix(f.name[:idx], "/"))
					break
				}
				next := strings.Index(lower[idx+1:], anchor)
				if next < 0 {
					break
				}
				idx += 1 + next
			}
		}
	}
	candidatesList := make([]string, 0, len(candidates))
	for root := range candidates {
		candidatesList = append(candidatesList, root)
	}
	sort.Slice(candidatesList, func(i, j int) bool {
		if len(candidatesList[i]) != len(candidatesList[j]) {
			return len(candidatesList[i]) > len(candidatesList[j])
		}
		return candidatesList[i] < candidatesList[j]
	})
	for _, root := range candidatesList {
		prefix := ""
		if root != "" {
			prefix = root + "/"
		}
		valid := true
		hasMarker := false
		for _, f := range files {
			if prefix != "" && !strings.HasPrefix(f.name, prefix) {
				valid = false
				break
			}
			if isMarkerFileForPlatform(strings.TrimPrefix(f.name, prefix), platform) {
				hasMarker = true
			}
		}
		if valid && hasMarker {
			return root, nil
		}
	}
	return "", errors.New("archive payload root not found")
}

func InspectArchive(archivePath string) (ArchiveInspection, error) {
	return InspectArchiveForPlatform(archivePath, PlatformWindows)
}

func InspectArchiveForPlatform(archivePath, platform string) (ArchiveInspection, error) {
	normalized, err := NormalizePlatform(platform)
	if err != nil {
		return ArchiveInspection{}, err
	}
	zr, err := zip.OpenReader(archivePath)
	if err != nil {
		return ArchiveInspection{}, fmt.Errorf("open archive: %w", err)
	}
	defer zr.Close()
	var allFiles []zipFile
	seen := map[string]bool{}
	for _, zf := range zr.File {
		if zf.Mode()&os.ModeSymlink != 0 {
			return ArchiveInspection{}, fmt.Errorf("archive contains symlink %q", zf.Name)
		}
		name, err := normalizeZipName(zf.Name)
		if err != nil {
			return ArchiveInspection{}, err
		}
		key := strings.ToLower(name)
		if seen[key] {
			return ArchiveInspection{}, fmt.Errorf("archive has duplicate path %q", name)
		}
		seen[key] = true
		if zf.FileInfo().IsDir() {
			continue
		}
		if !zf.Mode().IsRegular() {
			return ArchiveInspection{}, fmt.Errorf("archive contains non-regular file %q", zf.Name)
		}
		allFiles = append(allFiles, zipFile{name: name, size: int64(zf.UncompressedSize64)})
	}
	if len(allFiles) == 0 {
		return ArchiveInspection{}, errors.New("archive is empty")
	}
	root, err := detectArchiveRootForPlatform(allFiles, normalized)
	if err != nil {
		return ArchiveInspection{}, err
	}
	prefix := ""
	if root != "" {
		prefix = root + "/"
	}
	inspection := ArchiveInspection{ArchiveRoot: root}
	var files []zipFile
	for i := range allFiles {
		rel := strings.TrimPrefix(allFiles[i].name, prefix)
		if isIgnoredArchiveFile(rel, normalized) {
			inspection.IgnoredFiles = append(inspection.IgnoredFiles, rel)
			continue
		}
		allFiles[i].rel = rel
		files = append(files, allFiles[i])
	}
	sort.Strings(inspection.IgnoredFiles)
	sort.Slice(files, func(i, j int) bool { return files[i].rel < files[j].rel })
	zipFiles := map[string]*zip.File{}
	for _, zf := range zr.File {
		if zf.FileInfo().IsDir() {
			continue
		}
		name, _ := normalizeZipName(zf.Name)
		zipFiles[name] = zf
	}
	for i := range files {
		zf := zipFiles[files[i].name]
		rc, err := zf.Open()
		if err != nil {
			return ArchiveInspection{}, fmt.Errorf("open %s: %w", files[i].name, err)
		}
		h := sha256.New()
		n, err := io.Copy(h, rc)
		closeErr := rc.Close()
		if err != nil {
			return ArchiveInspection{}, fmt.Errorf("read %s: %w", files[i].name, err)
		}
		if closeErr != nil {
			return ArchiveInspection{}, fmt.Errorf("close %s: %w", files[i].name, closeErr)
		}
		if n != files[i].size {
			return ArchiveInspection{}, fmt.Errorf("%s size mismatch", files[i].name)
		}
		sum := hex.EncodeToString(h.Sum(nil))
		cf := CatalogFile{Path: files[i].rel, Size: n, SHA256: sum}
		inspection.Files = append(inspection.Files, cf)
		if isMarkerFileForPlatform(files[i].rel, normalized) {
			inspection.Markers = append(inspection.Markers, cf)
		}
	}
	if len(inspection.Markers) == 0 {
		return ArchiveInspection{}, errors.New("archive has no marker files")
	}
	var probes []Probe
	for _, f := range files {
		if !isGamedataFile(f.rel) {
			continue
		}
		zf := zipFiles[f.name]
		rc, err := zf.Open()
		if err != nil {
			return ArchiveInspection{}, fmt.Errorf("open %s: %w", f.name, err)
		}
		data, err := io.ReadAll(io.LimitReader(rc, 4<<20))
		closeErr := rc.Close()
		if err != nil {
			return ArchiveInspection{}, fmt.Errorf("read %s: %w", f.rel, err)
		}
		if closeErr != nil {
			return ArchiveInspection{}, fmt.Errorf("close %s: %w", f.rel, closeErr)
		}
		data = bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf})
		var value any
		if err := json.Unmarshal(data, &value); err != nil {
			return ArchiveInspection{}, fmt.Errorf("parse %s: %w", f.rel, err)
		}
		if err := collectProbesForPlatform(f.rel, value, nil, "", &probes, normalized); err != nil {
			return ArchiveInspection{}, err
		}
	}
	sort.Slice(probes, func(i, j int) bool { return probes[i].Name < probes[j].Name })
	if len(probes) == 0 {
		if normalized == PlatformLinux {
			return ArchiveInspection{}, errors.New("archive has no Linux signature probes")
		}
		return ArchiveInspection{}, errors.New("archive has no Windows signature probes")
	}
	seenProbe := map[string]bool{}
	for _, p := range probes {
		key := strings.ToLower(p.Name)
		if seenProbe[key] {
			return ArchiveInspection{}, fmt.Errorf("duplicate probe %q", p.Name)
		}
		seenProbe[key] = true
	}
	inspection.Probes = probes
	return inspection, nil
}

func isGamedataFile(rel string) bool {
	lower := strings.ToLower(rel)
	if !strings.HasSuffix(lower, ".json") {
		return false
	}
	if lower == "addons/counterstrikesharp/gamedata/gamedata.json" {
		return false
	}
	return strings.Contains(lower, "/gamedata/")
}

func collectProbes(rel string, value any, keyPath []string, library string, out *[]Probe) error {
	return collectProbesForPlatform(rel, value, keyPath, library, out, PlatformWindows)
}

func collectProbesForPlatform(rel string, value any, keyPath []string, library string, out *[]Probe, platform string) error {
	switch v := value.(type) {
	case map[string]any:
		if s, ok := v["library"].(string); ok && s != "" {
			library = s
		}
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		key := PlatformWindows
		if platform == PlatformLinux {
			key = PlatformLinux
		}
		for _, k := range keys {
			if k == key {
				probe, ok, err := probeFromPlatform(rel, append(append([]string{}, keyPath...), k), v[k], library, platform)
				if err != nil {
					return err
				}
				if ok {
					*out = append(*out, probe)
				}
				continue
			}
			if err := collectProbesForPlatform(rel, v[k], append(append([]string{}, keyPath...), k), library, out, platform); err != nil {
				return err
			}
		}
	case []any:
		for i, item := range v {
			if err := collectProbesForPlatform(rel, item, append(append([]string{}, keyPath...), fmt.Sprintf("%d", i)), library, out, platform); err != nil {
				return err
			}
		}
	}
	return nil
}

func probeFromWindows(rel string, keyPath []string, value any, library string) (Probe, bool, error) {
	return probeFromPlatform(rel, keyPath, value, library, PlatformWindows)
}

func probeFromPlatform(rel string, keyPath []string, value any, library string, platform string) (Probe, bool, error) {
	name := rel + ":" + strings.Join(keyPath, ".")
	var pattern string
	var expected, patch string
	var offset int
	switch v := value.(type) {
	case string:
		pattern = v
	case map[string]any:
		s, ok := v["signature"].(string)
		if !ok || strings.TrimSpace(s) == "" {
			return Probe{}, false, nil
		}
		pattern = s
		if raw, ok := v["expectedOriginal"]; ok {
			expected, _ = raw.(string)
		} else if raw, ok := v["expected_original"]; ok {
			expected, _ = raw.(string)
		}
		if raw, ok := v["patch"]; ok {
			patch, _ = raw.(string)
		}
		if raw, ok := v["offset"]; ok {
			n, err := parseOffset(raw)
			if err != nil {
				return Probe{}, false, fmt.Errorf("%s: %w", name, err)
			}
			offset = n
		}
	default:
		return Probe{}, false, nil
	}
	module := ""
	if platform == PlatformLinux {
		switch strings.ToLower(library) {
		case "server":
			module = "libserver.so"
		case "engine2":
			module = "libengine2.so"
		default:
			return Probe{}, false, fmt.Errorf("%s: unsupported Linux library %q", name, library)
		}
	} else {
		switch strings.ToLower(library) {
		case "server":
			module = "server.dll"
		case "engine2":
			module = "engine2.dll"
		default:
			return Probe{}, false, fmt.Errorf("%s: unsupported Windows library %q", name, library)
		}
	}
	probe := Probe{
		Name:             name,
		Module:           module,
		Pattern:          strings.TrimSpace(pattern),
		ExpectedOriginal: strings.TrimSpace(expected),
		Patch:            strings.TrimSpace(patch),
		Offset:           offset,
	}
	if err := validateProbe(probe); err != nil {
		return Probe{}, false, err
	}
	return probe, true, nil
}

func entryMatchesInfo(e CatalogEntry, info CS2Info) bool {
	if e.Verification.BuildID != info.BuildID {
		return false
	}
	if e.Verification.PatchVersion != "" && e.Verification.PatchVersion != info.PatchVersion {
		return false
	}
	if e.Verification.SourceRevision != "" && e.Verification.SourceRevision != info.SourceRevision {
		return false
	}
	return true
}

func FindCompatibleEntry(c Catalog, info CS2Info) (CatalogEntry, bool) {
	for _, e := range c.Entries {
		if entryMatchesInfo(e, info) {
			return e, true
		}
	}
	return CatalogEntry{}, false
}

func InstalledPatchTag(csgo string, c Catalog) string {
	if csgo == "" {
		return ""
	}
	for _, e := range c.Entries {
		if entryInstalled(csgo, e) {
			return e.Tag
		}
	}
	return ""
}

func entryInstalled(csgo string, e CatalogEntry) bool {
	if len(e.Markers) == 0 {
		return false
	}
	for _, m := range e.Markers {
		p := filepath.Join(csgo, filepath.FromSlash(m.Path))
		stamp, err := statStamp(p)
		if err != nil {
			evictHash(p)
			return false
		}
		if !stamp.mode.IsRegular() || stamp.size != m.Size {
			evictHash(p)
			return false
		}
		h, err := cachedFileHashWithStamp(p, stamp)
		if err != nil || !hashMatchesHex(h, m.SHA256) {
			return false
		}
	}
	return true
}

func hashMatchesHex(sum [32]byte, s string) bool {
	if len(s) != 64 {
		return false
	}
	const digits = "0123456789abcdef"
	for i, b := range sum {
		if s[2*i] != digits[b>>4] || s[2*i+1] != digits[b&0xf] {
			return false
		}
	}
	return true
}

func DownloadPatchArchive(ctx context.Context, entry CatalogEntry, progress func(int64, int64)) (string, error) {
	if err := validateCatalogEntry(entry); err != nil {
		return "", err
	}
	if !strings.HasPrefix(entry.Asset.URL, "https://") && !strings.HasPrefix(entry.Asset.URL, "http://") {
		return "", errors.New("unsupported patch archive URL")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, entry.Asset.URL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "cs2-bot-improver-panel")
	client := &http.Client{Timeout: 15 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download patch archive: HTTP %d", resp.StatusCode)
	}
	f, err := os.CreateTemp("", "cs2-bot-improver-*.zip")
	if err != nil {
		return "", err
	}
	name := f.Name()
	cleanup := true
	defer func() {
		if cleanup {
			f.Close()
			os.Remove(name)
		}
	}()
	h := sha256.New()
	var written int64
	buf := make([]byte, 64*1024)
	for {
		n, readErr := io.ReadFull(resp.Body, buf)
		if n > 0 {
			if written+int64(n) > entry.Asset.Size {
				return "", errors.New("patch archive is larger than cataloged size")
			}
			if _, err := f.Write(buf[:n]); err != nil {
				return "", err
			}
			h.Write(buf[:n])
			written += int64(n)
			if progress != nil {
				progress(written, entry.Asset.Size)
			}
		}
		if readErr == io.EOF || readErr == io.ErrUnexpectedEOF {
			break
		}
		if readErr != nil {
			return "", readErr
		}
	}
	if written != entry.Asset.Size {
		return "", fmt.Errorf("patch archive size mismatch: got %d, want %d", written, entry.Asset.Size)
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != entry.Asset.SHA256 {
		return "", errors.New("patch archive checksum mismatch")
	}
	if err := f.Close(); err != nil {
		return "", err
	}
	cleanup = false
	return name, nil
}

func upstreamPatchCachePath(stateDir string, entry CatalogEntry) string {
	safe := strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '.', r == '_', r == '-':
			return r
		default:
			return '_'
		}
	}, entry.Tag)
	if safe == "" {
		safe = "patch"
	}
	sum := entry.Asset.SHA256
	if len(sum) > 16 {
		sum = sum[:16]
	}
	return filepath.Join(stateDir, "upstream-patch-cache", safe+"-"+sum+".zip")
}

func ensurePatchArchive(ctx context.Context, stateDir string, entry CatalogEntry, progress func(int64, int64)) (string, bool, error) {
	if stateDir == "" {
		path, err := DownloadPatchArchive(ctx, entry, progress)
		return path, true, err
	}
	cache := upstreamPatchCachePath(stateDir, entry)
	if err := verifyArchiveFile(cache, entry.Asset); err == nil {
		return cache, false, nil
	}
	tmp, err := DownloadPatchArchive(ctx, entry, progress)
	if err != nil {
		return "", false, err
	}
	defer os.Remove(tmp)
	dir := filepath.Dir(cache)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", false, err
	}
	dst, err := os.CreateTemp(dir, ".patch-*")
	if err != nil {
		return "", false, err
	}
	dstName := dst.Name()
	cleanup := true
	defer func() {
		if cleanup {
			dst.Close()
			os.Remove(dstName)
		}
	}()
	src, err := os.Open(tmp)
	if err != nil {
		return "", false, err
	}
	_, copyErr := io.Copy(dst, src)
	closeSrcErr := src.Close()
	closeDstErr := dst.Close()
	if copyErr != nil {
		return "", false, copyErr
	}
	if closeSrcErr != nil {
		return "", false, closeSrcErr
	}
	if closeDstErr != nil {
		return "", false, closeDstErr
	}
	if err := os.Rename(dstName, cache); err != nil {
		return "", false, err
	}
	cleanup = false
	return cache, false, nil
}

type savedPatchSettingsFile struct {
	HasCfg        bool            `json:"has_cfg"`
	HasCore       bool            `json:"has_core"`
	Presets       PresetsState    `json:"presets"`
	Items         BotItemsState   `json:"items"`
	Rules         RulesState      `json:"rules"`
	Knives        DropKnivesState `json:"knives"`
	Difficulty    DifficultyInfo  `json:"difficulty"`
	CustomProfile []byte          `json:"custom_profile,omitempty"`
	CustomActive  bool            `json:"custom_active"`
	ActiveProfile []byte          `json:"active_profile,omitempty"`
	ActivePresent bool            `json:"active_present"`
}

func savedPatchSettingsPath(stateDir string) string {
	return filepath.Join(stateDir, "upstream-patch-settings.json")
}

func writeSavedPatchSettings(stateDir string, s savedPatchSettings) error {
	data, err := json.MarshalIndent(savedPatchSettingsFile{
		HasCfg:        s.hasCfg,
		HasCore:       s.hasCore,
		Presets:       s.presets,
		Items:         s.items,
		Rules:         s.rules,
		Knives:        s.knives,
		Difficulty:    s.difficulty,
		CustomProfile: s.customProfile,
		CustomActive:  s.customActive,
		ActiveProfile: s.activeProfile,
		ActivePresent: s.activePresent,
	}, "", "  ")
	if err != nil {
		return err
	}
	return WriteFileAtomic(savedPatchSettingsPath(stateDir), data, 0o644)
}

func loadSavedPatchSettings(stateDir, recorded string) (savedPatchSettings, bool, error) {
	if stateDir == "" {
		return savedPatchSettings{}, false, nil
	}
	data, err := os.ReadFile(savedPatchSettingsPath(stateDir))
	if errors.Is(err, os.ErrNotExist) {
		return savedPatchSettings{}, false, nil
	}
	if err != nil {
		return savedPatchSettings{}, false, err
	}
	var f savedPatchSettingsFile
	if err := json.Unmarshal(data, &f); err != nil {
		return savedPatchSettings{}, false, err
	}
	return savedPatchSettings{
		hasCfg:        f.HasCfg,
		hasCore:       f.HasCore,
		presets:       f.Presets,
		items:         f.Items,
		rules:         f.Rules,
		knives:        f.Knives,
		difficulty:    f.Difficulty,
		customProfile: f.CustomProfile,
		stateDir:      stateDir,
		recorded:      recorded,
		customActive:  f.CustomActive,
		activeProfile: f.ActiveProfile,
		activePresent: f.ActivePresent,
	}, true, nil
}

func removeSavedPatchSettings(stateDir string) error {
	err := os.Remove(savedPatchSettingsPath(stateDir))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

type PatchInstallResult struct {
	BackupCount           int
	BackupDir             string
	CustomDifficultyError error
}

func InstallUpstreamPatch(ctx context.Context, csgo string, entry CatalogEntry, installedEntry *CatalogEntry, progress func(int64, int64)) (PatchInstallResult, error) {
	return InstallUpstreamPatchWithCustom(ctx, csgo, entry, installedEntry, progress, "", "")
}

func InstallUpstreamPatchWithCustom(ctx context.Context, csgo string, entry CatalogEntry, installedEntry *CatalogEntry, progress func(int64, int64), stateDir, recorded string) (PatchInstallResult, error) {
	var result PatchInstallResult
	if err := validateCatalogEntry(entry); err != nil {
		return result, err
	}
	if err := preflightInstall(csgo, entry); err != nil {
		return result, err
	}
	if err := RemoveLocalSkinPluginForUpstream(ctx, csgo, stateDir); err != nil {
		return result, err
	}
	totalFiles := sumCatalogSizes(entry.Files)
	total := entry.Asset.Size + 2*totalFiles
	download := func(done, _ int64) {
		if progress != nil {
			progress(done, total)
		}
	}
	zipPath, temporary, err := ensurePatchArchive(ctx, stateDir, entry, download)
	if err != nil {
		return result, err
	}
	if temporary {
		defer os.Remove(zipPath)
	}
	return installPatchArchiveCore(csgo, entry, installedEntry, zipPath, stateDir, recorded, func(done int64) {
		if progress != nil {
			progress(entry.Asset.Size+done, total)
		}
	})
}

func InstallPatchArchive(csgo string, entry CatalogEntry, installedEntry *CatalogEntry, archivePath string, progress func(int64, int64)) (PatchInstallResult, error) {
	return InstallPatchArchiveWithCustom(csgo, entry, installedEntry, archivePath, progress, "", "")
}

func InstallPatchArchiveWithCustom(csgo string, entry CatalogEntry, installedEntry *CatalogEntry, archivePath string, progress func(int64, int64), stateDir, recorded string) (PatchInstallResult, error) {
	var result PatchInstallResult
	if err := validateCatalogEntry(entry); err != nil {
		return result, err
	}
	if err := preflightInstall(csgo, entry); err != nil {
		return result, err
	}
	if err := RemoveLocalSkinPluginForUpstream(context.Background(), csgo, stateDir); err != nil {
		return result, err
	}
	total := 2 * sumCatalogSizes(entry.Files)
	return installPatchArchiveCore(csgo, entry, installedEntry, archivePath, stateDir, recorded, func(done int64) {
		if progress != nil {
			progress(done, total)
		}
	})
}

func preflightInstall(csgo string, entry CatalogEntry) error {
	if csgo == "" {
		return errors.New("CS2 directory not set")
	}
	if upstreamCS2Running() {
		return ErrCS2Running
	}
	if !IsCSGO(csgo) {
		return errors.New("CS2 directory not found")
	}
	entryPlatform, err := NormalizePlatform(entry.Platform)
	if err != nil {
		return err
	}
	cs2Platform := DetectCS2Platform(csgo)
	if entryPlatform != cs2Platform {
		return fmt.Errorf("%w: patch platform %s does not match CS2 platform %s", ErrPatchNotCompatible, entryPlatform, cs2Platform)
	}
	if err := validatePatchTargets(entry); err != nil {
		return err
	}
	cache := newInspectionFileCache()
	defer cache.close()
	info, err := inspectCS2Info(cache, csgo)
	if err != nil {
		return err
	}
	if !entryMatchesInfo(entry, info) {
		return fmt.Errorf("%w: current build %s", ErrPatchNotCompatible, info.BuildID)
	}
	report := inspectCompatibility(cache, csgo, entry.Probes)
	if !report.Supported {
		return fmt.Errorf("%w: %s", ErrPatchNotCompatible, report.LogText())
	}
	return nil
}

func sumCatalogSizes(files []CatalogFile) int64 {
	var total int64
	for _, f := range files {
		total += f.Size
	}
	return total
}

func installPatchArchiveCore(csgo string, entry CatalogEntry, installedEntry *CatalogEntry, archivePath, stateDir, recorded string, progress func(int64)) (PatchInstallResult, error) {
	var result PatchInstallResult
	if err := verifyArchiveFile(archivePath, entry.Asset); err != nil {
		return result, err
	}
	relList := patchTargets(entry)
	if err := validatePatchTargets(entry); err != nil {
		return result, err
	}
	var lock *componentLock
	var prior ComponentManifest
	var hasPrior bool
	if stateDir != "" {
		var err error
		lock, err = acquireComponentLock(stateDir)
		if err != nil {
			return result, err
		}
		defer func() {
			if err := lock.release(); err != nil {
				log.Printf("release component lock: %v", err)
			}
		}()
		if err := CheckComponentTargetOwnership(stateDir, UpstreamPatchComponentID, relList); err != nil {
			return result, err
		}
		prior, hasPrior, err = LoadComponentManifest(stateDir, UpstreamPatchComponentID)
		if err != nil {
			return result, err
		}
	}
	stage, err := os.MkdirTemp("", "cs2-bot-improver-stage-*")
	if err != nil {
		return result, err
	}
	defer os.RemoveAll(stage)
	var settings savedPatchSettings
	var restoreSaved bool
	if stateDir != "" {
		settings, restoreSaved, err = loadSavedPatchSettings(stateDir, recorded)
		if err != nil {
			return result, err
		}
	}
	if !restoreSaved {
		settings, err = capturePatchSettings(csgo, stateDir, recorded)
		if err != nil {
			return result, err
		}
	}
	if currentMode := ReadMode(csgo, "").Current; currentMode == "online" || currentMode == "bots" {
		settings.mode = ModeInfo{Current: currentMode}
	}
	var done int64
	err = extractCatalogArchive(archivePath, entry, stage, func(f CatalogFile) {
		done += f.Size
		if progress != nil {
			progress(done)
		}
	})
	if err != nil {
		return result, err
	}
	if upstreamCS2Running() {
		return result, ErrCS2Running
	}
	for _, rel := range relList {
		if err := checkInstallTarget(csgo, rel); err != nil {
			return result, err
		}
	}
	result, err = backupPreInstallFiles(csgo, entry, installedEntry)
	if err != nil {
		return PatchInstallResult{}, err
	}
	plannedDirs, err := plannedInstallDirs(csgo, relList)
	if err != nil {
		return result, err
	}
	createdDirs := map[string]bool{}
	for dir := range plannedDirs {
		createdDirs[dir] = true
	}
	var tx *componentTransaction
	var snap *installSnapshot
	if stateDir != "" {
		tx, err = beginComponentTransaction(stateDir, UpstreamPatchComponentID, csgo, relList, prior, hasPrior)
		if err != nil {
			return result, err
		}
		snap = tx.snap
	} else {
		snap, err = newInstallSnapshot(csgo, relList)
		if err != nil {
			return result, err
		}
	}
	rollback := func(cause error) error {
		if tx != nil {
			return tx.rollback(cause, createdDirs)
		}
		rollbackErr := snap.restore()
		dirErr := removeTrackedDirs(createdDirs)
		return errors.Join(cause, rollbackErr, dirErr)
	}
	if upstreamCS2Running() {
		return result, rollback(ErrCS2Running)
	}
	for _, f := range entry.Files {
		target := filepath.Join(csgo, filepath.FromSlash(f.Path))
		if err := ensureInstallDirs(csgo, path.Dir(f.Path), createdDirs); err != nil {
			return result, rollback(err)
		}
		if err := copyVerified(filepath.Join(stage, filepath.FromSlash(f.Path)), target, f); err != nil {
			return result, rollback(err)
		}
		done += f.Size
		if progress != nil {
			progress(done)
		}
	}
	for _, f := range entry.Files {
		target := filepath.Join(csgo, filepath.FromSlash(f.Path))
		size, sum, err := fileChecksum(target)
		if err != nil {
			return result, rollback(fmt.Errorf("installed file verification failed for %s: %v", f.Path, err))
		}
		if size != f.Size || sum != f.SHA256 {
			return result, rollback(fmt.Errorf("installed file verification failed for %s", f.Path))
		}
	}
	if upstreamCS2Running() {
		return result, rollback(ErrCS2Running)
	}
	if err := applyPatchSettings(csgo, settings, &result); err != nil {
		return result, rollback(err)
	}
	if err := commitManagedInstall(stateDir, csgo, entry, tx, createdDirs); err != nil {
		return result, rollback(err)
	}
	if tx != nil {
		tx.finish()
	} else if err := os.RemoveAll(snap.dir); err != nil {
		log.Printf("remove install snapshot: %v", err)
	}
	if restoreSaved {
		if err := removeSavedPatchSettings(stateDir); err != nil {
			log.Printf("remove saved patch settings: %v", err)
		}
	}
	return result, nil
}

var patchSettingPaths = []string{
	"cfg/my_bot_normal_config.cfg",
	"cfg/my_bot_ffa_config.cfg",
	"cfg/my_bot_rush_config.cfg",
	"overrides/botprofile.vpk",
	"gameinfo.gi",
	"addons/counterstrikesharp/configs/core.json",
}

func verifyArchiveFile(archivePath string, asset CatalogAsset) error {
	info, err := os.Stat(archivePath)
	if err != nil {
		return err
	}
	if info.Size() != asset.Size {
		return fmt.Errorf("patch archive size mismatch: got %d, want %d", info.Size(), asset.Size)
	}
	f, err := os.Open(archivePath)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != asset.SHA256 {
		return errors.New("patch archive checksum mismatch")
	}
	return nil
}

func extractCatalogArchive(archivePath string, entry CatalogEntry, stage string, onFile func(CatalogFile)) error {
	zr, err := zip.OpenReader(archivePath)
	if err != nil {
		return fmt.Errorf("open archive: %w", err)
	}
	defer zr.Close()
	root := strings.TrimSuffix(entry.ArchiveRoot, "/")
	want := map[string]CatalogFile{}
	for _, f := range entry.Files {
		if err := ValidateRelativePath(f.Path); err != nil {
			return err
		}
		key := strings.ToLower(f.Path)
		if _, exists := want[key]; exists {
			return fmt.Errorf("duplicate catalog file %q", f.Path)
		}
		want[key] = f
	}
	ignored := map[string]bool{}
	for _, rel := range entry.IgnoredFiles {
		if err := ValidateRelativePath(rel); err != nil {
			return err
		}
		ignored[strings.ToLower(rel)] = true
	}
	seen := map[string]bool{}
	seenEntries := map[string]bool{}
	for _, zf := range zr.File {
		if zf.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("archive contains unsupported entry %q", zf.Name)
		}
		name, err := normalizeZipName(zf.Name)
		if err != nil {
			return err
		}
		entryKey := strings.ToLower(name)
		if seenEntries[entryKey] {
			return fmt.Errorf("archive contains duplicate entry %q", name)
		}
		seenEntries[entryKey] = true
		if zf.FileInfo().IsDir() {
			continue
		}
		if !zf.Mode().IsRegular() {
			return fmt.Errorf("archive contains unsupported entry %q", zf.Name)
		}
		if root != "" {
			prefix := root + "/"
			if !strings.HasPrefix(name, prefix) {
				return fmt.Errorf("archive entry outside archive root: %q", name)
			}
			name = strings.TrimPrefix(name, prefix)
		}
		key := strings.ToLower(name)
		if ignored[key] {
			if seen[key] {
				return fmt.Errorf("archive contains duplicate file %q", name)
			}
			seen[key] = true
			continue
		}
		f, ok := want[key]
		if !ok {
			return fmt.Errorf("archive contains uncataloged file %q", name)
		}
		if name != f.Path {
			return fmt.Errorf("archive entry %q does not match cataloged path %q", name, f.Path)
		}
		if seen[key] {
			return fmt.Errorf("archive contains duplicate file %q", name)
		}
		seen[key] = true
		rc, err := zf.Open()
		if err != nil {
			return err
		}
		dst := filepath.Join(stage, filepath.FromSlash(f.Path))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			rc.Close()
			return err
		}
		tmp, err := os.CreateTemp(filepath.Dir(dst), ".tmp-*")
		if err != nil {
			rc.Close()
			return err
		}
		tmpName := tmp.Name()
		h := sha256.New()
		n, copyErr := io.Copy(io.MultiWriter(tmp, h), io.LimitReader(rc, f.Size+1))
		closeErr := rc.Close()
		chmodErr := tmp.Chmod(0o644)
		closeFileErr := tmp.Close()
		if copyErr == nil && closeErr != nil {
			copyErr = closeErr
		}
		if copyErr == nil && chmodErr != nil {
			copyErr = chmodErr
		}
		if copyErr == nil && closeFileErr != nil {
			copyErr = closeFileErr
		}
		if copyErr != nil || n != f.Size || hex.EncodeToString(h.Sum(nil)) != f.SHA256 {
			os.Remove(tmpName)
			if copyErr != nil {
				return copyErr
			}
			return fmt.Errorf("archive file %q failed verification", f.Path)
		}
		if err := os.Rename(tmpName, dst); err != nil {
			os.Remove(tmpName)
			return err
		}
		if onFile != nil {
			onFile(f)
		}
	}
	for key := range want {
		if !seen[key] {
			return errors.New("archive is missing cataloged files")
		}
	}
	return nil
}

type installSnapshot struct {
	dir     string
	entries []snapshotEntry
}

type snapshotEntry struct {
	target  string
	existed bool
	copy    string
}

func newInstallSnapshot(csgo string, rels []string) (*installSnapshot, error) {
	dir, err := os.MkdirTemp("", "cs2-bot-improver-rollback-*")
	if err != nil {
		return nil, err
	}
	snap, err := snapshotInto(csgo, rels, dir)
	if err != nil {
		os.RemoveAll(dir)
		return nil, err
	}
	return snap, nil
}

func snapshotInto(csgo string, rels []string, dir string) (*installSnapshot, error) {
	snap := &installSnapshot{dir: dir}
	for i, rel := range rels {
		target := filepath.Join(csgo, filepath.FromSlash(rel))
		entry := snapshotEntry{target: target}
		info, err := os.Lstat(target)
		if errors.Is(err, os.ErrNotExist) {
			snap.entries = append(snap.entries, entry)
			continue
		}
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() {
			return nil, fmt.Errorf("install target is not a regular file: %s", target)
		}
		dst := filepath.Join(dir, fmt.Sprintf("%06d", i))
		if err := CopyFileAtomic(target, dst); err != nil {
			return nil, err
		}
		entry.existed = true
		entry.copy = dst
		snap.entries = append(snap.entries, entry)
	}
	return snap, nil
}

func (s *installSnapshot) restore() error {
	var errs []error
	for _, e := range s.entries {
		if e.existed {
			if err := CopyFileAtomic(e.copy, e.target); err != nil {
				errs = append(errs, err)
			}
			continue
		}
		if err := os.Remove(e.target); err != nil && !errors.Is(err, os.ErrNotExist) {
			errs = append(errs, err)
		}
	}
	if err := os.RemoveAll(s.dir); err != nil {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

func checkInstallTarget(csgo, rel string) error {
	if err := ValidateRelativePath(rel); err != nil {
		return err
	}
	parts := strings.Split(rel, "/")
	cur := csgo
	for i, seg := range parts {
		cur = filepath.Join(cur, seg)
		info, err := os.Lstat(cur)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("refusing install path through symlink: %s", cur)
		}
		if i == len(parts)-1 {
			if !info.Mode().IsRegular() {
				return fmt.Errorf("install target is not a regular file: %s", cur)
			}
		} else if !info.IsDir() {
			return fmt.Errorf("install parent is not a directory: %s", cur)
		}
	}
	return nil
}

func ensureInstallDirs(csgo, relDir string, created map[string]bool) error {
	if relDir == "." || relDir == "" || relDir == "/" {
		return nil
	}
	if err := ValidateRelativePath(relDir); err != nil {
		return err
	}
	cur := csgo
	for _, seg := range strings.Split(relDir, "/") {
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
			return fmt.Errorf("install parent is not a directory: %s", cur)
		}
	}
	return nil
}

func copyVerified(src, dst string, want CatalogFile) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if int64(len(data)) != want.Size {
		return fmt.Errorf("copy verification failed for %s", want.Path)
	}
	sum := sha256.Sum256(data)
	if hex.EncodeToString(sum[:]) != want.SHA256 {
		return fmt.Errorf("copy verification failed for %s", want.Path)
	}
	return WriteFileAtomic(dst, data, 0o644)
}

type savedPatchSettings struct {
	hasCfg        bool
	hasCore       bool
	presets       PresetsState
	items         BotItemsState
	rules         RulesState
	knives        DropKnivesState
	difficulty    DifficultyInfo
	mode          ModeInfo
	customProfile []byte
	stateDir      string
	recorded      string
	customActive  bool
	activeProfile []byte
	activePresent bool
}

func capturePatchSettings(csgo, stateDir, recorded string) (savedPatchSettings, error) {
	s := savedPatchSettings{
		hasCfg:     CfgPresent(csgo),
		presets:    ReadPresets(csgo),
		items:      ReadBotItems(csgo),
		rules:      ReadRules(csgo),
		knives:     ReadDropKnives(csgo),
		difficulty: ReadDifficulty(csgo),
		mode:       ReadMode(csgo, ""),
		stateDir:   stateDir,
		recorded:   recorded,
	}
	if stateDir != "" {
		s.difficulty = ResolveCustomDifficultyInfo(csgo, stateDir, recorded)
		s.customActive = s.difficulty.Current == CustomDifficultyLevel || priorCustomActive(csgo, stateDir, recorded)
	}
	if _, err := readCoreJSON(csgo); err == nil {
		s.hasCore = true
	} else if !errors.Is(err, os.ErrNotExist) {
		return savedPatchSettings{}, err
	}
	if s.difficulty.Current == "" && s.difficulty.ActivePresent {
		if b, err := os.ReadFile(filepath.Join(csgo, "overrides", "botprofile.vpk")); err == nil {
			s.customProfile = b
		}
	}
	activeProfile, activePresent, err := readFileOptional(filepath.Join(csgo, "overrides", "botprofile.vpk"))
	if err != nil {
		return savedPatchSettings{}, err
	}
	s.activeProfile = activeProfile
	s.activePresent = activePresent
	return s, nil
}

func applyPatchSettings(csgo string, s savedPatchSettings, result *PatchInstallResult) error {
	if !s.hasCfg {
		if s.mode.Current == "online" || s.mode.Current == "bots" {
			if err := setModeWith(csgo, s.mode.Current, false); err != nil {
				return err
			}
		}
		if s.stateDir != "" {
			if err := reconcileCustomDifficultiesForInstall(csgo, s.stateDir, s.customActive); err != nil {
				result.CustomDifficultyError = err
			}
			restoreSavedActiveProfile(csgo, s, result)
		}
		return nil
	}
	if s.hasCore {
		if err := setBotItemWith(csgo, "skins", s.items.Skins, false); err != nil {
			return err
		}
	}
	if s.difficulty.Current == CustomDifficultyLevel {
	} else if s.difficulty.Current != "" {
		if err := setDifficultyWith(csgo, s.difficulty.Current, false); err != nil {
			return err
		}
	} else if len(s.customProfile) > 0 {
		if err := WriteFileAtomic(filepath.Join(csgo, "overrides", "botprofile.vpk"), s.customProfile, 0o644); err != nil {
			return err
		}
	}
	if s.mode.Current == "online" || s.mode.Current == "bots" {
		if err := setModeWith(csgo, s.mode.Current, false); err != nil {
			return err
		}
	}
	if err := setCommandsWith(csgo, false, map[string]string{
		"bot_aim":   s.presets.Aim,
		"bot_nades": s.presets.Nades,
	}); err != nil {
		return err
	}
	for _, key := range BotItemKeys {
		if key == "skins" {
			continue
		}
		if err := setBotItemWith(csgo, key, botItemStateValue(s.items, key), false); err != nil {
			return err
		}
	}
	for _, key := range []string{"overtime", "friendly_fire", "boosting", "bhop"} {
		ok := false
		switch key {
		case "overtime":
			ok = s.rules.Overtime
		case "friendly_fire":
			ok = s.rules.FriendlyFire
		case "boosting":
			ok = s.rules.Boosting
		case "bhop":
			ok = s.rules.Bhop
		}
		if err := setRuleWith(csgo, key, ok, false); err != nil {
			return err
		}
	}
	if err := setC4TimerWith(csgo, s.rules.C4Timer, false); err != nil {
		return err
	}
	if err := setMolotovWith(csgo, s.rules.MolotovMultiplier, false); err != nil {
		return err
	}
	if err := setDropKnivesWith(csgo, s.knives.BindKey, s.knives.Selected, s.knives.Enabled, false); err != nil {
		return err
	}
	if s.stateDir != "" {
		if err := reconcileCustomDifficultiesForInstall(csgo, s.stateDir, s.customActive); err != nil {
			result.CustomDifficultyError = err
		}
		restoreSavedActiveProfile(csgo, s, result)
	}
	return nil
}

func restoreSavedActiveProfile(csgo string, s savedPatchSettings, result *PatchInstallResult) {
	var customErr *CustomDifficultyError
	if !s.customActive || !errors.As(result.CustomDifficultyError, &customErr) || customErr.Outcome != CustomOutcomeUnchanged {
		return
	}
	path := filepath.Join(csgo, "overrides", "botprofile.vpk")
	if s.activePresent {
		_ = WriteFileAtomic(path, s.activeProfile, 0o644)
		return
	}
	_ = os.Remove(path)
}

func botItemStateValue(s BotItemsState, key string) bool {
	switch key {
	case "profiles":
		return s.Profiles
	case "agents":
		return s.Agents
	case "music":
		return s.Music
	case "weapons":
		return s.Weapons
	case "knives":
		return s.Knives
	case "gloves":
		return s.Gloves
	case "stickers":
		return s.Stickers
	case "charms":
		return s.Charms
	}
	return true
}
