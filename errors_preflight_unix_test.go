//go:build !windows

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

func TestLaunchOptionsPreflightUnwritableDirectoryShowsActionableDetail(t *testing.T) {
	requireIsolatedSteam(t)
	root := t.TempDir()
	csgo := filepath.Join(root, "steamapps", "common", "Counter-Strike Global Offensive", "game", "csgo")
	if err := os.MkdirAll(csgo, 0o755); err != nil {
		t.Fatal(err)
	}
	original := "SearchPaths\n{\n\tGame_LowViolence\tcsgo_lv // Perfect World content override\n\n\tGame\tcsgo\n\tGame\tcore\n}\n"
	if err := os.WriteFile(filepath.Join(csgo, "gameinfo.gi"), []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "userdata", "111", "config")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	localConfig := filepath.Join(dir, "localconfig.vdf")
	if err := os.WriteFile(localConfig, []byte(strings.Replace(modeTestLocalConfig, "-novid -insecure", "-novid", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
	cfg := core.DefaultConfig()
	cfg.FirstRunDone = true
	cfg.CSGOPath = csgo
	cfg.Language = "english"
	cfg.SetMode("online")
	a := newApp(filepath.Join(t.TempDir(), "config.json"), cfg)
	a.components = &fakeUpstreamService{inspectFn: func(string, core.Catalog) core.UpstreamPatchInspection {
		return core.UpstreamPatchInspection{Installed: core.InstalledPatch{State: core.InstalledStateInstalled, Tag: "v1.4.10"}}
	}}
	a.refresh(true)
	tt := ui.NewTester(a.view, 980, 700)
	tt.Frame()
	if err := tt.Click("Play against bots"); err != nil {
		t.Fatalf("click bot mode: %v", err)
	}
	assertLaunchOptionsModal(t, a, tt)
	if err := tt.Click(a.T("err.copyCode")); err != nil {
		t.Fatalf("copy error: %v", err)
	}
	clip := tt.Clipboard()
	if !strings.Contains(clip, "directory is not writable") || strings.Contains(clip, "could not be read") || strings.Contains(clip, root) {
		t.Fatalf("unwritable directory detail not actionable: %q", clip)
	}
}
