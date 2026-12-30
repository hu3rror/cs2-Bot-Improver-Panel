package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

type scopedFlowState struct {
	pluginInstalled      bool
	pluginEnabled        bool
	patchOwned           bool
	patchInstalled       bool
	cs2Running           bool
	pluginInstallErr     error
	pluginUninstallErr   error
	patchInstallErr      error
	patchUninstallErr    error
	enableCalls          int
	pluginUninstallCalls int
	patchInstallCalls    int
	patchUninstallCalls  int
	events               []string
}

func newScopedFlowApp(t *testing.T, mode string, feature, pref bool, setup ...func(*scopedFlowState)) (*App, *fakeUpstreamService, *scopedFlowState, string, string) {
	t.Helper()
	requireIsolatedSteam(t)
	root := t.TempDir()
	t.Setenv("HOME", root)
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
	cfg.Language = "english"
	cfg.CSGOPath = csgo
	cfg.SetMode(mode)
	cfg.LocalSkinsFeatureEnabled = feature
	cfg.LocalSkinsBotLoad = pref
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	if err := core.SaveConfig(cfgPath, cfg); err != nil {
		t.Fatal(err)
	}
	a := newApp(cfgPath, cfg)
	st := &scopedFlowState{}
	entry := core.CatalogEntry{Tag: "v1.0.0", Platform: "windows"}
	svc := &fakeUpstreamService{}
	svc.inspectFn = func(string, core.Catalog) core.UpstreamPatchInspection {
		installed := core.InstalledStateNotInstalled
		if st.patchInstalled && st.patchOwned {
			installed = core.InstalledStateInstalled
		}
		return core.UpstreamPatchInspection{
			Installed:     core.InstalledPatch{State: installed, Tag: entry.Tag},
			VerifiedEntry: &entry,
		}
	}
	svc.inspectUninstallFn = func(string, string) core.UpstreamPatchUninstallInspection {
		return core.UpstreamPatchUninstallInspection{
			ManifestOwned: st.patchOwned,
			Tag:           entry.Tag,
			Online:        currentGameInfoMode(t, gameinfo) == "online",
			Eligible:      st.patchOwned,
		}
	}
	svc.inspectLocalSkinsFn = func(string, string) core.LocalSkinsInspection {
		plugin := core.LocalSkinPluginStatus{
			Component:       core.LocalSkinPluginComponentID,
			State:           core.LocalSkinPluginStateNotInstalled,
			DefaultDisabled: true,
		}
		if st.pluginInstalled {
			plugin.Installed = true
			plugin.Enabled = st.pluginEnabled
			plugin.State = core.LocalSkinPluginStateDisabled
			if st.pluginEnabled {
				plugin.State = core.LocalSkinPluginStateEnabled
			}
		}
		return core.LocalSkinsInspection{
			Plugin: plugin,
			Payload: core.LocalSkinPluginPayloadStatus{
				Version:        core.LocalSkinPluginVersion,
				ChecksumStatus: core.LocalSkinPluginChecksumVerified,
			},
			Compatibility: core.LocalSkinCompatibilityStatus{
				Compatible: true,
				Dependencies: core.LocalSkinDependencyStatus{
					UpstreamPatchInstalled: st.patchInstalled && st.patchOwned,
					RuntimeInstalled:       st.pluginInstalled,
				},
			},
			CS2Running: st.cs2Running,
			SteamIDs:   core.SteamIDDetection{Accounts: []core.SteamAccount{{SteamID64: "76561198000000001", MostRecent: true}}},
		}
	}
	svc.enableLocalSkinPluginFn = func(_ context.Context, _ core.LocalSkinPluginEnableRequest, progress func(int64, int64)) (core.LocalSkinPluginInstallResult, error) {
		st.enableCalls++
		st.events = append(st.events, "plugin:install")
		if progress != nil {
			progress(1, 1)
		}
		if st.pluginInstallErr != nil {
			return core.LocalSkinPluginInstallResult{}, st.pluginInstallErr
		}
		st.pluginInstalled = true
		st.pluginEnabled = true
		return core.LocalSkinPluginInstallResult{
			Component: core.LocalSkinPluginComponentID,
			Version:   core.LocalSkinPluginVersion,
			Installed: true,
			Enabled:   true,
		}, nil
	}
	svc.uninstallLocalSkinPluginFn = func(_ context.Context, _ core.LocalSkinPluginUninstallRequest, progress func(int64, int64)) (core.LocalSkinPluginUninstallResult, error) {
		st.pluginUninstallCalls++
		st.events = append(st.events, "plugin:uninstall")
		if progress != nil {
			progress(1, 1)
		}
		if st.pluginUninstallErr != nil {
			return core.LocalSkinPluginUninstallResult{}, st.pluginUninstallErr
		}
		st.pluginInstalled = false
		st.pluginEnabled = false
		return core.LocalSkinPluginUninstallResult{}, nil
	}
	svc.installFn = func(_ context.Context, _ core.UpstreamPatchInstallRequest, progress func(int64, int64)) (core.PatchInstallResult, error) {
		st.patchInstallCalls++
		st.events = append(st.events, "patch:install")
		if progress != nil {
			progress(1, 1)
		}
		if st.patchInstallErr != nil {
			return core.PatchInstallResult{}, st.patchInstallErr
		}
		st.patchOwned = true
		st.patchInstalled = true
		return core.PatchInstallResult{}, nil
	}
	svc.uninstallFn = func(_ context.Context, _ core.UpstreamPatchUninstallRequest, progress func(int64, int64)) (core.UpstreamPatchUninstallResult, error) {
		st.patchUninstallCalls++
		st.events = append(st.events, "patch:uninstall")
		if currentGameInfoMode(t, gameinfo) != "online" {
			t.Fatalf("patch uninstall attempted outside online mode")
		}
		if progress != nil {
			progress(1, 1)
		}
		if st.patchUninstallErr != nil {
			return core.UpstreamPatchUninstallResult{}, st.patchUninstallErr
		}
		st.patchOwned = false
		st.patchInstalled = false
		return core.UpstreamPatchUninstallResult{}, nil
	}
	if len(setup) > 0 {
		setup[0](st)
	}
	a.components = svc
	return a, svc, st, cfgPath, gameinfo
}

func currentGameInfoMode(t *testing.T, gameinfo string) string {
	t.Helper()
	data, err := os.ReadFile(gameinfo)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "csgo/overrides/botprofile.vpk") {
		return "bots"
	}
	return "online"
}

func drainFlow(t *testing.T, a *App, q *uiQueue, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for {
		if q != nil && q.pending() > 0 {
			q.drain()
		}
		if cond() {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s (pending=%d)", what, q.pending())
		}
		time.Sleep(time.Millisecond)
	}
}

func TestPlayBotModeCheckboxFeatureOffNavigationAndFeatureToggle(t *testing.T) {
	a, _, st, cfgPath, _ := newScopedFlowApp(t, "bots", false, true, func(st *scopedFlowState) {
		st.patchInstalled = true
		st.patchOwned = true
	})
	tt := ui.NewTester(a.view, 1000, 1200)
	tt.Frame()
	box, ok := tt.AccessByRole(ui.RoleCheckBox, a.T("skins.enable"))
	if !ok {
		t.Fatalf("bot skin checkbox missing: %v", tt.Texts())
	}
	if box.Checked || !box.Disabled {
		t.Fatalf("feature off checkbox checked=%v disabled=%v", box.Checked, box.Disabled)
	}
	if err := tt.Click(a.T("skins.openLocalSkins")); err != nil {
		t.Fatalf("open local skins: %v", err)
	}
	tt.Frame()
	if a.page.Peek() != pageLocalSkins {
		t.Fatalf("page = %q", a.page.Peek())
	}
	if _, ok := tt.AccessByRole(ui.RoleCheckBox, a.T("skins.enable")); ok {
		t.Fatalf("local skins page still has preference checkbox")
	}
	feature, ok := tt.AccessByRole(ui.RoleCheckBox, a.T("skins.featureEnable"))
	if !ok || feature.Checked {
		t.Fatalf("feature checkbox missing/checked: %+v ok=%v", feature, ok)
	}
	q := queueUpdates(a)
	if err := tt.Click(a.T("skins.featureEnable")); err != nil {
		t.Fatalf("enable feature: %v", err)
	}
	drainFlow(t, a, q, "feature enable installs plugin", func() bool {
		return st.enableCalls == 1 && st.pluginEnabled && !a.localSkinsInstalling.Peek() && q.pending() == 0
	})
	saved, err := core.LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if !saved.LocalSkinsFeatureEnabled || !saved.LocalSkinsBotLoad {
		t.Fatalf("saved config = %+v", saved)
	}
	a.page.Set("play")
	tt.Frame()
	box, _ = tt.AccessByRole(ui.RoleCheckBox, a.T("skins.enable"))
	if !box.Checked || box.Disabled {
		t.Fatalf("play checkbox after feature on checked=%v disabled=%v", box.Checked, box.Disabled)
	}
}

func TestPlayBotModeCheckboxTogglesPreferenceWithoutConfirmation(t *testing.T) {
	a, _, st, cfgPath, _ := newScopedFlowApp(t, "bots", true, true, func(st *scopedFlowState) {
		st.pluginInstalled = true
		st.pluginEnabled = true
		st.patchInstalled = true
		st.patchOwned = true
	})
	q := queueUpdates(a)
	a.refresh(true)
	tt := ui.NewTester(a.view, 1000, 1200)
	tt.Frame()
	if err := tt.Click(a.T("skins.enable")); err != nil {
		t.Fatalf("uncheck preference: %v", err)
	}
	drainFlow(t, a, q, "pref off uninstalls plugin", func() bool {
		return st.pluginUninstallCalls == 1 && !st.pluginInstalled && !a.localSkinsUninstalling.Peek() && q.pending() == 0
	})
	if a.localSkinsEnable.Peek() {
		t.Fatal("preference still on after uncheck")
	}
	if tt.HasText(a.T("skins.uninstallConfirm")) || tt.HasText(a.T("skins.uninstallPreferenceAction")) {
		t.Fatalf("unexpected confirmation dialog: %v", tt.Texts())
	}
	saved, err := core.LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if !saved.LocalSkinsFeatureEnabled || saved.LocalSkinsBotLoad {
		t.Fatalf("saved config = %+v", saved)
	}
	tt.Frame()
	if err := tt.Click(a.T("skins.enable")); err != nil {
		t.Fatalf("recheck preference: %v", err)
	}
	drainFlow(t, a, q, "pref on installs plugin", func() bool {
		return st.enableCalls == 1 && st.pluginEnabled && !a.localSkinsInstalling.Peek() && q.pending() == 0
	})
}

func TestLocalSkinsFeatureOffUninstallsWithoutConfirmation(t *testing.T) {
	a, _, st, _, _ := newScopedFlowApp(t, "bots", true, true, func(st *scopedFlowState) {
		st.pluginInstalled = true
		st.pluginEnabled = true
		st.patchInstalled = true
		st.patchOwned = true
	})
	q := queueUpdates(a)
	a.refresh(true)
	tt := ui.NewTester(a.view, 1000, 1200)
	tt.Frame()
	a.page.Set(pageLocalSkins)
	tt.Frame()
	if err := tt.Click(a.T("skins.featureEnable")); err != nil {
		t.Fatalf("disable feature: %v", err)
	}
	drainFlow(t, a, q, "feature off uninstalls plugin", func() bool {
		return st.pluginUninstallCalls == 1 && !st.pluginInstalled && !a.localSkinsUninstalling.Peek() && q.pending() == 0
	})
	if a.localSkinsFeature.Peek() || a.localSkinsEnable.Peek() {
		t.Fatalf("feature=%v pref=%v after disable", a.localSkinsFeature.Peek(), a.localSkinsEnable.Peek())
	}
}

func TestBotToOnlineUninstallsPluginAndPatch(t *testing.T) {
	a, _, st, _, gameinfo := newScopedFlowApp(t, "bots", true, true, func(st *scopedFlowState) {
		st.pluginInstalled = true
		st.pluginEnabled = true
		st.patchInstalled = true
		st.patchOwned = true
	})
	a.refresh(true)
	tt := ui.NewTester(a.view, 1000, 1200)
	tt.Frame()
	if err := tt.Click("Online play"); err != nil {
		t.Fatalf("switch online: %v", err)
	}
	if st.pluginUninstallCalls != 1 || st.patchUninstallCalls != 1 {
		t.Fatalf("uninstall calls plugin=%d patch=%d", st.pluginUninstallCalls, st.patchUninstallCalls)
	}
	if st.pluginInstalled || st.patchOwned {
		t.Fatalf("state after online plugin=%v patch=%v", st.pluginInstalled, st.patchOwned)
	}
	if got := currentGameInfoMode(t, gameinfo); got != "online" {
		t.Fatalf("gameinfo mode = %q", got)
	}
	if a.currentMode() != "online" {
		t.Fatalf("mode = %q", a.currentMode())
	}
	if !a.localSkinsFeature.Peek() || !a.localSkinsEnable.Peek() {
		t.Fatalf("feature/preference should persist: %v/%v", a.localSkinsFeature.Peek(), a.localSkinsEnable.Peek())
	}
}

func TestBotToOnlinePatchUninstallFailureRollsBackToBot(t *testing.T) {
	a, _, st, cfgPath, gameinfo := newScopedFlowApp(t, "bots", true, true, func(st *scopedFlowState) {
		st.pluginInstalled = true
		st.pluginEnabled = true
		st.patchInstalled = true
		st.patchOwned = true
		st.patchUninstallErr = errors.New("patch uninstall failed")
	})
	a.refresh(true)
	tt := ui.NewTester(a.view, 1000, 1200)
	if err := tt.Click("Online play"); err != nil {
		t.Fatalf("switch online: %v", err)
	}
	if a.currentMode() != "bots" {
		t.Fatalf("mode after rollback = %q", a.currentMode())
	}
	if got := currentGameInfoMode(t, gameinfo); got != "bots" {
		t.Fatalf("gameinfo after rollback = %q", got)
	}
	if !st.pluginInstalled || !st.patchOwned {
		t.Fatalf("rollback did not restore plugin/patch: plugin=%v patch=%v events=%v", st.pluginInstalled, st.patchOwned, st.events)
	}
	if st.enableCalls == 0 {
		t.Fatalf("plugin not reinstalled: events=%v", st.events)
	}
	saved, err := core.LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Mode != "bots" {
		t.Fatalf("saved mode = %q", saved.Mode)
	}
	if !a.errOpen.Peek() {
		t.Fatal("error dialog not shown")
	}
}

func TestOnlineToBotInstallsPatchAndPlugin(t *testing.T) {
	a, _, st, cfgPath, gameinfo := newScopedFlowApp(t, "online", true, true)
	q := queueUpdates(a)
	a.refresh(true)
	tt := ui.NewTester(a.view, 1000, 1200)
	tt.Frame()
	if err := tt.Click("Play against bots"); err != nil {
		t.Fatalf("switch bots: %v", err)
	}
	drainFlow(t, a, q, "online to bot", func() bool {
		return st.patchInstallCalls == 1 && st.enableCalls == 1 && st.patchInstalled && st.pluginEnabled && !a.modeTransitioning.Peek() && q.pending() == 0
	})
	if got := currentGameInfoMode(t, gameinfo); got != "bots" {
		t.Fatalf("gameinfo mode = %q", got)
	}
	if a.currentMode() != "bots" {
		t.Fatalf("mode = %q", a.currentMode())
	}
	if len(st.events) < 2 || st.events[0] != "patch:install" || st.events[1] != "plugin:install" {
		t.Fatalf("events = %v", st.events)
	}
	saved, err := core.LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Mode != "bots" {
		t.Fatalf("saved mode = %q", saved.Mode)
	}
}

func TestOnlineToBotRollsBackToOnlineOnPluginInstallFailure(t *testing.T) {
	a, _, st, cfgPath, gameinfo := newScopedFlowApp(t, "online", true, true)
	q := queueUpdates(a)
	a.refresh(true)
	st.pluginInstallErr = errors.New("plugin install failed")
	tt := ui.NewTester(a.view, 1000, 1200)
	tt.Frame()
	if err := tt.Click("Play against bots"); err != nil {
		t.Fatalf("switch bots: %v", err)
	}
	drainFlow(t, a, q, "online to bot rollback", func() bool {
		return st.patchUninstallCalls == 1 && !a.modeTransitioning.Peek() && q.pending() == 0
	})
	if a.currentMode() != "online" {
		t.Fatalf("mode after rollback = %q", a.currentMode())
	}
	if got := currentGameInfoMode(t, gameinfo); got != "online" {
		t.Fatalf("gameinfo after rollback = %q", got)
	}
	if st.patchOwned || st.pluginInstalled {
		t.Fatalf("rollback left components: patch=%v plugin=%v", st.patchOwned, st.pluginInstalled)
	}
	saved, err := core.LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Mode != "online" {
		t.Fatalf("saved mode = %q", saved.Mode)
	}
	if !a.errOpen.Peek() {
		t.Fatal("error dialog not shown")
	}
	tt.Frame()
	if !tt.HasText(a.T("skins.retryInstall")) {
		t.Fatalf("retry button missing in error dialog: %v", tt.Texts())
	}
	st.pluginInstallErr = nil
	if err := tt.Click(a.T("skins.retryInstall")); err != nil {
		t.Fatalf("retry install: %v", err)
	}
	drainFlow(t, a, q, "online to bot retry", func() bool {
		return st.patchInstallCalls == 2 && st.enableCalls == 2 && st.patchInstalled && st.pluginEnabled && a.currentMode() == "bots" && !a.modeTransitioning.Peek() && !a.errOpen.Peek() && q.pending() == 0
	})
	if got := currentGameInfoMode(t, gameinfo); got != "bots" {
		t.Fatalf("gameinfo after retry = %q", got)
	}
}

func TestOnlineToBotRollbackFailureIsReported(t *testing.T) {
	a, _, st, _, gameinfo := newScopedFlowApp(t, "online", true, true)
	q := queueUpdates(a)
	a.refresh(true)
	st.pluginInstallErr = errors.New("plugin install failed")
	st.patchUninstallErr = errors.New("rollback patch uninstall failed")
	tt := ui.NewTester(a.view, 1000, 1200)
	tt.Frame()
	if err := tt.Click("Play against bots"); err != nil {
		t.Fatalf("switch bots: %v", err)
	}
	drainFlow(t, a, q, "online to bot rollback failure", func() bool {
		return st.patchUninstallCalls == 1 && !a.modeTransitioning.Peek() && q.pending() == 0
	})
	if a.currentMode() != "online" || currentGameInfoMode(t, gameinfo) != "online" {
		t.Fatalf("mode after rollback = %q gameinfo = %q", a.currentMode(), currentGameInfoMode(t, gameinfo))
	}
	if !a.errOpen.Peek() {
		t.Fatal("error dialog not shown")
	}
	detail := a.errValue.Peek().Detail
	if !strings.Contains(detail, "plugin install failed") || !strings.Contains(detail, "rollback patch uninstall failed") {
		t.Fatalf("rollback error dropped from detail = %q", detail)
	}
	tt.Frame()
	if tt.HasText(a.T("skins.retryInstall")) {
		t.Fatal("retry button shown when rollback failed")
	}
}

func TestOnlineToBotRollbackReinstallsPartiallyRemovedPatchBeforePlugin(t *testing.T) {
	a, svc, st, _, gameinfo := newScopedFlowApp(t, "bots", true, true, func(st *scopedFlowState) {
		st.patchOwned = true
		st.patchInstalled = true
		st.pluginInstalled = true
		st.pluginEnabled = true
	})
	q := queueUpdates(a)
	a.refresh(true)
	svc.uninstallFn = func(_ context.Context, _ core.UpstreamPatchUninstallRequest, progress func(int64, int64)) (core.UpstreamPatchUninstallResult, error) {
		st.patchUninstallCalls++
		st.events = append(st.events, "patch:uninstall")
		if currentGameInfoMode(t, gameinfo) != "online" {
			t.Fatalf("patch uninstall attempted outside online mode")
		}
		st.patchInstalled = false
		st.patchOwned = true
		return core.UpstreamPatchUninstallResult{Incomplete: true}, nil
	}
	tt := ui.NewTester(a.view, 1000, 1200)
	tt.Frame()
	if err := tt.Click("Online play"); err != nil {
		t.Fatalf("switch online: %v", err)
	}
	drainFlow(t, a, q, "online rollback partial patch", func() bool {
		return st.patchUninstallCalls == 1 && !a.modeTransitioning.Peek() && q.pending() == 0
	})
	if a.currentMode() != "bots" || currentGameInfoMode(t, gameinfo) != "bots" {
		t.Fatalf("mode after rollback = %q gameinfo = %q", a.currentMode(), currentGameInfoMode(t, gameinfo))
	}
	if st.patchInstallCalls != 1 || !st.patchInstalled || !st.pluginEnabled || !st.pluginInstalled {
		t.Fatalf("rollback did not restore components: patchCalls=%d patchInstalled=%v pluginEnabled=%v pluginInstalled=%v", st.patchInstallCalls, st.patchInstalled, st.pluginEnabled, st.pluginInstalled)
	}
	if len(st.events) < 4 || st.events[0] != "plugin:uninstall" || st.events[1] != "patch:uninstall" || st.events[2] != "patch:install" || st.events[3] != "plugin:install" {
		t.Fatalf("events = %v", st.events)
	}
}

func TestStartupReconcilesOnlineCleanupAndBotInstall(t *testing.T) {
	t.Run("online cleanup", func(t *testing.T) {
		a, _, st, _, gameinfo := newScopedFlowApp(t, "online", true, true)
		q := queueUpdates(a)
		st.pluginInstalled = true
		st.pluginEnabled = true
		st.patchInstalled = true
		st.patchOwned = true
		a.refresh(true)
		drainFlow(t, a, q, "online startup cleanup", func() bool {
			return st.pluginUninstallCalls == 1 && st.patchUninstallCalls == 1 && !st.pluginInstalled && !st.patchOwned && q.pending() == 0
		})
		if currentGameInfoMode(t, gameinfo) != "online" {
			t.Fatal("startup cleanup changed gameinfo")
		}
	})

	t.Run("bot startup installs missing components", func(t *testing.T) {
		a, _, st, _, gameinfo := newScopedFlowApp(t, "bots", true, true)
		q := queueUpdates(a)
		a.refresh(true)
		drainFlow(t, a, q, "bot startup install", func() bool {
			return st.patchInstallCalls == 1 && st.enableCalls == 1 && st.patchOwned && st.pluginEnabled && q.pending() == 0
		})
		if currentGameInfoMode(t, gameinfo) != "bots" {
			t.Fatal("bot startup changed gameinfo")
		}
	})
}

func TestOnlineModeRejectsPatchInstallAndUIHidesInstall(t *testing.T) {
	a, svc, _, _, _ := newScopedFlowApp(t, "online", false, true)
	a.refresh(true)
	if a.upstreamActionEntry() != nil {
		t.Fatalf("online mode still offers upstream install action")
	}
	svc.installFn = func(context.Context, core.UpstreamPatchInstallRequest, func(int64, int64)) (core.PatchInstallResult, error) {
		t.Fatal("online mode attempted upstream patch install")
		return core.PatchInstallResult{}, nil
	}
}
