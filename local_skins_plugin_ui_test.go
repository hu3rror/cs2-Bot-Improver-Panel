package main

import (
	"context"
	"errors"
	"fmt"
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

func TestLocalSkinsEnableOnlineShowsPlanAAndLeavesCheckboxOff(t *testing.T) {
	a, tt, _, calls, _ := localSkinsPluginTestFixture(t, "online")
	if err := tt.Click(a.T("skins.enable")); err != nil {
		t.Fatalf("click enable: %v", err)
	}
	tt.Frame()
	if a.localSkinsPlanAOpen.Peek() != true {
		t.Fatal("Plan A dialog did not open")
	}
	if !tt.HasText(a.T("skins.planATitle")) || !tt.HasText(a.T("skins.planABody")) {
		t.Fatalf("Plan A text missing: %v", tt.Texts())
	}
	if a.localSkinsEnable.Peek() {
		t.Fatal("checkbox stayed on in Online mode")
	}
	if a.mode.Peek().Current != "online" {
		t.Fatalf("mode changed to %q", a.mode.Peek().Current)
	}
	if *calls != 0 {
		t.Fatalf("service called %d times", *calls)
	}
	if err := tt.Click(a.T("common.dismiss")); err != nil {
		t.Fatalf("dismiss: %v", err)
	}
	tt.Frame()
	if a.localSkinsPlanAOpen.Peek() {
		t.Fatal("Plan A dialog did not close")
	}
}

func TestLocalSkinsEnableBotCallsServiceAndRefreshes(t *testing.T) {
	a, tt, _, calls, _ := localSkinsPluginTestFixture(t, "bots")
	q := queueUpdates(a)
	if err := tt.Click(a.T("skins.enable")); err != nil {
		t.Fatalf("click enable: %v", err)
	}
	waitFor(t, "local skin install UI", func() bool { return q.pending() > 0 })
	q.drain()
	tt.Frame()
	if *calls != 1 || a.localSkinsInstalling.Peek() || !a.localSkins.Peek().Plugin.Enabled {
		t.Fatalf("calls=%d installing=%v plugin=%+v", *calls, a.localSkinsInstalling.Peek(), a.localSkins.Peek().Plugin)
	}
	if !a.localSkinsEnable.Peek() {
		t.Fatal("checkbox not enabled after install")
	}
	if a.localSkinsPlanAOpen.Peek() {
		t.Fatal("Plan A dialog opened in Bot mode")
	}
	if !tt.HasText(a.T("skins.installedNotice")) {
		t.Fatalf("notice missing: %v", tt.Texts())
	}
	if a.mode.Peek().Current != "bots" {
		t.Fatalf("mode changed to %q", a.mode.Peek().Current)
	}
}

func TestLocalSkinsEnableBotErrorsAreLocalizedAndCheckboxOff(t *testing.T) {
	cases := []struct {
		name string
		err  error
		key  string
	}{
		{"cs2 running", core.ErrLocalSkinCS2Running, "skins.errorCs2Running"},
		{"checksum", core.ErrLocalSkinPluginChecksum, "skins.errorChecksum"},
		{"blocked", core.ErrLocalSkinPluginBlocked, "skins.errorBlocked"},
		{"locked", core.ErrComponentLocked, "skins.errorLocked"},
		{"generic", errors.New("boom"), "skins.errorInstallFailed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a, tt, _, calls, lastError := localSkinsPluginTestFixture(t, "bots")
			q := queueUpdates(a)
			*lastError = tc.err
			if err := tt.Click(a.T("skins.enable")); err != nil {
				t.Fatalf("click enable: %v", err)
			}
			waitFor(t, "local skin install error UI", func() bool { return q.pending() > 0 })
			q.drain()
			tt.Frame()
			if *calls != 1 {
				t.Fatalf("calls = %d", *calls)
			}
			if a.localSkinsEnable.Peek() {
				t.Fatal("checkbox stayed enabled after error")
			}
			want := a.T(tc.key)
			if a.localSkinsError.Peek() != want {
				t.Fatalf("error = %q, want %q", a.localSkinsError.Peek(), want)
			}
			if !tt.HasText(want) {
				t.Fatalf("localized error %q missing: %v", want, tt.Texts())
			}
			if a.localSkinsInstalling.Peek() {
				t.Fatal("installing flag stuck")
			}
		})
	}
}

func setLocalSkinsInspectionState(svc *fakeUpstreamService, installed *bool, cs2Running bool) {
	orig := svc.inspectLocalSkinsFn
	svc.inspectLocalSkinsFn = func(csgo, stateDir string) core.LocalSkinsInspection {
		inspection := orig(csgo, stateDir)
		inspection.Plugin.Installed = *installed
		inspection.Plugin.Enabled = *installed
		if *installed {
			inspection.Plugin.State = core.LocalSkinPluginStateEnabled
		}
		inspection.CS2Running = cs2Running
		return inspection
	}
}

func TestLocalSkinsUninstallButtonVisibleOnlyWhenInstalled(t *testing.T) {
	a, tt, svc, _, _ := localSkinsPluginTestFixture(t, "bots")
	installed := false
	setLocalSkinsInspectionState(svc, &installed, false)
	a.refreshLocalSkins(false)
	tt.Frame()
	if tt.HasText(a.T("skins.uninstall")) {
		t.Fatalf("uninstall button shown before install: %v", tt.Texts())
	}
	installed = true
	a.refreshLocalSkins(false)
	tt.Frame()
	if !tt.HasText(a.T("skins.uninstall")) {
		t.Fatalf("uninstall button missing for installed plugin: %v", tt.Texts())
	}
}

func TestLocalSkinsUninstallBlockedWhileCS2Running(t *testing.T) {
	a, tt, svc, _, _ := localSkinsPluginTestFixture(t, "bots")
	installed := true
	setLocalSkinsInspectionState(svc, &installed, true)
	a.refreshLocalSkins(false)
	tt.Frame()
	uninstallCalls := 0
	svc.uninstallLocalSkinPluginFn = func(context.Context, core.LocalSkinPluginUninstallRequest, func(int64, int64)) (core.LocalSkinPluginUninstallResult, error) {
		uninstallCalls++
		return core.LocalSkinPluginUninstallResult{}, nil
	}
	if err := tt.Click(a.T("skins.uninstall")); err != nil {
		t.Fatalf("click uninstall: %v", err)
	}
	tt.Frame()
	if !a.localSkinsUninstallOpen.Peek() {
		t.Fatal("uninstall dialog did not open")
	}
	if !tt.HasText(a.T("skins.uninstallTitle")) || !tt.HasText(a.T("skins.uninstallCs2Running")) {
		t.Fatalf("CS2 running gate text missing: %v", tt.Texts())
	}
	if tt.HasText(a.T("skins.uninstallAction")) {
		t.Fatalf("uninstall action shown while CS2 is running: %v", tt.Texts())
	}
	if uninstallCalls != 0 {
		t.Fatalf("service called %d times while CS2 running", uninstallCalls)
	}
	if err := tt.Click(a.T("common.dismiss")); err != nil {
		t.Fatalf("dismiss: %v", err)
	}
	tt.Frame()
	if a.localSkinsUninstallOpen.Peek() {
		t.Fatal("uninstall dialog did not close")
	}
}

func TestLocalSkinsUninstallConfirmsReportsAndRefreshes(t *testing.T) {
	a, tt, svc, _, _ := localSkinsPluginTestFixture(t, "bots")
	installed := true
	setLocalSkinsInspectionState(svc, &installed, false)
	a.refreshLocalSkins(false)
	tt.Frame()
	q := queueUpdates(a)
	uninstallCalls := 0
	progressCalls := 0
	var request core.LocalSkinPluginUninstallRequest
	svc.uninstallLocalSkinPluginFn = func(ctx context.Context, got core.LocalSkinPluginUninstallRequest, progress func(int64, int64)) (core.LocalSkinPluginUninstallResult, error) {
		uninstallCalls++
		request = got
		if progress != nil {
			progressCalls++
			progress(50, 100)
		}
		installed = false
		return core.LocalSkinPluginUninstallResult{
			Tag:     core.LocalSkinPluginVersion,
			Removed: []string{"addons/counterstrikesharp/plugins/InventorySimulator/InventorySimulator.dll"},
		}, nil
	}
	if err := tt.Click(a.T("skins.uninstall")); err != nil {
		t.Fatalf("click uninstall: %v", err)
	}
	tt.Frame()
	if !tt.HasText(a.T("skins.uninstallConfirm")) || !tt.HasText(a.T("skins.uninstallRequirement")) {
		t.Fatalf("confirmation missing: %v", tt.Texts())
	}
	if err := tt.Click(a.T("skins.uninstallAction")); err != nil {
		t.Fatalf("click confirm uninstall: %v", err)
	}
	waitFor(t, "local skin uninstall UI", func() bool { return q.pending() >= 2 })
	q.drain()
	tt.Frame()
	if uninstallCalls != 1 || progressCalls != 1 {
		t.Fatalf("calls=%d progress=%d", uninstallCalls, progressCalls)
	}
	if request.CSGO != a.csgoPath() || request.StateDir != a.stateDir() {
		t.Fatalf("request = %+v", request)
	}
	if a.localSkinsUninstalling.Peek() || a.localSkinsUninstallOpen.Peek() != true {
		t.Fatalf("uninstalling=%v open=%v", a.localSkinsUninstalling.Peek(), a.localSkinsUninstallOpen.Peek())
	}
	if result := a.localSkinsUninstallResult.Peek(); result == nil || result.Incomplete {
		t.Fatalf("result = %+v", result)
	}
	if a.localSkins.Peek().Plugin.Installed {
		t.Fatal("plugin still installed after refresh")
	}
	if !tt.HasText(a.T("skins.uninstallSuccess")) || !tt.HasText(a.T("skins.uninstalledNotice")) {
		t.Fatalf("success result or notice missing: %v", tt.Texts())
	}
	if !tt.HasText("addons/counterstrikesharp/plugins/InventorySimulator/InventorySimulator.dll") {
		t.Fatalf("removed file missing from result: %v", tt.Texts())
	}
	if tt.HasText(a.T("skins.uninstallAction")) || tt.HasText(a.T("skins.uninstallRetry")) {
		t.Fatalf("action stayed after complete uninstall: %v", tt.Texts())
	}
	if err := tt.Click(a.T("common.ok")); err != nil {
		t.Fatalf("click ok: %v", err)
	}
	tt.Frame()
	if a.localSkinsUninstallOpen.Peek() || tt.HasText(a.T("skins.uninstall")) {
		t.Fatalf("dialog/button stayed after uninstall: open=%v texts=%v", a.localSkinsUninstallOpen.Peek(), tt.Texts())
	}
}

func TestLocalSkinsUninstallResidualFailureRetriesToConvergence(t *testing.T) {
	a, tt, svc, _, _ := localSkinsPluginTestFixture(t, "bots")
	installed := true
	setLocalSkinsInspectionState(svc, &installed, false)
	a.refreshLocalSkins(false)
	tt.Frame()
	q := queueUpdates(a)
	uninstallCalls := 0
	residual := "addons/counterstrikesharp/plugins/InventorySimulator/leftover.txt"
	svc.uninstallLocalSkinPluginFn = func(context.Context, core.LocalSkinPluginUninstallRequest, func(int64, int64)) (core.LocalSkinPluginUninstallResult, error) {
		uninstallCalls++
		if uninstallCalls == 1 {
			return core.LocalSkinPluginUninstallResult{
				Incomplete: true,
				Residuals:  []string{residual},
			}, fmt.Errorf("%w: %s", core.ErrLocalSkinUninstallIncomplete, residual)
		}
		installed = false
		return core.LocalSkinPluginUninstallResult{Removed: []string{residual}}, nil
	}
	if err := tt.Click(a.T("skins.uninstall")); err != nil {
		t.Fatalf("click uninstall: %v", err)
	}
	tt.Frame()
	if err := tt.Click(a.T("skins.uninstallAction")); err != nil {
		t.Fatalf("click confirm uninstall: %v", err)
	}
	waitFor(t, "local skin uninstall residual UI", func() bool { return q.pending() > 0 })
	q.drain()
	tt.Frame()
	if uninstallCalls != 1 {
		t.Fatalf("calls = %d", uninstallCalls)
	}
	wantIncomplete := a.Tf("skins.uninstallIncomplete", map[string]string{"paths": residual})
	if !tt.HasText(wantIncomplete) || !tt.HasText(residual) {
		t.Fatalf("residual failure missing: %v", tt.Texts())
	}
	if !a.localSkinsUninstallResult.Peek().Incomplete {
		t.Fatal("result not marked incomplete")
	}
	if !tt.HasText(a.T("skins.uninstallRetry")) || !tt.HasText(a.T("common.dismiss")) {
		t.Fatalf("retry controls missing: %v", tt.Texts())
	}
	if err := tt.Click(a.T("skins.uninstallRetry")); err != nil {
		t.Fatalf("click retry: %v", err)
	}
	waitFor(t, "local skin uninstall retry UI", func() bool { return q.pending() > 0 })
	q.drain()
	tt.Frame()
	if uninstallCalls != 2 {
		t.Fatalf("retry calls = %d", uninstallCalls)
	}
	if a.localSkinsUninstallResult.Peek().Incomplete {
		t.Fatalf("result stayed incomplete: %+v", a.localSkinsUninstallResult.Peek())
	}
	if !tt.HasText(a.T("skins.uninstallSuccess")) || !tt.HasText(a.T("skins.uninstalledNotice")) {
		t.Fatalf("retry did not report success: %v", tt.Texts())
	}
	if !tt.HasText(a.T("common.ok")) || tt.HasText(a.T("skins.uninstallRetry")) {
		t.Fatalf("retry controls stayed after success: %v", tt.Texts())
	}
}

func TestLocalSkinsUninstallFailureIsLocalizedAndRetryable(t *testing.T) {
	a, tt, svc, _, _ := localSkinsPluginTestFixture(t, "bots")
	installed := true
	setLocalSkinsInspectionState(svc, &installed, false)
	a.refreshLocalSkins(false)
	tt.Frame()
	q := queueUpdates(a)
	uninstallCalls := 0
	svc.uninstallLocalSkinPluginFn = func(context.Context, core.LocalSkinPluginUninstallRequest, func(int64, int64)) (core.LocalSkinPluginUninstallResult, error) {
		uninstallCalls++
		if uninstallCalls == 1 {
			return core.LocalSkinPluginUninstallResult{}, errors.New("secret /internal/path")
		}
		installed = false
		return core.LocalSkinPluginUninstallResult{Removed: []string{"addons/plugin.dll"}}, nil
	}
	if err := tt.Click(a.T("skins.uninstall")); err != nil {
		t.Fatalf("click uninstall: %v", err)
	}
	tt.Frame()
	if err := tt.Click(a.T("skins.uninstallAction")); err != nil {
		t.Fatalf("click confirm uninstall: %v", err)
	}
	waitFor(t, "local skin uninstall failure UI", func() bool { return q.pending() > 0 })
	q.drain()
	tt.Frame()
	if a.localSkinsUninstallError.Peek() != a.T("skins.uninstallFailed") {
		t.Fatalf("error = %q", a.localSkinsUninstallError.Peek())
	}
	if !tt.HasText(a.T("skins.uninstallFailed")) || !tt.HasText(a.T("skins.uninstallRetry")) {
		t.Fatalf("localized failure or retry missing: %v", tt.Texts())
	}
	if tt.HasText("secret /internal/path") {
		t.Fatalf("raw error leaked to UI: %v", tt.Texts())
	}
	if err := tt.Click(a.T("skins.uninstallRetry")); err != nil {
		t.Fatalf("click retry: %v", err)
	}
	waitFor(t, "local skin uninstall failure retry UI", func() bool { return q.pending() > 0 })
	q.drain()
	tt.Frame()
	if uninstallCalls != 2 || a.localSkinsUninstallResult.Peek() == nil {
		t.Fatalf("calls=%d result=%+v", uninstallCalls, a.localSkinsUninstallResult.Peek())
	}
	if !tt.HasText(a.T("skins.uninstallSuccess")) {
		t.Fatalf("success missing after retry: %v", tt.Texts())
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

func TestLocalSkinsOutdatedUsesLocalizedStatusDetailAndEnableAction(t *testing.T) {
	a, tt, svc, calls, _ := localSkinsPluginTestFixture(t, "bots")
	svc.inspectLocalSkinsFn = func(csgo, stateDir string) core.LocalSkinsInspection {
		return core.LocalSkinsInspection{
			Plugin: core.LocalSkinPluginStatus{
				Component:       core.LocalSkinPluginComponentID,
				State:           core.LocalSkinPluginStateOutdated,
				Installed:       true,
				Enabled:         false,
				DefaultDisabled: true,
				Detail:          "Installed Local skin plugin 3.8.3 is outdated (bundled 3.8.4). Enable or repair the Local skin plugin to update.",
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
	a.refreshLocalSkins(false)
	tt.Frame()
	if !tt.HasText(a.T("skins.statusOutdated")) || !tt.HasText(a.T("skins.pluginOutdatedDetail")) {
		t.Fatalf("outdated text missing: %v", tt.Texts())
	}
	if tt.HasText("Installed Local skin plugin 3.8.3 is outdated") {
		t.Fatalf("unlocalized outdated detail shown: %v", tt.Texts())
	}
	if a.localSkinsEnable.Peek() {
		t.Fatal("outdated checkbox should be off for enable/repair")
	}
	q := queueUpdates(a)
	if err := tt.Click(a.T("skins.enable")); err != nil {
		t.Fatalf("click enable: %v", err)
	}
	waitFor(t, "local skin outdated enable UI", func() bool { return q.pending() > 0 })
	q.drain()
	if *calls != 1 {
		t.Fatalf("service calls = %d", *calls)
	}
}
