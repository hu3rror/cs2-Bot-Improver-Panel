package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

func customDifficultyCSGO(t *testing.T) string {
	t.Helper()
	csgo := difficultyCSGO(t, "Game\tcsgo\n")
	for _, level := range core.DifficultyLevels {
		data, err := os.ReadFile(filepath.Join("testdata", "custom", level+".vpk"))
		if err != nil {
			t.Fatal(err)
		}
		writeDifficultyOverride(t, csgo, level, string(data))
	}
	if err := core.SetDifficulty(csgo, "Medium"); err != nil {
		t.Fatal(err)
	}
	return csgo
}

func newCustomDifficultyApp(t *testing.T, csgo, diff, cfgPath string) (string, *App) {
	t.Helper()
	requireIsolatedSteam(t)
	if cfgPath == "" {
		cfgPath = filepath.Join(t.TempDir(), "config.json")
	}
	cfg := core.DefaultConfig()
	cfg.FirstRunDone = true
	cfg.CSGOPath = csgo
	cfg.SetMode("online")
	cfg.Difficulty = diff
	if err := core.SaveConfig(cfgPath, cfg); err != nil {
		t.Fatal(err)
	}
	a := newApp(cfgPath, cfg)
	a.refresh(true)
	return cfgPath, a
}

func reopenCustomDifficultyApp(t *testing.T, cfgPath string) *App {
	t.Helper()
	saved, err := core.LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	a := newApp(cfgPath, saved)
	a.refresh(true)
	return a
}

func customSliderValue(t *testing.T, tt *ui.Tester, label string) float64 {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleSlider, label)
	if !ok {
		t.Fatalf("slider %q not found", label)
	}
	return info.Now
}

func focusCustomSlider(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleSlider, label)
	if !ok {
		t.Fatalf("slider %q not found", label)
	}
	tt.ClickAt(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2})
}
func TestCustomDifficultyUnavailableWithoutBaselinePair(t *testing.T) {
	csgo := difficultyCSGO(t, "Game\tcsgo\n")
	data, err := os.ReadFile(filepath.Join("testdata", "custom", "Medium.vpk"))
	if err != nil {
		t.Fatal(err)
	}
	writeDifficultyOverride(t, csgo, "Medium", string(data))
	if err := core.SetDifficulty(csgo, "Medium"); err != nil {
		t.Fatal(err)
	}
	_, a := newCustomDifficultyApp(t, csgo, "Medium", "")
	tt := ui.NewTester(a.view, 980, 900)
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleRadio, a.T("diff.custom"))
	if !ok || !info.Disabled {
		t.Fatalf("Custom radio = %+v, want disabled", info)
	}
	if !tt.HasText(a.T("custom.unavailable")) {
		t.Fatalf("unavailable explanation missing: %v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleSlider, a.T("custom.timing")); ok {
		t.Fatal("Custom controls should not show while built-in tier is selected")
	}
}

func TestCustomDifficultyPreviewExplicitApplyAndPersistence(t *testing.T) {
	csgo := customDifficultyCSGO(t)
	baselineMedium, err := os.ReadFile(filepath.Join(csgo, "overrides", "Medium", "botprofile.vpk"))
	if err != nil {
		t.Fatal(err)
	}
	cfgPath, a := newCustomDifficultyApp(t, csgo, "Medium", "")
	stateDir := filepath.Dir(cfgPath)
	tt := ui.NewTester(a.view, 980, 900)
	tt.Frame()
	if err := tt.Click(a.T("diff.custom")); err != nil {
		t.Fatalf("click Custom: %v", err)
	}
	tt.Frame()
	if !tt.HasText(a.Tf("custom.currentActive", map[string]string{"level": a.T("diff.medium")})) {
		t.Fatalf("active profile label missing: %v", tt.Texts())
	}
	if !tt.HasText(a.Tf("custom.scale", map[string]string{"lower": a.T("diff.low"), "upper": a.T("diff.medium")})) {
		t.Fatalf("low-medium scale hint missing: %v", tt.Texts())
	}
	if got := customSliderValue(t, tt, a.T("custom.timing")); got != 10 {
		t.Fatalf("default timing = %v, want 10", got)
	}
	if got := customSliderValue(t, tt, a.T("custom.motion")); got != 40 {
		t.Fatalf("default motion = %v, want 40", got)
	}
	if got := customSliderValue(t, tt, a.T("custom.precision")); got != 55 {
		t.Fatalf("default precision = %v, want 55", got)
	}
	active, _ := os.ReadFile(filepath.Join(csgo, "overrides", "botprofile.vpk"))
	if string(active) != string(baselineMedium) {
		t.Fatal("selecting Custom changed active profile before Apply")
	}
	if _, err := os.Stat(filepath.Join(stateDir, "custom-difficulty-recipe.json")); !os.IsNotExist(err) {
		t.Fatalf("selecting Custom saved a recipe before Apply: %v", err)
	}
	applyInfo, ok := tt.AccessByRole(ui.RoleButton, a.T("custom.apply"))
	if !ok || applyInfo.Disabled {
		t.Fatalf("Apply = %+v, want enabled before first apply", applyInfo)
	}

	focusCustomSlider(t, tt, a.T("custom.timing"))
	tt.Key(0, ui.KeyHome)
	tt.Frame()
	if got := customSliderValue(t, tt, a.T("custom.timing")); got != 0 {
		t.Fatalf("timing after Home = %v, want 0", got)
	}
	tt.Key(0, ui.KeyRight)
	tt.Frame()
	if got := customSliderValue(t, tt, a.T("custom.timing")); got != 5 {
		t.Fatalf("timing after Right = %v, want 5", got)
	}
	tt.Frame()
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if got := customSliderValue(t, tt, a.T("custom.timing")); got != 100 {
		t.Fatalf("timing after End = %v, want 100", got)
	}
	if !tt.HasText(a.T("custom.unsaved")) {
		t.Fatalf("unsaved label missing: %v", tt.Texts())
	}
	if err := tt.Click(a.T("custom.rangeMediumHigh")); err != nil {
		t.Fatalf("switch range: %v", err)
	}
	tt.Frame()
	if !tt.HasText(a.Tf("custom.scale", map[string]string{"lower": a.T("diff.medium"), "upper": a.T("diff.high")})) {
		t.Fatalf("medium-high scale hint missing: %v", tt.Texts())
	}
	if got := customSliderValue(t, tt, a.T("custom.timing")); got != 75 {
		t.Fatalf("medium_high default timing = %v, want independent 75", got)
	}
	focusCustomSlider(t, tt, a.T("custom.motion"))
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if got := customSliderValue(t, tt, a.T("custom.motion")); got != 100 {
		t.Fatalf("medium_high motion = %v, want 100", got)
	}
	if err := tt.Click(a.T("custom.rangeLowMedium")); err != nil {
		t.Fatalf("switch back: %v", err)
	}
	tt.Frame()
	if got := customSliderValue(t, tt, a.T("custom.timing")); got != 100 {
		t.Fatalf("low_medium timing lost after range switch: %v", got)
	}
	if err := tt.Click(a.T("custom.apply")); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	tt.Frame()
	active, _ = os.ReadFile(filepath.Join(csgo, "overrides", "botprofile.vpk"))
	if string(active) == string(baselineMedium) {
		t.Fatal("Apply did not install a custom profile")
	}
	saved, err := core.LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Difficulty != core.CustomDifficultyLevel {
		t.Fatalf("saved difficulty = %q, want Custom", saved.Difficulty)
	}
	if saved.Aim != "mixed" {
		t.Fatalf("Apply changed shared aim target: %q", saved.Aim)
	}
	recipe, ok, err := core.LoadCustomRecipe(stateDir)
	if err != nil || !ok {
		t.Fatalf("recipe not saved: ok=%v err=%v", ok, err)
	}
	if recipe.Range != core.CustomRangeLowMedium || recipe.Ranges[core.CustomRangeLowMedium].Timing != 100 {
		t.Fatalf("saved recipe = %+v", recipe)
	}
	if recipe.Ranges[core.CustomRangeMediumHigh].Motion != 100 {
		t.Fatalf("saved medium_high recipe = %+v", recipe.Ranges[core.CustomRangeMediumHigh])
	}
	if !tt.HasText(a.Tf("custom.applied", map[string]string{"range": a.T("custom.rangeLowMedium")})) {
		t.Fatalf("applied label missing: %v", tt.Texts())
	}
	applyInfo, _ = tt.AccessByRole(ui.RoleButton, a.T("custom.apply"))
	if !applyInfo.Disabled {
		t.Fatalf("Apply = %+v, want disabled while applied and clean", applyInfo)
	}
	if tt.HasText(a.T("custom.unsaved")) {
		t.Fatalf("unsaved label still shown after Apply: %v", tt.Texts())
	}

	b := reopenCustomDifficultyApp(t, cfgPath)
	bt := ui.NewTester(b.view, 980, 900)
	bt.Frame()
	if b.cfg.Difficulty != core.CustomDifficultyLevel {
		t.Fatalf("applied Custom choice lost on reopen: %q", b.cfg.Difficulty)
	}
	info, ok := bt.AccessByRole(ui.RoleRadio, b.T("diff.custom"))
	if !ok || !info.Checked {
		t.Fatalf("Custom radio = %+v, want checked after apply and reopen", info)
	}
	if b.diff.Get().Current != core.CustomDifficultyLevel {
		t.Fatalf("resolved current difficulty = %q, want Custom", b.diff.Get().Current)
	}
	if !bt.HasText(b.Tf("custom.applied", map[string]string{"range": b.T("custom.rangeLowMedium")})) {
		t.Fatalf("applied recipe not loaded on reopen: %v", bt.Texts())
	}

	if err := bt.Click(b.T("diff.low")); err != nil {
		t.Fatalf("switch to Low: %v", err)
	}
	bt.Frame()
	if b.cfg.Difficulty != "Low" {
		t.Fatalf("clean custom selection did not switch built-in immediately: %q", b.cfg.Difficulty)
	}
	lowBaseline, _ := os.ReadFile(filepath.Join(csgo, "overrides", "Low", "botprofile.vpk"))
	active, _ = os.ReadFile(filepath.Join(csgo, "overrides", "botprofile.vpk"))
	if string(active) != string(lowBaseline) {
		t.Fatal("built-in Low did not apply immediately")
	}

	c := reopenCustomDifficultyApp(t, cfgPath)
	ct := ui.NewTester(c.view, 980, 900)
	ct.Frame()
	if err := ct.Click(c.T("diff.custom")); err != nil {
		t.Fatalf("click Custom after reopen: %v", err)
	}
	ct.Frame()
	if got := customSliderValue(t, ct, c.T("custom.timing")); got != 100 {
		t.Fatalf("restored timing = %v, want 100", got)
	}
	if !ct.HasText(c.Tf("custom.currentActive", map[string]string{"level": c.T("diff.low")})) {
		t.Fatalf("selecting Custom over built-in should show active Low: %v", ct.Texts())
	}
	if info, ok := ct.AccessByRole(ui.RoleButton, c.T("custom.apply")); !ok || info.Disabled {
		t.Fatalf("Apply = %+v, want enabled when Custom previewed over built-in", info)
	}
	focusCustomSlider(t, ct, c.T("custom.timing"))
	ct.Key(0, ui.KeyHome)
	ct.Frame()
	if got := customSliderValue(t, ct, c.T("custom.timing")); got != 0 {
		t.Fatalf("edited timing = %v, want 0", got)
	}
	d := reopenCustomDifficultyApp(t, cfgPath)
	dt := ui.NewTester(d.view, 980, 900)
	dt.Frame()
	if d.cfg.Difficulty != "Low" {
		t.Fatalf("unapplied edit changed saved tier: %q", d.cfg.Difficulty)
	}
	if err := dt.Click(d.T("diff.custom")); err != nil {
		t.Fatal(err)
	}
	dt.Frame()
	if got := customSliderValue(t, dt, d.T("custom.timing")); got != 100 {
		t.Fatalf("unapplied edit survived restart: %v", got)
	}
	if err := dt.Click(d.T("custom.apply")); err != nil {
		t.Fatal(err)
	}
	dt.Frame()
	e := reopenCustomDifficultyApp(t, cfgPath)
	et := ui.NewTester(e.view, 980, 900)
	et.Frame()
	if e.cfg.Difficulty != core.CustomDifficultyLevel || e.diff.Get().Current != core.CustomDifficultyLevel {
		t.Fatalf("re-applied Custom not active on reopen: cfg=%q current=%q", e.cfg.Difficulty, e.diff.Get().Current)
	}
	if info, ok := et.AccessByRole(ui.RoleRadio, e.T("diff.custom")); !ok || !info.Checked {
		t.Fatalf("Custom radio = %+v, want checked", info)
	}
}

func TestCustomDifficultyResetCurrentRangeOnly(t *testing.T) {
	csgo := customDifficultyCSGO(t)
	_, a := newCustomDifficultyApp(t, csgo, "Medium", "")
	tt := ui.NewTester(a.view, 980, 900)
	tt.Frame()
	if err := tt.Click(a.T("diff.custom")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	focusCustomSlider(t, tt, a.T("custom.timing"))
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if err := tt.Click(a.T("custom.rangeMediumHigh")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	focusCustomSlider(t, tt, a.T("custom.motion"))
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if err := tt.Click(a.T("custom.rangeLowMedium")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click(a.T("custom.reset")); err != nil {
		t.Fatalf("Reset: %v", err)
	}
	tt.Frame()
	if got := customSliderValue(t, tt, a.T("custom.timing")); got != 10 {
		t.Fatalf("reset timing = %v, want 10", got)
	}
	if got := customSliderValue(t, tt, a.T("custom.motion")); got != 40 {
		t.Fatalf("reset motion = %v, want 40", got)
	}
	if got := customSliderValue(t, tt, a.T("custom.precision")); got != 55 {
		t.Fatalf("reset precision = %v, want 55", got)
	}
	if err := tt.Click(a.T("custom.rangeMediumHigh")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := customSliderValue(t, tt, a.T("custom.motion")); got != 100 {
		t.Fatalf("Reset changed other interval: motion = %v, want 100", got)
	}
}

func TestCustomDifficultyDirtyGuardKeepEditingAndDiscard(t *testing.T) {
	csgo := customDifficultyCSGO(t)
	baselineMedium, _ := os.ReadFile(filepath.Join(csgo, "overrides", "Medium", "botprofile.vpk"))
	cfgPath, a := newCustomDifficultyApp(t, csgo, "Medium", "")
	tt := ui.NewTester(a.view, 980, 900)
	tt.Frame()
	if err := tt.Click(a.T("diff.custom")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	focusCustomSlider(t, tt, a.T("custom.timing"))
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if err := tt.Click(a.T("diff.low")); err != nil {
		t.Fatalf("click Low with dirty custom: %v", err)
	}
	tt.Frame()
	if !tt.HasText(a.T("custom.guardTitle")) {
		t.Fatalf("dirty guard not shown: %v", tt.Texts())
	}
	keepInfo, keepOK := tt.AccessByRole(ui.RoleButton, a.T("custom.keepEditing"))
	discardInfo, discardOK := tt.AccessByRole(ui.RoleButton, a.T("custom.discard"))
	if !keepOK || !discardOK || keepInfo.Bounds.X >= discardInfo.Bounds.X {
		t.Fatalf("guard button order = keep %+v, discard %+v", keepInfo, discardInfo)
	}
	if a.cfg.Difficulty != "Medium" {
		t.Fatalf("dirty switch changed config: %q", a.cfg.Difficulty)
	}
	active, _ := os.ReadFile(filepath.Join(csgo, "overrides", "botprofile.vpk"))
	if string(active) != string(baselineMedium) {
		t.Fatal("dirty switch changed active profile before decision")
	}
	if err := tt.Click(a.T("custom.keepEditing")); err != nil {
		t.Fatalf("Keep editing: %v", err)
	}
	tt.Frame()
	if tt.HasText(a.T("custom.guardTitle")) {
		t.Fatal("guard dialog stayed open after Keep editing")
	}
	info, ok := tt.AccessByRole(ui.RoleRadio, a.T("diff.custom"))
	if !ok || !info.Checked {
		t.Fatalf("Custom radio = %+v, want still selected", info)
	}
	if got := customSliderValue(t, tt, a.T("custom.timing")); got != 100 {
		t.Fatalf("Keep editing lost slider value: %v", got)
	}

	if err := tt.Click(a.T("diff.low")); err != nil {
		t.Fatalf("click Low again: %v", err)
	}
	tt.Frame()
	if err := tt.Click(a.T("custom.discard")); err != nil {
		t.Fatalf("Discard changes: %v", err)
	}
	tt.Frame()
	if tt.HasText(a.T("custom.guardTitle")) {
		t.Fatal("guard dialog stayed open after Discard")
	}
	if a.cfg.Difficulty != "Low" {
		t.Fatalf("discard did not switch to Low: %q", a.cfg.Difficulty)
	}
	lowBaseline, _ := os.ReadFile(filepath.Join(csgo, "overrides", "Low", "botprofile.vpk"))
	active, _ = os.ReadFile(filepath.Join(csgo, "overrides", "botprofile.vpk"))
	if string(active) != string(lowBaseline) {
		t.Fatal("discard did not apply Low profile")
	}
	if err := tt.Click(a.T("diff.custom")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := customSliderValue(t, tt, a.T("custom.timing")); got != 10 {
		t.Fatalf("discard did not reset unsaved editor value: %v", got)
	}

	if err := tt.Click(a.T("custom.apply")); err != nil {
		t.Fatalf("Apply after discard: %v", err)
	}
	tt.Frame()
	focusCustomSlider(t, tt, a.T("custom.motion"))
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if err := tt.Click(a.T("diff.medium")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click(a.T("custom.discard")); err != nil {
		t.Fatalf("Discard applied changes: %v", err)
	}
	tt.Frame()
	if a.cfg.Difficulty != "Medium" {
		t.Fatalf("discard after apply did not switch to Medium: %q", a.cfg.Difficulty)
	}
	if err := tt.Click(a.T("diff.custom")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := customSliderValue(t, tt, a.T("custom.motion")); got != 40 {
		t.Fatalf("discard after apply did not restore applied value: %v", got)
	}
	saved, err := core.LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Difficulty != "Medium" {
		t.Fatalf("discard did not save target difficulty: %q", saved.Difficulty)
	}
}

func TestCustomDifficultyApplyWhileCS2RunningShowsRestartNotice(t *testing.T) {
	old := customCS2Running
	customCS2Running = func() bool { return true }
	t.Cleanup(func() { customCS2Running = old })
	csgo := customDifficultyCSGO(t)
	cfgPath, a := newCustomDifficultyApp(t, csgo, "Medium", "")
	tt := ui.NewTester(a.view, 980, 900)
	tt.Frame()
	if err := tt.Click(a.T("diff.custom")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click(a.T("custom.apply")); err != nil {
		t.Fatalf("Apply while running: %v", err)
	}
	tt.Frame()
	if !tt.HasText(a.T("custom.pending")) {
		t.Fatalf("pending restart toast missing: %v", tt.Texts())
	}
	saved, err := core.LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Difficulty != core.CustomDifficultyLevel {
		t.Fatalf("custom difficulty not saved: %+v", saved)
	}
	recipe, ok, err := core.LoadCustomRecipe(filepath.Dir(cfgPath))
	if err != nil || !ok {
		t.Fatalf("recipe not saved while running: ok=%v err=%v", ok, err)
	}
	if recipe.Range != core.CustomRangeLowMedium {
		t.Fatalf("saved recipe = %+v", recipe)
	}
}

func TestCustomDifficultyUpdateFailureReporting(t *testing.T) {
	csgo := customDifficultyCSGO(t)
	_, a := newCustomDifficultyApp(t, csgo, "Medium", "")
	tt := ui.NewTester(a.view, 980, 900)
	tt.Frame()
	err := &core.CustomDifficultyError{
		Class:   core.CustomErrorRecipe,
		Context: "update",
		Outcome: core.CustomOutcomeMedium,
		Err:     errors.New("custom difficulty recipe invalid: broken"),
	}
	a.handleCustomDifficultyError(err)
	tt.Frame()
	if a.cfg.Difficulty != "Medium" {
		t.Fatalf("medium fallback selection = %q, want Medium", a.cfg.Difficulty)
	}
	if !tt.HasText(a.T("errcat.custom_recipe")) || !tt.HasText(a.T("custom.outcome.medium")) || !tt.HasText(a.T("custom.context.update")) {
		t.Fatalf("update failure message missing localized parts: %v", tt.Texts())
	}
	if tt.HasText(err.Error()) {
		t.Fatalf("raw internal error shown: %v", tt.Texts())
	}
	if !tt.HasText(a.T("err.copyCode")) {
		t.Fatalf("error code copy control missing: %v", tt.Texts())
	}

	if err := core.ApplyCustomDifficulty(csgo, a.stateDir(), core.DefaultCustomRecipe()); err != nil {
		t.Fatal(err)
	}
	lastGood := &core.CustomDifficultyError{
		Class:   core.CustomErrorRecipe,
		Context: "update",
		Outcome: core.CustomOutcomeLastGood,
		Err:     errors.New("custom difficulty recipe invalid: broken"),
	}
	a.handleCustomDifficultyError(lastGood)
	tt.Frame()
	if a.cfg.Difficulty != core.CustomDifficultyLevel {
		t.Fatalf("last_good fallback selection = %q, want Custom", a.cfg.Difficulty)
	}
	if a.diffIdx.Get() != customDifficultyIndex {
		t.Fatalf("last_good selection index = %d, want Custom preview", a.diffIdx.Get())
	}

	b, btt := func() (*App, *ui.Tester) {
		_, b := newCustomDifficultyApp(t, csgo, "High", "")
		btt := ui.NewTester(b.view, 980, 900)
		btt.Frame()
		return b, btt
	}()
	b.handleCustomDifficultyError(&core.CustomDifficultyError{
		Class:   core.CustomErrorBaseline,
		Context: "update",
		Outcome: core.CustomOutcomeUnchanged,
		Err:     errors.New("custom difficulty baseline missing"),
	})
	btt.Frame()
	if b.cfg.Difficulty != "High" {
		t.Fatalf("unchanged outcome changed selection: %q", b.cfg.Difficulty)
	}
	if !btt.HasText(b.T("errcat.custom_baseline")) || !btt.HasText(b.T("custom.outcome.unchanged")) {
		t.Fatalf("unchanged failure message incomplete: %v", btt.Texts())
	}
	if strings.Contains(strings.Join(btt.Texts(), " "), "baseline missing") {
		t.Fatalf("raw baseline error leaked: %v", btt.Texts())
	}
}

func TestCustomDifficultyApplyWhileAlreadyActiveClearsDirtyState(t *testing.T) {
	csgo := customDifficultyCSGO(t)
	_, a := newCustomDifficultyApp(t, csgo, "Medium", "")
	tt := ui.NewTester(a.view, 980, 900)
	tt.Frame()
	if err := tt.Click(a.T("diff.custom")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click(a.T("custom.apply")); err != nil {
		t.Fatalf("first Apply: %v", err)
	}
	tt.Frame()
	if a.diff.Get().Current != core.CustomDifficultyLevel {
		t.Fatalf("difficulty after first Apply = %q", a.diff.Get().Current)
	}
	focusCustomSlider(t, tt, a.T("custom.timing"))
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if !tt.HasText(a.T("custom.unsaved")) {
		t.Fatalf("unsaved label missing after edit: %v", tt.Texts())
	}
	if err := tt.Click(a.T("custom.apply")); err != nil {
		t.Fatalf("second Apply: %v", err)
	}
	tt.Frame()
	if tt.HasText(a.T("custom.unsaved")) {
		t.Fatalf("unsaved label still shown after Apply while Custom active: %v", tt.Texts())
	}
	applyInfo, ok := tt.AccessByRole(ui.RoleButton, a.T("custom.apply"))
	if !ok || !applyInfo.Disabled {
		t.Fatalf("Apply after second Apply = %+v, want disabled", applyInfo)
	}
}

func TestCustomDifficultyParameterInfoIcons(t *testing.T) {
	csgo := customDifficultyCSGO(t)
	_, a := newCustomDifficultyApp(t, csgo, "Medium", "")
	tt := ui.NewTester(a.view, 980, 900)
	tt.Frame()
	if err := tt.Click(a.T("diff.custom")); err != nil {
		t.Fatalf("click Custom: %v", err)
	}
	tt.Frame()
	for _, key := range []string{"custom.timingInfo", "custom.motionInfo", "custom.precisionInfo"} {
		want := a.T(key)
		found := false
		for _, info := range tt.AccessAll() {
			if info.Role == ui.RoleButton {
				continue
			}
			if info.Description == want {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("info icon with description %q not found", want)
		}
	}
	for _, info := range tt.AccessAll() {
		if info.Role == ui.RoleButton && strings.HasPrefix(info.Name, "custom.") {
			t.Fatalf("unexpected clickable info button: %+v", info)
		}
	}
}
