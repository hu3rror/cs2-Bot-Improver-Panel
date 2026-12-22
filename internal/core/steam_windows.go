//go:build windows

package core

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

const createNoWindow = 0x08000000

func steamExeIn(root string) string {
	if root == "" {
		return ""
	}
	for _, name := range []string{"steam.exe", "PerfectWorldSteam.exe", "steamchina.exe"} {
		p := filepath.Join(root, name)
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

func findSteamExecutable(csgo string) string {
	if exe := steamExeIn(SteamRootFromCSGO(csgo)); exe != "" {
		return exe
	}
	for _, root := range steamRoots() {
		if exe := steamExeIn(root); exe != "" {
			return exe
		}
	}
	for _, root := range steamRegistryRoots() {
		if exe := steamExeIn(root); exe != "" {
			return exe
		}
	}
	return ""
}

func startWindowsSteam(exe string, args []string) error {
	cmd := exec.Command(exe, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}

func isElevationRequired(err error) bool {
	return errors.Is(err, syscall.Errno(0x2e4))
}

func psQuote(s string) string {
	return strings.ReplaceAll(s, "'", "''")
}

func elevateWindowsSteam(exe string, args []string) error {
	script := fmt.Sprintf("Start-Process -FilePath '%s' -ArgumentList '%s' -Verb RunAs", psQuote(exe), psQuote(strings.Join(args, " ")))
	cmd := exec.Command("powershell", "-NoProfile", "-WindowStyle", "Hidden", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
	return cmd.Run()
}
