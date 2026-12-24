//go:build linux

package core

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLinuxProcessDetection(t *testing.T) {
	old := linuxProcRoot
	linuxProcRoot = t.TempDir()
	t.Cleanup(func() { linuxProcRoot = old })
	writeComm := func(pid, comm string) {
		t.Helper()
		dir := filepath.Join(linuxProcRoot, pid)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "comm"), []byte(comm+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writeComm("10", "cs2")
	if !CS2Running() || SteamRunning() {
		t.Fatalf("native cs2 detection: cs2=%v steam=%v", CS2Running(), SteamRunning())
	}
	writeComm("11", "cs2.exe")
	if !CS2Running() {
		t.Fatal("Proton cs2.exe not detected")
	}
	writeComm("12", "steam")
	if !SteamRunning() {
		t.Fatal("native steam not detected")
	}
	writeComm("13", "steamwebhelper")
	if !SteamRunning() {
		t.Fatal("steamwebhelper not detected")
	}
	if linuxProcessRunning("definitely-not-running") {
		t.Fatal("unknown process matched")
	}
}
