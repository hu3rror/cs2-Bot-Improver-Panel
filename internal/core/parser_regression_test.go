package core

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func allBotItems() BotItems {
	return BotItems{
		Skins:    true,
		Profiles: true,
		Agents:   true,
		Music:    true,
		Weapons:  true,
		Knives:   true,
		Gloves:   true,
		Stickers: true,
		Charms:   true,
	}
}

func botItemsWith(change func(*BotItems)) BotItems {
	items := allBotItems()
	change(&items)
	return items
}

func configTree(t *testing.T, content string) string {
	t.Helper()
	csgo := filepath.Join(t.TempDir(), "game", "csgo")
	for _, name := range BotConfigs {
		writeTestFile(t, filepath.Join(csgo, "cfg", name), content)
	}
	return csgo
}

func TestConfigParserCommentsWhitespaceAndLineEndings(t *testing.T) {
	body := strings.Join([]string{
		"bot_aim head // bot_aim body",
		"bot_nades off // bot_nades max",
		"bh_identity_mode player // bh_identity_mode bot",
		"bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer weapons 0 // weapons 1",
		"mp_overtime_enable 0 // mp_overtime_enable 1",
		"mp_friendlyfire 1 // mp_friendlyfire 0",
		"mp_solid_enemies 0",
		"sv_enablebunnyhopping 1",
		"mp_c4timer 60 // mp_c4timer 10",
		"inferno_damage 40 // inferno_damage 0",
		"mp_drop_knife_enable 0 // mp_drop_knife_enable 1",
		"bind kp_1 \"subclass_create 500\" // subclass_create 503",
		"",
	}, "\n")
	for _, sep := range []string{"\n", "\r\n"} {
		csgo := configTree(t, strings.ReplaceAll(body, "\n", sep))
		if got := ReadPresets(csgo); got.Aim != "head" || got.Nades != "off" {
			t.Fatalf("line ending %q presets = %+v", sep, got)
		}
		if got := ReadBotItems(csgo); got.Profiles != true || got.Weapons != false {
			t.Fatalf("line ending %q bot items = %+v", sep, got)
		}
		rules := ReadRules(csgo)
		if rules.Overtime || !rules.FriendlyFire || rules.Boosting || !rules.Bhop || rules.C4Timer != 60 || rules.MolotovMultiplier != 1 {
			t.Fatalf("line ending %q rules = %+v", sep, rules)
		}
		knives := ReadDropKnives(csgo)
		if knives.BindKey != "kp_1" || knives.Enabled || !reflect.DeepEqual(knives.Selected, []string{"500", "503"}) {
			t.Fatalf("line ending %q drop knives = %+v", sep, knives)
		}
	}

	whitespace := "\t bot_aim\t\tbody  \n\tbot_nades\tless// trailing\n  bot_randomizer\tgithub.com/ed0ard/CS2-Bot-Randomizer\tweapons\t0\n\nbind\tkp_2\t\"subclass_create\t503;subclass_create 500\"\n"
	csgo := configTree(t, whitespace)
	if got := ReadPresets(csgo); got.Aim != "body" || got.Nades != "less" {
		t.Fatalf("whitespace presets = %+v", got)
	}
	if got := ReadBotItems(csgo); got.Weapons {
		t.Fatalf("whitespace bot items = %+v", got)
	}
	knives := ReadDropKnives(csgo)
	if knives.BindKey != "kp_2" || !reflect.DeepEqual(knives.Selected, []string{"500", "503"}) {
		t.Fatalf("whitespace drop knives = %+v", knives)
	}

	commented := "// bot_aim body\n// bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer agents 0\n// bind kp_9 \"subclass_create 500\"\n"
	csgo = configTree(t, commented)
	if got := ReadPresets(csgo); got.Aim != "mixed" || got.Nades != "normal" {
		t.Fatalf("commented presets = %+v", got)
	}
	if got := ReadBotItems(csgo); got.Agents != true || got.Profiles != true {
		t.Fatalf("commented bot items = %+v", got)
	}
	if got := ReadDropKnives(csgo); got.BindKey != `\` || got.Selected != nil {
		t.Fatalf("commented drop knives = %+v", got)
	}
}

func TestConfigParserPresets(t *testing.T) {
	cases := []struct {
		name      string
		content   string
		wantAim   string
		wantNades string
	}{
		{"defaults", "unknown_command value\n", "mixed", "normal"},
		{"valid", "bot_aim head\nbot_nades max\n", "head", "max"},
		{"duplicate last valid wins", "bot_aim head\nbot_aim body\nbot_nades max\nbot_nades off\n", "body", "off"},
		{"last invalid resets to default", "bot_aim body\nbot_aim bogus\nbot_nades less\nbot_nades invalid\n", "mixed", "normal"},
		{"last missing value resets to default", "bot_aim body\nbot_aim\nbot_nades less\nbot_nades\n", "mixed", "normal"},
		{"case sensitive commands and values", "BOT_AIM body\nbot_aim BODY\n", "mixed", "normal"},
		{"unknown commands ignored", "bot_aimx head\nbot_nadesx max\n", "mixed", "normal"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ReadPresets(configTree(t, tc.content))
			if got.Aim != tc.wantAim || got.Nades != tc.wantNades {
				t.Fatalf("presets = %+v, want aim=%q nades=%q", got, tc.wantAim, tc.wantNades)
			}
		})
	}
}

func TestConfigParserBotItems(t *testing.T) {
	cases := []struct {
		name    string
		content string
		want    BotItems
	}{
		{"defaults", "unknown\n", allBotItems()},
		{"profiles off", "bh_identity_mode bot\n", botItemsWith(func(b *BotItems) { b.Profiles = false })},
		{"profiles unknown value is off", "bh_identity_mode anything\n", botItemsWith(func(b *BotItems) { b.Profiles = false })},
		{"profiles duplicate last wins", "bh_identity_mode player\nbh_identity_mode bot\n", botItemsWith(func(b *BotItems) { b.Profiles = false })},
		{"profiles duplicate back on", "bh_identity_mode bot\nbh_identity_mode player\n", allBotItems()},
		{"profiles missing value ignored", "bh_identity_mode\n", allBotItems()},
		{"profiles repository line ignored", "bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer profiles 0\n", allBotItems()},
		{"profiles repository line does not override mode", "bh_identity_mode player\nbot_randomizer github.com/ed0ard/CS2-Bot-Randomizer profiles 0\n", allBotItems()},
		{"profiles repository true does not override off", "bh_identity_mode bot\nbot_randomizer github.com/ed0ard/CS2-Bot-Randomizer profiles 1\n", botItemsWith(func(b *BotItems) { b.Profiles = false })},
		{"all toggles off", strings.Join([]string{
			"bh_identity_mode bot",
			"bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer agents 0",
			"bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer music 0",
			"bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer weapons 0",
			"bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer knives 0",
			"bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer gloves 0",
			"bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer stickers 0",
			"bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer charms 0",
			"",
		}, "\n"), botItemsWith(func(b *BotItems) {
			b.Profiles = false
			b.Agents = false
			b.Music = false
			b.Weapons = false
			b.Knives = false
			b.Gloves = false
			b.Stickers = false
			b.Charms = false
		})},
		{"boolean true spelling and duplicates", strings.Join([]string{
			"bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer agents 0",
			"bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer agents true",
			"bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer music 0",
			"bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer music TRUE",
			"bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer weapons 1",
			"bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer weapons false",
			"bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer knives 0",
			"bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer knives",
			"",
		}, "\n"), botItemsWith(func(b *BotItems) {
			b.Weapons = false
			b.Knives = true
		})},
		{"wrong repository and unknown key ignored", strings.Join([]string{
			"bot_randomizer other/repo weapons 0",
			"bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer unknown 0",
			"",
		}, "\n"), allBotItems()},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ReadBotItems(configTree(t, tc.content)).BotItems
			if got != tc.want {
				t.Fatalf("bot items = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestConfigParserRules(t *testing.T) {
	cases := []struct {
		name    string
		content string
		want    RulesState
	}{
		{"defaults", "unknown\n", RulesState{Overtime: true, C4Timer: 50, MolotovMultiplier: 0.5}},
		{"valid values", strings.Join([]string{
			"mp_overtime_enable 0",
			"mp_friendlyfire 1",
			"mp_solid_enemies 1",
			"sv_enablebunnyhopping 1",
			"mp_c4timer 60",
			"inferno_damage 40",
			"",
		}, "\n"), RulesState{Overtime: false, FriendlyFire: true, Boosting: true, Bhop: true, C4Timer: 60, MolotovMultiplier: 1}},
		{"non zero boolean is true", "mp_overtime_enable false\nmp_friendlyfire yes\n", RulesState{Overtime: true, FriendlyFire: true, C4Timer: 50, MolotovMultiplier: 0.5}},
		{"last duplicate valid wins", "mp_c4timer 40\nmp_c4timer 60\ninferno_damage 40\ninferno_damage 20\n", RulesState{Overtime: true, C4Timer: 60, MolotovMultiplier: 0.5}},
		{"last missing value resets to default", "mp_c4timer 40\nmp_c4timer\ninferno_damage 40\ninferno_damage\n", RulesState{Overtime: true, C4Timer: 50, MolotovMultiplier: 0.5}},
		{"last invalid resets to default", "mp_c4timer 40\nmp_c4timer nope\ninferno_damage 40\ninferno_damage nope\n", RulesState{Overtime: true, C4Timer: 50, MolotovMultiplier: 0.5}},
		{"rounding values", "inferno_damage 10\nmp_c4timer 10\n", RulesState{Overtime: true, C4Timer: 10, MolotovMultiplier: 0.25}},
		{"rounding fractional", "inferno_damage 13.2\n", RulesState{Overtime: true, C4Timer: 50, MolotovMultiplier: 0.33}},
		{"negative float accepted", "inferno_damage -10\n", RulesState{Overtime: true, C4Timer: 50, MolotovMultiplier: -0.25}},
		{"alias cvars ignored", "sv_autobunnyhopping 1\ninferno_damage_ct 0\n", RulesState{Overtime: true, C4Timer: 50, MolotovMultiplier: 0.5}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ReadRules(configTree(t, tc.content))
			if got.Overtime != tc.want.Overtime || got.FriendlyFire != tc.want.FriendlyFire || got.Boosting != tc.want.Boosting || got.Bhop != tc.want.Bhop || got.C4Timer != tc.want.C4Timer || got.MolotovMultiplier != tc.want.MolotovMultiplier {
				t.Fatalf("rules = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestConfigParserDropKnives(t *testing.T) {
	cases := []struct {
		name    string
		content string
		want    DropKnivesState
	}{
		{"defaults", "unknown\n", DropKnivesState{BindKey: `\`, Enabled: true}},
		{"disabled", "mp_drop_knife_enable 0\n", DropKnivesState{BindKey: `\`, Enabled: false}},
		{"enable duplicate last wins", "mp_drop_knife_enable 1\nmp_drop_knife_enable 0\n", DropKnivesState{BindKey: `\`, Enabled: false}},
		{"last missing enable resets to default", "mp_drop_knife_enable 0\nmp_drop_knife_enable\n", DropKnivesState{BindKey: `\`, Enabled: true}},
		{"bind selected deduplicated in knife order", "bind \\ \"subclass_create 526;subclass_create 500;subclass_create 526\"\n", DropKnivesState{BindKey: `\`, Enabled: true, Selected: []string{"500", "526"}}},
		{"unbind after bind wins", "bind kp_1 \"subclass_create 500\"\nunbind kp_8\n", DropKnivesState{BindKey: "kp_8", Enabled: true}},
		{"unbind after same bind wins", "bind kp_1 \"subclass_create 500\"\nunbind kp_1\n", DropKnivesState{BindKey: "kp_1", Enabled: true}},
		{"disabled bind with unbind preserves selection", "mp_drop_knife_enable 0\nbind kp_1 \"subclass_create 500;subclass_create 503\"\nunbind kp_1\n", DropKnivesState{BindKey: "kp_1", Enabled: false, Selected: []string{"500", "503"}}},
		{"bind after unbind wins", "unbind kp_8\nbind kp_9 \"subclass_create 503\"\n", DropKnivesState{BindKey: "kp_9", Enabled: true, Selected: []string{"503"}}},
		{"invalid unbind ignored", "bind kp_1 \"subclass_create 500\"\nunbind \"bad\n", DropKnivesState{BindKey: "kp_1", Enabled: true, Selected: []string{"500"}}},
		{"missing unbind key ignored", "bind kp_1 \"subclass_create 500\"\nunbind\n", DropKnivesState{BindKey: "kp_1", Enabled: true, Selected: []string{"500"}}},
		{"bind without key ignored", "bind\n", DropKnivesState{BindKey: `\`, Enabled: true}},
		{"bind without subclass ignored", "bind kp_1 \"jump\"\n", DropKnivesState{BindKey: `\`, Enabled: true}},
		{"malformed subclass ids ignored", "bind kp_1 \"subclass_create abc;subclass_create 999;subclass_create500;subclass_create 503\"\n", DropKnivesState{BindKey: "kp_1", Enabled: true, Selected: []string{"503"}}},
		{"substring and trailing characters match", "bind kp_1 \"xsubclass_create 500x\"\n", DropKnivesState{BindKey: "kp_1", Enabled: true, Selected: []string{"500"}}},
		{"comment subclass still parsed from raw line", "bind kp_1 \"subclass_create 500\" // subclass_create 503\n", DropKnivesState{BindKey: "kp_1", Enabled: true, Selected: []string{"500", "503"}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ReadDropKnives(configTree(t, tc.content))
			if got.BindKey != tc.want.BindKey || got.Enabled != tc.want.Enabled || !reflect.DeepEqual(got.Selected, tc.want.Selected) {
				t.Fatalf("drop knives = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestConfigParserMissingFilesAndInconsistencyOrder(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "game", "csgo")
	if got := ReadPresets(missing); got.CfgPresent || got.Aim != "mixed" || got.Nades != "normal" {
		t.Fatalf("missing presets = %+v", got)
	}
	if got := ReadBotItems(missing); got.CfgPresent || got.CS2Running || got.SkinsAvailable || got.BotItems != allBotItems() || got.Inconsistent != nil {
		t.Fatalf("missing bot items = %+v", got)
	}
	if got := ReadRules(missing); got.CfgPresent || got.Overtime != true || got.C4Timer != 50 || got.MolotovMultiplier != 0.5 {
		t.Fatalf("missing rules = %+v", got)
	}
	if got := ReadDropKnives(missing); got.CfgPresent || got.BindKey != `\` || got.Enabled != true || got.Selected != nil {
		t.Fatalf("missing drop knives = %+v", got)
	}
	if got := CfgInconsistencies(missing); got != nil {
		t.Fatalf("missing inconsistencies = %#v", got)
	}

	partial := filepath.Join(t.TempDir(), "game", "csgo")
	writeTestFile(t, filepath.Join(partial, "cfg", BotConfigs[1]), "bot_aim body\n")
	if got := ReadPresets(partial); got.CfgPresent || got.Aim != "body" || got.Inconsistent != nil {
		t.Fatalf("partial presets = %+v", got)
	}

	empty := configTree(t, "// bot_aim body\nunknown value\n")
	state := ReadPanelState(empty, "online")
	if state.Presets.CfgPresent != true || state.Presets.Aim != "mixed" || state.Presets.Nades != "normal" {
		t.Fatalf("empty presets = %+v", state.Presets)
	}
	if state.BotItems.BotItems != allBotItems() || state.Rules.Overtime != true || state.Rules.C4Timer != 50 || state.Rules.MolotovMultiplier != 0.5 || state.DropKnives.BindKey != `\` {
		t.Fatalf("empty panel state = %+v", state)
	}
	if state.Inconsistent != nil || CfgInconsistencies(empty) != nil {
		t.Fatalf("empty inconsistencies = %#v / %#v", state.Inconsistent, CfgInconsistencies(empty))
	}

	base := strings.Join([]string{
		"bot_aim head",
		"bot_nades more",
		"bh_identity_mode player",
		"bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer agents 1",
		"bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer music 1",
		"bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer weapons 1",
		"bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer knives 1",
		"bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer gloves 1",
		"bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer stickers 1",
		"bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer charms 1",
		"mp_overtime_enable 1",
		"mp_friendlyfire 1",
		"mp_solid_enemies 1",
		"sv_enablebunnyhopping 1",
		"mp_c4timer 50",
		"inferno_damage 40",
		"mp_drop_knife_enable 1",
		"bind \\ \"subclass_create 500\"",
		"",
	}, "\n")
	changed := strings.Join([]string{
		"bot_aim body",
		"bot_nades less",
		"bh_identity_mode bot",
		"bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer agents 0",
		"bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer music 0",
		"bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer weapons 0",
		"bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer knives 0",
		"bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer gloves 0",
		"bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer stickers 0",
		"bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer charms 0",
		"mp_overtime_enable 0",
		"mp_friendlyfire 0",
		"mp_solid_enemies 0",
		"sv_enablebunnyhopping 0",
		"mp_c4timer 60",
		"inferno_damage 20",
		"mp_drop_knife_enable 0",
		"bind \\ \"subclass_create 503\"",
		"",
	}, "\n")
	inconsistent := filepath.Join(t.TempDir(), "game", "csgo")
	writeTestFile(t, filepath.Join(inconsistent, "cfg", BotConfigs[0]), base)
	writeTestFile(t, filepath.Join(inconsistent, "cfg", BotConfigs[1]), changed)
	writeTestFile(t, filepath.Join(inconsistent, "cfg", BotConfigs[2]), base)
	want := []string{
		"aim", "nades",
		"profiles", "agents", "music", "weapons", "knives", "gloves", "stickers", "charms",
		"overtime", "friendly_fire", "boosting", "bhop", "c4_timer", "molotov_multiplier",
		"drop_knives",
	}
	if got := CfgInconsistencies(inconsistent); !reflect.DeepEqual(got, want) {
		t.Fatalf("inconsistency order = %#v, want %#v", got, want)
	}
	state = ReadPanelState(inconsistent, "online")
	if !reflect.DeepEqual(state.Inconsistent, want) {
		t.Fatalf("panel inconsistency order = %#v, want %#v", state.Inconsistent, want)
	}
}
