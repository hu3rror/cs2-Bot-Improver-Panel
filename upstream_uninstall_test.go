package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

const testUIBotsGameInfo = "search\n{\n\tGame\tcsgo/overrides/botprofile.vpk\n\n\tGame\tcsgo/addons/metamod\n\n\tGame\tcsgo\n}\n"

func openPatchCheckDialog(t *testing.T, tt *ui.Tester) {
	t.Helper()
	for _, info := range tt.AccessAll() {
		if info.Role == ui.RoleButton && strings.Contains(info.Name, "check details") {
			if err := tt.Click(info.Name); err != nil {
				t.Fatalf("open patch check: %v", err)
			}
			tt.Frame()
			return
		}
	}
	t.Fatalf("patch check button missing: %v", tt.AccessAll())
}

func TestUpstreamUninstallPatchCheckButtonAndGates(t *testing.T) {
	csgo := writeUpstreamTestCS2Tree(t, "27459479")
	gameinfoPath := filepath.Join(csgo, "gameinfo.gi")
	if err := os.WriteFile(gameinfoPath, []byte(testUIBotsGameInfo), 0o644); err != nil {
		t.Fatal(err)
	}
	inspection := core.UpstreamPatchUninstallInspection{
		ManifestOwned: true,
		Tag:           "v1.4.10",
		Online:        false,
	}
	svc := &fakeUpstreamService{}
	svc.inspectUninstallFn = func(string, string) core.UpstreamPatchUninstallInspection { return inspection }
	a, tt := upstreamTestApp(t, &fakeUpdateService{}, svc, csgo)
	a.upstreamUninstallCheck.Set(inspection)
	openPatchCheckDialog(t, tt)
	uninstallLabel := a.T("upstream.uninstall")
	if _, ok := tt.AccessByRole(ui.RoleButton, uninstallLabel); !ok {
		t.Fatalf("uninstall button missing: %v", tt.AccessAll())
	}
	modeBefore := a.cfg.Mode
	modeIdxBefore := a.modeIdx.Get()
	if err := tt.Click(uninstallLabel); err != nil {
		t.Fatalf("click uninstall: %v", err)
	}
	tt.Frame()
	if !tt.HasText(a.T("upstream.uninstallRequiresOnline")) {
		t.Fatalf("online gate message missing: %v", tt.Texts())
	}
	if !tt.HasText(a.T("upstream.uninstallManualSwitch")) {
		t.Fatalf("manual switch prompt missing: %v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, a.T("upstream.uninstallAction")); ok {
		t.Fatalf("confirm shown while not Online: %v", tt.AccessAll())
	}
	if svc.uninstallCalls.Load() != 0 {
		t.Fatalf("uninstall called while not Online: %d", svc.uninstallCalls.Load())
	}
	if a.cfg.Mode != modeBefore || a.modeIdx.Get() != modeIdxBefore {
		t.Fatalf("mode changed automatically: cfg %q->%q idx %d->%d", modeBefore, a.cfg.Mode, modeIdxBefore, a.modeIdx.Get())
	}
	if got, err := os.ReadFile(gameinfoPath); err != nil || string(got) != testUIBotsGameInfo {
		t.Fatalf("gameinfo changed: %q err=%v", got, err)
	}
	if err := tt.Click(a.T("common.dismiss")); err != nil {
		t.Fatalf("dismiss gate dialog: %v", err)
	}
	tt.Frame()

	inspection = core.UpstreamPatchUninstallInspection{ManifestOwned: true, Tag: "v1.4.10", Online: true, CS2Running: true}
	a.upstreamUninstallCheck.Set(inspection)
	openPatchCheckDialog(t, tt)
	if err := tt.Click(uninstallLabel); err != nil {
		t.Fatalf("click uninstall running: %v", err)
	}
	tt.Frame()
	if !tt.HasText(a.T("upstream.uninstallCs2Running")) {
		t.Fatalf("CS2 running gate missing: %v", tt.Texts())
	}
	if svc.uninstallCalls.Load() != 0 {
		t.Fatal("uninstall called while CS2 running")
	}
	if err := tt.Click(a.T("common.dismiss")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	inspection = core.UpstreamPatchUninstallInspection{
		ManifestOwned: true,
		Tag:           "v1.4.10",
		Online:        true,
		Dependents:    []string{"local-skin-plugin"},
	}
	a.upstreamUninstallCheck.Set(inspection)
	openPatchCheckDialog(t, tt)
	if err := tt.Click(uninstallLabel); err != nil {
		t.Fatalf("click uninstall dependent: %v", err)
	}
	tt.Frame()
	wantBlocked := a.Tf("upstream.uninstallBlockedDependents", map[string]string{"components": "local-skin-plugin"})
	if !tt.HasText(wantBlocked) {
		t.Fatalf("dependent gate missing: %v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, a.T("upstream.uninstallAction")); ok {
		t.Fatalf("confirm shown with dependent: %v", tt.AccessAll())
	}
	if svc.uninstallCalls.Load() != 0 {
		t.Fatal("uninstall called with dependent")
	}
}

func TestUpstreamUninstallConfirmationShowsLocalSkinsResetNotice(t *testing.T) {
	csgo := writeUpstreamTestCS2Tree(t, "27459479")
	svc := &fakeUpstreamService{}
	svc.inspectUninstallFn = func(string, string) core.UpstreamPatchUninstallInspection {
		return core.UpstreamPatchUninstallInspection{
			ManifestOwned:     true,
			Tag:               "v1.4.10",
			Online:            true,
			Eligible:          true,
			LocalSkinsPresent: true,
		}
	}
	a, tt := upstreamTestApp(t, &fakeUpdateService{}, svc, csgo)
	openPatchCheckDialog(t, tt)
	if err := tt.Click(a.T("upstream.uninstall")); err != nil {
		t.Fatalf("click uninstall: %v", err)
	}
	tt.Frame()
	if !tt.HasText(a.T("upstream.uninstallResetsLocalSkins")) {
		t.Fatalf("local skins reset notice missing: %v", tt.Texts())
	}
}

func TestUpstreamUninstallHiddenWithoutManifestOwnership(t *testing.T) {
	csgo := writeUpstreamTestCS2Tree(t, "27459479")
	svc := &fakeUpstreamService{}
	svc.inspectUninstallFn = func(string, string) core.UpstreamPatchUninstallInspection {
		return core.UpstreamPatchUninstallInspection{}
	}
	a, tt := upstreamTestApp(t, &fakeUpdateService{}, svc, csgo)
	openPatchCheckDialog(t, tt)
	if _, ok := tt.AccessByRole(ui.RoleButton, a.T("upstream.uninstall")); ok {
		t.Fatalf("uninstall button shown without manifest: %v", tt.AccessAll())
	}
}

func TestUpstreamUninstallConfirmationProgressAndResult(t *testing.T) {
	csgo := writeUpstreamTestCS2Tree(t, "27459479")
	started := make(chan struct{})
	release := make(chan struct{})
	svc := &fakeUpstreamService{}
	svc.inspectUninstallFn = func(string, string) core.UpstreamPatchUninstallInspection {
		return core.UpstreamPatchUninstallInspection{ManifestOwned: true, Tag: "v1.4.10", Online: true, Eligible: true}
	}
	svc.uninstallFn = func(_ context.Context, request core.UpstreamPatchUninstallRequest, progress func(int64, int64)) (core.UpstreamPatchUninstallResult, error) {
		progress(1, 3)
		close(started)
		<-release
		progress(3, 3)
		return core.UpstreamPatchUninstallResult{
			Tag:            "v1.4.10",
			Removed:        []string{"addons/BotController.dll"},
			Restored:       []string{"cfg/bot_buy.cfg"},
			BackedUp:       []string{"cfg/my_bot_rush_config.cfg"},
			SkippedUnowned: []string{"cfg/autoexec.cfg"},
			BackupArchive:  "/tmp/uninstall-file-backup.zip",
		}, nil
	}
	a, tt := upstreamTestApp(t, &fakeUpdateService{}, svc, csgo)
	q := queueUpdates(a)
	openPatchCheckDialog(t, tt)
	if err := tt.Click(a.T("upstream.uninstall")); err != nil {
		t.Fatalf("click uninstall: %v", err)
	}
	tt.Frame()
	if !tt.HasText(a.Tf("upstream.uninstallConfirm", map[string]string{"tag": "v1.4.10"})) {
		t.Fatalf("confirmation title missing: %v", tt.Texts())
	}
	if !tt.HasText(a.T("upstream.uninstallRequirement")) {
		t.Fatalf("confirmation requirement missing: %v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, a.T("upstream.uninstallAction")); !ok {
		t.Fatalf("confirm button missing: %v", tt.AccessAll())
	}
	if svc.uninstallCalls.Load() != 0 {
		t.Fatal("uninstall started before confirmation")
	}
	if err := tt.Click(a.T("upstream.uninstallAction")); err != nil {
		t.Fatalf("click confirm: %v", err)
	}
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("uninstall did not start")
	}
	waitFor(t, "uninstall progress UI", func() bool { return q.pending() > 0 })
	q.drain()
	tt.Frame()
	if !tt.HasText(a.T("upstream.uninstallProgress")) {
		t.Fatalf("progress text missing: %v", tt.Texts())
	}
	close(release)
	waitFor(t, "uninstall completion UI", func() bool { return q.pending() > 0 })
	q.drain()
	tt.Frame()
	if !tt.HasText(a.Tf("upstream.uninstallSuccess", map[string]string{"tag": "v1.4.10"})) {
		t.Fatalf("success text missing: %v", tt.Texts())
	}
	for _, text := range []string{
		a.T("upstream.uninstallResultRemoved"),
		a.T("upstream.uninstallResultRestored"),
		a.T("upstream.uninstallResultBackedUp"),
		a.T("upstream.uninstallResultSkipped"),
		"addons/BotController.dll",
		"cfg/bot_buy.cfg",
		"cfg/my_bot_rush_config.cfg",
		"cfg/autoexec.cfg",
		a.Tf("upstream.uninstallBackupArchive", map[string]string{"path": "/tmp/uninstall-file-backup.zip"}),
	} {
		if !tt.HasText(text) {
			t.Fatalf("result text %q missing: %v", text, tt.Texts())
		}
	}
	if svc.uninstallCalls.Load() != 1 {
		t.Fatalf("uninstall calls = %d", svc.uninstallCalls.Load())
	}
	if svc.uninstallRequest.CSGO != csgo || svc.uninstallRequest.StateDir != a.stateDir() {
		t.Fatalf("uninstall request = %+v", svc.uninstallRequest)
	}
}

func TestUpstreamUninstallIncompleteAndRuntimeFailureUI(t *testing.T) {
	csgo := writeUpstreamTestCS2Tree(t, "27459479")
	svc := &fakeUpstreamService{}
	svc.inspectUninstallFn = func(string, string) core.UpstreamPatchUninstallInspection {
		return core.UpstreamPatchUninstallInspection{ManifestOwned: true, Tag: "v1.4.10", Online: true, Eligible: true}
	}
	svc.uninstallFn = func(context.Context, core.UpstreamPatchUninstallRequest, func(int64, int64)) (core.UpstreamPatchUninstallResult, error) {
		res := core.UpstreamPatchUninstallResult{
			Tag:        "v1.4.10",
			Residuals:  []string{"addons/BotController/keep-me.txt"},
			Incomplete: true,
		}
		return res, fmt.Errorf("%w: addons/BotController/keep-me.txt", core.ErrUninstallIncomplete)
	}
	a, tt := upstreamTestApp(t, &fakeUpdateService{}, svc, csgo)
	q := queueUpdates(a)
	openPatchCheckDialog(t, tt)
	if err := tt.Click(a.T("upstream.uninstall")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click(a.T("upstream.uninstallAction")); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "incomplete UI update", func() bool { return q.pending() > 0 })
	q.drain()
	tt.Frame()
	wantIncomplete := a.Tf("upstream.uninstallIncomplete", map[string]string{"paths": "addons/BotController/keep-me.txt"})
	if !tt.HasText(wantIncomplete) {
		t.Fatalf("incomplete message missing: %v", tt.Texts())
	}
	if !tt.HasText(a.T("upstream.uninstallResultResiduals")) || !tt.HasText("addons/BotController/keep-me.txt") {
		t.Fatalf("residual report missing: %v", tt.Texts())
	}
	if err := tt.Click(a.T("common.ok")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	svc.uninstallFn = func(context.Context, core.UpstreamPatchUninstallRequest, func(int64, int64)) (core.UpstreamPatchUninstallResult, error) {
		return core.UpstreamPatchUninstallResult{}, errors.New("injected failure")
	}
	openPatchCheckDialog(t, tt)
	if err := tt.Click(a.T("upstream.uninstall")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click(a.T("upstream.uninstallAction")); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "failure UI update", func() bool { return q.pending() > 0 })
	q.drain()
	tt.Frame()
	if !tt.HasText(a.T("upstream.uninstallFailed")) {
		t.Fatalf("localized failure missing: %v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, a.T("upstream.uninstallRetry")); !ok {
		t.Fatalf("retry action missing: %v", tt.AccessAll())
	}
	if svc.uninstallCalls.Load() != 2 {
		t.Fatalf("uninstall calls = %d", svc.uninstallCalls.Load())
	}
}

func TestUpstreamUninstallErrorTextMapsKnownErrors(t *testing.T) {
	a := newApp(filepath.Join(t.TempDir(), "config.json"), core.DefaultConfig())
	if got := a.uninstallErrorText(core.ErrUninstallCS2Running); got != a.T("upstream.uninstallCs2Running") {
		t.Fatalf("cs2 error = %q", got)
	}
	if got := a.uninstallErrorText(core.ErrUninstallRequiresOnline); !strings.Contains(got, a.T("upstream.uninstallManualSwitch")) {
		t.Fatalf("online error = %q", got)
	}
	if got := a.uninstallErrorText(fmt.Errorf("%w: local-skin-plugin", core.ErrComponentHasDependents)); !strings.Contains(got, "local-skin-plugin") {
		t.Fatalf("dependent error = %q", got)
	}
}

func TestManifestOwnedUninstallCopyMatchesOwnedStateWithoutCatalogMatch(t *testing.T) {
	csgo := writeUpstreamTestCS2Tree(t, "27459479")
	svc := &fakeUpstreamService{}
	svc.inspectUninstallFn = func(string, string) core.UpstreamPatchUninstallInspection {
		return core.UpstreamPatchUninstallInspection{ManifestOwned: true, Tag: "v1.4.10", Online: false}
	}
	a, tt := upstreamTestApp(t, &fakeUpdateService{}, svc, csgo)
	showSettingsPage(t, a, tt)
	if !tt.HasText(a.Tf("upstream.installed", map[string]string{"tag": "v1.4.10"})) {
		t.Fatalf("manifest-owned installed label missing: %v", tt.Texts())
	}
	if tt.HasText(a.T("upstream.unknownInstalled")) || tt.HasText(a.T("upstream.noVerified")) {
		t.Fatalf("catalog-mismatch copy shown for manifest-owned state: %v", tt.Texts())
	}
	openPatchCheckDialog(t, tt)
	if _, ok := tt.AccessByRole(ui.RoleButton, a.T("upstream.uninstall")); !ok {
		t.Fatalf("uninstall button missing: %v", tt.AccessAll())
	}
}
