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

type localSkinsFeatureSeamState struct {
	installed        bool
	enabled          bool
	cs2Running       bool
	installCalls     int
	uninstallCalls   int
	installErr       error
	uninstallErr     error
	uninstallEntered chan struct{}
	uninstallGate    chan struct{}
}

func newLocalSkinsFeatureSeam(t *testing.T, mode string, feature, pref, installed, cs2Running bool) (*App, *fakeUpstreamService, *localSkinsFeatureSeamState, string, string) {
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
	a := newApp(cfgPath, cfg)
	st := &localSkinsFeatureSeamState{installed: installed, enabled: installed, cs2Running: cs2Running}
	svc := &fakeUpstreamService{}
	svc.inspectLocalSkinsFn = func(string, string) core.LocalSkinsInspection {
		plugin := core.LocalSkinPluginStatus{
			Component:       core.LocalSkinPluginComponentID,
			State:           core.LocalSkinPluginStateNotInstalled,
			DefaultDisabled: true,
		}
		if st.installed {
			plugin.Installed = true
			plugin.Enabled = st.enabled
			plugin.State = core.LocalSkinPluginStateDisabled
			if st.enabled {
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
					UpstreamPatchInstalled: true,
					RuntimeInstalled:       true,
				},
			},
			CS2Running: st.cs2Running,
			SteamIDs:   core.SteamIDDetection{Accounts: []core.SteamAccount{{SteamID64: "76561198000000001", MostRecent: true}}},
		}
	}
	svc.enableLocalSkinPluginFn = func(_ context.Context, request core.LocalSkinPluginEnableRequest, progress func(int64, int64)) (core.LocalSkinPluginInstallResult, error) {
		st.installCalls++
		if request.CSGO != csgo || request.StateDir != filepath.Dir(cfgPath) {
			t.Fatalf("install request = %+v", request)
		}
		if st.installErr != nil {
			return core.LocalSkinPluginInstallResult{}, st.installErr
		}
		if progress != nil {
			progress(50, 100)
		}
		st.installed = true
		st.enabled = true
		return core.LocalSkinPluginInstallResult{
			Component: core.LocalSkinPluginComponentID,
			Version:   core.LocalSkinPluginVersion,
			Installed: true,
			Enabled:   true,
		}, nil
	}
	svc.uninstallLocalSkinPluginFn = func(_ context.Context, request core.LocalSkinPluginUninstallRequest, progress func(int64, int64)) (core.LocalSkinPluginUninstallResult, error) {
		st.uninstallCalls++
		if request.CSGO != csgo || request.StateDir != filepath.Dir(cfgPath) {
			t.Fatalf("uninstall request = %+v", request)
		}
		if st.uninstallEntered != nil {
			close(st.uninstallEntered)
		}
		if st.uninstallGate != nil {
			<-st.uninstallGate
		}
		if st.uninstallErr != nil {
			return core.LocalSkinPluginUninstallResult{}, st.uninstallErr
		}
		if progress != nil {
			progress(50, 100)
		}
		st.installed = false
		st.enabled = false
		return core.LocalSkinPluginUninstallResult{}, nil
	}
	a.components = svc
	if err := core.SaveConfig(cfgPath, cfg); err != nil {
		t.Fatal(err)
	}
	return a, svc, st, cfgPath, csgo
}

func localSkinsFeatureTester(a *App) *ui.Tester {
	tt := ui.NewTester(a.view, 1000, 1200)
	tt.Frame()
	return tt
}

func drainLocalSkinsFeatureUI(t *testing.T, a *App, q *uiQueue, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for {
		if q.pending() > 0 {
			q.drain()
		}
		if cond() {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s (pending=%d installing=%v uninstalling=%v)", what, q.pending(), a.localSkinsInstalling.Peek(), a.localSkinsUninstalling.Peek())
		}
		time.Sleep(time.Millisecond)
	}
}

func localSkinsFeatureCheckbox(t *testing.T, tt *ui.Tester, name string) ui.AccessInfo {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleCheckBox, name)
	if !ok {
		t.Fatalf("checkbox %q not found: %v", name, tt.Texts())
	}
	return info
}

func TestLocalSkinsFeatureConfigDefaultsMigrationAndPreferenceReset(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	old := `{"config_version":1,"first_run_done":true,"language":"english","mode":"bots"}`
	if err := os.WriteFile(cfgPath, []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := core.LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.LocalSkinsFeatureEnabled || !cfg.LocalSkinsBotLoad {
		t.Fatalf("migrated defaults feature=%v pref=%v", cfg.LocalSkinsFeatureEnabled, cfg.LocalSkinsBotLoad)
	}
	cfg.LocalSkinsFeatureEnabled = true
	cfg.LocalSkinsBotLoad = false
	if err := core.SaveConfig(cfgPath, cfg); err != nil {
		t.Fatal(err)
	}
	reloaded, err := core.LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if !reloaded.LocalSkinsFeatureEnabled || reloaded.LocalSkinsBotLoad {
		t.Fatalf("persisted values feature=%v pref=%v", reloaded.LocalSkinsFeatureEnabled, reloaded.LocalSkinsBotLoad)
	}

	a, _, st, seamCfgPath, _ := newLocalSkinsFeatureSeam(t, "bots", false, false, false, false)
	a.refresh(true)
	tt := localSkinsFeatureTester(a)
	openLocalSkins(t, a, tt)
	q := queueUpdates(a)
	if err := tt.Click(a.T("skins.featureEnable")); err != nil {
		t.Fatalf("enable feature: %v", err)
	}
	drainLocalSkinsFeatureUI(t, a, q, "feature install", func() bool {
		return st.installCalls == 1 && !a.localSkinsInstalling.Peek() && a.localSkins.Peek().Plugin.Installed && q.pending() == 0
	})
	tt.Frame()
	saved, err := core.LoadConfig(seamCfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if !saved.LocalSkinsFeatureEnabled || !saved.LocalSkinsBotLoad {
		t.Fatalf("enabling feature did not reset pref: feature=%v pref=%v", saved.LocalSkinsFeatureEnabled, saved.LocalSkinsBotLoad)
	}
	if !tt.HasText(a.T("skins.installedNotice")) {
		t.Fatalf("install notice missing: %v", tt.Texts())
	}
}

func TestLocalSkinsOverviewStatesAndNavigation(t *testing.T) {
	t.Run("feature off", func(t *testing.T) {
		a, _, st, _, _ := newLocalSkinsFeatureSeam(t, "bots", false, true, false, false)
		a.refresh(true)
		tt := localSkinsFeatureTester(a)
		box := localSkinsFeatureCheckbox(t, tt, a.T("skins.featureEnable"))
		if box.Checked || !box.Disabled {
			t.Fatalf("overview checkbox checked=%v disabled=%v", box.Checked, box.Disabled)
		}
		if st.installCalls != 0 {
			t.Fatalf("install calls with feature off = %d", st.installCalls)
		}
		if !tt.HasText(a.T("skins.overviewFeatureOff")) {
			t.Fatalf("feature off explanation missing: %v", tt.Texts())
		}
		if err := tt.Click(a.T("skins.openLocalSkins")); err != nil {
			t.Fatalf("navigate to local skins: %v", err)
		}
		tt.Frame()
		if a.page.Peek() != pageLocalSkins {
			t.Fatalf("page = %q, want local skins", a.page.Peek())
		}
		if !tt.HasText(a.T("skins.featureHint")) {
			t.Fatalf("feature hint missing: %v", tt.Texts())
		}
		pluginBox := localSkinsFeatureCheckbox(t, tt, a.T("skins.enable"))
		if !pluginBox.Disabled {
			t.Fatalf("plugin preference checkbox disabled=%v", pluginBox.Disabled)
		}
	})

	t.Run("preference off", func(t *testing.T) {
		a, _, st, _, _ := newLocalSkinsFeatureSeam(t, "bots", true, false, false, false)
		a.refresh(true)
		tt := localSkinsFeatureTester(a)
		box := localSkinsFeatureCheckbox(t, tt, a.T("skins.featureEnable"))
		if box.Checked || !box.Disabled {
			t.Fatalf("overview checkbox checked=%v disabled=%v", box.Checked, box.Disabled)
		}
		if !tt.HasText(a.T("skins.overviewPreferenceOff")) {
			t.Fatalf("preference off explanation missing: %v", tt.Texts())
		}
		if st.installCalls != 0 {
			t.Fatalf("install calls with pref off = %d", st.installCalls)
		}
		if err := tt.Click(a.T("skins.openLocalSkins")); err != nil {
			t.Fatalf("navigate to local skins: %v", err)
		}
		tt.Frame()
		if a.page.Peek() != pageLocalSkins {
			t.Fatalf("page = %q", a.page.Peek())
		}
	})

	t.Run("feature and preference on but plugin missing", func(t *testing.T) {
		a, _, st, _, _ := newLocalSkinsFeatureSeam(t, "bots", true, true, false, false)
		st.installErr = errors.New("install failed")
		q := queueUpdates(a)
		a.refresh(true)
		drainLocalSkinsFeatureUI(t, a, q, "failed install", func() bool {
			return st.installCalls == 1 && !a.localSkinsInstalling.Peek() && q.pending() == 0
		})
		tt := localSkinsFeatureTester(a)
		if a.mode.Peek().Current != "bots" {
			t.Fatalf("mode changed after install failure: %q", a.mode.Peek().Current)
		}
		box := localSkinsFeatureCheckbox(t, tt, a.T("skins.featureEnable"))
		if !box.Checked || !box.Disabled {
			t.Fatalf("overview checkbox checked=%v disabled=%v", box.Checked, box.Disabled)
		}
		if !tt.HasText(a.T("skins.statusNotInstalled")) {
			t.Fatalf("not-installed label missing: %v", tt.Texts())
		}
		if !tt.HasText(a.T("skins.openLocalSkins")) {
			t.Fatalf("local skins link missing: %v", tt.Texts())
		}
		openLocalSkins(t, a, tt)
		if !tt.HasText(a.T("skins.errorInstallFailed")) || !tt.HasText(a.T("skins.retryInstall")) {
			t.Fatalf("install error or retry missing: %v", tt.Texts())
		}
	})
}

func TestLocalSkinsShowsExplicitBotLoadPreferenceStatus(t *testing.T) {
	t.Run("preference off", func(t *testing.T) {
		a, _, _, _, _ := newLocalSkinsFeatureSeam(t, "bots", true, false, true, false)
		a.refresh(true)
		tt := localSkinsFeatureTester(a)
		openLocalSkins(t, a, tt)
		if !tt.HasText(a.T("skins.statusDisabled")) {
			t.Fatalf("disabled preference status missing: %v", tt.Texts())
		}
	})

	t.Run("preference on", func(t *testing.T) {
		a, _, st, _, _ := newLocalSkinsFeatureSeam(t, "bots", true, true, true, false)
		st.enabled = false
		a.refreshLocalSkins(false)
		tt := localSkinsFeatureTester(a)
		openLocalSkins(t, a, tt)
		if !tt.HasText(a.T("skins.statusEnabled")) {
			t.Fatalf("enabled preference status missing: %v", tt.Texts())
		}
	})
}

func TestLocalSkinsUninstallShowsCloseCS2HintNearDisabledButton(t *testing.T) {
	a, _, st, _, _ := newLocalSkinsFeatureSeam(t, "bots", true, true, true, true)
	a.refresh(true)
	tt := localSkinsFeatureTester(a)
	openLocalSkins(t, a, tt)
	info, ok := tt.AccessByRole(ui.RoleButton, a.T("skins.uninstall"))
	if !ok {
		t.Fatalf("uninstall button missing: %v", tt.Texts())
	}
	if !info.Disabled {
		t.Fatalf("uninstall button enabled while CS2 running: %v", tt.Texts())
	}
	if !tt.HasText(a.T("skins.uninstallCs2Running")) {
		t.Fatalf("uninstall CS2 hint missing on page: %v", tt.Texts())
	}
	if err := tt.Click(a.T("skins.uninstall")); err != nil {
		t.Fatalf("click disabled uninstall: %v", err)
	}
	tt.Frame()
	if a.localSkinsUninstallOpen.Peek() || st.uninstallCalls != 0 {
		t.Fatalf("uninstall opened=%v calls=%d", a.localSkinsUninstallOpen.Peek(), st.uninstallCalls)
	}
}

func TestLocalSkinsStartupAndFeatureToggleReconcile(t *testing.T) {
	t.Run("startup Bot desired load installs", func(t *testing.T) {
		a, _, st, cfgPath, _ := newLocalSkinsFeatureSeam(t, "bots", true, true, false, false)
		q := queueUpdates(a)
		a.refresh(true)
		drainLocalSkinsFeatureUI(t, a, q, "startup install", func() bool {
			return st.installCalls == 1 && !a.localSkinsInstalling.Peek() && a.localSkins.Peek().Plugin.Installed && q.pending() == 0
		})
		if st.installCalls != 1 || !st.installed {
			t.Fatalf("install calls=%d installed=%v", st.installCalls, st.installed)
		}
		saved, err := core.LoadConfig(cfgPath)
		if err != nil {
			t.Fatal(err)
		}
		if !saved.LocalSkinsFeatureEnabled || !saved.LocalSkinsBotLoad {
			t.Fatalf("saved config feature=%v pref=%v", saved.LocalSkinsFeatureEnabled, saved.LocalSkinsBotLoad)
		}
	})

	t.Run("startup Online does not install", func(t *testing.T) {
		a, _, st, _, _ := newLocalSkinsFeatureSeam(t, "online", true, true, false, false)
		a.refresh(true)
		time.Sleep(20 * time.Millisecond)
		if st.installCalls != 0 || a.mode.Peek().Current != "online" {
			t.Fatalf("install calls=%d mode=%q", st.installCalls, a.mode.Peek().Current)
		}
	})

	t.Run("Online to Bot installs and failure keeps Bot with retry", func(t *testing.T) {
		a, _, st, cfgPath, _ := newLocalSkinsFeatureSeam(t, "online", true, true, false, false)
		a.refresh(true)
		tt := localSkinsFeatureTester(a)
		st.installErr = errors.New("install failed")
		q := queueUpdates(a)
		if err := tt.Click("Play against bots"); err != nil {
			t.Fatalf("switch to bots: %v", err)
		}
		drainLocalSkinsFeatureUI(t, a, q, "failed switch install", func() bool {
			return st.installCalls == 1 && !a.localSkinsInstalling.Peek() && q.pending() == 0
		})
		tt.Frame()
		if a.mode.Peek().Current != "bots" {
			t.Fatalf("failed install blocked Bot switch: mode=%q", a.mode.Peek().Current)
		}
		if st.installed || !a.localSkinsFeature.Peek() || !a.localSkinsEnable.Peek() {
			t.Fatalf("state after failure installed=%v feature=%v pref=%v", st.installed, a.localSkinsFeature.Peek(), a.localSkinsEnable.Peek())
		}
		openLocalSkins(t, a, tt)
		if !tt.HasText(a.T("skins.retryInstall")) {
			t.Fatalf("retry install button missing: %v", tt.Texts())
		}
		st.installErr = nil
		q2 := queueUpdates(a)
		if err := tt.Click(a.T("skins.retryInstall")); err != nil {
			t.Fatalf("retry install: %v", err)
		}
		drainLocalSkinsFeatureUI(t, a, q2, "retry install", func() bool {
			return st.installCalls == 2 && !a.localSkinsInstalling.Peek() && a.localSkins.Peek().Plugin.Installed && q2.pending() == 0
		})
		tt.Frame()
		if a.localSkinsError.Peek() != "" {
			t.Fatalf("install error survived retry: %q", a.localSkinsError.Peek())
		}
		saved, err := core.LoadConfig(cfgPath)
		if err != nil {
			t.Fatal(err)
		}
		if saved.Mode != "bots" || !saved.LocalSkinsFeatureEnabled || !saved.LocalSkinsBotLoad {
			t.Fatalf("saved config after recovery = %+v", saved)
		}
	})
}

func TestLocalSkinsPreferenceAndFeatureDisableConfirmFlows(t *testing.T) {
	t.Run("preference off confirmation cancel and confirm", func(t *testing.T) {
		a, _, st, cfgPath, _ := newLocalSkinsFeatureSeam(t, "bots", true, true, true, false)
		a.refresh(true)
		tt := localSkinsFeatureTester(a)
		openLocalSkins(t, a, tt)
		if err := tt.Click(a.T("skins.enable")); err != nil {
			t.Fatalf("toggle preference off: %v", err)
		}
		tt.Frame()
		if !tt.HasText(a.T("skins.uninstallPreferenceAction")) {
			t.Fatalf("preference confirm text missing: %v", tt.Texts())
		}
		if err := tt.Click(a.T("updates.cancel")); err != nil {
			t.Fatalf("cancel uninstall: %v", err)
		}
		tt.Frame()
		if !a.localSkinsFeature.Peek() || !a.localSkinsEnable.Peek() || st.uninstallCalls != 0 {
			t.Fatalf("cancel changed state feature=%v pref=%v calls=%d", a.localSkinsFeature.Peek(), a.localSkinsEnable.Peek(), st.uninstallCalls)
		}
		if err := tt.Click(a.T("skins.enable")); err != nil {
			t.Fatalf("toggle preference off again: %v", err)
		}
		tt.Frame()
		q := queueUpdates(a)
		if err := tt.Click(a.T("skins.uninstallAction")); err != nil {
			t.Fatalf("confirm uninstall: %v", err)
		}
		drainLocalSkinsFeatureUI(t, a, q, "preference uninstall", func() bool {
			return st.uninstallCalls == 1 && !a.localSkinsUninstalling.Peek() && a.localSkinsUninstallResult.Peek() != nil && q.pending() == 0
		})
		tt.Frame()
		if !a.localSkinsFeature.Peek() || a.localSkinsEnable.Peek() || st.installed {
			t.Fatalf("state after uninstall feature=%v pref=%v installed=%v", a.localSkinsFeature.Peek(), a.localSkinsEnable.Peek(), st.installed)
		}
		saved, err := core.LoadConfig(cfgPath)
		if err != nil {
			t.Fatal(err)
		}
		if !saved.LocalSkinsFeatureEnabled || saved.LocalSkinsBotLoad {
			t.Fatalf("saved after preference uninstall = %+v", saved)
		}
	})

	t.Run("feature off confirmation and preserved data explanation", func(t *testing.T) {
		a, _, st, cfgPath, _ := newLocalSkinsFeatureSeam(t, "bots", true, true, true, false)
		a.refresh(true)
		tt := localSkinsFeatureTester(a)
		openLocalSkins(t, a, tt)
		if err := tt.Click(a.T("skins.featureEnable")); err != nil {
			t.Fatalf("toggle feature off: %v", err)
		}
		tt.Frame()
		if !tt.HasText(a.T("skins.uninstallFeatureAction")) || !tt.HasText(a.T("skins.uninstallRequirement")) {
			t.Fatalf("feature confirm explanation missing: %v", tt.Texts())
		}
		q := queueUpdates(a)
		if err := tt.Click(a.T("skins.uninstallAction")); err != nil {
			t.Fatalf("confirm feature uninstall: %v", err)
		}
		drainLocalSkinsFeatureUI(t, a, q, "feature uninstall", func() bool {
			return st.uninstallCalls == 1 && !a.localSkinsUninstalling.Peek() && a.localSkinsUninstallResult.Peek() != nil && q.pending() == 0
		})
		tt.Frame()
		saved, err := core.LoadConfig(cfgPath)
		if err != nil {
			t.Fatal(err)
		}
		if saved.LocalSkinsFeatureEnabled || saved.LocalSkinsBotLoad {
			t.Fatalf("saved after feature disable = %+v", saved)
		}
		if st.installed {
			t.Fatal("plugin still installed after feature disable")
		}
	})

	t.Run("uninstall failure restores previous state and retries", func(t *testing.T) {
		a, _, st, cfgPath, _ := newLocalSkinsFeatureSeam(t, "bots", true, true, true, false)
		a.refresh(true)
		tt := localSkinsFeatureTester(a)
		openLocalSkins(t, a, tt)
		if err := tt.Click(a.T("skins.enable")); err != nil {
			t.Fatalf("toggle preference off: %v", err)
		}
		tt.Frame()
		st.uninstallErr = errors.New("uninstall failed")
		q := queueUpdates(a)
		if err := tt.Click(a.T("skins.uninstallAction")); err != nil {
			t.Fatalf("confirm uninstall: %v", err)
		}
		drainLocalSkinsFeatureUI(t, a, q, "failed uninstall", func() bool {
			return st.uninstallCalls == 1 && !a.localSkinsUninstalling.Peek() && a.localSkinsUninstallError.Peek() != "" && q.pending() == 0
		})
		tt.Frame()
		if !a.localSkinsFeature.Peek() || !a.localSkinsEnable.Peek() {
			t.Fatalf("failure did not restore state feature=%v pref=%v", a.localSkinsFeature.Peek(), a.localSkinsEnable.Peek())
		}
		if a.localSkinsUninstallError.Peek() != a.T("skins.uninstallFailed") {
			t.Fatalf("localized failure = %q", a.localSkinsUninstallError.Peek())
		}
		saved, err := core.LoadConfig(cfgPath)
		if err != nil {
			t.Fatal(err)
		}
		if !saved.LocalSkinsFeatureEnabled || !saved.LocalSkinsBotLoad {
			t.Fatalf("failed uninstall persisted changed state = %+v", saved)
		}
		if !tt.HasText(a.T("skins.uninstallRetry")) {
			t.Fatalf("retry uninstall action missing: %v", tt.Texts())
		}
		st.uninstallErr = nil
		q2 := queueUpdates(a)
		if err := tt.Click(a.T("skins.uninstallRetry")); err != nil {
			t.Fatalf("retry uninstall: %v", err)
		}
		drainLocalSkinsFeatureUI(t, a, q2, "retry uninstall", func() bool {
			return st.uninstallCalls == 2 && !a.localSkinsUninstalling.Peek() && a.localSkinsUninstallResult.Peek() != nil && q2.pending() == 0
		})
		tt.Frame()
		if !a.localSkinsFeature.Peek() || a.localSkinsEnable.Peek() || st.installed {
			t.Fatalf("state after retry feature=%v pref=%v installed=%v", a.localSkinsFeature.Peek(), a.localSkinsEnable.Peek(), st.installed)
		}
	})
}

func TestLocalSkinsOnlineSwitchUninstallsAndFailureKeepsBot(t *testing.T) {
	t.Run("online switch uninstalls plugin and keeps feature preference", func(t *testing.T) {
		a, _, st, cfgPath, _ := newLocalSkinsFeatureSeam(t, "bots", true, true, true, false)
		stateDir := a.stateDir()
		if err := os.MkdirAll(stateDir, 0o755); err != nil {
			t.Fatal(err)
		}
		storePath := core.SkinStorePath(stateDir)
		if err := os.WriteFile(storePath, []byte(`{"version":1,"profiles":{}}`), 0o644); err != nil {
			t.Fatal(err)
		}
		before, err := os.ReadFile(storePath)
		if err != nil {
			t.Fatal(err)
		}
		a.refresh(true)
		tt := localSkinsFeatureTester(a)
		q := queueUpdates(a)
		if err := tt.Click("Online play"); err != nil {
			t.Fatalf("switch online: %v", err)
		}
		drainLocalSkinsFeatureUI(t, a, q, "online uninstall", func() bool {
			return st.uninstallCalls == 1 && !a.localSkinsUninstalling.Peek() && q.pending() == 0
		})
		tt.Frame()
		if a.mode.Peek().Current != "online" || st.installed {
			t.Fatalf("mode=%q installed=%v", a.mode.Peek().Current, st.installed)
		}
		after, err := os.ReadFile(storePath)
		if err != nil {
			t.Fatal(err)
		}
		if string(before) != string(after) {
			t.Fatal("skin records changed during online switch uninstall")
		}
		saved, err := core.LoadConfig(cfgPath)
		if err != nil {
			t.Fatal(err)
		}
		if saved.Mode != "online" || !saved.LocalSkinsFeatureEnabled || !saved.LocalSkinsBotLoad {
			t.Fatalf("saved config after online switch = %+v", saved)
		}
	})

	t.Run("uninstall failure blocks online switch and preserves state", func(t *testing.T) {
		a, _, st, cfgPath, _ := newLocalSkinsFeatureSeam(t, "bots", true, true, true, false)
		st.uninstallErr = core.ErrLocalSkinUninstallCS2Running
		a.refresh(true)
		tt := localSkinsFeatureTester(a)
		q := queueUpdates(a)
		if err := tt.Click("Online play"); err != nil {
			t.Fatalf("switch online: %v", err)
		}
		drainLocalSkinsFeatureUI(t, a, q, "failed online uninstall", func() bool {
			return st.uninstallCalls == 1 && q.pending() == 0
		})
		tt.Frame()
		if !tt.HasText(a.T("skins.uninstallCs2Running")) {
			t.Fatalf("localized uninstall failure missing: %v", tt.Texts())
		}
		if a.mode.Peek().Current != "bots" || !st.installed || !a.localSkinsFeature.Peek() || !a.localSkinsEnable.Peek() {
			t.Fatalf("state mode=%q installed=%v feature=%v pref=%v", a.mode.Peek().Current, st.installed, a.localSkinsFeature.Peek(), a.localSkinsEnable.Peek())
		}
		saved, err := core.LoadConfig(cfgPath)
		if err != nil {
			t.Fatal(err)
		}
		if saved.Mode != "bots" || !saved.LocalSkinsFeatureEnabled || !saved.LocalSkinsBotLoad {
			t.Fatalf("saved config after failed switch = %+v", saved)
		}
	})
}

func TestLocalSkinsCS2RunningDisablesControlsAndDefersInstall(t *testing.T) {
	a, _, st, _, _ := newLocalSkinsFeatureSeam(t, "bots", true, true, false, true)
	q := queueUpdates(a)
	a.refresh(true)
	if st.installCalls != 0 || !a.localSkinsReconcileDeferred {
		t.Fatalf("install during CS2 calls=%d deferred=%v", st.installCalls, a.localSkinsReconcileDeferred)
	}
	tt := localSkinsFeatureTester(a)
	box := localSkinsFeatureCheckbox(t, tt, a.T("skins.featureEnable"))
	if !box.Checked || !box.Disabled {
		t.Fatalf("overview checkbox checked=%v disabled=%v", box.Checked, box.Disabled)
	}
	if !tt.HasText(a.T("skins.overviewCs2Hint")) {
		t.Fatalf("overview CS2 hint missing: %v", tt.Texts())
	}
	openLocalSkins(t, a, tt)
	featureBox := localSkinsFeatureCheckbox(t, tt, a.T("skins.featureEnable"))
	prefBox := localSkinsFeatureCheckbox(t, tt, a.T("skins.enable"))
	if !featureBox.Disabled || !prefBox.Disabled {
		t.Fatalf("local page controls featureDisabled=%v prefDisabled=%v", featureBox.Disabled, prefBox.Disabled)
	}
	if !tt.HasText(a.T("skins.closeCs2Hint")) {
		t.Fatalf("local page CS2 hint missing: %v", tt.Texts())
	}
	if err := tt.Click(a.T("skins.installNow")); err != nil {
		t.Fatalf("click install while CS2 running: %v", err)
	}
	tt.Frame()
	if st.installCalls != 0 {
		t.Fatalf("install clicked while CS2 running calls=%d", st.installCalls)
	}
	st.cs2Running = false
	a.refresh(false)
	drainLocalSkinsFeatureUI(t, a, q, "deferred install", func() bool {
		return st.installCalls == 1 && !a.localSkinsInstalling.Peek() && a.localSkins.Peek().Plugin.Installed && q.pending() == 0
	})
	if a.localSkinsReconcileDeferred {
		t.Fatal("deferred reconciliation flag survived install")
	}
}

func TestLocalSkinsUninstallButtonTurnsOffBotLoadPreference(t *testing.T) {
	a, _, st, cfgPath, _ := newLocalSkinsFeatureSeam(t, "bots", true, true, true, false)
	a.refresh(true)
	tt := localSkinsFeatureTester(a)
	openLocalSkins(t, a, tt)
	q := queueUpdates(a)
	if err := tt.Click(a.T("skins.uninstall")); err != nil {
		t.Fatalf("click uninstall: %v", err)
	}
	tt.Frame()
	if !tt.HasText(a.T("skins.uninstallConfirm")) {
		t.Fatalf("uninstall confirmation missing: %v", tt.Texts())
	}
	if err := tt.Click(a.T("skins.uninstallAction")); err != nil {
		t.Fatalf("confirm uninstall: %v", err)
	}
	drainLocalSkinsFeatureUI(t, a, q, "manual uninstall", func() bool {
		return st.uninstallCalls == 1 && !a.localSkinsUninstalling.Peek() && a.localSkinsUninstallResult.Peek() != nil && q.pending() == 0
	})
	if !a.localSkinsFeature.Peek() || a.localSkinsEnable.Peek() || st.installed {
		t.Fatalf("state after uninstall feature=%v pref=%v installed=%v", a.localSkinsFeature.Peek(), a.localSkinsEnable.Peek(), st.installed)
	}
	saved, err := core.LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if !saved.LocalSkinsFeatureEnabled || saved.LocalSkinsBotLoad {
		t.Fatalf("saved after manual uninstall = %+v", saved)
	}
}

func TestLocalSkinsUninstallInProgressKeepsDialogOpenWithoutCancel(t *testing.T) {
	a, _, st, cfgPath, _ := newLocalSkinsFeatureSeam(t, "bots", true, true, true, false)
	a.refresh(true)
	tt := localSkinsFeatureTester(a)
	openLocalSkins(t, a, tt)
	gate := make(chan struct{})
	entered := make(chan struct{})
	st.uninstallGate = gate
	st.uninstallEntered = entered
	defer func() {
		select {
		case <-gate:
		default:
			close(gate)
		}
	}()
	q := queueUpdates(a)
	if err := tt.Click(a.T("skins.enable")); err != nil {
		t.Fatalf("toggle preference off: %v", err)
	}
	tt.Frame()
	if err := tt.Click(a.T("skins.uninstallAction")); err != nil {
		t.Fatalf("confirm uninstall: %v", err)
	}
	select {
	case <-entered:
	case <-time.After(2 * time.Second):
		t.Fatal("uninstall did not start")
	}
	tt.Frame()
	if !a.localSkinsUninstallOpen.Peek() {
		t.Fatal("uninstall dialog closed while uninstalling")
	}
	if tt.HasText(a.T("updates.cancel")) {
		t.Fatalf("cancel offered while uninstalling: %v", tt.Texts())
	}
	if !tt.HasText(a.T("skins.uninstallProgress")) {
		t.Fatalf("uninstall progress missing: %v", tt.Texts())
	}
	if !a.localSkinsFeature.Peek() || a.localSkinsEnable.Peek() || !a.localSkinsUninstalling.Peek() || !st.installed {
		t.Fatalf("state while uninstalling feature=%v pref=%v uninstalling=%v installed=%v", a.localSkinsFeature.Peek(), a.localSkinsEnable.Peek(), a.localSkinsUninstalling.Peek(), st.installed)
	}
	saved, err := core.LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if !saved.LocalSkinsFeatureEnabled || !saved.LocalSkinsBotLoad {
		t.Fatalf("saved during uninstall = %+v", saved)
	}
	close(gate)
	drainLocalSkinsFeatureUI(t, a, q, "uninstall completion", func() bool {
		return st.uninstallCalls == 1 && !a.localSkinsUninstalling.Peek() && a.localSkinsUninstallResult.Peek() != nil && q.pending() == 0
	})
	tt.Frame()
	if !a.localSkinsUninstallOpen.Peek() {
		t.Fatal("uninstall dialog closed before result acknowledgement")
	}
	if !tt.HasText(a.T("skins.uninstallSuccess")) {
		t.Fatalf("uninstall result missing: %v", tt.Texts())
	}
	if st.installed {
		t.Fatal("plugin still installed after uninstall completed")
	}
	if err := tt.Click(a.T("common.ok")); err != nil {
		t.Fatalf("close uninstall result: %v", err)
	}
	tt.Frame()
	if a.localSkinsUninstallOpen.Peek() {
		t.Fatal("uninstall dialog did not close after OK")
	}
	saved, err = core.LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if !saved.LocalSkinsFeatureEnabled || saved.LocalSkinsBotLoad {
		t.Fatalf("saved after uninstall completion = %+v", saved)
	}
}

func TestLocalSkinsRecordErrorDoesNotChangeInstallActionToRetry(t *testing.T) {
	a, _, st, _, _ := newLocalSkinsFeatureSeam(t, "online", true, true, false, false)
	a.refresh(true)
	tt := localSkinsFeatureTester(a)
	openLocalSkins(t, a, tt)
	fillLocalSkinsKnife(t, a, "507", "0", "2", "", "", "")
	tt.Frame()
	if err := localSkinsClickSave(t, a, tt); err != nil {
		t.Fatalf("save record: %v", err)
	}
	tt.Frame()
	if st.installCalls != 0 {
		t.Fatalf("install calls = %d", st.installCalls)
	}
	if !tt.HasText(a.T("skins.errorWear")) {
		t.Fatalf("record validation error missing: %v", tt.Texts())
	}
	if tt.HasText(a.T("skins.retryInstall")) {
		t.Fatalf("install action says retry after record error %q: %v", a.localSkinsError.Peek(), tt.Texts())
	}
	if !tt.HasText(a.T("skins.installNow")) {
		t.Fatalf("install action missing Install now: %v", tt.Texts())
	}
}

func TestLocalSkinsFeatureAndPreferencePersistAcrossAppRecreation(t *testing.T) {
	a, svc, st, cfgPath, _ := newLocalSkinsFeatureSeam(t, "bots", true, true, true, false)
	a.refresh(true)
	tt := localSkinsFeatureTester(a)
	openLocalSkins(t, a, tt)
	q := queueUpdates(a)
	if err := tt.Click(a.T("skins.enable")); err != nil {
		t.Fatalf("toggle preference off: %v", err)
	}
	tt.Frame()
	if !tt.HasText(a.T("skins.uninstallConfirm")) {
		t.Fatalf("uninstall confirmation missing: %v", tt.Texts())
	}
	if err := tt.Click(a.T("skins.uninstallAction")); err != nil {
		t.Fatalf("confirm uninstall: %v", err)
	}
	drainLocalSkinsFeatureUI(t, a, q, "preference-off uninstall", func() bool {
		return st.uninstallCalls == 1 && !a.localSkinsUninstalling.Peek() && a.localSkinsUninstallResult.Peek() != nil && q.pending() == 0
	})
	saved, err := core.LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if !saved.LocalSkinsFeatureEnabled || saved.LocalSkinsBotLoad {
		t.Fatalf("saved before recreation = %+v", saved)
	}
	recreated := newApp(cfgPath, saved)
	recreated.components = svc
	recreated.refresh(true)
	if !recreated.localSkinsFeature.Peek() || recreated.localSkinsEnable.Peek() {
		t.Fatalf("recreated signals feature=%v pref=%v", recreated.localSkinsFeature.Peek(), recreated.localSkinsEnable.Peek())
	}
	tt2 := localSkinsFeatureTester(recreated)
	overviewBox := localSkinsFeatureCheckbox(t, tt2, recreated.T("skins.featureEnable"))
	if overviewBox.Checked || !overviewBox.Disabled {
		t.Fatalf("recreated overview checkbox checked=%v disabled=%v", overviewBox.Checked, overviewBox.Disabled)
	}
	if !tt2.HasText(recreated.T("skins.overviewPreferenceOff")) {
		t.Fatalf("recreated overview preference-off text missing: %v", tt2.Texts())
	}
	openLocalSkins(t, recreated, tt2)
	featureBox := localSkinsFeatureCheckbox(t, tt2, recreated.T("skins.featureEnable"))
	prefBox := localSkinsFeatureCheckbox(t, tt2, recreated.T("skins.enable"))
	if !featureBox.Checked || featureBox.Disabled {
		t.Fatalf("recreated feature checkbox checked=%v disabled=%v", featureBox.Checked, featureBox.Disabled)
	}
	if prefBox.Checked || prefBox.Disabled {
		t.Fatalf("recreated preference checkbox checked=%v disabled=%v", prefBox.Checked, prefBox.Disabled)
	}
}
