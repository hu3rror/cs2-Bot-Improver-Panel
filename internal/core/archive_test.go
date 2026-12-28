package core

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

const (
	testServerPattern = "48 89 54 24 ? 48 89 4C 24 ? 55 53"
	testServerOrig    = "48 89 54 24 08 48 89 4C 24 10 55 53"
	testServerPatch   = "90 90 90 90 90 90 90 90 90 90 90 90"
)

type testZipEntry struct {
	name string
	data []byte
	mode os.FileMode
}

func writeTestZip(t *testing.T, entries []testZipEntry) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "patch.zip")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	for _, e := range entries {
		h := &zip.FileHeader{Name: e.name, Method: zip.Deflate}
		if e.mode != 0 {
			h.SetMode(e.mode)
		}
		w, err := zw.CreateHeader(h)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(e.data); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

func testUpstreamPayload() map[string][]byte {
	return map[string][]byte{
		"gameinfo.gi":                                      []byte("search\n\t\t\tGame\tcsgo\n"),
		"cfg/bot_buy.cfg":                                  []byte("bot_buy\n"),
		"cfg/my_bot_normal_config.cfg":                     []byte("bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer weapons 1\n"),
		"cfg/my_bot_ffa_config.cfg":                        []byte("bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer weapons 1\n"),
		"cfg/my_bot_rush_config.cfg":                       []byte("bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer weapons 1\n"),
		"addons/metamod/bin/win64/metamod.2.cs2.dll":       []byte("metamod"),
		"addons/BotController/bin/win64/BotController.dll": []byte("controller"),
		"addons/BotHider/bin/win64/BotHider.dll":           []byte("hider"),
		"addons/BotController/gamedata/gamedata.json": []byte(`{
			"BuyState": {
				"signatures": {
					"library": "server",
					"windows": {
						"signature": "` + testServerPattern + `",
						"expectedOriginal": "` + testServerOrig + `",
						"patch": "` + testServerPatch + `",
						"offset": 0
					}
				}
			}
		}`),
		"addons/BotHider/gamedata/gamedata.json": []byte(`{
			"SomeFunc": {
				"library": "engine2",
				"windows": "AA BB CC DD EE"
			}
		}`),
		"addons/counterstrikesharp/gamedata/gamedata.json": []byte(`{not valid json`),
	}
}

func entriesForPayload(root string, payload map[string][]byte) []testZipEntry {
	keys := make([]string, 0, len(payload))
	for k := range payload {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]testZipEntry, 0, len(keys))
	for _, k := range keys {
		name := k
		if root != "" {
			name = strings.TrimSuffix(root, "/") + "/" + k
		}
		out = append(out, testZipEntry{name: name, data: payload[k]})
	}
	return out
}

func TestInspectArchiveDetectsRootHashesMarkersAndProbes(t *testing.T) {
	root := "Counter-Strike Global Offensive/game/csgo"
	payload := testUpstreamPayload()
	first := entryFileForTest(t, "gameinfo.gi", payload["gameinfo.gi"])
	first.Path = "gameinfo.gi"
	archivePath := writeTestZip(t, entriesForPayload(root, payload))

	inspection, err := InspectArchive(archivePath)
	if err != nil {
		t.Fatalf("InspectArchive: %v", err)
	}
	if inspection.ArchiveRoot != root {
		t.Fatalf("archive root = %q, want %q", inspection.ArchiveRoot, root)
	}
	if len(inspection.Files) != len(payload) {
		t.Fatalf("files = %d, want %d", len(inspection.Files), len(payload))
	}
	if len(inspection.Markers) != 3 {
		t.Fatalf("markers = %d, want 3", len(inspection.Markers))
	}
	if len(inspection.Probes) != 2 {
		t.Fatalf("probes = %d, want 2: %+v", len(inspection.Probes), inspection.Probes)
	}
	for i := 1; i < len(inspection.Files); i++ {
		if inspection.Files[i-1].Path >= inspection.Files[i].Path {
			t.Fatalf("files not sorted: %q >= %q", inspection.Files[i-1].Path, inspection.Files[i].Path)
		}
	}
	foundGameinfo := false
	for _, f := range inspection.Files {
		if f.Path == "gameinfo.gi" {
			foundGameinfo = true
			if f.Size != first.Size || f.SHA256 != first.SHA256 {
				t.Fatalf("gameinfo file = %+v, want %+v", f, first)
			}
		}
	}
	if !foundGameinfo {
		t.Fatal("gameinfo.gi missing from inspection")
	}
	modules := map[string]bool{}
	for _, p := range inspection.Probes {
		if strings.Contains(p.Name, "addons/counterstrikesharp/gamedata/") {
			t.Fatalf("excluded shared gamedata probe extracted: %+v", p)
		}
		modules[p.Module] = true
		if p.Name == "addons/BotController/gamedata/gamedata.json:BuyState.signatures.windows" {
			if p.Pattern != testServerPattern || p.ExpectedOriginal != testServerOrig || p.Patch != testServerPatch || p.Offset != 0 {
				t.Fatalf("patch probe = %+v", p)
			}
		}
	}
	if !modules["server.dll"] || !modules["engine2.dll"] {
		t.Fatalf("probe modules = %v", modules)
	}
}

func TestInspectArchiveSupportsEmptyRootAndNestedRoot(t *testing.T) {
	payload := testUpstreamPayload()
	for _, root := range []string{"", "wrapper/payload"} {
		t.Run(root, func(t *testing.T) {
			archivePath := writeTestZip(t, entriesForPayload(root, payload))
			inspection, err := InspectArchive(archivePath)
			if err != nil {
				t.Fatalf("InspectArchive: %v", err)
			}
			if inspection.ArchiveRoot != root {
				t.Fatalf("archive root = %q, want %q", inspection.ArchiveRoot, root)
			}
			if len(inspection.Files) != len(payload) {
				t.Fatalf("files = %d, want %d", len(inspection.Files), len(payload))
			}
		})
	}
}

func TestInspectArchiveRejectsUnsafeAndInvalidArchives(t *testing.T) {
	payload := testUpstreamPayload()
	base := func(extra ...testZipEntry) []testZipEntry {
		return append(entriesForPayload("", payload), extra...)
	}
	cases := []struct {
		name    string
		entries []testZipEntry
	}{
		{
			name:    "traversal path",
			entries: base(testZipEntry{name: "../evil.txt", data: []byte("x")}),
		},
		{
			name:    "traversal directory",
			entries: base(testZipEntry{name: "../evil/"}),
		},
		{
			name:    "absolute directory",
			entries: base(testZipEntry{name: "/evil/"}),
		},
		{
			name:    "drive directory",
			entries: base(testZipEntry{name: "C:/evil/"}),
		},
		{
			name:    "backslash traversal",
			entries: base(testZipEntry{name: `..\evil.txt`, data: []byte("x")}),
		},
		{
			name:    "absolute path",
			entries: base(testZipEntry{name: "/evil.txt", data: []byte("x")}),
		},
		{
			name:    "drive path",
			entries: base(testZipEntry{name: "C:/evil.txt", data: []byte("x")}),
		},
		{
			name: "case collision",
			entries: base(
				testZipEntry{name: "CFG/BOT_BUY.CFG", data: []byte("dup")},
			),
		},
		{
			name: "symlink",
			entries: base(
				testZipEntry{name: "link.txt", data: []byte("../target"), mode: os.ModeSymlink | 0o777},
			),
		},
		{
			name: "no marker files",
			entries: func() []testZipEntry {
				p := testUpstreamPayload()
				for path := range p {
					if strings.HasSuffix(path, ".dll") {
						delete(p, path)
					}
				}
				return entriesForPayload("", p)
			}(),
		},
		{
			name:    "no payload root",
			entries: []testZipEntry{{name: "readme.txt", data: []byte("hello")}},
		},
		{
			name: "invalid gamedata",
			entries: func() []testZipEntry {
				p := testUpstreamPayload()
				p["addons/BotController/gamedata/gamedata.json"] = []byte("{bad")
				return entriesForPayload("", p)
			}(),
		},
		{
			name: "unsupported library",
			entries: func() []testZipEntry {
				p := testUpstreamPayload()
				p["addons/BotHider/gamedata/gamedata.json"] = []byte(`{"F":{"library":"client","windows":"AA BB"}}`)
				return entriesForPayload("", p)
			}(),
		},
		{
			name: "invalid probe pattern",
			entries: func() []testZipEntry {
				p := testUpstreamPayload()
				p["addons/BotHider/gamedata/gamedata.json"] = []byte(`{"F":{"library":"engine2","windows":"ZZ BB"}}`)
				return entriesForPayload("", p)
			}(),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			archivePath := writeTestZip(t, tc.entries)
			if _, err := InspectArchive(archivePath); err == nil {
				t.Fatal("InspectArchive accepted invalid archive")
			}
		})
	}
	if _, err := InspectArchive(filepath.Join(t.TempDir(), "missing.zip")); err == nil {
		t.Fatal("InspectArchive accepted missing file")
	}
	invalidZip := filepath.Join(t.TempDir(), "invalid.zip")
	if err := os.WriteFile(invalidZip, []byte("not a zip"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := InspectArchive(invalidZip); err == nil {
		t.Fatal("InspectArchive accepted invalid zip")
	}
}

func TestArchiveInspectionHashesData(t *testing.T) {
	payload := testUpstreamPayload()
	archivePath := writeTestZip(t, entriesForPayload("", payload))
	inspection, err := InspectArchive(archivePath)
	if err != nil {
		t.Fatal(err)
	}
	data := payload["addons/BotController/bin/win64/BotController.dll"]
	sum := sha256.Sum256(data)
	want := hex.EncodeToString(sum[:])
	found := false
	for _, f := range inspection.Files {
		if f.Path == "addons/BotController/bin/win64/BotController.dll" {
			found = true
			if f.Size != int64(len(data)) || f.SHA256 != want {
				t.Fatalf("file = %+v, want size=%d hash=%s", f, len(data), want)
			}
		}
	}
	if !found {
		t.Fatal("BotController.dll missing")
	}
	if len(bytes.TrimSpace([]byte(inspection.Files[0].SHA256))) != 64 {
		t.Fatal("unexpected hash length")
	}
}

func TestInspectArchiveDetectsRootWithoutFixedFileList(t *testing.T) {
	entries := []testZipEntry{
		{name: "new-layout/csgo/addons/metamod/bin/win64/metamod.2.cs2.dll", data: []byte("metamod")},
		{name: "new-layout/csgo/addons/BotHider/gamedata/gamedata.json", data: []byte(`{"F":{"library":"server","windows":"AA BB CC DD"}}`)},
	}
	inspection, err := InspectArchive(writeTestZip(t, entries))
	if err != nil {
		t.Fatalf("InspectArchive: %v", err)
	}
	if inspection.ArchiveRoot != "new-layout/csgo" {
		t.Fatalf("archive root = %q", inspection.ArchiveRoot)
	}
	if len(inspection.Files) != 2 || len(inspection.Markers) != 1 || len(inspection.Probes) != 1 {
		t.Fatalf("inspection = files %d markers %d probes %d", len(inspection.Files), len(inspection.Markers), len(inspection.Probes))
	}
}

func TestInspectArchiveAcceptsCleanDirectoryEntries(t *testing.T) {
	payload := testUpstreamPayload()
	root := "wrapper/payload"
	entries := append([]testZipEntry{
		{name: "wrapper/"},
		{name: root + "/"},
		{name: root + "/cfg/"},
	}, entriesForPayload(root, payload)...)
	inspection, err := InspectArchive(writeTestZip(t, entries))
	if err != nil {
		t.Fatalf("InspectArchive: %v", err)
	}
	if inspection.ArchiveRoot != root {
		t.Fatalf("archive root = %q, want %q", inspection.ArchiveRoot, root)
	}
	if len(inspection.Files) != len(payload) {
		t.Fatalf("files = %d, want %d", len(inspection.Files), len(payload))
	}
}

func TestArchiveExtractsPluginGamedataUnderSharedDirectory(t *testing.T) {
	payload := testUpstreamPayload()
	payload["addons/counterstrikesharp/plugins/Test.dll"] = []byte("plugin")
	payload["addons/counterstrikesharp/gamedata/inventory-simulator.json"] = []byte(`{
		"PluginFunc": {
			"library": "server",
			"windows": "AA BB CC DD",
			"linux": "11 22 33 44"
		}
	}`)
	archivePath := writeTestZip(t, entriesForPayload("", payload))
	for _, platform := range []string{PlatformWindows, PlatformLinux} {
		inspection, err := InspectArchiveForPlatform(archivePath, platform)
		if err != nil {
			t.Fatalf("%s: InspectArchiveForPlatform: %v", platform, err)
		}
		foundPlugin := false
		for _, p := range inspection.Probes {
			if strings.Contains(p.Name, "counterstrikesharp/gamedata/gamedata.json") {
				t.Fatalf("%s: global gamedata probe extracted: %+v", platform, p)
			}
			if p.Name == "addons/counterstrikesharp/gamedata/inventory-simulator.json:PluginFunc."+platform {
				foundPlugin = true
			}
		}
		if !foundPlugin {
			t.Fatalf("%s: plugin gamedata probe missing: %+v", platform, inspection.Probes)
		}
	}
}
