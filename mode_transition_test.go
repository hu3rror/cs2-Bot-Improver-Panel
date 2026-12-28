package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

const modeTransitionOnlineGameInfo = "SearchPaths\n{\n\tGame_LowViolence\tcsgo_lv // Perfect World content override\n\n\tGame\tcsgo\n\tGame\tcore\n}\n"

func newModeTransitionApp(t *testing.T, mode string) (*App, *fakeUpstreamService, string, string, string) {
	t.Helper()
	requireIsolatedSteam(t)
	root := t.TempDir()
	csgo := filepath.Join(root, "steamapps", "common", "Counter-Strike Global Offensive", "game", "csgo")
	if err := os.MkdirAll(csgo, 0o755); err != nil {
		t.Fatal(err)
	}
	gameinfo := filepath.Join(csgo, "gameinfo.gi")
	if err := os.WriteFile(gameinfo, []byte(modeTransitionOnlineGameInfo), 0o644); err != nil {
		t.Fatal(err)
	}
	localConfig := filepath.Join(root, "userdata", "111", "config", "localconfig.vdf")
	if err := os.MkdirAll(filepath.Dir(localConfig), 0o755); err != nil {
		t.Fatal(err)
	}
	initialLocal := strings.Replace(modeTestLocalConfig, "-novid -insecure", "-novid", 1)
	if mode == "bots" {
		if err := core.SetMode(csgo, "bots"); err != nil {
			t.Fatal(err)
		}
		initialLocal = modeTestLocalConfig
	}
	if err := os.WriteFile(localConfig, []byte(initialLocal), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := core.DefaultConfig()
	cfg.FirstRunDone = true
	cfg.CSGOPath = csgo
	cfg.Language = "english"
	cfg.SetMode(mode)
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	a := newApp(cfgPath, cfg)
	svc := &fakeUpstreamService{}
	a.components = svc
	a.refresh(true)
	return a, svc, csgo, gameinfo, localConfig
}

func setModeTransitionPluginState(svc *fakeUpstreamService, installed *bool) {
	svc.inspectLocalSkinsFn = func(string, string) core.LocalSkinsInspection {
		state := core.LocalSkinPluginStateNotInstalled
		if *installed {
			state = core.LocalSkinPluginStateEnabled
		}
		return core.LocalSkinsInspection{
			Plugin: core.LocalSkinPluginStatus{
				Component:       core.LocalSkinPluginComponentID,
				State:           state,
				Installed:       *installed,
				Enabled:         *installed,
				DefaultDisabled: true,
			},
		}
	}
}

func TestOnlineModeTransitionUninstallsLocalSkinPluginBeforeSwitching(t *testing.T) {
	a, svc, csgo, gameinfo, localConfig := newModeTransitionApp(t, "bots")
	installed := true
	setModeTransitionPluginState(svc, &installed)
	stateDir := a.stateDir()
	store := core.EmptySkinStore()
	if _, err := core.SaveSkinStore(stateDir, store); err != nil {
		t.Fatal(err)
	}
	storeBefore, err := os.ReadFile(core.SkinStorePath(stateDir))
	if err != nil {
		t.Fatal(err)
	}
	upstreamManifest := core.ComponentManifest{
		SchemaVersion: core.ComponentManifestVersion,
		Component:     core.UpstreamPatchComponentID,
		Platform:      "linux",
		Version:       "3.8.4",
		PayloadSHA256: strings.Repeat("a", 64),
	}
	if err := core.SaveComponentManifest(stateDir, upstreamManifest); err != nil {
		t.Fatal(err)
	}
	upstreamManifestPath := core.ComponentManifestPath(stateDir, core.UpstreamPatchComponentID)
	upstreamBefore, err := os.ReadFile(upstreamManifestPath)
	if err != nil {
		t.Fatal(err)
	}

	uninstallCalls := 0
	enableCalls := 0
	svc.enableLocalSkinPluginFn = func(context.Context, core.LocalSkinPluginEnableRequest, func(int64, int64)) (core.LocalSkinPluginInstallResult, error) {
		enableCalls++
		return core.LocalSkinPluginInstallResult{}, nil
	}
	svc.uninstallLocalSkinPluginFn = func(_ context.Context, request core.LocalSkinPluginUninstallRequest, _ func(int64, int64)) (core.LocalSkinPluginUninstallResult, error) {
		uninstallCalls++
		if request.CSGO != csgo || request.StateDir != stateDir {
			t.Fatalf("uninstall request = %+v", request)
		}
		gotInfo, err := os.ReadFile(gameinfo)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(gotInfo), "botprofile.vpk") {
			t.Fatalf("gameinfo changed before uninstall: %s", gotInfo)
		}
		gotLocal, err := os.ReadFile(localConfig)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(gotLocal), "-novid -insecure") {
			t.Fatalf("launch options changed before uninstall: %s", gotLocal)
		}
		if a.cfg.Mode != "bots" {
			t.Fatalf("config mode changed before uninstall: %q", a.cfg.Mode)
		}
		installed = false
		return core.LocalSkinPluginUninstallResult{Tag: core.LocalSkinPluginVersion, Removed: []string{"addons/counterstrikesharp/plugins/InventorySimulator/InventorySimulator.dll"}}, nil
	}

	tt := ui.NewTester(a.view, 980, 700)
	tt.Frame()
	if err := tt.Click("Online play"); err != nil {
		t.Fatalf("click Online Mode: %v", err)
	}
	tt.Frame()
	if uninstallCalls != 1 {
		t.Fatalf("uninstall calls = %d", uninstallCalls)
	}
	if enableCalls != 0 {
		t.Fatalf("enable calls = %d", enableCalls)
	}
	gotInfo, err := os.ReadFile(gameinfo)
	if err != nil {
		t.Fatal(err)
	}
	if string(gotInfo) != modeTransitionOnlineGameInfo {
		t.Fatalf("gameinfo not restored: %q", gotInfo)
	}
	gotLocal, err := os.ReadFile(localConfig)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(gotLocal), "-insecure") || !strings.Contains(string(gotLocal), "-novid") {
		t.Fatalf("online launch options = %s", gotLocal)
	}
	saved, err := core.LoadConfig(filepath.Join(filepath.Dir(a.cfgPath), "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	if saved.Mode != "online" || saved.Insecure {
		t.Fatalf("online config = %+v", saved)
	}
	if a.mode.Peek().Current != "online" || a.modeIdx.Get() != 0 {
		t.Fatalf("mode=%+v modeIdx=%d", a.mode.Peek(), a.modeIdx.Get())
	}
	if a.localSkins.Peek().Plugin.Installed {
		t.Fatal("local skin plugin still marked installed")
	}
	storeAfter, err := os.ReadFile(core.SkinStorePath(stateDir))
	if err != nil || !bytes.Equal(storeAfter, storeBefore) {
		t.Fatalf("skin records changed: err=%v", err)
	}
	upstreamAfter, err := os.ReadFile(upstreamManifestPath)
	if err != nil || !bytes.Equal(upstreamAfter, upstreamBefore) {
		t.Fatalf("upstream patch changed: %q err=%v", upstreamAfter, err)
	}
	if manifest, ok, err := core.LoadComponentManifest(stateDir, core.UpstreamPatchComponentID); err != nil || !ok || manifest.Component != core.UpstreamPatchComponentID {
		t.Fatalf("upstream manifest missing: %+v ok=%v err=%v", manifest, ok, err)
	}

	if err := tt.Click("Play against bots"); err != nil {
		t.Fatalf("click Bot Mode: %v", err)
	}
	tt.Frame()
	if enableCalls != 0 {
		t.Fatalf("switching to Bot installed plugin: enable calls = %d", enableCalls)
	}
	if uninstallCalls != 1 {
		t.Fatalf("bot switch uninstalled plugin: uninstall calls = %d", uninstallCalls)
	}
	gotInfo, err = os.ReadFile(gameinfo)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(gotInfo), "botprofile.vpk") {
		t.Fatalf("gameinfo not switched to bots: %s", gotInfo)
	}
}

func TestOnlineModeTransitionAbortsOnUninstallFailure(t *testing.T) {
	a, svc, _, gameinfo, localConfig := newModeTransitionApp(t, "bots")
	installed := true
	setModeTransitionPluginState(svc, &installed)
	uninstallCalls := 0
	svc.uninstallLocalSkinPluginFn = func(context.Context, core.LocalSkinPluginUninstallRequest, func(int64, int64)) (core.LocalSkinPluginUninstallResult, error) {
		uninstallCalls++
		return core.LocalSkinPluginUninstallResult{}, core.ErrLocalSkinUninstallCS2Running
	}

	tt := ui.NewTester(a.view, 980, 700)
	tt.Frame()
	if err := tt.Click("Online play"); err != nil {
		t.Fatalf("click Online Mode: %v", err)
	}
	tt.Frame()
	if uninstallCalls != 1 {
		t.Fatalf("uninstall calls = %d", uninstallCalls)
	}
	if a.mode.Peek().Current != "bots" || a.modeIdx.Get() != 1 || a.cfg.Mode != "bots" {
		t.Fatalf("mode changed: mode=%+v idx=%d cfg=%q", a.mode.Peek(), a.modeIdx.Get(), a.cfg.Mode)
	}
	saved, err := core.LoadConfig(a.cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Mode != "bots" || !saved.Insecure {
		t.Fatalf("failed transition persisted config = %+v", saved)
	}
	gotInfo, err := os.ReadFile(gameinfo)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(gotInfo), "botprofile.vpk") {
		t.Fatalf("gameinfo changed after failed uninstall: %s", gotInfo)
	}
	gotLocal, err := os.ReadFile(localConfig)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(gotLocal), "-novid -insecure") {
		t.Fatalf("launch options changed after failed uninstall: %s", gotLocal)
	}
	if !tt.HasText(a.T("skins.uninstallCs2Running")) {
		t.Fatalf("localized failure missing: %v", tt.Texts())
	}
}

func TestOnlineModeTransitionIncompleteUninstallAbortsAndReportsResiduals(t *testing.T) {
	a, svc, _, gameinfo, _ := newModeTransitionApp(t, "bots")
	installed := true
	setModeTransitionPluginState(svc, &installed)
	const residual = "addons/plugin.dll"
	svc.uninstallLocalSkinPluginFn = func(context.Context, core.LocalSkinPluginUninstallRequest, func(int64, int64)) (core.LocalSkinPluginUninstallResult, error) {
		return core.LocalSkinPluginUninstallResult{Incomplete: true, Residuals: []string{residual}}, nil
	}

	tt := ui.NewTester(a.view, 980, 700)
	tt.Frame()
	if err := tt.Click("Online play"); err != nil {
		t.Fatalf("click Online Mode: %v", err)
	}
	tt.Frame()
	if a.mode.Peek().Current != "bots" || a.modeIdx.Get() != 1 || a.cfg.Mode != "bots" {
		t.Fatalf("mode changed: mode=%+v idx=%d cfg=%q", a.mode.Peek(), a.modeIdx.Get(), a.cfg.Mode)
	}
	gotInfo, err := os.ReadFile(gameinfo)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(gotInfo), "botprofile.vpk") {
		t.Fatalf("gameinfo changed after incomplete uninstall: %s", gotInfo)
	}
	want := a.Tf("skins.uninstallIncomplete", map[string]string{"paths": residual})
	if !tt.HasText(want) {
		t.Fatalf("incomplete notice missing: %v", tt.Texts())
	}
}

func TestOnlineModeTransitionWithoutPluginSkipsUninstall(t *testing.T) {
	a, svc, _, gameinfo, _ := newModeTransitionApp(t, "bots")
	installed := false
	setModeTransitionPluginState(svc, &installed)
	uninstallCalls := 0
	svc.uninstallLocalSkinPluginFn = func(context.Context, core.LocalSkinPluginUninstallRequest, func(int64, int64)) (core.LocalSkinPluginUninstallResult, error) {
		uninstallCalls++
		return core.LocalSkinPluginUninstallResult{}, errors.New("should not be called")
	}

	tt := ui.NewTester(a.view, 980, 700)
	tt.Frame()
	if err := tt.Click("Online play"); err != nil {
		t.Fatalf("click Online Mode: %v", err)
	}
	tt.Frame()
	if uninstallCalls != 0 {
		t.Fatalf("uninstall calls = %d", uninstallCalls)
	}
	if a.mode.Peek().Current != "online" || a.cfg.Mode != "online" {
		t.Fatalf("mode not switched: mode=%+v cfg=%q", a.mode.Peek(), a.cfg.Mode)
	}
	gotInfo, err := os.ReadFile(gameinfo)
	if err != nil {
		t.Fatal(err)
	}
	if string(gotInfo) != modeTransitionOnlineGameInfo {
		t.Fatalf("gameinfo not restored: %q", gotInfo)
	}
}
