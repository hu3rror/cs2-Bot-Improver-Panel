package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

const modeTestLocalConfig = "\"UserLocalConfigStore\"\n{\n\t\"Software\"\n\t{\n\t\t\"Valve\"\n\t\t{\n\t\t\t\"Steam\"\n\t\t\t{\n\t\t\t\t\"apps\"\n\t\t\t\t{\n\t\t\t\t\t\"730\"\n\t\t\t\t\t{\n\t\t\t\t\t\t\"LaunchOptions\"\t\t\"-novid -insecure\"\n\t\t\t\t\t}\n\t\t\t\t}\n\t\t\t}\n\t\t}\n\t}\n}\n"

func TestModeToggleSwitchesGameInfoAndPersistsConfig(t *testing.T) {
	requireIsolatedSteam(t)
	root := t.TempDir()
	csgo := filepath.Join(root, "steamapps", "common", "Counter-Strike Global Offensive", "game", "csgo")
	if err := os.MkdirAll(csgo, 0o755); err != nil {
		t.Fatal(err)
	}
	gameinfo := filepath.Join(csgo, "gameinfo.gi")
	original := "SearchPaths\n{\n\tGame_LowViolence\tcsgo_lv // Perfect World content override\n\n\tGame\tcsgo\n\tGame\tcore\n}\n"
	if err := os.WriteFile(gameinfo, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}
	localConfig := filepath.Join(root, "userdata", "111", "config", "localconfig.vdf")
	if err := os.MkdirAll(filepath.Dir(localConfig), 0o755); err != nil {
		t.Fatal(err)
	}
	initialLocal := modeTestLocalConfig
	if err := os.WriteFile(localConfig, []byte(initialLocal), 0o644); err != nil {
		t.Fatal(err)
	}
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	cfg := core.DefaultConfig()
	cfg.FirstRunDone = true
	cfg.CSGOPath = csgo
	cfg.SetMode("online")
	a := newApp(cfgPath, cfg)
	a.components = &fakeUpstreamService{inspectFn: func(string, core.Catalog) core.UpstreamPatchInspection {
		return core.UpstreamPatchInspection{Installed: core.InstalledPatch{State: core.InstalledStateInstalled, Tag: "v1.4.10"}}
	}}
	a.refresh(true)
	body, err := os.ReadFile(localConfig)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(body), "-insecure") || !strings.Contains(string(body), "-novid") {
		t.Fatalf("startup did not clean stale insecure: %s", body)
	}
	tt := ui.NewTester(a.view, 980, 700)
	tt.Frame()

	if err := tt.Click("Play against bots"); err != nil {
		t.Fatalf("click Bot Mode: %v", err)
	}
	tt.Frame()
	body, err = os.ReadFile(gameinfo)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), "Game\tcsgo/overrides/botprofile.vpk") {
		t.Fatalf("gameinfo not switched to bots: %s", body)
	}
	body, err = os.ReadFile(localConfig)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), "-novid -insecure") {
		t.Fatalf("bot mode launch options = %s", body)
	}
	saved, err := core.LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Mode != "bots" || !saved.Insecure {
		t.Fatalf("bot mode config = %+v", saved)
	}

	if err := tt.Click("Online mode"); err != nil {
		t.Fatalf("click Online Mode: %v", err)
	}
	tt.Frame()
	body, err = os.ReadFile(gameinfo)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != original {
		t.Fatalf("gameinfo not restored: %q", body)
	}
	body, err = os.ReadFile(localConfig)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(body), "-insecure") || !strings.Contains(string(body), "-novid") {
		t.Fatalf("online mode launch options = %s", body)
	}
	saved, err = core.LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Mode != "online" || saved.Insecure {
		t.Fatalf("online mode config = %+v", saved)
	}
}

func TestDeferredLaunchOptionsReapplyUsesCurrentMode(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("fake Steam process requires Linux /proc")
	}
	if core.SteamRunning() {
		t.Skip("a real Steam process is running")
	}
	sleepPath, err := exec.LookPath("sleep")
	if err != nil {
		t.Skip("sleep executable not found")
	}
	sleepBytes, err := os.ReadFile(sleepPath)
	if err != nil {
		t.Fatal(err)
	}
	fakeSteam := filepath.Join(t.TempDir(), "steam")
	if err := os.WriteFile(fakeSteam, sleepBytes, 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(fakeSteam, "60")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}()
	deadline := time.Now().Add(2 * time.Second)
	for !core.SteamRunning() {
		if time.Now().After(deadline) {
			t.Fatal("fake Steam process was not detected")
		}
		time.Sleep(10 * time.Millisecond)
	}

	root := t.TempDir()
	csgo := filepath.Join(root, "steamapps", "common", "Counter-Strike Global Offensive", "game", "csgo")
	if err := os.MkdirAll(csgo, 0o755); err != nil {
		t.Fatal(err)
	}
	gameinfo := filepath.Join(csgo, "gameinfo.gi")
	original := "SearchPaths\n{\n\tGame_LowViolence\tcsgo_lv // Perfect World content override\n\n\tGame\tcsgo\n\tGame\tcore\n}\n"
	if err := os.WriteFile(gameinfo, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}
	localConfig := filepath.Join(root, "userdata", "111", "config", "localconfig.vdf")
	if err := os.MkdirAll(filepath.Dir(localConfig), 0o755); err != nil {
		t.Fatal(err)
	}
	outdated := strings.Replace(modeTestLocalConfig, "-novid -insecure", "-novid", 1)
	if err := os.WriteFile(localConfig, []byte(outdated), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := core.DefaultConfig()
	cfg.FirstRunDone = true
	cfg.CSGOPath = csgo
	cfg.SetMode("online")
	a := newApp(filepath.Join(t.TempDir(), "config.json"), cfg)
	a.components = &fakeUpstreamService{inspectFn: func(string, core.Catalog) core.UpstreamPatchInspection {
		return core.UpstreamPatchInspection{Installed: core.InstalledPatch{State: core.InstalledStateInstalled, Tag: "v1.4.10"}}
	}}
	a.refresh(true)
	body, err := os.ReadFile(localConfig)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != outdated {
		t.Fatalf("startup changed launch options: %s", body)
	}
	tt := ui.NewTester(a.view, 980, 700)
	tt.Frame()
	if err := tt.Click("Play against bots"); err != nil {
		t.Fatalf("click Bot Mode: %v", err)
	}
	tt.Frame()
	if err := os.WriteFile(localConfig, []byte(outdated), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait()
	deadline = time.Now().Add(2 * time.Second)
	for core.SteamRunning() {
		if time.Now().After(deadline) {
			t.Fatal("fake Steam process did not exit")
		}
		time.Sleep(10 * time.Millisecond)
	}
	a.refresh(false)
	body, err = os.ReadFile(localConfig)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), "-novid -insecure") {
		t.Fatalf("deferred reapply did not use current bots mode: %s", body)
	}
}

func newLaunchTestApp(t *testing.T, localContent string) (*App, string) {
	t.Helper()
	root := t.TempDir()
	csgo := filepath.Join(root, "steamapps", "common", "Counter-Strike Global Offensive", "game", "csgo")
	if err := os.MkdirAll(filepath.Join(csgo, "cfg"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(csgo, "gameinfo.gi"), []byte(modeTransitionOnlineGameInfo), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := core.SetMode(csgo, "bots"); err != nil {
		t.Fatal(err)
	}
	localConfig := filepath.Join(root, "userdata", "111", "config", "localconfig.vdf")
	if err := os.MkdirAll(filepath.Dir(localConfig), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(localConfig, []byte(localContent), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := core.DefaultConfig()
	cfg.FirstRunDone = true
	cfg.CSGOPath = csgo
	cfg.Language = "english"
	cfg.SetMode("bots")
	a := newApp(filepath.Join(t.TempDir(), "config.json"), cfg)
	a.refresh(true)
	a.files.Set(core.FilesReport{OK: true, Total: 1, Present: 1})
	a.upstreamPatchCheck.Set(core.UpstreamPatchInspection{
		Installed: core.InstalledPatch{State: core.InstalledStateInstalled, Tag: "v1.4.10"},
		Verified:  true,
	})
	return a, localConfig
}

func installFakeSteamScript(t *testing.T, linger bool) (string, string) {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	argsPath := filepath.Join(t.TempDir(), "args.txt")
	tool := "steam"
	wantArgs := "-applaunch 730 -insecure"
	if runtime.GOOS == "darwin" {
		tool = "open"
		wantArgs = "-a Steam --args -applaunch 730 -insecure"
	}
	script := filepath.Join(bin, tool)
	content := "#!/bin/sh\nprintf '%s' \"$*\" > \"$OUT\"\n"
	if linger {
		content += "sleep 1\n"
	}
	if err := os.WriteFile(script, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("OUT", argsPath)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	return argsPath, wantArgs
}

func waitSteamArgs(t *testing.T, path string) string {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		got, err := os.ReadFile(path)
		if err == nil && len(got) > 0 {
			return strings.TrimSpace(string(got))
		}
		time.Sleep(10 * time.Millisecond)
	}
	return ""
}

func startFakeSteamProcess(t *testing.T) *exec.Cmd {
	t.Helper()
	sleepPath, err := exec.LookPath("sleep")
	if err != nil {
		t.Skip("sleep executable not found")
	}
	sleepBytes, err := os.ReadFile(sleepPath)
	if err != nil {
		t.Fatal(err)
	}
	fakeSteam := filepath.Join(t.TempDir(), "steam")
	if err := os.WriteFile(fakeSteam, sleepBytes, 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(fakeSteam, "60")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for !core.SteamRunning() {
		if time.Now().After(deadline) {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
			t.Fatal("fake Steam process was not detected")
		}
		time.Sleep(10 * time.Millisecond)
	}
	return cmd
}

func TestLaunchCS2UpdatesOptionsAndPassesInsecureArg(t *testing.T) {
	requireIsolatedSteam(t)
	if runtime.GOOS == "windows" {
		t.Skip("fake Steam script requires a POSIX shell")
	}
	a, localConfig := newLaunchTestApp(t, modeTestLocalConfig)
	outdated := strings.Replace(modeTestLocalConfig, "-novid -insecure", "-novid", 1)
	if err := os.WriteFile(localConfig, []byte(outdated), 0o644); err != nil {
		t.Fatal(err)
	}
	argsPath, wantArgs := installFakeSteamScript(t, false)
	tt := ui.NewTester(a.view, 980, 700)
	tt.Frame()
	if err := tt.Click("Start CS2"); err != nil {
		t.Fatalf("click launch: %v", err)
	}
	tt.Frame()
	if !tt.HasText(a.T("toast.launchingBot")) {
		t.Fatalf("launch toast missing: %v", tt.Texts())
	}
	body, err := os.ReadFile(localConfig)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), "-novid -insecure") {
		t.Fatalf("launch options not updated: %s", body)
	}
	if got := waitSteamArgs(t, argsPath); got != wantArgs {
		t.Fatalf("steam args = %q, want %q", got, wantArgs)
	}
}

func TestLaunchCS2WithRunningSteamShowsNoticeAndReapplies(t *testing.T) {
	requireIsolatedSteam(t)
	if runtime.GOOS != "linux" {
		t.Skip("fake Steam process requires Linux /proc")
	}
	if core.SteamRunning() {
		t.Skip("a real Steam process is running")
	}
	a, localConfig := newLaunchTestApp(t, modeTestLocalConfig)
	outdated := strings.Replace(modeTestLocalConfig, "-novid -insecure", "-novid", 1)
	if err := os.WriteFile(localConfig, []byte(outdated), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := startFakeSteamProcess(t)
	defer func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}()
	installFakeSteamScript(t, false)
	tt := ui.NewTester(a.view, 980, 700)
	tt.Frame()
	if err := tt.Click("Start CS2"); err != nil {
		t.Fatalf("click launch: %v", err)
	}
	tt.Frame()
	notice := a.T("notice.steamRunningLaunchOptions")
	if !tt.HasText(notice) {
		t.Fatalf("Steam-running notice missing: %v", tt.Texts())
	}
	body, err := os.ReadFile(localConfig)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), "-novid -insecure") {
		t.Fatalf("launch options not updated: %s", body)
	}
	if err := os.WriteFile(localConfig, []byte(outdated), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait()
	deadline := time.Now().Add(2 * time.Second)
	for core.SteamRunning() {
		if time.Now().After(deadline) {
			t.Fatal("fake Steam process did not exit")
		}
		time.Sleep(10 * time.Millisecond)
	}
	a.refresh(false)
	tt.Frame()
	body, err = os.ReadFile(localConfig)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), "-novid -insecure") {
		t.Fatalf("deferred reapply did not restore launch options: %s", body)
	}
	if tt.HasText(notice) {
		t.Fatalf("Steam-running notice stayed after reapply: %v", tt.Texts())
	}
}

func TestLaunchCS2WithRunningSteamAndCurrentOptionsShowsNoNotice(t *testing.T) {
	requireIsolatedSteam(t)
	if runtime.GOOS != "linux" {
		t.Skip("fake Steam process requires Linux /proc")
	}
	if core.SteamRunning() {
		t.Skip("a real Steam process is running")
	}
	a, _ := newLaunchTestApp(t, modeTestLocalConfig)
	cmd := startFakeSteamProcess(t)
	defer func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}()
	installFakeSteamScript(t, false)
	tt := ui.NewTester(a.view, 980, 700)
	tt.Frame()
	if err := tt.Click("Start CS2"); err != nil {
		t.Fatalf("click launch: %v", err)
	}
	tt.Frame()
	if !tt.HasText(a.T("toast.launchingBot")) {
		t.Fatalf("launch toast missing: %v", tt.Texts())
	}
	if tt.HasText(a.T("notice.steamRunningLaunchOptions")) {
		t.Fatalf("Steam-running notice shown without a write: %v", tt.Texts())
	}
}

func TestLaunchCS2WithoutRunningSteamShowsNoSteamNotice(t *testing.T) {
	requireIsolatedSteam(t)
	if runtime.GOOS == "windows" {
		t.Skip("fake Steam script requires a POSIX shell")
	}
	if core.SteamRunning() {
		t.Skip("a real Steam process is running")
	}
	a, localConfig := newLaunchTestApp(t, modeTestLocalConfig)
	outdated := strings.Replace(modeTestLocalConfig, "-novid -insecure", "-novid", 1)
	if err := os.WriteFile(localConfig, []byte(outdated), 0o644); err != nil {
		t.Fatal(err)
	}
	argsPath, wantArgs := installFakeSteamScript(t, true)
	tt := ui.NewTester(a.view, 980, 700)
	tt.Frame()
	if err := tt.Click("Start CS2"); err != nil {
		t.Fatalf("click launch: %v", err)
	}
	tt.Frame()
	if !tt.HasText(a.T("toast.launchingBot")) {
		t.Fatalf("launch toast missing: %v", tt.Texts())
	}
	if tt.HasText(a.T("notice.steamRunningLaunchOptions")) {
		t.Fatalf("Steam-running notice shown for a launch that started Steam: %v", tt.Texts())
	}
	if got := waitSteamArgs(t, argsPath); got != wantArgs {
		t.Fatalf("steam args = %q, want %q", got, wantArgs)
	}
	deadline := time.Now().Add(2 * time.Second)
	for core.SteamRunning() {
		if time.Now().After(deadline) {
			t.Fatal("fake Steam script did not exit")
		}
		time.Sleep(10 * time.Millisecond)
	}
}
