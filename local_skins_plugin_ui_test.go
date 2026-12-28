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
