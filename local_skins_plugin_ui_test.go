package main

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

func localSkinsPluginTestFixture(t *testing.T, mode string) (*App, *ui.Tester, *fakeUpstreamService, *int, *error) {
	t.Helper()
	csgo, _ := localSkinsFixture(t, singleAccountLogin("76561198000000001"))
	cfg := core.DefaultConfig()
	cfg.FirstRunDone = true
	cfg.Language = "english"
	cfg.CSGOPath = csgo
	cfg.LocalSkinsFeatureEnabled = false
	cfg.LocalSkinsBotLoad = false
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	a := newApp(cfgPath, cfg)
	svc := &fakeUpstreamService{}
	enabled := false
	calls := 0
	var lastError error
	svc.inspectLocalSkinsFn = func(gotCSGO, gotState string) core.LocalSkinsInspection {
		state := core.LocalSkinPluginStateDisabled
		if enabled {
			state = core.LocalSkinPluginStateEnabled
		}
		return core.LocalSkinsInspection{
			Plugin: core.LocalSkinPluginStatus{
				Component:       core.LocalSkinPluginComponentID,
				State:           state,
				Installed:       enabled,
				Enabled:         enabled,
				DefaultDisabled: true,
			},
			Payload: core.LocalSkinPluginPayloadStatus{Version: core.LocalSkinPluginVersion, ChecksumStatus: core.LocalSkinPluginChecksumVerified},
			Compatibility: core.LocalSkinCompatibilityStatus{
				Compatible: true,
				Dependencies: core.LocalSkinDependencyStatus{
					UpstreamPatchInstalled: true,
					RuntimeInstalled:       true,
				},
			},
			SteamIDs: core.SteamIDDetection{Accounts: []core.SteamAccount{{SteamID64: "76561198000000001", MostRecent: true}}},
		}
	}
	svc.enableLocalSkinPluginFn = func(ctx context.Context, request core.LocalSkinPluginEnableRequest, progress func(int64, int64)) (core.LocalSkinPluginInstallResult, error) {
		calls++
		if request.CSGO != csgo || request.StateDir != filepath.Dir(cfgPath) {
			t.Fatalf("enable request = %+v", request)
		}
		if lastError != nil {
			return core.LocalSkinPluginInstallResult{}, lastError
		}
		if progress != nil {
			progress(50, 100)
		}
		enabled = true
		return core.LocalSkinPluginInstallResult{
			Component: core.LocalSkinPluginComponentID,
			Version:   core.LocalSkinPluginVersion,
			Installed: true,
			Enabled:   true,
		}, nil
	}
	a.components = svc
	a.refresh(true)
	a.mode.Set(core.ModeInfo{Current: mode, OnlinePresent: true, BotsPresent: true})
	tt := ui.NewTester(a.view, 1000, 1200)
	tt.Frame()
	openLocalSkins(t, a, tt)
	return a, tt, svc, &calls, &lastError
}

func TestLocalSkinsInstallErrorsAreLocalizedAndRetryable(t *testing.T) {
	cases := []struct {
		name    string
		err     error
		key     string
		rawText string
	}{
		{"cs2 running", core.ErrLocalSkinCS2Running, "skins.errorCs2Running", ""},
		{"checksum", core.ErrLocalSkinPluginChecksum, "skins.errorChecksum", ""},
		{"blocked", core.ErrLocalSkinPluginBlocked, "skins.errorBlocked", ""},
		{"locked", core.ErrComponentLocked, "skins.errorLocked", ""},
		{"generic", errors.New("secret /internal/path"), "skins.errorInstallFailed", "secret /internal/path"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a, tt, _, calls, lastError := localSkinsPluginTestFixture(t, "bots")
			*lastError = tc.err
			q := queueUpdates(a)
			if err := tt.Click(a.T("skins.featureEnable")); err != nil {
				t.Fatalf("enable feature: %v", err)
			}
			drainFlow(t, a, q, "local skin install error UI", func() bool {
				return *calls == 1 && !a.localSkinsInstalling.Peek() && a.localSkinsInstallFailed.Peek() && q.pending() == 0
			})
			if !a.localSkinsEnable.Peek() {
				t.Fatal("preference was cleared after failed install")
			}
			want := a.T(tc.key)
			if a.localSkinsError.Peek() != want {
				t.Fatalf("error = %q, want %q", a.localSkinsError.Peek(), want)
			}
			openLocalSkins(t, a, tt)
			tt.Frame()
			if !tt.HasText(want) {
				t.Fatalf("localized error %q missing: %v", want, tt.Texts())
			}
			if !tt.HasText(a.T("skins.retryInstall")) {
				t.Fatalf("retry install control missing: %v", tt.Texts())
			}
			if tc.rawText != "" && tt.HasText(tc.rawText) {
				t.Fatalf("raw error leaked to UI: %v", tt.Texts())
			}
		})
	}
}

func TestLocalSkinsInstallRetryReconcilesPlugin(t *testing.T) {
	a, tt, _, calls, lastError := localSkinsPluginTestFixture(t, "bots")
	*lastError = errors.New("transient install failure")
	q := queueUpdates(a)
	if err := tt.Click(a.T("skins.featureEnable")); err != nil {
		t.Fatalf("enable feature: %v", err)
	}
	drainFlow(t, a, q, "failed install", func() bool {
		return *calls == 1 && !a.localSkinsInstalling.Peek() && a.localSkinsInstallFailed.Peek() && q.pending() == 0
	})
	tt.Frame()
	*lastError = nil
	if err := tt.Click(a.T("skins.retryInstall")); err != nil {
		t.Fatalf("retry install: %v", err)
	}
	drainFlow(t, a, q, "retried install", func() bool {
		return *calls == 2 && !a.localSkinsInstalling.Peek() && a.localSkins.Peek().Plugin.Enabled && !a.localSkinsInstallFailed.Peek() && q.pending() == 0
	})
	tt.Frame()
	if !a.localSkinsEnable.Peek() {
		t.Fatal("preference not retained after install retry")
	}
	if a.localSkinsError.Peek() != "" {
		t.Fatalf("error survived retry: %q", a.localSkinsError.Peek())
	}
	if tt.HasText(a.T("skins.retryInstall")) {
		t.Fatalf("retry control stayed after success: %v", tt.Texts())
	}
	if !tt.HasText(a.T("skins.statusEnabled")) {
		t.Fatalf("enabled status missing after retry: %v", tt.Texts())
	}
}

func TestLocalSkinsBrokenUnlinkFailureReportsLocalizedError(t *testing.T) {
	a, tt, svc, _, _ := localSkinsPluginTestFixture(t, "bots")
	a.localSkinsFeature.Set(true)
	svc.inspectLocalSkinsFn = func(string, string) core.LocalSkinsInspection {
		return core.LocalSkinsInspection{
			Plugin: core.LocalSkinPluginStatus{
				Component:       core.LocalSkinPluginComponentID,
				State:           core.LocalSkinPluginStateBroken,
				Installed:       true,
				Enabled:         true,
				LinksPresent:    true,
				DefaultDisabled: true,
			},
			Payload: core.LocalSkinPluginPayloadStatus{Version: core.LocalSkinPluginVersion, ChecksumStatus: core.LocalSkinPluginChecksumVerified},
			Compatibility: core.LocalSkinCompatibilityStatus{
				Compatible:   true,
				Dependencies: core.LocalSkinDependencyStatus{UpstreamPatchInstalled: true, RuntimeInstalled: true},
			},
		}
	}
	svc.unlinkLocalSkinPluginFn = func(string, string) error { return core.ErrLocalSkinLinkFailed }
	a.reconcileLocalSkinsState()
	tt.Frame()
	if !a.localSkinsInstallFailed.Peek() || a.localSkinsError.Peek() != a.T("skins.linkFailed") {
		t.Fatalf("broken unlink error not reported: failed=%v error=%q", a.localSkinsInstallFailed.Peek(), a.localSkinsError.Peek())
	}
}

func TestLocalSkinsPartialLinksUnlinkedWhenBotLoadOff(t *testing.T) {
	a, tt, svc, _, _ := localSkinsPluginTestFixture(t, "online")
	a.localSkinsFeature.Set(true)
	svc.inspectLocalSkinsFn = func(string, string) core.LocalSkinsInspection {
		return core.LocalSkinsInspection{
			Plugin: core.LocalSkinPluginStatus{
				Component:       core.LocalSkinPluginComponentID,
				State:           core.LocalSkinPluginStateStored,
				Installed:       true,
				Enabled:         false,
				LinksPresent:    true,
				DefaultDisabled: true,
			},
			Payload: core.LocalSkinPluginPayloadStatus{Version: core.LocalSkinPluginVersion, ChecksumStatus: core.LocalSkinPluginChecksumVerified},
			Compatibility: core.LocalSkinCompatibilityStatus{
				Compatible:   true,
				Dependencies: core.LocalSkinDependencyStatus{UpstreamPatchInstalled: true, RuntimeInstalled: true},
			},
		}
	}
	unlinked := 0
	svc.unlinkLocalSkinPluginFn = func(string, string) error {
		unlinked++
		return nil
	}
	a.reconcileLocalSkinsState()
	tt.Frame()
	if unlinked != 1 {
		t.Fatalf("partial link unlink calls = %d, want 1", unlinked)
	}
}

func TestLocalSkinsLinkConflictMessageIsDistinctFromGenericFailure(t *testing.T) {
	a := newApp(filepath.Join(t.TempDir(), "config.json"), core.DefaultConfig())
	if got := a.localSkinsInstallErrorText(core.ErrLocalSkinLinkConflict); got != a.T("skins.linkConflict") {
		t.Fatalf("conflict message = %q", got)
	}
	if got := a.localSkinsInstallErrorText(core.ErrLocalSkinLinkFailed); got != a.T("skins.linkFailed") {
		t.Fatalf("generic link message = %q", got)
	}
}

func TestLocalSkinsUpdatePluginButtonRepairsOutdatedPlugin(t *testing.T) {
	a, tt, svc, calls, _ := localSkinsPluginTestFixture(t, "bots")
	a.localSkinsFeature.Set(true)
	svc.inspectLocalSkinsFn = func(string, string) core.LocalSkinsInspection {
		state := core.LocalSkinPluginStateOutdated
		enabled := false
		if *calls > 0 {
			state = core.LocalSkinPluginStateEnabled
			enabled = true
		}
		return core.LocalSkinsInspection{
			Plugin: core.LocalSkinPluginStatus{
				Component:       core.LocalSkinPluginComponentID,
				State:           state,
				Installed:       true,
				Enabled:         enabled,
				DefaultDisabled: true,
			},
			Payload: core.LocalSkinPluginPayloadStatus{Version: core.LocalSkinPluginVersion, ChecksumStatus: core.LocalSkinPluginChecksumVerified},
			Compatibility: core.LocalSkinCompatibilityStatus{
				Compatible:   true,
				Dependencies: core.LocalSkinDependencyStatus{UpstreamPatchInstalled: true, RuntimeInstalled: true},
			},
		}
	}
	a.refreshLocalSkins(false)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, a.T("skins.updatePlugin")); !ok {
		t.Fatalf("update button missing: %v", tt.Texts())
	}
	q := queueUpdates(a)
	if err := tt.Click(a.T("skins.updatePlugin")); err != nil {
		t.Fatalf("click update plugin: %v", err)
	}
	drainLocalSkinsFeatureUI(t, a, q, "update outdated plugin", func() bool {
		return *calls == 1 && !a.localSkinsInstalling.Peek() && q.pending() == 0
	})
}

func TestLocalSkinsBrokenStatusShowsUpdateRepairButton(t *testing.T) {
	a, tt, svc, _, _ := localSkinsPluginTestFixture(t, "bots")
	a.localSkinsFeature.Set(true)
	svc.inspectLocalSkinsFn = func(string, string) core.LocalSkinsInspection {
		return core.LocalSkinsInspection{
			Plugin: core.LocalSkinPluginStatus{
				Component:       core.LocalSkinPluginComponentID,
				State:           core.LocalSkinPluginStateBroken,
				Installed:       true,
				DefaultDisabled: true,
			},
			Payload: core.LocalSkinPluginPayloadStatus{Version: core.LocalSkinPluginVersion, ChecksumStatus: core.LocalSkinPluginChecksumVerified},
			Compatibility: core.LocalSkinCompatibilityStatus{
				Compatible:   true,
				Dependencies: core.LocalSkinDependencyStatus{UpstreamPatchInstalled: true, RuntimeInstalled: true},
			},
		}
	}
	a.refreshLocalSkins(false)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, a.T("skins.updatePlugin")); !ok {
		t.Fatalf("broken update repair button missing: %v", tt.Texts())
	}
}

func TestLocalSkinsLegacyLayoutPromptAndDisabledStatus(t *testing.T) {
	a, tt, svc, _, _ := localSkinsPluginTestFixture(t, "bots")
	svc.inspectLocalSkinsFn = func(string, string) core.LocalSkinsInspection {
		return core.LocalSkinsInspection{
			Plugin: core.LocalSkinPluginStatus{
				Component:          core.LocalSkinPluginComponentID,
				State:              core.LocalSkinPluginStateDisabled,
				Installed:          true,
				DefaultDisabled:    true,
				LegacyAddonsLayout: true,
			},
			Payload: core.LocalSkinPluginPayloadStatus{Version: core.LocalSkinPluginVersion, ChecksumStatus: core.LocalSkinPluginChecksumVerified},
			Compatibility: core.LocalSkinCompatibilityStatus{
				Compatible:   true,
				Dependencies: core.LocalSkinDependencyStatus{UpstreamPatchInstalled: true, RuntimeInstalled: true},
			},
		}
	}
	a.refreshLocalSkins(false)
	tt.Frame()
	if !tt.HasText(a.T("skins.legacyLayoutTitle")) {
		t.Fatalf("legacy layout prompt missing: %v", tt.Texts())
	}
	if !tt.HasText(a.T("skins.statusDisabled")) {
		t.Fatalf("legacy disabled status missing: %v", tt.Texts())
	}
}

func TestLocalSkinsPageShowsVACAndThirdPartyNotice(t *testing.T) {
	a, tt, _, _, _ := localSkinsPluginTestFixture(t, "bots")
	if !tt.HasText(a.T("skins.vacNotice")) {
		t.Fatalf("VAC notice missing: %v", tt.Texts())
	}
}

func TestLocalSkinsBrokenStatusShowsLocalizedActionableDetail(t *testing.T) {
	a, tt, svc, _, _ := localSkinsPluginTestFixture(t, "bots")
	svc.inspectLocalSkinsFn = func(string, string) core.LocalSkinsInspection {
		return core.LocalSkinsInspection{
			Plugin: core.LocalSkinPluginStatus{
				Component:       core.LocalSkinPluginComponentID,
				State:           core.LocalSkinPluginStateBroken,
				Installed:       true,
				DefaultDisabled: true,
				BrokenPaths:     []string{"addons/counterstrikesharp/gamedata/inventory-simulator.json (modified)"},
			},
			Payload: core.LocalSkinPluginPayloadStatus{Version: core.LocalSkinPluginVersion, ChecksumStatus: core.LocalSkinPluginChecksumVerified},
			Compatibility: core.LocalSkinCompatibilityStatus{
				Compatible:   true,
				Dependencies: core.LocalSkinDependencyStatus{UpstreamPatchInstalled: true, RuntimeInstalled: true},
			},
		}
	}
	a.refreshLocalSkins(false)
	tt.Frame()
	want := a.Tf("skins.pluginBrokenDetail", map[string]string{"paths": "addons/counterstrikesharp/gamedata/inventory-simulator.json (modified)"})
	if !tt.HasText(want) {
		t.Fatalf("localized broken detail missing: %v", tt.Texts())
	}
}

func TestLocalSkinsOutdatedStatusShowsLocalizedDetailAndRepairsOnUpdatePlugin(t *testing.T) {
	a, tt, svc, calls, _ := localSkinsPluginTestFixture(t, "bots")
	a.localSkinsFeature.Set(true)
	a.saveConfig()
	repaired := false
	svc.inspectLocalSkinsFn = func(csgo, stateDir string) core.LocalSkinsInspection {
		state := core.LocalSkinPluginStateOutdated
		detail := "Installed Local skin plugin 3.8.3 is outdated (bundled 3.8.4). Enable or repair the Local skin plugin to update."
		if repaired {
			state = core.LocalSkinPluginStateEnabled
			detail = ""
		}
		return core.LocalSkinsInspection{
			Plugin: core.LocalSkinPluginStatus{
				Component:       core.LocalSkinPluginComponentID,
				State:           state,
				Installed:       true,
				Enabled:         repaired,
				DefaultDisabled: true,
				Detail:          detail,
			},
			Payload: core.LocalSkinPluginPayloadStatus{Version: core.LocalSkinPluginVersion, ChecksumStatus: core.LocalSkinPluginChecksumVerified},
			Compatibility: core.LocalSkinCompatibilityStatus{
				Compatible: true,
				Dependencies: core.LocalSkinDependencyStatus{
					UpstreamPatchInstalled: true,
					RuntimeInstalled:       true,
				},
			},
			SteamIDs: core.SteamIDDetection{Accounts: []core.SteamAccount{{SteamID64: "76561198000000001", MostRecent: true}}},
		}
	}
	origEnable := svc.enableLocalSkinPluginFn
	svc.enableLocalSkinPluginFn = func(ctx context.Context, request core.LocalSkinPluginEnableRequest, progress func(int64, int64)) (core.LocalSkinPluginInstallResult, error) {
		repaired = true
		return origEnable(ctx, request, progress)
	}
	a.refreshLocalSkins(false)
	tt.Frame()
	if !tt.HasText(a.T("skins.statusOutdated")) || !tt.HasText(a.T("skins.pluginOutdatedDetail")) {
		t.Fatalf("outdated text missing: %v", tt.Texts())
	}
	if tt.HasText("Installed Local skin plugin 3.8.3 is outdated") {
		t.Fatalf("unlocalized outdated detail shown: %v", tt.Texts())
	}
	if tt.HasText(a.T("skins.installNow")) || tt.HasText(a.T("skins.uninstall")) {
		t.Fatalf("legacy manual install controls present: %v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleCheckBox, "Enable local skins in Bot mode"); ok {
		t.Fatalf("local skins page still exposes bot load preference: %v", tt.Texts())
	}
	q := queueUpdates(a)
	if err := tt.Click(a.T("skins.updatePlugin")); err != nil {
		t.Fatalf("update outdated plugin: %v", err)
	}
	drainFlow(t, a, q, "outdated plugin repair", func() bool {
		return *calls == 1 && !a.localSkinsInstalling.Peek() && repaired && q.pending() == 0
	})
	tt.Frame()
	if tt.HasText(a.T("skins.pluginOutdatedDetail")) {
		t.Fatalf("outdated detail survived repair: %v", tt.Texts())
	}
	if a.localSkinsEnable.Peek() {
		t.Fatal("update plugin changed bot load preference")
	}
}
