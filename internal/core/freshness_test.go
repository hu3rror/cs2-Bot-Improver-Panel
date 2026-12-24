package core

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func rewriteSameSizePreservingModTime(t *testing.T, path, oldContent, newContent string) {
	t.Helper()
	if len(oldContent) != len(newContent) {
		t.Fatalf("content lengths differ for %s: %d != %d", path, len(oldContent), len(newContent))
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	current, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(current) != oldContent {
		t.Fatalf("%s content = %q, want %q", path, current, oldContent)
	}
	if err := os.WriteFile(path, []byte(newContent), info.Mode().Perm()); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, info.ModTime(), info.ModTime()); err != nil {
		t.Fatal(err)
	}
}

func rewriteAllBotConfigsPreservingModTime(t *testing.T, csgo, oldContent, newContent string) {
	t.Helper()
	for _, name := range BotConfigs {
		rewriteSameSizePreservingModTime(t, filepath.Join(csgo, "cfg", name), oldContent, newContent)
	}
}

func TestFreshnessBotConfigCaches(t *testing.T) {
	t.Run("presets", func(t *testing.T) {
		csgo := makeCSGO(t)
		oldContent := readTestFile(t, filepath.Join(csgo, "cfg", BotConfigs[0]))
		newContent := strings.Replace(oldContent, "bot_aim head", "bot_aim body", 1)
		newContent = strings.Replace(newContent, "bot_nades more", "bot_nades less", 1)
		if got := ReadPresets(csgo); got.Aim != "head" || got.Nades != "more" {
			t.Fatalf("initial presets = %+v", got)
		}
		rewriteAllBotConfigsPreservingModTime(t, csgo, oldContent, newContent)
		if got := ReadPresets(csgo); got.Aim != "body" || got.Nades != "less" {
			t.Fatalf("updated presets = %+v", got)
		}
	})

	t.Run("rules", func(t *testing.T) {
		csgo := makeCSGO(t)
		oldContent := readTestFile(t, filepath.Join(csgo, "cfg", BotConfigs[0]))
		newContent := oldContent
		for _, replacement := range [][2]string{
			{"mp_overtime_enable 1", "mp_overtime_enable 0"},
			{"mp_friendlyfire 0", "mp_friendlyfire 1"},
			{"mp_solid_enemies 0", "mp_solid_enemies 1"},
			{"sv_enablebunnyhopping 0", "sv_enablebunnyhopping 1"},
			{"mp_c4timer 40", "mp_c4timer 60"},
			{"inferno_damage 20", "inferno_damage 40"},
		} {
			newContent = strings.Replace(newContent, replacement[0], replacement[1], 1)
		}
		initial := ReadRules(csgo)
		if !initial.Overtime || initial.FriendlyFire || initial.Boosting || initial.Bhop || initial.C4Timer != 40 || initial.MolotovMultiplier != 0.5 {
			t.Fatalf("initial rules = %+v", initial)
		}
		rewriteAllBotConfigsPreservingModTime(t, csgo, oldContent, newContent)
		got := ReadRules(csgo)
		if got.Overtime || !got.FriendlyFire || !got.Boosting || !got.Bhop || got.C4Timer != 60 || got.MolotovMultiplier != 1 {
			t.Fatalf("updated rules = %+v", got)
		}
	})

	t.Run("bot items", func(t *testing.T) {
		csgo := makeCSGO(t)
		oldContent := readTestFile(t, filepath.Join(csgo, "cfg", BotConfigs[0]))
		newContent := strings.Replace(oldContent, "bh_identity_mode player", "bh_identity_mode bot   ", 1)
		newContent = strings.Replace(newContent, "weapons 1", "weapons 0", 1)
		initial := ReadBotItems(csgo)
		if !initial.Profiles || !initial.Weapons {
			t.Fatalf("initial bot items = %+v", initial)
		}
		rewriteAllBotConfigsPreservingModTime(t, csgo, oldContent, newContent)
		got := ReadBotItems(csgo)
		if got.Profiles || got.Weapons {
			t.Fatalf("updated bot items = %+v", got)
		}
	})

	t.Run("drop knives", func(t *testing.T) {
		csgo := makeCSGO(t)
		oldContent := readTestFile(t, filepath.Join(csgo, "cfg", BotConfigs[0]))
		newContent := strings.Replace(oldContent, "subclass_create 500;subclass_create 503", "subclass_create 526;subclass_create 503", 1)
		newContent = strings.Replace(newContent, "mp_drop_knife_enable 1", "mp_drop_knife_enable 0", 1)
		initial := ReadDropKnives(csgo)
		if initial.Enabled != true || !reflect.DeepEqual(initial.Selected, []string{"500", "503"}) {
			t.Fatalf("initial drop knives = %+v", initial)
		}
		rewriteAllBotConfigsPreservingModTime(t, csgo, oldContent, newContent)
		got := ReadDropKnives(csgo)
		if got.Enabled || got.BindKey != `\` || !reflect.DeepEqual(got.Selected, []string{"503", "526"}) {
			t.Fatalf("updated drop knives = %+v", got)
		}
	})
}

func TestFreshnessDifficulty(t *testing.T) {
	csgo := filepath.Join(t.TempDir(), "game", "csgo")
	low := filepath.Join(csgo, "overrides", "Low", "botprofile.vpk")
	medium := filepath.Join(csgo, "overrides", "Medium", "botprofile.vpk")
	active := filepath.Join(csgo, "overrides", "botprofile.vpk")
	writeTestFile(t, low, "profile low1")
	writeTestFile(t, medium, "profile med1")
	writeTestFile(t, active, "profile low1")
	if info := ReadDifficulty(csgo); info.Current != "Low" || !info.ActivePresent {
		t.Fatalf("initial difficulty = %+v", info)
	}
	rewriteSameSizePreservingModTime(t, low, "profile low1", "profile low2")
	if info := ReadDifficulty(csgo); info.Current != "" {
		t.Fatalf("difficulty after source change = %+v", info)
	}
	rewriteSameSizePreservingModTime(t, active, "profile low1", "profile low2")
	if info := ReadDifficulty(csgo); info.Current != "Low" || !info.ActivePresent {
		t.Fatalf("difficulty after active change = %+v", info)
	}
}

func TestFreshnessMode(t *testing.T) {
	online := "SearchPaths\n{\n\tGame\tcsgo\n}\n"
	bots := "SearchPaths\n{\n\tGame\tcsgo/overrides/botprofile.vpk\n\tGame\tcsgo/addons/metamod\n\tGame\tcsgo\n}\n"
	width := len(bots)
	if len(online) > width {
		width = len(online)
	}
	pad := func(s string) string { return s + strings.Repeat(" ", width-len(s)) }
	online = pad(online)
	bots = pad(bots)

	csgo := filepath.Join(t.TempDir(), "game", "csgo")
	gameinfo := filepath.Join(csgo, "gameinfo.gi")
	writeTestFile(t, gameinfo, online)
	writeTestFile(t, filepath.Join(csgo, "backup", "Online", "gameinfo.gi"), online)
	writeTestFile(t, filepath.Join(csgo, "backup", "WithBots", "gameinfo.gi"), bots)
	if info := ReadMode(csgo, "online"); info.Current != "online" || !info.OnlinePresent || !info.BotsPresent {
		t.Fatalf("initial mode = %+v", info)
	}
	rewriteSameSizePreservingModTime(t, gameinfo, online, bots)
	if info := ReadMode(csgo, "bots"); info.Current != "bots" {
		t.Fatalf("mode after gameinfo change = %+v", info)
	}

	ambiguous := "SearchPaths\n{\n\tGame\tcsgo/overrides/botprofile.vpk\n\tGame\tcsgo\n}\n"
	botsBackup := strings.Replace(ambiguous, "csgo/overrides/botprofile.vpk", "csgo/addons/metamod"+strings.Repeat(" ", len("csgo/overrides/botprofile.vpk")-len("csgo/addons/metamod")), 1)
	backupOnline := filepath.Join(csgo, "backup", "Online", "gameinfo.gi")
	writeTestFile(t, gameinfo, ambiguous)
	writeTestFile(t, backupOnline, ambiguous)
	if info := ReadMode(csgo, "online"); info.Current != "online" {
		t.Fatalf("ambiguous mode = %+v", info)
	}
	rewriteSameSizePreservingModTime(t, backupOnline, ambiguous, botsBackup)
	if info := ReadMode(csgo, "online"); info.Current != "" {
		t.Fatalf("mode after backup change = %+v", info)
	}
}

func TestFreshnessCoreJSON(t *testing.T) {
	csgo := makeCSGO(t)
	corePath := filepath.Join(csgo, "addons", "counterstrikesharp", "configs", "core.json")
	oldContent := `{"FollowCS2ServerGuidelines": true}`
	newContent := `{"FollowCS2ServerGuidelines":false}`
	writeTestFile(t, corePath, oldContent)
	if items := ReadBotItems(csgo); !items.SkinsAvailable || items.Skins {
		t.Fatalf("initial skins = %+v", items)
	}
	rewriteSameSizePreservingModTime(t, corePath, oldContent, newContent)
	if items := ReadBotItems(csgo); !items.SkinsAvailable || !items.Skins {
		t.Fatalf("updated skins = %+v", items)
	}
}

func TestFreshnessDirectoryValidation(t *testing.T) {
	csgo := makeCSGO(t)
	addons := filepath.Join(csgo, "addons")
	writeTestFile(t, filepath.Join(addons, "existing.txt"), "x")
	info, err := os.Stat(addons)
	if err != nil {
		t.Fatal(err)
	}
	entry := CatalogEntry{Files: []CatalogFile{entryFileForTest(t, "addons/fresh.txt", []byte("fresh"))}}
	if report := ValidateFilesForEntry(csgo, entry); report.OK || len(report.Missing) != 1 {
		t.Fatalf("initial validation = %+v", report)
	}
	fresh := filepath.Join(addons, "fresh.txt")
	if err := os.WriteFile(fresh, []byte("fresh"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(addons, info.ModTime(), info.ModTime()); err != nil {
		t.Fatal(err)
	}
	if report := ValidateFilesForEntry(csgo, entry); !report.OK || report.Present != 1 {
		t.Fatalf("validation after add = %+v", report)
	}
	if err := os.Remove(fresh); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(addons, info.ModTime(), info.ModTime()); err != nil {
		t.Fatal(err)
	}
	if report := ValidateFilesForEntry(csgo, entry); report.OK || len(report.Missing) != 1 {
		t.Fatalf("validation after remove = %+v", report)
	}
}

func TestFreshnessInspectionMarkerDetection(t *testing.T) {
	csgo := writeTestCS2Tree(t)
	probe := Probe{Name: "server probe", Module: "server.dll", Pattern: "48 89 5C 24 ?"}
	writeModule(t, csgo, "server.dll", []byte{0x48, 0x89, 0x5C, 0x24, 0x08, 0x90, 0x90, 0x90})
	entry := inspectionTestEntry("v1.4.10", "27459479", "marker-v1", probe)
	catalog := testInspectionCatalog(t, entry)
	writeMarker(t, csgo, "marker-v1")
	if got := DetectInstalledPatch(csgo, catalog); got.State != InstalledStateInstalled || got.Tag != "v1.4.10" {
		t.Fatalf("initial installed = %+v", got)
	}
	if got := InspectUpstreamPatch(csgo, catalog); !got.Verified || got.Installed.State != InstalledStateInstalled {
		t.Fatalf("initial inspection = %+v", got.Installed)
	}

	markerPath := filepath.Join(csgo, "addons", "marker.dll")
	rewriteSameSizePreservingModTime(t, markerPath, "marker-v1", "marker-v2")
	if got := DetectInstalledPatch(csgo, catalog); got.State != InstalledStateUnknown || got.Tag != "" {
		t.Fatalf("changed marker installed = %+v", got)
	}
	if got := InspectUpstreamPatch(csgo, catalog); got.Verified || got.Installed.State == InstalledStateInstalled {
		t.Fatalf("changed marker inspection = %+v", got.Installed)
	}

	if err := os.Remove(markerPath); err != nil {
		t.Fatal(err)
	}
	if got := DetectInstalledPatch(csgo, catalog); got.State != InstalledStateNotInstalled || got.Tag != "" {
		t.Fatalf("removed marker installed = %+v", got)
	}
	info, err := os.Stat(csgo)
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, markerPath, "marker-v1")
	if err := os.Chtimes(markerPath, info.ModTime(), info.ModTime()); err != nil {
		t.Fatal(err)
	}
	if got := DetectInstalledPatch(csgo, catalog); got.State != InstalledStateInstalled {
		t.Fatalf("restored marker installed = %+v", got)
	}
	rewriteSameSizePreservingModTime(t, markerPath, "marker-v1", "marker-v2")
	if got := DetectInstalledPatch(csgo, catalog); got.State != InstalledStateUnknown {
		t.Fatalf("recreated changed marker installed = %+v", got)
	}
}

func TestFreshnessConfigReadFailureInvalidatesCache(t *testing.T) {
	csgo := makeCSGO(t)
	cfgPath := filepath.Join(csgo, "cfg", BotConfigs[0])
	writeTestFile(t, cfgPath, "bot_aim head\n")
	info, err := os.Stat(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if got := ReadPresets(csgo); got.Aim != "head" {
		t.Fatalf("initial presets = %+v", got)
	}
	if err := os.Remove(cfgPath); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(cfgPath, 0o755); err != nil {
		t.Fatal(err)
	}
	if got := ReadPresets(csgo); got.Aim != "mixed" {
		t.Fatalf("presets during read failure = %+v", got)
	}
	if err := os.Remove(cfgPath); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfgPath, []byte("bot_aim body\n"), info.Mode().Perm()); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(cfgPath, info.ModTime(), info.ModTime()); err != nil {
		t.Fatal(err)
	}
	if got := ReadPresets(csgo); got.Aim != "body" {
		t.Fatalf("presets after restore = %+v", got)
	}
}

func TestFreshnessReadFailureInvalidatesOtherCaches(t *testing.T) {
	t.Run("directory", func(t *testing.T) {
		csgo := makeCSGO(t)
		addons := filepath.Join(csgo, "addons")
		writeTestFile(t, filepath.Join(addons, "fresh.txt"), "fresh")
		info, err := os.Stat(addons)
		if err != nil {
			t.Fatal(err)
		}
		entry := CatalogEntry{Files: []CatalogFile{entryFileForTest(t, "addons/fresh.txt", []byte("fresh"))}}
		if report := ValidateFilesForEntry(csgo, entry); !report.OK {
			t.Fatalf("initial validation = %+v", report)
		}
		if err := os.RemoveAll(addons); err != nil {
			t.Fatal(err)
		}
		if report := ValidateFilesForEntry(csgo, entry); report.OK || len(report.Missing) != 1 {
			t.Fatalf("validation after delete = %+v", report)
		}
		if err := os.Mkdir(addons, info.Mode().Perm()); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(addons, info.ModTime(), info.ModTime()); err != nil {
			t.Fatal(err)
		}
		if report := ValidateFilesForEntry(csgo, entry); report.OK || len(report.Missing) != 1 {
			t.Fatalf("validation after recreate = %+v", report)
		}
	})

	t.Run("difficulty", func(t *testing.T) {
		csgo := filepath.Join(t.TempDir(), "game", "csgo")
		low := filepath.Join(csgo, "overrides", "Low", "botprofile.vpk")
		medium := filepath.Join(csgo, "overrides", "Medium", "botprofile.vpk")
		active := filepath.Join(csgo, "overrides", "botprofile.vpk")
		writeTestFile(t, low, "profile low1")
		writeTestFile(t, medium, "profile med1")
		writeTestFile(t, active, "profile low1")
		if info := ReadDifficulty(csgo); info.Current != "Low" || !info.ActivePresent {
			t.Fatalf("initial difficulty = %+v", info)
		}
		activeInfo, err := os.Stat(active)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Remove(active); err != nil {
			t.Fatal(err)
		}
		if info := ReadDifficulty(csgo); info.ActivePresent {
			t.Fatalf("difficulty after delete = %+v", info)
		}
		if err := os.WriteFile(active, []byte("profile med1"), activeInfo.Mode().Perm()); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(active, activeInfo.ModTime(), activeInfo.ModTime()); err != nil {
			t.Fatal(err)
		}
		if info := ReadDifficulty(csgo); info.Current != "Medium" {
			t.Fatalf("difficulty after recreate = %+v", info)
		}
	})

	t.Run("core json", func(t *testing.T) {
		csgo := makeCSGO(t)
		corePath := filepath.Join(csgo, "addons", "counterstrikesharp", "configs", "core.json")
		oldContent := `{"FollowCS2ServerGuidelines": true}`
		newContent := `{"FollowCS2ServerGuidelines":false}`
		writeTestFile(t, corePath, oldContent)
		if items := ReadBotItems(csgo); !items.SkinsAvailable || items.Skins {
			t.Fatalf("initial skins = %+v", items)
		}
		info, err := os.Stat(corePath)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.Remove(corePath); err != nil {
			t.Fatal(err)
		}
		if items := ReadBotItems(csgo); items.SkinsAvailable {
			t.Fatalf("skins after delete = %+v", items)
		}
		if err := os.WriteFile(corePath, []byte(newContent), info.Mode().Perm()); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(corePath, info.ModTime(), info.ModTime()); err != nil {
			t.Fatal(err)
		}
		if items := ReadBotItems(csgo); !items.SkinsAvailable || !items.Skins {
			t.Fatalf("skins after recreate = %+v", items)
		}
	})
}
