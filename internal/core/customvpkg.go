package core

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
)

const (
	CustomDifficultyLevel = "Custom"
	CustomRangeLowMedium  = "low_medium"
	CustomRangeMediumHigh = "medium_high"
)

var customRanges = []string{CustomRangeLowMedium, CustomRangeMediumHigh}

type CustomSliders struct {
	Timing    int `json:"timing"`
	Motion    int `json:"motion"`
	Precision int `json:"precision"`
}

func DefaultCustomSliders() CustomSliders {
	return CustomSliders{Timing: 10, Motion: 40, Precision: 55}
}

func customRangeDefaultSliders(rangeName string) CustomSliders {
	if rangeName == CustomRangeLowMedium {
		return DefaultCustomSliders()
	}
	return CustomSliders{Timing: 75, Motion: 0, Precision: 25}
}

type CustomRecipe struct {
	Interpolation string                   `json:"interpolation"`
	Range         string                   `json:"range"`
	Ranges        map[string]CustomSliders `json:"ranges"`
}

func DefaultCustomRecipe() CustomRecipe {
	return CustomRecipe{
		Interpolation: "piecewise",
		Range:         CustomRangeLowMedium,
		Ranges: map[string]CustomSliders{
			CustomRangeLowMedium:  DefaultCustomSliders(),
			CustomRangeMediumHigh: customRangeDefaultSliders(CustomRangeMediumHigh),
		},
	}
}

func CustomRecipeFromJSON(data []byte) (CustomRecipe, error) {
	var raw struct {
		Interpolation string `json:"interpolation"`
		Range         string `json:"range"`
		Timing        *int   `json:"timing"`
		Motion        *int   `json:"motion"`
		Precision     *int   `json:"precision"`
		Ranges        map[string]struct {
			Timing    *int `json:"timing"`
			Motion    *int `json:"motion"`
			Precision *int `json:"precision"`
		} `json:"ranges"`
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&raw); err != nil {
		return CustomRecipe{}, fmt.Errorf("custom difficulty recipe invalid: %w", err)
	}
	var extra json.RawMessage
	if err := dec.Decode(&extra); err != io.EOF {
		return CustomRecipe{}, errors.New("custom difficulty recipe invalid: trailing data")
	}
	legacy := raw.Timing != nil || raw.Motion != nil || raw.Precision != nil
	recipe := CustomRecipe{Interpolation: raw.Interpolation, Range: raw.Range, Ranges: map[string]CustomSliders{}}
	if recipe.Interpolation == "" {
		recipe.Interpolation = "piecewise"
	}
	if recipe.Range == "" {
		recipe.Range = CustomRangeLowMedium
	}
	if legacy && len(raw.Ranges) > 0 {
		return CustomRecipe{}, errors.New("custom difficulty recipe invalid: legacy fields and ranges are mutually exclusive")
	}
	for _, name := range customRanges {
		sliders := customRangeDefaultSliders(name)
		if r, ok := raw.Ranges[name]; ok {
			if r.Timing != nil {
				sliders.Timing = *r.Timing
			}
			if r.Motion != nil {
				sliders.Motion = *r.Motion
			}
			if r.Precision != nil {
				sliders.Precision = *r.Precision
			}
		}
		if legacy && name == CustomRangeLowMedium {
			if raw.Timing != nil {
				sliders.Timing = *raw.Timing
			}
			if raw.Motion != nil {
				sliders.Motion = *raw.Motion
			}
			if raw.Precision != nil {
				sliders.Precision = *raw.Precision
			}
		}
		recipe.Ranges[name] = sliders
	}
	for name, r := range raw.Ranges {
		if name != CustomRangeLowMedium && name != CustomRangeMediumHigh {
			return CustomRecipe{}, fmt.Errorf("custom difficulty recipe invalid: unknown range %q", name)
		}
		defaults := customRangeDefaultSliders(name)
		s := recipe.Ranges[name]
		if r.Timing == nil {
			s.Timing = defaults.Timing
		}
		if r.Motion == nil {
			s.Motion = defaults.Motion
		}
		if r.Precision == nil {
			s.Precision = defaults.Precision
		}
		recipe.Ranges[name] = s
	}
	if err := recipe.Validate(); err != nil {
		return CustomRecipe{}, err
	}
	return recipe, nil
}

func (r CustomRecipe) Validate() error {
	if r.Interpolation != "piecewise" {
		return fmt.Errorf("custom difficulty recipe invalid: unsupported interpolation %q", r.Interpolation)
	}
	if r.Range != CustomRangeLowMedium && r.Range != CustomRangeMediumHigh {
		return fmt.Errorf("custom difficulty recipe invalid: unknown range %q", r.Range)
	}
	for _, name := range customRanges {
		s, ok := r.Ranges[name]
		if !ok {
			return fmt.Errorf("custom difficulty recipe invalid: missing range %q", name)
		}
		if err := validateSliders(s); err != nil {
			return fmt.Errorf("custom difficulty recipe invalid: %s: %w", name, err)
		}
	}
	return nil
}

func validateSliders(s CustomSliders) error {
	for _, v := range []struct {
		name  string
		value int
	}{{"timing", s.Timing}, {"motion", s.Motion}, {"precision", s.Precision}} {
		if v.value < 0 || v.value > 100 {
			return fmt.Errorf("%s must be between 0 and 100", v.name)
		}
	}
	return nil
}

func (r CustomRecipe) Sliders() CustomSliders {
	return r.Ranges[r.Range]
}

func customRecipePath(stateDir string) string {
	return filepath.Join(stateDir, "custom-difficulty-recipe.json")
}

func customStatePath(stateDir string) string {
	return filepath.Join(stateDir, "custom-difficulty-state.json")
}

func customLastGoodPath(stateDir string) string {
	return filepath.Join(stateDir, "custom-difficulty-last-good.vpk")
}

func LoadCustomRecipe(stateDir string) (CustomRecipe, bool, error) {
	if stateDir == "" {
		return CustomRecipe{}, false, nil
	}
	data, err := os.ReadFile(customRecipePath(stateDir))
	if errors.Is(err, os.ErrNotExist) {
		return CustomRecipe{}, false, nil
	}
	if err != nil {
		return CustomRecipe{}, false, fmt.Errorf("custom difficulty recipe invalid: %w", err)
	}
	r, err := CustomRecipeFromJSON(data)
	return r, true, err
}

type customDifficultyState struct {
	RecipeSHA256   string `json:"recipe_sha256"`
	Range          string `json:"range"`
	LowerSHA256    string `json:"lower_sha256"`
	UpperSHA256    string `json:"upper_sha256"`
	ArtifactSHA256 string `json:"artifact_sha256"`
	ArtifactSize   int64  `json:"artifact_size"`
}

func loadCustomState(stateDir string) (customDifficultyState, bool, error) {
	if stateDir == "" {
		return customDifficultyState{}, false, nil
	}
	data, err := os.ReadFile(customStatePath(stateDir))
	if errors.Is(err, os.ErrNotExist) {
		return customDifficultyState{}, false, nil
	}
	if err != nil {
		return customDifficultyState{}, false, err
	}
	var st customDifficultyState
	if err := json.Unmarshal(data, &st); err != nil {
		return customDifficultyState{}, false, err
	}
	return st, true, nil
}

func saveCustomState(stateDir string, st customDifficultyState) error {
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return WriteFileAtomic(customStatePath(stateDir), data, 0o644)
}

func customRangeLevels(rangeName string) (string, string, error) {
	switch rangeName {
	case CustomRangeLowMedium:
		return "Low", "Medium", nil
	case CustomRangeMediumHigh:
		return "Medium", "High", nil
	}
	return "", "", fmt.Errorf("custom difficulty recipe invalid: unknown range %q", rangeName)
}

type vpkEntry struct {
	ext     string
	path    string
	name    string
	crc     uint32
	preload []byte
	off     uint32
	length  uint32
	data    []byte
}

type vpkArchive struct {
	entries     []vpkEntry
	tree        []byte
	dataSection []byte
	other       []byte
}

func (a vpkArchive) entry(ext, path, name string) (vpkEntry, bool) {
	for _, e := range a.entries {
		if e.ext == ext && e.path == path && e.name == name {
			return e, true
		}
	}
	return vpkEntry{}, false
}

func readCustomVPK(data []byte) (vpkArchive, error) {
	if len(data) < 28 {
		return vpkArchive{}, errors.New("truncated vpk header")
	}
	u32 := func(off int) uint32 { return binary.LittleEndian.Uint32(data[off : off+4]) }
	if u32(0) != 0x55AA1234 {
		return vpkArchive{}, errors.New("invalid vpk signature")
	}
	if u32(4) != 2 {
		return vpkArchive{}, errors.New("unsupported vpk version")
	}
	treeSize := int(u32(8))
	dataSize := int(u32(12))
	archiveMD5 := int(u32(16))
	otherMD5 := int(u32(20))
	sigSize := int(u32(24))
	if treeSize < 0 || dataSize < 0 || archiveMD5 < 0 || otherMD5 < 0 || sigSize < 0 {
		return vpkArchive{}, errors.New("invalid vpk section sizes")
	}
	treeStart := 28
	treeEnd := treeStart + treeSize
	dataStart := treeEnd
	dataEnd := dataStart + dataSize
	otherStart := dataEnd + archiveMD5
	otherEnd := otherStart + otherMD5
	if treeEnd > len(data) || dataEnd > len(data) || otherEnd > len(data) || otherEnd+sigSize > len(data) {
		return vpkArchive{}, errors.New("vpk sections out of bounds")
	}
	tree := data[treeStart:treeEnd]
	cstr := func(buf []byte, pos int) (string, int, error) {
		if pos > len(buf) {
			return "", 0, errors.New("truncated vpk tree")
		}
		q := bytes.IndexByte(buf[pos:], 0)
		if q < 0 {
			return "", 0, errors.New("unterminated vpk string")
		}
		return string(buf[pos : pos+q]), pos + q + 1, nil
	}
	var entries []vpkEntry
	pos := 0
	seen := map[string]bool{}
	for pos < len(tree) {
		ext, next, err := cstr(tree, pos)
		if err != nil {
			return vpkArchive{}, err
		}
		pos = next
		if ext == "" {
			break
		}
		for {
			path, next, err := cstr(tree, pos)
			if err != nil {
				return vpkArchive{}, err
			}
			pos = next
			if path == "" {
				break
			}
			for {
				name, next, err := cstr(tree, pos)
				if err != nil {
					return vpkArchive{}, err
				}
				pos = next
				if name == "" {
					break
				}
				if pos+18 > len(tree) {
					return vpkArchive{}, errors.New("truncated vpk entry")
				}
				e := vpkEntry{
					ext: ext, path: path, name: name,
					crc: binary.LittleEndian.Uint32(tree[pos : pos+4]),
				}
				preloadLen := int(binary.LittleEndian.Uint16(tree[pos+4 : pos+6]))
				archiveIndex := binary.LittleEndian.Uint16(tree[pos+6 : pos+8])
				e.off = binary.LittleEndian.Uint32(tree[pos+8 : pos+12])
				e.length = binary.LittleEndian.Uint32(tree[pos+12 : pos+16])
				term := binary.LittleEndian.Uint16(tree[pos+16 : pos+18])
				pos += 18
				if term != 0xffff || archiveIndex != 0x7fff {
					return vpkArchive{}, errors.New("invalid vpk entry metadata")
				}
				if pos+preloadLen > len(tree) {
					return vpkArchive{}, errors.New("truncated vpk preload")
				}
				e.preload = append([]byte(nil), tree[pos:pos+preloadLen]...)
				pos += preloadLen
				key := ext + "\x00" + path + "\x00" + name
				if seen[key] {
					return vpkArchive{}, errors.New("duplicate vpk entry")
				}
				seen[key] = true
				start := int(e.off)
				end := start + int(e.length)
				if start < 0 || end > dataSize || end < start {
					return vpkArchive{}, errors.New("vpk entry data out of bounds")
				}
				e.data = append([]byte(nil), data[dataStart+start:dataStart+end]...)
				entries = append(entries, e)
			}
		}
	}
	if pos != len(tree) {
		return vpkArchive{}, errors.New("trailing vpk tree data")
	}
	return vpkArchive{
		entries:     entries,
		tree:        append([]byte(nil), tree...),
		dataSection: append([]byte(nil), data[dataStart:dataEnd]...),
		other:       append([]byte(nil), data[otherStart:otherEnd]...),
	}, nil
}

func rebuildCustomVPK(base vpkArchive, replacements map[string][]byte) ([]byte, error) {
	byOffset := append([]vpkEntry(nil), base.entries...)
	sort.SliceStable(byOffset, func(i, j int) bool { return byOffset[i].off < byOffset[j].off })
	outData := make([]byte, 0, len(base.dataSection))
	updated := make(map[string]vpkEntry, len(byOffset))
	var expected uint32
	for _, e := range byOffset {
		if e.off != expected {
			return nil, errors.New("vpk entry data is not contiguous")
		}
		d := e.data
		key := e.ext + "\x00" + e.path + "\x00" + e.name
		if repl, ok := replacements[key]; ok {
			d = repl
		}
		ne := e
		if _, ok := replacements[key]; ok {
			ne.crc = crc32.ChecksumIEEE(d)
		}
		ne.off = uint32(len(outData))
		ne.length = uint32(len(d))
		ne.data = d
		outData = append(outData, d...)
		updated[key] = ne
		expected = e.off + e.length
	}
	if int(expected) != len(base.dataSection) {
		return nil, errors.New("vpk data section does not match entries")
	}
	extOrder := []string{}
	pathOrder := map[string][]string{}
	groupOrder := map[string][]string{}
	extSeen := map[string]bool{}
	pathSeen := map[string]map[string]bool{}
	groupSeen := map[string]map[string]bool{}
	for _, e := range base.entries {
		key := e.ext + "\x00" + e.path + "\x00" + e.name
		if !extSeen[e.ext] {
			extSeen[e.ext] = true
			extOrder = append(extOrder, e.ext)
		}
		if pathSeen[e.ext] == nil {
			pathSeen[e.ext] = map[string]bool{}
		}
		if !pathSeen[e.ext][e.path] {
			pathSeen[e.ext][e.path] = true
			pathOrder[e.ext] = append(pathOrder[e.ext], e.path)
		}
		gk := e.ext + "\x00" + e.path
		if groupSeen[gk] == nil {
			groupSeen[gk] = map[string]bool{}
		}
		if !groupSeen[gk][key] {
			groupSeen[gk][key] = true
			groupOrder[gk] = append(groupOrder[gk], key)
		}
	}
	var tree bytes.Buffer
	for _, ext := range extOrder {
		tree.WriteString(ext)
		tree.WriteByte(0)
		for _, p := range pathOrder[ext] {
			tree.WriteString(p)
			tree.WriteByte(0)
			gk := ext + "\x00" + p
			for _, key := range groupOrder[gk] {
				e := updated[key]
				tree.WriteString(e.name)
				tree.WriteByte(0)
				var meta [18]byte
				binary.LittleEndian.PutUint32(meta[0:4], e.crc)
				binary.LittleEndian.PutUint16(meta[4:6], uint16(len(e.preload)))
				binary.LittleEndian.PutUint16(meta[6:8], 0x7fff)
				binary.LittleEndian.PutUint32(meta[8:12], e.off)
				binary.LittleEndian.PutUint32(meta[12:16], e.length)
				binary.LittleEndian.PutUint16(meta[16:18], 0xffff)
				tree.Write(meta[:])
				tree.Write(e.preload)
			}
			tree.WriteByte(0)
		}
		tree.WriteByte(0)
	}
	tree.WriteByte(0)
	treeBytes := tree.Bytes()
	header := make([]byte, 28)
	binary.LittleEndian.PutUint32(header[0:4], 0x55AA1234)
	binary.LittleEndian.PutUint32(header[4:8], 2)
	binary.LittleEndian.PutUint32(header[8:12], uint32(len(treeBytes)))
	binary.LittleEndian.PutUint32(header[12:16], uint32(len(outData)))
	binary.LittleEndian.PutUint32(header[16:20], 0)
	binary.LittleEndian.PutUint32(header[20:24], 48)
	binary.LittleEndian.PutUint32(header[24:28], 0)
	whole := make([]byte, 0, len(header)+len(treeBytes)+len(outData))
	whole = append(whole, header...)
	whole = append(whole, treeBytes...)
	whole = append(whole, outData...)
	treeMD5 := md5.Sum(treeBytes)
	archiveMD5 := md5.Sum(nil)
	hForSig := append(append([]byte(nil), whole...), treeMD5[:]...)
	hForSig = append(hForSig, archiveMD5[:]...)
	otherMD5 := md5.Sum(hForSig)
	other := append(append([]byte(nil), treeMD5[:]...), archiveMD5[:]...)
	other = append(other, otherMD5[:]...)
	out := append(whole, other...)
	return out, nil
}

var customNumberRe = regexp.MustCompile(`^[+-]?(?:\d+(?:\.\d*)?|\.\d+)$`)

func parseCustomNumber(s string) (float64, bool) {
	s = strings.TrimSpace(s)
	if !customNumberRe.MatchString(s) {
		return 0, false
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, false
	}
	return v, true
}

func formatCustomNumber(v float64) string {
	s := strconv.FormatFloat(v, 'f', 6, 64)
	s = strings.TrimRight(s, "0")
	s = strings.TrimRight(s, ".")
	if s == "" || s == "-0" {
		return "0"
	}
	return s
}

func interpolateCustomValue(field string, a, b, t float64) float64 {
	if t <= 0 {
		return a
	}
	if t >= 1 {
		return b
	}
	fl := strings.ToLower(field)
	geometric := !strings.Contains(fl, "deviation") && (strings.Contains(fl, "reactiontime") || strings.Contains(fl, "attackdelay") ||
		strings.Contains(fl, "_time") || strings.Contains(fl, "duration") ||
		strings.Contains(fl, "interval") || strings.Contains(fl, "stiffness") ||
		strings.Contains(fl, "maxaccel"))
	if geometric && a > 0 && b > 0 {
		return math.Exp((1-t)*math.Log(a) + t*math.Log(b))
	}
	return a + (b-a)*t
}

var customGroups = map[string]map[string][]string{
	"timing": {
		"db": {"ReactionTime", "AttackDelay"},
		"bt": {
			"reaction_time",
			"aim_target_acquisition_lerp_time",
			"aim_target_acquisition_lerp_time_deviation",
			"aim_target_acquisition_angle_penalty",
			"aim_target_acquisition_angle_penalty_deviation",
			"aim_target_acquisition_angle_penalty_reduction_ratio",
			"aim_max_duration",
			"aim_max_duration_deviation",
			"aim_punch_angle_reaction_chance",
		},
	},
	"motion": {
		"db": {
			"LookAngleMaxAccelNormal", "LookAngleStiffnessNormal", "LookAngleDampingNormal",
			"LookAngleMaxAccelAttacking", "LookAngleStiffnessAttacking", "LookAngleDampingAttacking",
		},
		"bt": {
			"aim_target_tracking_lerp_time",
			"aim_target_tracking_lerp_time_deviation",
			"aim_target_tracking_focus_interval",
			"aim_target_tracking_focus_interval_deviation",
			"aim_target_tracking_angle_lerp_bias",
			"look_around_awareness_yaw_range",
			"look_around_awareness_pitch_range",
			"look_around_focus_interval",
			"look_around_focus_interval_deviation",
			"look_around_lerp_time",
			"look_around_lerp_time_deviation",
			"look_around_lerp_bias",
			"combat_crouch_chance",
			"combat_dodge_command_duration",
			"combat_dodge_command_duration_deviation",
		},
	},
	"precision": {
		"bt": {
			"aim_target_acquisition_angle_tolerance",
			"aim_target_acquisition_angle_lerp_bias",
			"aim_ready_angle_tolerance",
			"aim_new_target_angle_tolerance",
		},
	},
}

func customGroupKey(kind, lowerKey string) (string, string, bool) {
	for _, g := range []string{"timing", "motion", "precision"} {
		for _, k := range customGroups[g][kind] {
			if strings.EqualFold(k, lowerKey) {
				return g, k, true
			}
		}
	}
	return "", "", false
}

func customGroupT(sliders CustomSliders) map[string]float64 {
	return map[string]float64{
		"timing":    float64(sliders.Timing) / 100,
		"motion":    float64(sliders.Motion) / 100,
		"precision": float64(sliders.Precision) / 100,
	}
}

type rawTextLine struct {
	body string
	eol  string
}

func splitTextLines(s string) []rawTextLine {
	var lines []rawTextLine
	for len(s) > 0 {
		i := strings.IndexByte(s, '\n')
		if i < 0 {
			lines = append(lines, rawTextLine{body: s})
			break
		}
		body := s[:i]
		eol := "\n"
		if strings.HasSuffix(body, "\r") {
			body = strings.TrimSuffix(body, "\r")
			eol = "\r\n"
		}
		lines = append(lines, rawTextLine{body: body, eol: eol})
		s = s[i+1:]
	}
	return lines
}

func joinTextLines(lines []rawTextLine) string {
	var b strings.Builder
	for _, l := range lines {
		b.WriteString(l.body)
		b.WriteString(l.eol)
	}
	return b.String()
}

func defaultNewline(lines []rawTextLine) string {
	for _, l := range lines {
		if l.eol != "" {
			return l.eol
		}
	}
	return "\n"
}

var (
	dbTemplateRe = regexp.MustCompile(`^Template\s+(\S+)$`)
	dbProfileRe  = regexp.MustCompile(`^(.*?)\s+"([^"]+)"\s*$`)
)

type dbField struct {
	lineIndex int
	key       string
	value     string
}

type dbBlock struct {
	kind       byte
	name       string
	types      []string
	key        string
	startLine  int
	endLine    int
	fields     []dbField
	effective  map[string]string
	effByLower map[string]string
}

type dbDocument struct {
	lines  []rawTextLine
	blocks []*dbBlock
}

func parseCustomDB(text string) (dbDocument, error) {
	lines := splitTextLines(text)
	doc := dbDocument{lines: lines}
	occ := map[string]int{}
	var cur *dbBlock
	for i, l := range lines {
		code := l.body
		if idx := strings.Index(code, "//"); idx >= 0 {
			code = code[:idx]
		}
		code = strings.TrimSpace(code)
		if code == "" {
			continue
		}
		if cur == nil {
			if code == "Default" {
				key := fmt.Sprintf("D/Default/%d", occ["D/Default"])
				occ["D/Default"]++
				cur = &dbBlock{kind: 'D', name: "Default", key: key, startLine: i}
				doc.blocks = append(doc.blocks, cur)
				continue
			}
			if m := dbTemplateRe.FindStringSubmatch(code); m != nil {
				name := m[1]
				k := "T/" + name
				key := fmt.Sprintf("%s/%d", k, occ[k])
				occ[k]++
				cur = &dbBlock{kind: 'T', name: name, key: key, startLine: i}
				doc.blocks = append(doc.blocks, cur)
				continue
			}
			if m := dbProfileRe.FindStringSubmatch(code); m != nil {
				name := m[2]
				k := "P/" + name
				key := fmt.Sprintf("%s/%d", k, occ[k])
				occ[k]++
				types := strings.Split(m[1], "+")
				for j := range types {
					types[j] = strings.TrimSpace(types[j])
				}
				cur = &dbBlock{kind: 'P', name: name, types: types, key: key, startLine: i}
				doc.blocks = append(doc.blocks, cur)
				continue
			}
			return dbDocument{}, fmt.Errorf("unparsed line in profile: %q", code)
		}
		if code == "End" {
			cur.endLine = i
			cur = nil
			continue
		}
		eq := strings.IndexByte(code, '=')
		if eq < 0 {
			return dbDocument{}, fmt.Errorf("unparsed profile line: %q", code)
		}
		key := strings.TrimSpace(code[:eq])
		val := strings.TrimSpace(code[eq+1:])
		if key == "" {
			return dbDocument{}, errors.New("empty profile field name")
		}
		cur.fields = append(cur.fields, dbField{lineIndex: i, key: key, value: val})
	}
	if cur != nil {
		return dbDocument{}, errors.New("unterminated profile block")
	}
	return doc, nil
}

func resolveCustomDB(doc dbDocument) error {
	defaults := map[string]string{}
	templates := map[string]map[string]string{}
	for _, b := range doc.blocks {
		eff := map[string]string{}
		effLower := map[string]string{}
		set := func(k, v string) {
			eff[k] = v
			effLower[strings.ToLower(k)] = k
		}
		switch b.kind {
		case 'D':
			for _, f := range b.fields {
				set(f.key, f.value)
			}
			defaults = eff
		case 'T':
			for k, v := range defaults {
				set(k, v)
			}
			for _, f := range b.fields {
				set(f.key, f.value)
			}
			cp := map[string]string{}
			for k, v := range eff {
				cp[k] = v
			}
			templates[b.name] = cp
		case 'P':
			for k, v := range defaults {
				set(k, v)
			}
			for _, t := range b.types {
				tmpl, ok := templates[t]
				if !ok {
					return fmt.Errorf("missing profile template %q", t)
				}
				for k, v := range tmpl {
					set(k, v)
				}
			}
			for _, f := range b.fields {
				set(f.key, f.value)
			}
		}
		b.effective = eff
		b.effByLower = effLower
	}
	return nil
}

func sanitizeDBValue(canonical, val string) (float64, error) {
	if v, ok := parseCustomNumber(val); ok {
		return v, nil
	}
	if strings.HasPrefix(canonical, "LookAngleMaxAccel") {
		trimmed := strings.TrimSpace(val)
		if regexp.MustCompile(`^\d{20,}(?:\.\d+)*$`).MatchString(trimmed) {
			return 20000, nil
		}
	}
	return 0, fmt.Errorf("invalid %s value", canonical)
}

type dbTargets struct {
	target   map[string]float64
	display  map[string]string
	expected map[string]map[string]float64
}

func customDBTargets(low, high dbDocument, sliders CustomSliders) (dbTargets, error) {
	gt := customGroupT(sliders)
	out := dbTargets{
		target:   map[string]float64{},
		display:  map[string]string{},
		expected: map[string]map[string]float64{},
	}
	for _, lb := range low.blocks {
		var hb *dbBlock
		for _, b := range high.blocks {
			if b.key == lb.key {
				hb = b
				break
			}
		}
		exp := map[string]float64{}
		if hb == nil {
			for lowerKey := range lb.effByLower {
				if _, canonical, ok := customGroupKey("db", lowerKey); ok {
					v, ok := lookupDBValue(lb, canonical)
					if !ok {
						continue
					}
					fv, err := sanitizeDBValue(canonical, v)
					if err != nil {
						return dbTargets{}, fmt.Errorf("lower baseline: %w", err)
					}
					exp[canonical] = fv
					out.target[canonical] = fv
					if _, ok := out.display[canonical]; !ok {
						out.display[canonical] = lookupDBDisplayKey(lb, canonical)
						if out.display[canonical] == "" {
							out.display[canonical] = canonical
						}
					}
				}
			}
			out.expected[lb.key] = exp
			continue
		}
		canonLower := map[string]string{}
		for lowerKey := range lb.effByLower {
			if g, canonical, ok := customGroupKey("db", lowerKey); ok {
				canonLower[canonical] = g
			}
		}
		for lowerKey := range hb.effByLower {
			if g, canonical, ok := customGroupKey("db", lowerKey); ok {
				canonLower[canonical] = g
			}
		}
		for canonical, group := range canonLower {
			lv, lok := lookupDBValue(lb, canonical)
			hv, hok := lookupDBValue(hb, canonical)
			if !lok && !hok {
				continue
			}
			if !lok {
				lv = hv
				lok = true
			}
			if !hok {
				hv = lv
				hok = true
			}
			a, err := sanitizeDBValue(canonical, lv)
			if err != nil {
				return dbTargets{}, fmt.Errorf("lower baseline: %w", err)
			}
			b, err := sanitizeDBValue(canonical, hv)
			if err != nil {
				return dbTargets{}, fmt.Errorf("upper baseline: %w", err)
			}
			v := interpolateCustomValue(canonical, a, b, gt[group])
			exp[canonical] = v
			out.target[canonical] = v
			if _, ok := out.display[canonical]; !ok {
				out.display[canonical] = lookupDBDisplayKey(lb, canonical)
				if out.display[canonical] == "" {
					out.display[canonical] = canonical
				}
			}
		}
		out.expected[lb.key] = exp
	}
	return out, nil
}

func lookupDBValue(b *dbBlock, canonical string) (string, bool) {
	lower := strings.ToLower(canonical)
	k, ok := b.effByLower[lower]
	if !ok {
		return "", false
	}
	return b.effective[k], true
}

func lookupDBDisplayKey(b *dbBlock, canonical string) string {
	lower := strings.ToLower(canonical)
	if k, ok := b.effByLower[lower]; ok {
		return k
	}
	for _, f := range b.fields {
		if strings.EqualFold(f.key, canonical) {
			return f.key
		}
	}
	return canonical
}

type dbLineEdit struct {
	value    string
	key      string
	original string
}

func replaceDBLineValue(orig, newValue string) (string, bool) {
	idx := strings.Index(orig, "//")
	comment := ""
	code := orig
	if idx >= 0 {
		code = orig[:idx]
		comment = orig[idx:]
	}
	eq := strings.IndexByte(code, '=')
	if eq < 0 {
		return orig, false
	}
	rest := code[eq+1:]
	trimmed := strings.TrimLeft(rest, " \t")
	lead := rest[:len(rest)-len(trimmed)]
	if strings.TrimRight(trimmed, " \t") == "" {
		return orig, false
	}
	trailLen := len(trimmed) - len(strings.TrimRight(trimmed, " \t"))
	trail := ""
	if trailLen > 0 {
		trail = trimmed[len(trimmed)-trailLen:]
	}
	return code[:eq+1] + lead + newValue + trail + comment, true
}

func cloneCustomDB(doc dbDocument) dbDocument {
	out := dbDocument{lines: append([]rawTextLine(nil), doc.lines...), blocks: make([]*dbBlock, 0, len(doc.blocks))}
	for _, b := range doc.blocks {
		nb := *b
		nb.types = append([]string(nil), b.types...)
		nb.fields = append([]dbField(nil), b.fields...)
		out.blocks = append(out.blocks, &nb)
	}
	return out
}

func sortedCustomFloatKeys(m map[string]float64) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func generateCustomDB(low, high dbDocument, sliders CustomSliders) ([]byte, dbTargets, error) {
	targets, err := customDBTargets(low, high, sliders)
	if err != nil {
		return nil, dbTargets{}, err
	}
	outLines := make([]rawTextLine, len(low.lines))
	copy(outLines, low.lines)
	low = cloneCustomDB(low)
	newDefaults := map[string]float64{}
	newTemplates := map[string]map[string]float64{}
	for _, lb := range low.blocks {
		var hb *dbBlock
		for _, b := range high.blocks {
			if b.key == lb.key {
				hb = b
				break
			}
		}
		desired := targets.expected[lb.key]
		explicit := map[string]dbLineEdit{}
		for _, f := range lb.fields {
			if _, canonical, ok := customGroupKey("db", f.key); ok {
				val, ok := desired[canonical]
				if !ok {
					continue
				}
				if _, err := sanitizeDBValue(canonical, f.value); err != nil {
					return nil, dbTargets{}, fmt.Errorf("lower baseline: %w", err)
				}
				if hb != nil {
					if upperVal, ok := lookupDBValue(hb, canonical); ok {
						if _, err := sanitizeDBValue(canonical, upperVal); err != nil {
							return nil, dbTargets{}, fmt.Errorf("upper baseline: %w", err)
						}
					}
				}
				repl, ok := replaceDBLineValue(outLines[f.lineIndex].body, formatCustomNumber(val))
				if !ok {
					return nil, dbTargets{}, fmt.Errorf("cannot update %s", canonical)
				}
				outLines[f.lineIndex].body = repl
				explicit[canonical] = dbLineEdit{value: formatCustomNumber(val), key: f.key, original: f.value}
			}
		}
		inherited := map[string]float64{}
		switch lb.kind {
		case 'D':
			for _, k := range sortedCustomFloatKeys(desired) {
				inherited[k] = desired[k]
			}
			newDefaults = inherited
			for _, k := range sortedCustomFloatKeys(desired) {
				v := desired[k]
				if _, ok := explicit[k]; !ok {
					display := targets.display[k]
					insertDBFieldLine(&outLines, lb.endLine, &low, k, display, v)
					explicit[k] = dbLineEdit{value: formatCustomNumber(v), key: display}
				}
			}
		case 'T':
			for k, v := range newDefaults {
				inherited[k] = v
			}
			for k, e := range explicit {
				if v, ok := parseCustomNumber(e.value); ok {
					inherited[k] = v
				}
			}
			for _, k := range sortedCustomFloatKeys(desired) {
				v := desired[k]
				if cur, ok := inherited[k]; !ok || math.Abs(cur-v) > 1e-9 {
					display := targets.display[k]
					insertDBFieldLine(&outLines, lb.endLine, &low, k, display, v)
					inherited[k] = v
				}
			}
			tpl := map[string]float64{}
			for k, v := range inherited {
				tpl[k] = v
			}
			newTemplates[lb.name] = tpl
		case 'P':
			for k, v := range newDefaults {
				inherited[k] = v
			}
			for _, t := range lb.types {
				tmpl, ok := newTemplates[t]
				if !ok {
					return nil, dbTargets{}, fmt.Errorf("missing generated template %q", t)
				}
				for k, v := range tmpl {
					inherited[k] = v
				}
			}
			for k, e := range explicit {
				if v, ok := parseCustomNumber(e.value); ok {
					inherited[k] = v
				}
			}
			for _, k := range sortedCustomFloatKeys(desired) {
				v := desired[k]
				if cur, ok := inherited[k]; !ok || math.Abs(cur-v) > 1e-9 {
					display := targets.display[k]
					insertDBFieldLine(&outLines, lb.endLine, &low, k, display, v)
					inherited[k] = v
				}
			}
		}
	}
	text := joinTextLines(outLines)
	gen, err := parseCustomDB(text)
	if err != nil {
		return nil, dbTargets{}, fmt.Errorf("generated profile parse: %w", err)
	}
	if err := resolveCustomDB(gen); err != nil {
		return nil, dbTargets{}, fmt.Errorf("generated profile resolve: %w", err)
	}
	for _, gb := range gen.blocks {
		exp, ok := targets.expected[gb.key]
		if !ok {
			return nil, dbTargets{}, errors.New("generated profile structure changed")
		}
		for canonical, want := range exp {
			val, ok := lookupDBValue(gb, canonical)
			if !ok {
				return nil, dbTargets{}, fmt.Errorf("generated profile missing %s", canonical)
			}
			got, err := sanitizeDBValue(canonical, val)
			if err != nil {
				return nil, dbTargets{}, fmt.Errorf("generated profile invalid %s", canonical)
			}
			if math.Abs(got-want) > 1e-4 {
				return nil, dbTargets{}, fmt.Errorf("generated profile value mismatch for %s", canonical)
			}
		}
	}
	return []byte(text), targets, nil
}

func insertDBFieldLine(lines *[]rawTextLine, endLine int, doc *dbDocument, canonical, display string, value float64) {
	indent := "        "
	if len(doc.blocks) > 0 {
		for _, b := range doc.blocks {
			if b.endLine == endLine && len(b.fields) > 0 {
				body := (*lines)[b.fields[0].lineIndex].body
				trimmed := strings.TrimLeft(body, " \t")
				indent = body[:len(body)-len(trimmed)]
				break
			}
		}
	}
	line := rawTextLine{body: indent + display + " = " + formatCustomNumber(value), eol: defaultNewline(*lines)}
	*lines = append(*lines, rawTextLine{})
	copy((*lines)[endLine+1:], (*lines)[endLine:])
	(*lines)[endLine] = line
	adjustDBLineIndexes(doc, endLine)
}

func adjustDBLineIndexes(doc *dbDocument, insertedAt int) {
	for _, b := range doc.blocks {
		if b.startLine > insertedAt {
			b.startLine++
		}
		if b.endLine >= insertedAt {
			b.endLine++
		}
		for i := range b.fields {
			if b.fields[i].lineIndex > insertedAt {
				b.fields[i].lineIndex++
			}
		}
	}
}

func validateKV3Structure(text string) error {
	tokens, err := lexKV3(text)
	if err != nil {
		return err
	}
	i := 0
	if _, err := parseKV3Value(tokens, &i); err != nil {
		return err
	}
	if i != len(tokens) {
		return errors.New("trailing kv3 data")
	}
	return nil
}

type kv3Token struct {
	kind byte
	text string
}

func lexKV3(s string) ([]kv3Token, error) {
	var out []kv3Token
	for i := 0; i < len(s); {
		c := s[i]
		switch {
		case c == ' ' || c == '\t' || c == '\r' || c == '\n':
			i++
		case strings.HasPrefix(s[i:], "//"):
			j := strings.IndexByte(s[i:], '\n')
			if j < 0 {
				return out, nil
			}
			i += j + 1
		case strings.HasPrefix(s[i:], "<!--"):
			j := strings.Index(s[i+4:], "-->")
			if j < 0 {
				return nil, errors.New("unterminated kv3 comment")
			}
			i += 4 + j + 3
		case c == '{' || c == '}' || c == '[' || c == ']' || c == '=' || c == ',':
			out = append(out, kv3Token{kind: c, text: string(c)})
			i++
		case c == '"':
			start := i
			i++
			for i < len(s) {
				if s[i] == '\\' {
					i += 2
					continue
				}
				if s[i] == '"' {
					i++
					break
				}
				i++
			}
			if i > len(s) || s[i-1] != '"' {
				return nil, errors.New("unterminated kv3 string")
			}
			out = append(out, kv3Token{kind: 's', text: s[start:i]})
		case c == '+' || c == '-' || c == '.' || (c >= '0' && c <= '9'):
			start := i
			i++
			for i < len(s) && (s[i] == '.' || s[i] == '+' || s[i] == '-' || (s[i] >= '0' && s[i] <= '9') || s[i] == 'e' || s[i] == 'E') {
				i++
			}
			tok := s[start:i]
			if _, ok := parseCustomNumber(tok); !ok {
				return nil, fmt.Errorf("invalid kv3 number %q", tok)
			}
			out = append(out, kv3Token{kind: 'n', text: tok})
		case (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_':
			start := i
			i++
			for i < len(s) && ((s[i] >= 'a' && s[i] <= 'z') || (s[i] >= 'A' && s[i] <= 'Z') || (s[i] >= '0' && s[i] <= '9') || s[i] == '_') {
				i++
			}
			out = append(out, kv3Token{kind: 'i', text: s[start:i]})
		default:
			return nil, fmt.Errorf("invalid kv3 token %q", string(c))
		}
	}
	return out, nil
}

func parseKV3Value(tokens []kv3Token, i *int) (bool, error) {
	if *i >= len(tokens) {
		return false, errors.New("unexpected end of kv3")
	}
	tok := tokens[*i]
	*i++
	switch tok.kind {
	case '{':
		for {
			if *i >= len(tokens) {
				return false, errors.New("unterminated kv3 object")
			}
			if tokens[*i].kind == '}' {
				*i++
				return false, nil
			}
			if tokens[*i].kind == ',' {
				*i++
				continue
			}
			if tokens[*i].kind != 'i' {
				return false, errors.New("expected kv3 key")
			}
			*i++
			if *i >= len(tokens) || tokens[*i].kind != '=' {
				return false, errors.New("expected kv3 assignment")
			}
			*i++
			if _, err := parseKV3Value(tokens, i); err != nil {
				return false, err
			}
		}
	case '[':
		for {
			if *i >= len(tokens) {
				return false, errors.New("unterminated kv3 array")
			}
			if tokens[*i].kind == ']' {
				*i++
				return false, nil
			}
			if tokens[*i].kind == ',' {
				*i++
				continue
			}
			if _, err := parseKV3Value(tokens, i); err != nil {
				return false, err
			}
		}
	case 'n', 's', 'i':
		return tok.kind == 'i' && tok.text == "true", nil
	default:
		return false, errors.New("unexpected kv3 token")
	}
}

var kv3ScalarLineRe = regexp.MustCompile(`^([ \t]*)([A-Za-z_][A-Za-z0-9_]*)([ \t]*=[ \t]*)([+-]?(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+))([ \t]*)(//.*)?$`)

type kv3Doc struct {
	lines   []rawTextLine
	scalars map[string]float64
	keys    map[string]string
}

func parseCustomKV3(text string, kind string) (kv3Doc, map[string]float64, error) {
	if err := validateKV3Structure(text); err != nil {
		return kv3Doc{}, nil, err
	}
	doc := kv3Doc{lines: splitTextLines(text), scalars: map[string]float64{}, keys: map[string]string{}}
	for _, line := range doc.lines {
		m := kv3ScalarLineRe.FindStringSubmatch(line.body)
		if m == nil {
			code := line.body
			if idx := strings.Index(code, "//"); idx >= 0 {
				code = code[:idx]
			}
			if idx := strings.IndexByte(code, '='); idx >= 0 {
				key := strings.TrimSpace(code[:idx])
				if _, _, ok := customGroupKey(kind, key); ok {
					return kv3Doc{}, nil, fmt.Errorf("invalid scalar line for %s", key)
				}
			}
			continue
		}
		key := m[2]
		_, canonical, ok := customGroupKey(kind, key)
		if !ok {
			continue
		}
		v, ok := parseCustomNumber(m[4])
		if !ok {
			return kv3Doc{}, nil, fmt.Errorf("invalid numeric value for %s", key)
		}
		doc.scalars[canonical] = v
		doc.keys[canonical] = key
	}
	return doc, doc.scalars, nil
}

func customKV3Targets(low, high kv3Doc, sliders CustomSliders, kind string) (map[string]float64, error) {
	gt := customGroupT(sliders)
	targets := map[string]float64{}
	for _, g := range []string{"timing", "motion", "precision"} {
		for _, key := range customGroups[g][kind] {
			lv, lok := low.scalars[key]
			hv, hok := high.scalars[key]
			if !lok && !hok {
				continue
			}
			if !lok {
				lv = hv
			}
			if !hok {
				hv = lv
			}
			targets[key] = interpolateCustomValue(key, lv, hv, gt[g])
		}
	}
	return targets, nil
}

func generateCustomKV3(low, high kv3Doc, sliders CustomSliders, kind string) ([]byte, map[string]float64, error) {
	targets, err := customKV3Targets(low, high, sliders, kind)
	if err != nil {
		return nil, nil, err
	}
	outLines := make([]rawTextLine, len(low.lines))
	copy(outLines, low.lines)
	seen := map[string]bool{}
	for i, line := range outLines {
		m := kv3ScalarLineRe.FindStringSubmatch(line.body)
		if m == nil {
			continue
		}
		key := m[2]
		_, canonical, ok := customGroupKey(kind, key)
		if !ok {
			continue
		}
		target, ok := targets[canonical]
		if !ok {
			return nil, nil, fmt.Errorf("no target for %s", canonical)
		}
		code := m[1] + key + m[3] + formatCustomNumber(target) + m[5]
		if m[6] != "" {
			code += m[6]
		}
		outLines[i].body = code
		seen[canonical] = true
	}
	for _, canonical := range sortedCustomFloatKeys(targets) {
		if !seen[canonical] {
			return nil, nil, fmt.Errorf("missing target line for %s", canonical)
		}
	}
	text := joinTextLines(outLines)
	_, scalars, err := parseCustomKV3(text, kind)
	if err != nil {
		return nil, nil, fmt.Errorf("generated kv3 parse: %w", err)
	}
	for key, want := range targets {
		got, ok := scalars[key]
		if !ok {
			return nil, nil, fmt.Errorf("generated kv3 missing %s", key)
		}
		if math.Abs(got-want) > 1e-4 {
			return nil, nil, fmt.Errorf("generated kv3 mismatch for %s", key)
		}
	}
	return []byte(text), targets, nil
}

type customBaselinePair struct {
	lowerLevel  string
	upperLevel  string
	lowerRaw    []byte
	upperRaw    []byte
	lowerHash   string
	upperHash   string
	lowerVPK    vpkArchive
	upperVPK    vpkArchive
	lowDB       dbDocument
	highDB      dbDocument
	lowRush     kv3Doc
	highRush    kv3Doc
	lowRetakes  kv3Doc
	highRetakes kv3Doc
}

func findCustomBaselineVPK(csgo, level string) ([]byte, string, error) {
	path := filepath.Join(csgo, "overrides", level, "botprofile.vpk")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, "", fmt.Errorf("custom difficulty baseline unavailable: %s baseline profile missing or unreadable", level)
	}
	sum := sha256.Sum256(data)
	return data, hex.EncodeToString(sum[:]), nil
}

func loadCustomBaselinePair(csgo, rangeName string) (customBaselinePair, error) {
	lower, upper, err := customRangeLevels(rangeName)
	if err != nil {
		return customBaselinePair{}, err
	}
	lraw, lhash, err := findCustomBaselineVPK(csgo, lower)
	if err != nil {
		return customBaselinePair{}, err
	}
	uraw, uhash, err := findCustomBaselineVPK(csgo, upper)
	if err != nil {
		return customBaselinePair{}, err
	}
	lvpk, err := readCustomVPK(lraw)
	if err != nil {
		return customBaselinePair{}, fmt.Errorf("custom difficulty baseline invalid: %s profile archive is malformed", lower)
	}
	uvpk, err := readCustomVPK(uraw)
	if err != nil {
		return customBaselinePair{}, fmt.Errorf("custom difficulty baseline invalid: %s profile archive is malformed", upper)
	}
	pair := customBaselinePair{
		lowerLevel: lower, upperLevel: upper,
		lowerRaw: lraw, upperRaw: uraw,
		lowerHash: lhash, upperHash: uhash,
		lowerVPK: lvpk, upperVPK: uvpk,
	}
	required := []struct {
		ext, path, name string
	}{
		{"db", " ", "botprofile"},
		{"kv3", "scripts/ai/rush", "bt_config"},
		{"kv3", "scripts/ai/retakes", "bt_config"},
	}
	for _, req := range required {
		if _, ok := lvpk.entry(req.ext, req.path, req.name); !ok {
			return customBaselinePair{}, fmt.Errorf("custom difficulty baseline invalid: %s profile archive is missing %s/%s", lower, req.path, req.name)
		}
		if _, ok := uvpk.entry(req.ext, req.path, req.name); !ok {
			return customBaselinePair{}, fmt.Errorf("custom difficulty baseline invalid: %s profile archive is missing %s/%s", upper, req.path, req.name)
		}
	}
	dbEntry, _ := lvpk.entry("db", " ", "botprofile")
	udbEntry, _ := uvpk.entry("db", " ", "botprofile")
	pair.lowDB, err = parseCustomDB(string(dbEntry.data))
	if err != nil {
		return customBaselinePair{}, fmt.Errorf("custom difficulty baseline invalid: %s profile is malformed", lower)
	}
	pair.highDB, err = parseCustomDB(string(udbEntry.data))
	if err != nil {
		return customBaselinePair{}, fmt.Errorf("custom difficulty baseline invalid: %s profile is malformed", upper)
	}
	if err := resolveCustomDB(pair.lowDB); err != nil {
		return customBaselinePair{}, fmt.Errorf("custom difficulty baseline invalid: %s profile is malformed", lower)
	}
	if err := resolveCustomDB(pair.highDB); err != nil {
		return customBaselinePair{}, fmt.Errorf("custom difficulty baseline invalid: %s profile is malformed", upper)
	}
	if _, err := customDBTargets(pair.lowDB, pair.highDB, DefaultCustomSliders()); err != nil {
		return customBaselinePair{}, fmt.Errorf("custom difficulty baseline invalid: %s/%s profiles cannot be paired", lower, upper)
	}
	loadKV3 := func(vpk vpkArchive, path, level string) (kv3Doc, error) {
		e, _ := vpk.entry("kv3", path, "bt_config")
		doc, _, err := parseCustomKV3(string(e.data), "bt")
		if err != nil {
			return kv3Doc{}, fmt.Errorf("custom difficulty baseline invalid: %s %s config is malformed", level, path)
		}
		return doc, nil
	}
	if pair.lowRush, err = loadKV3(lvpk, "scripts/ai/rush", lower); err != nil {
		return customBaselinePair{}, err
	}
	if pair.lowRetakes, err = loadKV3(lvpk, "scripts/ai/retakes", lower); err != nil {
		return customBaselinePair{}, err
	}
	if pair.highRush, err = loadKV3(uvpk, "scripts/ai/rush", upper); err != nil {
		return customBaselinePair{}, err
	}
	if pair.highRetakes, err = loadKV3(uvpk, "scripts/ai/retakes", upper); err != nil {
		return customBaselinePair{}, err
	}
	if _, err := customKV3Targets(pair.lowRush, pair.highRush, DefaultCustomSliders(), "bt"); err != nil {
		return customBaselinePair{}, fmt.Errorf("custom difficulty baseline invalid: %s/%s configs cannot be paired", lower, upper)
	}
	if _, err := customKV3Targets(pair.lowRetakes, pair.highRetakes, DefaultCustomSliders(), "bt"); err != nil {
		return customBaselinePair{}, fmt.Errorf("custom difficulty baseline invalid: %s/%s configs cannot be paired", lower, upper)
	}
	return pair, nil
}

type customRangesCacheEntry struct {
	stamps  [3]fileStamp
	present [3]bool
	ranges  []string
}

var (
	customRangesCacheMu sync.Mutex
	customRangesCache   = map[string]customRangesCacheEntry{}
)

func availableCustomRanges(csgo string) []string {
	if csgo == "" {
		return nil
	}
	key := filepath.Clean(csgo)
	var stamps [3]fileStamp
	var present [3]bool
	for i, level := range DifficultyLevels {
		if st, err := statStamp(filepath.Join(csgo, "overrides", level, "botprofile.vpk")); err == nil {
			stamps[i] = st
			present[i] = true
		}
	}
	customRangesCacheMu.Lock()
	entry, ok := customRangesCache[key]
	customRangesCacheMu.Unlock()
	if ok && entry.stamps == stamps && entry.present == present {
		return append([]string(nil), entry.ranges...)
	}
	var out []string
	for _, rangeName := range customRanges {
		if _, err := loadCustomBaselinePair(csgo, rangeName); err == nil {
			out = append(out, rangeName)
		}
	}
	customRangesCacheMu.Lock()
	customRangesCache[key] = customRangesCacheEntry{stamps: stamps, present: present, ranges: append([]string(nil), out...)}
	customRangesCacheMu.Unlock()
	return out
}

func BuildCustomProfile(csgo string, recipe CustomRecipe) ([]byte, error) {
	if err := recipe.Validate(); err != nil {
		return nil, err
	}
	pair, err := loadCustomBaselinePair(csgo, recipe.Range)
	if err != nil {
		return nil, err
	}
	sliders := recipe.Sliders()
	if sliders.Timing == 0 && sliders.Motion == 0 && sliders.Precision == 0 {
		return append([]byte(nil), pair.lowerRaw...), nil
	}
	if sliders.Timing == 100 && sliders.Motion == 100 && sliders.Precision == 100 {
		return append([]byte(nil), pair.upperRaw...), nil
	}
	dbBytes, dbTargets, err := generateCustomDB(pair.lowDB, pair.highDB, sliders)
	if err != nil {
		return nil, fmt.Errorf("custom difficulty generation failed: profile %w", err)
	}
	rushBytes, rushTargets, err := generateCustomKV3(pair.lowRush, pair.highRush, sliders, "bt")
	if err != nil {
		return nil, fmt.Errorf("custom difficulty generation failed: rush config %w", err)
	}
	retakesBytes, retakesTargets, err := generateCustomKV3(pair.lowRetakes, pair.highRetakes, sliders, "bt")
	if err != nil {
		return nil, fmt.Errorf("custom difficulty generation failed: retakes config %w", err)
	}
	repl := map[string][]byte{
		"db\x00 \x00botprofile":                  dbBytes,
		"kv3\x00scripts/ai/rush\x00bt_config":    rushBytes,
		"kv3\x00scripts/ai/retakes\x00bt_config": retakesBytes,
	}
	out, err := rebuildCustomVPK(pair.lowerVPK, repl)
	if err != nil {
		return nil, fmt.Errorf("custom difficulty generation failed: vpk rebuild %w", err)
	}
	if err := validateGeneratedCustomVPK(out, pair, sliders, dbTargets, rushTargets, retakesTargets); err != nil {
		return nil, fmt.Errorf("custom difficulty validation failed: %w", err)
	}
	return out, nil
}

func validateGeneratedCustomVPK(data []byte, pair customBaselinePair, sliders CustomSliders, dbTargets dbTargets, rushTargets, retakesTargets map[string]float64) error {
	gen, err := readCustomVPK(data)
	if err != nil {
		return errors.New("generated vpk cannot be reparsed")
	}
	if len(gen.entries) != len(pair.lowerVPK.entries) {
		return errors.New("generated vpk entry set changed")
	}
	checkUnchanged := func(ext, path, name string) (vpkEntry, error) {
		if _, ok := pair.lowerVPK.entry(ext, path, name); !ok {
			return vpkEntry{}, errors.New("lower baseline missing required entry")
		}
		b, ok := gen.entry(ext, path, name)
		if !ok {
			return vpkEntry{}, errors.New("generated vpk missing required entry")
		}
		return b, nil
	}
	type kvReq struct {
		ext, path, name string
	}
	for _, e := range pair.lowerVPK.entries {
		if (e.ext == "db" && e.path == " " && e.name == "botprofile") ||
			(e.ext == "kv3" && (e.path == "scripts/ai/rush" || e.path == "scripts/ai/retakes") && e.name == "bt_config") {
			continue
		}
		g, ok := gen.entry(e.ext, e.path, e.name)
		if !ok || !bytes.Equal(g.data, e.data) || g.ext != e.ext || g.path != e.path || g.name != e.name {
			return fmt.Errorf("generated vpk changed untouched entry %s/%s", e.path, e.name)
		}
	}
	genDBEntry, err := checkUnchanged("db", " ", "botprofile")
	if err != nil {
		return err
	}
	genDB, err := parseCustomDB(string(genDBEntry.data))
	if err != nil {
		return errors.New("generated profile cannot be parsed")
	}
	if err := resolveCustomDB(genDB); err != nil {
		return errors.New("generated profile cannot be resolved")
	}
	if len(genDB.blocks) != len(pair.lowDB.blocks) {
		return errors.New("generated profile block count changed")
	}
	for _, b := range genDB.blocks {
		want, ok := dbTargets.expected[b.key]
		if !ok {
			return errors.New("generated profile block changed")
		}
		for canonical, w := range want {
			v, ok := lookupDBValue(b, canonical)
			if !ok {
				return fmt.Errorf("generated profile missing %s", canonical)
			}
			got, err := sanitizeDBValue(canonical, v)
			if err != nil {
				return fmt.Errorf("generated profile invalid %s", canonical)
			}
			if math.Abs(got-w) > 1e-4 {
				return fmt.Errorf("generated profile mismatch for %s", canonical)
			}
		}
	}
	checkKV3 := func(path string, targets map[string]float64) error {
		e, err := checkUnchanged("kv3", path, "bt_config")
		if err != nil {
			return err
		}
		_, scalars, err := parseCustomKV3(string(e.data), "bt")
		if err != nil {
			return fmt.Errorf("%s config is malformed", path)
		}
		for k, w := range targets {
			got, ok := scalars[k]
			if !ok {
				return fmt.Errorf("%s config missing %s", path, k)
			}
			if math.Abs(got-w) > 1e-4 {
				return fmt.Errorf("%s config mismatch for %s", path, k)
			}
		}
		return nil
	}
	if err := checkKV3("scripts/ai/rush", rushTargets); err != nil {
		return err
	}
	return checkKV3("scripts/ai/retakes", retakesTargets)
}

func validateStoredCustomVPK(data []byte) error {
	vpk, err := readCustomVPK(data)
	if err != nil {
		return err
	}
	dbEntry, ok := vpk.entry("db", " ", "botprofile")
	if !ok {
		return errors.New("missing profile")
	}
	db, err := parseCustomDB(string(dbEntry.data))
	if err != nil {
		return err
	}
	if len(db.blocks) == 0 {
		return errors.New("empty profile")
	}
	for _, b := range db.blocks {
		for _, f := range b.fields {
			if _, canonical, ok := customGroupKey("db", f.key); ok {
				if _, err := sanitizeDBValue(canonical, f.value); err != nil {
					return err
				}
			}
		}
	}
	if err := resolveCustomDB(db); err != nil {
		return err
	}
	for _, path := range []string{"scripts/ai/rush", "scripts/ai/retakes"} {
		e, ok := vpk.entry("kv3", path, "bt_config")
		if !ok {
			return errors.New("missing config")
		}
		if _, _, err := parseCustomKV3(string(e.data), "bt"); err != nil {
			return err
		}
	}
	return nil
}
