package core

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

const (
	ConfigVersion    = 1
	AppearanceSystem = "system"
	AppearanceLight  = "light"
	AppearanceDark   = "dark"
)

var AppearanceValues = []string{AppearanceSystem, AppearanceLight, AppearanceDark}

func ValidAppearance(value string) bool {
	for _, v := range AppearanceValues {
		if v == value {
			return true
		}
	}
	return false
}

type BotItems struct {
	Skins    bool `json:"skins"`
	Profiles bool `json:"profiles"`
	Agents   bool `json:"agents"`
	Music    bool `json:"music"`
	Weapons  bool `json:"weapons"`
	Knives   bool `json:"knives"`
	Gloves   bool `json:"gloves"`
	Stickers bool `json:"stickers"`
	Charms   bool `json:"charms"`
}

type Rules struct {
	Overtime          bool    `json:"overtime"`
	FriendlyFire      bool    `json:"friendly_fire"`
	Boosting          bool    `json:"boosting"`
	Bhop              bool    `json:"bhop"`
	C4Timer           int     `json:"c4_timer"`
	MolotovMultiplier float64 `json:"molotov_multiplier"`
}

type StringList []string

func (s *StringList) UnmarshalJSON(b []byte) error {
	var raw []json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	out := make(StringList, 0, len(raw))
	for _, r := range raw {
		if len(r) > 0 && r[0] == '"' {
			var v string
			if err := json.Unmarshal(r, &v); err != nil {
				return err
			}
			out = append(out, v)
			continue
		}
		out = append(out, string(r))
	}
	*s = out
	return nil
}

type PendingState struct {
	Mode       bool            `json:"mode"`
	ModeTarget string          `json:"mode_target,omitempty"`
	Difficulty bool            `json:"difficulty"`
	Aim        bool            `json:"aim"`
	Nades      bool            `json:"nades"`
	Items      bool            `json:"items"`
	Rules      bool            `json:"rules"`
	Knives     bool            `json:"knives"`
	BotItems   map[string]bool `json:"bot_items,omitempty"`
}

type Config struct {
	Version                  int          `json:"config_version"`
	Language                 string       `json:"language"`
	Appearance               string       `json:"appearance"`
	Difficulty               string       `json:"difficulty"`
	Mode                     string       `json:"mode"`
	Insecure                 bool         `json:"insecure"`
	BotItems                 BotItems     `json:"bot_items"`
	Aim                      string       `json:"aim"`
	Nades                    string       `json:"nades"`
	DropKnifeBind            string       `json:"drop_knife_bind"`
	DropKnifeSubclasses      StringList   `json:"drop_knife_subclasses"`
	DropKnivesEnabled        bool         `json:"drop_knives_enabled"`
	HideOnLaunch             bool         `json:"hide_on_launch"`
	LocalSkinsFeatureEnabled bool         `json:"local_skins_feature_enabled"`
	LocalSkinsBotLoad        bool         `json:"local_skins_bot_load"`
	Rules                    Rules        `json:"rules"`
	CSGOPath                 string       `json:"csgo_path"`
	UpstreamTag              string       `json:"upstream_tag,omitempty"`
	CustomPaths              []string     `json:"custom_paths"`
	FirstRunDone             bool         `json:"first_run_done"`
	Pending                  PendingState `json:"pending"`
}

func (cfg *Config) SetMode(mode string) {
	cfg.Mode = mode
	cfg.Insecure = cfg.DesiredInsecure()
}

func (cfg Config) DesiredInsecure() bool {
	return cfg.Mode == "bots"
}

func DefaultConfig() Config {
	cfg := Config{
		Version:                  ConfigVersion,
		Language:                 "english",
		Appearance:               AppearanceSystem,
		Difficulty:               "Medium",
		Mode:                     "bots",
		BotItems:                 BotItems{Skins: true, Profiles: true, Agents: true, Music: true, Weapons: true, Knives: true, Gloves: true, Stickers: true, Charms: true},
		Aim:                      "mixed",
		Nades:                    "normal",
		DropKnifeBind:            `\`,
		DropKnivesEnabled:        true,
		HideOnLaunch:             true,
		LocalSkinsFeatureEnabled: false,
		LocalSkinsBotLoad:        true,
		Rules:                    Rules{Overtime: true, C4Timer: 50, MolotovMultiplier: 0.5},
	}
	cfg.Insecure = cfg.DesiredInsecure()
	return cfg
}

func LoadConfig(path string) (Config, error) {
	cfg := DefaultConfig()
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return cfg, err
	}
	if err := json.Unmarshal(b, &cfg); err != nil {
		return DefaultConfig(), err
	}
	var present struct {
		BotItems map[string]json.RawMessage `json:"bot_items"`
		Rules    map[string]json.RawMessage `json:"rules"`
	}
	_ = json.Unmarshal(b, &present)
	var top map[string]json.RawMessage
	_ = json.Unmarshal(b, &top)
	def := DefaultConfig()
	if _, ok := top["drop_knives_enabled"]; !ok {
		cfg.DropKnivesEnabled = def.DropKnivesEnabled
	}
	if _, ok := top["hide_on_launch"]; !ok {
		cfg.HideOnLaunch = def.HideOnLaunch
	}
	if _, ok := top["local_skins_feature_enabled"]; !ok {
		cfg.LocalSkinsFeatureEnabled = def.LocalSkinsFeatureEnabled
	}
	if _, ok := top["local_skins_bot_load"]; !ok {
		cfg.LocalSkinsBotLoad = def.LocalSkinsBotLoad
	}
	for key, set := range map[string]*bool{
		"skins": &cfg.BotItems.Skins, "profiles": &cfg.BotItems.Profiles, "agents": &cfg.BotItems.Agents, "music": &cfg.BotItems.Music,
		"weapons": &cfg.BotItems.Weapons, "knives": &cfg.BotItems.Knives, "gloves": &cfg.BotItems.Gloves,
		"stickers": &cfg.BotItems.Stickers, "charms": &cfg.BotItems.Charms,
	} {
		if _, ok := present.BotItems[key]; !ok {
			switch key {
			case "skins":
				*set = def.BotItems.Skins
			case "profiles":
				*set = def.BotItems.Profiles
			case "agents":
				*set = def.BotItems.Agents
			case "music":
				*set = def.BotItems.Music
			case "weapons":
				*set = def.BotItems.Weapons
			case "knives":
				*set = def.BotItems.Knives
			case "gloves":
				*set = def.BotItems.Gloves
			case "stickers":
				*set = def.BotItems.Stickers
			case "charms":
				*set = def.BotItems.Charms
			}
		}
	}
	for key, set := range map[string]*bool{
		"overtime": &cfg.Rules.Overtime, "friendly_fire": &cfg.Rules.FriendlyFire,
		"boosting": &cfg.Rules.Boosting, "bhop": &cfg.Rules.Bhop,
	} {
		if _, ok := present.Rules[key]; !ok {
			switch key {
			case "overtime":
				*set = def.Rules.Overtime
			case "friendly_fire":
				*set = def.Rules.FriendlyFire
			case "boosting":
				*set = def.Rules.Boosting
			case "bhop":
				*set = def.Rules.Bhop
			}
		}
	}
	if _, ok := present.Rules["c4_timer"]; !ok {
		cfg.Rules.C4Timer = def.Rules.C4Timer
	}
	if _, ok := present.Rules["molotov_multiplier"]; !ok {
		cfg.Rules.MolotovMultiplier = def.Rules.MolotovMultiplier
	}
	if cfg.Version == 0 {
		cfg.Version = ConfigVersion
	}
	if cfg.Difficulty == "" {
		cfg.Difficulty = "Medium"
	}
	if !ValidAppearance(cfg.Appearance) {
		cfg.Appearance = AppearanceSystem
	}
	if cfg.Mode != "online" && cfg.Mode != "bots" {
		cfg.SetMode("bots")
	}
	cfg.Insecure = cfg.DesiredInsecure()
	if cfg.Pending.ModeTarget != "online" && cfg.Pending.ModeTarget != "bots" {
		cfg.Pending.ModeTarget = ""
	}
	if !cfg.Pending.Mode {
		cfg.Pending.ModeTarget = ""
	}
	if cfg.Aim != "head" && cfg.Aim != "mixed" && cfg.Aim != "body" {
		cfg.Aim = "mixed"
	}
	if cfg.Nades != "max" && cfg.Nades != "more" && cfg.Nades != "normal" && cfg.Nades != "less" && cfg.Nades != "off" {
		cfg.Nades = "normal"
	}
	if cfg.DropKnifeBind == "" {
		cfg.DropKnifeBind = `\`
	}
	if cfg.Difficulty != "Low" && cfg.Difficulty != "Medium" && cfg.Difficulty != "High" && cfg.Difficulty != CustomDifficultyLevel {
		cfg.Difficulty = "Medium"
	}
	if cfg.Rules.C4Timer == 0 {
		cfg.Rules.C4Timer = 50
	}
	return cfg, nil
}

func SaveConfig(path string, cfg Config) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	cfg.Version = ConfigVersion
	cfg.Insecure = cfg.DesiredInsecure()
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	return WriteFileAtomic(path, b, 0o644)
}

func MigrateConfig(oldPath, newPath string) error {
	if _, err := os.Stat(newPath); err == nil {
		return nil
	}
	b, err := os.ReadFile(oldPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return WriteFileAtomic(newPath, b, 0o644)
}
