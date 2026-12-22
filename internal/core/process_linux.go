//go:build linux

package core

import (
	"os"
	"path/filepath"
	"strings"
)

func linuxProcessRunning(names ...string) bool {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return false
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		b, err := os.ReadFile(filepath.Join("/proc", e.Name(), "comm"))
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
	return linuxProcessRunning("cs2", "cs2linux")
}

func SteamRunning() bool {
	return linuxProcessRunning("steam", "steamwebhelper")
}
