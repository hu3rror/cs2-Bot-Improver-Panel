//go:build linux

package core

import (
	"os"
	"path/filepath"
	"strings"
)

var linuxProcRoot = "/proc"

func linuxProcessRunning(names ...string) bool {
	entries, err := os.ReadDir(linuxProcRoot)
	if err != nil {
		return false
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		b, err := os.ReadFile(filepath.Join(linuxProcRoot, e.Name(), "comm"))
		if err != nil {
			continue
		}
		name := strings.TrimSpace(string(b))
		for _, target := range names {
			if name == target {
				return true
			}
		}
	}
	return false
}

func CS2Running() bool {
	return linuxProcessRunning("cs2", "cs2linux", "cs2_linux", "cs2.exe")
}

func SteamRunning() bool {
	return linuxProcessRunning("steam", "steamwebhelper")
}
