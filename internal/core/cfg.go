package core

import (
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

const randomizerRepo = "github.com/ed0ard/CS2-Bot-Randomizer"

var BotConfigs = []string{"my_bot_normal_config.cfg", "my_bot_ffa_config.cfg", "my_bot_rush_config.cfg"}

var (
	ErrInvalidC4Timer           = errors.New("c4 timer must be between 10 and 999")
	ErrInvalidMolotovMultiplier = errors.New("molotov multiplier must be 0 or more")
)

var KnifeIDs = []string{"500", "503", "505", "506", "507", "508", "509", "512", "514", "515", "516", "517", "518", "519", "520", "521", "522", "523", "525", "526"}

var subclassRe = regexp.MustCompile(`subclass_create\s+(\d+)`)

type PresetsState struct {
	Aim          string   `json:"aim"`
	Nades        string   `json:"nades"`
	CfgPresent   bool     `json:"cfg_present"`
	CS2Running   bool     `json:"cs2_running"`
	Inconsistent []string `json:"inconsistent,omitempty"`
}

type BotItemsState struct {
	BotItems
	CfgPresent     bool     `json:"cfg_present"`
	SkinsAvailable bool     `json:"skins_available"`
	CS2Running     bool     `json:"cs2_running"`
	Inconsistent   []string `json:"inconsistent,omitempty"`
}

type RulesState struct {
	Overtime          bool     `json:"overtime"`
	FriendlyFire      bool     `json:"friendly_fire"`
	Boosting          bool     `json:"boosting"`
	Bhop              bool     `json:"bhop"`
	C4Timer           int      `json:"c4_timer"`
	MolotovMultiplier float64  `json:"molotov_multiplier"`
	CfgPresent        bool     `json:"cfg_present"`
	CS2Running        bool     `json:"cs2_running"`
	Inconsistent      []string `json:"inconsistent,omitempty"`
}

type DropKnivesState struct {
	BindKey      string   `json:"bind_key"`
	Selected     []string `json:"selected"`
	Enabled      bool     `json:"enabled"`
	CfgPresent   bool     `json:"cfg_present"`
	CS2Running   bool     `json:"cs2_running"`
	Inconsistent []string `json:"inconsistent,omitempty"`
}

func cfgPath(csgo, name string) string {
	return filepath.Join(csgo, "cfg", name)
}

func cfgFiles(csgo string) []string {
	out := make([]string, 0, len(BotConfigs))
	for _, name := range BotConfigs {
		out = append(out, cfgPath(csgo, name))
	}
	return out
}

func CfgPresent(csgo string) bool {
	if csgo == "" {
		return false
	}
	_, err := os.Stat(cfgPath(csgo, BotConfigs[0]))
	return err == nil
}

func splitCfgContent(b []byte) (lines, tail []string, sep string) {
	raw := string(b)
	sep = "\n"
	if strings.Contains(raw, "\r\n") {
		sep = "\r\n"
	}
	all := strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n")
	n := len(all)
	for n > 0 && all[n-1] == "" {
		n--
	}
	return all[:n], all[n:], sep
}

func joinCfgContent(lines, tail []string, sep string) []byte {
	all := make([]string, 0, len(lines)+len(tail))
	all = append(all, lines...)
	all = append(all, tail...)
	return []byte(strings.ReplaceAll(strings.Join(all, "\n"), "\n", sep))
}

func lineFields(line string) []string {
	line = strings.TrimSpace(line)
	if i := strings.Index(line, "//"); i >= 0 {
		line = strings.TrimSpace(line[:i])
	}
	return strings.Fields(line)
}

func replaceMatching(lines []string, match func([]string) bool, add ...string) []string {
	out := make([]string, 0, len(lines)+len(add))
	placed := false
	for _, line := range lines {
		f := lineFields(line)
		if len(f) > 0 && match(f) {
			if !placed && len(add) > 0 {
				out = append(out, add[0])
				placed = true
			}
			continue
		}
		out = append(out, line)
	}
	if placed {
		return append(out, add[1:]...)
	}
	return append(out, add...)
}

type cfgWrite struct {
	path string
	old  []byte
	next []byte
	mode os.FileMode
}

func modifyAll(csgo string, fn func([]string) []string) error {
	return modifyAllWith(csgo, true, fn)
}

func modifyAllWith(csgo string, backup bool, fn func([]string) []string) error {
	if csgo == "" {
		return errors.New("CS2 directory not set")
	}
	pending := []cfgWrite{}
	found := 0
	for _, path := range cfgFiles(csgo) {
		b, err := os.ReadFile(path)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		info, err := os.Stat(path)
		if err != nil {
			return err
		}
		found++
		lines, tail, sep := splitCfgContent(b)
		next := fn(append([]string{}, lines...))
		if equalLines(lines, next) {
			continue
		}
		pending = append(pending, cfgWrite{
			path: path,
			old:  append([]byte(nil), b...),
			next: joinCfgContent(next, tail, sep),
			mode: info.Mode().Perm(),
		})
	}
	if found == 0 {
		return errors.New("bot config files not found")
	}
	if len(pending) == 0 {
		return nil
	}
	written := make([]cfgWrite, 0, len(pending))
	rollback := func() error {
		var errs []error
		for i := len(written) - 1; i >= 0; i-- {
			if err := WriteFileAtomic(written[i].path, written[i].old, written[i].mode); err != nil {
				errs = append(errs, err)
			}
		}
		return errors.Join(errs...)
	}
	for _, w := range pending {
		if backup {
			if err := BackupOnce(w.path); err != nil {
				return errors.Join(err, rollback())
			}
		}
		if err := WriteFileAtomic(w.path, w.next, w.mode); err != nil {
			return errors.Join(err, rollback())
		}
		written = append(written, w)
	}
	return nil
}

func equalLines(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func readCfgs(csgo string) ([][]string, error) {
	if csgo == "" {
		return nil, errors.New("CS2 directory not set")
	}
	var copies [][]string
	for _, path := range cfgFiles(csgo) {
		b, err := os.ReadFile(path)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		lines, _, _ := splitCfgContent(b)
		copies = append(copies, lines)
	}
	if len(copies) == 0 {
		return nil, errors.New("bot config files not found")
	}
	return copies, nil
}

func readFirstCfg(csgo string) ([]string, error) {
	copies, err := readCfgs(csgo)
	if err != nil {
		return nil, err
	}
	return copies[0], nil
}

func lastFields(lines []string, match func([]string) bool) ([]string, bool) {
	for i := len(lines) - 1; i >= 0; i-- {
		f := lineFields(lines[i])
		if len(f) > 0 && match(f) {
			return f, true
		}
	}
	return nil, false
}

func lastCommand(csgo, command string) (string, bool) {
	lines, err := readFirstCfg(csgo)
	if err != nil {
		return "", false
	}
	f, ok := lastFields(lines, func(f []string) bool { return f[0] == command })
	if !ok || len(f) < 2 {
		return "", false
	}
	return f[1], true
}

func setCommands(csgo string, values map[string]string) error {
	return setCommandsWith(csgo, true, values)
}

func setCommandsWith(csgo string, backup bool, values map[string]string) error {
	return modifyAllWith(csgo, backup, func(lines []string) []string {
		for command, value := range values {
			cmd := command
			lines = replaceMatching(lines, func(f []string) bool { return f[0] == cmd }, cmd+" "+value)
		}
		return lines
	})
}

var validAim = map[string]bool{"head": true, "mixed": true, "body": true}
var validNades = map[string]bool{"max": true, "more": true, "normal": true, "less": true, "off": true}

func presetsFromLines(lines []string) PresetsState {
	state := PresetsState{Aim: "mixed", Nades: "normal"}
	if v, ok := lastFields(lines, func(f []string) bool { return f[0] == "bot_aim" }); ok && len(v) >= 2 && validAim[v[1]] {
		state.Aim = v[1]
	}
	if v, ok := lastFields(lines, func(f []string) bool { return f[0] == "bot_nades" }); ok && len(v) >= 2 && validNades[v[1]] {
		state.Nades = v[1]
	}
	return state
}

func presetsInconsistent(copies [][]string) []string {
	if len(copies) < 2 {
		return nil
	}
	first := presetsFromLines(copies[0])
	aim, nades := false, false
	for _, lines := range copies[1:] {
		s := presetsFromLines(lines)
		if s.Aim != first.Aim {
			aim = true
		}
		if s.Nades != first.Nades {
			nades = true
		}
	}
	var out []string
	if aim {
		out = append(out, "aim")
	}
	if nades {
		out = append(out, "nades")
	}
	return out
}

func ReadPresets(csgo string) PresetsState {
	state := PresetsState{CfgPresent: CfgPresent(csgo), CS2Running: CS2Running()}
	copies, err := readCfgs(csgo)
	if err != nil {
		state.Aim = "mixed"
		state.Nades = "normal"
		return state
	}
	parsed := presetsFromLines(copies[0])
	state.Aim = parsed.Aim
	state.Nades = parsed.Nades
	state.Inconsistent = presetsInconsistent(copies)
	return state
}

func SetAim(csgo, value string) error {
	if !validAim[value] {
		return fmt.Errorf("unknown aim preset %q", value)
	}
	return setCommands(csgo, map[string]string{"bot_aim": value})
}

func SetNades(csgo, value string) error {
	if !validNades[value] {
		return fmt.Errorf("unknown nades preset %q", value)
	}
	return setCommands(csgo, map[string]string{"bot_nades": value})
}

var BotItemKeys = []string{"skins", "profiles", "agents", "music", "weapons", "knives", "gloves", "stickers", "charms"}

func validBotItem(key string) bool {
	for _, k := range BotItemKeys {
		if k == key {
			return true
		}
	}
	return false
}

func botItemMatch(key string) func([]string) bool {
	if key == "profiles" {
		return func(f []string) bool { return len(f) >= 2 && f[0] == "bh_identity_mode" }
	}
	return func(f []string) bool {
		return len(f) >= 3 && f[0] == "bot_randomizer" && f[1] == randomizerRepo && f[2] == key
	}
}

func botItemLine(key string, on bool) string {
	if key == "profiles" {
		if on {
			return "bh_identity_mode player"
		}
		return "bh_identity_mode bot"
	}
	value := "0"
	if on {
		value = "1"
	}
	return "bot_randomizer " + randomizerRepo + " " + key + " " + value
}

func botItemsFromLines(lines []string) BotItemsState {
	state := BotItemsState{
		BotItems: BotItems{Skins: true, Profiles: true, Agents: true, Music: true, Weapons: true, Knives: true, Gloves: true, Stickers: true, Charms: true},
	}
	set := func(key string, value bool) {
		switch key {
		case "profiles":
			state.Profiles = value
		case "agents":
			state.Agents = value
		case "music":
			state.Music = value
		case "weapons":
			state.Weapons = value
		case "knives":
			state.Knives = value
		case "gloves":
			state.Gloves = value
		case "stickers":
			state.Stickers = value
		case "charms":
			state.Charms = value
		}
	}
	for _, key := range BotItemKeys {
		if key == "skins" {
			continue
		}
		f, ok := lastFields(lines, botItemMatch(key))
		if !ok {
			continue
		}
		if key == "profiles" {
			set(key, f[1] == "player")
		} else if len(f) >= 4 {
			set(key, f[3] == "1" || strings.EqualFold(f[3], "true"))
		}
	}
	return state
}

func botItemsInconsistent(copies [][]string) []string {
	if len(copies) < 2 {
		return nil
	}
	first := botItemsFromLines(copies[0])
	diff := map[string]bool{}
	for _, lines := range copies[1:] {
		s := botItemsFromLines(lines)
		if s.Profiles != first.Profiles {
			diff["profiles"] = true
		}
		if s.Agents != first.Agents {
			diff["agents"] = true
		}
		if s.Music != first.Music {
			diff["music"] = true
		}
		if s.Weapons != first.Weapons {
			diff["weapons"] = true
		}
		if s.Knives != first.Knives {
			diff["knives"] = true
		}
		if s.Gloves != first.Gloves {
			diff["gloves"] = true
		}
		if s.Stickers != first.Stickers {
			diff["stickers"] = true
		}
		if s.Charms != first.Charms {
			diff["charms"] = true
		}
	}
	var out []string
	for _, key := range BotItemKeys {
		if diff[key] {
			out = append(out, key)
		}
	}
	return out
}

func ReadBotItems(csgo string) BotItemsState {
	state := BotItemsState{
		BotItems:   BotItems{Skins: true, Profiles: true, Agents: true, Music: true, Weapons: true, Knives: true, Gloves: true, Stickers: true, Charms: true},
		CfgPresent: CfgPresent(csgo),
		CS2Running: CS2Running(),
	}
	if csgo != "" {
		if data, err := readCoreJSON(csgo); err == nil {
			state.SkinsAvailable = true
			if v, ok := data["FollowCS2ServerGuidelines"].(bool); ok {
				state.Skins = !v
			}
		}
	}
	copies, err := readCfgs(csgo)
	if err != nil {
		return state
	}
	parsed := botItemsFromLines(copies[0])
	state.Profiles = parsed.Profiles
	state.Agents = parsed.Agents
	state.Music = parsed.Music
	state.Weapons = parsed.Weapons
	state.Knives = parsed.Knives
	state.Gloves = parsed.Gloves
	state.Stickers = parsed.Stickers
	state.Charms = parsed.Charms
	state.Inconsistent = botItemsInconsistent(copies)
	return state
}
func SetBotItem(csgo, key string, on bool) error {
	return setBotItemWith(csgo, key, on, true)
}

func setBotItemWith(csgo, key string, on bool, backup bool) error {
	if !validBotItem(key) {
		return fmt.Errorf("unknown bot item %q", key)
	}
	if key == "skins" {
		if csgo == "" {
			return errors.New("CS2 directory not set")
		}
		return reconcileCoreJSON(csgo, on, backup)
	}
	return modifyAllWith(csgo, backup, func(lines []string) []string {
		return replaceMatching(lines, botItemMatch(key), botItemLine(key, on))
	})
}

type ruleDef struct {
	key   string
	cvars []string
	kind  string
}

var ruleDefs = []ruleDef{
	{"overtime", []string{"mp_overtime_enable"}, "bool"},
	{"friendly_fire", []string{"mp_friendlyfire"}, "bool"},
	{"boosting", []string{"mp_solid_enemies"}, "bool"},
	{"bhop", []string{"sv_enablebunnyhopping", "sv_autobunnyhopping"}, "bool"},
	{"c4_timer", []string{"mp_c4timer"}, "int"},
	{"molotov_multiplier", []string{"inferno_damage", "inferno_damage_ct"}, "float"},
}

func findRule(key string) (ruleDef, bool) {
	for _, r := range ruleDefs {
		if r.key == key {
			return r, true
		}
	}
	return ruleDef{}, false
}

func rulesFromLines(lines []string) RulesState {
	state := RulesState{Overtime: true, C4Timer: 50, MolotovMultiplier: 0.5}
	cvarValue := func(cvar string) (string, bool) {
		f, ok := lastFields(lines, func(f []string) bool { return f[0] == cvar })
		if !ok || len(f) < 2 {
			return "", false
		}
		return f[1], true
	}
	for _, def := range ruleDefs {
		v, ok := cvarValue(def.cvars[0])
		if !ok {
			continue
		}
		switch def.key {
		case "overtime":
			state.Overtime = v != "0"
		case "friendly_fire":
			state.FriendlyFire = v != "0"
		case "boosting":
			state.Boosting = v != "0"
		case "bhop":
			state.Bhop = v != "0"
		case "c4_timer":
			if n, err := strconv.Atoi(v); err == nil {
				state.C4Timer = n
			}
		case "molotov_multiplier":
			if n, err := strconv.ParseFloat(v, 64); err == nil {
				state.MolotovMultiplier = math.Round((n/40)*100) / 100
			}
		}
	}
	return state
}

func rulesInconsistent(copies [][]string) []string {
	if len(copies) < 2 {
		return nil
	}
	first := rulesFromLines(copies[0])
	diff := map[string]bool{}
	for _, lines := range copies[1:] {
		s := rulesFromLines(lines)
		if s.Overtime != first.Overtime {
			diff["overtime"] = true
		}
		if s.FriendlyFire != first.FriendlyFire {
			diff["friendly_fire"] = true
		}
		if s.Boosting != first.Boosting {
			diff["boosting"] = true
		}
		if s.Bhop != first.Bhop {
			diff["bhop"] = true
		}
		if s.C4Timer != first.C4Timer {
			diff["c4_timer"] = true
		}
		if s.MolotovMultiplier != first.MolotovMultiplier {
			diff["molotov_multiplier"] = true
		}
	}
	var out []string
	for _, def := range ruleDefs {
		if diff[def.key] {
			out = append(out, def.key)
		}
	}
	return out
}

func ReadRules(csgo string) RulesState {
	state := RulesState{CfgPresent: CfgPresent(csgo), CS2Running: CS2Running()}
	copies, err := readCfgs(csgo)
	if err != nil {
		state.Overtime = true
		state.C4Timer = 50
		state.MolotovMultiplier = 0.5
		return state
	}
	parsed := rulesFromLines(copies[0])
	state.Overtime = parsed.Overtime
	state.FriendlyFire = parsed.FriendlyFire
	state.Boosting = parsed.Boosting
	state.Bhop = parsed.Bhop
	state.C4Timer = parsed.C4Timer
	state.MolotovMultiplier = parsed.MolotovMultiplier
	state.Inconsistent = rulesInconsistent(copies)
	return state
}

func setCvarValuesWith(csgo string, def ruleDef, value string, backup bool) error {
	return modifyAllWith(csgo, backup, func(lines []string) []string {
		for _, cvar := range def.cvars {
			c := cvar
			lines = replaceMatching(lines, func(f []string) bool { return f[0] == c }, c+" "+value)
		}
		return lines
	})
}

func SetRule(csgo, key string, on bool) error {
	return setRuleWith(csgo, key, on, true)
}

func setRuleWith(csgo, key string, on bool, backup bool) error {
	def, ok := findRule(key)
	if !ok || def.kind != "bool" {
		return fmt.Errorf("unknown boolean rule %q", key)
	}
	value := "0"
	if on {
		value = "1"
	}
	return setCvarValuesWith(csgo, def, value, backup)
}

func SetC4Timer(csgo string, seconds int) error {
	return setC4TimerWith(csgo, seconds, true)
}

func setC4TimerWith(csgo string, seconds int, backup bool) error {
	if seconds < 10 || seconds > 999 {
		return ErrInvalidC4Timer
	}
	def, _ := findRule("c4_timer")
	return setCvarValuesWith(csgo, def, strconv.Itoa(seconds), backup)
}

func SetMolotovMultiplier(csgo string, value float64) error {
	return setMolotovWith(csgo, value, true)
}

func setMolotovWith(csgo string, value float64, backup bool) error {
	if value < 0 || math.IsNaN(value) || math.IsInf(value, 0) {
		return ErrInvalidMolotovMultiplier
	}
	damage := value * 40
	def, _ := findRule("molotov_multiplier")
	return setCvarValuesWith(csgo, def, strconv.FormatFloat(damage, 'f', -1, 64), backup)
}

func ResetRules(csgo string) error {
	defaults := DefaultConfig().Rules
	if err := SetRule(csgo, "overtime", defaults.Overtime); err != nil {
		return err
	}
	if err := SetRule(csgo, "friendly_fire", defaults.FriendlyFire); err != nil {
		return err
	}
	if err := SetRule(csgo, "boosting", defaults.Boosting); err != nil {
		return err
	}
	if err := SetRule(csgo, "bhop", defaults.Bhop); err != nil {
		return err
	}
	if err := SetC4Timer(csgo, defaults.C4Timer); err != nil {
		return err
	}
	return SetMolotovMultiplier(csgo, defaults.MolotovMultiplier)
}

func validBindKey(key string) bool {
	if key == "" || len(key) > 20 {
		return false
	}
	for _, r := range key {
		if unicode.IsSpace(r) || r == '"' || r == ';' || r == '\n' || r == '\r' {
			return false
		}
	}
	return true
}

func dropKnivesFromLines(lines []string) DropKnivesState {
	state := DropKnivesState{BindKey: `\`, Enabled: true}
	if f, ok := lastFields(lines, func(f []string) bool { return f[0] == "mp_drop_knife_enable" }); ok && len(f) >= 2 {
		state.Enabled = f[1] != "0"
	}
	for i := len(lines) - 1; i >= 0; i-- {
		f := lineFields(lines[i])
		if len(f) < 2 {
			continue
		}
		if f[0] == "unbind" {
			if validBindKey(f[1]) {
				state.BindKey = f[1]
				break
			}
			continue
		}
		if len(f) < 3 || f[0] != "bind" || !strings.Contains(lines[i], "subclass_create") || !validBindKey(f[1]) {
			continue
		}
		state.BindKey = f[1]
		selected := map[string]bool{}
		for _, m := range subclassRe.FindAllStringSubmatch(lines[i], -1) {
			selected[m[1]] = true
		}
		for _, id := range KnifeIDs {
			if selected[id] {
				state.Selected = append(state.Selected, id)
			}
		}
		break
	}
	return state
}

func dropKnivesInconsistent(copies [][]string) []string {
	if len(copies) < 2 {
		return nil
	}
	first := dropKnivesFromLines(copies[0])
	diff := false
	for _, lines := range copies[1:] {
		s := dropKnivesFromLines(lines)
		if s.BindKey != first.BindKey || s.Enabled != first.Enabled || strings.Join(s.Selected, ",") != strings.Join(first.Selected, ",") {
			diff = true
			break
		}
	}
	if diff {
		return []string{"drop_knives"}
	}
	return nil
}

func ReadDropKnives(csgo string) DropKnivesState {
	state := DropKnivesState{CfgPresent: CfgPresent(csgo), CS2Running: CS2Running()}
	copies, err := readCfgs(csgo)
	if err != nil {
		state.BindKey = `\`
		state.Enabled = true
		return state
	}
	parsed := dropKnivesFromLines(copies[0])
	state.BindKey = parsed.BindKey
	state.Selected = parsed.Selected
	state.Enabled = parsed.Enabled
	state.Inconsistent = dropKnivesInconsistent(copies)
	return state
}

func CfgInconsistencies(csgo string) []string {
	copies, err := readCfgs(csgo)
	if err != nil || len(copies) < 2 {
		return nil
	}
	var out []string
	out = append(out, presetsInconsistent(copies)...)
	out = append(out, botItemsInconsistent(copies)...)
	out = append(out, rulesInconsistent(copies)...)
	out = append(out, dropKnivesInconsistent(copies)...)
	return out
}

func SetDropKnives(csgo, bindKey string, ids []string, enabled bool) error {
	return setDropKnivesWith(csgo, bindKey, ids, enabled, true)
}

func setDropKnivesWith(csgo, bindKey string, ids []string, enabled, backup bool) error {
	if !validBindKey(bindKey) {
		return fmt.Errorf("invalid bind key %q", bindKey)
	}
	allowed := map[string]bool{}
	for _, id := range KnifeIDs {
		allowed[id] = true
	}
	chosen := map[string]bool{}
	for _, id := range ids {
		if !allowed[id] {
			return fmt.Errorf("unknown knife subclass %q", id)
		}
		chosen[id] = true
	}
	ordered := make([]string, 0, len(chosen))
	for _, id := range KnifeIDs {
		if chosen[id] {
			ordered = append(ordered, id)
		}
	}
	bindLine := "unbind " + bindKey
	if len(ordered) > 0 {
		parts := make([]string, 0, len(ordered))
		for _, id := range ordered {
			parts = append(parts, "subclass_create "+id)
		}
		bindLine = "bind " + bindKey + " \"" + strings.Join(parts, ";") + "\""
	}
	enable := "0"
	if enabled {
		enable = "1"
	}
	return modifyAllWith(csgo, backup, func(lines []string) []string {
		lines = replaceMatching(lines, func(f []string) bool {
			if len(f) < 2 {
				return false
			}
			if f[0] == "unbind" {
				return true
			}
			return f[0] == "bind" && strings.Contains(strings.Join(f, " "), "subclass_create")
		})
		lines = replaceMatching(lines, func(f []string) bool { return f[0] == "mp_drop_knife_enable" }, "mp_drop_knife_enable "+enable)
		return append(lines, bindLine)
	})
}

func SetDropKnivesEnabled(csgo string, enabled bool) error {
	return setDropKnivesEnabledWith(csgo, enabled, true)
}

func setDropKnivesEnabledWith(csgo string, enabled bool, backup bool) error {
	value := "0"
	if enabled {
		value = "1"
	}
	return modifyAllWith(csgo, backup, func(lines []string) []string {
		return replaceMatching(lines, func(f []string) bool { return f[0] == "mp_drop_knife_enable" }, "mp_drop_knife_enable "+value)
	})
}
