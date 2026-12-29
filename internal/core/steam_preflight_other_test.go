//go:build !windows

package core

import (
	"os"
	"path/filepath"
	"testing"
)

func requireIsolatedSteam(t *testing.T) {
	t.Helper()
}

func TestPreflightLaunchOptionsChecksDirectoryWritability(t *testing.T) {
	requireIsolatedSteam(t)
	root := t.TempDir()
	csgo := filepath.Join(root, "steamapps", "common", "Counter-Strike Global Offensive", "game", "csgo")
	if err := os.MkdirAll(csgo, 0o755); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "userdata", "111", "config")
	path := filepath.Join(dir, "localconfig.vdf")
	writeTestFile(t, path, sampleLocalConfig)
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
	if err := PreflightLaunchOptions(csgo); err == nil {
		t.Fatal("read-only launch options directory passed preflight")
	}
}
