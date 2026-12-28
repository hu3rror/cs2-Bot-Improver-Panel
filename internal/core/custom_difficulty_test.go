package core

import (
	"bytes"
	"errors"
	"fmt"
	"hash/crc32"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type customTestFile struct {
	ext  string
	path string
	name string
	data []byte
}

func customTestVPK(t *testing.T, files []customTestFile) []byte {
	t.Helper()
	var base vpkArchive
	var dataSection []byte
	for _, f := range files {
		data := append([]byte(nil), f.data...)
		base.entries = append(base.entries, vpkEntry{
			ext: f.ext, path: f.path, name: f.name,
			crc: crc32.ChecksumIEEE(data), off: uint32(len(dataSection)),
			length: uint32(len(data)), data: data,
		})
		dataSection = append(dataSection, data...)
	}
	base.dataSection = dataSection
	out, err := rebuildCustomVPK(base, nil)
	if err != nil {
		t.Fatalf("build test vpk: %v", err)
	}
	return out
}

func customTestScale(level, seed int) float64 {
	return float64(level) * (1 + 0.5*float64(seed))
}

func customTestKV3Text(level, seed, variant int) string {
	var b strings.Builder
	b.WriteString("<!-- custom fixture -->\n{\n\tdefault =\n\t{\n\t\t// keep comment\n")
	i := 0
	for _, g := range []string{"timing", "motion", "precision"} {
		for _, key := range customGroups[g]["bt"] {
			val := (0.05 + 0.01*float64(i)) * customTestScale(level, seed) * (1 + 0.2*float64(variant))
			fmt.Fprintf(&b, "\t\t%s = %s // keep %s\n", key, formatCustomNumber(val), key)
			i++
		}
	}
	b.WriteString("\t\tunknown_scalar = 42\n\t\tattack =\n\t\t[\n\t\t\t// keep array\n\t\t\t[ 1.0, 2.0 ],\n\t\t\t[ -1.0, -1.0 ]\n\t\t]\n\t}\n}\n")
	return b.String()
}

func customTestDBValues(level, seed int) map[string]string {
	scale := customTestScale(level, seed)
	malformed := strings.Repeat("9", 30) + ".9.9.9.9"
	maxAccel := formatCustomNumber(2000 * scale)
	if level == 3 {
		maxAccel = malformed
	}
	return map[string]string{
		"ReactionTime":                formatCustomNumber(0.1 * scale),
		"AttackDelay":                 formatCustomNumber(0.05 * scale),
		"LookAngleMaxAccelNormal":     maxAccel,
		"LookAngleStiffnessNormal":    formatCustomNumber(100 * scale),
		"LookAngleDampingNormal":      formatCustomNumber(25 * scale),
		"LookAngleMaxAccelAttacking":  maxAccel,
		"LookAngleStiffnessAttacking": formatCustomNumber(150 * scale),
		"LookAngleDampingAttacking":   formatCustomNumber(30 * scale),
	}
}

func customTestDBText(level, seed int) string {
	values := customTestDBValues(level, seed)
	scale := customTestScale(level, seed)
	var b strings.Builder
	b.WriteString("// fixture profile\nDefault\n")
	for _, g := range []string{"timing", "motion"} {
		for _, key := range customGroups[g]["db"] {
			fmt.Fprintf(&b, "\t%s = %s // keep %s\n", key, values[key], key)
		}
	}
	b.WriteString("\tSkill = 100\n\tWeaponPreference = ak47\n\tWeaponPreference = m4a1\n\tCustomField = keep\nEnd\n\n")
	b.WriteString("Template Base\n\tAggression = 50\n")
	fmt.Fprintf(&b, "\tReactionTime = %s // template override\nEnd\n\n", formatCustomNumber(0.12*scale))
	b.WriteString("Template Persona\n\tTeamwork = 90\nEnd\n\n")
	b.WriteString("Persona+Base \"ak47\"\n")
	fmt.Fprintf(&b, "\tAttackDelay = %s // profile override\n", formatCustomNumber(0.07*scale))
	b.WriteString("\tWeaponPreference = awp\nEnd\n\n")
	b.WriteString("Persona+Base \"awp\"\n")
	fmt.Fprintf(&b, "\tLookAngleMaxAccelNormal = %s\nEnd\n", formatCustomNumber(2500*scale))
	return b.String()
}

func customTestBaselineFiles(level, seed int) []customTestFile {
	return []customTestFile{
		{ext: "db", path: " ", name: "botprofile", data: []byte(customTestDBText(level, seed))},
		{ext: "kv3", path: "scripts/ai/rush", name: "bt_config", data: []byte(customTestKV3Text(level, seed, 0))},
		{ext: "kv3", path: "scripts/ai/retakes", name: "bt_config", data: []byte(customTestKV3Text(level, seed, 1))},
		{ext: "txt", path: "data", name: "notes", data: []byte("untouched entry\n")},
	}
}

func writeCustomBaseline(t *testing.T, csgo string, level int, seed int) []byte {
	t.Helper()
	name := DifficultyLevels[level-1]
	dir := filepath.Join(csgo, "overrides", name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	data := customTestVPK(t, customTestBaselineFiles(level, seed))
	if err := os.WriteFile(filepath.Join(dir, "botprofile.vpk"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	return data
}

func writeCustomBaselines(t *testing.T, csgo string, seed int) map[string][]byte {
	t.Helper()
	out := map[string][]byte{}
	for level, name := range DifficultyLevels {
		out[name] = writeCustomBaseline(t, csgo, level+1, seed)
	}
	return out
}

func customTestCSGO(t *testing.T, seed int) (string, map[string][]byte) {
	t.Helper()
	csgo := t.TempDir()
	return csgo, writeCustomBaselines(t, csgo, seed)
}

func customTestRecipe(rangeName string, timing, motion, precision int) CustomRecipe {
	r := DefaultCustomRecipe()
	r.Range = rangeName
	r.Ranges[rangeName] = CustomSliders{Timing: timing, Motion: motion, Precision: precision}
	return r
}

func customVPKEntry(t *testing.T, data []byte, ext, path, name string) []byte {
	t.Helper()
	vpk, err := readCustomVPK(data)
	if err != nil {
		t.Fatalf("read vpk: %v", err)
	}
	e, ok := vpk.entry(ext, path, name)
	if !ok {
		t.Fatalf("missing vpk entry %s/%s/%s", ext, path, name)
	}
	return e.data
}

func TestCustomRecipeJSONMigrationAndValidation(t *testing.T) {
	recipe, err := CustomRecipeFromJSON([]byte(`{"timing":25,"motion":50,"precision":75}`))
	if err != nil {
		t.Fatal(err)
	}
	if recipe.Interpolation != "piecewise" || recipe.Range != CustomRangeLowMedium {
		t.Fatalf("unexpected defaults: %+v", recipe)
	}
	if got := recipe.Ranges[CustomRangeLowMedium]; got != (CustomSliders{Timing: 25, Motion: 50, Precision: 75}) {
		t.Fatalf("legacy migration lost values: %+v", got)
	}
	if got := recipe.Ranges[CustomRangeMediumHigh]; got != (CustomSliders{Timing: 75, Motion: 0, Precision: 25}) {
		t.Fatalf("unexpected medium_high defaults: %+v", got)
	}
	defaults := DefaultCustomRecipe()
	if got := defaults.Ranges[CustomRangeLowMedium]; got != (CustomSliders{Timing: 10, Motion: 40, Precision: 55}) {
		t.Fatalf("unexpected low_medium defaults: %+v", got)
	}
	if got := defaults.Ranges[CustomRangeMediumHigh]; got != (CustomSliders{Timing: 75, Motion: 0, Precision: 25}) {
		t.Fatalf("unexpected medium_high defaults: %+v", got)
	}
	invalid := []string{
		`{"interpolation":"linear"}`,
		`{"range":"low_high"}`,
		`{"ranges":{"low_medium":{"timing":101}}}`,
		`{"ranges":{"unknown":{}}}`,
		`{"timing":10,"ranges":{"low_medium":{}}}`,
		`{"timing":10} trailing`,
		`{"unknown":true}`,
	}
	for _, raw := range invalid {
		if _, err := CustomRecipeFromJSON([]byte(raw)); err == nil {
			t.Fatalf("expected recipe rejection for %s", raw)
		}
	}
}

func TestCustomDBAndKV3FixtureValidity(t *testing.T) {
	db := customTestDBText(3, 0)
	doc, err := parseCustomDB(db)
	if err != nil {
		t.Fatal(err)
	}
	if err := resolveCustomDB(doc); err != nil {
		t.Fatal(err)
	}
	low := customTestDBText(1, 0)
	lowDoc, err := parseCustomDB(low)
	if err != nil {
		t.Fatal(err)
	}
	if err := resolveCustomDB(lowDoc); err != nil {
		t.Fatal(err)
	}
	if _, err := customDBTargets(lowDoc, doc, CustomSliders{Timing: 50, Motion: 50, Precision: 50}); err != nil {
		t.Fatal(err)
	}
	for _, variant := range []int{0, 1} {
		text := customTestKV3Text(3, 0, variant)
		if _, _, err := parseCustomKV3(text, "bt"); err != nil {
			t.Fatalf("kv3 fixture invalid: %v", err)
		}
	}
}

func TestBuildCustomProfileEndpointsAndInterpolation(t *testing.T) {
	csgo, baselines := customTestCSGO(t, 0)
	lowMedium := customTestRecipe(CustomRangeLowMedium, 0, 0, 0)
	out, err := BuildCustomProfile(csgo, lowMedium)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(out, baselines["Low"]) {
		t.Fatal("low endpoint is not bit-identical to lower baseline")
	}
	mediumHigh := customTestRecipe(CustomRangeMediumHigh, 100, 100, 100)
	out, err = BuildCustomProfile(csgo, mediumHigh)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(out, baselines["High"]) {
		t.Fatal("high endpoint is not bit-identical to upper baseline")
	}
	mediumLow := customTestRecipe(CustomRangeMediumHigh, 0, 0, 0)
	out, err = BuildCustomProfile(csgo, mediumLow)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(out, baselines["Medium"]) {
		t.Fatal("medium_high lower endpoint is not bit-identical to Medium")
	}

	recipe := customTestRecipe(CustomRangeLowMedium, 55, 35, 75)
	first, err := BuildCustomProfile(csgo, recipe)
	if err != nil {
		t.Fatal(err)
	}
	second, err := BuildCustomProfile(csgo, recipe)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("generated profile is not deterministic")
	}
	if err := validateStoredCustomVPK(first); err != nil {
		t.Fatalf("generated profile failed stored validation: %v", err)
	}
	if bytes.Equal(first, baselines["Low"]) || bytes.Equal(first, baselines["Medium"]) {
		t.Fatal("interpolated profile unexpectedly matched a baseline")
	}

	lowerVPK, err := readCustomVPK(baselines["Low"])
	if err != nil {
		t.Fatal(err)
	}
	upperVPK, err := readCustomVPK(baselines["Medium"])
	if err != nil {
		t.Fatal(err)
	}
	genVPK, err := readCustomVPK(first)
	if err != nil {
		t.Fatal(err)
	}
	if len(genVPK.entries) != len(lowerVPK.entries) {
		t.Fatal("entry count changed")
	}
	untouched, _ := genVPK.entry("txt", "data", "notes")
	if string(untouched.data) != "untouched entry\n" {
		t.Fatal("untouched entry bytes changed")
	}
	rush := string(customVPKEntry(t, first, "kv3", "scripts/ai/rush", "bt_config"))
	if !strings.Contains(rush, "<!-- custom fixture -->") || !strings.Contains(rush, "// keep comment") ||
		!strings.Contains(rush, "unknown_scalar = 42") || !strings.Contains(rush, "[ 1.0, 2.0 ]") {
		t.Fatal("kv3 comments, unknown fields, or arrays were not preserved")
	}
	dbText := string(customVPKEntry(t, first, "db", " ", "botprofile"))
	if !strings.Contains(dbText, "CustomField = keep") || !strings.Contains(dbText, "WeaponPreference = ak47") ||
		!strings.Contains(dbText, "// template override") || !strings.Contains(dbText, "// profile override") {
		t.Fatal("profile unknown fields or comments were not preserved")
	}

	pair, err := loadCustomBaselinePair(csgo, CustomRangeLowMedium)
	if err != nil {
		t.Fatal(err)
	}
	genDB, err := parseCustomDB(dbText)
	if err != nil {
		t.Fatal(err)
	}
	if err := resolveCustomDB(genDB); err != nil {
		t.Fatal(err)
	}
	timingT := float64(recipe.Sliders().Timing) / 100
	motionT := float64(recipe.Sliders().Motion) / 100
	precisionT := float64(recipe.Sliders().Precision) / 100
	_ = precisionT
	for _, gb := range genDB.blocks {
		if gb.kind != 'P' {
			continue
		}
		var lb, ub *dbBlock
		for _, b := range pair.lowDB.blocks {
			if b.key == gb.key {
				lb = b
			}
		}
		for _, b := range pair.highDB.blocks {
			if b.key == gb.key {
				ub = b
			}
		}
		if lb == nil || ub == nil {
			t.Fatalf("missing baseline blocks for %s", gb.key)
		}
		for _, g := range []string{"timing", "motion"} {
			for _, canonical := range customGroups[g]["db"] {
				lvRaw, ok := lookupDBValue(lb, canonical)
				if !ok {
					t.Fatalf("lower missing %s", canonical)
				}
				uvRaw, ok := lookupDBValue(ub, canonical)
				if !ok {
					t.Fatalf("upper missing %s", canonical)
				}
				lv, err := sanitizeDBValue(canonical, lvRaw)
				if err != nil {
					t.Fatal(err)
				}
				uv, err := sanitizeDBValue(canonical, uvRaw)
				if err != nil {
					t.Fatal(err)
				}
				tv := timingT
				if g == "motion" {
					tv = motionT
				}
				want := interpolateCustomValue(canonical, lv, uv, tv)
				gotRaw, ok := lookupDBValue(gb, canonical)
				if !ok {
					t.Fatalf("generated profile %s missing %s", gb.key, canonical)
				}
				got, err := sanitizeDBValue(canonical, gotRaw)
				if err != nil {
					t.Fatal(err)
				}
				if math.Abs(got-want) > 1e-4 {
					t.Fatalf("%s %s = %v, want %v", gb.key, canonical, got, want)
				}
			}
		}
	}

	genRush, _, err := parseCustomKV3(rush, "bt")
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range []string{"timing", "motion", "precision"} {
		tv := timingT
		if g == "motion" {
			tv = motionT
		}
		if g == "precision" {
			tv = precisionT
		}
		for _, key := range customGroups[g]["bt"] {
			lv := pair.lowRush.scalars[key]
			uv := pair.highRush.scalars[key]
			want := interpolateCustomValue(key, lv, uv, tv)
			if math.Abs(genRush.scalars[key]-want) > 1e-4 {
				t.Fatalf("kv3 %s = %v, want %v", key, genRush.scalars[key], want)
			}
		}
	}
	retakes := customVPKEntry(t, first, "kv3", "scripts/ai/retakes", "bt_config")
	if bytes.Equal(retakes, customVPKEntry(t, baselines["Low"], "kv3", "scripts/ai/retakes", "bt_config")) {
		t.Fatal("retakes config was not regenerated")
	}

	precisionOnly := customTestRecipe(CustomRangeLowMedium, 0, 0, 100)
	out, err = BuildCustomProfile(csgo, precisionOnly)
	if err != nil {
		t.Fatal(err)
	}
	outDB, err := parseCustomDB(string(customVPKEntry(t, out, "db", " ", "botprofile")))
	if err != nil {
		t.Fatal(err)
	}
	if err := resolveCustomDB(outDB); err != nil {
		t.Fatal(err)
	}
	for _, b := range outDB.blocks {
		if b.kind != 'P' {
			continue
		}
		var lb *dbBlock
		for _, x := range pair.lowDB.blocks {
			if x.key == b.key {
				lb = x
			}
		}
		if lb == nil {
			continue
		}
		lv, _ := lookupDBValue(lb, "ReactionTime")
		gv, _ := lookupDBValue(b, "ReactionTime")
		if formatCustomNumber(mustParseCustomNumber(t, lv)) != formatCustomNumber(mustParseCustomNumber(t, gv)) {
			t.Fatal("precision-only recipe changed a timing field")
		}
	}
	_ = upperVPK
}

func mustParseCustomNumber(t *testing.T, raw string) float64 {
	t.Helper()
	v, ok := parseCustomNumber(raw)
	if !ok {
		t.Fatalf("not a number: %q", raw)
	}
	return v
}

func TestCustomGenerationRejectsMalformedBaselines(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(t *testing.T, csgo string)
	}{
		{
			name: "missing baseline",
			mutate: func(t *testing.T, csgo string) {
				if err := os.Remove(filepath.Join(csgo, "overrides", "Low", "botprofile.vpk")); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "truncated vpk",
			mutate: func(t *testing.T, csgo string) {
				if err := os.WriteFile(filepath.Join(csgo, "overrides", "Low", "botprofile.vpk"), []byte("bad"), 0o644); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "malformed db value",
			mutate: func(t *testing.T, csgo string) {
				files := customTestBaselineFiles(1, 0)
				files[0].data = []byte(strings.Replace(string(files[0].data), "ReactionTime = 0.1", "ReactionTime = nope", 1))
				data := customTestVPK(t, files)
				if err := os.WriteFile(filepath.Join(csgo, "overrides", "Low", "botprofile.vpk"), data, 0o644); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "malformed accel token",
			mutate: func(t *testing.T, csgo string) {
				files := customTestBaselineFiles(1, 0)
				files[0].data = []byte(strings.Replace(string(files[0].data), "LookAngleMaxAccelNormal = 2000", "LookAngleMaxAccelNormal = 12abc", 1))
				data := customTestVPK(t, files)
				if err := os.WriteFile(filepath.Join(csgo, "overrides", "Low", "botprofile.vpk"), data, 0o644); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "malformed kv3 scalar",
			mutate: func(t *testing.T, csgo string) {
				files := customTestBaselineFiles(1, 0)
				text := string(files[1].data)
				idx := strings.Index(text, "reaction_time = ")
				end := strings.IndexByte(text[idx:], '\n')
				replacement := "reaction_time = nope"
				files[1].data = []byte(text[:idx] + replacement + text[idx+end:])
				data := customTestVPK(t, files)
				if err := os.WriteFile(filepath.Join(csgo, "overrides", "Low", "botprofile.vpk"), data, 0o644); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name: "invalid kv3 structure",
			mutate: func(t *testing.T, csgo string) {
				files := customTestBaselineFiles(1, 0)
				files[1].data = append(files[1].data, []byte("\n{")...)
				data := customTestVPK(t, files)
				if err := os.WriteFile(filepath.Join(csgo, "overrides", "Low", "botprofile.vpk"), data, 0o644); err != nil {
					t.Fatal(err)
				}
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			csgo, _ := customTestCSGO(t, 0)
			tc.mutate(t, csgo)
			if _, err := BuildCustomProfile(csgo, customTestRecipe(CustomRangeLowMedium, 50, 50, 50)); err == nil {
				t.Fatal("expected malformed baseline to fail generation")
			}
		})
	}
	if _, err := BuildCustomProfile(t.TempDir(), customTestRecipe(CustomRangeMediumHigh, 50, 50, 50)); err == nil {
		t.Fatal("expected missing baselines to fail generation")
	}
}

func TestValidateStoredCustomProfileRejectsCorruption(t *testing.T) {
	csgo, _ := customTestCSGO(t, 0)
	out, err := BuildCustomProfile(csgo, customTestRecipe(CustomRangeLowMedium, 50, 50, 50))
	if err != nil {
		t.Fatal(err)
	}
	if err := validateStoredCustomVPK(out); err != nil {
		t.Fatal(err)
	}
	if err := validateStoredCustomVPK([]byte("corrupt")); err == nil {
		t.Fatal("expected corrupt vpk to fail validation")
	}
	vpk, err := readCustomVPK(out)
	if err != nil {
		t.Fatal(err)
	}
	dbText := string(customVPKEntry(t, out, "db", " ", "botprofile"))
	dbText = strings.Replace(dbText, "ReactionTime = ", "ReactionTime = nope\n//", 1)
	badDB, err := rebuildCustomVPK(vpk, map[string][]byte{"db\x00 \x00botprofile": []byte(dbText)})
	if err != nil {
		t.Fatal(err)
	}
	if err := validateStoredCustomVPK(badDB); err == nil {
		t.Fatal("expected corrupt profile numeric to fail validation")
	}
}

func TestCustomDifficultyApplyStateAndEndpointDetection(t *testing.T) {
	csgo, _ := customTestCSGO(t, 0)
	stateDir := t.TempDir()
	recipe := customTestRecipe(CustomRangeLowMedium, 50, 0, 25)
	if err := ApplyCustomDifficulty(csgo, stateDir, recipe); err != nil {
		t.Fatal(err)
	}
	loaded, ok, err := LoadCustomRecipe(stateDir)
	if err != nil || !ok || loaded.Ranges[recipe.Range] != recipe.Ranges[recipe.Range] || loaded.Range != recipe.Range {
		t.Fatalf("saved recipe mismatch: %+v ok=%v err=%v", loaded, ok, err)
	}
	active, err := os.ReadFile(customActivePath(csgo))
	if err != nil {
		t.Fatal(err)
	}
	if err := validateStoredCustomVPK(active); err != nil {
		t.Fatal(err)
	}
	lastGood, err := os.ReadFile(customLastGoodPath(stateDir))
	if err != nil || !bytes.Equal(active, lastGood) {
		t.Fatalf("last-good profile missing or mismatched: %v", err)
	}
	info := ResolveCustomDifficultyInfo(csgo, stateDir, CustomDifficultyLevel)
	if info.Current != CustomDifficultyLevel {
		t.Fatalf("Custom not detected: %+v", info)
	}
	if len(info.CustomRanges) != 2 {
		t.Fatalf("expected both ranges available, got %v", info.CustomRanges)
	}
	st, ok, err := loadCustomState(stateDir)
	if err != nil || !ok || !activeMatchesCustomState(csgo, st) {
		t.Fatalf("state does not match active profile: %v ok=%v", err, ok)
	}

	lowEndpoint := customTestRecipe(CustomRangeLowMedium, 0, 0, 0)
	if err := ApplyCustomDifficulty(csgo, stateDir, lowEndpoint); err != nil {
		t.Fatal(err)
	}
	active, _ = os.ReadFile(customActivePath(csgo))
	baselineLow, _ := os.ReadFile(filepath.Join(csgo, "overrides", "Low", "botprofile.vpk"))
	if !bytes.Equal(active, baselineLow) {
		t.Fatal("low endpoint active profile does not match Low baseline")
	}
	if info := ResolveCustomDifficultyInfo(csgo, stateDir, CustomDifficultyLevel); info.Current != CustomDifficultyLevel {
		t.Fatalf("recorded Custom must disambiguate low endpoint: %+v", info)
	}
	if info := ResolveCustomDifficultyInfo(csgo, stateDir, "Low"); info.Current != "Low" {
		t.Fatalf("recorded Low should resolve built-in at endpoint: %+v", info)
	}

	mediumEndpoint := customTestRecipe(CustomRangeMediumHigh, 0, 0, 0)
	if err := ApplyCustomDifficulty(csgo, stateDir, mediumEndpoint); err != nil {
		t.Fatal(err)
	}
	active, _ = os.ReadFile(customActivePath(csgo))
	baselineMedium, _ := os.ReadFile(filepath.Join(csgo, "overrides", "Medium", "botprofile.vpk"))
	if !bytes.Equal(active, baselineMedium) {
		t.Fatal("medium_high lower endpoint active profile does not match Medium baseline")
	}
	if info := ResolveCustomDifficultyInfo(csgo, stateDir, CustomDifficultyLevel); info.Current != CustomDifficultyLevel {
		t.Fatalf("recorded Custom must disambiguate Medium endpoint: %+v", info)
	}
	if info := ResolveCustomDifficultyInfo(csgo, stateDir, "Medium"); info.Current != "Medium" {
		t.Fatalf("recorded Medium should resolve built-in at endpoint: %+v", info)
	}
}

func TestCustomDifficultyUpdateReconciliation(t *testing.T) {
	t.Run("active custom rebuilt from new baselines", func(t *testing.T) {
		csgo, _ := customTestCSGO(t, 0)
		stateDir := t.TempDir()
		recipe := customTestRecipe(CustomRangeMediumHigh, 50, 50, 50)
		if err := ApplyCustomDifficulty(csgo, stateDir, recipe); err != nil {
			t.Fatal(err)
		}
		oldActive, _ := os.ReadFile(customActivePath(csgo))
		writeCustomBaselines(t, csgo, 1)
		if err := ReconcileCustomDifficulty(csgo, stateDir, CustomDifficultyLevel); err != nil {
			t.Fatal(err)
		}
		newActive, _ := os.ReadFile(customActivePath(csgo))
		if bytes.Equal(oldActive, newActive) {
			t.Fatal("active custom profile was not rebuilt")
		}
		want, err := BuildCustomProfile(csgo, recipe)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(newActive, want) {
			t.Fatal("rebuilt active profile does not match recipe and new baselines")
		}
		lastGood, _ := os.ReadFile(customLastGoodPath(stateDir))
		if !bytes.Equal(lastGood, newActive) {
			t.Fatal("last-good not updated")
		}
		if err := ReconcileCustomDifficulty(csgo, stateDir, CustomDifficultyLevel); err != nil {
			t.Fatal(err)
		}
		again, _ := os.ReadFile(customActivePath(csgo))
		if !bytes.Equal(again, newActive) {
			t.Fatal("reconcile without changes rewrote active profile")
		}
	})
	t.Run("built-in active left unchanged", func(t *testing.T) {
		csgo, _ := customTestCSGO(t, 0)
		stateDir := t.TempDir()
		if err := ApplyCustomDifficulty(csgo, stateDir, customTestRecipe(CustomRangeMediumHigh, 50, 50, 50)); err != nil {
			t.Fatal(err)
		}
		if err := SetDifficulty(csgo, "Medium"); err != nil {
			t.Fatal(err)
		}
		oldActive, _ := os.ReadFile(customActivePath(csgo))
		writeCustomBaselines(t, csgo, 1)
		if err := ReconcileCustomDifficulty(csgo, stateDir, "Medium"); err != nil {
			t.Fatal(err)
		}
		newActive, _ := os.ReadFile(customActivePath(csgo))
		if !bytes.Equal(oldActive, newActive) {
			t.Fatal("built-in active profile was modified by custom reconcile")
		}
		lastGood, _ := os.ReadFile(customLastGoodPath(stateDir))
		if bytes.Equal(lastGood, oldActive) {
			t.Fatal("custom last-good was not refreshed for new baselines")
		}
	})
	t.Run("no saved recipe preserves active bytes", func(t *testing.T) {
		csgo, _ := customTestCSGO(t, 0)
		stateDir := t.TempDir()
		customBytes := []byte("user custom override bytes")
		if err := os.WriteFile(customActivePath(csgo), customBytes, 0o644); err != nil {
			t.Fatal(err)
		}
		writeCustomBaselines(t, csgo, 1)
		if err := ReconcileCustomDifficulty(csgo, stateDir, "Medium"); err != nil {
			t.Fatal(err)
		}
		active, _ := os.ReadFile(customActivePath(csgo))
		if !bytes.Equal(active, customBytes) {
			t.Fatal("active custom bytes changed without saved recipe")
		}
	})
}

func TestCustomInterpolationKinds(t *testing.T) {
	cases := []struct {
		field      string
		a, b, want float64
	}{
		{"reaction_time", 100, 400, 200},
		{"combat_dodge_command_duration", 100, 400, 200},
		{"aim_max_duration_deviation", 0.1, 0.4, 0.25},
		{"aim_target_acquisition_angle_penalty", 0.1, 0.4, 0.25},
		{"aim_punch_angle_reaction_chance", 0.2, 0.6, 0.4},
		{"aim_target_acquisition_angle_lerp_bias", -0.5, -0.1, -0.3},
		{"aim_ready_angle_tolerance", 1, 5, 3},
	}
	for _, tc := range cases {
		got := interpolateCustomValue(tc.field, tc.a, tc.b, 0.5)
		if math.Abs(got-tc.want) > 1e-9 {
			t.Errorf("%s at 0.5 = %v, want %v", tc.field, got, tc.want)
		}
		if interpolateCustomValue(tc.field, tc.a, tc.b, 0) != tc.a || interpolateCustomValue(tc.field, tc.a, tc.b, 1) != tc.b {
			t.Errorf("%s endpoints are not exact", tc.field)
		}
	}
}

func TestCustomDifficultyFallbackLadder(t *testing.T) {
	t.Run("last-good restored", func(t *testing.T) {
		csgo, _ := customTestCSGO(t, 0)
		stateDir := t.TempDir()
		recipe := customTestRecipe(CustomRangeMediumHigh, 50, 50, 50)
		if err := ApplyCustomDifficulty(csgo, stateDir, recipe); err != nil {
			t.Fatal(err)
		}
		oldActive, _ := os.ReadFile(customActivePath(csgo))
		if err := os.WriteFile(customRecipePath(stateDir), []byte("{"), 0o644); err != nil {
			t.Fatal(err)
		}
		err := ReconcileCustomDifficulty(csgo, stateDir, CustomDifficultyLevel)
		var cerr *CustomDifficultyError
		if !errors.As(err, &cerr) || cerr.Outcome != CustomOutcomeLastGood {
			t.Fatalf("expected last_good fallback, got %v", err)
		}
		active, _ := os.ReadFile(customActivePath(csgo))
		if !bytes.Equal(active, oldActive) {
			t.Fatal("last-good profile was not restored")
		}
	})
	t.Run("medium restored when last-good invalid", func(t *testing.T) {
		csgo, _ := customTestCSGO(t, 0)
		stateDir := t.TempDir()
		if err := ApplyCustomDifficulty(csgo, stateDir, customTestRecipe(CustomRangeMediumHigh, 50, 50, 50)); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(customRecipePath(stateDir), []byte("{"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(customLastGoodPath(stateDir), []byte("invalid"), 0o644); err != nil {
			t.Fatal(err)
		}
		err := ReconcileCustomDifficulty(csgo, stateDir, CustomDifficultyLevel)
		var cerr *CustomDifficultyError
		if !errors.As(err, &cerr) || cerr.Outcome != CustomOutcomeMedium {
			t.Fatalf("expected medium fallback, got %v", err)
		}
		active, _ := os.ReadFile(customActivePath(csgo))
		medium, _ := os.ReadFile(filepath.Join(csgo, "overrides", "Medium", "botprofile.vpk"))
		if !bytes.Equal(active, medium) {
			t.Fatal("Medium baseline was not installed")
		}
	})
	t.Run("active unchanged when all fallbacks fail", func(t *testing.T) {
		csgo, _ := customTestCSGO(t, 0)
		stateDir := t.TempDir()
		if err := ApplyCustomDifficulty(csgo, stateDir, customTestRecipe(CustomRangeMediumHigh, 50, 50, 50)); err != nil {
			t.Fatal(err)
		}
		oldActive, _ := os.ReadFile(customActivePath(csgo))
		if err := os.WriteFile(customRecipePath(stateDir), []byte("{"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(customLastGoodPath(stateDir), []byte("invalid"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Remove(filepath.Join(csgo, "overrides", "Medium", "botprofile.vpk")); err != nil {
			t.Fatal(err)
		}
		err := ReconcileCustomDifficulty(csgo, stateDir, CustomDifficultyLevel)
		var cerr *CustomDifficultyError
		if !errors.As(err, &cerr) || cerr.Outcome != CustomOutcomeUnchanged {
			t.Fatalf("expected unchanged outcome, got %v", err)
		}
		active, _ := os.ReadFile(customActivePath(csgo))
		if !bytes.Equal(active, oldActive) {
			t.Fatal("active profile was not left unchanged")
		}
	})
	t.Run("invalid apply recipe preserves active", func(t *testing.T) {
		csgo, _ := customTestCSGO(t, 0)
		stateDir := t.TempDir()
		if err := ApplyCustomDifficulty(csgo, stateDir, customTestRecipe(CustomRangeLowMedium, 50, 50, 50)); err != nil {
			t.Fatal(err)
		}
		oldActive, _ := os.ReadFile(customActivePath(csgo))
		bad := customTestRecipe(CustomRangeLowMedium, 101, 0, 0)
		err := ApplyCustomDifficulty(csgo, stateDir, bad)
		var cerr *CustomDifficultyError
		if !errors.As(err, &cerr) || cerr.Outcome != CustomOutcomeLastGood || cerr.Class != CustomErrorRecipe {
			t.Fatalf("expected recipe failure with last_good, got %v", err)
		}
		active, _ := os.ReadFile(customActivePath(csgo))
		if !bytes.Equal(active, oldActive) {
			t.Fatal("failed apply changed active profile")
		}
	})
	t.Run("recovers after failed rebuild", func(t *testing.T) {
		csgo, _ := customTestCSGO(t, 0)
		stateDir := t.TempDir()
		recipe := customTestRecipe(CustomRangeMediumHigh, 50, 50, 50)
		if err := ApplyCustomDifficulty(csgo, stateDir, recipe); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(csgo, "overrides", "High", "botprofile.vpk"), []byte("invalid"), 0o644); err != nil {
			t.Fatal(err)
		}
		err := ReconcileCustomDifficulty(csgo, stateDir, CustomDifficultyLevel)
		if err == nil {
			t.Fatal("expected failed rebuild")
		}
		writeCustomBaselines(t, csgo, 1)
		if err := ReconcileCustomDifficulty(csgo, stateDir, CustomDifficultyLevel); err != nil {
			t.Fatalf("recovery failed: %v", err)
		}
		want, err := BuildCustomProfile(csgo, recipe)
		if err != nil {
			t.Fatal(err)
		}
		active, _ := os.ReadFile(customActivePath(csgo))
		if !bytes.Equal(active, want) {
			t.Fatal("recovered active profile does not match rebuilt recipe")
		}
	})
}

func TestCustomDifficultyPatchUpdateIntegration(t *testing.T) {
	installWithPatch := func(t *testing.T, csgo, stateDir string, payload map[string][]byte, recorded string) (PatchInstallResult, error) {
		t.Helper()
		writeTestModules(t, csgo)
		if err := os.MkdirAll(filepath.Join(csgo, "cfg"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(csgo, "cfg", "my_bot_normal_config.cfg"), []byte("bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer weapons 1\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		entry, archivePath := installTestArchive(t, csgo, "v1.4.12", payload)
		return InstallPatchArchiveWithCustom(csgo, entry, nil, archivePath, nil, stateDir, recorded)
	}
	newPatchPayload := func(seed int, active []byte) map[string][]byte {
		payload := testInstallPayload()
		payload["overrides/Low/botprofile.vpk"] = customTestVPK(t, customTestBaselineFiles(1, seed))
		payload["overrides/Medium/botprofile.vpk"] = customTestVPK(t, customTestBaselineFiles(2, seed))
		payload["overrides/High/botprofile.vpk"] = customTestVPK(t, customTestBaselineFiles(3, seed))
		payload["overrides/botprofile.vpk"] = active
		return payload
	}
	t.Run("rebuilds active custom after patch", func(t *testing.T) {
		csgo := writeTestCS2Tree(t)
		writeCustomBaselines(t, csgo, 0)
		stateDir := t.TempDir()
		recipe := customTestRecipe(CustomRangeMediumHigh, 45, 35, 25)
		if err := ApplyCustomDifficulty(csgo, stateDir, recipe); err != nil {
			t.Fatal(err)
		}
		result, err := installWithPatch(t, csgo, stateDir, newPatchPayload(1, []byte("patch-active")), CustomDifficultyLevel)
		if err != nil {
			t.Fatal(err)
		}
		if result.CustomDifficultyError != nil {
			t.Fatalf("unexpected custom error: %v", result.CustomDifficultyError)
		}
		want, err := BuildCustomProfile(csgo, recipe)
		if err != nil {
			t.Fatal(err)
		}
		active, _ := os.ReadFile(customActivePath(csgo))
		if !bytes.Equal(active, want) {
			t.Fatal("patch update did not rebuild active custom from new baselines")
		}
	})
	t.Run("medium fallback when saved custom broken", func(t *testing.T) {
		csgo := writeTestCS2Tree(t)
		writeCustomBaselines(t, csgo, 0)
		stateDir := t.TempDir()
		if err := ApplyCustomDifficulty(csgo, stateDir, customTestRecipe(CustomRangeMediumHigh, 50, 50, 50)); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(customRecipePath(stateDir), []byte("{"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(customLastGoodPath(stateDir), []byte("invalid"), 0o644); err != nil {
			t.Fatal(err)
		}
		payload := newPatchPayload(1, []byte("patch-active"))
		result, err := installWithPatch(t, csgo, stateDir, payload, CustomDifficultyLevel)
		if err != nil {
			t.Fatal(err)
		}
		var cerr *CustomDifficultyError
		if !errors.As(result.CustomDifficultyError, &cerr) || cerr.Outcome != CustomOutcomeMedium {
			t.Fatalf("expected medium fallback, got %v", result.CustomDifficultyError)
		}
		active, _ := os.ReadFile(customActivePath(csgo))
		if !bytes.Equal(active, payload["overrides/Medium/botprofile.vpk"]) {
			t.Fatal("medium fallback did not install updated Medium baseline")
		}
	})
	t.Run("active restored when all fallbacks fail after patch", func(t *testing.T) {
		csgo := writeTestCS2Tree(t)
		writeCustomBaselines(t, csgo, 0)
		stateDir := t.TempDir()
		if err := ApplyCustomDifficulty(csgo, stateDir, customTestRecipe(CustomRangeMediumHigh, 50, 50, 50)); err != nil {
			t.Fatal(err)
		}
		oldActive, _ := os.ReadFile(customActivePath(csgo))
		if err := os.WriteFile(customRecipePath(stateDir), []byte("{"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(customLastGoodPath(stateDir), []byte("invalid"), 0o644); err != nil {
			t.Fatal(err)
		}
		payload := newPatchPayload(1, []byte("patch-active"))
		payload["overrides/Medium/botprofile.vpk"] = []byte("invalid")
		result, err := installWithPatch(t, csgo, stateDir, payload, CustomDifficultyLevel)
		if err != nil {
			t.Fatal(err)
		}
		var cerr *CustomDifficultyError
		if !errors.As(result.CustomDifficultyError, &cerr) || cerr.Outcome != CustomOutcomeUnchanged {
			t.Fatalf("expected unchanged outcome, got %v", result.CustomDifficultyError)
		}
		active, _ := os.ReadFile(customActivePath(csgo))
		if !bytes.Equal(active, oldActive) {
			t.Fatal("patch install did not restore pre-install active profile")
		}
	})
	t.Run("no recipe still preserves active bytes", func(t *testing.T) {
		csgo := writeTestCS2Tree(t)
		writeCustomBaselines(t, csgo, 0)
		stateDir := t.TempDir()
		customBytes := []byte("pre-existing custom override")
		if err := os.WriteFile(customActivePath(csgo), customBytes, 0o644); err != nil {
			t.Fatal(err)
		}
		payload := newPatchPayload(1, []byte("patch-active"))
		result, err := installWithPatch(t, csgo, stateDir, payload, "Medium")
		if err != nil {
			t.Fatal(err)
		}
		if result.CustomDifficultyError != nil {
			t.Fatalf("unexpected custom error: %v", result.CustomDifficultyError)
		}
		active, _ := os.ReadFile(customActivePath(csgo))
		if !bytes.Equal(active, customBytes) {
			t.Fatal("patch install changed custom override without saved recipe")
		}
	})
}

func TestAvailableCustomRangesRefreshesWhenBaselinesChange(t *testing.T) {
	csgo, _ := customTestCSGO(t, 1)
	assertRanges := func(want ...string) {
		t.Helper()
		if got := strings.Join(availableCustomRanges(csgo), ","); got != strings.Join(want, ",") {
			t.Fatalf("available custom ranges = %q, want %q", got, strings.Join(want, ","))
		}
	}
	assertRanges(CustomRangeLowMedium, CustomRangeMediumHigh)

	if err := os.Remove(filepath.Join(csgo, "overrides", "Low", "botprofile.vpk")); err != nil {
		t.Fatal(err)
	}
	assertRanges(CustomRangeMediumHigh)

	writeCustomBaseline(t, csgo, 1, 1)
	assertRanges(CustomRangeLowMedium, CustomRangeMediumHigh)

	if err := os.WriteFile(filepath.Join(csgo, "overrides", "High", "botprofile.vpk"), []byte("invalid"), 0o644); err != nil {
		t.Fatal(err)
	}
	assertRanges(CustomRangeLowMedium)

	writeCustomBaseline(t, csgo, 3, 1)
	assertRanges(CustomRangeLowMedium, CustomRangeMediumHigh)
}
