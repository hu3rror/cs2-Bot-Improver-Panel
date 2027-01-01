package main

import (
	"context"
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
	linkErr              error
	unlinkErr            error
	patchInstallErr      error
	patchUninstallErr    error
	enableCalls          int
	linkCalls            int
	unlinkCalls          int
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
	a.upstreamInstallPrompted = true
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
		st.pluginEnabled = false
		return core.LocalSkinPluginInstallResult{
			Component: core.LocalSkinPluginComponentID,
			Version:   core.LocalSkinPluginVersion,
			Installed: true,
			Enabled:   false,
		}, nil
	}
	svc.linkLocalSkinPluginFn = func(string, string) error {
		st.linkCalls++
		st.events = append(st.events, "plugin:link")
		if st.linkErr != nil {
			return st.linkErr
		}
		st.pluginEnabled = true
		return nil
	}
	svc.unlinkLocalSkinPluginFn = func(string, string) error {
		st.unlinkCalls++
		st.events = append(st.events, "plugin:unlink")
		if st.unlinkErr != nil {
			return st.unlinkErr
		}
		st.pluginEnabled = false
		return nil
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

func TestPlayBotModeOverviewFeatureOffNavigationAndFeatureToggle(t *testing.T) {
	a, _, st, cfgPath, _ := newScopedFlowApp(t, "bots", false, true, func(st *scopedFlowState) {
		st.patchInstalled = true
		st.patchOwned = true
	})
	tt := ui.NewTester(a.view, 1000, 1200)
	tt.Frame()
	if tt.HasText("Enable local skins in Bot mode") {
		t.Fatalf("bot overview exposes skin toggle: %v", tt.Texts())
	}
	if !overviewStatusShown(tt, a, a.T("skins.overviewStatusFeatureOff")) {
		t.Fatalf("feature off status missing: %v", tt.Texts())
	}
	if err := tt.Click(a.T("skins.plugin")); err != nil {
		t.Fatalf("open local skins: %v", err)
	}
	tt.Frame()
	if a.page.Peek() != pageGameplay || a.gameplayTab.Peek() != gameplayTabLocalSkins {
		t.Fatalf("page = %q tab = %d", a.page.Peek(), a.gameplayTab.Peek())
	}
	if _, ok := tt.AccessByRole(ui.RoleCheckBox, "Enable local skins in Bot mode"); ok {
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
	if !overviewStatusShown(tt, a, a.T("skins.overviewStatusEnabled")) || !hasOverviewLocalSkinsLink(tt, a) {
		t.Fatalf("enabled status or manage entry missing: %v", tt.Texts())
	}
}

func TestPlayLocalSkinsOverviewIsReadOnly(t *testing.T) {
	a, _, st, cfgPath, _ := newScopedFlowApp(t, "bots", true, true, func(st *scopedFlowState) {
		st.pluginInstalled = true
		st.pluginEnabled = true
		st.patchInstalled = true
		st.patchOwned = true
	})
	a.refresh(true)
	tt := ui.NewTester(a.view, 1000, 1200)
	tt.Frame()
	if tt.HasText("Enable local skins in Bot mode") {
		t.Fatalf("bot overview exposes skin toggle: %v", tt.Texts())
	}
	if !overviewStatusShown(tt, a, a.T("skins.overviewStatusEnabled")) || !hasOverviewLocalSkinsLink(tt, a) {
		t.Fatalf("enabled status or manage entry missing: %v", tt.Texts())
	}
	before, err := core.LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := tt.Click(a.T("skins.plugin")); err != nil {
		t.Fatalf("open local skins management: %v", err)
	}
	tt.Frame()
	if a.page.Peek() != pageGameplay || a.gameplayTab.Peek() != gameplayTabLocalSkins {
		t.Fatalf("page = %q tab = %d", a.page.Peek(), a.gameplayTab.Peek())
	}
	after, err := core.LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if before.LocalSkinsFeatureEnabled != after.LocalSkinsFeatureEnabled || before.LocalSkinsBotLoad != after.LocalSkinsBotLoad ||
		a.localSkinsEnable.Peek() != before.LocalSkinsBotLoad ||
		st.linkCalls != 0 || st.unlinkCalls != 0 || st.pluginUninstallCalls != 0 {
		t.Fatalf("overview navigation changed skin state: before=%+v after=%+v pref=%v link=%d unlink=%d uninstall=%d", before, after, a.localSkinsEnable.Peek(), st.linkCalls, st.unlinkCalls, st.pluginUninstallCalls)
	}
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
	a.openGameplayTab(gameplayTabLocalSkins)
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

func TestBotToOnlineUnlinksPluginAndKeepsPatch(t *testing.T) {
	a, _, st, cfgPath, gameinfo := newScopedFlowApp(t, "bots", true, true, func(st *scopedFlowState) {
		st.pluginInstalled = true
		st.pluginEnabled = true
		st.patchInstalled = true
		st.patchOwned = true
	})
	a.refresh(true)
	tt := ui.NewTester(a.view, 1000, 1200)
	tt.Frame()
	if err := tt.Click("Online mode"); err != nil {
		t.Fatalf("switch online: %v", err)
	}
	if st.unlinkCalls != 1 || st.pluginUninstallCalls != 0 || st.patchUninstallCalls != 0 {
		t.Fatalf("calls unlink=%d pluginUninstall=%d patchUninstall=%d", st.unlinkCalls, st.pluginUninstallCalls, st.patchUninstallCalls)
	}
	if !st.pluginInstalled || st.pluginEnabled || !st.patchOwned {
		t.Fatalf("state after online plugin=%v enabled=%v patch=%v", st.pluginInstalled, st.pluginEnabled, st.patchOwned)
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
	saved, err := core.LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Mode != "online" {
		t.Fatalf("saved mode = %q", saved.Mode)
	}
}

func TestBotToOnlineUnlinkFailureKeepsPatchAndReports(t *testing.T) {
	a, _, st, _, gameinfo := newScopedFlowApp(t, "bots", true, true, func(st *scopedFlowState) {
		st.pluginInstalled = true
		st.pluginEnabled = true
		st.patchInstalled = true
		st.patchOwned = true
		st.unlinkErr = core.ErrLocalSkinLinkFailed
	})
	a.refresh(true)
	tt := ui.NewTester(a.view, 1000, 1200)
	tt.Frame()
	if err := tt.Click("Online mode"); err != nil {
		t.Fatalf("switch online: %v", err)
	}
	if a.currentMode() != "online" || currentGameInfoMode(t, gameinfo) != "online" {
		t.Fatalf("mode after unlink failure = %q gameinfo = %q", a.currentMode(), currentGameInfoMode(t, gameinfo))
	}
	if st.patchUninstallCalls != 0 || !st.patchOwned || !st.pluginInstalled {
		t.Fatalf("components changed: patchUninstall=%d patch=%v plugin=%v", st.patchUninstallCalls, st.patchOwned, st.pluginInstalled)
	}
	if !a.localSkinsInstallFailed.Peek() || a.notice.Peek() != a.T("skins.linkFailed") {
		t.Fatalf("unlink failure not reported: failed=%v notice=%q", a.localSkinsInstallFailed.Peek(), a.notice.Peek())
	}
}

func TestOnlineToBotWithoutPatchIsBlocked(t *testing.T) {
	a, _, st, _, gameinfo := newScopedFlowApp(t, "online", true, true, func(st *scopedFlowState) {
		st.pluginInstalled = true
		st.pluginEnabled = false
	})
	a.refresh(true)
	tt := ui.NewTester(a.view, 1000, 1200)
	tt.Frame()
	if err := tt.Click("Play against bots"); err != nil {
		t.Fatalf("switch bots: %v", err)
	}
	if a.currentMode() != "online" || currentGameInfoMode(t, gameinfo) != "online" {
		t.Fatalf("mode changed without patch: %q gameinfo=%q", a.currentMode(), currentGameInfoMode(t, gameinfo))
	}
	if st.patchInstallCalls != 0 || st.enableCalls != 0 || st.linkCalls != 0 {
		t.Fatalf("component action attempted without patch: patch=%d enable=%d link=%d", st.patchInstallCalls, st.enableCalls, st.linkCalls)
	}
	if !a.errOpen.Peek() {
		t.Fatal("error dialog not shown")
	}
	if a.errValue.Peek().Code != "E1086" {
		t.Fatalf("error code = %q", a.errValue.Peek().Code)
	}
}

func TestOnlineToBotWithPatchLinksStoredPlugin(t *testing.T) {
	a, _, st, cfgPath, gameinfo := newScopedFlowApp(t, "online", true, true, func(st *scopedFlowState) {
		st.patchInstalled = true
		st.patchOwned = true
		st.pluginInstalled = true
		st.pluginEnabled = false
	})
	q := queueUpdates(a)
	a.refresh(true)
	tt := ui.NewTester(a.view, 1000, 1200)
	tt.Frame()
	if err := tt.Click("Play against bots"); err != nil {
		t.Fatalf("switch bots: %v", err)
	}
	drainFlow(t, a, q, "online to bot link", func() bool {
		return st.linkCalls == 1 && st.pluginEnabled && a.currentMode() == "bots" && !a.modeTransitioning.Peek() && q.pending() == 0
	})
	if got := currentGameInfoMode(t, gameinfo); got != "bots" {
		t.Fatalf("gameinfo mode = %q", got)
	}
	if st.patchInstallCalls != 0 || st.enableCalls != 0 || st.pluginUninstallCalls != 0 || st.patchUninstallCalls != 0 || !st.patchOwned {
		t.Fatalf("mode switch touched components: patchInstall=%d enable=%d patchUninstall=%d patchOwned=%v", st.patchInstallCalls, st.enableCalls, st.patchUninstallCalls, st.patchOwned)
	}
	saved, err := core.LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Mode != "bots" {
		t.Fatalf("saved mode = %q", saved.Mode)
	}
}

func TestOnlineToBotLinkFailureKeepsSwitchAndReportsRetry(t *testing.T) {
	a, _, st, _, gameinfo := newScopedFlowApp(t, "online", true, true, func(st *scopedFlowState) {
		st.patchInstalled = true
		st.patchOwned = true
		st.pluginInstalled = true
		st.pluginEnabled = false
		st.linkErr = core.ErrLocalSkinLinkFailed
	})
	q := queueUpdates(a)
	a.refresh(true)
	tt := ui.NewTester(a.view, 1000, 1200)
	tt.Frame()
	if err := tt.Click("Play against bots"); err != nil {
		t.Fatalf("switch bots: %v", err)
	}
	drainFlow(t, a, q, "online to bot link error", func() bool {
		return st.linkCalls == 1 && !a.modeTransitioning.Peek() && a.localSkinsInstallFailed.Peek() && q.pending() == 0
	})
	if a.currentMode() != "bots" || currentGameInfoMode(t, gameinfo) != "bots" || st.pluginEnabled {
		t.Fatalf("mode=%q gameinfo=%q enabled=%v", a.currentMode(), currentGameInfoMode(t, gameinfo), st.pluginEnabled)
	}
	if a.localSkinsError.Peek() != a.T("skins.linkFailed") {
		t.Fatalf("localized error = %q", a.localSkinsError.Peek())
	}
	st.linkErr = nil
	a.retryLocalSkinsReconcile()
	drainFlow(t, a, q, "online to bot link retry", func() bool {
		return st.linkCalls == 2 && st.pluginEnabled && !a.localSkinsInstallFailed.Peek() && q.pending() == 0
	})
}

func TestOnlineToBotBlockedWithoutPatchPreservesStoredPlugin(t *testing.T) {
	a, _, st, _, gameinfo := newScopedFlowApp(t, "online", true, true, func(st *scopedFlowState) {
		st.pluginInstalled = true
		st.pluginEnabled = false
	})
	a.refresh(true)
	tt := ui.NewTester(a.view, 1000, 1200)
	tt.Frame()
	if err := tt.Click("Play against bots"); err != nil {
		t.Fatalf("switch bots: %v", err)
	}
	if a.currentMode() != "online" || currentGameInfoMode(t, gameinfo) != "online" {
		t.Fatalf("mode after blocked switch = %q gameinfo=%q", a.currentMode(), currentGameInfoMode(t, gameinfo))
	}
	if st.patchInstallCalls != 0 || st.enableCalls != 0 || st.linkCalls != 0 || st.pluginUninstallCalls != 0 {
		t.Fatalf("blocked switch touched components: patch=%d enable=%d link=%d uninstall=%d", st.patchInstallCalls, st.enableCalls, st.linkCalls, st.pluginUninstallCalls)
	}
	if !st.pluginInstalled || st.pluginEnabled {
		t.Fatalf("stored plugin changed: installed=%v enabled=%v", st.pluginInstalled, st.pluginEnabled)
	}
	if !a.errOpen.Peek() {
		t.Fatal("error dialog not shown")
	}
}

func TestModeSwitchesKeepUpstreamPatchAcrossRounds(t *testing.T) {
	a, _, st, _, gameinfo := newScopedFlowApp(t, "bots", true, true, func(st *scopedFlowState) {
		st.patchInstalled = true
		st.patchOwned = true
		st.pluginInstalled = true
		st.pluginEnabled = true
	})
	a.refresh(true)
	tt := ui.NewTester(a.view, 1000, 1200)
	tt.Frame()
	if err := tt.Click("Online mode"); err != nil {
		t.Fatalf("switch online: %v", err)
	}
	if err := tt.Click("Play against bots"); err != nil {
		t.Fatalf("switch bots: %v", err)
	}
	if currentGameInfoMode(t, gameinfo) != "bots" || a.currentMode() != "bots" {
		t.Fatalf("mode = %q gameinfo = %q", a.currentMode(), currentGameInfoMode(t, gameinfo))
	}
	if st.patchInstallCalls != 0 || st.patchUninstallCalls != 0 || !st.patchOwned {
		t.Fatalf("patch changed: install=%d uninstall=%d owned=%v", st.patchInstallCalls, st.patchUninstallCalls, st.patchOwned)
	}
	if st.unlinkCalls != 1 || st.linkCalls != 1 || st.enableCalls != 0 || st.pluginUninstallCalls != 0 || !st.pluginInstalled || !st.pluginEnabled {
		t.Fatalf("plugin link cycle: unlink=%d link=%d enable=%d uninstall=%d installed=%v enabled=%v", st.unlinkCalls, st.linkCalls, st.enableCalls, st.pluginUninstallCalls, st.pluginInstalled, st.pluginEnabled)
	}
}

func TestStartupUnlinksOnlineAndLinksBotWithoutInstallingComponents(t *testing.T) {
	t.Run("online startup unlinks and keeps patch", func(t *testing.T) {
		a, _, st, _, gameinfo := newScopedFlowApp(t, "online", true, true, func(st *scopedFlowState) {
			st.pluginInstalled = true
			st.pluginEnabled = true
			st.patchInstalled = true
			st.patchOwned = true
		})
		q := queueUpdates(a)
		a.refresh(true)
		drainFlow(t, a, q, "online startup unlink", func() bool {
			return st.unlinkCalls == 1 && !st.pluginEnabled && st.pluginInstalled && q.pending() == 0
		})
		if st.patchUninstallCalls != 0 || !st.patchOwned || currentGameInfoMode(t, gameinfo) != "online" {
			t.Fatalf("patch=%v uninstall=%d gameinfo=%q", st.patchOwned, st.patchUninstallCalls, currentGameInfoMode(t, gameinfo))
		}
	})

	t.Run("bot startup links stored plugin and keeps patch", func(t *testing.T) {
		a, _, st, _, gameinfo := newScopedFlowApp(t, "bots", true, true, func(st *scopedFlowState) {
			st.pluginInstalled = true
			st.pluginEnabled = false
			st.patchInstalled = true
			st.patchOwned = true
		})
		q := queueUpdates(a)
		a.refresh(true)
		drainFlow(t, a, q, "bot startup link", func() bool {
			return st.linkCalls == 1 && st.pluginEnabled && q.pending() == 0
		})
		if st.patchInstallCalls != 0 || st.enableCalls != 0 || !st.patchOwned || currentGameInfoMode(t, gameinfo) != "bots" {
			t.Fatalf("patchInstall=%d enable=%d patch=%v gameinfo=%q", st.patchInstallCalls, st.enableCalls, st.patchOwned, currentGameInfoMode(t, gameinfo))
		}
	})
}

func TestOnlineModeAllowsPatchInstallAction(t *testing.T) {
	a, _, _, _, _ := newScopedFlowApp(t, "online", false, true)
	a.upstreamInstallPrompted = false
	a.refresh(true)
	if a.upstreamActionEntry() == nil {
		t.Fatal("online mode hides upstream install action")
	}
	if !a.upstreamOpen.Peek() {
		t.Fatal("startup install prompt not opened for missing patch")
	}
}
