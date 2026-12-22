//go:build darwin

package core

import "os/exec"

func CS2Running() bool {
	return exec.Command("pgrep", "-x", "cs2").Run() == nil
}

func SteamRunning() bool {
	return exec.Command("pgrep", "-x", "Steam").Run() == nil
}
