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
	linkCalls        int
	unlinkCalls      int
	uninstallCalls   int
	installErr       error
	linkErr          error
	unlinkErr        error
	uninstallErr     error
	uninstallResult  core.LocalSkinPluginUninstallResult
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
	svc.inspectFn = func(string, core.Catalog) core.UpstreamPatchInspection {
		return core.UpstreamPatchInspection{Installed: core.InstalledPatch{State: core.InstalledStateInstalled, Tag: "v1.4.10"}}
	}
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
		st.enabled = false
		return core.LocalSkinPluginInstallResult{
			Component: core.LocalSkinPluginComponentID,
			Version:   core.LocalSkinPluginVersion,
			Installed: true,
			Enabled:   false,
		}, nil
	}
	svc.linkLocalSkinPluginFn = func(string, string) error {
		st.linkCalls++
		if st.linkErr != nil {
			return st.linkErr
		}
		st.enabled = true
		return nil
	}
	svc.unlinkLocalSkinPluginFn = func(string, string) error {
		st.unlinkCalls++
		if st.unlinkErr != nil {
			return st.unlinkErr
		}
		st.enabled = false
		return nil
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
			return st.uninstallResult, st.uninstallErr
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
		box := localSkinsFeatureCheckbox(t, tt, a.T("skins.enable"))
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
		if _, ok := tt.AccessByRole(ui.RoleCheckBox, a.T("skins.enable")); ok {
			t.Fatalf("local skins page still shows bot load preference: %v", tt.Texts())
		}
		featureBox := localSkinsFeatureCheckbox(t, tt, a.T("skins.featureEnable"))
		if featureBox.Checked || featureBox.Disabled {
			t.Fatalf("feature checkbox checked=%v disabled=%v", featureBox.Checked, featureBox.Disabled)
		}
	})

	t.Run("preference off stores plugin but does not link", func(t *testing.T) {
		a, _, st, cfgPath, _ := newLocalSkinsFeatureSeam(t, "bots", true, false, false, false)
		q := queueUpdates(a)
		a.refresh(true)
		drainLocalSkinsFeatureUI(t, a, q, "stored plugin with pref off", func() bool {
			return st.installCalls == 1 && st.installed && !a.localSkinsInstalling.Peek() && q.pending() == 0
		})
		if st.linkCalls != 0 || st.enabled {
			t.Fatalf("linked with pref off = %d enabled=%v", st.linkCalls, st.enabled)
		}
		tt := localSkinsFeatureTester(a)
		box := localSkinsFeatureCheckbox(t, tt, a.T("skins.enable"))
		if box.Checked || box.Disabled {
			t.Fatalf("overview checkbox checked=%v disabled=%v", box.Checked, box.Disabled)
		}
		if !tt.HasText(a.T("skins.openLocalSkins")) {
			t.Fatalf("open local skins link missing with preference off: %v", tt.Texts())
		}
		if tt.HasText(a.T("skins.overviewPreferenceOff")) {
			t.Fatalf("unexpected preference hint: %v", tt.Texts())
		}
		if err := tt.Click(a.T("skins.enable")); err != nil {
			t.Fatalf("enable preference: %v", err)
		}
		drainLocalSkinsFeatureUI(t, a, q, "preference enable link", func() bool {
			return st.linkCalls == 1 && st.enabled && q.pending() == 0
		})
		saved, err := core.LoadConfig(cfgPath)
		if err != nil {
			t.Fatal(err)
		}
		if !saved.LocalSkinsFeatureEnabled || !saved.LocalSkinsBotLoad {
			t.Fatalf("saved config after enabling preference = %+v", saved)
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
		box := localSkinsFeatureCheckbox(t, tt, a.T("skins.enable"))
		if !box.Checked || box.Disabled {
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

func TestLocalSkinsOnlineMissingPluginStoresWithoutLinking(t *testing.T) {
	a, _, st, _, _ := newLocalSkinsFeatureSeam(t, "online", true, true, false, false)
	q := queueUpdates(a)
	a.refresh(true)
	drainLocalSkinsFeatureUI(t, a, q, "online hidden store install", func() bool {
		return st.installCalls == 1 && st.installed && !a.localSkinsInstalling.Peek() && q.pending() == 0
	})
	if st.enabled || st.linkCalls != 0 || st.unlinkCalls != 0 {
		t.Fatalf("online linked plugin: enabled=%v link=%d unlink=%d", st.enabled, st.linkCalls, st.unlinkCalls)
	}
	tt := localSkinsFeatureTester(a)
	openLocalSkins(t, a, tt)
	tt.Frame()
	count := 0
	for _, text := range tt.Texts() {
		if text == a.T("skins.statusNotInstalled") {
			count++
		}
	}
	if count != 0 {
		t.Fatalf("unexpected not-installed status while stored: %d: %v", count, tt.Texts())
	}
}

func TestLocalSkinsStartupAndFeatureToggleReconcile(t *testing.T) {
	t.Run("startup Bot desired load installs and links", func(t *testing.T) {
		a, _, st, cfgPath, _ := newLocalSkinsFeatureSeam(t, "bots", true, true, false, false)
		q := queueUpdates(a)
		a.refresh(true)
		drainLocalSkinsFeatureUI(t, a, q, "startup install", func() bool {
			return st.installCalls == 1 && st.linkCalls == 1 && !a.localSkinsInstalling.Peek() && a.localSkins.Peek().Plugin.Installed && q.pending() == 0
		})
		if st.installCalls != 1 || !st.installed || !st.enabled {
			t.Fatalf("install calls=%d installed=%v enabled=%v", st.installCalls, st.installed, st.enabled)
		}
		saved, err := core.LoadConfig(cfgPath)
		if err != nil {
			t.Fatal(err)
		}
		if !saved.LocalSkinsFeatureEnabled || !saved.LocalSkinsBotLoad {
			t.Fatalf("saved config feature=%v pref=%v", saved.LocalSkinsFeatureEnabled, saved.LocalSkinsBotLoad)
		}
	})

	t.Run("startup Online unlinks installed plugin without deleting", func(t *testing.T) {
		a, _, st, _, _ := newLocalSkinsFeatureSeam(t, "online", true, true, true, false)
		a.refresh(true)
		if st.unlinkCalls != 1 || st.uninstallCalls != 0 || !st.installed || st.enabled {
			t.Fatalf("unlink=%d uninstall=%d installed=%v enabled=%v", st.unlinkCalls, st.uninstallCalls, st.installed, st.enabled)
		}
	})

	t.Run("startup Online stores without linking", func(t *testing.T) {
		a, _, st, _, _ := newLocalSkinsFeatureSeam(t, "online", true, true, false, false)
		q := queueUpdates(a)
		a.refresh(true)
		drainLocalSkinsFeatureUI(t, a, q, "startup online stored install", func() bool {
			return st.installCalls == 1 && st.installed && !a.localSkinsInstalling.Peek() && q.pending() == 0
		})
		if st.installCalls != 1 || st.enabled || st.linkCalls != 0 || a.mode.Peek().Current != "online" {
			t.Fatalf("install calls=%d enabled=%v link=%d mode=%q", st.installCalls, st.enabled, st.linkCalls, a.mode.Peek().Current)
		}
	})

	t.Run("feature off uninstalls without confirmation", func(t *testing.T) {
		a, _, st, cfgPath, _ := newLocalSkinsFeatureSeam(t, "bots", true, true, true, false)
		a.refresh(true)
		tt := localSkinsFeatureTester(a)
		openLocalSkins(t, a, tt)
		q := queueUpdates(a)
		if err := tt.Click(a.T("skins.featureEnable")); err != nil {
			t.Fatalf("toggle feature off: %v", err)
		}
		drainLocalSkinsFeatureUI(t, a, q, "feature uninstall", func() bool {
			return st.uninstallCalls == 1 && !a.localSkinsUninstalling.Peek() && !st.installed && q.pending() == 0
		})
		tt.Frame()
		if tt.HasText(a.T("skins.uninstallConfirm")) || tt.HasText(a.T("skins.uninstallAction")) {
			t.Fatalf("legacy confirmation shown: %v", tt.Texts())
		}
		saved, err := core.LoadConfig(cfgPath)
		if err != nil {
			t.Fatal(err)
		}
		if saved.LocalSkinsFeatureEnabled || saved.LocalSkinsBotLoad {
			t.Fatalf("saved after feature disable = %+v", saved)
		}
		if !tt.HasText(a.T("skins.uninstalledNotice")) {
			t.Fatalf("uninstall notice missing: %v", tt.Texts())
		}
	})
}

func TestLocalSkinsFeatureOffInOnlineRemovesLeftoverPlugin(t *testing.T) {
	a, _, st, _, _ := newLocalSkinsFeatureSeam(t, "online", true, true, true, false)
	a.refresh(true)
	tt := localSkinsFeatureTester(a)
	openLocalSkins(t, a, tt)
	st.uninstallErr = errors.New("cleanup failed")
	q := queueUpdates(a)
	if err := tt.Click(a.T("skins.featureEnable")); err != nil {
		t.Fatalf("toggle feature off: %v", err)
	}
	drainLocalSkinsFeatureUI(t, a, q, "failed online uninstall", func() bool {
		return st.uninstallCalls == 1 && !a.localSkinsUninstalling.Peek() && a.localSkinsInstallFailed.Peek() && q.pending() == 0
	})
	if !st.installed {
		t.Fatal("failed uninstall reported plugin removed")
	}
	st.uninstallErr = nil
	tt.Frame()
	if err := tt.Click(a.T("skins.retryInstall")); err != nil {
		t.Fatalf("retry uninstall: %v", err)
	}
	drainLocalSkinsFeatureUI(t, a, q, "online feature off retry", func() bool {
		return st.uninstallCalls == 2 && !a.localSkinsUninstalling.Peek() && !st.installed && q.pending() == 0
	})
	if a.localSkinsFeature.Peek() || a.localSkinsEnable.Peek() {
		t.Fatalf("feature=%v pref=%v", a.localSkinsFeature.Peek(), a.localSkinsEnable.Peek())
	}
}
func TestLocalSkinsInstallFailureKeepsIntentAndRetries(t *testing.T) {
	a, _, st, cfgPath, _ := newLocalSkinsFeatureSeam(t, "bots", false, false, false, false)
	a.refresh(true)
	tt := localSkinsFeatureTester(a)
	openLocalSkins(t, a, tt)
	st.installErr = errors.New("secret install failure")
	q := queueUpdates(a)
	if err := tt.Click(a.T("skins.featureEnable")); err != nil {
		t.Fatalf("enable feature: %v", err)
	}
	drainLocalSkinsFeatureUI(t, a, q, "failed feature install", func() bool {
		return st.installCalls == 1 && !a.localSkinsInstalling.Peek() && a.localSkinsInstallFailed.Peek() && q.pending() == 0
	})
	tt.Frame()
	if !a.localSkinsFeature.Peek() || !a.localSkinsEnable.Peek() {
		t.Fatalf("intent after failure feature=%v pref=%v", a.localSkinsFeature.Peek(), a.localSkinsEnable.Peek())
	}
	want := a.T("skins.errorInstallFailed")
	if a.localSkinsError.Peek() != want {
		t.Fatalf("localized error = %q, want %q", a.localSkinsError.Peek(), want)
	}
	if !tt.HasText(want) || !tt.HasText(a.T("skins.retryInstall")) {
		t.Fatalf("error or retry missing: %v", tt.Texts())
	}
	if tt.HasText("secret install failure") {
		t.Fatalf("raw error leaked: %v", tt.Texts())
	}
	saved, err := core.LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if !saved.LocalSkinsFeatureEnabled || !saved.LocalSkinsBotLoad {
		t.Fatalf("saved intent after failure = %+v", saved)
	}
	st.installErr = nil
	q2 := queueUpdates(a)
	if err := tt.Click(a.T("skins.retryInstall")); err != nil {
		t.Fatalf("retry install: %v", err)
	}
	drainLocalSkinsFeatureUI(t, a, q2, "retry feature install", func() bool {
		return st.installCalls == 2 && !a.localSkinsInstalling.Peek() && st.installed && !a.localSkinsInstallFailed.Peek() && q2.pending() == 0
	})
	tt.Frame()
	if a.localSkinsError.Peek() != "" {
		t.Fatalf("error survived retry: %q", a.localSkinsError.Peek())
	}
	if tt.HasText(a.T("skins.retryInstall")) {
		t.Fatalf("retry stayed after success: %v", tt.Texts())
	}
	if !tt.HasText(a.T("skins.statusEnabled")) {
		t.Fatalf("enabled status missing: %v", tt.Texts())
	}
}

func TestLocalSkinsUninstallFailureAndIncompleteAreLocalizedAndRetryable(t *testing.T) {
	t.Run("generic failure", func(t *testing.T) {
		a, _, st, cfgPath, _ := newLocalSkinsFeatureSeam(t, "bots", true, true, true, false)
		a.refresh(true)
		tt := localSkinsFeatureTester(a)
		openLocalSkins(t, a, tt)
		st.uninstallErr = errors.New("uninstall failed")
		q := queueUpdates(a)
		if err := tt.Click(a.T("skins.featureEnable")); err != nil {
			t.Fatalf("toggle feature off: %v", err)
		}
		drainLocalSkinsFeatureUI(t, a, q, "failed uninstall", func() bool {
			return st.uninstallCalls == 1 && !a.localSkinsUninstalling.Peek() && a.localSkinsInstallFailed.Peek() && q.pending() == 0
		})
		tt.Frame()
		want := a.T("skins.uninstallFailed")
		if a.localSkinsError.Peek() != want || a.notice.Peek() != want {
			t.Fatalf("localized failure error=%q notice=%q want=%q", a.localSkinsError.Peek(), a.notice.Peek(), want)
		}
		if !tt.HasText(want) || !tt.HasText(a.T("skins.retryInstall")) {
			t.Fatalf("failure or retry missing: %v", tt.Texts())
		}
		if !st.installed {
			t.Fatal("failed uninstall reported plugin removed")
		}
		saved, err := core.LoadConfig(cfgPath)
		if err != nil {
			t.Fatal(err)
		}
		if saved.LocalSkinsFeatureEnabled || saved.LocalSkinsBotLoad {
			t.Fatalf("failed uninstall did not persist intent = %+v", saved)
		}
		st.uninstallErr = nil
		q2 := queueUpdates(a)
		if err := tt.Click(a.T("skins.retryInstall")); err != nil {
			t.Fatalf("retry uninstall: %v", err)
		}
		drainLocalSkinsFeatureUI(t, a, q2, "retry uninstall", func() bool {
			return st.uninstallCalls == 2 && !a.localSkinsUninstalling.Peek() && !st.installed && q2.pending() == 0
		})
		tt.Frame()
		if a.localSkinsError.Peek() != "" {
			t.Fatalf("error survived uninstall retry: %q", a.localSkinsError.Peek())
		}
		if tt.HasText(a.T("skins.retryInstall")) {
			t.Fatalf("retry stayed after uninstall: %v", tt.Texts())
		}
	})

	t.Run("incomplete remnants", func(t *testing.T) {
		a, _, st, _, _ := newLocalSkinsFeatureSeam(t, "bots", true, true, true, false)
		a.refresh(true)
		tt := localSkinsFeatureTester(a)
		openLocalSkins(t, a, tt)
		st.uninstallErr = core.ErrLocalSkinUninstallIncomplete
		st.uninstallResult = core.LocalSkinPluginUninstallResult{Incomplete: true, Residuals: []string{"addons/counterstrikesharp/plugins/InventorySimulator/left.dll"}}
		q := queueUpdates(a)
		if err := tt.Click(a.T("skins.featureEnable")); err != nil {
			t.Fatalf("toggle feature off: %v", err)
		}
		drainLocalSkinsFeatureUI(t, a, q, "incomplete uninstall", func() bool {
			return st.uninstallCalls == 1 && !a.localSkinsUninstalling.Peek() && a.localSkinsInstallFailed.Peek() && q.pending() == 0
		})
		tt.Frame()
		want := a.Tf("skins.uninstallIncomplete", map[string]string{"paths": "addons/counterstrikesharp/plugins/InventorySimulator/left.dll"})
		if a.localSkinsError.Peek() != want {
			t.Fatalf("localized incomplete = %q, want %q", a.localSkinsError.Peek(), want)
		}
		if !tt.HasText(want) || !tt.HasText(a.T("skins.retryInstall")) {
			t.Fatalf("incomplete detail or retry missing: %v", tt.Texts())
		}
		st.uninstallErr = nil
		st.uninstallResult = core.LocalSkinPluginUninstallResult{}
		q2 := queueUpdates(a)
		if err := tt.Click(a.T("skins.retryInstall")); err != nil {
			t.Fatalf("retry incomplete uninstall: %v", err)
		}
		drainLocalSkinsFeatureUI(t, a, q2, "retry incomplete uninstall", func() bool {
			return st.uninstallCalls == 2 && !a.localSkinsUninstalling.Peek() && !st.installed && q2.pending() == 0
		})
		tt.Frame()
		if a.localSkinsError.Peek() != "" {
			t.Fatalf("error survived incomplete retry: %q", a.localSkinsError.Peek())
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
	box := localSkinsFeatureCheckbox(t, tt, a.T("skins.enable"))
	if !box.Checked || !box.Disabled {
		t.Fatalf("overview checkbox checked=%v disabled=%v", box.Checked, box.Disabled)
	}
	if !tt.HasText(a.T("skins.overviewCs2Hint")) {
		t.Fatalf("overview CS2 hint missing: %v", tt.Texts())
	}
	openLocalSkins(t, a, tt)
	featureBox := localSkinsFeatureCheckbox(t, tt, a.T("skins.featureEnable"))
	if !featureBox.Checked || !featureBox.Disabled {
		t.Fatalf("feature checkbox checked=%v disabled=%v", featureBox.Checked, featureBox.Disabled)
	}
	if _, ok := tt.AccessByRole(ui.RoleCheckBox, a.T("skins.enable")); ok {
		t.Fatalf("local skins page exposes removed preference checkbox: %v", tt.Texts())
	}
	if !tt.HasText(a.T("skins.closeCs2Hint")) {
		t.Fatalf("local page CS2 hint missing: %v", tt.Texts())
	}
	if tt.HasText(a.T("skins.installNow")) || tt.HasText(a.T("skins.uninstall")) {
		t.Fatalf("legacy install controls present: %v", tt.Texts())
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

func TestLocalSkinsUninstallDisablesControlsWhileInProgress(t *testing.T) {
	a, _, st, _, _ := newLocalSkinsFeatureSeam(t, "bots", true, true, true, false)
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
	if err := tt.Click(a.T("skins.featureEnable")); err != nil {
		t.Fatalf("toggle feature off: %v", err)
	}
	select {
	case <-entered:
	case <-time.After(2 * time.Second):
		t.Fatal("uninstall did not start")
	}
	if !a.localSkinsUninstalling.Peek() {
		t.Fatal("uninstalling signal not set")
	}
	if err := tt.Click("Play"); err != nil {
		t.Fatalf("go to Play: %v", err)
	}
	tt.Frame()
	box := localSkinsFeatureCheckbox(t, tt, a.T("skins.enable"))
	if box.Checked || !box.Disabled {
		t.Fatalf("in-progress overview checkbox checked=%v disabled=%v", box.Checked, box.Disabled)
	}
	close(gate)
	drainLocalSkinsFeatureUI(t, a, q, "uninstall completion", func() bool {
		return st.uninstallCalls == 1 && !a.localSkinsUninstalling.Peek() && !st.installed && q.pending() == 0
	})
}

func TestLocalSkinsRecordErrorDoesNotShowInstallFailureRetry(t *testing.T) {
	a, _, st, _, _ := newLocalSkinsFeatureSeam(t, "online", true, true, true, false)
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
	if a.localSkinsInstallFailed.Peek() {
		t.Fatal("record validation error marked install failed")
	}
}

func TestLocalSkinsFeatureAndPreferencePersistAcrossAppRecreation(t *testing.T) {
	a, svc, st, cfgPath, _ := newLocalSkinsFeatureSeam(t, "bots", true, true, true, false)
	a.refresh(true)
	tt := localSkinsFeatureTester(a)
	q := queueUpdates(a)
	if err := tt.Click(a.T("skins.enable")); err != nil {
		t.Fatalf("toggle preference off: %v", err)
	}
	drainLocalSkinsFeatureUI(t, a, q, "preference-off unlink", func() bool {
		return st.unlinkCalls == 1 && !a.localSkinsUninstalling.Peek() && st.installed && !st.enabled && q.pending() == 0
	})
	if st.uninstallCalls != 0 {
		t.Fatalf("preference off uninstalled hidden store: %d", st.uninstallCalls)
	}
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
	if st.installCalls != 0 || !st.installed || st.enabled {
		t.Fatalf("recreated app installed=%d installedNow=%v enabled=%v", st.installCalls, st.installed, st.enabled)
	}
	tt2 := localSkinsFeatureTester(recreated)
	overviewBox := localSkinsFeatureCheckbox(t, tt2, recreated.T("skins.enable"))
	if overviewBox.Checked || overviewBox.Disabled {
		t.Fatalf("recreated overview checkbox checked=%v disabled=%v", overviewBox.Checked, overviewBox.Disabled)
	}
	openLocalSkins(t, recreated, tt2)
	featureBox := localSkinsFeatureCheckbox(t, tt2, recreated.T("skins.featureEnable"))
	if !featureBox.Checked || featureBox.Disabled {
		t.Fatalf("recreated feature checkbox checked=%v disabled=%v", featureBox.Checked, featureBox.Disabled)
	}
	if _, ok := tt2.AccessByRole(ui.RoleCheckBox, recreated.T("skins.enable")); ok {
		t.Fatalf("recreated local skins page exposes removed preference checkbox: %v", tt2.Texts())
	}
}

func TestLocalSkinsOnlineSwitchUnlinksAndKeepsStoredPlugin(t *testing.T) {
	t.Run("online switch unlinks plugin and keeps feature preference", func(t *testing.T) {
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
		drainLocalSkinsFeatureUI(t, a, q, "online unlink", func() bool {
			return st.unlinkCalls == 1 && !st.enabled && q.pending() == 0
		})
		tt.Frame()
		if a.mode.Peek().Current != "online" || !st.installed || st.uninstallCalls != 0 {
			t.Fatalf("mode=%q installed=%v uninstallCalls=%d", a.mode.Peek().Current, st.installed, st.uninstallCalls)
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

	t.Run("unlink failure keeps online switch and reports", func(t *testing.T) {
		a, _, st, cfgPath, _ := newLocalSkinsFeatureSeam(t, "bots", true, true, true, false)
		st.unlinkErr = core.ErrLocalSkinLinkFailed
		a.refresh(true)
		tt := localSkinsFeatureTester(a)
		q := queueUpdates(a)
		if err := tt.Click("Online play"); err != nil {
			t.Fatalf("switch online: %v", err)
		}
		drainLocalSkinsFeatureUI(t, a, q, "failed online unlink", func() bool {
			return st.unlinkCalls == 1 && q.pending() == 0
		})
		tt.Frame()
		if a.notice.Peek() != a.T("skins.linkFailed") {
			t.Fatalf("localized unlink failure notice = %q", a.notice.Peek())
		}
		if a.mode.Peek().Current != "online" || !st.installed || !a.localSkinsFeature.Peek() || !a.localSkinsEnable.Peek() {
			t.Fatalf("state mode=%q installed=%v feature=%v pref=%v", a.mode.Peek().Current, st.installed, a.localSkinsFeature.Peek(), a.localSkinsEnable.Peek())
		}
		saved, err := core.LoadConfig(cfgPath)
		if err != nil {
			t.Fatal(err)
		}
		if saved.Mode != "online" || !saved.LocalSkinsFeatureEnabled || !saved.LocalSkinsBotLoad {
			t.Fatalf("saved config after failed unlink = %+v", saved)
		}
	})
}
