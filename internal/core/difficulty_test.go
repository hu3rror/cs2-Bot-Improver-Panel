package core

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadModeMissingAndUnrecognized(t *testing.T) {
	csgo := filepath.Join(t.TempDir(), "game", "csgo")
	if err := os.MkdirAll(csgo, 0o755); err != nil {
		t.Fatal(err)
	}
	if info := ReadMode(csgo, "bots"); info.Current != "" {
		t.Fatalf("missing gameinfo.gi current = %q, want empty", info.Current)
	}
	unrecognized := "SearchPaths\n{\n\tGame\tcsgo/overrides/botprofile.vpk\n}\n"
	if err := os.WriteFile(filepath.Join(csgo, "gameinfo.gi"), []byte(unrecognized), 0o644); err != nil {
		t.Fatal(err)
	}
	if info := ReadMode(csgo, "online"); info.Current != "" {
		t.Fatalf("unrecognized gameinfo.gi current = %q, want empty", info.Current)
	}
}

func TestReadDifficultyMissingAndMismatchedActive(t *testing.T) {
	csgo := filepath.Join(t.TempDir(), "game", "csgo")
	writeOverride := func(level, content string) {
		t.Helper()
		dir := filepath.Join(csgo, "overrides", level)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "botprofile.vpk"), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writeOverride("Low", "low")
	writeOverride("High", "high")

	info := ReadDifficulty(csgo)
	if info.ActivePresent || info.Current != "" || len(info.Available) != 2 {
		t.Fatalf("missing active = %+v", info)
	}

	if err := os.WriteFile(filepath.Join(csgo, "overrides", "botprofile.vpk"), []byte("stale"), 0o644); err != nil {
		t.Fatal(err)
	}
	info = ReadDifficulty(csgo)
	if !info.ActivePresent || info.Current != "" {
		t.Fatalf("mismatched active = %+v", info)
	}
}

func TestSetDifficultyRebuildsActiveProfile(t *testing.T) {
	csgo := filepath.Join(t.TempDir(), "game", "csgo")
	dir := filepath.Join(csgo, "overrides", "High")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "botprofile.vpk"), []byte("high"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := SetDifficulty(csgo, "High"); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(csgo, "overrides", "botprofile.vpk"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "high" {
		t.Fatalf("active profile = %q, want high", got)
	}
	if info := ReadDifficulty(csgo); info.Current != "High" || !info.ActivePresent {
		t.Fatalf("active difficulty = %+v", info)
	}
}
