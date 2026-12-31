package main

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

func TestRulesResetRequiresConfirmation(t *testing.T) {
	a, tt, csgo := issue8App(t)
	tt.Resize(980, 1100)
	tt.Frame()
	if err := tt.Click(a.T("nav.gameplay")); err != nil {
		t.Fatalf("click Gameplay: %v", err)
	}
	if err := tt.Click(a.T("gameplay.rules")); err != nil {
		t.Fatalf("click rules: %v", err)
	}
	fillRuleInput(t, tt, a.T("rules.c4"), "55")
	blurRuleInput(t, tt, a.T("rules.molotov"))
	if got := core.ReadRules(csgo).C4Timer; got != 55 {
		t.Fatalf("C4 timer = %d, want 55", got)
	}

	clickAccessButton(t, tt, a.T("rules.reset"))
	if !tt.HasText(a.T("rules.resetConfirmTitle")) || !tt.HasText(a.T("rules.resetConfirmBody")) {
		t.Fatalf("reset confirmation missing: %v", tt.Texts())
	}
	if got := core.ReadRules(csgo).C4Timer; got != 55 {
		t.Fatalf("reset happened before confirmation: C4 %d", got)
	}
	clickAccessButton(t, tt, a.T("updates.cancel"))
	tt.Frame()
	if tt.HasText(a.T("rules.resetConfirmTitle")) {
		t.Fatal("reset dialog stayed open after cancel")
	}
	if got := core.ReadRules(csgo).C4Timer; got != 55 {
		t.Fatalf("cancel changed C4 timer to %d", got)
	}

	clickAccessButton(t, tt, a.T("rules.reset"))
	clickAccessButton(t, tt, a.T("rules.resetConfirmAction"))
	tt.Frame()
	if got, want := core.ReadRules(csgo).C4Timer, core.DefaultConfig().Rules.C4Timer; got != want {
		t.Fatalf("C4 timer after confirm = %d, want %d", got, want)
	}
	if !tt.HasText(a.T("toast.rulesReset")) {
		t.Fatalf("reset toast missing: %v", tt.Texts())
	}
}

func TestSkinsConfirmationCancelLeavesFilesUntouched(t *testing.T) {
	csgo, corePath := skinsTestGame(t, `{"FollowCS2ServerGuidelines": true}`)
	cfgPath, a := skinsTestApp(t, csgo, false)
	a.refresh(true)
	tt := ui.NewTester(a.view, 980, 700)
	openSkinsPage(t, tt)
	if err := tt.Click("Weapon skins"); err != nil {
		t.Fatalf("click Weapon skins: %v", err)
	}
	tt.Frame()
	if !tt.HasText(a.T("bi.skinsConfirmTitle")) {
		t.Fatalf("confirmation missing: %v", tt.Texts())
	}
	clickAccessButton(t, tt, a.T("updates.cancel"))
	tt.Frame()
	if skinsBox(t, tt).Checked {
		t.Fatal("Weapon skins checked after cancel")
	}
	if got := readSkinsCore(t, corePath); !strings.Contains(got, `"FollowCS2ServerGuidelines": true`) {
		t.Fatalf("cancel changed core.json: %s", got)
	}
	saved, err := core.LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if saved.BotItems.Skins || core.ReadBotItems(csgo).Skins {
		t.Fatalf("cancel changed skins state: saved=%v read=%v", saved.BotItems.Skins, core.ReadBotItems(csgo).Skins)
	}
}

func TestGameplayTabsSwitchRulesAndDropKnives(t *testing.T) {
	a, tt, _ := issue8App(t)
	if err := tt.Click(a.T("nav.gameplay")); err != nil {
		t.Fatalf("click Gameplay: %v", err)
	}
	if !tt.HasText(a.T("rules.game")) {
		t.Fatalf("rules tab missing: %v", tt.Texts())
	}
	if err := tt.Click(a.T("gameplay.knives")); err != nil {
		t.Fatalf("click Drop knives: %v", err)
	}
	tt.Frame()
	if !tt.HasText(a.T("knives.triggerKey")) || tt.HasText(a.T("rules.game")) {
		t.Fatalf("drop knives tab not shown: %v", tt.Texts())
	}
	if err := tt.Click(a.T("gameplay.rules")); err != nil {
		t.Fatalf("click Rules: %v", err)
	}
	tt.Frame()
	if !tt.HasText(a.T("rules.game")) || tt.HasText(a.T("knives.triggerKey")) {
		t.Fatalf("rules tab not restored: %v", tt.Texts())
	}
}

func TestDropKnivesSearchSelectAllAndClear(t *testing.T) {
	csgo, _, a := dropKnivesViewFixture(t, `bind kp_1 "subclass_create 500"`)
	tt := openDropKnivesPage(t, a)
	info, ok := tt.AccessByRole(ui.RoleTextField, a.T("knives.searchPlaceholder"))
	if !ok {
		t.Fatalf("knife search field missing: %v", tt.Texts())
	}
	tt.ClickAt(info.Bounds.Center())
	tt.Type("karambit")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Karambit (507)"); !ok {
		t.Fatal("Karambit not shown when searching for karambit")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Bayonet (500)"); ok {
		t.Fatal("Bayonet still shown when searching for karambit")
	}
	clickAccessButton(t, tt, a.T("knives.selectAll"))
	if got := core.ReadDropKnives(csgo).Selected; len(got) != 2 || got[0] != "500" || got[1] != "507" {
		t.Fatalf("selected after select all shown = %v, want [500 507]", got)
	}
	clickAccessButton(t, tt, a.T("knives.clear"))
	if got := core.ReadDropKnives(csgo).Selected; len(got) != 0 {
		t.Fatalf("selected after clear = %v, want empty", got)
	}
}

func TestLocalSkinsEditorCollapsedAndLabelsVisible(t *testing.T) {
	csgo, _ := localSkinsFixture(t, singleAccountLogin("76561198000000001"))
	cfg := core.DefaultConfig()
	cfg.FirstRunDone = true
	cfg.Language = "english"
	cfg.CSGOPath = csgo
	cfg.LocalSkinsFeatureEnabled = false
	a := newApp(t.TempDir()+"/config.json", cfg)
	a.refresh(true)
	tt := ui.NewTester(a.view, 1000, 1200)
	tt.Frame()
	if err := tt.Click(a.T("nav.gameplay")); err != nil {
		t.Fatalf("click Customize: %v", err)
	}
	tt.Frame()
	clickGameplayTab(t, tt, a.T("skins.title"))
	if tt.HasText(a.T("skins.wearLabel")) || tt.HasText(a.T("skins.advancedFields")) {
		t.Fatalf("equipment editor should start collapsed: %v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, a.T("skins.save")); ok {
		t.Fatal("save button shown before opening editor")
	}
	clickAccessButton(t, tt, a.T("skins.editRecord"))
	tt.Frame()
	for _, key := range []string{"skins.wearLabel", "skins.stattrakLabel", "skins.nametagLabel", "skins.advancedFields"} {
		if !tt.HasText(a.T(key)) {
			t.Fatalf("visible label %s missing after opening editor: %v", key, tt.Texts())
		}
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, a.T("skins.save")); !ok {
		t.Fatal("save button missing after opening editor")
	}
	clickAccessButton(t, tt, a.T("skins.hideRecord"))
	tt.Frame()
	if tt.HasText(a.T("skins.wearLabel")) {
		t.Fatalf("editor stayed open after done editing: %v", tt.Texts())
	}
}
