package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

func TestPrepareAcceptsBundledLocalSkinPluginArchive(t *testing.T) {
	archive := filepath.Join("..", "..", "internal", "core", "local_skin_plugin", core.LocalSkinPluginArchiveName)
	assetURL := core.LocalSkinPluginForkRepository + "/raw/" + core.LocalSkinPluginArtifactCommit + "/dist/" + core.LocalSkinPluginArchiveName
	for _, platform := range []string{core.PlatformWindows, core.PlatformLinux} {
		out := filepath.Join(t.TempDir(), platform+".json")
		err := runPrepare([]string{
			"-archive", archive,
			"-tag", "v" + core.LocalSkinPluginVersion,
			"-asset-url", assetURL,
			"-build-id", "27459479",
			"-platform", platform,
			"-out", out,
		})
		if err != nil {
			t.Fatalf("%s: runPrepare: %v", platform, err)
		}
		data, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		catalog, err := core.ParseCatalog(data)
		if err != nil {
			t.Fatalf("%s: ParseCatalog: %v", platform, err)
		}
		if len(catalog.Entries) != 1 {
			t.Fatalf("%s: entries = %d", platform, len(catalog.Entries))
		}
		entry := catalog.Entries[0]
		if len(entry.Files) != 7 || len(entry.Markers) != 1 || len(entry.Probes) != 19 {
			t.Fatalf("%s: files=%d markers=%d probes=%d", platform, len(entry.Files), len(entry.Markers), len(entry.Probes))
		}
		if entry.Asset.Size != core.LocalSkinPluginArchiveSize || entry.Asset.SHA256 != core.LocalSkinPluginArchiveSHA256 {
			t.Fatalf("%s: asset = %+v", platform, entry.Asset)
		}
		if entry.Asset.URL != assetURL {
			t.Fatalf("%s: asset URL = %q, want %q", platform, entry.Asset.URL, assetURL)
		}
	}
}
