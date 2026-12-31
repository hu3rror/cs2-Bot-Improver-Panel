package core

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readTestFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func makeCSGO(t *testing.T) string {
	t.Helper()
	csgo := filepath.Join(t.TempDir(), "game", "csgo")
	writeTestFile(t, filepath.Join(csgo, "gameinfo.gi"), "Game\tcsgo\n")
	writeTestFile(t, filepath.Join(csgo, "pak01_dir.vpk"), "")
	cfg := "sv_cheats 1\n" +
		"bot_aim head\n" +
		"bot_nades more\n" +
		"bh_identity_mode player\n" +
		"bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer weapons 1\n" +
		"mp_overtime_enable 1\n" +
		"mp_friendlyfire 0\n" +
		"mp_solid_enemies 0\n" +
		"sv_enablebunnyhopping 0\n" +
		"sv_autobunnyhopping 0\n" +
		"mp_c4timer 40\n" +
		"inferno_damage 20\n" +
		"inferno_damage_ct 20\n" +
		"mp_drop_knife_enable 1\n" +
		"bind \\ \"subclass_create 500;subclass_create 503\"\n"
	for _, name := range BotConfigs {
		writeTestFile(t, filepath.Join(csgo, "cfg", name), cfg)
	}
	return csgo
}

func TestConfigDefaultsAndZeroMolotov(t *testing.T) {
	cfg := DefaultConfig()
	if !cfg.DropKnivesEnabled || !cfg.Rules.Overtime || cfg.Rules.C4Timer != 50 || cfg.Rules.MolotovMultiplier != 0.5 {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
	path := filepath.Join(t.TempDir(), "config.json")
	writeTestFile(t, path, `{"rules":{"molotov_multiplier":0},"bot_items":{"music":false}}`)
	loaded, err := LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Rules.MolotovMultiplier != 0 {
		t.Fatalf("explicit 0 molotov was reset: %v", loaded.Rules.MolotovMultiplier)
	}
	if !loaded.BotItems.Profiles || loaded.BotItems.Music {
		t.Fatalf("bot items not merged with defaults: %+v", loaded.BotItems)
	}
	if loaded.DropKnifeBind != `\` || loaded.Language != "english" {
		t.Fatalf("defaults not preserved: %+v", loaded)
	}
	numericPath := filepath.Join(t.TempDir(), "old.json")
	writeTestFile(t, numericPath, `{"drop_knife_subclasses":[500,503]}`)
	old, err := LoadConfig(numericPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(old.DropKnifeSubclasses) != 2 || old.DropKnifeSubclasses[0] != "500" || old.DropKnifeSubclasses[1] != "503" {
		t.Fatalf("numeric subclasses = %#v", old.DropKnifeSubclasses)
	}
}

func TestPresetsAndBackups(t *testing.T) {
	csgo := makeCSGO(t)
	if got := ReadPresets(csgo); got.Aim != "head" || got.Nades != "more" || !got.CfgPresent {
		t.Fatalf("unexpected presets: %+v", got)
	}
	if err := SetAim(csgo, "body"); err != nil {
		t.Fatal(err)
	}
	for _, name := range BotConfigs {
		body := readTestFile(t, filepath.Join(csgo, "cfg", name))
		if strings.Count(body, "bot_aim ") != 1 || !strings.Contains(body, "bot_aim body") {
			t.Fatalf("%s not updated once: %q", name, body)
		}
		bak, err := backupPath(filepath.Join(csgo, "cfg", name))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(bak); err != nil {
			t.Fatalf("missing backup for %s: %v", name, err)
		}
		if _, err := os.Stat(filepath.Join(csgo, "cfg", name+".bak")); !os.IsNotExist(err) {
			t.Fatalf("unexpected beside-file backup for %s", name)
		}
	}
	if err := SetAim(csgo, "nope"); err == nil {
		t.Fatal("invalid aim accepted")
	}
	if err := SetNades(csgo, "less"); err != nil {
		t.Fatal(err)
	}
	if got := ReadPresets(csgo); got.Aim != "body" || got.Nades != "less" {
		t.Fatalf("unexpected presets after write: %+v", got)
	}
}

func TestPresetsDeduplicateInPlace(t *testing.T) {
	csgo := makeCSGO(t)
	for _, name := range BotConfigs {
		path := filepath.Join(csgo, "cfg", name)
		body := "first\nbot_aim head\nmiddle\nbot_aim body\nlast\n"
		writeTestFile(t, path, body)
	}
	if err := SetAim(csgo, "body"); err != nil {
		t.Fatal(err)
	}
	for _, name := range BotConfigs {
		body := readTestFile(t, filepath.Join(csgo, "cfg", name))
		want := "first\nbot_aim body\nmiddle\nlast\n"
		if body != want {
			t.Fatalf("%s = %q, want %q", name, body, want)
		}
	}
}

func TestBotItems(t *testing.T) {
	csgo := makeCSGO(t)
	items := ReadBotItems(csgo)
	if !items.Profiles || !items.Weapons || !items.Stickers {
		t.Fatalf("unexpected bot items: %+v", items)
	}
	if err := SetBotItem(csgo, "profiles", false); err != nil {
		t.Fatal(err)
	}
	if err := SetBotItem(csgo, "weapons", false); err != nil {
		t.Fatal(err)
	}
	if err := SetBotItem(csgo, "charms", false); err != nil {
		t.Fatal(err)
	}
	items = ReadBotItems(csgo)
	if items.Profiles || items.Weapons || items.Charms {
		t.Fatalf("toggles not persisted: %+v", items)
	}
	body := readTestFile(t, filepath.Join(csgo, "cfg", BotConfigs[0]))
	if !strings.Contains(body, "bh_identity_mode bot") {
		t.Fatalf("profile line missing: %q", body)
	}
	if !strings.Contains(body, "bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer weapons 0") {
		t.Fatalf("weapon line missing: %q", body)
	}
	if err := SetBotItem(csgo, "unknown", true); err == nil {
		t.Fatal("unknown item accepted")
	}
}

func TestRules(t *testing.T) {
	csgo := makeCSGO(t)
	if r := ReadRules(csgo); !r.Overtime || r.C4Timer != 40 || r.MolotovMultiplier != 0.5 {
		t.Fatalf("unexpected rules: %+v", r)
	}
	if err := SetRule(csgo, "bhop", true); err != nil {
		t.Fatal(err)
	}
	if err := SetRule(csgo, "friendly_fire", true); err != nil {
		t.Fatal(err)
	}
	if err := SetC4Timer(csgo, 60); err != nil {
		t.Fatal(err)
	}
	if err := SetMolotovMultiplier(csgo, 0); err != nil {
		t.Fatal(err)
	}
	r := ReadRules(csgo)
	if !r.Bhop || !r.FriendlyFire || r.C4Timer != 60 || r.MolotovMultiplier != 0 {
		t.Fatalf("rules not persisted: %+v", r)
	}
	body := readTestFile(t, filepath.Join(csgo, "cfg", BotConfigs[0]))
	for _, want := range []string{"sv_enablebunnyhopping 1", "sv_autobunnyhopping 1", "mp_friendlyfire 1", "mp_c4timer 60", "inferno_damage 0", "inferno_damage_ct 0"} {
		if !strings.Contains(body, want) {
			t.Fatalf("%q missing in %q", want, body)
		}
	}
	if err := SetC4Timer(csgo, 9); err == nil {
		t.Fatal("c4 timer below range accepted")
	}
	if err := SetMolotovMultiplier(csgo, -1); err == nil {
		t.Fatal("negative multiplier accepted")
	}
	if err := ResetRules(csgo); err != nil {
		t.Fatal(err)
	}
	r = ReadRules(csgo)
	if r.FriendlyFire || r.Bhop || r.C4Timer != 50 || r.MolotovMultiplier != 0.5 {
		t.Fatalf("reset failed: %+v", r)
	}
	if err := SetMolotovMultiplier(csgo, 0.33); err != nil {
		t.Fatal(err)
	}
	if got := ReadRules(csgo).MolotovMultiplier; math.Abs(got-0.33) > 0.001 {
		t.Fatalf("fractional multiplier = %v, want 0.33", got)
	}
	body = readTestFile(t, filepath.Join(csgo, "cfg", BotConfigs[0]))
	if !strings.Contains(body, "inferno_damage 13.2") {
		t.Fatalf("fractional damage not written: %q", body)
	}
}

func TestDropKnives(t *testing.T) {
	csgo := makeCSGO(t)
	d := ReadDropKnives(csgo)
	if d.BindKey != `\` || d.Enabled != true || strings.Join(d.Selected, ",") != "500,503" {
		t.Fatalf("unexpected drop knives: %+v", d)
	}
	if err := SetDropKnives(csgo, "kp_1", []string{"526", "500", "500"}, true); err != nil {
		t.Fatal(err)
	}
	body := readTestFile(t, filepath.Join(csgo, "cfg", BotConfigs[0]))
	if !strings.Contains(body, `bind kp_1 "subclass_create 500;subclass_create 526"`) {
		t.Fatalf("bind not written: %q", body)
	}
	if strings.Contains(body, `bind \ `) {
		t.Fatalf("old bind kept: %q", body)
	}
	if err := SetDropKnivesEnabled(csgo, false); err != nil {
		t.Fatal(err)
	}
	d = ReadDropKnives(csgo)
	if d.Enabled || d.BindKey != "kp_1" || strings.Join(d.Selected, ",") != "500,526" {
		t.Fatalf("unexpected after disable: %+v", d)
	}
	if err := SetDropKnives(csgo, "a b", nil, true); err == nil {
		t.Fatal("invalid key accepted")
	}
	if err := SetDropKnives(csgo, "f1", []string{"999"}, true); err == nil {
		t.Fatal("invalid subclass accepted")
	}
	if err := SetDropKnives(csgo, "f1", nil, true); err != nil {
		t.Fatal(err)
	}
	if d := ReadDropKnives(csgo); !strings.Contains(readTestFile(t, filepath.Join(csgo, "cfg", BotConfigs[0])), "unbind f1") {
		t.Fatalf("empty selection did not unbind: %+v", d)
	}
}

func TestDropKnivesBindKeyPersistsAndCleansManagedLines(t *testing.T) {
	csgo := makeCSGO(t)
	if err := SetDropKnives(csgo, "kp_1", []string{"500", "503"}, true); err != nil {
		t.Fatal(err)
	}
	if err := SetDropKnives(csgo, "kp_1", nil, true); err != nil {
		t.Fatal(err)
	}
	for _, name := range BotConfigs {
		body := readTestFile(t, filepath.Join(csgo, "cfg", name))
		if strings.Count(body, "unbind ") != 1 || !strings.Contains(body, "unbind kp_1") {
			t.Fatalf("%s unbind not clean: %q", name, body)
		}
		if strings.Contains(body, "subclass_create") {
			t.Fatalf("%s old bind kept: %q", name, body)
		}
	}
	d := ReadDropKnives(csgo)
	if d.BindKey != "kp_1" || len(d.Selected) != 0 || !d.Enabled {
		t.Fatalf("unexpected after clear: %+v", d)
	}
	if err := SetDropKnives(csgo, "kp_1", []string{"526"}, true); err != nil {
		t.Fatal(err)
	}
	body := readTestFile(t, filepath.Join(csgo, "cfg", BotConfigs[0]))
	if !strings.Contains(body, `bind kp_1 "subclass_create 526"`) || strings.Contains(body, "unbind ") {
		t.Fatalf("rebind did not clean unbind: %q", body)
	}
	for i := 0; i < 3; i++ {
		if err := SetDropKnives(csgo, "kp_1", nil, true); err != nil {
			t.Fatal(err)
		}
		if err := SetDropKnives(csgo, "kp_1", []string{"500"}, true); err != nil {
			t.Fatal(err)
		}
	}
	body = readTestFile(t, filepath.Join(csgo, "cfg", BotConfigs[0]))
	if strings.Count(body, "subclass_create") != 1 || strings.Contains(body, "unbind ") {
		t.Fatalf("repeated cycles left duplicates: %q", body)
	}
	if err := SetDropKnives(csgo, "f2", []string{"503"}, false); err != nil {
		t.Fatal(err)
	}
	body = readTestFile(t, filepath.Join(csgo, "cfg", BotConfigs[0]))
	bindAt := strings.Index(body, `bind f2 "subclass_create 503"`)
	unbindAt := strings.Index(body, "unbind f2")
	if strings.Contains(body, "kp_1") || bindAt < 0 || unbindAt <= bindAt || !strings.Contains(body, "mp_drop_knife_enable 0") {
		t.Fatalf("disabled rebind did not keep bind followed by unbind: %q", body)
	}
	d = ReadDropKnives(csgo)
	if d.BindKey != "f2" || strings.Join(d.Selected, ",") != "503" || d.Enabled {
		t.Fatalf("unexpected after rebind: %+v", d)
	}
	before := readTestFile(t, filepath.Join(csgo, "cfg", BotConfigs[0]))
	if err := SetDropKnives(csgo, "a b", []string{"500"}, true); err == nil {
		t.Fatal("invalid key accepted")
	}
	if err := SetDropKnives(csgo, "f2", []string{"999"}, true); err == nil {
		t.Fatal("invalid subclass accepted")
	}
	if after := readTestFile(t, filepath.Join(csgo, "cfg", BotConfigs[0])); after != before {
		t.Fatalf("invalid input changed config: %q", after)
	}
	if d := ReadDropKnives(csgo); d.BindKey != "f2" || strings.Join(d.Selected, ",") != "503" {
		t.Fatalf("invalid input changed state: %+v", d)
	}
}

func TestDropKnivesReadsUnbindAndRemovesDuplicates(t *testing.T) {
	csgo := makeCSGO(t)
	for _, name := range BotConfigs {
		writeTestFile(t, filepath.Join(csgo, "cfg", name), "mp_drop_knife_enable 1\nunbind kp_7\nunbind kp_8\n")
	}
	if d := ReadDropKnives(csgo); d.BindKey != "kp_8" || len(d.Selected) != 0 {
		t.Fatalf("unbind not read: %+v", d)
	}
	if err := SetDropKnives(csgo, "kp_8", nil, true); err != nil {
		t.Fatal(err)
	}
	body := readTestFile(t, filepath.Join(csgo, "cfg", BotConfigs[0]))
	if strings.Count(body, "unbind ") != 1 || !strings.Contains(body, "unbind kp_8") || strings.Contains(body, "kp_7") {
		t.Fatalf("duplicate unbind lines not cleaned: %q", body)
	}
}

func TestModeDifficultyValidation(t *testing.T) {
	csgo := makeCSGO(t)
	online := "SearchPaths\n{\n\tGame_LowViolence\tcsgo_lv // Perfect World content override\n\tGame\tcsgo\n\tGame\tcore\n}\n"
	bots := "SearchPaths\n{\n\tGame_LowViolence\tcsgo_lv // Perfect World content override\n            Game\tcsgo/overrides/botprofile.vpk\n\n            Game\tcsgo/addons/metamod\n\n\tGame\tcsgo\n\tGame\tcore\n}\n"
	writeTestFile(t, filepath.Join(csgo, "backup", "Online", "gameinfo.gi"), online)
	writeTestFile(t, filepath.Join(csgo, "backup", "WithBots", "gameinfo.gi"), bots)
	writeTestFile(t, filepath.Join(csgo, "gameinfo.gi"), online)
	if info := ReadMode(csgo, "online"); info.Current != "online" || !info.OnlinePresent || !info.BotsPresent {
		t.Fatalf("unexpected mode: %+v", info)
	}
	if err := SetMode(csgo, "bots"); err != nil {
		t.Fatal(err)
	}
	if info := ReadMode(csgo, "bots"); info.Current != "bots" {
		t.Fatalf("mode not switched: %+v", info)
	}
	if err := SetMode(csgo, "bogus"); err == nil {
		t.Fatal("bogus mode accepted")
	}

	for _, level := range DifficultyLevels {
		writeTestFile(t, filepath.Join(csgo, "overrides", level, "botprofile.vpk"), "profile "+level)
	}
	writeTestFile(t, filepath.Join(csgo, "overrides", "botprofile.vpk"), "profile Medium")
	if info := ReadDifficulty(csgo); info.Current != "Medium" || !info.ActivePresent {
		t.Fatalf("unexpected difficulty: %+v", info)
	}
	if err := SetDifficulty(csgo, "High"); err != nil {
		t.Fatal(err)
	}
	if info := ReadDifficulty(csgo); info.Current != "High" {
		t.Fatalf("difficulty not switched: %+v", info)
	}
	if err := SetDifficulty(csgo, "Nightmare"); err == nil {
		t.Fatal("unknown difficulty accepted")
	}
}

func TestValidateFilesAndCleanup(t *testing.T) {
	requireIsolatedSteam(t)
	csgo := makeCSGO(t)
	report := ValidateFiles(csgo)
	if report.Total != len(ExpectedFiles) || report.OK {
		t.Fatalf("unexpected empty validation: %+v", report)
	}
	if len(report.Missing) != len(ExpectedFiles)-4 {
		t.Fatalf("missing count = %d", len(report.Missing))
	}
	for _, rel := range ExpectedFiles {
		writeTestFile(t, filepath.Join(csgo, filepath.FromSlash(rel)), "x")
	}
	report = ValidateFiles(csgo)
	if !report.OK || report.Present != len(ExpectedFiles) {
		t.Fatalf("full tree not valid: %+v", report)
	}
	root := t.TempDir()
	csgo = filepath.Join(root, "steamapps", "common", "Counter-Strike Global Offensive", "game", "csgo")
	fixed := []string{
		"cfg/my_bot_normal_config.cfg.bak",
		"cfg/my_bot_ffa_config.cfg.bak",
		"gameinfo.gi.bak",
		"overrides/botprofile.vpk.bak",
		"addons/counterstrikesharp/configs/core.json.bak",
	}
	for _, rel := range fixed {
		writeTestFile(t, filepath.Join(csgo, filepath.FromSlash(rel)), "old")
	}
	localCfg := filepath.Join(root, "userdata", "111", "config", "localconfig.vdf")
	writeTestFile(t, localCfg, "cfg")
	writeTestFile(t, localCfg+".bak", "old")
	keep := []string{
		filepath.Join(csgo, "cfg", "my_bot_rush_config.cfg.bak"),
		filepath.Join(csgo, "cfg", "sample.cfg.bak"),
		filepath.Join(csgo, "overrides", "sample.vpk.bak"),
	}
	for _, path := range keep {
		writeTestFile(t, path, "keep")
	}
	n, err := CleanupBackups(csgo)
	if err != nil || n != 6 {
		t.Fatalf("cleanup = %d, %v", n, err)
	}
	for _, rel := range fixed {
		if _, err := os.Stat(filepath.Join(csgo, filepath.FromSlash(rel))); !os.IsNotExist(err) {
			t.Fatalf("backup still exists: %s", rel)
		}
	}
	if _, err := os.Stat(localCfg + ".bak"); !os.IsNotExist(err) {
		t.Fatalf("localconfig backup still exists: %v", err)
	}
	for _, path := range keep {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("non-listed backup removed: %s", path)
		}
	}
}

func TestSkinsCoreJSONReconcile(t *testing.T) {
	csgo := makeCSGO(t)
	corePath := filepath.Join(csgo, "addons", "counterstrikesharp", "configs", "core.json")
	writeTestFile(t, corePath, `{"FollowCS2ServerGuidelines": true}`)
	items := ReadBotItems(csgo)
	if items.Skins || !items.SkinsAvailable {
		t.Fatalf("skins should be false and available when guidelines enforced: %+v", items)
	}
	if err := SetBotItem(csgo, "skins", true); err != nil {
		t.Fatal(err)
	}
	if got := readTestFile(t, corePath); !strings.Contains(got, `"FollowCS2ServerGuidelines": false`) {
		t.Fatalf("guidelines not updated: %q", got)
	}
	items = ReadBotItems(csgo)
	if !items.Skins || !items.SkinsAvailable {
		t.Fatalf("skins should be true after toggle: %+v", items)
	}
	bak, err := backupPath(corePath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(bak); err != nil {
		t.Fatalf("missing core.json backup: %v", err)
	}
	if err := SetBotItem(csgo, "skins", false); err != nil {
		t.Fatal(err)
	}
	if got := readTestFile(t, corePath); !strings.Contains(got, `"FollowCS2ServerGuidelines": true`) {
		t.Fatalf("guidelines not restored: %q", got)
	}
	empty := makeCSGO(t)
	if err := SetBotItem(empty, "skins", false); err == nil {
		t.Fatal("missing core.json should fail toggle")
	}
	if _, err := os.Stat(filepath.Join(empty, "addons", "counterstrikesharp", "configs", "core.json")); !os.IsNotExist(err) {
		t.Fatalf("missing core.json should not be created: %v", err)
	}
}

func TestSkinsCoreJSONAvailability(t *testing.T) {
	cases := []struct {
		name      string
		content   string
		write     bool
		wantSkins bool
		wantOK    bool
	}{
		{"guidelines true", `{"FollowCS2ServerGuidelines": true}`, true, false, true},
		{"guidelines false", `{"FollowCS2ServerGuidelines": false}`, true, true, true},
		{"missing key defaults on", `{"Other": "keep"}`, true, true, true},
		{"missing file", "", false, true, false},
		{"invalid json", "{oops", true, true, false},
		{"json array", "[]", true, true, false},
		{"json null", "null", true, true, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			csgo := makeCSGO(t)
			if tc.write {
				writeTestFile(t, filepath.Join(csgo, "addons", "counterstrikesharp", "configs", "core.json"), tc.content)
			}
			items := ReadBotItems(csgo)
			if items.SkinsAvailable != tc.wantOK {
				t.Fatalf("SkinsAvailable = %v, want %v", items.SkinsAvailable, tc.wantOK)
			}
			if items.Skins != tc.wantSkins {
				t.Fatalf("Skins = %v, want %v", items.Skins, tc.wantSkins)
			}
		})
	}
}

func TestSkinsCoreJSONIndependentOfBotConfigs(t *testing.T) {
	csgo := filepath.Join(t.TempDir(), "game", "csgo")
	writeTestFile(t, filepath.Join(csgo, "addons", "counterstrikesharp", "configs", "core.json"), `{"FollowCS2ServerGuidelines": true}`)
	items := ReadBotItems(csgo)
	if items.CfgPresent {
		t.Fatalf("bot configs unexpectedly present: %+v", items)
	}
	if !items.SkinsAvailable || items.Skins {
		t.Fatalf("skins should come from core.json without bot configs: %+v", items)
	}
	if empty := ReadBotItems(""); empty.SkinsAvailable {
		t.Fatalf("no directory should not mark core.json available: %+v", empty)
	}
}

func TestSkinsCoreJSONSetPreservesOtherKeys(t *testing.T) {
	csgo := makeCSGO(t)
	corePath := filepath.Join(csgo, "addons", "counterstrikesharp", "configs", "core.json")
	writeTestFile(t, corePath, `{"Other": "keep"}`)
	if err := SetBotItem(csgo, "skins", false); err != nil {
		t.Fatal(err)
	}
	got := readTestFile(t, corePath)
	if !strings.Contains(got, `"FollowCS2ServerGuidelines": true`) || !strings.Contains(got, `"Other": "keep"`) {
		t.Fatalf("missing key not created or other key lost: %q", got)
	}
	writeTestFile(t, corePath, `{"Other": "keep", "FollowCS2ServerGuidelines": false}`)
	if err := SetBotItem(csgo, "skins", false); err != nil {
		t.Fatal(err)
	}
	got = readTestFile(t, corePath)
	if !strings.Contains(got, `"FollowCS2ServerGuidelines": true`) || !strings.Contains(got, `"Other": "keep"`) {
		t.Fatalf("toggle lost other key: %q", got)
	}
}

func TestSkinsCoreJSONSetRejectsInvalidFile(t *testing.T) {
	for _, content := range []string{"{oops", "[]", "null"} {
		csgo := makeCSGO(t)
		corePath := filepath.Join(csgo, "addons", "counterstrikesharp", "configs", "core.json")
		writeTestFile(t, corePath, content)
		if err := SetBotItem(csgo, "skins", true); err == nil {
			t.Fatalf("invalid core.json %q accepted", content)
		}
		if got := readTestFile(t, corePath); got != content {
			t.Fatalf("invalid core.json overwritten: %q", got)
		}
	}
}

func TestConfigWritesPreserveLineEndingsTrailingBlankLinesAndMode(t *testing.T) {
	csgo := makeCSGO(t)
	contents := []string{
		"sv_cheats 1\r\nbot_aim head\r\nkeep\r\n\r\n\r\n",
		"sv_cheats 1\nbot_aim head\nkeep\n\n",
		"sv_cheats 1\nbot_aim head\nkeep",
	}
	modes := make([]os.FileMode, len(BotConfigs))
	for i, name := range BotConfigs {
		path := filepath.Join(csgo, "cfg", name)
		writeTestFile(t, path, contents[i])
		if err := os.Chmod(path, 0o600); err != nil {
			t.Fatal(err)
		}
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		modes[i] = info.Mode().Perm()
	}
	if err := SetAim(csgo, "body"); err != nil {
		t.Fatal(err)
	}
	wants := []string{
		"sv_cheats 1\r\nbot_aim body\r\nkeep\r\n\r\n\r\n",
		"sv_cheats 1\nbot_aim body\nkeep\n\n",
		"sv_cheats 1\nbot_aim body\nkeep",
	}
	for i, name := range BotConfigs {
		path := filepath.Join(csgo, "cfg", name)
		if got := readTestFile(t, path); got != wants[i] {
			t.Fatalf("%s = %q, want %q", name, got, wants[i])
		}
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != modes[i] {
			t.Fatalf("%s mode = %o, want %o", name, info.Mode().Perm(), modes[i])
		}
	}
}

func TestModifyAllRollsBackWhenLaterBackupFails(t *testing.T) {
	csgo := makeCSGO(t)
	before := make([]string, len(BotConfigs))
	for i, name := range BotConfigs {
		path := filepath.Join(csgo, "cfg", name)
		before[i] = readTestFile(t, path)
	}
	failingPath := filepath.Join(csgo, "cfg", BotConfigs[1])
	badBackup, err := backupPath(failingPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(badBackup, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := SetAim(csgo, "body"); err == nil {
		t.Fatal("write succeeded despite backup failure")
	}
	for i, name := range BotConfigs {
		path := filepath.Join(csgo, "cfg", name)
		if got := readTestFile(t, path); got != before[i] {
			t.Fatalf("%s changed after rollback: %q", name, got)
		}
	}
}

func TestConfigInconsistencyReadsAllCopiesAndWritesNormalize(t *testing.T) {
	csgo := makeCSGO(t)
	second := filepath.Join(csgo, "cfg", BotConfigs[1])
	body := readTestFile(t, second)
	body = strings.Replace(body, "bot_aim head", "bot_aim body", 1)
	body = strings.Replace(body, "mp_c4timer 40", "mp_c4timer 99", 1)
	body = strings.Replace(body, "bh_identity_mode player", "bh_identity_mode bot", 1)
	writeTestFile(t, second, body)

	if got := ReadPresets(csgo); got.Aim != "head" || strings.Join(got.Inconsistent, ",") != "aim" {
		t.Fatalf("presets inconsistency = %+v", got)
	}
	if got := ReadRules(csgo); got.C4Timer != 40 || strings.Join(got.Inconsistent, ",") != "c4_timer" {
		t.Fatalf("rules inconsistency = %+v", got)
	}
	if got := ReadBotItems(csgo); !got.Profiles || strings.Join(got.Inconsistent, ",") != "profiles" {
		t.Fatalf("items inconsistency = %+v", got)
	}
	if got := CfgInconsistencies(csgo); strings.Join(got, ",") != "aim,profiles,c4_timer" {
		t.Fatalf("inconsistencies = %v", got)
	}

	if err := SetC4Timer(csgo, 60); err != nil {
		t.Fatal(err)
	}
	if got := ReadRules(csgo); got.C4Timer != 60 || len(got.Inconsistent) != 0 {
		t.Fatalf("rules not normalized: %+v", got)
	}
	if got := CfgInconsistencies(csgo); strings.Join(got, ",") != "aim,profiles" {
		t.Fatalf("unrelated inconsistencies changed: %v", got)
	}
}

func TestConfigWritesUpdateExistingCopiesWhenOneMissing(t *testing.T) {
	csgo := makeCSGO(t)
	missing := filepath.Join(csgo, "cfg", BotConfigs[1])
	if err := os.Remove(missing); err != nil {
		t.Fatal(err)
	}
	if err := SetC4Timer(csgo, 55); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(missing); !os.IsNotExist(err) {
		t.Fatalf("missing config was recreated: %v", err)
	}
	for _, i := range []int{0, 2} {
		path := filepath.Join(csgo, "cfg", BotConfigs[i])
		if got := readTestFile(t, path); !strings.Contains(got, "mp_c4timer 55") {
			t.Fatalf("%s not updated: %q", BotConfigs[i], got)
		}
	}
	if got := ReadRules(csgo); !got.CfgPresent || got.C4Timer != 55 {
		t.Fatalf("rules = %+v", got)
	}
}

func TestDropKnivesEnabledUnbindsAndRestoresBind(t *testing.T) {
	csgo := makeCSGO(t)
	if err := SetDropKnives(csgo, "kp_1", []string{"500", "503"}, true); err != nil {
		t.Fatal(err)
	}
	body := readTestFile(t, filepath.Join(csgo, "cfg", BotConfigs[0]))
	if !strings.Contains(body, `bind kp_1 "subclass_create 500;subclass_create 503"`) || strings.Contains(body, "unbind kp_1") || !strings.Contains(body, "mp_drop_knife_enable 1") {
		t.Fatalf("enabled state is wrong: %q", body)
	}
	if err := SetDropKnivesEnabled(csgo, false); err != nil {
		t.Fatal(err)
	}
	body = readTestFile(t, filepath.Join(csgo, "cfg", BotConfigs[0]))
	bindAt := strings.Index(body, `bind kp_1 "subclass_create 500;subclass_create 503"`)
	unbindAt := strings.Index(body, "unbind kp_1")
	if bindAt < 0 || unbindAt <= bindAt || !strings.Contains(body, "mp_drop_knife_enable 0") {
		t.Fatalf("disabled state did not unbind trigger key: %q", body)
	}
	d := ReadDropKnives(csgo)
	if d.Enabled || d.BindKey != "kp_1" || strings.Join(d.Selected, ",") != "500,503" {
		t.Fatalf("disabled state lost selection: %+v", d)
	}
	if err := SetDropKnivesEnabled(csgo, false); err != nil {
		t.Fatal(err)
	}
	body = readTestFile(t, filepath.Join(csgo, "cfg", BotConfigs[0]))
	if strings.Count(body, "unbind kp_1") != 1 {
		t.Fatalf("repeated disable duplicated unbind: %q", body)
	}
	if err := SetDropKnivesEnabled(csgo, true); err != nil {
		t.Fatal(err)
	}
	body = readTestFile(t, filepath.Join(csgo, "cfg", BotConfigs[0]))
	if strings.Contains(body, "unbind kp_1") || !strings.Contains(body, `bind kp_1 "subclass_create 500;subclass_create 503"`) || !strings.Contains(body, "mp_drop_knife_enable 1") {
		t.Fatalf("enable did not restore bind: %q", body)
	}
	d = ReadDropKnives(csgo)
	if !d.Enabled || d.BindKey != "kp_1" || strings.Join(d.Selected, ",") != "500,503" {
		t.Fatalf("enabled state did not restore selection: %+v", d)
	}
}
