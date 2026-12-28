package main

import (
	"errors"
	"math"
	"path/filepath"
	"reflect"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

const customDifficultyIndex = 3

var customRangeKeys = []string{core.CustomRangeLowMedium, core.CustomRangeMediumHigh}

var customCS2Running = core.CS2Running

func (a *App) stateDir() string {
	if a.cfgPath == "" {
		return ""
	}
	return filepath.Dir(a.cfgPath)
}

func copyCustomRecipe(r core.CustomRecipe) core.CustomRecipe {
	out := core.CustomRecipe{Interpolation: r.Interpolation, Range: r.Range, Ranges: map[string]core.CustomSliders{}}
	for k, v := range r.Ranges {
		out.Ranges[k] = v
	}
	return out
}

func initialDiffIndex(level string) int {
	if level == core.CustomDifficultyLevel {
		return customDifficultyIndex
	}
	return indexOf(core.DifficultyLevels, level)
}

func customRangeIndex(name string) int {
	for i, key := range customRangeKeys {
		if key == name {
			return i
		}
	}
	return 0
}

func customRangeAvailable(ranges []string, name string) bool {
	for _, r := range ranges {
		if r == name {
			return true
		}
	}
	return false
}

func (a *App) customDirty() bool {
	base := core.DefaultCustomRecipe()
	if a.customHasApplied {
		base = a.customApplied
	}
	return !reflect.DeepEqual(a.customEditor, base)
}

func (a *App) customDirtyReactive() bool {
	a.diff.Get()
	a.customTiming.Get()
	a.customMotion.Get()
	a.customPrecision.Get()
	a.customRangeIdx.Get()
	a.customRecipeRev.Get()
	return a.customDirty()
}

func (a *App) loadCustomSignals() {
	sliders := a.customEditor.Ranges[a.customEditor.Range]
	a.customRangeIdx.Set(customRangeIndex(a.customEditor.Range))
	a.customTiming.Set(float64(sliders.Timing))
	a.customMotion.Set(float64(sliders.Motion))
	a.customPrecision.Set(float64(sliders.Precision))
}

func (a *App) customSignals() core.CustomSliders {
	return core.CustomSliders{
		Timing:    int(math.Round(a.customTiming.Peek())),
		Motion:    int(math.Round(a.customMotion.Peek())),
		Precision: int(math.Round(a.customPrecision.Peek())),
	}
}

func (a *App) syncCustomEditorFromSignals() {
	a.customEditor.Ranges[a.customEditor.Range] = a.customSignals()
}

func (a *App) customSliderChanged() {
	a.syncCustomEditorFromSignals()
}

func (a *App) customRangeChanged() {
	a.syncCustomEditorFromSignals()
	idx := a.customRangeIdx.Peek()
	if idx >= 0 && idx < len(customRangeKeys) {
		a.customEditor.Range = customRangeKeys[idx]
	}
	a.loadCustomSignals()
}

func (a *App) resetCustomEditor() {
	a.customEditor.Ranges[a.customEditor.Range] = core.DefaultCustomRecipe().Ranges[a.customEditor.Range]
	a.loadCustomSignals()
}

func (a *App) restoreAppliedCustomEditor() {
	base := core.DefaultCustomRecipe()
	if a.customHasApplied {
		base = copyCustomRecipe(a.customApplied)
	}
	a.customEditor = copyCustomRecipe(base)
	a.customRecipeRev.Set(a.customRecipeRev.Peek() + 1)
	a.loadCustomSignals()
}

func (a *App) customRecipeFromEditor() core.CustomRecipe {
	a.syncCustomEditorFromSignals()
	return copyCustomRecipe(a.customEditor)
}

func (a *App) ensureAvailableCustomRange() {
	if a.customHasApplied || len(a.customEditor.Ranges) == 0 {
		return
	}
	ranges := a.diff.Get().CustomRanges
	if len(ranges) == 0 || customRangeAvailable(ranges, a.customEditor.Range) {
		return
	}
	a.customEditor.Range = ranges[0]
	a.loadCustomSignals()
}

func (a *App) customRangeLabel(name string) string {
	switch name {
	case core.CustomRangeLowMedium:
		return a.T("custom.rangeLowMedium")
	case core.CustomRangeMediumHigh:
		return a.T("custom.rangeMediumHigh")
	default:
		return name
	}
}

func (a *App) difficultyLabel(level string) string {
	switch level {
	case "Low":
		return a.T("diff.low")
	case "Medium":
		return a.T("diff.medium")
	case "High":
		return a.T("diff.high")
	case core.CustomDifficultyLevel:
		return a.T("diff.custom")
	default:
		return level
	}
}

func (a *App) customStateLabel() string {
	info := a.diff.Get()
	if info.Current == core.CustomDifficultyLevel && a.customHasApplied {
		return a.Tf("custom.applied", map[string]string{"range": a.customRangeLabel(a.customApplied.Range)})
	}
	if info.Current != "" {
		return a.Tf("custom.currentActive", map[string]string{"level": a.difficultyLabel(info.Current)})
	}
	return ""
}

func (a *App) customScaleText() string {
	a.customRangeIdx.Get()
	lower, upper := a.difficultyLabel("Low"), a.difficultyLabel("Medium")
	if a.customEditor.Range == core.CustomRangeMediumHigh {
		lower, upper = a.difficultyLabel("Medium"), a.difficultyLabel("High")
	}
	return a.Tf("custom.scale", map[string]string{"lower": lower, "upper": upper})
}

func (a *App) customRangeReady() bool {
	if a.csgoPath() == "" {
		return false
	}
	return customRangeAvailable(a.diff.Get().CustomRanges, a.customEditor.Range)
}

func (a *App) customApplyDisabled() bool {
	if !a.customRangeReady() {
		return true
	}
	return a.diff.Get().Current == core.CustomDifficultyLevel && !a.customDirtyReactive()
}

func (a *App) onDifficultySelected() {
	i := a.diffIdx.Peek()
	if i == customDifficultyIndex {
		a.customSelected = true
		a.customPreviewing = true
		a.ensureAvailableCustomRange()
		return
	}
	if i < 0 || i >= len(core.DifficultyLevels) {
		return
	}
	if a.customSelected && a.customDirty() {
		a.diffIdx.Set(customDifficultyIndex)
		a.customPendingDiff.Set(i)
		a.customGuardOpen.Set(true)
		return
	}
	a.customSelected = false
	a.customPreviewing = false
	a.applyDifficulty(i)
}

func (a *App) discardCustomAndSwitch() {
	target := a.customPendingDiff.Peek()
	a.customGuardOpen.Set(false)
	a.restoreAppliedCustomEditor()
	a.customSelected = false
	a.customPreviewing = false
	if target >= 0 && target < len(core.DifficultyLevels) {
		a.applyDifficulty(target)
		return
	}
	a.refresh(false)
}

func (a *App) keepEditingCustom() {
	a.customGuardOpen.Set(false)
	a.diffIdx.Set(customDifficultyIndex)
	a.customSelected = true
}

func (a *App) applyCustomDifficulty() {
	csgo := a.csgoPath()
	if csgo == "" {
		return
	}
	recipe := a.customRecipeFromEditor()
	err := core.ApplyCustomDifficulty(csgo, a.stateDir(), recipe)
	if err != nil {
		a.handleCustomDifficultyError(err)
		return
	}
	a.customApplied = copyCustomRecipe(recipe)
	a.customHasApplied = true
	a.customRecipeRev.Set(a.customRecipeRev.Peek() + 1)
	a.customSelected = true
	a.customPreviewing = false
	a.cfg.Difficulty = core.CustomDifficultyLevel
	if customCS2Running() {
		a.pendingDiff.Set(true)
		a.toast(a.T("custom.pending"))
	} else {
		a.toast(a.Tf("custom.appliedToast", map[string]string{"range": a.customRangeLabel(recipe.Range)}))
	}
	a.refresh(false)
	a.saveConfig()
}

func customOutcomeDifficulty(outcome core.CustomDifficultyOutcome) string {
	switch outcome {
	case core.CustomOutcomeLastGood:
		return core.CustomDifficultyLevel
	case core.CustomOutcomeMedium:
		return "Medium"
	}
	return ""
}

func (a *App) handleCustomDifficultyError(err error) {
	var cerr *core.CustomDifficultyError
	if !errors.As(err, &cerr) {
		a.fail(err)
		return
	}
	if level := customOutcomeDifficulty(cerr.Outcome); level != "" {
		a.cfg.Difficulty = level
	}
	switch cerr.Outcome {
	case core.CustomOutcomeLastGood:
		a.customSelected = true
		a.customPreviewing = false
		a.diffIdx.Set(customDifficultyIndex)
	case core.CustomOutcomeMedium:
		a.customSelected = false
		a.customPreviewing = false
	case core.CustomOutcomeUnchanged:
		a.customSelected = false
		a.customPreviewing = false
	}
	a.refresh(false)
	a.saveConfig()
	a.fail(err)
}

func (a *App) customGuardDialog() {
	ui.Dialog(a.customGuardOpen, func(panel ui.Element) {
		ui.Column().Style(s.Gap(currentTheme().Space(3)), s.Width(440)).Children(func() {
			ui.Text(a.T("custom.guardTitle")).Style(titleStyle())
			ui.Text(a.T("custom.guardBody"))
			ui.Row().Style(s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Grow(1))
				ui.PrimaryButton(a.T("custom.keepEditing")).OnClick(func() { a.keepEditingCustom() })
				ui.Button(a.T("custom.discard")).OnClick(func() { a.discardCustomAndSwitch() })
			})
		})
	})
}

func (a *App) customSliderRow(label, infoKey string, sig *ui.Signal[float64]) {
	ui.Row().Style(s.Align(s.Center), s.Gap(currentTheme().Space(3))).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(currentTheme().Space(1.5)), s.Width(130)).Children(func() {
			ui.Text(label)
			infoIcon(func() string { return a.T(infoKey) })
		})
		ui.Text("0").Style(s.Of(smallStyle(), s.TextColor(s.Palette.TextMuted)))
		ui.StepSlider(sig, 0, 100, 5).Label(label).Style(s.Width(260)).OnChange(func() { a.customSliderChanged() })
		ui.Text("100").Style(s.Of(smallStyle(), s.TextColor(s.Palette.TextMuted)))
		ui.Text(func() string { return strconv.Itoa(int(math.Round(sig.Get()))) }).Style(s.Width(36))
	})
}

func (a *App) customDifficultyControls() {
	ui.Column().Style(s.Gap(currentTheme().Space(2.5))).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(currentTheme().Space(3))).Children(func() {
			ui.Text(a.T("custom.rangeLabel")).Style(s.Width(90))
			seg := ui.Segmented(a.customRangeIdx, a.T("custom.rangeLowMedium"), a.T("custom.rangeMediumHigh"))
			seg.Label(a.T("custom.rangeLabel"))
			seg.Style(s.Width(280))
			seg.OnChange(func() { a.customRangeChanged() })
			ranges := a.diff.Get().CustomRanges
			seg.Choice(0).Disabled(func() bool { return !customRangeAvailable(ranges, core.CustomRangeLowMedium) })
			seg.Choice(1).Disabled(func() bool { return !customRangeAvailable(ranges, core.CustomRangeMediumHigh) })
		})
		ui.Text(func() string { return a.customScaleText() }).Style(s.Of(smallStyle(), s.TextColor(s.Palette.TextMuted)))
		ui.Show(func() bool { return !a.customRangeReady() }, func() {
			ui.Text(a.T("custom.rangeUnavailable")).Style(s.Of(smallStyle(), s.TextColor(s.Palette.Danger)))
		})
		a.customSliderRow(a.T("custom.timing"), "custom.timingInfo", a.customTiming)
		a.customSliderRow(a.T("custom.motion"), "custom.motionInfo", a.customMotion)
		a.customSliderRow(a.T("custom.precision"), "custom.precisionInfo", a.customPrecision)
		ui.Row().Style(s.Align(s.Center), s.Gap(currentTheme().Space(2.5)), s.Wrap(true)).Children(func() {
			ui.Text(func() string { return a.customStateLabel() }).Style(smallStyle())
			ui.Show(a.customDirtyReactive, func() {
				ui.Text(a.T("custom.unsaved")).Style(s.Of(smallStyle(), s.TextColor(s.Palette.Warning)))
			})
			ui.Box().Style(s.Grow(1))
			ui.Button(a.T("custom.reset")).Disabled(func() bool { return !a.customRangeReady() }).OnClick(func() { a.resetCustomEditor() })
			ui.PrimaryButton(a.T("custom.apply")).Disabled(a.customApplyDisabled).OnClick(func() { a.applyCustomDifficulty() })
		})
	})
}

func (a *App) customRangeUnavailableText() string {
	if a.csgoPath() == "" || len(a.diff.Get().CustomRanges) > 0 {
		return ""
	}
	return a.T("custom.unavailable")
}
