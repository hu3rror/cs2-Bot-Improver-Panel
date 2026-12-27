package core

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	CustomErrorBaseline     = "baseline"
	CustomErrorRecipe       = "recipe"
	CustomErrorGeneration   = "generation"
	CustomErrorValidation   = "validation"
	CustomErrorVerification = "verification"
)

type CustomDifficultyOutcome string

const (
	CustomOutcomeLastGood  CustomDifficultyOutcome = "last_good"
	CustomOutcomeMedium    CustomDifficultyOutcome = "medium"
	CustomOutcomeUnchanged CustomDifficultyOutcome = "unchanged"
)

type CustomDifficultyError struct {
	Class   string
	Context string
	Outcome CustomDifficultyOutcome
	Err     error
}

func (e *CustomDifficultyError) Error() string {
	return fmt.Sprintf("custom difficulty %s failed (%s): %s", e.Class, e.Context, e.Outcome)
}

func (e *CustomDifficultyError) Unwrap() error {
	return e.Err
}

func customDifficultyClass(err error) string {
	if err == nil {
		return CustomErrorGeneration
	}
	msg := err.Error()
	switch {
	case strings.HasPrefix(msg, "custom difficulty baseline"):
		return CustomErrorBaseline
	case strings.HasPrefix(msg, "custom difficulty recipe"):
		return CustomErrorRecipe
	case strings.Contains(msg, "validation failed"):
		return CustomErrorValidation
	case strings.Contains(msg, "verification failed"):
		return CustomErrorVerification
	default:
		return CustomErrorGeneration
	}
}

func customDifficultyFailure(context string, outcome CustomDifficultyOutcome, cause error) error {
	return &CustomDifficultyError{
		Class:   customDifficultyClass(cause),
		Context: context,
		Outcome: outcome,
		Err:     cause,
	}
}

func encodeCustomRecipe(recipe CustomRecipe) ([]byte, error) {
	if err := recipe.Validate(); err != nil {
		return nil, err
	}
	data, err := json.MarshalIndent(recipe, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("custom difficulty recipe invalid: %w", err)
	}
	return append(data, '\n'), nil
}

func hashBytes(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func readFileOptional(path string) ([]byte, bool, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	return data, true, nil
}

func customActivePath(csgo string) string {
	return filepath.Join(csgo, "overrides", "botprofile.vpk")
}

func activeMatchesCustomState(csgo string, st customDifficultyState) bool {
	if csgo == "" || st.ArtifactSHA256 == "" {
		return false
	}
	active, err := os.ReadFile(customActivePath(csgo))
	if err != nil {
		return false
	}
	return hashBytes(active) == st.ArtifactSHA256
}

func ResolveCustomDifficultyInfo(csgo, stateDir, recorded string) DifficultyInfo {
	info := readDifficulty(csgo, CS2Running())
	applyCustomDifficultyInfo(csgo, stateDir, recorded, &info)
	return info
}

func applyCustomDifficultyInfo(csgo, stateDir, recorded string, info *DifficultyInfo) {
	if csgo == "" {
		return
	}
	info.CustomRanges = availableCustomRanges(csgo)
	recipeRaw, exists, err := readFileOptional(customRecipePath(stateDir))
	if stateDir == "" || !exists || err != nil {
		return
	}
	recipe, err := CustomRecipeFromJSON(recipeRaw)
	if err != nil {
		return
	}
	st, ok, err := loadCustomState(stateDir)
	if !ok || err != nil {
		return
	}
	if st.RecipeSHA256 != hashBytes(recipeRaw) || st.Range != recipe.Range {
		return
	}
	if recorded == CustomDifficultyLevel && activeMatchesCustomState(csgo, st) {
		info.Current = CustomDifficultyLevel
	}
}

func ReadPanelStateWithCustom(csgo, desired, stateDir, recorded string) PanelState {
	running := CS2Running()
	copies, cfgErr := loadCfgs(csgo)
	present := CfgPresent(csgo)
	info := readDifficulty(csgo, running)
	applyCustomDifficultyInfo(csgo, stateDir, recorded, &info)
	state := PanelState{
		Mode:       readMode(csgo, desired, running),
		Difficulty: info,
		Presets:    presetsState(running, present, copies, cfgErr),
		BotItems:   botItemsState(csgo, running, present, copies, cfgErr),
		Rules:      rulesState(running, present, copies, cfgErr),
		DropKnives: dropKnivesState(running, present, copies, cfgErr),
	}
	state.Inconsistent = append(state.Inconsistent, state.Presets.Inconsistent...)
	state.Inconsistent = append(state.Inconsistent, state.BotItems.Inconsistent...)
	state.Inconsistent = append(state.Inconsistent, state.Rules.Inconsistent...)
	state.Inconsistent = append(state.Inconsistent, state.DropKnives.Inconsistent...)
	return state
}

func installCustomActive(csgo string, data []byte) error {
	dst := customActivePath(csgo)
	_ = BackupOnce(dst)
	if err := WriteFileAtomic(dst, data, 0o644); err != nil {
		return fmt.Errorf("custom difficulty validation failed: cannot write active profile")
	}
	active, err := os.ReadFile(dst)
	if err != nil || hashBytes(active) != hashBytes(data) {
		return errors.New("difficulty copy verification failed")
	}
	return nil
}

type customActiveSnapshot struct {
	data    []byte
	existed bool
}

func captureCustomActive(csgo string) (customActiveSnapshot, error) {
	data, existed, err := readFileOptional(customActivePath(csgo))
	return customActiveSnapshot{data: data, existed: existed}, err
}

func (s customActiveSnapshot) restore(csgo string) error {
	path := customActivePath(csgo)
	if !s.existed {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	if err := WriteFileAtomic(path, s.data, 0o644); err != nil {
		return err
	}
	active, err := os.ReadFile(path)
	if err != nil || hashBytes(active) != hashBytes(s.data) {
		return errors.New("difficulty copy verification failed")
	}
	return nil
}

type customSavedFiles struct {
	recipe    []byte
	hasRecipe bool
	state     []byte
	hasState  bool
	lastGood  []byte
	hasLast   bool
}

func snapshotCustomFiles(stateDir string) (customSavedFiles, error) {
	var out customSavedFiles
	var err error
	if out.recipe, out.hasRecipe, err = readFileOptional(customRecipePath(stateDir)); err != nil {
		return out, err
	}
	if out.state, out.hasState, err = readFileOptional(customStatePath(stateDir)); err != nil {
		return out, err
	}
	if out.lastGood, out.hasLast, err = readFileOptional(customLastGoodPath(stateDir)); err != nil {
		return out, err
	}
	return out, nil
}

func restoreCustomFile(path string, data []byte, existed bool) {
	if existed {
		_ = WriteFileAtomic(path, data, 0o644)
	} else {
		_ = os.Remove(path)
	}
}

func restoreCustomFiles(stateDir string, snap customSavedFiles) {
	restoreCustomFile(customRecipePath(stateDir), snap.recipe, snap.hasRecipe)
	restoreCustomFile(customStatePath(stateDir), snap.state, snap.hasState)
	restoreCustomFile(customLastGoodPath(stateDir), snap.lastGood, snap.hasLast)
}

func restoreLastGoodCustom(csgo, stateDir string) error {
	data, err := os.ReadFile(customLastGoodPath(stateDir))
	if err != nil {
		return err
	}
	if err := validateStoredCustomVPK(data); err != nil {
		return err
	}
	return installCustomActive(csgo, data)
}

func installMediumFallback(csgo string) error {
	medium := filepath.Join(csgo, "overrides", "Medium", "botprofile.vpk")
	data, err := os.ReadFile(medium)
	if err != nil {
		return err
	}
	if err := validateStoredCustomVPK(data); err != nil {
		return err
	}
	return installCustomActive(csgo, data)
}

func customFallbackLadder(csgo, stateDir, context string, cause error, active customActiveSnapshot) error {
	if err := restoreLastGoodCustom(csgo, stateDir); err == nil {
		return customDifficultyFailure(context, CustomOutcomeLastGood, cause)
	}
	if err := installMediumFallback(csgo); err == nil {
		return customDifficultyFailure(context, CustomOutcomeMedium, cause)
	}
	_ = active.restore(csgo)
	return customDifficultyFailure(context, CustomOutcomeUnchanged, cause)
}

func ApplyCustomDifficulty(csgo, stateDir string, recipe CustomRecipe) error {
	if stateDir == "" {
		return customDifficultyFailure("apply", CustomOutcomeUnchanged, fmt.Errorf("custom difficulty recipe invalid: state directory unavailable"))
	}
	active, err := captureCustomActive(csgo)
	if err != nil {
		return customDifficultyFailure("apply", CustomOutcomeUnchanged, fmt.Errorf("custom difficulty generation failed: cannot read active profile"))
	}
	if err := recipe.Validate(); err != nil {
		return customFallbackLadder(csgo, stateDir, "apply", err, active)
	}
	snap, err := snapshotCustomFiles(stateDir)
	if err != nil {
		return customDifficultyFailure("apply", CustomOutcomeUnchanged, fmt.Errorf("custom difficulty generation failed: cannot read saved state"))
	}
	artifact, err := BuildCustomProfile(csgo, recipe)
	if err != nil {
		return customFallbackLadder(csgo, stateDir, "apply", err, active)
	}
	pair, err := loadCustomBaselinePair(csgo, recipe.Range)
	if err != nil {
		return customFallbackLadder(csgo, stateDir, "apply", err, active)
	}
	recipeData, err := encodeCustomRecipe(recipe)
	if err != nil {
		restoreCustomFiles(stateDir, snap)
		return customFallbackLadder(csgo, stateDir, "apply", err, active)
	}
	st := customDifficultyState{
		RecipeSHA256:   hashBytes(recipeData),
		Range:          recipe.Range,
		LowerSHA256:    pair.lowerHash,
		UpperSHA256:    pair.upperHash,
		ArtifactSHA256: hashBytes(artifact),
		ArtifactSize:   int64(len(artifact)),
	}
	if err := WriteFileAtomic(customRecipePath(stateDir), recipeData, 0o644); err != nil {
		restoreCustomFiles(stateDir, snap)
		return customFallbackLadder(csgo, stateDir, "apply", fmt.Errorf("custom difficulty validation failed: cannot save recipe"), active)
	}
	if err := WriteFileAtomic(customLastGoodPath(stateDir), artifact, 0o644); err != nil {
		restoreCustomFiles(stateDir, snap)
		return customFallbackLadder(csgo, stateDir, "apply", fmt.Errorf("custom difficulty validation failed: cannot save last-good profile"), active)
	}
	if err := installCustomActive(csgo, artifact); err != nil {
		restoreCustomFiles(stateDir, snap)
		return customFallbackLadder(csgo, stateDir, "apply", err, active)
	}
	if err := saveCustomState(stateDir, st); err != nil {
		restoreCustomFiles(stateDir, snap)
		return customFallbackLadder(csgo, stateDir, "apply", fmt.Errorf("custom difficulty validation failed: cannot save state"), active)
	}
	return nil
}

func priorCustomActive(csgo, stateDir, recorded string) bool {
	if recorded != CustomDifficultyLevel {
		return false
	}
	st, ok, err := loadCustomState(stateDir)
	if !ok || err != nil {
		return false
	}
	return activeMatchesCustomState(csgo, st)
}

func ReconcileCustomDifficulty(csgo, stateDir, recorded string) error {
	prior := priorCustomActive(csgo, stateDir, recorded)
	return reconcileCustomDifficulty(csgo, stateDir, prior, false)
}

func reconcileCustomDifficultiesForInstall(csgo, stateDir string, prior bool) error {
	return reconcileCustomDifficulty(csgo, stateDir, prior, true)
}

func reconcileCustomDifficulty(csgo, stateDir string, prior, force bool) error {
	if stateDir == "" {
		return nil
	}
	if !prior {
		recipeRaw, exists, err := readFileOptional(customRecipePath(stateDir))
		if err != nil {
			return customDifficultyFailure("update", CustomOutcomeUnchanged, fmt.Errorf("custom difficulty recipe invalid: cannot read recipe"))
		}
		if !exists {
			return nil
		}
		if _, err := CustomRecipeFromJSON(recipeRaw); err != nil {
			return customDifficultyFailure("update", CustomOutcomeUnchanged, err)
		}
	}
	active, activeErr := captureCustomActive(csgo)
	if activeErr != nil {
		return customDifficultyFailure("update", CustomOutcomeUnchanged, fmt.Errorf("custom difficulty generation failed: cannot read active profile"))
	}
	snap, snapErr := snapshotCustomFiles(stateDir)
	fallback := func(cause error) error {
		if snapErr == nil {
			restoreCustomFiles(stateDir, snap)
		}
		if !prior {
			_ = active.restore(csgo)
			return customDifficultyFailure("update", CustomOutcomeUnchanged, cause)
		}
		return customFallbackLadder(csgo, stateDir, "update", cause, active)
	}
	if snapErr != nil {
		return fallback(fmt.Errorf("custom difficulty generation failed: cannot read saved state"))
	}
	recipeRaw, exists, err := readFileOptional(customRecipePath(stateDir))
	if err != nil {
		return fallback(fmt.Errorf("custom difficulty recipe invalid: cannot read recipe"))
	}
	if !exists {
		return nil
	}
	recipe, err := CustomRecipeFromJSON(recipeRaw)
	if err != nil {
		return fallback(err)
	}
	st, hasState, stateErr := loadCustomState(stateDir)
	force = force || stateErr != nil || !hasState
	recipeHash := hashBytes(recipeRaw)
	lower, upper, err := customRangeLevels(recipe.Range)
	if err != nil {
		return fallback(err)
	}
	_, lhash, lerr := findCustomBaselineVPK(csgo, lower)
	if lerr != nil {
		return fallback(lerr)
	}
	_, uhash, uerr := findCustomBaselineVPK(csgo, upper)
	if uerr != nil {
		return fallback(uerr)
	}
	if !force && st.RecipeSHA256 == recipeHash && st.Range == recipe.Range &&
		st.LowerSHA256 == lhash && st.UpperSHA256 == uhash {
		lastGood, lerr := os.ReadFile(customLastGoodPath(stateDir))
		if lerr == nil && hashBytes(lastGood) == st.ArtifactSHA256 {
			return nil
		}
	}
	artifact, err := BuildCustomProfile(csgo, recipe)
	if err != nil {
		return fallback(err)
	}
	if prior {
		if err := installCustomActive(csgo, artifact); err != nil {
			return fallback(err)
		}
	}
	newState := customDifficultyState{
		RecipeSHA256:   recipeHash,
		Range:          recipe.Range,
		LowerSHA256:    lhash,
		UpperSHA256:    uhash,
		ArtifactSHA256: hashBytes(artifact),
		ArtifactSize:   int64(len(artifact)),
	}
	if err := WriteFileAtomic(customLastGoodPath(stateDir), artifact, 0o644); err != nil {
		return fallback(fmt.Errorf("custom difficulty validation failed: cannot save last-good profile"))
	}
	if err := saveCustomState(stateDir, newState); err != nil {
		return fallback(fmt.Errorf("custom difficulty validation failed: cannot save state"))
	}
	return nil
}

func CustomSlidersValid(s CustomSliders) bool {
	return s.Timing >= 0 && s.Timing <= 100 && s.Motion >= 0 && s.Motion <= 100 && s.Precision >= 0 && s.Precision <= 100
}

func CLIRecipeFromSliders(rangeName string, timing, motion, precision int) CustomRecipe {
	r := DefaultCustomRecipe()
	r.Range = rangeName
	r.Ranges[rangeName] = CustomSliders{Timing: timing, Motion: motion, Precision: precision}
	return r
}

func CustomArtifactMatchesActive(csgo string, artifact []byte) bool {
	active, err := os.ReadFile(customActivePath(csgo))
	if err != nil {
		return false
	}
	return hashBytes(active) == hashBytes(artifact)
}

func CustomRecipeRangeAvailable(csgo, rangeName string) bool {
	_, err := loadCustomBaselinePair(csgo, rangeName)
	return err == nil
}
