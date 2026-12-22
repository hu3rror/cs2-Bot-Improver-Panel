package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

func difficultyCSGO(t *testing.T, gameinfo string) string {
	t.Helper()
	csgo := filepath.Join(t.TempDir(), "game", "csgo")
	if err := os.MkdirAll(filepath.Join(csgo, "cfg"), 0o755); err != nil {
		t.Fatal(err)
	}
	if gameinfo == "" {
		if err := os.WriteFile(filepath.Join(csgo, "pak01_dir.vpk"), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	} else if err := os.WriteFile(filepath.Join(csgo, "gameinfo.gi"), []byte(gameinfo), 0o644); err != nil {
		t.Fatal(err)
	}
	return csgo
}

func writeDifficultyOverride(t *testing.T, csgo, level, content string) {
	t.Helper()
	dir := filepath.Join(csgo, "overrides", level)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "botprofile.vpk"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func difficultyTestApp(t *testing.T, csgo string, mode, diff string) (string, *App) {
	t.Helper()
	requireIsolatedSteam(t)
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	cfg := core.DefaultConfig()
	cfg.FirstRunDone = true
	cfg.CSGOPath = csgo
	cfg.SetMode(mode)
	cfg.Difficulty = diff
	if err := core.SaveConfig(cfgPath, cfg); err != nil {
		t.Fatal(err)
	}
	return cfgPath, newApp(cfgPath, cfg)
}

func TestModeFallbackSelectionUsesConfiguredMode(t *testing.T) {
	cases := []struct {
		name     string
		gameinfo string
		mode     string
		want     string
	}{
		{"missing bots", "", "bots", "Play against bots"},
		{"missing online", "", "online", "Online play"},
		{"unknown bots", "SearchPaths\n{\n\tGame\tcsgo/overrides/botprofile.vpk\n}\n", "bots", "Play against bots"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			csgo := difficultyCSGO(t, tc.gameinfo)
			cfgPath, a := difficultyTestApp(t, csgo, tc.mode, "Medium")
			beforeCfg, err := os.ReadFile(cfgPath)
			if err != nil {
				t.Fatal(err)
			}
			a.refresh(true)
			afterCfg, err := os.ReadFile(cfgPath)
			if err != nil {
				t.Fatal(err)
			}
			if string(afterCfg) != string(beforeCfg) {
				t.Fatalf("fallback changed config:\n%s", afterCfg)
			}
			if tc.gameinfo == "" {
				if _, err := os.Stat(filepath.Join(csgo, "gameinfo.gi")); !os.IsNotExist(err) {
					t.Fatalf("fallback created gameinfo.gi: %v", err)
				}
			}
			tt := ui.NewTester(a.view, 980, 700)
			tt.Frame()
			info, ok := tt.AccessByRole(ui.RoleRadio, tc.want)
			if !ok || !info.Checked {
				t.Fatalf("selected mode = %+v, want %s", info, tc.want)
			}
			if got := a.modeStatus(); got != "red" {
				t.Fatalf("modeStatus = %q, want red", got)
			}
		})
	}
}

func TestDifficultyFallbackSelectionAndAvailability(t *testing.T) {
	t.Run("missing active leaves no level selected", func(t *testing.T) {
		csgo := difficultyCSGO(t, "Game\tcsgo\n")
		writeDifficultyOverride(t, csgo, "Low", "low")
		writeDifficultyOverride(t, csgo, "High", "high")
		cfgPath, a := difficultyTestApp(t, csgo, "online", "High")
		beforeCfg, err := os.ReadFile(cfgPath)
		if err != nil {
			t.Fatal(err)
		}
		a.refresh(true)
		afterCfg, err := os.ReadFile(cfgPath)
		if err != nil {
			t.Fatal(err)
		}
		if string(afterCfg) != string(beforeCfg) {
			t.Fatalf("fallback changed config:\n%s", afterCfg)
		}
		if _, err := os.Stat(filepath.Join(csgo, "overrides", "botprofile.vpk")); !os.IsNotExist(err) {
			t.Fatalf("fallback created active profile: %v", err)
		}
		tt := ui.NewTester(a.view, 980, 700)
		tt.Frame()
		info, ok := tt.AccessByRole(ui.RoleRadio, "High")
		if !ok || info.Checked || info.Disabled {
			t.Fatalf("High radio = %+v, want enabled and unselected", info)
		}
		if got := a.diffStatus(); got != "red" {
			t.Fatalf("diffStatus = %q, want red", got)
		}
	})

	t.Run("hash mismatched active leaves no level selected", func(t *testing.T) {
		csgo := difficultyCSGO(t, "Game\tcsgo\n")
		writeDifficultyOverride(t, csgo, "High", "high")
		if err := os.MkdirAll(filepath.Join(csgo, "overrides"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(csgo, "overrides", "botprofile.vpk"), []byte("stale"), 0o644); err != nil {
			t.Fatal(err)
		}
		_, a := difficultyTestApp(t, csgo, "online", "High")
		a.refresh(true)
		tt := ui.NewTester(a.view, 980, 700)
		tt.Frame()
		info, ok := tt.AccessByRole(ui.RoleRadio, "High")
		if !ok || info.Checked || info.Disabled {
			t.Fatalf("High radio = %+v, want enabled and unselected", info)
		}
		if got := a.diffStatus(); got != "red" {
			t.Fatalf("diffStatus = %q, want red", got)
		}
	})

	t.Run("no overrides disables difficulty", func(t *testing.T) {
		csgo := difficultyCSGO(t, "Game\tcsgo\n")
		_, a := difficultyTestApp(t, csgo, "online", "High")
		a.refresh(true)
		tt := ui.NewTester(a.view, 980, 700)
		tt.Frame()
		info, ok := tt.AccessByRole(ui.RoleRadio, "High")
		if !ok || !info.Disabled {
			t.Fatalf("High radio = %+v, want disabled", info)
		}
	})
}

func TestSelectingAvailableDifficultyRebuildsActiveProfile(t *testing.T) {
	csgo := difficultyCSGO(t, "Game\tcsgo\n")
	writeDifficultyOverride(t, csgo, "Low", "low")
	writeDifficultyOverride(t, csgo, "High", "high")
	cfgPath, a := difficultyTestApp(t, csgo, "online", "High")
	a.refresh(true)
	tt := ui.NewTester(a.view, 980, 700)
	tt.Frame()
	if err := tt.Click("Low"); err != nil {
		t.Fatalf("click Low: %v", err)
	}
	tt.Frame()
	active, err := os.ReadFile(filepath.Join(csgo, "overrides", "botprofile.vpk"))
	if err != nil {
		t.Fatal(err)
	}
	if string(active) != "low" {
		t.Fatalf("active profile = %q, want low", active)
	}
	saved, err := core.LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Difficulty != "Low" {
		t.Fatalf("saved difficulty = %q, want Low", saved.Difficulty)
	}
	if got := a.diffStatus(); got != "green" {
		t.Fatalf("diffStatus = %q, want green", got)
	}
}

func TestSelectingRememberedDifficultyRebuildsActiveProfile(t *testing.T) {
	csgo := difficultyCSGO(t, "Game\tcsgo\n")
	writeDifficultyOverride(t, csgo, "High", "high")
	cfgPath, a := difficultyTestApp(t, csgo, "online", "High")
	a.refresh(true)
	tt := ui.NewTester(a.view, 980, 700)
	tt.Frame()
	if err := tt.Click("High"); err != nil {
		t.Fatalf("click High: %v", err)
	}
	tt.Frame()
	active, err := os.ReadFile(filepath.Join(csgo, "overrides", "botprofile.vpk"))
	if err != nil {
		t.Fatal(err)
	}
	if string(active) != "high" {
		t.Fatalf("active profile = %q, want high", active)
	}
	saved, err := core.LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Difficulty != "High" {
		t.Fatalf("saved difficulty = %q, want High", saved.Difficulty)
	}
	if got := a.diffStatus(); got != "green" {
		t.Fatalf("diffStatus = %q, want green", got)
	}
}

func TestSelectingUnavailableDifficultyShowsErrorDialog(t *testing.T) {
	csgo := difficultyCSGO(t, "Game\tcsgo\n")
	writeDifficultyOverride(t, csgo, "Low", "low")
	cfgPath, a := difficultyTestApp(t, csgo, "online", "High")
	beforeCfg, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	a.refresh(true)
	tt := ui.NewTester(a.view, 980, 700)
	tt.Frame()
	if err := tt.Click("High"); err != nil {
		t.Fatalf("click High: %v", err)
	}
	tt.Frame()
	if !tt.HasText("E1005") {
		t.Fatalf("difficulty failure not reported: %v", tt.Texts())
	}
	if got := a.diffStatus(); got != "red" {
		t.Fatalf("diffStatus = %q, want red", got)
	}
	afterCfg, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(afterCfg) != string(beforeCfg) {
		t.Fatalf("failed difficulty selection changed config:\n%s", afterCfg)
	}
}
