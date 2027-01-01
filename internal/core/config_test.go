package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadConfigMergesOldPartialConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	old := `{
  "language": "schinese",
  "difficulty": "High",
  "mode": "online",
  "aim": "head",
  "nades": "less",
  "bot_items": {"profiles": false, "agents": true, "music": false, "skins": true},
  "drop_knife_subclasses": [500, 503],
  "first_run_done": true
}`
	if err := os.WriteFile(path, []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.BotItems.Profiles || !cfg.BotItems.Agents || cfg.BotItems.Music {
		t.Fatalf("explicit bot items lost: %+v", cfg.BotItems)
	}
	if !cfg.BotItems.Weapons || !cfg.BotItems.Knives || !cfg.BotItems.Gloves || !cfg.BotItems.Stickers || !cfg.BotItems.Charms {
		t.Fatalf("new bot items should default true: %+v", cfg.BotItems)
	}
	if !cfg.Rules.Overtime || cfg.Rules.C4Timer != 50 || cfg.Rules.MolotovMultiplier != 0.5 {
		t.Fatalf("rules should default: %+v", cfg.Rules)
	}
	if len(cfg.DropKnifeSubclasses) != 2 || cfg.DropKnifeSubclasses[0] != "500" || cfg.DropKnifeSubclasses[1] != "503" {
		t.Fatalf("numeric subclass ids not migrated: %#v", cfg.DropKnifeSubclasses)
	}
}

func TestLoadConfigRejectsUnknownPresets(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte(`{"aim":"nope","nades":"nope","difficulty":"nope"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Aim != "mixed" || cfg.Nades != "normal" || cfg.Difficulty != "Medium" {
		t.Fatalf("invalid presets not normalized: %+v", cfg)
	}
}

func TestSkinsConfigDefaultAndPreserved(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"bot_items":{"profiles":false}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.BotItems.Skins {
		t.Fatalf("missing skins should default true: %+v", cfg.BotItems)
	}
	if err := os.WriteFile(path, []byte(`{"bot_items":{"skins":false}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err = LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.BotItems.Skins {
		t.Fatalf("explicit skins lost: %+v", cfg.BotItems)
	}
}

func TestDefaultConfigInsecureMatchesMode(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.Mode != "bots" || !cfg.Insecure {
		t.Fatalf("default mode/insecure = %q/%v", cfg.Mode, cfg.Insecure)
	}
}

func TestLoadConfigDerivesInsecureFromMode(t *testing.T) {
	cases := []struct {
		name     string
		raw      string
		wantMode string
		want     bool
	}{
		{"bots missing insecure", `{"mode":"bots"}`, "bots", true},
		{"bots false insecure", `{"mode":"bots","insecure":false}`, "bots", true},
		{"online true insecure", `{"mode":"online","insecure":true}`, "online", false},
		{"online missing insecure", `{"mode":"online"}`, "online", false},
		{"invalid mode falls back to bots", `{"mode":"nope","insecure":false}`, "bots", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.json")
			if err := os.WriteFile(path, []byte(tc.raw), 0o644); err != nil {
				t.Fatal(err)
			}
			cfg, err := LoadConfig(path)
			if err != nil {
				t.Fatal(err)
			}
			if cfg.Mode != tc.wantMode || cfg.Insecure != tc.want {
				t.Fatalf("cfg mode/insecure = %q/%v, want %q/%v", cfg.Mode, cfg.Insecure, tc.wantMode, tc.want)
			}
		})
	}
}

func TestLoadConfigSanitizesPendingModeTarget(t *testing.T) {
	cases := []struct {
		name       string
		raw        string
		wantMode   bool
		wantTarget string
	}{
		{"valid target kept", `{"pending":{"mode":true,"mode_target":"online"}}`, true, "online"},
		{"invalid target cleared", `{"pending":{"mode":true,"mode_target":"surf"}}`, true, ""},
		{"target without pending mode cleared", `{"pending":{"mode":false,"mode_target":"online"}}`, false, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.json")
			if err := os.WriteFile(path, []byte(tc.raw), 0o644); err != nil {
				t.Fatal(err)
			}
			cfg, err := LoadConfig(path)
			if err != nil {
				t.Fatal(err)
			}
			if cfg.Pending.Mode != tc.wantMode || cfg.Pending.ModeTarget != tc.wantTarget {
				t.Fatalf("pending mode = %v target = %q, want %v/%q", cfg.Pending.Mode, cfg.Pending.ModeTarget, tc.wantMode, tc.wantTarget)
			}
		})
	}
}

func TestSaveConfigDerivesInsecureFromMode(t *testing.T) {
	cases := []struct {
		name     string
		mode     string
		insecure bool
		wantText string
	}{
		{"bots saves true", "bots", false, `"insecure": true`},
		{"online saves false", "online", true, `"insecure": false`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.json")
			cfg := DefaultConfig()
			cfg.Mode = tc.mode
			cfg.Insecure = tc.insecure
			if err := SaveConfig(path, cfg); err != nil {
				t.Fatal(err)
			}
			body, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(body), tc.wantText) {
				t.Fatalf("saved config missing %s: %s", tc.wantText, body)
			}
		})
	}
}

func TestMigrateConfigCopiesOldConfigWithoutModifyingOldDirectory(t *testing.T) {
	dir := t.TempDir()
	oldPath := filepath.Join(dir, "com.cs2botimprover.panel", "config.json")
	if err := os.MkdirAll(filepath.Dir(oldPath), 0o755); err != nil {
		t.Fatal(err)
	}
	oldContent := `{"language":"schinese"}` + "\n"
	if err := os.WriteFile(oldPath, []byte(oldContent), 0o644); err != nil {
		t.Fatal(err)
	}
	newPath := filepath.Join(dir, "cs2bi-panel", "config.json")
	if err := MigrateConfig(oldPath, newPath); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(newPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != oldContent {
		t.Fatalf("new config = %q, want %q", got, oldContent)
	}
	if old, err := os.ReadFile(oldPath); err != nil || string(old) != oldContent {
		t.Fatalf("old config changed: %q, %v", old, err)
	}
	if entries, err := os.ReadDir(filepath.Dir(oldPath)); err != nil || len(entries) != 1 {
		t.Fatalf("old directory entries = %v, %v", entries, err)
	}
	if err := os.WriteFile(newPath, []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := MigrateConfig(oldPath, newPath); err != nil {
		t.Fatal(err)
	}
	if existing, err := os.ReadFile(newPath); err != nil || string(existing) != "new" {
		t.Fatalf("existing new config overwritten: %q, %v", existing, err)
	}
}

func TestConfigAppearanceDefaultsAndPersists(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{"missing", `{}`, AppearanceSystem},
		{"invalid", `{"appearance":"sepia"}`, AppearanceSystem},
		{"light", `{"appearance":"light"}`, AppearanceLight},
		{"dark", `{"appearance":"dark"}`, AppearanceDark},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.json")
			if err := os.WriteFile(path, []byte(tc.raw), 0o644); err != nil {
				t.Fatal(err)
			}
			cfg, err := LoadConfig(path)
			if err != nil {
				t.Fatal(err)
			}
			if cfg.Appearance != tc.want {
				t.Fatalf("appearance = %q, want %q", cfg.Appearance, tc.want)
			}
		})
	}
	path := filepath.Join(t.TempDir(), "config.json")
	cfg := DefaultConfig()
	cfg.Appearance = AppearanceDark
	if err := SaveConfig(path, cfg); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Appearance != AppearanceDark {
		t.Fatalf("saved appearance = %q, want %q", loaded.Appearance, AppearanceDark)
	}
}

func TestHideOnLaunchDefaultsOnAndPreservesExplicitOff(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.HideOnLaunch {
		t.Fatal("missing hide_on_launch should default on")
	}
	if err := os.WriteFile(path, []byte(`{"hide_on_launch":false}`), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err = LoadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HideOnLaunch {
		t.Fatal("explicit hide_on_launch=false lost")
	}
	if !DefaultConfig().HideOnLaunch {
		t.Fatal("DefaultConfig HideOnLaunch should be true")
	}
}
