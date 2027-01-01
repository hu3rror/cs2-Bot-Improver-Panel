package main

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func hasOverviewLocalSkinsLink(tt *ui.Tester, a *App) bool {
	_, ok := tt.AccessByRole(ui.RoleLink, a.T("skins.plugin"))
	return ok
}

func overviewStatusShown(tt *ui.Tester, a *App, status string) bool {
	label := a.T("skins.plugin")
	value := strings.TrimPrefix(status, label)
	if value == status {
		return tt.HasText(status)
	}
	return tt.HasText(label) && tt.HasText(value)
}

func TestStartLocalSkinsLabelLinksToLocalSkins(t *testing.T) {
	a, _, _, _, _ := newLocalSkinsFeatureSeam(t, "bots", true, true, true, false)
	a.refresh(true)
	tt := localSkinsFeatureTester(a)
	link, ok := tt.AccessByRole(ui.RoleLink, a.T("skins.plugin"))
	if !ok {
		t.Fatalf("local skins link missing: %v", tt.Texts())
	}
	if link.Bounds.W <= 0 || link.Bounds.H <= 0 {
		t.Fatalf("local skins link has no hit area: %+v", link.Bounds)
	}
	if !overviewStatusShown(tt, a, a.T("skins.overviewStatusEnabled")) {
		t.Fatalf("local skins status missing: %v", tt.Texts())
	}
	if err := tt.Click(a.T("skins.plugin")); err != nil {
		t.Fatalf("click local skins label: %v", err)
	}
	tt.Frame()
	if a.page.Peek() != pageGameplay || a.gameplayTab.Peek() != gameplayTabLocalSkins {
		t.Fatalf("page = %q tab = %d, want local skins", a.page.Peek(), a.gameplayTab.Peek())
	}
}

func TestStartButtonStaysOnModeSelectorRow(t *testing.T) {
	a, _, _, _, _ := newLocalSkinsFeatureSeam(t, "bots", true, true, true, false)
	a.refresh(true)
	tt := ui.NewTester(a.view, 780, 900)
	tt.Frame()
	start, ok := tt.AccessByRole(ui.RoleButton, a.T("mode.launch"))
	if !ok {
		t.Fatalf("start button missing: %v", tt.Texts())
	}
	mode, ok := tt.AccessByRole(ui.RoleRadio, a.T("mode.bot"))
	if !ok {
		t.Fatalf("bot mode radio missing: %v", tt.Texts())
	}
	startMid := start.Bounds.Y + start.Bounds.H/2
	modeMid := mode.Bounds.Y + mode.Bounds.H/2
	if diff := startMid - modeMid; diff > 1 || diff < -1 {
		t.Fatalf("start button mid %.1f != mode selector mid %.1f; start=%+v mode=%+v", startMid, modeMid, start.Bounds, mode.Bounds)
	}
	if start.Bounds.X+start.Bounds.W > 780 {
		t.Fatalf("start button clipped: %+v", start.Bounds)
	}
}
