package core

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestLinuxSteamRootsAndLaunchOptionSync(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux Steam roots")
	}
	home := isolateCoreSteamEnv(t)
	nativeRoot := filepath.Join(home, ".steam", "steam")
	flatpakRoot := filepath.Join(home, ".var", "app", "com.valvesoftware.Steam", ".local", "share", "Steam")
	customLibrary := filepath.Join(home, "deck-library")
	csgo := filepath.Join(customLibrary, "steamapps", "common", "Counter-Strike Global Offensive", "game", "csgo")
	writeTestCSGO(t, csgo)
	vdf := `"libraryfolders"
{
	"0"
	{
		"path"		"` + customLibrary + `"
	}
}
`
	writeTestFile(t, filepath.Join(nativeRoot, "steamapps", "libraryfolders.vdf"), vdf)
	writeTestFile(t, filepath.Join(nativeRoot, "userdata", "111", "config", "localconfig.vdf"), sampleLocalConfig)
	writeTestFile(t, filepath.Join(flatpakRoot, "userdata", "222", "config", "localconfig.vdf"), sampleLocalConfig)
	writeTestFile(t, filepath.Join(customLibrary, "userdata", "333", "config", "localconfig.vdf"), sampleLocalConfig)
	d := Detect(nil)
	found := false
	for _, c := range d.Candidates {
		if c == csgo {
			found = true
		}
	}
	if !found || !d.SteamFound {
		t.Fatalf("Detect = %+v, want custom library candidate %s", d, csgo)
	}
	n, err := SyncLaunchOptions(csgo, true)
	if err != nil || n != 3 {
		t.Fatalf("SyncLaunchOptions = %d, %v, want 3", n, err)
	}
	for _, cfg := range []string{
		filepath.Join(nativeRoot, "userdata", "111", "config", "localconfig.vdf"),
		filepath.Join(flatpakRoot, "userdata", "222", "config", "localconfig.vdf"),
		filepath.Join(customLibrary, "userdata", "333", "config", "localconfig.vdf"),
	} {
		if body := readTestFile(t, cfg); !strings.Contains(body, "-novid -insecure") {
			t.Fatalf("launch options not synced in %s: %s", cfg, body)
		}
	}
}

func TestLinuxLaunchCS2FallsBackToFlatpak(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux Steam launch")
	}
	requireIsolatedSteam(t)
	root := t.TempDir()
	csgo := filepath.Join(root, "steamapps", "common", "Counter-Strike Global Offensive", "game", "csgo")
	writeTestCSGO(t, csgo)
	writeTestFile(t, filepath.Join(root, "userdata", "111", "config", "localconfig.vdf"), sampleLocalConfig)
	bin := filepath.Join(root, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	argsPath := filepath.Join(root, "args.txt")
	script := filepath.Join(bin, "flatpak")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nprintf '%s' \"$*\" > \"$OUT\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("OUT", argsPath)
	t.Setenv("HOME", root)
	t.Setenv("PATH", bin)
	res, err := LaunchCS2(csgo, true)
	if err != nil {
		t.Fatalf("LaunchCS2: %v", err)
	}
	if !res.Insecure || res.Updated != 1 {
		t.Fatalf("result = %+v", res)
	}
	var got []byte
	for i := 0; i < 100; i++ {
		got, err = os.ReadFile(argsPath)
		if err == nil && len(got) > 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err != nil {
		t.Fatalf("fake flatpak did not run: %v", err)
	}
	if strings.TrimSpace(string(got)) != "run com.valvesoftware.Steam -applaunch 730 -insecure" {
		t.Fatalf("flatpak args = %q", got)
	}
}
