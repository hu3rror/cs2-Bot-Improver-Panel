package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

func TestStartupCleanupFixedList(t *testing.T) {
	requireIsolatedSteam(t)
	root := t.TempDir()
	csgo := filepath.Join(root, "steamapps", "common", "Counter-Strike Global Offensive", "game", "csgo")
	write := func(path, body string) {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(csgo, "gameinfo.gi"), "Game\tcsgo\n")
	legacy := filepath.Join(csgo, "gameinfo.gi.bak")
	write(legacy, "old")
	keep := filepath.Join(csgo, "cfg", "my_bot_rush_config.cfg.bak")
	write(keep, "keep")
	cfg := core.DefaultConfig()
	cfg.CSGOPath = csgo
	a := newApp(filepath.Join(t.TempDir(), "config.json"), cfg)
	a.refresh(true)
	if _, err := os.Stat(legacy); !os.IsNotExist(err) {
		t.Fatalf("startup cleanup did not remove legacy backup: %v", err)
	}
	if _, err := os.Stat(keep); err != nil {
		t.Fatalf("startup cleanup removed unlisted backup: %v", err)
	}
	write(legacy, "old")
	a.refresh(true)
	if _, err := os.Stat(legacy); err != nil {
		t.Fatalf("cleanup ran outside startup: %v", err)
	}
}
