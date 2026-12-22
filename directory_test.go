package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

func isolateSteamEnv(t *testing.T) string {
	t.Helper()
	requireIsolatedSteam(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("ProgramFiles", filepath.Join(home, "program-files"))
	t.Setenv("ProgramFiles(x86)", filepath.Join(home, "program-files-x86"))
	return home
}

func fakeSteamRoot(t *testing.T, home string) string {
	t.Helper()
	switch runtime.GOOS {
	case "windows":
		return filepath.Join(home, "program-files-x86", "Steam")
	case "darwin":
		return filepath.Join(home, "Library", "Application Support", "Steam")
	default:
		return filepath.Join(home, ".steam", "steam")
	}
}

func makeCS2Install(t *testing.T, csgo string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(csgo, "cfg"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(csgo, "gameinfo.gi"), []byte("Game\tcsgo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return csgo
}

func makeSteamCS2Install(t *testing.T, steamRoot string) string {
	t.Helper()
	return makeCS2Install(t, filepath.Join(steamRoot, "steamapps", "common", "Counter-Strike Global Offensive", "game", "csgo"))
}

func openSettingsPage(t *testing.T, a *App) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(a.view, 980, 1000)
	tt.Frame()
	if err := tt.Click(a.T("set.title")); err != nil {
		t.Fatalf("click Settings: %v", err)
	}
	tt.Frame()
	return tt
}

func TestSettingsDirectoryWithoutAutoDetect(t *testing.T) {
	t.Run("candidates exclude selected path", func(t *testing.T) {
		isolateSteamEnv(t)
		candidateA := makeCS2Install(t, filepath.Join(t.TempDir(), "a", "game", "csgo"))
		candidateB := makeCS2Install(t, filepath.Join(t.TempDir(), "b", "game", "csgo"))
		cfgPath := filepath.Join(t.TempDir(), "config.json")
		cfg := core.DefaultConfig()
		cfg.FirstRunDone = true
		cfg.CSGOPath = candidateA
		cfg.CustomPaths = []string{candidateA, candidateB}
		if err := core.SaveConfig(cfgPath, cfg); err != nil {
			t.Fatal(err)
		}
		a := newApp(cfgPath, cfg)
		a.refresh(true)
		tt := openSettingsPage(t, a)
		if tt.HasText("Auto-detect") {
			t.Fatalf("Auto-detect still rendered: %v", tt.Texts())
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "Auto-detect"); ok {
			t.Fatalf("Auto-detect button still accessible: %v", tt.Texts())
		}
		if !tt.HasText(candidateA) {
			t.Fatalf("selected path missing: %v", tt.Texts())
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, candidateA); ok {
			t.Fatalf("selected candidate still shown as button: %v", tt.Texts())
		}
		if !tt.HasText(a.T("dir.candidates")) {
			t.Fatalf("multi-candidate hint missing: %v", tt.Texts())
		}
		for _, label := range []string{a.T("settings.choose"), a.T("settings.open"), candidateB} {
			if _, ok := tt.AccessByRole(ui.RoleButton, label); !ok {
				t.Fatalf("%q button missing: %v", label, tt.Texts())
			}
		}
		if info, _ := tt.AccessByRole(ui.RoleButton, a.T("settings.open")); info.Disabled {
			t.Fatal("Open folder should be enabled for the valid selected path")
		}
	})

	t.Run("directory hints stay out of status bar", func(t *testing.T) {
		isolateSteamEnv(t)
		cfg := core.DefaultConfig()
		cfg.FirstRunDone = true
		a := newApp(filepath.Join(t.TempDir(), "config.json"), cfg)
		a.refresh(true)
		tt := openSettingsPage(t, a)
		if tt.HasText("Auto-detect") {
			t.Fatalf("Auto-detect still rendered: %v", tt.Texts())
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "Auto-detect"); ok {
			t.Fatalf("Auto-detect button still accessible: %v", tt.Texts())
		}
		if tt.HasText("Steam not found") {
			t.Fatalf("directory hint still shown in status bar: %v", tt.Texts())
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, a.T("settings.choose")); !ok {
			t.Fatalf("Choose folder button missing: %v", tt.Texts())
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, a.T("settings.open")); !ok {
			t.Fatalf("Open folder button missing: %v", tt.Texts())
		}
	})
}

func TestFirstRunAutoDetectionPersistsPath(t *testing.T) {
	isolateSteamEnv(t)
	csgo := makeCS2Install(t, filepath.Join(t.TempDir(), "custom", "game", "csgo"))
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	cfg := core.DefaultConfig()
	cfg.FirstRunDone = false
	cfg.CustomPaths = []string{csgo}
	a := newApp(cfgPath, cfg)
	a.refresh(true)
	saved, err := core.LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if saved.CSGOPath != csgo {
		t.Fatalf("saved csgo path = %q, want %q", saved.CSGOPath, csgo)
	}
}

func TestFullRefreshPersistsAutoDetectedPathAndPreservesSettings(t *testing.T) {
	isolateSteamEnv(t)
	csgo := makeCS2Install(t, filepath.Join(t.TempDir(), "custom", "game", "csgo"))
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	cfg := core.DefaultConfig()
	cfg.Language = "schinese"
	cfg.Mode = "online"
	cfg.Difficulty = "High"
	cfg.Aim = "head"
	cfg.Nades = "less"
	cfg.BotItems.Skins = false
	cfg.Rules.Overtime = false
	cfg.DropKnifeBind = "p"
	cfg.DropKnivesEnabled = false
	cfg.FirstRunDone = true
	cfg.CustomPaths = []string{csgo}
	if err := core.SaveConfig(cfgPath, cfg); err != nil {
		t.Fatal(err)
	}
	a := newApp(cfgPath, cfg)
	a.refresh(true)
	if got := a.csgo.Get(); got != csgo {
		t.Fatalf("selected path = %q, want %q", got, csgo)
	}
	saved, err := core.LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if saved.CSGOPath != csgo {
		t.Fatalf("saved csgo path = %q, want %q", saved.CSGOPath, csgo)
	}
	if requested := []string{saved.Language, saved.Mode, saved.Difficulty, saved.Aim, saved.Nades, saved.DropKnifeBind}; strings.Join(requested, ",") != "schinese,online,High,head,less,p" {
		t.Fatalf("unrelated settings changed: language=%q mode=%q difficulty=%q aim=%q nades=%q bind=%q",
			saved.Language, saved.Mode, saved.Difficulty, saved.Aim, saved.Nades, saved.DropKnifeBind)
	}
	if saved.BotItems.Skins || saved.Rules.Overtime || saved.DropKnivesEnabled {
		t.Fatalf("unrelated toggles changed: %+v %+v %v", saved.BotItems, saved.Rules, saved.DropKnivesEnabled)
	}
	if len(saved.CustomPaths) != 1 || saved.CustomPaths[0] != csgo {
		t.Fatalf("custom paths changed: %v", saved.CustomPaths)
	}
}

func TestSettingsListsCandidatesAndSelectionPersists(t *testing.T) {
	isolateSteamEnv(t)
	candidateA := makeCS2Install(t, filepath.Join(t.TempDir(), "a", "game", "csgo"))
	candidateB := makeCS2Install(t, filepath.Join(t.TempDir(), "b", "game", "csgo"))
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	cfg := core.DefaultConfig()
	cfg.Language = "schinese"
	cfg.Mode = "online"
	cfg.Difficulty = "High"
	cfg.Aim = "head"
	cfg.Nades = "less"
	cfg.BotItems.Skins = false
	cfg.Rules.Overtime = false
	cfg.DropKnifeBind = "p"
	cfg.DropKnivesEnabled = false
	cfg.FirstRunDone = true
	cfg.CSGOPath = candidateA
	cfg.CustomPaths = []string{candidateA, candidateB}
	if err := core.SaveConfig(cfgPath, cfg); err != nil {
		t.Fatal(err)
	}
	a := newApp(cfgPath, cfg)
	a.refresh(true)
	tt := openSettingsPage(t, a)
	if !tt.HasText(candidateA) || !tt.HasText(candidateB) {
		t.Fatalf("candidate paths not listed in Settings: %v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, candidateA); ok {
		t.Fatalf("selected candidate still shown as button: %v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, candidateB); !ok {
		t.Fatalf("unselected candidate button missing: %v", tt.Texts())
	}
	if err := tt.Click(candidateB); err != nil {
		t.Fatalf("click candidate %s: %v", candidateB, err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, candidateA); !ok {
		t.Fatalf("previous candidate button missing after switch: %v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, candidateB); ok {
		t.Fatalf("newly selected candidate still shown as button: %v", tt.Texts())
	}
	if got := a.csgo.Get(); got != candidateB {
		t.Fatalf("selected path = %q, want %q", got, candidateB)
	}
	saved, err := core.LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if saved.CSGOPath != candidateB {
		t.Fatalf("saved csgo path = %q, want %q", saved.CSGOPath, candidateB)
	}
	if got := strings.Join([]string{saved.Language, saved.Mode, saved.Difficulty, saved.Aim, saved.Nades, saved.DropKnifeBind}, ","); got != "schinese,online,High,head,less,p" {
		t.Fatalf("unrelated settings changed: %s", got)
	}
	if saved.BotItems.Skins || saved.Rules.Overtime || saved.DropKnivesEnabled {
		t.Fatalf("unrelated toggles changed: %+v %+v %v", saved.BotItems, saved.Rules, saved.DropKnivesEnabled)
	}
	if len(saved.CustomPaths) != 2 {
		t.Fatalf("custom paths changed: %v", saved.CustomPaths)
	}
}

func TestSettingsDoesNotRepeatDirectoryHints(t *testing.T) {
	isolateSteamEnv(t)
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	cfg := core.DefaultConfig()
	cfg.FirstRunDone = true
	a := newApp(cfgPath, cfg)
	a.refresh(true)
	tt := openSettingsPage(t, a)
	if !tt.HasText("Installation") {
		t.Fatalf("Settings page not shown: %v", tt.Texts())
	}
	if !tt.HasText(a.T("settings.noFolder")) {
		t.Fatalf("no-folder placeholder missing: %v", tt.Texts())
	}
	if tt.HasText("Steam not found") {
		t.Fatalf("directory hint still shown: %v", tt.Texts())
	}
	info, ok := tt.AccessByRole(ui.RoleButton, "Open folder")
	if !ok {
		t.Fatalf("Open folder button missing: %v", tt.Texts())
	}
	if !info.Disabled {
		t.Fatal("Open folder should be disabled when no valid path exists")
	}
}

func TestSettingsDoesNotRepeatNoCSGOHintWhenSteamExists(t *testing.T) {
	home := isolateSteamEnv(t)
	if err := os.MkdirAll(fakeSteamRoot(t, home), 0o755); err != nil {
		t.Fatal(err)
	}
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	cfg := core.DefaultConfig()
	cfg.FirstRunDone = true
	a := newApp(cfgPath, cfg)
	a.refresh(true)
	tt := openSettingsPage(t, a)
	if tt.HasText("Steam not found") {
		t.Fatalf("Steam-not-found status shown although Steam root exists: %v", tt.Texts())
	}
	if !tt.HasText(a.T("settings.noFolder")) {
		t.Fatalf("no-folder placeholder missing: %v", tt.Texts())
	}
	if tt.HasText("game/csgo not located") {
		t.Fatalf("directory hint still shown: %v", tt.Texts())
	}
}

func TestPeriodicRefreshInvalidatesAndRestoresDirectory(t *testing.T) {
	isolateSteamEnv(t)
	csgo := makeCS2Install(t, filepath.Join(t.TempDir(), "custom", "game", "csgo"))
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	cfg := core.DefaultConfig()
	cfg.FirstRunDone = true
	cfg.CSGOPath = csgo
	cfg.CustomPaths = []string{csgo}
	if err := core.SaveConfig(cfgPath, cfg); err != nil {
		t.Fatal(err)
	}
	a := newApp(cfgPath, cfg)
	a.refresh(true)
	if !a.dirValid(a.csgo.Get()) {
		t.Fatal("configured directory should be valid before moving")
	}
	tt := ui.NewTester(a.view, 980, 800)
	tt.Frame()
	moved := csgo + ".moved"
	if err := os.Rename(csgo, moved); err != nil {
		t.Fatal(err)
	}
	a.refresh(false)
	if got := a.csgo.Get(); got != "" {
		t.Fatalf("selected path after invalidation = %q, want empty", got)
	}
	if a.dirValid(a.csgo.Get()) {
		t.Fatal("directory should be invalid after moving")
	}
	if got := a.notice.Get(); got != a.T("notice.invalidDir") {
		t.Fatalf("notice after moving = %q, want invalid directory notice", got)
	}
	if got := a.files.Get().Total; got != 0 {
		t.Fatalf("files report total after invalidation = %d, want 0", got)
	}
	tt.Frame()
	if !tt.HasText("The configured CS2 directory is not valid.") {
		t.Fatalf("invalid directory notice not shown: %v", tt.Texts())
	}
	if err := tt.Click("Panel settings"); err != nil {
		t.Fatalf("click Settings: %v", err)
	}
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleButton, "Open folder")
	if !ok {
		t.Fatalf("Open folder button missing: %v", tt.Texts())
	}
	if !info.Disabled {
		t.Fatal("Open folder should be disabled after selected folder becomes invalid")
	}

	if err := os.Rename(moved, csgo); err != nil {
		t.Fatal(err)
	}
	a.refresh(false)
	if got := a.csgo.Get(); got != csgo {
		t.Fatalf("selected path after restore = %q, want %q", got, csgo)
	}
	if !a.dirValid(a.csgo.Get()) {
		t.Fatal("directory should be valid after restore")
	}
	d := a.dir.Get()
	if !d.Valid || len(d.Candidates) != 1 || d.Candidates[0] != csgo {
		t.Fatalf("directory detection after restore = %+v", d)
	}
	if got := a.notice.Get(); got == a.T("notice.invalidDir") {
		t.Fatalf("invalid directory notice stayed after restore: %q", got)
	}
}
