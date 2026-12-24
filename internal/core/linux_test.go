package core

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func makeELF64(t *testing.T, code []byte) []byte {
	t.Helper()
	const sectionTable = 64
	const codeOffset = 128
	data := make([]byte, codeOffset+len(code))
	copy(data[codeOffset:], code)
	copy(data[0:4], []byte{0x7f, 'E', 'L', 'F'})
	data[4] = 2
	data[5] = 1
	data[6] = 1
	binary.LittleEndian.PutUint16(data[18:20], 0x3e)
	binary.LittleEndian.PutUint64(data[40:48], sectionTable)
	binary.LittleEndian.PutUint16(data[52:54], 64)
	binary.LittleEndian.PutUint16(data[58:60], 64)
	binary.LittleEndian.PutUint16(data[60:62], 1)
	sec := sectionTable
	binary.LittleEndian.PutUint32(data[sec+4:sec+8], 1)
	binary.LittleEndian.PutUint64(data[sec+8:sec+16], 0x4)
	binary.LittleEndian.PutUint64(data[sec+24:sec+32], codeOffset)
	binary.LittleEndian.PutUint64(data[sec+32:sec+40], uint64(len(code)))
	return data
}

func writeLinuxModule(t *testing.T, csgo, module string, code []byte) {
	t.Helper()
	path := modulePath(csgo, module)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, makeELF64(t, code), 0o644); err != nil {
		t.Fatal(err)
	}
}

const (
	testLinuxServerCode = "48 89 54 24 09 48 89 4C 24 11 55 53"
	testLinuxEngineCode = "AA BB CC DD EE"
)

func linuxServerBytes() []byte {
	return []byte{0x48, 0x89, 0x54, 0x24, 0x09, 0x48, 0x89, 0x4C, 0x24, 0x11, 0x55, 0x53}
}

func linuxEngineBytes() []byte {
	return []byte{0xAA, 0xBB, 0xCC, 0xDD, 0xEE}
}

func writeLinuxModules(t *testing.T, csgo string) {
	t.Helper()
	writeLinuxModule(t, csgo, "libserver.so", linuxServerBytes())
	writeLinuxModule(t, csgo, "libengine2.so", linuxEngineBytes())
}

func linuxInstallPayload() map[string][]byte {
	p := testInstallPayload()
	p["addons/BotController/bin/linuxsteamrt64/BotController.so"] = []byte("linux-controller")
	p["addons/counterstrikesharp/bin/linuxsteamrt64/counterstrikesharp.so"] = []byte("linux-css")
	p["addons/metamod/bin/linuxsteamrt64/metamod.2.cs2.so"] = []byte("linux-metamod")
	p["dotnet/linux-x64/libhostfxr.so"] = []byte("dotnet-runtime")
	p["Commands.txt"] = []byte("archive-only")
	p["addons/BotController/gamedata/gamedata.json"] = []byte(`{
		"BuyState": {
			"signatures": {
				"library": "server",
				"windows": {
					"signature": "48 89 54 24 ? 48 89 4C 24 ? 55 53",
					"expectedOriginal": "48 89 54 24 08 48 89 4C 24 10 55 53",
					"patch": "90 90 90 90 90 90 90 90 90 90 90 90",
					"offset": 0
				},
				"linux": {
					"signature": "48 89 54 24 ? 48 89 4C 24 ? 55 53",
					"expected_original": "` + testLinuxServerCode + `",
					"patch": "90 90 90 90 90 90 90 90 90 90 90 90",
					"offset": 0
				}
			}
		}
	}`)
	p["addons/BotHider/gamedata/gamedata.json"] = []byte(`{
		"SomeFunc": {
			"library": "engine2",
			"windows": "11 22 33 44 55",
			"linux": "` + testLinuxEngineCode + `"
		}
	}`)
	return p
}

func buildLinuxTestEntry(t *testing.T, tag, archivePath, buildID string) CatalogEntry {
	t.Helper()
	inspection, err := InspectArchiveForPlatform(archivePath, PlatformLinux)
	if err != nil {
		t.Fatalf("InspectArchiveForPlatform: %v", err)
	}
	info, err := os.Stat(archivePath)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(archivePath)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(data)
	return CatalogEntry{
		Tag:          tag,
		Platform:     PlatformLinux,
		ArchiveRoot:  inspection.ArchiveRoot,
		Asset:        CatalogAsset{Name: "CS2BotImprover_for_Linux.zip", URL: "https://example.com/" + tag + "-linux.zip", Size: info.Size(), SHA256: hex.EncodeToString(sum[:])},
		Files:        inspection.Files,
		Markers:      inspection.Markers,
		IgnoredFiles: inspection.IgnoredFiles,
		Probes:       inspection.Probes,
		Verification: Verification{BuildID: buildID, PatchVersion: "1.42.0.2", SourceRevision: "11349698", ProbeSetSHA256: ProbeSetHash(inspection.Probes)},
	}
}

func installLinuxTestArchive(t *testing.T, tag string, payload map[string][]byte) (CatalogEntry, string) {
	t.Helper()
	archivePath := writeTestZip(t, entriesForPayload("", payload))
	entry := buildLinuxTestEntry(t, tag, archivePath, "27459479")
	if err := ValidateCatalog(Catalog{Version: CatalogVersion, Entries: []CatalogEntry{entry}}); err != nil {
		t.Fatalf("fixture catalog entry invalid: %v", err)
	}
	return entry, archivePath
}

func TestNormalizePlatformAndSeedCatalogWindows(t *testing.T) {
	for input, want := range map[string]string{"": PlatformWindows, "windows": PlatformWindows, "Windows": PlatformWindows, "linux": PlatformLinux, " LINUX ": PlatformLinux} {
		got, err := NormalizePlatform(input)
		if err != nil || got != want {
			t.Fatalf("NormalizePlatform(%q) = %q, %v, want %q", input, got, err, want)
		}
	}
	if _, err := NormalizePlatform("darwin"); err == nil {
		t.Fatal("NormalizePlatform accepted darwin")
	}
	c, err := SeedCatalog()
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Entries) != 1 || c.Entries[0].Platform != PlatformWindows {
		t.Fatalf("seed entries = %+v", c.Entries)
	}
	if len(c.Entries[0].Files) != 566 || len(c.Entries[0].Markers) != 17 || len(c.Entries[0].Probes) != 71 {
		t.Fatalf("seed counts changed: %d/%d/%d", len(c.Entries[0].Files), len(c.Entries[0].Markers), len(c.Entries[0].Probes))
	}
	var raw struct {
		Entries []struct {
			Platform *string                    `json:"platform"`
			Asset    map[string]json.RawMessage `json:"asset"`
		} `json:"entries"`
	}
	if err := json.Unmarshal(seedCatalogJSON, &raw); err != nil {
		t.Fatal(err)
	}
	if len(raw.Entries) != 1 || raw.Entries[0].Platform == nil || *raw.Entries[0].Platform != PlatformWindows {
		t.Fatalf("seed platform not stored on entry: %+v", raw.Entries)
	}
	if _, ok := raw.Entries[0].Asset["platform"]; ok {
		t.Fatal("seed platform stored inside asset")
	}
}

func TestValidateFilesUsesCompatiblePlatformEntry(t *testing.T) {
	csgo := writeTestCS2Tree(t)
	writeLinuxModules(t, csgo)
	if err := os.WriteFile(filepath.Join(csgo, "gameinfo.gi"), []byte("gameinfo"), 0o644); err != nil {
		t.Fatal(err)
	}
	oldEntry := testEntryWithProbes("v1.4.9", "27459478", testProbe())
	oldEntry.Platform = PlatformLinux
	oldEntry.Files = []CatalogFile{entryFileForTest(t, "old.bin", []byte("old"))}
	newEntry := testEntryWithProbes("v1.4.10", "27459479", testProbe())
	newEntry.Platform = PlatformLinux
	newEntry.Files = []CatalogFile{entryFileForTest(t, "gameinfo.gi", []byte("gameinfo"))}
	catalog := Catalog{Version: CatalogVersion, Entries: []CatalogEntry{oldEntry, newEntry}}
	report := ValidateFilesForPlatform(csgo, catalog)
	if !report.OK || report.Total != 1 {
		t.Fatalf("compatible platform validation = %+v", report)
	}
}

func TestLinuxExtractArchiveAllowsMissingIgnoredFile(t *testing.T) {
	payload := linuxInstallPayload()
	delete(payload, "Commands.txt")
	archivePath := writeTestZip(t, entriesForPayload("", payload))
	entry := buildLinuxTestEntry(t, "v1.4.10", archivePath, "27459479")
	entry.IgnoredFiles = []string{"Commands.txt"}
	if err := ValidateCatalog(Catalog{Version: CatalogVersion, Entries: []CatalogEntry{entry}}); err != nil {
		t.Fatal(err)
	}
	stage := t.TempDir()
	if err := extractCatalogArchive(archivePath, entry, stage, nil); err != nil {
		t.Fatalf("extract without ignored file: %v", err)
	}
	if _, err := os.Stat(filepath.Join(stage, "Commands.txt")); !os.IsNotExist(err) {
		t.Fatalf("Commands.txt extracted: %v", err)
	}
}

func TestCatalogPlatformEntriesAndSerialization(t *testing.T) {
	windowsEntry := testCatalogEntry("v1.4.10")
	linuxEntry := testCatalogEntry("v1.4.10")
	linuxEntry.Platform = PlatformLinux
	linuxEntry.Asset.Name = "CS2BotImprover_for_Linux.zip"
	linuxEntry.Probes = []Probe{{Name: "linux probe", Module: "libserver.so", Pattern: testServerPattern}}
	linuxEntry.Verification.ProbeSetSHA256 = ProbeSetHash(linuxEntry.Probes)
	linuxEntry.IgnoredFiles = []string{"Commands.txt"}
	catalog := Catalog{Version: CatalogVersion, Entries: []CatalogEntry{windowsEntry, linuxEntry}}
	if err := ValidateCatalog(catalog); err != nil {
		t.Fatalf("same tag both platforms rejected: %v", err)
	}
	data, err := MarshalCatalog(catalog)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"platform": "linux"`) || !strings.Contains(string(data), `"platform": "windows"`) || !strings.Contains(string(data), `"ignored_files"`) {
		t.Fatalf("serialized catalog missing platform fields:\n%s", data)
	}
	parsed, err := ParseCatalog(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(parsed.Entries) != 2 || parsed.Entries[0].Platform != PlatformWindows || parsed.Entries[1].Platform != PlatformLinux {
		t.Fatalf("parsed entries = %+v", parsed.Entries)
	}
	legacy := strings.Replace(string(data), `"platform": "windows",`, "", 1)
	normalized, err := ParseCatalog([]byte(legacy))
	if err != nil {
		t.Fatal(err)
	}
	if normalized.Entries[0].Platform != PlatformWindows {
		t.Fatalf("legacy platform normalized to %q", normalized.Entries[0].Platform)
	}
	duplicate := Catalog{Version: CatalogVersion, Entries: []CatalogEntry{windowsEntry, windowsEntry}}
	if err := ValidateCatalog(duplicate); err == nil {
		t.Fatal("duplicate tag and platform accepted")
	}
	merged, err := MergeCatalogs(Catalog{Version: CatalogVersion, Entries: []CatalogEntry{windowsEntry}}, Catalog{Version: CatalogVersion, Entries: []CatalogEntry{linuxEntry}})
	if err != nil {
		t.Fatal(err)
	}
	if len(merged.Entries) != 2 {
		t.Fatalf("merged entries = %+v", merged.Entries)
	}
	data, err = MarshalCatalog(merged)
	if err != nil {
		t.Fatal(err)
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	sig, err := SignCatalog(data, priv)
	if err != nil {
		t.Fatal(err)
	}
	verified, err := VerifyCatalog(data, sig, pub)
	if err != nil {
		t.Fatal(err)
	}
	platforms := map[string]bool{}
	for _, entry := range verified.Entries {
		platforms[entry.Platform] = true
	}
	if len(verified.Entries) != 2 || !platforms[PlatformWindows] || !platforms[PlatformLinux] {
		t.Fatalf("verified entries = %+v", verified.Entries)
	}
}

func TestDetectCS2PlatformLayouts(t *testing.T) {
	root := t.TempDir()
	csgo := filepath.Join(root, "steamapps", "common", "Counter-Strike Global Offensive", "game", "csgo")
	game := filepath.Dir(csgo)
	if err := os.MkdirAll(csgo, 0o755); err != nil {
		t.Fatal(err)
	}
	if got := DetectCS2Platform(csgo); got != PlatformWindows {
		t.Fatalf("empty layout = %q", got)
	}
	if err := os.MkdirAll(filepath.Join(csgo, "bin", "win64"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(modulePath(csgo, "server.dll"), []byte("dll"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := DetectCS2Platform(csgo); got != PlatformWindows {
		t.Fatalf("windows layout = %q", got)
	}
	if err := os.MkdirAll(filepath.Join(game, "bin", "linuxsteamrt64"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(modulePath(csgo, "libengine2.so"), []byte("so"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := DetectCS2Platform(csgo); got != PlatformLinux {
		t.Fatalf("mixed/linux layout = %q", got)
	}
}

func TestInspectLinuxArchiveExtractsProbesAndIgnoresCommands(t *testing.T) {
	archivePath := writeTestZip(t, entriesForPayload("", linuxInstallPayload()))
	inspection, err := InspectArchiveForPlatform(archivePath, PlatformLinux)
	if err != nil {
		t.Fatalf("InspectArchiveForPlatform: %v", err)
	}
	if len(inspection.IgnoredFiles) != 1 || inspection.IgnoredFiles[0] != "Commands.txt" {
		t.Fatalf("ignored files = %v", inspection.IgnoredFiles)
	}
	for _, f := range inspection.Files {
		if f.Path == "Commands.txt" {
			t.Fatal("Commands.txt included in Linux manifest")
		}
	}
	foundRuntime := false
	for _, f := range inspection.Files {
		if f.Path == "dotnet/linux-x64/libhostfxr.so" {
			foundRuntime = true
		}
	}
	if !foundRuntime {
		t.Fatal("Linux manifest missing .NET runtime file")
	}
	if len(inspection.Markers) != 3 {
		t.Fatalf("Linux markers = %+v", inspection.Markers)
	}
	if len(inspection.Probes) != 2 {
		t.Fatalf("Linux probes = %+v", inspection.Probes)
	}
	modules := map[string]bool{}
	for _, p := range inspection.Probes {
		modules[p.Module] = true
		if strings.Contains(p.Name, ".windows") || strings.Contains(p.Name, "counterstrikesharp/gamedata") {
			t.Fatalf("unexpected Linux probe name: %s", p.Name)
		}
		if p.Name == "addons/BotController/gamedata/gamedata.json:BuyState.signatures.linux" {
			if p.ExpectedOriginal != testLinuxServerCode || p.Patch != "90 90 90 90 90 90 90 90 90 90 90 90" || p.Offset != 0 {
				t.Fatalf("Linux server probe = %+v", p)
			}
		}
	}
	if !modules["libserver.so"] || !modules["libengine2.so"] {
		t.Fatalf("Linux probe modules = %v", modules)
	}
}

func TestLinuxCompatibilityAndPlatformSelection(t *testing.T) {
	pattern := "48 89 54 24 ? 48 89 4C 24 ? 55 53"
	csgo := writeTestCS2Tree(t)
	writeLinuxModules(t, csgo)
	entryWithProbe := func(tag, platform, module, markerPath, pattern string) CatalogEntry {
		marker := entryFileForTest(t, markerPath, []byte("marker"))
		probe := Probe{Name: markerPath + ":probe", Module: module, Pattern: pattern}
		return CatalogEntry{
			Tag:          tag,
			Platform:     platform,
			ArchiveRoot:  "",
			Asset:        CatalogAsset{Name: "patch.zip", URL: "https://example.com/patch.zip", Size: 10, SHA256: testSHA("cd")},
			Files:        []CatalogFile{marker},
			Markers:      []CatalogFile{marker},
			Probes:       []Probe{probe},
			Verification: Verification{BuildID: "27459479", ProbeSetSHA256: ProbeSetHash([]Probe{probe})},
		}
	}
	windowsEntry := entryWithProbe("v1.4.10", PlatformWindows, "server.dll", "addons/BotController/bin/win64/BotController.dll", pattern)
	linuxEntry := entryWithProbe("v1.4.10", PlatformLinux, "libserver.so", "addons/BotController/bin/linuxsteamrt64/BotController.so", pattern)
	inspection := InspectUpstreamPatch(csgo, Catalog{Version: CatalogVersion, Entries: []CatalogEntry{windowsEntry, linuxEntry}})
	if inspection.Platform != PlatformLinux {
		t.Fatalf("platform = %q", inspection.Platform)
	}
	if inspection.VerifiedEntry == nil || inspection.VerifiedEntry.Platform != PlatformLinux {
		t.Fatalf("verified entry = %+v", inspection.VerifiedEntry)
	}
	selected, ok := FindCompatibleEntryForPlatform(Catalog{Version: CatalogVersion, Entries: []CatalogEntry{windowsEntry, linuxEntry}}, CS2Info{BuildID: "27459479"}, PlatformLinux)
	if !ok || selected.Platform != PlatformLinux {
		t.Fatalf("Linux compatible entry = %+v, %v", selected, ok)
	}
	cache := newInspectionFileCache()
	defer cache.close()
	report := inspectCompatibility(cache, csgo, []Probe{{Name: "linux patch", Module: "libserver.so", Pattern: "48 89 54 24 ? 48 89 4C 24 ? 55 53", ExpectedOriginal: testLinuxServerCode, Patch: "90 90 90 90 90 90 90 90 90 90 90 90"}})
	if !report.Supported {
		t.Fatalf("Linux compatibility failed: %s", report.LogText())
	}
	if !strings.Contains(report.LogText(), "libserver.so") || !strings.Contains(report.LogText(), "libengine2.so") {
		t.Fatalf("Linux module report = %s", report.LogText())
	}
}

func TestLinuxELFProbeResults(t *testing.T) {
	csgo := writeTestCS2Tree(t)
	writeLinuxModules(t, csgo)
	check := func(probes []Probe, want string) CompatibilityReport {
		t.Helper()
		cache := newInspectionFileCache()
		defer cache.close()
		report := inspectCompatibility(cache, csgo, probes)
		if report.Supported || !strings.Contains(report.LogText(), want) {
			t.Fatalf("probe report = %s, want %q", report.LogText(), want)
		}
		return report
	}
	base := Probe{Name: "server", Module: "libserver.so", Pattern: "48 89 54 24 ? 48 89 4C 24 ? 55 53", ExpectedOriginal: testLinuxServerCode, Patch: "90 90 90 90 90 90 90 90 90 90 90 90"}
	missing := base
	missing.Name = "missing"
	missing.Pattern = "DE AD BE EF"
	missing.ExpectedOriginal = ""
	missing.Patch = ""
	check([]Probe{missing}, "MISSING")
	ambiguous := base
	ambiguous.Name = "ambiguous"
	ambiguous.Pattern = "48 89"
	ambiguous.ExpectedOriginal = ""
	ambiguous.Patch = ""
	writeLinuxModule(t, csgo, "libserver.so", bytes.Repeat(linuxServerBytes(), 2))
	check([]Probe{ambiguous}, "AMBIGUOUS")
	writeLinuxModules(t, csgo)
	bad := base
	bad.Name = "bad"
	bad.ExpectedOriginal = "48 89 54 24 08 48 89 4C 24 10 55 53"
	check([]Probe{bad}, "PATCH FAIL")
	out := base
	out.Name = "out"
	out.Offset = 100
	check([]Probe{out}, "outside executable section")
	if _, err := elfExecutableRangesAt(bytes.NewReader([]byte("not elf")), 7); err == nil {
		t.Fatal("elfExecutableRangesAt accepted non-ELF data")
	}
	var nonExec bytes.Buffer
	data := makeELF64(t, linuxServerBytes())
	copy(data[64+8:64+16], make([]byte, 8))
	nonExec.Write(data)
	if _, err := elfExecutableRangesAt(bytes.NewReader(nonExec.Bytes()), int64(nonExec.Len())); err == nil {
		t.Fatal("elfExecutableRangesAt accepted ELF without executable sections")
	}
}

func TestLinuxInstallModeBackupAndIgnoredCommands(t *testing.T) {
	isolatePreInstallFileBackupConfig(t)
	tmpRoot := t.TempDir()
	t.Setenv("TMPDIR", tmpRoot)
	t.Setenv("TMP", tmpRoot)
	t.Setenv("TEMP", tmpRoot)
	csgo := writeTestCS2Tree(t)
	writeLinuxModules(t, csgo)
	oldPayload := linuxInstallPayload()
	oldEntry, oldArchive := installLinuxTestArchive(t, "v1.4.10", oldPayload)
	if _, err := InstallPatchArchive(csgo, oldEntry, nil, oldArchive, nil); err != nil {
		t.Fatalf("Linux install: %v", err)
	}
	for _, f := range oldEntry.Files {
		info, err := os.Stat(filepath.Join(csgo, filepath.FromSlash(f.Path)))
		if err != nil {
			t.Fatalf("stat %s: %v", f.Path, err)
		}
		if runtime.GOOS != "windows" && info.Mode().Perm() != 0o644 {
			t.Fatalf("%s mode = %o, want 0644", f.Path, info.Mode().Perm())
		}
	}
	if _, err := os.Stat(filepath.Join(csgo, "Commands.txt")); !os.IsNotExist(err) {
		t.Fatalf("Commands.txt copied into CS2: %v", err)
	}
	catalog := Catalog{Version: CatalogVersion, Entries: []CatalogEntry{oldEntry}}
	if got := DetectInstalledPatch(csgo, catalog); got.State != InstalledStateInstalled || got.Tag != "v1.4.10" {
		t.Fatalf("installed = %+v", got)
	}
	if report := ValidateFilesForPlatform(csgo, catalog); !report.OK || report.Total != len(oldEntry.Files) {
		t.Fatalf("Linux file validation = %+v", report)
	}
	if err := os.WriteFile(filepath.Join(csgo, "cfg", "bot_buy.cfg"), []byte("local-cfg-edit"), 0o644); err != nil {
		t.Fatal(err)
	}
	newPayload := linuxInstallPayload()
	newPayload["addons/BotController/bin/linuxsteamrt64/BotController.so"] = []byte("linux-controller-v2")
	newEntry, newArchive := installLinuxTestArchive(t, "v1.4.11", newPayload)
	result, err := InstallPatchArchive(csgo, newEntry, &oldEntry, newArchive, nil)
	if err != nil {
		t.Fatalf("Linux update: %v", err)
	}
	if result.BackupCount == 0 || result.BackupDir == "" {
		t.Fatalf("Linux config backup missing: %+v", result)
	}
	entries, err := os.ReadDir(result.BackupDir)
	if err != nil {
		t.Fatal(err)
	}
	foundZip := false
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".zip") {
			foundZip = true
			files := readZipFiles(t, filepath.Join(result.BackupDir, e.Name()))
			if _, ok := files["cfg/bot_buy.cfg"]; !ok {
				t.Fatalf("backup zip files = %v", files)
			}
			for name := range files {
				if strings.HasSuffix(strings.ToLower(name), ".so") {
					t.Fatalf("binary .so backed up as text: %s", name)
				}
			}
		}
	}
	if !foundZip {
		t.Fatalf("no backup zip in %s", result.BackupDir)
	}
	if _, err := os.Stat(filepath.Join(csgo, "Commands.txt")); !os.IsNotExist(err) {
		t.Fatalf("Commands.txt copied on update: %v", err)
	}
	assertNoInstallTempDirs(t, tmpRoot)
}

func TestLinuxInstallRollbackPreservesPreviousFiles(t *testing.T) {
	isolatePreInstallFileBackupConfig(t)
	tmpRoot := t.TempDir()
	t.Setenv("TMPDIR", tmpRoot)
	t.Setenv("TMP", tmpRoot)
	t.Setenv("TEMP", tmpRoot)
	csgo := writeTestCS2Tree(t)
	writeLinuxModules(t, csgo)
	oldPayload := linuxInstallPayload()
	oldEntry, oldArchive := installLinuxTestArchive(t, "v1.4.10", oldPayload)
	if _, err := InstallPatchArchive(csgo, oldEntry, nil, oldArchive, nil); err != nil {
		t.Fatal(err)
	}
	markerPath := filepath.Join(csgo, "addons", "BotController", "bin", "linuxsteamrt64", "BotController.so")
	oldMarker, err := os.ReadFile(markerPath)
	if err != nil {
		t.Fatal(err)
	}
	oldGameinfo, err := os.ReadFile(filepath.Join(csgo, "gameinfo.gi"))
	if err != nil {
		t.Fatal(err)
	}
	newPayload := linuxInstallPayload()
	newPayload["gameinfo.gi"] = []byte("search\n{\n\tGame\tcsgo\n}\n")
	newPayload["addons/BotController/bin/linuxsteamrt64/BotController.so"] = []byte("linux-controller-v2")
	newPayload["cfg/new-linux.cfg"] = []byte("new")
	newEntry, newArchive := installLinuxTestArchive(t, "v1.4.11", newPayload)
	if _, err := InstallPatchArchive(csgo, newEntry, &oldEntry, newArchive, nil); err == nil {
		t.Fatal("Linux install succeeded despite settings failure")
	}
	if got, err := os.ReadFile(markerPath); err != nil || !bytes.Equal(got, oldMarker) {
		t.Fatalf("marker after rollback = %q, %v", got, err)
	}
	if got, err := os.ReadFile(filepath.Join(csgo, "gameinfo.gi")); err != nil || !bytes.Equal(got, oldGameinfo) {
		t.Fatalf("gameinfo after rollback = %q, %v", got, err)
	}
	if _, err := os.Stat(filepath.Join(csgo, "cfg", "new-linux.cfg")); !os.IsNotExist(err) {
		t.Fatalf("new file left after rollback: %v", err)
	}
	if _, err := os.Stat(filepath.Join(csgo, "Commands.txt")); !os.IsNotExist(err) {
		t.Fatalf("Commands.txt present after rollback: %v", err)
	}
	assertNoInstallTempDirs(t, tmpRoot)
}
