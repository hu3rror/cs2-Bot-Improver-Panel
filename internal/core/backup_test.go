package core

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "cs2bi-core-config-")
	if err != nil {
		panic(err)
	}
	home := filepath.Join(dir, "home")
	if err := os.MkdirAll(home, 0o755); err != nil {
		panic(err)
	}
	os.Setenv("HOME", home)
	os.Setenv("USERPROFILE", home)
	os.Setenv("ProgramFiles", filepath.Join(dir, "program-files"))
	os.Setenv("ProgramFiles(x86)", filepath.Join(dir, "program-files-x86"))
	os.Setenv("XDG_CONFIG_HOME", dir)
	os.Setenv("APPDATA", dir)
	os.Setenv("LOCALAPPDATA", dir)
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

func TestBackupOnceMirrorsToConfigDirAndPreservesFirst(t *testing.T) {
	src := filepath.Join(t.TempDir(), "steamapps", "common", "Counter-Strike Global Offensive", "game", "csgo", "gameinfo.gi")
	writeTestFile(t, src, "one")
	if err := BackupOnce(src); err != nil {
		t.Fatal(err)
	}
	dst, err := backupPath(src)
	if err != nil {
		t.Fatal(err)
	}
	if got := readTestFile(t, dst); got != "one" {
		t.Fatalf("backup = %q, want one", got)
	}
	if _, err := os.Stat(src + ".bak"); !os.IsNotExist(err) {
		t.Fatalf("unexpected beside-file backup: %v", err)
	}
	writeTestFile(t, src, "two")
	if err := BackupOnce(src); err != nil {
		t.Fatal(err)
	}
	if got := readTestFile(t, dst); got != "one" {
		t.Fatalf("backup = %q, want original one", got)
	}
}
