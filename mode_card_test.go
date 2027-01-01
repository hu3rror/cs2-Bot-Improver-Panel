package main

import (
	"math"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

func TestModeCardStatusHidesWhenReadyAndSitsBelowSelector(t *testing.T) {
	a, _, csgo, _, _ := newModeTransitionApp(t, "online")
	tt := ui.NewTester(a.view, 980, 1200)
	tt.Frame()

	if _, ok := tt.AccessByRole(ui.RoleText, "Ready"); ok {
		t.Fatalf("ready status text shown while ready: %v", tt.Texts())
	}
	selector, ok := tt.AccessByRole(ui.RoleRadio, a.T("mode.online"))
	if !ok {
		t.Fatalf("mode selector missing: %v", tt.AccessAll())
	}
	launch, ok := tt.AccessByRole(ui.RoleButton, a.T("mode.launch"))
	if !ok {
		t.Fatalf("launch button missing: %v", tt.AccessAll())
	}
	if math.Abs(float64(selector.Bounds.Center().Y-launch.Bounds.Center().Y)) > 2 {
		t.Fatalf("selector is not on the launch row: selector=%+v launch=%+v", selector.Bounds, launch.Bounds)
	}

	a.csgo.Set("")
	tt.Frame()
	status, ok := tt.AccessByRole(ui.RoleText, a.T("notice.chooseDirFirst"))
	if !ok {
		t.Fatalf("blocked status missing: %v", tt.Texts())
	}
	action, ok := tt.AccessByRole(ui.RoleButton, a.T("play.openSettings"))
	if !ok {
		t.Fatalf("blocked action missing: %v", tt.AccessAll())
	}
	if tt.HasText("Needs attention") {
		t.Fatalf("blocked status keeps redundant prefix: %v", tt.Texts())
	}
	if status.Bounds.Y <= selector.Bounds.Y {
		t.Fatalf("status is not below the selector row: status=%+v selector=%+v", status.Bounds, selector.Bounds)
	}
	if math.Abs(float64(status.Bounds.Center().Y-action.Bounds.Center().Y)) > 2 {
		t.Fatalf("action is not on the status row: status=%+v action=%+v", status.Bounds, action.Bounds)
	}
	if action.Bounds.X <= status.Bounds.X {
		t.Fatalf("action is not to the right of the status text: status=%+v action=%+v", status.Bounds, action.Bounds)
	}

	a.csgo.Set(csgo)
	a.mode.Set(core.ModeInfo{Current: "online", OnlinePresent: true, BotsPresent: true, CS2Running: true})
	tt.Frame()
	running, ok := tt.AccessByRole(ui.RoleText, a.T("mode.statusRunning"))
	if !ok {
		t.Fatalf("running status missing: %v", tt.Texts())
	}
	if running.Bounds.Y <= selector.Bounds.Y {
		t.Fatalf("running status is not below the selector row: running=%+v selector=%+v", running.Bounds, selector.Bounds)
	}
}

func TestModeCardShowsCS2RunningOnceInBotMode(t *testing.T) {
	a, _, _, _, _ := newLocalSkinsFeatureSeam(t, "bots", true, true, true, true)
	a.refresh(true)
	a.setLanguage("schinese")
	a.mode.Set(core.ModeInfo{Current: "bots", OnlinePresent: true, BotsPresent: true, CS2Running: true})
	tt := localSkinsFeatureTester(a)

	running := a.T("mode.statusRunning")
	matches := 0
	for _, text := range tt.Texts() {
		matches += strings.Count(text, running)
	}
	if matches != 1 {
		t.Fatalf("mode card shows %q %d times, want 1: %v", running, matches, tt.Texts())
	}
}

func TestModeCardLocalSkinsRowSitsBelowStatusRow(t *testing.T) {
	a, _, _, _, _ := newModeTransitionApp(t, "online")
	a.mode.Set(core.ModeInfo{Current: "bots", OnlinePresent: true, BotsPresent: true})
	a.pendingMode.Set(true)
	tt := ui.NewTester(a.view, 980, 1200)
	tt.Frame()

	pending := a.Tf("mode.statusPending", map[string]string{
		"current": a.T("mode.shortBots"),
		"target":  a.T("mode.shortOnline"),
	})
	status, ok := tt.AccessByRole(ui.RoleText, pending)
	if !ok {
		t.Fatalf("pending status missing: %v", tt.Texts())
	}
	localSkins, ok := tt.AccessByRole(ui.RoleLink, a.T("skins.plugin"))
	if !ok {
		t.Fatalf("local skins link missing: %v", tt.AccessAll())
	}
	if localSkins.Bounds.Y <= status.Bounds.Y {
		t.Fatalf("local skins row is not below the status row: status=%+v local=%+v", status.Bounds, localSkins.Bounds)
	}
}
