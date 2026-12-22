package core

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func makePE64(t *testing.T, code []byte) []byte {
	t.Helper()
	const (
		peOff      = 0x80
		rawOffset  = 0x200
		optSize    = 0xF0
		sectionOff = peOff + 4 + 20 + optSize
	)
	if sectionOff+40 > rawOffset {
		t.Fatal("PE header layout overlaps section data")
	}
	data := make([]byte, rawOffset+len(code))
	copy(data[rawOffset:], code)
	data[0], data[1] = 'M', 'Z'
	binary.LittleEndian.PutUint32(data[0x3c:0x40], peOff)
	copy(data[peOff:peOff+4], []byte{'P', 'E', 0, 0})
	coff := peOff + 4
	binary.LittleEndian.PutUint16(data[coff:coff+2], 0x8664)
	binary.LittleEndian.PutUint16(data[coff+2:coff+4], 1)
	binary.LittleEndian.PutUint16(data[coff+16:coff+18], optSize)
	opt := coff + 20
	binary.LittleEndian.PutUint16(data[opt:opt+2], 0x20b)
	sec := sectionOff
	binary.LittleEndian.PutUint32(data[sec+8:sec+12], uint32(len(code)))
	binary.LittleEndian.PutUint32(data[sec+16:sec+20], uint32(len(code)))
	binary.LittleEndian.PutUint32(data[sec+20:sec+24], rawOffset)
	binary.LittleEndian.PutUint32(data[sec+36:sec+40], 0x20000000)
	return data
}

func writeTestCS2Tree(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	game := filepath.Join(root, "steamapps", "common", "Counter-Strike Global Offensive", "game")
	csgo := filepath.Join(game, "csgo")
	if err := os.MkdirAll(filepath.Join(csgo, "bin", "win64"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(game, "bin", "win64"), 0o755); err != nil {
		t.Fatal(err)
	}
	manifest := "\"AppState\"\n{\n\t\"appid\"\t\t\"730\"\n\t\"buildid\"\t\t\"27459479\"\n}\n"
	if err := os.WriteFile(filepath.Join(root, "steamapps", "appmanifest_730.acf"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(csgo, "pak01_dir.vpk"), []byte("vpk"), 0o644); err != nil {
		t.Fatal(err)
	}
	steamInf := "\xef\xbb\xbfClientVersion=2000955\r\nServerVersion=2000955\r\nPatchVersion=1.42.0.2\r\nSourceRevision=11349698\r\nVersionDate=Dec 16 2026\r\n"
	if err := os.WriteFile(filepath.Join(csgo, "steam.inf"), []byte(steamInf), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(csgo, "bin", "win64", "server.dll"), makePE64(t, []byte("empty")), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(game, "bin", "win64", "engine2.dll"), makePE64(t, []byte("empty")), 0o644); err != nil {
		t.Fatal(err)
	}
	return csgo
}

func writeModule(t *testing.T, csgo, module string, code []byte) {
	t.Helper()
	if err := os.WriteFile(modulePath(csgo, module), makePE64(t, code), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestInspectCompatibilityProbeResults(t *testing.T) {
	pattern := "48 89 5C 24 ?"
	serverCode := []byte{
		0x90, 0x90, 0x90, 0x90,
		0x48, 0x89, 0x5C, 0x24, 0x08,
		0xEB, 0xFE,
	}
	csgo := writeTestCS2Tree(t)
	writeModule(t, csgo, "server.dll", serverCode)
	writeModule(t, csgo, "engine2.dll", []byte{0xAA, 0xBB, 0xCC, 0xDD, 0x11, 0x22})
	serverPath := modulePath(csgo, "server.dll")
	before, err := os.ReadFile(serverPath)
	if err != nil {
		t.Fatal(err)
	}

	okProbe := Probe{
		Name:             "server patch",
		Module:           "server.dll",
		Pattern:          pattern,
		ExpectedOriginal: "48 89 5C 24 08",
		Patch:            "90 90 90 90 90",
		Offset:           0,
	}
	report := InspectCompatibility(csgo, []Probe{
		okProbe,
		{Name: "engine unique", Module: "engine2.dll", Pattern: "AA BB CC ? 11"},
	})
	if !report.Supported {
		t.Fatalf("expected compatibility, got %s", report.LogText())
	}
	if !strings.Contains(report.LogText(), "2/2 match") {
		t.Fatalf("report missing count: %s", report.LogText())
	}

	report = InspectCompatibility(csgo, []Probe{
		{Name: "missing", Module: "server.dll", Pattern: "DE AD BE EF"},
	})
	if report.Supported || !strings.Contains(report.LogText(), "MISSING") {
		t.Fatalf("missing probe report = %s", report.LogText())
	}
	report = InspectCompatibility(csgo, []Probe{
		{Name: "ambiguous", Module: "server.dll", Pattern: "90 90"},
	})
	if report.Supported || !strings.Contains(report.LogText(), "AMBIGUOUS") {
		t.Fatalf("ambiguous probe report = %s", report.LogText())
	}
	badPatch := okProbe
	badPatch.Name = "bad patch"
	badPatch.ExpectedOriginal = "48 89 5C 24 09"
	report = InspectCompatibility(csgo, []Probe{badPatch})
	if report.Supported || !strings.Contains(report.LogText(), "PATCH FAIL") {
		t.Fatalf("patch mismatch report = %s", report.LogText())
	}
	outOfSection := okProbe
	outOfSection.Name = "out of section"
	outOfSection.Offset = len(serverCode)
	report = InspectCompatibility(csgo, []Probe{outOfSection})
	if report.Supported || !strings.Contains(report.LogText(), "outside executable section") {
		t.Fatalf("out of section report = %s", report.LogText())
	}
	report = InspectCompatibility(csgo, nil)
	if report.Supported {
		t.Fatal("empty probe set reported compatible")
	}
	report = InspectCompatibility(csgo, []Probe{{Name: "bad module", Module: "client.dll", Pattern: "AA"}})
	if report.Supported {
		t.Fatal("unsupported module reported compatible")
	}

	after, err := os.ReadFile(serverPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("compatibility inspection changed server.dll")
	}
}

func TestInspectCS2InfoReadsManifestAndSteamInf(t *testing.T) {
	csgo := writeTestCS2Tree(t)
	info, err := InspectCS2Info(csgo)
	if err != nil {
		t.Fatalf("InspectCS2Info: %v", err)
	}
	if info.BuildID != "27459479" || info.PatchVersion != "1.42.0.2" || info.SourceRevision != "11349698" {
		t.Fatalf("info = %+v", info)
	}
	if info.ClientVersion != "2000955" || info.ServerVersion != "2000955" {
		t.Fatalf("versions = %+v", info)
	}

	if err := os.Remove(filepath.Join(csgo, "steam.inf")); err != nil {
		t.Fatal(err)
	}
	if _, err := InspectCS2Info(csgo); err == nil {
		t.Fatal("InspectCS2Info succeeded without steam.inf")
	}
	root := SteamRootFromCSGO(csgo)
	if err := os.WriteFile(filepath.Join(root, "steamapps", "appmanifest_730.acf"), []byte("\"AppState\" { }"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(csgo, "steam.inf"), []byte("PatchVersion=1.42.0.2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := InspectCS2Info(csgo); err == nil {
		t.Fatal("InspectCS2Info succeeded without buildid")
	}
}

func testEntryWithProbes(tag, buildID string, probes ...Probe) CatalogEntry {
	file := CatalogFile{Path: "gameinfo.gi", Size: 1, SHA256: testSHA("aa")}
	return CatalogEntry{
		Tag:     tag,
		Asset:   CatalogAsset{Name: "patch.zip", URL: "https://example.com/patch.zip", Size: 1, SHA256: testSHA("bb")},
		Files:   []CatalogFile{file},
		Markers: []CatalogFile{file},
		Probes:  probes,
		Verification: Verification{
			BuildID:        buildID,
			ProbeSetSHA256: ProbeSetHash(probes),
		},
	}
}

func TestFindVerifiedEntrySkipsFailedProbeEntry(t *testing.T) {
	csgo := writeTestCS2Tree(t)
	writeModule(t, csgo, "server.dll", []byte{0x48, 0x89, 0x5C, 0x24, 0x08, 0x90})
	writeModule(t, csgo, "engine2.dll", []byte{0x11, 0x22, 0x33, 0x44})
	goodProbe := Probe{Name: "good", Module: "server.dll", Pattern: "48 89 5C 24 ?"}
	badProbe := Probe{Name: "bad", Module: "server.dll", Pattern: "DE AD BE EF"}

	c := Catalog{Version: CatalogVersion, Entries: []CatalogEntry{
		testEntryWithProbes("v1.4.11", "27459479", badProbe),
		testEntryWithProbes("v1.4.10", "27459479", goodProbe),
		testEntryWithProbes("v1.4.9", "27459478", goodProbe),
	}}
	if err := ValidateCatalog(c); err != nil {
		t.Fatalf("fixture catalog invalid: %v", err)
	}
	entry, ok := FindVerifiedEntry(csgo, c)
	if !ok || entry.Tag != "v1.4.10" {
		t.Fatalf("FindVerifiedEntry = %q, %v; want v1.4.10", entry.Tag, ok)
	}
	c.Entries = []CatalogEntry{testEntryWithProbes("v1.4.10", "27459478", goodProbe)}
	if entry, ok := FindVerifiedEntry(csgo, c); ok {
		t.Fatalf("FindVerifiedEntry matched wrong build: %q", entry.Tag)
	}
}

func TestDetectInstalledPatchStates(t *testing.T) {
	csgo := writeTestCS2Tree(t)
	marker := CatalogFile{Path: "addons/BotImprover.dll", Size: 4, SHA256: testSHA("11")}
	e := testCatalogEntry("v1.4.10")
	e.Files = []CatalogFile{marker}
	e.Markers = []CatalogFile{marker}
	c := Catalog{Version: CatalogVersion, Entries: []CatalogEntry{e}}
	if err := ValidateCatalog(c); err != nil {
		t.Fatalf("fixture catalog invalid: %v", err)
	}

	state := DetectInstalledPatch(csgo, c)
	if state.State != InstalledStateNotInstalled || state.Tag != "" {
		t.Fatalf("fresh state = %+v", state)
	}
	markerPath := filepath.Join(csgo, "addons", "BotImprover.dll")
	if err := os.MkdirAll(filepath.Dir(markerPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(markerPath, []byte("wrong"), 0o644); err != nil {
		t.Fatal(err)
	}
	state = DetectInstalledPatch(csgo, c)
	if state.State != InstalledStateUnknown || state.Tag != "" {
		t.Fatalf("mismatched marker state = %+v", state)
	}

	markerData := []byte("good")
	marker.SHA256 = sha256Hex(markerData)
	marker.Size = int64(len(markerData))
	e.Files = []CatalogFile{marker}
	e.Markers = []CatalogFile{marker}
	c.Entries[0] = e
	c.Entries[0].Verification.ProbeSetSHA256 = ProbeSetHash(c.Entries[0].Probes)
	if err := ValidateCatalog(c); err != nil {
		t.Fatalf("fixture catalog invalid: %v", err)
	}
	if err := os.WriteFile(markerPath, markerData, 0o644); err != nil {
		t.Fatal(err)
	}
	state = DetectInstalledPatch(csgo, c)
	if state.State != InstalledStateInstalled || state.Tag != "v1.4.10" {
		t.Fatalf("installed state = %+v", state)
	}
	if got := InstalledPatchTag(csgo, c); got != "v1.4.10" {
		t.Fatalf("InstalledPatchTag = %q", got)
	}
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
