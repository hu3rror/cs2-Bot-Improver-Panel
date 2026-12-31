package core

import (
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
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

type cfgLine struct {
	raw    string
	fields []string
}

type cfgCopy struct {
	lines []cfgLine
}

func loadCfgCopy(path string) (cfgCopy, error) {
	stamp, err := statStamp(path)
	if err != nil {
		evictCfg(path)
		return cfgCopy{}, err
	}
	cfgCacheMu.RLock()
	entry, hit := cfgCache[path]
	cfgCacheMu.RUnlock()
	if hit && entry.stamp == stamp {
		return entry.cfg, nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		evictCfg(path)
		return cfgCopy{}, err
	}
	rawLines, _, _ := splitCfgContent(b)
	lines := make([]cfgLine, len(rawLines))
	for i, raw := range rawLines {
		lines[i] = cfgLine{raw: raw, fields: lineFields(raw)}
	}
	cfg := cfgCopy{lines: lines}
	cfgCacheMu.Lock()
	cfgCache[path] = cachedCfgEntry{stamp: stamp, cfg: cfg}
	cfgCacheMu.Unlock()
	return cfg, nil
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

func loadCfgs(csgo string) ([]cfgCopy, error) {
	if csgo == "" {
		return nil, errors.New("CS2 directory not set")
	}
	var copies []cfgCopy
	for _, path := range cfgFiles(csgo) {
		cfg, err := loadCfgCopy(path)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		copies = append(copies, cfg)
	}
	if len(copies) == 0 {
		return nil, errors.New("bot config files not found")
	}
	return copies, nil
}

func readFirstCfg(csgo string) ([]string, error) {
	copies, err := loadCfgs(csgo)
	if err != nil {
		return nil, err
	}
	lines := make([]string, len(copies[0].lines))
	for i, line := range copies[0].lines {
		lines[i] = line.raw
	}
	return lines, nil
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

func presetsFromLines(lines []cfgLine) PresetsState {
	state := PresetsState{Aim: "mixed", Nades: "normal"}
	aimFound, nadesFound := false, false
	for i := len(lines) - 1; i >= 0 && !(aimFound && nadesFound); i-- {
		f := lines[i].fields
		if len(f) == 0 {
			continue
		}
		switch f[0] {
		case "bot_aim":
			if !aimFound {
				aimFound = true
				if len(f) >= 2 && validAim[f[1]] {
					state.Aim = f[1]
				}
			}
		case "bot_nades":
			if !nadesFound {
				nadesFound = true
				if len(f) >= 2 && validNades[f[1]] {
					state.Nades = f[1]
				}
			}
		}
	}
	return state
}

func presetsInconsistent(copies []cfgCopy) []string {
	if len(copies) < 2 {
		return nil
	}
	first := presetsFromLines(copies[0].lines)
	aim, nades := false, false
	for _, cfg := range copies[1:] {
		s := presetsFromLines(cfg.lines)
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
	copies, err := loadCfgs(csgo)
	return presetsState(CS2Running(), CfgPresent(csgo), copies, err)
}

func presetsState(running, present bool, copies []cfgCopy, err error) PresetsState {
	state := PresetsState{CfgPresent: present, CS2Running: running}
	if err != nil {
		state.Aim = "mixed"
		state.Nades = "normal"
		return state
	}
	parsed := presetsFromLines(copies[0].lines)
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

func botItemsFromLines(lines []cfgLine) BotItemsState {
	state := BotItemsState{
		BotItems: BotItems{Skins: true, Profiles: true, Agents: true, Music: true, Weapons: true, Knives: true, Gloves: true, Stickers: true, Charms: true},
	}
	found := map[string]bool{}
	for i := len(lines) - 1; i >= 0 && len(found) < len(BotItemKeys)-1; i-- {
		f := lines[i].fields
		if len(f) == 0 {
			continue
		}
		var key string
		switch {
		case f[0] == "bh_identity_mode" && len(f) >= 2:
			key = "profiles"
		case f[0] == "bot_randomizer" && len(f) >= 3 && f[1] == randomizerRepo && f[2] != "profiles":
			key = f[2]
		default:
			continue
		}
		if key == "skins" || found[key] || !validBotItem(key) {
			continue
		}
		found[key] = true
		switch key {
		case "profiles":
			state.Profiles = f[1] == "player"
		case "agents", "music", "weapons", "knives", "gloves", "stickers", "charms":
			if len(f) < 4 {
				continue
			}
			on := f[3] == "1" || strings.EqualFold(f[3], "true")
			switch key {
			case "agents":
				state.Agents = on
			case "music":
				state.Music = on
			case "weapons":
				state.Weapons = on
			case "knives":
				state.Knives = on
			case "gloves":
				state.Gloves = on
			case "stickers":
				state.Stickers = on
			case "charms":
				state.Charms = on
			}
		}
	}
	return state
}

func botItemsInconsistent(copies []cfgCopy) []string {
	if len(copies) < 2 {
		return nil
	}
	first := botItemsFromLines(copies[0].lines)
	diff := map[string]bool{}
	for _, cfg := range copies[1:] {
		s := botItemsFromLines(cfg.lines)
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
	copies, err := loadCfgs(csgo)
	return botItemsState(csgo, CS2Running(), CfgPresent(csgo), copies, err)
}

func botItemsState(csgo string, running, present bool, copies []cfgCopy, err error) BotItemsState {
	state := BotItemsState{
		BotItems:   BotItems{Skins: true, Profiles: true, Agents: true, Music: true, Weapons: true, Knives: true, Gloves: true, Stickers: true, Charms: true},
		CfgPresent: present,
		CS2Running: running,
	}
	if csgo != "" {
		if available, guidelines, hasGuidelines := readCoreFlags(csgo); available {
			state.SkinsAvailable = true
			if hasGuidelines {
				state.Skins = !guidelines
			}
		}
	}
	if err != nil {
		return state
	}
	parsed := botItemsFromLines(copies[0].lines)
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

var ruleCvars = func() map[string]string {
	m := map[string]string{}
	for _, def := range ruleDefs {
		m[def.cvars[0]] = def.key
	}
	return m
}()

func findRule(key string) (ruleDef, bool) {
	for _, r := range ruleDefs {
		if r.key == key {
			return r, true
		}
	}
	return ruleDef{}, false
}

func rulesFromLines(lines []cfgLine) RulesState {
	state := RulesState{Overtime: true, C4Timer: 50, MolotovMultiplier: 0.5}
	found := map[string]bool{}
	for i := len(lines) - 1; i >= 0 && len(found) < len(ruleDefs); i-- {
		f := lines[i].fields
		if len(f) == 0 {
			continue
		}
		key, ok := ruleCvars[f[0]]
		if !ok || found[key] {
			continue
		}
		found[key] = true
		if len(f) < 2 {
			continue
		}
		v := f[1]
		switch key {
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

func rulesInconsistent(copies []cfgCopy) []string {
	if len(copies) < 2 {
		return nil
	}
	first := rulesFromLines(copies[0].lines)
	diff := map[string]bool{}
	for _, cfg := range copies[1:] {
		s := rulesFromLines(cfg.lines)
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
	copies, err := loadCfgs(csgo)
	return rulesState(CS2Running(), CfgPresent(csgo), copies, err)
}

func rulesState(running, present bool, copies []cfgCopy, err error) RulesState {
	state := RulesState{CfgPresent: present, CS2Running: running}
	if err != nil {
		state.Overtime = true
		state.C4Timer = 50
		state.MolotovMultiplier = 0.5
		return state
	}
	parsed := rulesFromLines(copies[0].lines)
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

func isSubclassSpace(c byte) bool {
	return c == '\t' || c == '\n' || c == '\f' || c == '\r' || c == ' '
}

func knifeMask(line string) uint64 {
	var mask uint64
	for pos := 0; pos < len(line); {
		idx := strings.Index(line[pos:], "subclass_create")
		if idx < 0 {
			break
		}
		start := pos + idx
		j := start + len("subclass_create")
		ws := 0
		for j < len(line) && isSubclassSpace(line[j]) {
			j++
			ws++
		}
		if ws == 0 {
			pos = start + 1
			continue
		}
		digitsStart := j
		for j < len(line) && line[j] >= '0' && line[j] <= '9' {
			j++
		}
		if j == digitsStart {
			pos = start + 1
			continue
		}
		id := line[digitsStart:j]
		for k, want := range KnifeIDs {
			if id == want {
				mask |= 1 << uint(k)
				break
			}
		}
		pos = j
	}
	return mask
}

func dropKnivesFromLines(lines []cfgLine) DropKnivesState {
	state := DropKnivesState{BindKey: `\`, Enabled: true}
	for i := len(lines) - 1; i >= 0; i-- {
		f := lines[i].fields
		if len(f) > 0 && f[0] == "mp_drop_knife_enable" {
			if len(f) >= 2 {
				state.Enabled = f[1] != "0"
			}
			break
		}
	}
	for i := len(lines) - 1; i >= 0; i-- {
		f := lines[i].fields
		if len(f) < 2 {
			continue
		}
		if f[0] == "unbind" {
			if validBindKey(f[1]) {
				state.BindKey = f[1]
				if !state.Enabled {
					for j := i - 1; j >= 0; j-- {
						bf := lines[j].fields
						if len(bf) < 3 || bf[0] != "bind" || bf[1] != f[1] || !strings.Contains(lines[j].raw, "subclass_create") {
							continue
						}
						mask := knifeMask(lines[j].raw)
						for k, id := range KnifeIDs {
							if mask&(1<<uint(k)) != 0 {
								state.Selected = append(state.Selected, id)
							}
						}
						break
					}
				}
				break
			}
			continue
		}
		if len(f) < 3 || f[0] != "bind" || !validBindKey(f[1]) || !strings.Contains(lines[i].raw, "subclass_create") {
			continue
		}
		state.BindKey = f[1]
		mask := knifeMask(lines[i].raw)
		for k, id := range KnifeIDs {
			if mask&(1<<uint(k)) != 0 {
				state.Selected = append(state.Selected, id)
			}
		}
		break
	}
	return state
}

func dropKnivesInconsistent(copies []cfgCopy) []string {
	if len(copies) < 2 {
		return nil
	}
	first := dropKnivesFromLines(copies[0].lines)
	diff := false
	for _, cfg := range copies[1:] {
		s := dropKnivesFromLines(cfg.lines)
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
	copies, err := loadCfgs(csgo)
	return dropKnivesState(CS2Running(), CfgPresent(csgo), copies, err)
}

func dropKnivesState(running, present bool, copies []cfgCopy, err error) DropKnivesState {
	state := DropKnivesState{CfgPresent: present, CS2Running: running}
	if err != nil {
		state.BindKey = `\`
		state.Enabled = true
		return state
	}
	parsed := dropKnivesFromLines(copies[0].lines)
	state.BindKey = parsed.BindKey
	state.Selected = parsed.Selected
	state.Enabled = parsed.Enabled
	state.Inconsistent = dropKnivesInconsistent(copies)
	return state
}

func CfgInconsistencies(csgo string) []string {
	copies, err := loadCfgs(csgo)
	return cfgInconsistencies(copies, err)
}

func cfgInconsistencies(copies []cfgCopy, err error) []string {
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
		lines = append(lines, bindLine)
		if !enabled && len(ordered) > 0 {
			lines = append(lines, "unbind "+bindKey)
		}
		return lines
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
		bindKey := ""
		for i := len(lines) - 1; i >= 0; i-- {
			f := lineFields(lines[i])
			if len(f) >= 3 && f[0] == "bind" && validBindKey(f[1]) && strings.Contains(lines[i], "subclass_create") {
				bindKey = f[1]
				break
			}
		}
		if bindKey != "" {
			filtered := make([]string, 0, len(lines)+1)
			for _, line := range lines {
				f := lineFields(line)
				if len(f) >= 2 && f[0] == "unbind" && f[1] == bindKey {
					continue
				}
				filtered = append(filtered, line)
			}
			lines = filtered
		}
		lines = replaceMatching(lines, func(f []string) bool { return f[0] == "mp_drop_knife_enable" }, "mp_drop_knife_enable "+value)
		if !enabled && bindKey != "" {
			lines = append(lines, "unbind "+bindKey)
		}
		return lines
	})
}
