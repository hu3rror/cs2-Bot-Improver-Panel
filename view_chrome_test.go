package main

import (
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

func chromeTestApp(t *testing.T) (*App, *ui.Tester) {
	t.Helper()
	cfg := core.DefaultConfig()
	cfg.FirstRunDone = true
	cfg.Language = "english"
	a := newApp(filepath.Join(t.TempDir(), "config.json"), cfg)
	tt := ui.NewTester(a.view, 1000, 700)
	tt.Frame()
	return a, tt
}

func TestTitleBarKeepsContentClearOfSystemControls(t *testing.T) {
	a, tt := chromeTestApp(t)
	update := "Update v0.4.0"

	if _, ok := tt.AccessByRole(ui.RoleButton, update); ok {
		t.Fatalf("update button shown without an update: %v", tt.AccessAll())
	}
	for _, name := range []string{a.T("tb.close"), a.T("tb.minimize"), a.T("tb.maximize")} {
		if _, ok := tt.AccessByRole(ui.RoleButton, name); ok {
			t.Fatalf("custom window control %q still shown", name)
		}
	}

	a.updateInfo.Set(&panelUpdate{Version: "0.4.0"})
	tt.Frame()

	titleRect := func() ui.Rect {
		t.Helper()
		info, ok := tt.AccessByRole(ui.RoleText, appName)
		if !ok {
			t.Fatalf("application name missing from title bar: %v", tt.Texts())
		}
		return info.Bounds
	}
	buttonRect := func() ui.Rect {
		t.Helper()
		info, ok := tt.AccessByRole(ui.RoleButton, update)
		if !ok {
			t.Fatalf("update button missing from title bar: %v", tt.AccessAll())
		}
		return info.Bounds
	}

	tt.SetTitleBar(ui.TitleBar{Height: 52, Left: 80, Bottom: 30, ControlsLeft: 14})
	leftTitle := titleRect()
	if leftTitle.X < 80 {
		t.Fatalf("title bar text overlaps left system controls: %+v", leftTitle)
	}

	tt.SetTitleBar(ui.TitleBar{Height: 52, Right: 138, Bottom: 52})
	rightButton := buttonRect()
	if rightButton.X+rightButton.W > 1000-138+0.5 {
		t.Fatalf("update button overlaps right system controls: %+v", rightButton)
	}

	tt.SetTitleBar(ui.TitleBar{Height: 80, Left: 80, Right: 138, Bottom: 80})
	bothTitle := titleRect()
	bothButton := buttonRect()
	if bothTitle.X < 80 || bothButton.X+bothButton.W > 1000-138+0.5 {
		t.Fatalf("title bar content overlaps system controls: title %+v, button %+v", bothTitle, bothButton)
	}
	if !tt.DragRegionAt(ui.Point{X: 500, Y: 70}) {
		t.Fatal("title bar does not cover the height of taller system controls")
	}

	tt.SetTitleBar(ui.TitleBar{})
	fullTitle := titleRect()
	fullButton := buttonRect()
	if fullTitle.X >= leftTitle.X {
		t.Fatalf("title bar text did not move back after full screen: %+v vs %+v", fullTitle, leftTitle)
	}
	if fullButton.X+fullButton.W <= rightButton.X+rightButton.W {
		t.Fatalf("update button did not move back after full screen: %+v vs %+v", fullButton, rightButton)
	}
	if tt.DragRegionAt(ui.Point{X: 500, Y: 70}) {
		t.Fatal("title bar kept extra height after full screen")
	}

	if err := tt.Click(update); err != nil {
		t.Fatalf("click update button: %v", err)
	}
	tt.Frame()
	if !tt.HasText(a.T("updates.confirmTitle")) {
		t.Fatalf("update dialog did not open: %v", tt.Texts())
	}
}

func TestTitleBarDragsAndDoubleClicksWindow(t *testing.T) {
	_, tt := chromeTestApp(t)
	tt.SetTitleBar(ui.TitleBar{Height: 52, Left: 80, Right: 138, Bottom: 52})
	point := ui.Point{X: 500, Y: 26}

	tt.ClickAt(point)
	if got := tt.WindowDrags(); got != 1 {
		t.Fatalf("window drags after title bar click = %d, want 1", got)
	}
	tt.ClickCount(point, 2)
	if got := tt.TitleBarDoubleClicks(); got != 1 {
		t.Fatalf("title bar double clicks = %d, want 1", got)
	}
}

func TestTitleBarShowsLogoLeftOfTitle(t *testing.T) {
	_, tt := chromeTestApp(t)
	info, ok := tt.AccessByRole(ui.RoleText, appName)
	if !ok {
		t.Fatalf("application name missing from title bar: %v", tt.Texts())
	}
	img := tt.Image()
	for y := int(info.Bounds.Y); y < int(info.Bounds.Y+info.Bounds.H); y++ {
		for x := 0; x < int(info.Bounds.X); x++ {
			c := img.RGBAAt(x, y)
			if c.B > 180 && int(c.B) > int(c.R)+60 && int(c.B) > int(c.G)+40 {
				return
			}
		}
	}
	t.Fatalf("title bar logo missing left of application name at %+v", info.Bounds)
}

func TestSidebarNavigationUsesMygoSidebar(t *testing.T) {
	a, tt := chromeTestApp(t)

	if _, ok := tt.AccessByRole(ui.RoleTree, ""); !ok {
		t.Fatalf("sidebar is not exposed as a tree: %v", tt.AccessAll())
	}
	pageLabels := map[string]string{
		a.T("nav.play"):     pageDashboard,
		a.T("nav.gameplay"): pageGameplay,
		a.T("nav.commands"): pageCommands,
		a.T("nav.settings"): pageSettings,
	}
	for label := range pageLabels {
		if _, ok := tt.AccessByRole(ui.RoleTreeItem, label); !ok {
			t.Fatalf("sidebar item %q is not a tree item: %v", label, tt.AccessAll())
		}
	}
	for _, old := range []string{a.T("bi.title"), a.T("skins.title")} {
		if _, ok := tt.AccessByRole(ui.RoleTreeItem, old); ok {
			t.Fatalf("removed sidebar item %q is still a tree item: %v", old, tt.AccessAll())
		}
	}
	selected := func(label string) bool {
		t.Helper()
		info, ok := tt.AccessByRole(ui.RoleTreeItem, label)
		if !ok {
			t.Fatalf("sidebar item %q missing: %v", label, tt.AccessAll())
		}
		return info.Selected
	}
	if !selected(a.T("nav.play")) || selected(a.T("nav.settings")) {
		t.Fatalf("initial sidebar selection is wrong: play=%v settings=%v", selected(a.T("nav.play")), selected(a.T("nav.settings")))
	}

	if err := tt.Click(a.T("nav.gameplay")); err != nil {
		t.Fatalf("click Gameplay: %v", err)
	}
	tt.Frame()
	if a.page.Peek() != pageGameplay || !selected(a.T("nav.gameplay")) || selected(a.T("nav.play")) {
		t.Fatalf("click did not switch page: page=%q selected=%v", a.page.Peek(), selected(a.T("nav.gameplay")))
	}

	if err := tt.Click(a.T("nav.play")); err != nil {
		t.Fatalf("click Play: %v", err)
	}
	for _, step := range []struct {
		key  ui.Key
		want string
		item string
	}{
		{ui.KeyEnd, pageSettings, a.T("nav.settings")},
		{ui.KeyHome, pageDashboard, a.T("nav.play")},
		{ui.KeyDown, pageGameplay, a.T("nav.gameplay")},
		{ui.KeyDown, pageCommands, a.T("nav.commands")},
		{ui.KeyUp, pageGameplay, a.T("nav.gameplay")},
		{ui.KeyS, pageSettings, a.T("nav.settings")},
	} {
		tt.Key(0, step.key)
		if a.page.Peek() != step.want {
			t.Fatalf("key %v selected page %q, want %q", step.key, a.page.Peek(), step.want)
		}
		if !selected(step.item) {
			t.Fatalf("key %v did not mark %q selected", step.key, step.item)
		}
	}

	version, ok := tt.AccessByRole(ui.RoleText, "v"+a.version())
	if !ok {
		t.Fatalf("version label missing from sidebar footer: %v", tt.Texts())
	}
	lastItem, _ := tt.AccessByRole(ui.RoleTreeItem, a.T("nav.settings"))
	if version.Bounds.Y < lastItem.Bounds.Y+lastItem.Bounds.H {
		t.Fatalf("version label is not below the sidebar items: version %+v, last item %+v", version.Bounds, lastItem.Bounds)
	}
	if version.Bounds.X >= 196 {
		t.Fatalf("version label is outside the sidebar: %+v", version.Bounds)
	}
}

func TestCustomizeSubtabOrderAndDefault(t *testing.T) {
	a, tt, _ := issue8App(t)
	if err := tt.Click(a.T("nav.gameplay")); err != nil {
		t.Fatalf("click Customize: %v", err)
	}
	tt.Frame()
	want := []string{a.T("gameplay.rules"), a.T("skins.title"), a.T("gameplay.knives"), a.T("bi.title")}
	var got []string
	checked := ""
	for _, info := range tt.AccessAll() {
		if info.Role != ui.RoleRadio {
			continue
		}
		got = append(got, info.Name)
		if info.Checked {
			checked = info.Name
		}
	}
	if len(got) != len(want) {
		t.Fatalf("Customize tabs = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Customize tabs = %v, want %v", got, want)
		}
	}
	if checked != want[0] {
		t.Fatalf("default Customize tab = %q, want %q", checked, want[0])
	}
	if _, ok := tt.AccessByRole(ui.RoleRadioGroup, a.T("nav.gameplay")); !ok {
		t.Fatalf("Customize radio group label missing: %v", tt.AccessAll())
	}
}
