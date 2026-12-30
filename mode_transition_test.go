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
	modal := a.errorMessage()
	if strings.Contains(modal, a.T("errcat.io")) || !strings.Contains(modal, residual) {
		t.Fatalf("incomplete modal = %q, want residual without generic write failure", modal)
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

func TestOnlineTransitionSetModeFailureKeepsSavedAndRuntimeModeConsistent(t *testing.T) {
	a, _, _, gameinfo, _ := newModeTransitionApp(t, "bots")
	beforeInfo, err := os.ReadFile(gameinfo)
	if err != nil {
		t.Fatal(err)
	}
	prev := setGameMode
	t.Cleanup(func() { setGameMode = prev })
	setGameMode = func(string, string) error { return errors.New("set mode failed") }
	tt := ui.NewTester(a.view, 980, 700)
	tt.Frame()
	if err := tt.Click("Online play"); err != nil {
		t.Fatalf("click Online Mode: %v", err)
	}
	tt.Frame()
	if a.cfg.Mode != "bots" || a.modeIdx.Get() != 1 || a.mode.Peek().Current != "bots" {
		t.Fatalf("mode after failure cfg=%q idx=%d peek=%+v", a.cfg.Mode, a.modeIdx.Get(), a.mode.Peek())
	}
	if !a.errOpen.Peek() {
		t.Fatal("mode switch failure not surfaced")
	}
	afterInfo, err := os.ReadFile(gameinfo)
	if err != nil || !bytes.Equal(beforeInfo, afterInfo) {
		t.Fatalf("gameinfo changed on failure err=%v", err)
	}
	saved, err := core.LoadConfig(a.cfgPath)
	if err != nil || saved.Mode != "bots" {
		t.Fatalf("saved config = %+v err=%v", saved, err)
	}
}

func TestDeferredOnlineTransitionSetModeFailureKeepsSavedAndRuntimeModeConsistent(t *testing.T) {
	a, _, csgo, gameinfo, _ := newModeTransitionApp(t, "bots")
	beforeInfo, err := os.ReadFile(gameinfo)
	if err != nil {
		t.Fatal(err)
	}
	prev := setGameMode
	t.Cleanup(func() { setGameMode = prev })
	setGameMode = func(string, string) error { return errors.New("set mode failed") }
	a.pendingMode.Set(true)
	a.pendingModeTarget = "online"
	a.modeIdx.Set(1)
	a.applyPendingModeTransition(csgo)
	if a.cfg.Mode != "bots" || a.modeIdx.Get() != 1 || a.pendingMode.Peek() {
		t.Fatalf("mode after deferred failure cfg=%q idx=%d pending=%v", a.cfg.Mode, a.modeIdx.Get(), a.pendingMode.Peek())
	}
	if !a.errOpen.Peek() {
		t.Fatal("deferred mode switch failure not surfaced")
	}
	afterInfo, err := os.ReadFile(gameinfo)
	if err != nil || !bytes.Equal(beforeInfo, afterInfo) {
		t.Fatalf("gameinfo changed on deferred failure err=%v", err)
	}
	saved, err := core.LoadConfig(a.cfgPath)
	if err != nil || saved.Mode != "bots" {
		t.Fatalf("saved config = %+v err=%v", saved, err)
	}
}

func assertModeTransitionRolledBack(t *testing.T, a *App, gameinfo, localConfig string, originalInfo, originalLocal []byte) {
	t.Helper()
	if a.cfg.Mode != "bots" || a.mode.Peek().Current != "bots" || a.modeIdx.Get() != 1 || a.pendingMode.Peek() {
		t.Fatalf("inconsistent mode cfg=%q peek=%+v idx=%d pending=%v", a.cfg.Mode, a.mode.Peek(), a.modeIdx.Get(), a.pendingMode.Peek())
	}
	saved, err := core.LoadConfig(a.cfgPath)
	if err != nil || saved.Mode != "bots" {
		t.Fatalf("saved config = %+v err=%v", saved, err)
	}
	afterInfo, err := os.ReadFile(gameinfo)
	if err != nil || !bytes.Equal(originalInfo, afterInfo) {
		t.Fatalf("gameinfo not restored err=%v got=%q want=%q", err, afterInfo, originalInfo)
	}
	afterLocal, err := os.ReadFile(localConfig)
	if err != nil || !bytes.Equal(originalLocal, afterLocal) {
		t.Fatalf("launch options not restored err=%v", err)
	}
}

func TestOnlineTransitionLaunchOptionsFailureKeepsSavedAndRuntimeModeConsistent(t *testing.T) {
	a, _, _, gameinfo, localConfig := newModeTransitionApp(t, "bots")
	originalInfo, err := os.ReadFile(gameinfo)
	if err != nil {
		t.Fatal(err)
	}
	originalLocal, err := os.ReadFile(localConfig)
	if err != nil {
		t.Fatal(err)
	}
	prev := syncAppLaunchOptions
	t.Cleanup(func() { syncAppLaunchOptions = prev })
	syncAppLaunchOptions = func(*App, string) (int, error) { return 0, errors.New("launch options failed") }
	tt := ui.NewTester(a.view, 980, 700)
	tt.Frame()
	if err := tt.Click("Online play"); err != nil {
		t.Fatalf("click Online Mode: %v", err)
	}
	tt.Frame()
	if !a.errOpen.Peek() || a.notice.Peek() == "" {
		t.Fatalf("launch option failure not surfaced errOpen=%v notice=%q", a.errOpen.Peek(), a.notice.Peek())
	}
	assertModeTransitionRolledBack(t, a, gameinfo, localConfig, originalInfo, originalLocal)
}

func TestOnlineTransitionLaunchOptionsFailureRestoresPartialLaunchOptionWrite(t *testing.T) {
	a, _, _, gameinfo, localConfig := newModeTransitionApp(t, "bots")
	originalInfo, err := os.ReadFile(gameinfo)
	if err != nil {
		t.Fatal(err)
	}
	originalLocal, err := os.ReadFile(localConfig)
	if err != nil {
		t.Fatal(err)
	}
	prev := syncAppLaunchOptions
	t.Cleanup(func() { syncAppLaunchOptions = prev })
	syncAppLaunchOptions = func(_ *App, gotCSGO string) (int, error) {
		updated, err := core.SyncLaunchOptions(gotCSGO, false)
		if err != nil {
			return updated, err
		}
		if updated == 0 {
			return 0, errors.New("did not update launch options")
		}
		return updated, errors.New("launch options failed after write")
	}
	tt := ui.NewTester(a.view, 980, 700)
	tt.Frame()
	if err := tt.Click("Online play"); err != nil {
		t.Fatalf("click Online Mode: %v", err)
	}
	tt.Frame()
	if !a.errOpen.Peek() || a.notice.Peek() == "" {
		t.Fatalf("launch option failure not surfaced errOpen=%v notice=%q", a.errOpen.Peek(), a.notice.Peek())
	}
	assertModeTransitionRolledBack(t, a, gameinfo, localConfig, originalInfo, originalLocal)
}

func TestDeferredOnlineTransitionLaunchOptionsFailureKeepsSavedAndRuntimeModeConsistent(t *testing.T) {
	a, _, csgo, gameinfo, localConfig := newModeTransitionApp(t, "bots")
	originalInfo, err := os.ReadFile(gameinfo)
	if err != nil {
		t.Fatal(err)
	}
	originalLocal, err := os.ReadFile(localConfig)
	if err != nil {
		t.Fatal(err)
	}
	prev := syncAppLaunchOptions
	t.Cleanup(func() { syncAppLaunchOptions = prev })
	syncAppLaunchOptions = func(*App, string) (int, error) { return 0, errors.New("launch options failed") }
	a.pendingMode.Set(true)
	a.pendingModeTarget = "online"
	a.modeIdx.Set(1)
	a.applyPendingModeTransition(csgo)
	if !a.errOpen.Peek() || a.notice.Peek() == "" {
		t.Fatalf("deferred launch option failure not surfaced errOpen=%v notice=%q", a.errOpen.Peek(), a.notice.Peek())
	}
	assertModeTransitionRolledBack(t, a, gameinfo, localConfig, originalInfo, originalLocal)
}

func TestInitialModeRadioFollowsGameInfoOverStaleConfig(t *testing.T) {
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
	origLocal := strings.Replace(modeTestLocalConfig, "-novid -insecure", "-novid", 1)
	if err := os.WriteFile(localConfig, []byte(origLocal), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := core.DefaultConfig()
	cfg.FirstRunDone = true
	cfg.Language = "english"
	cfg.CSGOPath = csgo
	cfg.SetMode("bots")
	cfg.LocalSkinsFeatureEnabled = true
	cfg.LocalSkinsBotLoad = false
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	a := newApp(cfgPath, cfg)
	svc := &fakeUpstreamService{}
	enableCalls := 0
	enabled := false
	svc.inspectLocalSkinsFn = func(string, string) core.LocalSkinsInspection {
		state := core.LocalSkinPluginStateNotInstalled
		if enabled {
			state = core.LocalSkinPluginStateEnabled
		}
		return core.LocalSkinsInspection{
			Plugin:   core.LocalSkinPluginStatus{Component: core.LocalSkinPluginComponentID, State: state, Installed: enabled, Enabled: enabled, DefaultDisabled: true},
			Payload:  core.LocalSkinPluginPayloadStatus{Version: core.LocalSkinPluginVersion, ChecksumStatus: core.LocalSkinPluginChecksumVerified},
			SteamIDs: core.SteamIDDetection{Accounts: []core.SteamAccount{{SteamID64: "76561198000000001", MostRecent: true}}},
		}
	}
	svc.enableLocalSkinPluginFn = func(context.Context, core.LocalSkinPluginEnableRequest, func(int64, int64)) (core.LocalSkinPluginInstallResult, error) {
		enableCalls++
		enabled = true
		return core.LocalSkinPluginInstallResult{Component: core.LocalSkinPluginComponentID, Version: core.LocalSkinPluginVersion, Installed: true, Enabled: true}, nil
	}
	a.components = svc
	a.refresh(true)
	if a.cfg.Mode != "online" || a.modeIdx.Get() != 0 || a.mode.Peek().Current != "online" {
		t.Fatalf("fresh mode cfg=%q idx=%d mode=%+v", a.cfg.Mode, a.modeIdx.Get(), a.mode.Peek())
	}
	savedCfg, err := core.LoadConfig(cfgPath)
	if err != nil || savedCfg.Mode != "online" {
		t.Fatalf("saved mode did not follow gameinfo: cfg=%+v err=%v", savedCfg, err)
	}
	gotInfo, err := os.ReadFile(gameinfo)
	if err != nil || string(gotInfo) != modeTransitionOnlineGameInfo {
		t.Fatalf("startup wrote gameinfo: %q err=%v", gotInfo, err)
	}
	gotLocal, err := os.ReadFile(localConfig)
	if err != nil || string(gotLocal) != origLocal {
		t.Fatalf("startup wrote launch options: %q err=%v", gotLocal, err)
	}
	tt := ui.NewTester(a.view, 1000, 1200)
	tt.Frame()
	openLocalSkins(t, a, tt)
	featureBox, ok := tt.AccessByRole(ui.RoleCheckBox, a.T("skins.featureEnable"))
	if !ok || !featureBox.Checked || featureBox.Disabled {
		t.Fatalf("fresh feature checkbox=%+v ok=%v texts=%v", featureBox, ok, tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleCheckBox, a.T("skins.enable")); ok {
		t.Fatalf("local skins page exposes removed bot load preference: %v", tt.Texts())
	}
	if err := tt.Click("Play"); err != nil {
		t.Fatalf("click Overview: %v", err)
	}
	tt.Frame()
	if err := tt.Click("Play against bots"); err != nil {
		t.Fatalf("click Bot mode: %v", err)
	}
	tt.Frame()
	if a.cfg.Mode != "bots" || a.modeIdx.Get() != 1 || a.mode.Peek().Current != "bots" {
		t.Fatalf("explicit bot switch failed cfg=%q idx=%d mode=%+v", a.cfg.Mode, a.modeIdx.Get(), a.mode.Peek())
	}
	if enableCalls != 0 {
		t.Fatalf("enable calls before bot load preference = %d", enableCalls)
	}
	box, ok := tt.AccessByRole(ui.RoleCheckBox, a.T("skins.enable"))
	if !ok || box.Checked || box.Disabled {
		t.Fatalf("bot overview checkbox=%+v ok=%v texts=%v", box, ok, tt.Texts())
	}
	q := queueUpdates(a)
	if err := tt.Click(a.T("skins.enable")); err != nil {
		t.Fatalf("enable bot load preference: %v", err)
	}
	drainLocalSkinsFeatureUI(t, a, q, "enable after bot", func() bool {
		return enableCalls == 1 && !a.localSkinsInstalling.Peek() && a.localSkins.Peek().Plugin.Enabled && q.pending() == 0
	})
	tt.Frame()
	if !a.localSkinsEnable.Peek() || a.cfg.Mode != "bots" || a.mode.Peek().Current != "bots" {
		t.Fatalf("preference=%v cfg=%q mode=%q", a.localSkinsEnable.Peek(), a.cfg.Mode, a.mode.Peek().Current)
	}
}
