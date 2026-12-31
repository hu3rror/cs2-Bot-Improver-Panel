//go:build linux

package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

func newDeferredModeTester(a *App) (*ui.Tester, *ui.Context) {
	var ctx *ui.Context
	tt := ui.NewTester(func() {
		ctx = ui.Current()
		a.view()
	}, 980, 700)
	tt.Frame()
	return tt, ctx
}

func refreshDeferredModeInUI(tt *ui.Tester, ctx *ui.Context, a *App) {
	ctx.Post(func() { a.refresh(false) })
	tt.Frame()
}

func startDeferredModeCS2Process(t *testing.T) *exec.Cmd {
	t.Helper()
	if core.CS2Running() {
		t.Skip("a real CS2 process is running")
	}
	sleepPath, err := exec.LookPath("sleep")
	if err != nil {
		t.Skip("sleep executable not found")
	}
	sleepBytes, err := os.ReadFile(sleepPath)
	if err != nil {
		t.Fatal(err)
	}
	fakeCS2 := filepath.Join(t.TempDir(), "cs2")
	if err := os.WriteFile(fakeCS2, sleepBytes, 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(fakeCS2, "60")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})
	deadline := time.Now().Add(2 * time.Second)
	for !core.CS2Running() {
		if time.Now().After(deadline) {
			t.Fatal("fake cs2 process was not detected")
		}
		time.Sleep(10 * time.Millisecond)
	}
	return cmd
}

func stopDeferredModeCS2Process(t *testing.T, cmd *exec.Cmd) {
	t.Helper()
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait()
	deadline := time.Now().Add(2 * time.Second)
	for core.CS2Running() {
		if time.Now().After(deadline) {
			t.Fatal("fake cs2 process did not exit")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestDeferredModeTransitionUnlinksAfterCS2Exits(t *testing.T) {
	a, svc, csgo, gameinfo, localConfig := newModeTransitionApp(t, "bots")
	a.cfg.LocalSkinsFeatureEnabled = true
	a.cfg.LocalSkinsBotLoad = true
	a.localSkinsFeature.Set(true)
	a.localSkinsEnable.Set(true)
	enabled := true
	svc.inspectLocalSkinsFn = func(string, string) core.LocalSkinsInspection {
		state := core.LocalSkinPluginStateStored
		if enabled {
			state = core.LocalSkinPluginStateEnabled
		}
		return core.LocalSkinsInspection{Plugin: core.LocalSkinPluginStatus{Component: core.LocalSkinPluginComponentID, State: state, Installed: true, Enabled: enabled, DefaultDisabled: true}}
	}
	stateDir := a.stateDir()
	if _, err := core.SaveSkinStore(stateDir, core.EmptySkinStore()); err != nil {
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
		PayloadSHA256: strings.Repeat("b", 64),
	}
	if err := core.SaveComponentManifest(stateDir, upstreamManifest); err != nil {
		t.Fatal(err)
	}
	upstreamManifestPath := core.ComponentManifestPath(stateDir, core.UpstreamPatchComponentID)
	upstreamBefore, err := os.ReadFile(upstreamManifestPath)
	if err != nil {
		t.Fatal(err)
	}
	unlinkCalls := 0
	linkCalls := 0
	enableCalls := 0
	uninstallCalls := 0
	svc.linkLocalSkinPluginFn = func(string, string) error {
		linkCalls++
		enabled = true
		return nil
	}
	svc.unlinkLocalSkinPluginFn = func(gotCSGO, gotState string) error {
		unlinkCalls++
		if gotCSGO != csgo || gotState != stateDir {
			t.Fatalf("unlink request = %q %q", gotCSGO, gotState)
		}
		enabled = false
		return nil
	}
	svc.enableLocalSkinPluginFn = func(context.Context, core.LocalSkinPluginEnableRequest, func(int64, int64)) (core.LocalSkinPluginInstallResult, error) {
		enableCalls++
		return core.LocalSkinPluginInstallResult{}, nil
	}
	svc.uninstallLocalSkinPluginFn = func(context.Context, core.LocalSkinPluginUninstallRequest, func(int64, int64)) (core.LocalSkinPluginUninstallResult, error) {
		uninstallCalls++
		return core.LocalSkinPluginUninstallResult{}, nil
	}

	cmd := startDeferredModeCS2Process(t)
	tt, ctx := newDeferredModeTester(a)
	tt.Frame()
	if err := tt.Click("Online mode"); err != nil {
		t.Fatalf("click Online Mode: %v", err)
	}
	tt.Frame()
	if unlinkCalls != 0 {
		t.Fatalf("unlink called while CS2 running: %d", unlinkCalls)
	}
	if a.cfg.Mode != "bots" || a.modeIdx.Get() != 0 {
		t.Fatalf("pending switch applied early: cfg=%q idx=%d", a.cfg.Mode, a.modeIdx.Get())
	}
	gotInfo, err := os.ReadFile(gameinfo)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(gotInfo), "botprofile.vpk") {
		t.Fatalf("gameinfo changed before CS2 exit: %s", gotInfo)
	}
	gotLocal, err := os.ReadFile(localConfig)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(gotLocal), "-novid -insecure") {
		t.Fatalf("launch options changed before CS2 exit: %s", gotLocal)
	}
	saved, err := core.LoadConfig(a.cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Mode != "bots" || !saved.Pending.Mode || saved.Pending.ModeTarget != "online" {
		t.Fatalf("pending switch not persisted: %+v", saved)
	}

	stopDeferredModeCS2Process(t, cmd)
	refreshDeferredModeInUI(tt, ctx, a)
	tt.Frame()
	if unlinkCalls != 1 || enabled || enableCalls != 0 || uninstallCalls != 0 {
		t.Fatalf("after exit unlink=%d enabled=%v enable=%d uninstall=%d", unlinkCalls, enabled, enableCalls, uninstallCalls)
	}
	gotInfo, err = os.ReadFile(gameinfo)
	if err != nil {
		t.Fatal(err)
	}
	if string(gotInfo) != modeTransitionOnlineGameInfo {
		t.Fatalf("gameinfo not restored after CS2 exit: %q", gotInfo)
	}
	gotLocal, err = os.ReadFile(localConfig)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(gotLocal), "-insecure") || !strings.Contains(string(gotLocal), "-novid") {
		t.Fatalf("online launch options = %s", gotLocal)
	}
	saved, err = core.LoadConfig(a.cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Mode != "online" || saved.Insecure || saved.Pending.Mode || saved.Pending.ModeTarget != "" {
		t.Fatalf("deferred online config = %+v", saved)
	}
	if a.mode.Peek().Current != "online" || a.modeIdx.Get() != 0 {
		t.Fatalf("mode=%+v modeIdx=%d", a.mode.Peek(), a.modeIdx.Get())
	}
	if !a.localSkins.Peek().Plugin.Installed || a.localSkins.Peek().Plugin.Enabled {
		t.Fatalf("local skin plugin state installed=%v enabled=%v", a.localSkins.Peek().Plugin.Installed, a.localSkins.Peek().Plugin.Enabled)
	}
	storeAfter, err := os.ReadFile(core.SkinStorePath(stateDir))
	if err != nil || !bytes.Equal(storeAfter, storeBefore) {
		t.Fatalf("skin records changed: err=%v", err)
	}
	upstreamAfter, err := os.ReadFile(upstreamManifestPath)
	if err != nil || !bytes.Equal(upstreamAfter, upstreamBefore) {
		t.Fatalf("upstream patch changed: %q err=%v", upstreamAfter, err)
	}

	if err := tt.Click("Play against bots"); err != nil {
		t.Fatalf("click Bot Mode: %v", err)
	}
	tt.Frame()
	if linkCalls != 1 || !enabled || enableCalls != 0 || uninstallCalls != 0 {
		t.Fatalf("bot switch link=%d enabled=%v enable=%d uninstall=%d", linkCalls, enabled, enableCalls, uninstallCalls)
	}
	gotInfo, err = os.ReadFile(gameinfo)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(gotInfo), "botprofile.vpk") {
		t.Fatalf("gameinfo not switched to bots: %s", gotInfo)
	}
}

func TestDeferredModeTransitionReportsUnlinkFailureAfterCS2Exits(t *testing.T) {
	a, svc, _, gameinfo, localConfig := newModeTransitionApp(t, "bots")
	a.cfg.LocalSkinsFeatureEnabled = true
	a.cfg.LocalSkinsBotLoad = true
	a.localSkinsFeature.Set(true)
	a.localSkinsEnable.Set(true)
	unlinkCalls := 0
	svc.inspectLocalSkinsFn = func(string, string) core.LocalSkinsInspection {
		return core.LocalSkinsInspection{Plugin: core.LocalSkinPluginStatus{Component: core.LocalSkinPluginComponentID, State: core.LocalSkinPluginStateEnabled, Installed: true, Enabled: true, DefaultDisabled: true}}
	}
	svc.unlinkLocalSkinPluginFn = func(string, string) error {
		unlinkCalls++
		return core.ErrLocalSkinLinkFailed
	}

	cmd := startDeferredModeCS2Process(t)
	tt, ctx := newDeferredModeTester(a)
	tt.Frame()
	if err := tt.Click("Online mode"); err != nil {
		t.Fatalf("click Online Mode: %v", err)
	}
	tt.Frame()
	saved, err := core.LoadConfig(a.cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if !saved.Pending.Mode || saved.Pending.ModeTarget != "online" {
		t.Fatalf("pending switch not persisted: %+v", saved.Pending)
	}

	stopDeferredModeCS2Process(t, cmd)
	refreshDeferredModeInUI(tt, ctx, a)
	tt.Frame()
	if unlinkCalls != 1 {
		t.Fatalf("unlink calls = %d", unlinkCalls)
	}
	if a.mode.Peek().Current != "online" || a.modeIdx.Get() != 0 || a.cfg.Mode != "online" {
		t.Fatalf("mode after failed deferred unlink: mode=%+v idx=%d cfg=%q", a.mode.Peek(), a.modeIdx.Get(), a.cfg.Mode)
	}
	saved, err = core.LoadConfig(a.cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Mode != "online" || saved.Insecure || saved.Pending.Mode || saved.Pending.ModeTarget != "" {
		t.Fatalf("deferred transition persisted config = %+v", saved)
	}
	gotInfo, err := os.ReadFile(gameinfo)
	if err != nil {
		t.Fatal(err)
	}
	if string(gotInfo) != modeTransitionOnlineGameInfo {
		t.Fatalf("gameinfo after deferred unlink failure: %s", gotInfo)
	}
	gotLocal, err := os.ReadFile(localConfig)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(gotLocal), "-insecure") || !strings.Contains(string(gotLocal), "-novid") {
		t.Fatalf("launch options after deferred unlink failure: %s", gotLocal)
	}
	if a.localSkinsError.Peek() != a.T("skins.linkFailed") || a.notice.Peek() != a.T("skins.linkFailed") {
		t.Fatalf("localized failure missing: error=%q notice=%q", a.localSkinsError.Peek(), a.notice.Peek())
	}
}

func TestDeferredModeTransitionNoPendingSwitchLeavesModeUnchanged(t *testing.T) {
	a, svc, _, gameinfo, localConfig := newModeTransitionApp(t, "bots")
	a.cfg.LocalSkinsFeatureEnabled = true
	a.cfg.LocalSkinsBotLoad = true
	a.localSkinsFeature.Set(true)
	a.localSkinsEnable.Set(true)
	svc.inspectLocalSkinsFn = func(string, string) core.LocalSkinsInspection {
		return core.LocalSkinsInspection{Plugin: core.LocalSkinPluginStatus{Component: core.LocalSkinPluginComponentID, State: core.LocalSkinPluginStateEnabled, Installed: true, Enabled: true, DefaultDisabled: true}}
	}
	uninstallCalls := 0
	enableCalls := 0
	linkCalls := 0
	unlinkCalls := 0
	svc.uninstallLocalSkinPluginFn = func(context.Context, core.LocalSkinPluginUninstallRequest, func(int64, int64)) (core.LocalSkinPluginUninstallResult, error) {
		uninstallCalls++
		return core.LocalSkinPluginUninstallResult{}, errors.New("unexpected uninstall")
	}
	svc.enableLocalSkinPluginFn = func(context.Context, core.LocalSkinPluginEnableRequest, func(int64, int64)) (core.LocalSkinPluginInstallResult, error) {
		enableCalls++
		return core.LocalSkinPluginInstallResult{}, errors.New("unexpected enable")
	}
	svc.linkLocalSkinPluginFn = func(string, string) error {
		linkCalls++
		return errors.New("unexpected link")
	}
	svc.unlinkLocalSkinPluginFn = func(string, string) error {
		unlinkCalls++
		return errors.New("unexpected unlink")
	}

	cmd := startDeferredModeCS2Process(t)
	a.refresh(false)
	stopDeferredModeCS2Process(t, cmd)
	a.refresh(false)
	if uninstallCalls != 0 || enableCalls != 0 || linkCalls != 0 || unlinkCalls != 0 {
		t.Fatalf("unexpected component calls: uninstall=%d enable=%d link=%d unlink=%d", uninstallCalls, enableCalls, linkCalls, unlinkCalls)
	}
	if a.mode.Peek().Current != "bots" || a.modeIdx.Get() != 1 || a.cfg.Mode != "bots" {
		t.Fatalf("mode changed without pending switch: mode=%+v idx=%d cfg=%q", a.mode.Peek(), a.modeIdx.Get(), a.cfg.Mode)
	}
	saved, err := core.LoadConfig(a.cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Mode != "bots" || !saved.Insecure || saved.Pending.Mode || saved.Pending.ModeTarget != "" {
		t.Fatalf("config changed without pending switch: %+v", saved)
	}
	gotInfo, err := os.ReadFile(gameinfo)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(gotInfo), "botprofile.vpk") {
		t.Fatalf("gameinfo changed without pending switch: %s", gotInfo)
	}
	gotLocal, err := os.ReadFile(localConfig)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(gotLocal), "-novid -insecure") {
		t.Fatalf("launch options changed without pending switch: %s", gotLocal)
	}
}
