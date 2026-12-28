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

func TestDeferredModeTransitionUninstallsFirstAfterCS2Exits(t *testing.T) {
	a, svc, csgo, gameinfo, localConfig := newModeTransitionApp(t, "bots")
	installed := true
	setModeTransitionPluginState(svc, &installed)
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
			t.Fatalf("gameinfo changed before deferred uninstall: %s", gotInfo)
		}
		gotLocal, err := os.ReadFile(localConfig)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(gotLocal), "-novid -insecure") {
			t.Fatalf("launch options changed before deferred uninstall: %s", gotLocal)
		}
		if a.cfg.Mode != "bots" {
			t.Fatalf("config mode changed before deferred uninstall: %q", a.cfg.Mode)
		}
		installed = false
		return core.LocalSkinPluginUninstallResult{
			Tag:     core.LocalSkinPluginVersion,
			Removed: []string{"addons/counterstrikesharp/plugins/InventorySimulator/InventorySimulator.dll"},
		}, nil
	}

	cmd := startDeferredModeCS2Process(t)
	tt, ctx := newDeferredModeTester(a)
	tt.Frame()
	if err := tt.Click("Online play"); err != nil {
		t.Fatalf("click Online Mode: %v", err)
	}
	tt.Frame()
	if uninstallCalls != 0 {
		t.Fatalf("uninstall called while CS2 running: %d", uninstallCalls)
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
	if uninstallCalls != 1 {
		t.Fatalf("uninstall calls = %d", uninstallCalls)
	}
	if enableCalls != 0 {
		t.Fatalf("enable calls = %d", enableCalls)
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

func TestDeferredModeTransitionAbortsOnUninstallFailure(t *testing.T) {
	a, svc, _, gameinfo, localConfig := newModeTransitionApp(t, "bots")
	installed := true
	setModeTransitionPluginState(svc, &installed)
	uninstallCalls := 0
	svc.uninstallLocalSkinPluginFn = func(context.Context, core.LocalSkinPluginUninstallRequest, func(int64, int64)) (core.LocalSkinPluginUninstallResult, error) {
		uninstallCalls++
		return core.LocalSkinPluginUninstallResult{}, core.ErrLocalSkinUninstallCS2Running
	}

	cmd := startDeferredModeCS2Process(t)
	tt, ctx := newDeferredModeTester(a)
	tt.Frame()
	if err := tt.Click("Online play"); err != nil {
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
	if uninstallCalls != 1 {
		t.Fatalf("uninstall calls = %d", uninstallCalls)
	}
	if a.mode.Peek().Current != "bots" || a.modeIdx.Get() != 1 || a.cfg.Mode != "bots" {
		t.Fatalf("mode changed after failed deferred uninstall: mode=%+v idx=%d cfg=%q", a.mode.Peek(), a.modeIdx.Get(), a.cfg.Mode)
	}
	saved, err = core.LoadConfig(a.cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Mode != "bots" || !saved.Insecure || saved.Pending.Mode || saved.Pending.ModeTarget != "" {
		t.Fatalf("failed deferred transition persisted config = %+v", saved)
	}
	gotInfo, err := os.ReadFile(gameinfo)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(gotInfo), "botprofile.vpk") {
		t.Fatalf("gameinfo changed after failed deferred uninstall: %s", gotInfo)
	}
	gotLocal, err := os.ReadFile(localConfig)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(gotLocal), "-novid -insecure") {
		t.Fatalf("launch options changed after failed deferred uninstall: %s", gotLocal)
	}
	if !tt.HasText(a.T("skins.uninstallCs2Running")) {
		t.Fatalf("localized failure missing: %v", tt.Texts())
	}
}

func TestDeferredModeTransitionNoPendingSwitchLeavesModeUnchanged(t *testing.T) {
	a, svc, _, gameinfo, localConfig := newModeTransitionApp(t, "bots")
	installed := true
	setModeTransitionPluginState(svc, &installed)
	uninstallCalls := 0
	enableCalls := 0
	svc.uninstallLocalSkinPluginFn = func(context.Context, core.LocalSkinPluginUninstallRequest, func(int64, int64)) (core.LocalSkinPluginUninstallResult, error) {
		uninstallCalls++
		return core.LocalSkinPluginUninstallResult{}, errors.New("unexpected uninstall")
	}
	svc.enableLocalSkinPluginFn = func(context.Context, core.LocalSkinPluginEnableRequest, func(int64, int64)) (core.LocalSkinPluginInstallResult, error) {
		enableCalls++
		return core.LocalSkinPluginInstallResult{}, errors.New("unexpected enable")
	}

	cmd := startDeferredModeCS2Process(t)
	a.refresh(false)
	stopDeferredModeCS2Process(t, cmd)
	a.refresh(false)
	if uninstallCalls != 0 || enableCalls != 0 {
		t.Fatalf("unexpected component calls: uninstall=%d enable=%d", uninstallCalls, enableCalls)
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
