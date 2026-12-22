package core

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func entryFileForTest(t *testing.T, rel string, data []byte) CatalogFile {
	t.Helper()
	sum := sha256.Sum256(data)
	return CatalogFile{Path: rel, Size: int64(len(data)), SHA256: hex.EncodeToString(sum[:])}
}

func TestValidateFilesForEntryUsesCatalogManifest(t *testing.T) {
	csgo := writeTestCS2Tree(t)
	first := entryFileForTest(t, "gameinfo.gi", []byte("gameinfo"))
	second := entryFileForTest(t, "cfg/my_bot_normal_config.cfg", []byte("cfg"))
	entry := testEntryWithProbes("v1.4.11", "27459479", testProbe())
	entry.Files = []CatalogFile{first, second}
	entry.Markers = []CatalogFile{first}

	if err := os.WriteFile(filepath.Join(csgo, "gameinfo.gi"), []byte("gameinfo"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(csgo, "cfg"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(csgo, "cfg", "my_bot_normal_config.cfg"), []byte("cfg"), 0o644); err != nil {
		t.Fatal(err)
	}
	report := ValidateFilesForEntry(csgo, entry)
	if !report.OK || report.Total != 2 || report.Present != 2 {
		t.Fatalf("present report = %+v", report)
	}

	if err := os.Remove(filepath.Join(csgo, "cfg", "my_bot_normal_config.cfg")); err != nil {
		t.Fatal(err)
	}
	report = ValidateFilesForEntry(csgo, entry)
	if report.OK || len(report.Missing) != 1 || report.Missing[0] != second.Path {
		t.Fatalf("missing report = %+v", report)
	}

	if err := os.MkdirAll(filepath.Join(csgo, "..", "cfg"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(csgo, "..", second.Path), []byte("cfg"), 0o644); err != nil {
		t.Fatal(err)
	}
	report = ValidateFilesForEntry(csgo, entry)
	if report.OK || len(report.Misplaced) != 1 || report.Misplaced[0] != second.Path {
		t.Fatalf("misplaced report = %+v", report)
	}

	report = ValidateFilesForEntry(filepath.Join(t.TempDir(), "missing"), entry)
	if report.OK || len(report.Missing) != 2 {
		t.Fatalf("invalid directory report = %+v", report)
	}

	if legacy := ValidateFiles(csgo); legacy.Total != len(ExpectedFiles) {
		t.Fatalf("legacy total = %d, want %d", legacy.Total, len(ExpectedFiles))
	}
}
