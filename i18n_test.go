package main

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

var placeholderRe = regexp.MustCompile(`\{[a-zA-Z]+\}`)

func placeholders(s string) []string {
	out := placeholderRe.FindAllString(s, -1)
	sort.Strings(out)
	return out
}

func baseDictionaries(t *testing.T) map[string]map[string]string {
	t.Helper()
	var raw map[string]map[string]string
	if err := json.Unmarshal(i18nJSON, &raw); err != nil {
		t.Fatal(err)
	}
	return raw
}

func allEnglishKeys(base map[string]map[string]string) map[string]string {
	out := map[string]string{}
	for k, v := range base["english"] {
		out[k] = v
	}
	for k, v := range extraEN {
		out[k] = v
	}
	return out
}

func TestChineseCoversAddedKeys(t *testing.T) {
	base := baseDictionaries(t)
	for key := range extraEN {
		if got := translate("schinese", key); got == "" {
			t.Errorf("schinese missing key %q", key)
		}
	}
	for key := range base["english"] {
		if got := translate("schinese", key); got == "" {
			t.Errorf("schinese missing base key %q", key)
		}
	}
	if got := translate("schinese", "aim.head"); got != "头部" {
		t.Errorf("aim.head = %q", got)
	}
	if got := translate("tchinese", "aim.head"); got == "" || got == "Head" {
		t.Errorf("tchinese aim.head = %q", got)
	}
}

func TestAllLocalesCoverAddedKeys(t *testing.T) {
	for _, lang := range Languages {
		if lang.Code == "english" {
			for key, en := range extraEN {
				if got := translate("english", key); got == "" || got != en {
					t.Errorf("english: %q = %q, want %q", key, got, en)
				}
			}
			continue
		}
		b, err := extraDictFiles.ReadFile("data/extra/" + lang.Code + ".json")
		if err != nil {
			t.Errorf("%s: missing extra dictionary: %v", lang.Code, err)
			continue
		}
		var raw map[string]string
		if err := json.Unmarshal(b, &raw); err != nil {
			t.Errorf("%s: invalid extra dictionary: %v", lang.Code, err)
			continue
		}
		for key := range raw {
			if _, ok := extraEN[key]; !ok {
				t.Errorf("%s: unexpected extra key %q", lang.Code, key)
			}
		}
		for key, en := range extraEN {
			if strings.TrimSpace(raw[key]) == "" {
				t.Errorf("%s: missing key %q", lang.Code, key)
				continue
			}
			got := translate(lang.Code, key)
			if want := placeholders(en); strings.Join(placeholders(got), ",") != strings.Join(want, ",") {
				t.Errorf("%s: %q placeholders = %v, want %v", lang.Code, key, placeholders(got), want)
			}
		}
	}
	if got := translate("tchinese", "settings.choose"); got == translate("schinese", "settings.choose") {
		t.Errorf("tchinese settings.choose is not distinct from schinese: %q", got)
	}
	const simplifiedOnly = "设选检测开关览规则机损备删显错误动复绑键请这个为时后将来说会当无确认语应丢闭资夹项页载启发运结并写盖数伤"
	for key := range extraEN {
		value := translate("tchinese", key)
		if i := strings.IndexAny(value, simplifiedOnly); i >= 0 {
			t.Errorf("tchinese %q contains simplified character %q: %q", key, string(value[i]), value)
		}
	}
}

func TestBaseDictionaryKeysAndPlaceholders(t *testing.T) {
	base := baseDictionaries(t)
	en := base["english"]
	if len(en) == 0 {
		t.Fatal("missing english base dictionary")
	}
	for key, value := range en {
		if strings.TrimSpace(value) == "" {
			t.Errorf("english base key %q is empty", key)
		}
	}
	for lang, dict := range base {
		if lang == "english" {
			continue
		}
		for key, value := range dict {
			want, ok := en[key]
			if !ok {
				t.Errorf("%s: unknown base key %q", lang, key)
				continue
			}
			if strings.TrimSpace(value) == "" {
				t.Errorf("%s: base key %q is empty", lang, key)
			}
			if got := placeholders(value); strings.Join(got, ",") != strings.Join(placeholders(want), ",") {
				t.Errorf("%s: base key %q placeholders = %v, want %v", lang, key, got, placeholders(want))
			}
		}
	}
	for _, lang := range []string{"schinese", "tchinese"} {
		for key := range en {
			if strings.TrimSpace(base[lang][key]) == "" {
				t.Errorf("%s: missing base key %q", lang, key)
			}
		}
	}
}

func TestChineseHasNoUntranslatedKeys(t *testing.T) {
	allowed := map[string]bool{
		"st.cs2": true, "platform.windows": true, "platform.linux": true,
		"team.ct": true, "team.t": true, "skins.stattrak": true, "skins.uid": true,
	}
	base := baseDictionaries(t)
	all := allEnglishKeys(base)
	for _, lang := range []string{"schinese", "tchinese"} {
		for key, en := range all {
			if allowed[key] {
				continue
			}
			if got := translate(lang, key); got == en {
				t.Errorf("%s: %q is still English: %q", lang, key, got)
			}
		}
	}
}

func TestChineseTerminology(t *testing.T) {
	base := baseDictionaries(t)
	all := allEnglishKeys(base)
	banned := []string{
		"机器人", "贴纸", "游戏玩法", "偏好设置", "刀具掉落", "投刀",
		"Custom", "Upstream patch", "Local skin", "online 模式",
		"bot 反应", "bot 显得", "bot 过于", "bot 瞄准", "bot 经常",
	}
	for key := range all {
		value := translate("schinese", key)
		for _, term := range banned {
			if strings.Contains(value, term) {
				t.Errorf("schinese %q contains banned term %q: %q", key, term, value)
			}
		}
	}
}

func sourceTranslationKeys(t *testing.T) map[string]bool {
	t.Helper()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	re := regexp.MustCompile(`a\.Tf?\("([^"]+)"`)
	keys := map[string]bool{}
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		for _, match := range re.FindAllStringSubmatch(string(src), -1) {
			if strings.HasSuffix(match[1], ".") {
				continue
			}
			keys[match[1]] = true
		}
	}
	return keys
}

func TestSourceTranslationKeysExist(t *testing.T) {
	base := baseDictionaries(t)
	all := allEnglishKeys(base)
	for key := range sourceTranslationKeys(t) {
		if _, ok := all[key]; !ok {
			t.Errorf("source key %q missing from dictionaries", key)
			continue
		}
		for _, lang := range []string{"english", "schinese", "tchinese"} {
			got := translate(lang, key)
			if got == "" || got == key {
				t.Errorf("%s: source key %q resolved to %q", lang, key, got)
			}
		}
	}
}

var allowedUILiterals = map[string]string{
	"ⓘ":   "information icon glyph",
	"✓":   "selection check mark",
	"0":   "slider endpoint",
	"100": "slider endpoint",
}

func stringLiteralValue(expr ast.Expr) (string, bool) {
	lit, ok := expr.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	value, err := strconv.Unquote(lit.Value)
	if err != nil {
		return "", false
	}
	return value, true
}

func checkVisibleLiteral(where, value string, violations *[]string) {
	if strings.TrimSpace(value) == "" {
		return
	}
	if _, ok := allowedUILiterals[value]; ok {
		return
	}
	*violations = append(*violations, where+": "+strconv.Quote(value))
}

func scanUILiteralBypass(path string, src []byte) ([]string, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, src, 0)
	if err != nil {
		return nil, err
	}
	var violations []string
	ast.Inspect(file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		name := sel.Sel.Name
		pos := fset.Position(call.Pos())
		where := path + ":" + strconv.Itoa(pos.Line)
		if ident, ok := sel.X.(*ast.Ident); ok && ident.Name == "ui" {
			switch name {
			case "Text", "Button", "PrimaryButton":
				if len(call.Args) > 0 {
					if value, ok := stringLiteralValue(call.Args[0]); ok {
						checkVisibleLiteral(where+" ui."+name, value, &violations)
					}
					if fn, ok := call.Args[0].(*ast.FuncLit); ok {
						ast.Inspect(fn.Body, func(child ast.Node) bool {
							if ret, ok := child.(*ast.ReturnStmt); ok {
								for _, result := range ret.Results {
									if value, ok := stringLiteralValue(result); ok {
										checkVisibleLiteral(where+" ui.Text return", value, &violations)
									}
								}
							}
							return true
						})
					}
				}
			case "Segmented":
				for _, arg := range call.Args[1:] {
					if value, ok := stringLiteralValue(arg); ok {
						checkVisibleLiteral(where+" ui.Segmented", value, &violations)
					}
				}
			case "SidebarItem":
				if len(call.Args) > 2 {
					if value, ok := stringLiteralValue(call.Args[2]); ok {
						checkVisibleLiteral(where+" ui.SidebarItem", value, &violations)
					}
				}
			case "Checkbox", "Switch":
				if len(call.Args) > 1 {
					if value, ok := stringLiteralValue(call.Args[1]); ok {
						checkVisibleLiteral(where+" ui."+name, value, &violations)
					}
				}
			}
		}
		switch name {
		case "Label", "Placeholder", "Tooltip":
			if len(call.Args) > 0 {
				if value, ok := stringLiteralValue(call.Args[0]); ok {
					checkVisibleLiteral(where+" ."+name, value, &violations)
				}
			}
		case "toast":
			if len(call.Args) > 0 {
				if value, ok := stringLiteralValue(call.Args[0]); ok {
					checkVisibleLiteral(where+" a.toast", value, &violations)
				}
			}
		case "Set":
			if inner, ok := sel.X.(*ast.SelectorExpr); ok && inner.Sel.Name == "notice" {
				if len(call.Args) > 0 {
					if value, ok := stringLiteralValue(call.Args[0]); ok {
						checkVisibleLiteral(where+" a.notice.Set", value, &violations)
					}
				}
			}
		}
		return true
	})
	return violations, nil
}

func TestUILiteralsUseTranslation(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		violations, err := scanUILiteralBypass(path, src)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		for _, violation := range violations {
			t.Errorf("user-visible literal bypasses translation: %s", violation)
		}
	}
}

func TestUILiteralScannerCatchesLeak(t *testing.T) {
	src := []byte(`package main
func sample() {
	ui.Text("Visible label")
	ui.Button("Save")
	ui.PrimaryButton("Continue")
	ui.Checkbox(nil, "Toggle")
	ui.Switch(nil, "Enabled")
	ui.Segmented(nil, "One", "Two")
	ui.SidebarItem("page", nil, "Tab")
	ui.Text("ⓘ")
	label.Label("Name")
	input.Placeholder("Hint")
	info.Tooltip("Help")
	a.toast("Done")
	a.notice.Set("Notice")
}
`)
	violations, err := scanUILiteralBypass("sample.go", src)
	if err != nil {
		t.Fatal(err)
	}
	if len(violations) != 13 {
		t.Fatalf("scanner violations = %d, want 13: %v", len(violations), violations)
	}
}

func TestLocalSkinsCompatibilityReasonUsesTranslations(t *testing.T) {
	a := &App{language: ui.NewSignal("schinese")}
	codes := []string{
		core.LocalSkinCompatibilityReasonMissingUpstreamPatch,
		core.LocalSkinCompatibilityReasonMissingRuntime,
		core.LocalSkinCompatibilityReasonRuntimeIncompatible,
		core.LocalSkinCompatibilityReasonPlatformMismatch,
		core.LocalSkinCompatibilityReasonBuildMismatch,
		core.LocalSkinCompatibilityReasonProbeFailure,
		core.LocalSkinCompatibilityReasonDescriptorUnavailable,
		core.LocalSkinCompatibilityReasonPluginStateInvalid,
	}
	for _, code := range codes {
		got := a.localSkinsCompatibilityReasonText(core.LocalSkinBlockingReason{Code: code, Message: "raw English detail"})
		if got == "" || got == "raw English detail" || got == "skins.compatibilityBlocked" {
			t.Errorf("reason %q was not localized: %q", code, got)
		}
	}
	if got := a.modeShortLabel("online"); got != "在线模式" {
		t.Errorf("modeShortLabel(online) = %q", got)
	}
	if got := a.modeShortLabel("bots"); got != "电脑玩家模式" {
		t.Errorf("modeShortLabel(bots) = %q", got)
	}
}

func TestKnifeNamesUseTranslationKeys(t *testing.T) {
	for id, en := range knifeNames {
		key := "knife." + id
		if got := extraEN[key]; got != en {
			t.Errorf("extraEN[%q] = %q, want %q", key, got, en)
		}
		for _, lang := range []string{"schinese", "tchinese"} {
			if got := translate(lang, key); got == "" || got == en {
				t.Errorf("%s: %q = %q, want localized knife name", lang, key, got)
			}
		}
	}
}

func TestMergedTooltipKeysUseExtraDictionary(t *testing.T) {
	for _, key := range []string{"knives.info", "skins.featureInfo"} {
		if _, ok := extraEN[key]; !ok {
			t.Errorf("%q missing from extraEN", key)
		}
	}
}

func TestDictionaryKeysAreUniqueAndReferenced(t *testing.T) {
	base := baseDictionaries(t)
	for key := range extraEN {
		if _, ok := base["english"][key]; ok {
			t.Errorf("key %q is duplicated in data/i18n.json and extraEN", key)
		}
	}

	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	used := map[string]bool{}
	for _, path := range files {
		if path == "i18n.go" || strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			if value, ok := stringLiteralValue(lit); ok {
				used[value] = true
			}
			return true
		})
	}

	for _, item := range []string{"skins", "profiles", "agents", "music", "weapons", "knives", "gloves", "stickers", "charms"} {
		used["bi."+item+"Desc"] = true
	}
	for _, slot := range core.SupportedSkinSlots {
		used["skins.slot."+slot.ID] = true
		for _, field := range slot.Fields {
			used["skins."+field] = true
		}
	}
	for _, preset := range core.SkinPresets {
		used["skins.preset."+preset.ID] = true
	}
	for id := range knifeNames {
		used["knife."+id] = true
	}
	for _, key := range []string{"platform.linux", "platform.windows", "custom.outcome.last_good", "custom.outcome.medium", "custom.outcome.unchanged"} {
		used[key] = true
	}
	for _, category := range []string{"config", "internal", "io", "parse", "path", "permission", "steam", "custom_baseline", "custom_generation", "custom_recipe", "custom_validation", "custom_verification"} {
		used["errcat."+category] = true
	}

	legacyTestOnlyKeys := map[string]bool{
		"tb.close":               true,
		"tb.minimize":            true,
		"tb.maximize":            true,
		"skins.installNow":       true,
		"skins.uninstall":        true,
		"skins.uninstallAction":  true,
		"skins.uninstallConfirm": true,
	}
	all := allEnglishKeys(base)
	for key := range legacyTestOnlyKeys {
		if _, ok := all[key]; !ok {
			t.Errorf("legacy test-only key %q is missing from dictionaries", key)
		}
	}
	for key := range all {
		if used[key] || legacyTestOnlyKeys[key] {
			continue
		}
		t.Errorf("translation key %q is not referenced by production source or tests", key)
	}
}
