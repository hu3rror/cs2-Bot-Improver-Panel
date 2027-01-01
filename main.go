package main

import (
	"errors"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

const appName = "CS2 Bot Improver Panel"

type App struct {
	win                         *mygo.Window
	cfgPath                     string
	cfg                         core.Config
	notice                      *ui.Signal[string]
	page                        *ui.Signal[string]
	gameplayTab                 *ui.Signal[int]
	knifeSearch                 *ui.Signal[string]
	csgo                        *ui.Signal[string]
	dir                         *ui.Signal[core.Directory]
	files                       *ui.Signal[core.FilesReport]
	mode                        *ui.Signal[core.ModeInfo]
	diff                        *ui.Signal[core.DifficultyInfo]
	presets                     *ui.Signal[core.PresetsState]
	items                       *ui.Signal[core.BotItemsState]
	rules                       *ui.Signal[core.RulesState]
	knives                      *ui.Signal[core.DropKnivesState]
	inconsistent                *ui.Signal[[]string]
	language                    *ui.Signal[string]
	langRev                     *ui.Signal[int]
	appearance                  *ui.Signal[int]
	firstRun                    *ui.Signal[bool]
	updates                     updateService
	components                  core.ComponentLifecycleService
	localSkins                  *ui.Signal[core.LocalSkinsInspection]
	localSkinsStore             *ui.Signal[core.SkinRecordStore]
	localSkinsSelection         *ui.Signal[core.SteamIDSelection]
	localSkinsAccountChoice     *ui.Signal[string]
	localSkinsManualOpen        *ui.Signal[bool]
	localSkinsManual            *ui.Signal[string]
	localSkinsDef               *ui.Signal[string]
	localSkinsPaint             *ui.Signal[string]
	localSkinsWear              *ui.Signal[string]
	localSkinsSeed              *ui.Signal[string]
	localSkinsNametag           *ui.Signal[string]
	localSkinsStatTrak          *ui.Signal[string]
	localSkinsTeam              *ui.Signal[int]
	localSkinsSlot              *ui.Signal[string]
	localSkinsPreset            *ui.Signal[string]
	localSkinsKey               *ui.Signal[string]
	localSkinsStyle             *ui.Signal[string]
	localSkinsTint              *ui.Signal[string]
	localSkinsCharges           *ui.Signal[string]
	localSkinsMusicID           *ui.Signal[string]
	localSkinsPetID             *ui.Signal[string]
	localSkinsUID               *ui.Signal[string]
	localSkinsUpgradeLevel      *ui.Signal[string]
	localSkinsSouvenir          *ui.Signal[string]
	localSkinsHash              *ui.Signal[string]
	localSkinsStickers          *ui.Signal[string]
	localSkinsKeychains         *ui.Signal[string]
	localSkinsLoadoutText       *ui.Signal[string]
	localSkinsAdvancedOpen      *ui.Signal[bool]
	localSkinsCopyFeedback      *ui.Signal[string]
	localSkinsError             *ui.Signal[string]
	localSkinsInstallFailed     *ui.Signal[bool]
	localSkinsSaved             *ui.Signal[bool]
	localSkinsRestart           *ui.Signal[bool]
	localSkinsFeature           *ui.Signal[bool]
	hideOnLaunch                *ui.Signal[bool]
	localSkinsEnable            *ui.Signal[bool]
	localSkinsOverview          *ui.Signal[bool]
	localSkinsInstalling        *ui.Signal[bool]
	localSkinsProgress          *ui.Signal[float64]
	localSkinsUninstalling      *ui.Signal[bool]
	localSkinsReconcileDeferred bool
	modeTransitioning           *ui.Signal[bool]
	suppressModeToast           bool
	localSkinsLegacyOpen        *ui.Signal[bool]
	localSkinsLegacyResult      *ui.Signal[*core.LocalSkinLegacyMigrationResult]
	localSkinsLegacyError       *ui.Signal[string]
	localSkinsMigrating         *ui.Signal[bool]
	localSkinsMigrationProgress *ui.Signal[float64]
	localSkinsLegacyLayoutOpen  *ui.Signal[bool]
	localSkinsLegacyLayoutShown bool
	upstreamInstallPrompted     bool
	updateInfo                  *ui.Signal[*panelUpdate]
	updateOpen                  *ui.Signal[bool]
	updating                    *ui.Signal[bool]
	updateProgress              *ui.Signal[float64]
	upstreamTag                 *ui.Signal[string]
	upstreamHasUpdate           *ui.Signal[bool]
	upstreamCatalog             *ui.Signal[core.Catalog]
	upstreamInstalled           *ui.Signal[core.InstalledPatch]
	upstreamVerified            *ui.Signal[*core.CatalogEntry]
	upstreamPatchCheck          *ui.Signal[core.UpstreamPatchInspection]
	patchOpen                   *ui.Signal[bool]
	upstreamTarget              *ui.Signal[*core.CatalogEntry]
	upstreamOpen                *ui.Signal[bool]
	installingUpstream          *ui.Signal[bool]
	upstreamProgress            *ui.Signal[float64]
	preInstallFileBackups       *ui.Signal[core.PreInstallFileBackupListing]
	upstreamUninstallCheck      *ui.Signal[core.UpstreamPatchUninstallInspection]
	upstreamUninstallOpen       *ui.Signal[bool]
	upstreamUninstallResult     *ui.Signal[*core.UpstreamPatchUninstallResult]
	upstreamUninstallError      *ui.Signal[string]
	uninstallingUpstream        *ui.Signal[bool]
	upstreamUninstallProgress   *ui.Signal[float64]
	upstreamAdoptionCheck       *ui.Signal[core.LegacyAdoptionInspection]
	upstreamAdoptionOpen        *ui.Signal[bool]
	upstreamAdoptionResult      *ui.Signal[*core.LegacyUpstreamPatchAdoptionResult]
	upstreamAdoptionError       *ui.Signal[string]
	adoptingUpstream            *ui.Signal[bool]
	upstreamAdoptionBackup      *ui.Signal[bool]
	upstreamAdoptionSnapshot    *ui.Signal[string]
	upstreamAdoptionProgress    *ui.Signal[float64]
	upstreamCatalogRev          int
	upstreamStatusRev           int
	upstreamStatusCSGO          string
	updateState                 *ui.Signal[updateCheckState]
	checkInFlight               atomic.Bool
	postUI                      func(func())
	applyTheme                  func(mygo.ThemeSource)

	modeIdx, diffIdx, aimIdx, nadesIdx *ui.Signal[int]

	customRangeIdx, customPendingDiff           *ui.Signal[int]
	customGuardOpen                             *ui.Signal[bool]
	customRecipeRev                             *ui.Signal[int]
	customTiming, customMotion, customPrecision *ui.Signal[float64]
	customEditor                                core.CustomRecipe
	customApplied                               core.CustomRecipe
	customHasApplied                            bool
	customSelected                              bool
	customPreviewing                            bool

	skins, profiles, agents, music, weapons, knivesItem, gloves, stickers, charms *ui.Signal[bool]
	ruleOvertime, ruleFriendly, ruleBoosting, ruleBhop                            *ui.Signal[bool]
	c4Text, molotovText                                                           *ui.Signal[string]

	pendingMode, pendingDiff, pendingAim, pendingNades, pendingItems *ui.Signal[bool]
	pendingRules, pendingKnives                                      *ui.Signal[bool]
	pendingModeTarget                                                string
	pendingBot                                                       map[string]*ui.Signal[bool]
	capturing                                                        *ui.Signal[bool]
	errOpen                                                          *ui.Signal[bool]
	errRetry                                                         *ui.Signal[bool]
	rulesResetOpen                                                   *ui.Signal[bool]
	botSkinsConfirmOpen                                              *ui.Signal[bool]
	localSkinsEditorOpen                                             *ui.Signal[bool]
	errValue                                                         *ui.Signal[appError]
	missingOpen                                                      *ui.Signal[bool]
	startupCleanupDone                                               bool
	launchOptionsReapply                                             bool
	quitting                                                         bool
	tray                                                             *mygo.Tray
	showPending                                                      bool
	modeAsync                                                        bool
	processMu                                                        sync.RWMutex
	cs2RunningCached                                                 bool
	cs2StatusValid                                                   bool
	modeMu                                                           sync.Mutex
	modeDesired                                                      string
	modeWorkerRunning                                                bool
	modeCommit                                                       bool
	skipLaunchOptionsSync                                            bool
}

var (
	aimValues   = []string{"head", "mixed", "body"}
	nadesValues = []string{"max", "more", "normal", "less", "off"}
)

const noDifficultySelection = -1

func indexOf(list []string, value string) int {
	for i, v := range list {
		if v == value {
			return i
		}
	}
	return 0
}

func equalValue[T any](a, b T) bool {
	return reflect.DeepEqual(a, b)
}

var newComponentLifecycleService = core.NewComponentLifecycleService

func newApp(cfgPath string, cfg core.Config) *App {
	lang := cfg.Language
	if lang == "" {
		lang = "english"
	}
	components := newComponentLifecycleService()
	seedCatalog := components.SeedCatalog()
	editor := core.DefaultCustomRecipe()
	applied := core.DefaultCustomRecipe()
	hasApplied := false
	if recipe, ok, loadErr := core.LoadCustomRecipe(filepath.Dir(cfgPath)); loadErr != nil {
		log.Printf("custom difficulty recipe: %v", loadErr)
	} else if ok {
		editor = copyCustomRecipe(recipe)
		applied = copyCustomRecipe(recipe)
		hasApplied = true
	}
	rangeIdx := customRangeIndex(editor.Range)
	sliders := editor.Ranges[editor.Range]
	initialCustomSelected := cfg.Difficulty == core.CustomDifficultyLevel
	a := &App{
		cfgPath:                     cfgPath,
		cfg:                         cfg,
		applyTheme:                  mygo.Theme.SetSource,
		notice:                      ui.NewSignal(""),
		page:                        ui.NewSignal(pageDashboard),
		gameplayTab:                 ui.NewSignal(gameplayTabRules),
		knifeSearch:                 ui.NewSignal(""),
		csgo:                        ui.NewSignal(cfg.CSGOPath),
		dir:                         ui.NewSignalFunc(core.Directory{}, equalValue[core.Directory]),
		files:                       ui.NewSignalFunc(core.FilesReport{}, equalValue[core.FilesReport]),
		mode:                        ui.NewSignal(core.ModeInfo{}),
		diff:                        ui.NewSignalFunc(core.DifficultyInfo{}, equalValue[core.DifficultyInfo]),
		presets:                     ui.NewSignalFunc(core.PresetsState{}, equalValue[core.PresetsState]),
		items:                       ui.NewSignalFunc(core.BotItemsState{}, equalValue[core.BotItemsState]),
		rules:                       ui.NewSignalFunc(core.RulesState{}, equalValue[core.RulesState]),
		knives:                      ui.NewSignalFunc(core.DropKnivesState{}, equalValue[core.DropKnivesState]),
		inconsistent:                ui.NewSignalFunc([]string{}, equalValue[[]string]),
		language:                    ui.NewSignal(lang),
		langRev:                     ui.NewSignal(0),
		appearance:                  ui.NewSignal(indexOf(core.AppearanceValues, cfg.Appearance)),
		firstRun:                    ui.NewSignal(!cfg.FirstRunDone),
		updates:                     mygoUpdateService{},
		components:                  components,
		localSkins:                  ui.NewSignalFunc(core.LocalSkinsInspection{}, equalValue[core.LocalSkinsInspection]),
		localSkinsStore:             ui.NewSignalFunc(core.EmptySkinStore(), equalValue[core.SkinRecordStore]),
		localSkinsSelection:         ui.NewSignalFunc(core.SteamIDSelection{}, equalValue[core.SteamIDSelection]),
		localSkinsAccountChoice:     ui.NewSignal(""),
		localSkinsManualOpen:        ui.NewSignal(false),
		localSkinsManual:            ui.NewSignal(""),
		localSkinsDef:               ui.NewSignal(""),
		localSkinsPaint:             ui.NewSignal(""),
		localSkinsWear:              ui.NewSignal(""),
		localSkinsSeed:              ui.NewSignal(""),
		localSkinsNametag:           ui.NewSignal(""),
		localSkinsStatTrak:          ui.NewSignal(""),
		localSkinsTeam:              ui.NewSignal(0),
		localSkinsSlot:              ui.NewSignal(core.SkinSlotKnives),
		localSkinsPreset:            ui.NewSignal("custom"),
		localSkinsKey:               ui.NewSignal(""),
		localSkinsStyle:             ui.NewSignal(""),
		localSkinsTint:              ui.NewSignal(""),
		localSkinsCharges:           ui.NewSignal(""),
		localSkinsMusicID:           ui.NewSignal(""),
		localSkinsPetID:             ui.NewSignal(""),
		localSkinsUID:               ui.NewSignal(""),
		localSkinsUpgradeLevel:      ui.NewSignal(""),
		localSkinsSouvenir:          ui.NewSignal(""),
		localSkinsHash:              ui.NewSignal(""),
		localSkinsStickers:          ui.NewSignal(""),
		localSkinsKeychains:         ui.NewSignal(""),
		localSkinsLoadoutText:       ui.NewSignal(""),
		localSkinsAdvancedOpen:      ui.NewSignal(true),
		localSkinsCopyFeedback:      ui.NewSignal(""),
		localSkinsError:             ui.NewSignal(""),
		localSkinsInstallFailed:     ui.NewSignal(false),
		localSkinsSaved:             ui.NewSignal(false),
		localSkinsRestart:           ui.NewSignal(false),
		localSkinsFeature:           ui.NewSignal(cfg.LocalSkinsFeatureEnabled),
		hideOnLaunch:                ui.NewSignal(cfg.HideOnLaunch),
		localSkinsEnable:            ui.NewSignal(cfg.LocalSkinsBotLoad),
		localSkinsOverview:          ui.NewSignal(cfg.LocalSkinsFeatureEnabled && cfg.LocalSkinsBotLoad),
		localSkinsInstalling:        ui.NewSignal(false),
		modeTransitioning:           ui.NewSignal(false),
		localSkinsProgress:          ui.NewSignal(-1.0),
		localSkinsUninstalling:      ui.NewSignal(false),
		localSkinsLegacyOpen:        ui.NewSignal(false),
		localSkinsLegacyResult:      ui.NewSignal[*core.LocalSkinLegacyMigrationResult](nil),
		localSkinsLegacyError:       ui.NewSignal(""),
		localSkinsMigrating:         ui.NewSignal(false),
		localSkinsMigrationProgress: ui.NewSignal(-1.0),
		localSkinsLegacyLayoutOpen:  ui.NewSignal(false),
		updateInfo:                  ui.NewSignal[*panelUpdate](nil),
		updateOpen:                  ui.NewSignal(false),
		updating:                    ui.NewSignal(false),
		updateProgress:              ui.NewSignal(-1.0),
		upstreamTag:                 ui.NewSignal(""),
		upstreamHasUpdate:           ui.NewSignal(false),
		updateState:                 ui.NewSignal(updateCheckIdle),
		upstreamCatalog:             ui.NewSignalFunc(seedCatalog, equalValue[core.Catalog]),
		upstreamInstalled:           ui.NewSignalFunc(core.InstalledPatch{State: core.InstalledStateNotInstalled}, equalValue[core.InstalledPatch]),
		upstreamVerified:            ui.NewSignalFunc((*core.CatalogEntry)(nil), equalValue[*core.CatalogEntry]),
		upstreamPatchCheck:          ui.NewSignalFunc(core.UpstreamPatchInspection{}, equalValue[core.UpstreamPatchInspection]),
		patchOpen:                   ui.NewSignal(false),
		upstreamTarget:              ui.NewSignal[*core.CatalogEntry](nil),
		upstreamOpen:                ui.NewSignal(false),
		installingUpstream:          ui.NewSignal(false),
		upstreamProgress:            ui.NewSignal(-1.0),
		preInstallFileBackups:       ui.NewSignalFunc(core.PreInstallFileBackupListing{}, equalValue[core.PreInstallFileBackupListing]),
		upstreamUninstallCheck:      ui.NewSignalFunc(core.UpstreamPatchUninstallInspection{}, equalValue[core.UpstreamPatchUninstallInspection]),
		upstreamUninstallOpen:       ui.NewSignal(false),
		upstreamUninstallResult:     ui.NewSignal[*core.UpstreamPatchUninstallResult](nil),
		upstreamUninstallError:      ui.NewSignal(""),
		uninstallingUpstream:        ui.NewSignal(false),
		upstreamUninstallProgress:   ui.NewSignal(-1.0),
		upstreamAdoptionCheck:       ui.NewSignalFunc(core.LegacyAdoptionInspection{}, equalValue[core.LegacyAdoptionInspection]),
		upstreamAdoptionOpen:        ui.NewSignal(false),
		upstreamAdoptionResult:      ui.NewSignal[*core.LegacyUpstreamPatchAdoptionResult](nil),
		upstreamAdoptionError:       ui.NewSignal(""),
		adoptingUpstream:            ui.NewSignal(false),
		upstreamAdoptionBackup:      ui.NewSignal(false),
		upstreamAdoptionSnapshot:    ui.NewSignal(""),
		upstreamAdoptionProgress:    ui.NewSignal(-1.0),
		upstreamCatalogRev:          1,

		modeIdx:  ui.NewSignal(indexOf([]string{"online", "bots"}, cfg.Mode)),
		diffIdx:  ui.NewSignal(initialDiffIndex(cfg.Difficulty)),
		aimIdx:   ui.NewSignal(indexOf(aimValues, cfg.Aim)),
		nadesIdx: ui.NewSignal(indexOf(nadesValues, cfg.Nades)),

		customRangeIdx:    ui.NewSignal(rangeIdx),
		customTiming:      ui.NewSignal(float64(sliders.Timing)),
		customMotion:      ui.NewSignal(float64(sliders.Motion)),
		customPrecision:   ui.NewSignal(float64(sliders.Precision)),
		customGuardOpen:   ui.NewSignal(false),
		customRecipeRev:   ui.NewSignal(0),
		customPendingDiff: ui.NewSignal(noDifficultySelection),
		customEditor:      editor,
		customApplied:     applied,
		customHasApplied:  hasApplied,
		customSelected:    initialCustomSelected,
		customPreviewing:  false,

		skins:      ui.NewSignal(cfg.BotItems.Skins),
		profiles:   ui.NewSignal(cfg.BotItems.Profiles),
		agents:     ui.NewSignal(cfg.BotItems.Agents),
		music:      ui.NewSignal(cfg.BotItems.Music),
		weapons:    ui.NewSignal(cfg.BotItems.Weapons),
		knivesItem: ui.NewSignal(cfg.BotItems.Knives),
		gloves:     ui.NewSignal(cfg.BotItems.Gloves),
		stickers:   ui.NewSignal(cfg.BotItems.Stickers),
		charms:     ui.NewSignal(cfg.BotItems.Charms),

		ruleOvertime: ui.NewSignal(cfg.Rules.Overtime),
		ruleFriendly: ui.NewSignal(cfg.Rules.FriendlyFire),
		ruleBoosting: ui.NewSignal(cfg.Rules.Boosting),
		ruleBhop:     ui.NewSignal(cfg.Rules.Bhop),
		c4Text:       ui.NewSignal(strconv.Itoa(cfg.Rules.C4Timer)),
		molotovText:  ui.NewSignal(strconv.FormatFloat(cfg.Rules.MolotovMultiplier, 'f', -1, 64)),

		pendingMode:          ui.NewSignal(cfg.Pending.Mode),
		pendingModeTarget:    cfg.Pending.ModeTarget,
		pendingDiff:          ui.NewSignal(cfg.Pending.Difficulty),
		pendingAim:           ui.NewSignal(cfg.Pending.Aim),
		pendingNades:         ui.NewSignal(cfg.Pending.Nades),
		pendingItems:         ui.NewSignal(cfg.Pending.Items),
		pendingRules:         ui.NewSignal(cfg.Pending.Rules),
		pendingKnives:        ui.NewSignal(cfg.Pending.Knives),
		pendingBot:           map[string]*ui.Signal[bool]{},
		capturing:            ui.NewSignal(false),
		errOpen:              ui.NewSignal(false),
		errRetry:             ui.NewSignal(false),
		rulesResetOpen:       ui.NewSignal(false),
		botSkinsConfirmOpen:  ui.NewSignal(false),
		localSkinsEditorOpen: ui.NewSignal(false),
		errValue:             ui.NewSignal(appError{}),
		missingOpen:          ui.NewSignal(false),
	}
	for _, key := range core.BotItemKeys {
		a.pendingBot[key] = ui.NewSignal(cfg.Pending.BotItems[key])
	}
	a.refreshLocalSkins(true)
	return a
}

func (a *App) csgoPath() string {
	return a.csgo.Peek()
}

func (a *App) refreshCS2Status() {
	running := core.CS2Running()
	a.processMu.Lock()
	a.cs2RunningCached = running
	a.cs2StatusValid = true
	a.processMu.Unlock()
}

func (a *App) cs2Running() bool {
	a.processMu.RLock()
	if a.cs2StatusValid {
		running := a.cs2RunningCached
		a.processMu.RUnlock()
		return running
	}
	a.processMu.RUnlock()
	return core.CS2Running()
}

func (a *App) watchCS2Status() {
	for {
		a.refreshCS2Status()
		time.Sleep(500 * time.Millisecond)
	}
}

func (a *App) dirValid(path string) bool {
	return core.IsCSGO(path)
}

func (a *App) localSkinsCS2Running() bool {
	return a.localSkins.Get().CS2Running || a.mode.Get().CS2Running || a.cs2Running()
}

func (a *App) localSkinsDesiredLoad() bool {
	return a.localSkinsFeature.Get() && a.localSkinsEnable.Get() && a.currentMode() == "bots"
}

func (a *App) syncLocalSkinsSignals() {
	if a.localSkinsOverview != nil && a.localSkinsFeature != nil && a.localSkinsEnable != nil {
		a.localSkinsOverview.Set(a.localSkinsFeature.Peek() && a.localSkinsEnable.Peek())
	}
}

func (a *App) reconcileLocalSkinsInstall() {
	a.reconcileLocalSkinsState()
}

func (a *App) runDeferredLocalSkinsReconciliation() {
	a.runDeferredModeScopedReconciliation()
}

func (a *App) refresh(full bool) {
	csgo := a.csgoPath()
	hadSelection := csgo != ""
	var modeSynced bool
	if full {
		d := core.Detect(a.cfg.CustomPaths)
		a.dir.Set(d)
		if csgo == "" && d.Valid {
			csgo = a.adoptDetectedDirectory(d)
		}
		if csgo != "" && !core.IsCSGO(csgo) {
			a.invalidateDirectory()
			csgo = ""
		}
		if !a.startupCleanupDone {
			a.startupCleanupDone = true
			if csgo != "" {
				_, _ = core.CleanupBackups(csgo)
			}
		}
		modeSynced = a.syncActualMode(csgo)
		a.applyPendingModeTransition(csgo)
	} else {
		if csgo != "" && !core.IsCSGO(csgo) {
			a.invalidateDirectory()
			csgo = ""
		}
		d := core.Detect(a.cfg.CustomPaths)
		a.dir.Set(d)
		if !hadSelection && d.Valid {
			csgo = a.adoptDetectedDirectory(d)
		}
		modeSynced = a.syncActualMode(csgo)
		a.applyPendingModeTransition(csgo)
		a.reapplyLaunchOptions(csgo)
	}
	a.refreshUpstreamStatus(csgo, full)
	if csgo != "" {
		a.files.Set(core.ValidateFilesForPlatform(csgo, a.upstreamCatalog.Peek()))
	} else {
		a.files.Set(core.FilesReport{})
	}

	var reconcileErr error
	if full && csgo != "" && a.stateDir() != "" {
		reconcileErr = core.ReconcileCustomDifficulty(csgo, a.stateDir(), a.cfg.Difficulty)
		var customErr *core.CustomDifficultyError
		if errors.As(reconcileErr, &customErr) {
			if level := customOutcomeDifficulty(customErr.Outcome); level != "" {
				a.cfg.Difficulty = level
			}
		}
	}
	if reconcileErr != nil {
		a.customPreviewing = false
	}
	state := core.ReadPanelStateWithCustomRunning(csgo, a.cfg.Mode, a.stateDir(), a.cfg.Difficulty, a.cs2Running())
	mode := state.Mode
	diff := state.Difficulty
	presets := state.Presets
	items := state.BotItems
	skinsSynced := items.SkinsAvailable && items.Skins != a.skins.Peek()
	if !items.SkinsAvailable {
		items.Skins = a.skins.Peek()
	}
	rules := state.Rules
	knives := state.DropKnives
	if csgo != "" && knives.CfgPresent && !knives.Enabled {
		if err := core.SetDropKnivesEnabled(csgo, false); err != nil {
			log.Printf("reconcile disabled knife hotkey: %v", err)
		}
	}
	inconsistent := state.Inconsistent
	a.inconsistent.Set(inconsistent)

	a.mode.Set(mode)
	a.diff.Set(diff)
	a.presets.Set(presets)
	a.items.Set(items)
	a.rules.Set(rules)
	a.knives.Set(knives)
	a.refreshLocalSkins(full)
	if full {
		a.reconcileModeScopedStartup(csgo)
	} else {
		a.runDeferredModeScopedReconciliation()
	}

	modeSel := mode.Current
	if a.pendingMode.Peek() && (a.pendingModeTarget == "online" || a.pendingModeTarget == "bots") {
		modeSel = a.pendingModeTarget
	} else if modeSel != "online" && modeSel != "bots" {
		modeSel = a.cfg.Mode
	}
	diffSel := noDifficultySelection
	if a.customPreviewing && csgo != "" {
		diffSel = customDifficultyIndex
		a.customSelected = true
	} else {
		a.customPreviewing = false
		if diff.Current == core.CustomDifficultyLevel {
			diffSel = customDifficultyIndex
			a.customSelected = true
		} else {
			a.customSelected = false
			for i, level := range core.DifficultyLevels {
				if level == diff.Current {
					diffSel = i
					break
				}
			}
		}
	}
	a.modeIdx.Set(indexOf([]string{"online", "bots"}, modeSel))
	a.diffIdx.Set(diffSel)
	a.aimIdx.Set(indexOf(aimValues, presets.Aim))
	a.nadesIdx.Set(indexOf(nadesValues, presets.Nades))
	a.setItems(items)
	a.setRuleSignals(rules)
	if full && !a.capturing.Peek() {
		a.c4Text.Set(strconv.Itoa(rules.C4Timer))
		a.molotovText.Set(strconv.FormatFloat(rules.MolotovMultiplier, 'f', -1, 64))
	}
	pendingCleared := a.clearPending(mode, diff, presets, items, rules, knives)
	if modeSynced || skinsSynced || pendingCleared || reconcileErr != nil {
		a.saveConfig()
	}
	if reconcileErr != nil {
		a.fail(reconcileErr)
	}
	a.maybePromptUpstreamInstall()
}

func (a *App) setItems(items core.BotItemsState) {
	a.skins.Set(items.Skins)
	a.profiles.Set(items.Profiles)
	a.agents.Set(items.Agents)
	a.music.Set(items.Music)
	a.weapons.Set(items.Weapons)
	a.knivesItem.Set(items.Knives)
	a.gloves.Set(items.Gloves)
	a.stickers.Set(items.Stickers)
	a.charms.Set(items.Charms)
}

func (a *App) setRuleSignals(rules core.RulesState) {
	a.ruleOvertime.Set(rules.Overtime)
	a.ruleFriendly.Set(rules.FriendlyFire)
	a.ruleBoosting.Set(rules.Boosting)
	a.ruleBhop.Set(rules.Bhop)
}

func (a *App) hideOnClose() bool {
	return !a.quitting && a.tray != nil && a.currentMode() != "online"
}

func (a *App) currentMode() string {
	mode := a.mode.Peek().Current
	if mode == "" {
		mode = a.cfg.Mode
	}
	return mode
}

func (a *App) syncActualMode(csgo string) bool {
	if csgo == "" {
		return false
	}
	actual := core.ReadModeWithRunning(csgo, "", a.cs2Running())
	if actual.Current != "online" && actual.Current != "bots" {
		return false
	}
	changed := a.cfg.Mode != actual.Current
	if changed {
		a.cfg.SetMode(actual.Current)
	}
	if actual.Current == "online" && !a.skipLaunchOptionsSync && (!a.modeTransitioning.Peek() || a.modeCommit) {
		if _, err := a.syncLaunchOptions(csgo); err != nil {
			log.Printf("startup launch options cleanup: %v", err)
		}
	}
	return changed
}

func (a *App) resetPendingMode() bool {
	changed := a.pendingMode.Peek() || a.pendingModeTarget != ""
	a.pendingMode.Set(false)
	a.pendingModeTarget = ""
	return changed
}

func (a *App) clearPending(mode core.ModeInfo, diff core.DifficultyInfo, presets core.PresetsState, items core.BotItemsState, rules core.RulesState, knives core.DropKnivesState) bool {
	changed := false
	clear := func(sig *ui.Signal[bool], running bool) {
		if !running && sig.Peek() {
			sig.Set(false)
			changed = true
		}
	}
	if !mode.CS2Running && a.resetPendingMode() {
		changed = true
	}
	clear(a.pendingDiff, diff.CS2Running)
	clear(a.pendingAim, presets.CS2Running)
	clear(a.pendingNades, presets.CS2Running)
	clear(a.pendingItems, items.CS2Running)
	for _, sig := range a.pendingBot {
		clear(sig, items.CS2Running)
	}
	clear(a.pendingRules, rules.CS2Running)
	clear(a.pendingKnives, knives.CS2Running)
	return changed
}

func (a *App) saveConfig() {
	cfg := a.cfg
	cfg.CSGOPath = a.csgo.Peek()
	cfg.Language = a.language.Peek()
	cfg.Appearance = a.appearanceCode()
	cfg.CustomPaths = a.cfg.CustomPaths
	diff := a.diff.Peek()
	if diff.Current != "" {
		cfg.Difficulty = diff.Current
	}
	presets := a.presets.Peek()
	if presets.CfgPresent {
		cfg.Aim = presets.Aim
		cfg.Nades = presets.Nades
	}
	items := a.items.Peek()
	if items.CfgPresent {
		cfg.BotItems = core.BotItems{
			Skins: a.skins.Peek(), Profiles: a.profiles.Peek(), Agents: a.agents.Peek(), Music: a.music.Peek(),
			Weapons: a.weapons.Peek(), Knives: a.knivesItem.Peek(), Gloves: a.gloves.Peek(),
			Stickers: a.stickers.Peek(), Charms: a.charms.Peek(),
		}
	}
	rules := a.rules.Peek()
	if rules.CfgPresent {
		cfg.Rules = core.Rules{
			Overtime: a.ruleOvertime.Peek(), FriendlyFire: a.ruleFriendly.Peek(),
			Boosting: a.ruleBoosting.Peek(), Bhop: a.ruleBhop.Peek(),
			C4Timer: rules.C4Timer, MolotovMultiplier: rules.MolotovMultiplier,
		}
	}
	knives := a.knives.Peek()
	if knives.CfgPresent {
		cfg.DropKnifeBind = knives.BindKey
		cfg.DropKnifeSubclasses = core.StringList(append([]string{}, knives.Selected...))
		cfg.DropKnivesEnabled = knives.Enabled
	}
	if !a.pendingMode.Peek() {
		a.resetPendingMode()
	}
	pending := core.PendingState{
		Mode: a.pendingMode.Peek(), ModeTarget: a.pendingModeTarget, Difficulty: a.pendingDiff.Peek(),
		Aim: a.pendingAim.Peek(), Nades: a.pendingNades.Peek(),
		Items: a.pendingItems.Peek(), Rules: a.pendingRules.Peek(),
		Knives: a.pendingKnives.Peek(),
	}
	for key, sig := range a.pendingBot {
		if sig.Peek() {
			if pending.BotItems == nil {
				pending.BotItems = map[string]bool{}
			}
			pending.BotItems[key] = true
		}
	}
	cfg.LocalSkinsFeatureEnabled = a.localSkinsFeature.Peek()
	cfg.HideOnLaunch = a.hideOnLaunch.Peek()
	cfg.LocalSkinsBotLoad = a.localSkinsEnable.Peek()
	cfg.Pending = pending
	a.cfg = cfg
	if err := core.SaveConfig(a.cfgPath, cfg); err != nil {
		a.fail(fmt.Errorf("save config: %w", err))
	}
}

func (a *App) appearanceCode() string {
	return core.AppearanceValues[a.appearance.Peek()]
}

func (a *App) applyAppearance() {
	a.applyTheme(mygo.ThemeSource(a.appearanceCode()))
}

func (a *App) setAppearance() {
	a.saveConfig()
	a.applyAppearance()
}

func (a *App) adoptDetectedDirectory(d core.Directory) string {
	csgo := d.Selected
	a.csgo.Set(csgo)
	a.saveDirectoryConfig()
	if a.notice.Peek() == a.T("notice.invalidDir") {
		a.notice.Set("")
	}
	return csgo
}

func (a *App) invalidateDirectory() {
	a.notice.Set(a.T("notice.invalidDir"))
	a.csgo.Set("")
	a.saveDirectoryConfig()
}

func (a *App) saveDirectoryConfig() {
	a.cfg.CSGOPath = a.csgo.Peek()
	if err := core.SaveConfig(a.cfgPath, a.cfg); err != nil {
		a.fail(fmt.Errorf("save config: %w", err))
	}
}

func (a *App) fail(err error) {
	if err == nil {
		return
	}
	a.errRetry.Set(false)
	a.errValue.Set(classifyError(err))
	a.errOpen.Set(true)
}

func (a *App) clearError() {
	a.errOpen.Set(false)
	a.errRetry.Set(false)
}

func (a *App) errorMessage() string {
	e := a.errValue.Get()
	switch e.Code {
	case "E1014", "E1048", "E1070", "E1075", "E1086", "E1087", "E1088", "E1089", "E1090", "E1091":
		return a.errTextMsg(e.Detail)
	}
	if e.CustomOutcome != "" {
		msg := a.T("errcat."+e.Category) + " " + a.T("custom.outcome."+e.CustomOutcome)
		if e.CustomContext == "update" {
			msg += " " + a.T("custom.context.update")
		}
		return msg
	}
	if knownErrorCategories[e.Category] {
		return a.T("errcat." + e.Category)
	}
	return e.Detail
}

func (a *App) copyErrorCode() {
	e := a.errValue.Get()
	a.copyText(e.Code + " — " + e.Detail)
}

func (a *App) errText(err error) string {
	if err == nil {
		return ""
	}
	return a.errTextMsg(err.Error())
}

func (a *App) errTextMsg(msg string) string {
	switch msg {
	case "CS2 directory not set":
		return a.T("err.dirNotSet")
	case "bot config files not found":
		return a.T("err.cfgMissing")
	case "game mode unknown":
		return a.T("err.modeUnknown")
	case "difficulty copy verification failed":
		return a.T("err.diffVerify")
	case "steam executable not found":
		return a.T("err.steamNotFound")
	case "steam root not found":
		return a.T("err.steamRootNotFound")
	case "backup/Online/gameinfo.gi still has bot search paths":
		return a.T("err.onlineHasBots")
	case "backup/WithBots/gameinfo.gi has no bot search paths":
		return a.T("err.botsNoPaths")
	case "gameinfo.gi did not switch to bots":
		return a.T("err.modeSwitchBots")
	case "gameinfo.gi did not switch to online":
		return a.T("err.modeSwitchOnline")
	case "c4 timer must be between 10 and 999":
		return a.T("err.c4Range")
	case "molotov multiplier must be 0 or more":
		return a.T("err.molotovRange")
	case "close Counter-Strike 2 before uninstalling the upstream patch":
		return a.T("upstream.uninstallCs2Running")
	case "close Counter-Strike 2 before installing the local skin plugin":
		return a.T("skins.errorCs2Running")
	case "local skin plugin payload checksum mismatch":
		return a.T("skins.errorChecksum")
	case "another component operation is already running":
		return a.T("skins.errorLocked")
	case "close Counter-Strike 2 before uninstalling the local skin plugin":
		return a.T("skins.uninstallCs2Running")
	case "close Counter-Strike 2 before changing local skin plugin links":
		return a.T("skins.linkCs2Running")
	case "local skin plugin link path is occupied":
		return a.T("skins.linkConflict")
	case "local skin plugin link failed":
		return a.T("skins.linkFailed")
	case "local skin plugin uses legacy addons layout":
		return a.T("skins.legacyLayoutBody")
	case "local skin plugin is not installed":
		return a.T("skins.errorInstallFailed")
	case "install the upstream patch before switching to Bot mode":
		return a.T("mode.requiresUpstreamPatch")
	case "switch to Online mode before uninstalling the upstream patch":
		return a.T("upstream.uninstallRequiresOnline") + " " + a.T("upstream.uninstallManualSwitch")
	}
	value := func(prefix string) (string, bool) {
		if !strings.HasPrefix(msg, prefix) {
			return "", false
		}
		return strings.Trim(strings.TrimSpace(strings.TrimPrefix(msg, prefix)), `"`), true
	}
	if v, ok := value("unknown mode "); ok {
		return a.Tf("err.unknownMode", map[string]string{"value": v})
	}
	if v, ok := value("unknown difficulty level "); ok {
		return a.Tf("err.unknownDifficulty", map[string]string{"value": v})
	}
	if v, ok := value("unknown aim preset "); ok {
		return a.Tf("err.unknownAim", map[string]string{"value": v})
	}
	if v, ok := value("unknown nades preset "); ok {
		return a.Tf("err.unknownNades", map[string]string{"value": v})
	}
	if v, ok := value("unknown bot item "); ok {
		return a.Tf("err.unknownBotItem", map[string]string{"value": v})
	}
	if v, ok := value("unknown boolean rule "); ok {
		return a.Tf("err.unknownRule", map[string]string{"value": v})
	}
	if v, ok := value("unknown knife subclass "); ok {
		return a.Tf("err.unknownKnife", map[string]string{"value": v})
	}
	if v, ok := value("invalid bind key "); ok {
		return a.Tf("err.invalidBind", map[string]string{"value": v})
	}
	if v, ok := value("mode source missing: "); ok {
		return a.Tf("err.modeSourceMissing", map[string]string{"err": v})
	}
	if v, ok := value("difficulty source missing: "); ok {
		return a.Tf("err.difficultyMissing", map[string]string{"err": v})
	}
	if v, ok := value("launch steam: "); ok {
		return a.Tf("err.launchSteam", map[string]string{"err": v})
	}
	if v, ok := value(core.LaunchOptionsErrorPrefix); ok {
		return a.Tf("err.updateLaunchOptions", map[string]string{"err": v})
	}
	if v, ok := value("component is required by another installed component: "); ok {
		return a.Tf("upstream.uninstallBlockedDependents", map[string]string{"components": v})
	}
	if v, ok := value("upstream patch uninstall incomplete: "); ok {
		return a.Tf("upstream.uninstallIncomplete", map[string]string{"paths": v})
	}
	if v, ok := value("local skin plugin uninstall incomplete: "); ok {
		return a.Tf("skins.uninstallIncomplete", map[string]string{"paths": v})
	}
	if _, ok := value("local skin plugin is blocked"); ok {
		return a.T("skins.errorBlocked")
	}
	return msg
}

func (a *App) toast(msg string) {
	if a.win == nil {
		ui.Current().Toast(msg)
		return
	}
	a.win.Update(func() { ui.Current().Toast(msg) })
}

func (a *App) desiredInsecure() bool {
	return a.cfg.DesiredInsecure()
}

func (a *App) syncLaunchOptions(csgo string) (int, error) {
	n, err := core.ReconcileLaunchOptions(csgo, a.desiredInsecure())
	if err == nil && n > 0 && core.SteamRunning() {
		a.launchOptionsReapply = true
		a.notice.Set(a.T("notice.steamRunningLaunchOptions"))
	}
	return n, err
}

func (a *App) reportLaunchOptionsFailure(err error) {
	a.fail(fmt.Errorf("%s%w", core.LaunchOptionsErrorPrefix, err))
	text := a.Tf("notice.launchOptionsFailed", map[string]string{"err": a.errText(err)})
	a.notice.Set(text)
}

func (a *App) reapplyLaunchOptions(csgo string) {
	if !a.launchOptionsReapply || csgo == "" || core.SteamRunning() || (a.modeTransitioning.Peek() && !a.modeCommit) {
		return
	}
	a.launchOptionsReapply = false
	if _, err := core.ReconcileLaunchOptions(csgo, a.desiredInsecure()); err != nil {
		a.reportLaunchOptionsFailure(err)
		return
	}
	if a.notice.Peek() == a.T("notice.steamRunningLaunchOptions") {
		a.notice.Set("")
	}
}

func (a *App) applyMode(i int) {
	csgo := a.csgoPath()
	if csgo == "" {
		return
	}
	mode := []string{"online", "bots"}[i]
	from := a.currentMode()
	if core.CS2Running() {
		if mode == from {
			if a.resetPendingMode() {
				a.modeIdx.Set(i)
				a.saveConfig()
			}
			return
		}
		a.pendingMode.Set(true)
		a.pendingModeTarget = mode
		a.modeIdx.Set(i)
		a.saveConfig()
		return
	}
	a.resetPendingMode()
	if !a.modeAsync {
		a.runModeTransition(from, mode, csgo)
		return
	}
	a.modeIdx.Set(i)
	a.requestModeTransition(mode)
}

func (a *App) runModeTransition(from, to, csgo string) {
	if to == "online" && from != "online" {
		a.transitionToOnline(csgo)
		return
	}
	if to == "bots" && from != "bots" {
		a.transitionToBot(csgo)
		return
	}
	if err := a.applyModeSwitch(csgo, indexOf([]string{"online", "bots"}, to), to); err != nil {
		a.modeTransitionFailed(core.LocalSkinPluginUninstallResult{}, err)
	}
}

var setGameMode = core.SetMode
var syncAppLaunchOptions = func(a *App, csgo string) (int, error) {
	return a.syncLaunchOptions(csgo)
}

func (a *App) applyModeSwitch(csgo string, i int, mode string) error {
	prevMode := a.cfg.Mode
	prevIdx := a.modeIdx.Get()
	refreshWithoutLaunchReapply := func() {
		wasReapply := a.launchOptionsReapply
		a.launchOptionsReapply = false
		a.refresh(false)
		a.launchOptionsReapply = wasReapply
	}
	launchOptionsReadErr := func(err error) error {
		log.Printf("launch options snapshot: %v", err)
		refreshWithoutLaunchReapply()
		return fmt.Errorf("%ssteam launch options could not be read", core.LaunchOptionsErrorPrefix)
	}
	if err := core.PreflightLaunchOptions(csgo); err != nil {
		log.Printf("launch options preflight: %v", err)
		refreshWithoutLaunchReapply()
		return fmt.Errorf("%s%w", core.LaunchOptionsErrorPrefix, err)
	}
	launchSnapshot, err := core.SnapshotLaunchOptions(csgo)
	if err != nil {
		return launchOptionsReadErr(err)
	}
	gameinfoPath := filepath.Join(csgo, "gameinfo.gi")
	originalGameinfo, gameinfoErr := os.ReadFile(gameinfoPath)
	gameinfoExisted := gameinfoErr == nil
	if gameinfoErr != nil && !os.IsNotExist(gameinfoErr) {
		refreshWithoutLaunchReapply()
		return gameinfoErr
	}
	gameinfoMode := os.FileMode(0o644)
	if gameinfoExisted {
		if info, err := os.Stat(gameinfoPath); err == nil {
			gameinfoMode = info.Mode().Perm()
		}
	}
	rollback := func(launchRestoreErr error) error {
		var restoreErrs []error
		if launchRestoreErr != nil {
			restoreErrs = append(restoreErrs, launchRestoreErr)
		}
		if gameinfoExisted {
			if err := core.WriteFileAtomic(gameinfoPath, originalGameinfo, gameinfoMode); err != nil {
				restoreErrs = append(restoreErrs, err)
			}
		} else if _, err := os.Stat(gameinfoPath); err == nil {
			if err := os.Remove(gameinfoPath); err != nil {
				restoreErrs = append(restoreErrs, err)
			}
		} else if !os.IsNotExist(err) {
			restoreErrs = append(restoreErrs, err)
		}
		a.modeIdx.Set(prevIdx)
		a.cfg.SetMode(prevMode)
		refreshWithoutLaunchReapply()
		if len(restoreErrs) > 0 {
			log.Printf("restore previous mode files: %v", errors.Join(restoreErrs...))
			return errors.New("restore previous mode files failed")
		}
		return nil
	}
	if err := setGameMode(csgo, mode); err != nil {
		if rollbackErr := rollback(nil); rollbackErr != nil {
			return fmt.Errorf("%w; %v", err, rollbackErr)
		}
		return err
	}
	a.modeIdx.Set(i)
	a.cfg.SetMode(mode)
	if _, err := syncAppLaunchOptions(a, csgo); err != nil {
		launchErr := fmt.Errorf("%s%w", core.LaunchOptionsErrorPrefix, err)
		if rollbackErr := rollback(core.RestoreLaunchOptions(launchSnapshot)); rollbackErr != nil {
			launchErr = fmt.Errorf("%w; %v", launchErr, rollbackErr)
		}
		return launchErr
	}
	if core.CS2Running() {
		a.pendingMode.Set(true)
	} else {
		if !a.suppressModeToast {
			a.toast(a.T("toast.modeChanged"))
		}
	}
	if a.launchOptionsReapply && core.SteamRunning() {
		a.notice.Set(a.T("notice.steamRunningLaunchOptions"))
	}
	a.refresh(false)
	a.saveConfig()
	return nil
}
func (a *App) applyDifficulty(i int) {
	if i < 0 || i >= len(core.DifficultyLevels) {
		return
	}
	csgo := a.csgoPath()
	if csgo == "" {
		return
	}
	level := core.DifficultyLevels[i]
	if err := core.SetDifficulty(csgo, level); err != nil {
		a.fail(err)
		a.refresh(false)
		return
	}
	if core.CS2Running() {
		a.pendingDiff.Set(true)
	} else {
		a.toast(a.T("toast.difficultyChanged"))
	}
	a.refresh(false)
	a.saveConfig()
}

func (a *App) applyAim(i int) {
	csgo := a.csgoPath()
	if csgo == "" {
		return
	}
	if err := core.SetAim(csgo, aimValues[i]); err != nil {
		a.fail(err)
		a.refresh(false)
		return
	}
	if core.CS2Running() {
		a.pendingAim.Set(true)
	} else {
		a.toast(a.T("toast.aimChanged"))
	}
	a.refresh(false)
	a.saveConfig()
}

func (a *App) applyNades(i int) {
	csgo := a.csgoPath()
	if csgo == "" {
		return
	}
	if err := core.SetNades(csgo, nadesValues[i]); err != nil {
		a.fail(err)
		a.refresh(false)
		return
	}
	if core.CS2Running() {
		a.pendingNades.Set(true)
	} else {
		a.toast(a.T("toast.nadesChanged"))
	}
	a.refresh(false)
	a.saveConfig()
}

func (a *App) applyBotItem(key string, on bool) {
	csgo := a.csgoPath()
	if csgo == "" {
		return
	}
	if err := core.SetBotItem(csgo, key, on); err != nil {
		a.fail(err)
		if key == "skins" {
			a.skins.Set(a.items.Get().Skins)
		}
		a.refresh(false)
		return
	}
	if core.CS2Running() {
		a.pendingItems.Set(true)
		if sig := a.pendingBot[key]; sig != nil {
			sig.Set(true)
		}
	} else {
		a.toast(a.T("toast.botItemsChanged"))
	}
	a.refresh(false)
	a.saveConfig()
}

func (a *App) applyRule(key string, on bool) {
	csgo := a.csgoPath()
	if csgo == "" {
		return
	}
	if err := core.SetRule(csgo, key, on); err != nil {
		a.fail(err)
		a.refresh(false)
		return
	}
	if core.CS2Running() {
		a.pendingRules.Set(true)
	} else {
		a.toast(a.T("toast.rulesChanged"))
	}
	a.refresh(false)
	a.saveConfig()
}

func (a *App) applyC4() {
	csgo := a.csgoPath()
	if csgo == "" {
		return
	}
	saved := core.ReadRules(csgo)
	restore := func() {
		a.c4Text.Set(strconv.Itoa(saved.C4Timer))
	}
	n, err := strconv.Atoi(strings.TrimSpace(a.c4Text.Peek()))
	if err != nil || n < 10 || n > 999 {
		a.notice.Set(a.T("notice.c4Invalid"))
		restore()
		return
	}
	if n == saved.C4Timer {
		return
	}
	if err := core.SetC4Timer(csgo, n); err != nil {
		if errors.Is(err, core.ErrInvalidC4Timer) {
			a.notice.Set(a.T("notice.c4Invalid"))
			restore()
			return
		}
		a.fail(err)
		return
	}
	if msg := a.notice.Peek(); msg == a.T("notice.c4Invalid") || msg == a.T("notice.molotovInvalid") {
		a.notice.Set("")
	}
	if core.CS2Running() {
		a.pendingRules.Set(true)
	} else {
		a.toast(a.T("toast.rulesChanged"))
	}
	a.refresh(false)
	a.saveConfig()
}

func (a *App) applyMolotov() {
	csgo := a.csgoPath()
	if csgo == "" {
		return
	}
	saved := core.ReadRules(csgo)
	restore := func() {
		a.molotovText.Set(strconv.FormatFloat(saved.MolotovMultiplier, 'f', -1, 64))
	}
	v, err := strconv.ParseFloat(strings.TrimSpace(a.molotovText.Peek()), 64)
	if err != nil || v < 0 || math.IsNaN(v) || math.IsInf(v, 0) {
		a.notice.Set(a.T("notice.molotovInvalid"))
		restore()
		return
	}
	if v == saved.MolotovMultiplier {
		return
	}
	if err := core.SetMolotovMultiplier(csgo, v); err != nil {
		if errors.Is(err, core.ErrInvalidMolotovMultiplier) {
			a.notice.Set(a.T("notice.molotovInvalid"))
			restore()
			return
		}
		a.fail(err)
		return
	}
	if msg := a.notice.Peek(); msg == a.T("notice.c4Invalid") || msg == a.T("notice.molotovInvalid") {
		a.notice.Set("")
	}
	if core.CS2Running() {
		a.pendingRules.Set(true)
	} else {
		a.toast(a.T("toast.rulesChanged"))
	}
	a.refresh(false)
	a.saveConfig()
}

func (a *App) applyDropKnives(key string, ids []string, enabled bool) bool {
	csgo := a.csgoPath()
	if csgo == "" {
		return false
	}
	if err := core.SetDropKnives(csgo, key, ids, enabled); err != nil {
		a.fail(err)
		a.refresh(false)
		return false
	}
	if core.CS2Running() {
		a.pendingKnives.Set(true)
	} else {
		a.toast(a.T("toast.dropKnivesChanged"))
	}
	a.refresh(false)
	a.saveConfig()
	return true
}

func (a *App) applyDropKnivesEnabled(on bool) {
	csgo := a.csgoPath()
	if csgo == "" {
		return
	}
	if err := core.SetDropKnivesEnabled(csgo, on); err != nil {
		a.fail(err)
		a.refresh(false)
		return
	}
	if core.CS2Running() {
		a.pendingKnives.Set(true)
	} else {
		a.toast(a.T("toast.dropKnivesChanged"))
	}
	a.refresh(false)
	a.saveConfig()
}

func (a *App) launch() {
	if a.modeTransitioning.Peek() {
		return
	}
	csgo := a.csgoPath()
	if csgo == "" {
		a.notice.Set(a.T("notice.chooseDirFirst"))
		return
	}
	steamRunning := core.SteamRunning()
	res, err := core.LaunchCS2(csgo, a.desiredInsecure())
	if err != nil {
		a.fail(err)
		return
	}
	if res.Updated > 0 && steamRunning {
		a.launchOptionsReapply = true
		a.notice.Set(a.T("notice.steamRunningLaunchOptions"))
	}
	if res.Insecure {
		a.toast(a.T("toast.launchingBot"))
	} else {
		a.toast(a.T("toast.launching"))
	}
	a.hideAfterLaunch()
}

var hidePanelWindow = func(w *mygo.Window) { w.Hide() }

func (a *App) hideAfterLaunch() {
	if a.hideOnLaunch == nil || !a.hideOnLaunch.Peek() || a.tray == nil || a.win == nil {
		return
	}
	hidePanelWindow(a.win)
}

func (a *App) chooseDirectory() {
	if a.win == nil {
		return
	}
	title := a.T("dir.chooseTitle")
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:    a.win,
			Title:     title,
			Directory: true,
		})
		if err != nil {
			a.win.Update(func() { a.notice.Set(err.Error()) })
			return
		}
		if len(paths) == 0 {
			return
		}
		a.win.Update(func() { a.setDirectory(paths[0]) })
	}()
}

func (a *App) setDirectory(path string) {
	normalized := core.NormalizeCSGO(path)
	if !core.IsCSGO(normalized) {
		a.notice.Set(a.T("notice.invalidFolder"))
		return
	}
	found := false
	for _, p := range a.cfg.CustomPaths {
		if core.SamePath(p, normalized) {
			normalized = p
			found = true
			break
		}
	}
	if !found {
		a.cfg.CustomPaths = append(a.cfg.CustomPaths, normalized)
	}
	a.csgo.Set(normalized)
	a.notice.Set("")
	a.refresh(true)
	a.saveDirectoryConfig()
	a.toast(a.T("toast.folderSet"))
}

func (a *App) openDirectory() {
	csgo := a.csgoPath()
	if csgo == "" || !a.dirValid(csgo) {
		return
	}
	if err := mygo.Shell.OpenPath(csgo); err != nil {
		a.fail(err)
	}
}

func (a *App) openPreInstallFileBackupDirectory() {
	dir := a.preInstallFileBackups.Peek().Dir
	if dir == "" {
		return
	}
	if err := mygo.Shell.OpenPath(dir); err != nil {
		a.fail(err)
	}
}

func (a *App) refreshPreInstallFileBackups() {
	if a.components == nil {
		return
	}
	listing, err := a.components.PreInstallFileBackups()
	if err != nil {
		log.Printf("pre-install file backups: %v", err)
		return
	}
	a.preInstallFileBackups.Set(listing)
}

func (a *App) poll() {
	if a.win != nil && (!a.win.IsVisible() || a.win.IsMinimized()) {
		if a.modeTransitioning.Peek() {
			return
		}
		a.applyPendingModeTransition(a.csgoPath())
		a.runDeferredLocalSkinsReconciliation()
		a.reapplyLaunchOptions(a.csgoPath())
		return
	}
	if a.modeTransitioning.Peek() {
		return
	}
	a.refresh(false)
}

func (a *App) startPolling() {
	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for range ticker.C {
			if a.win == nil {
				continue
			}
			a.win.Update(a.poll)
		}
	}()
}

func main() {
	mygo.App.SetName(appName)
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
	userData, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		log.Fatal(err)
	}
	cfgPath := filepath.Join(userData, "config.json")
	oldDir, _ := os.UserConfigDir()
	oldPath := filepath.Join(oldDir, "com.cs2botimprover.panel", "config.json")
	_ = core.MigrateConfig(oldPath, cfgPath)
	cfg, err := core.LoadConfig(cfgPath)
	if err != nil {
		log.Printf("config: %v", err)
	}
	a := newApp(cfgPath, cfg)
	a.applyAppearance()
	a.refreshCS2Status()
	go a.watchCS2Status()
	mygo.App.OnSecondInstance(func([]string, string) { a.showWindow() })
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) { a.quitting = true })
	a.refresh(true)

	mygo.App.WhenReady(func() {
		a.win = mygo.NewWindow(mygo.WindowOptions{
			Title:          appName,
			Width:          980,
			Height:         700,
			MinWidth:       780,
			MinHeight:      560,
			TitleBarStyle:  mygo.TitleBarHidden,
			TitleBarHeight: 52,
			StateKey:       "main",
			Content:        ui.View(a.view),
		})
		a.setupTray()
		a.win.OnClose(func(e *mygo.CloseEvent) {
			if !a.hideOnClose() {
				return
			}
			e.PreventDefault()
			a.win.Hide()
		})
		a.modeAsync = true
		a.win.OnShow(func() { a.refresh(false) })
		a.win.OnRestore(func() { a.refresh(false) })
		if a.showPending {
			a.showPending = false
			a.showWindow()
		}
		a.startPolling()
		a.startUpdateCheck()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func (a *App) setLanguage(code string) {
	a.language.Set(code)
	a.firstRun.Set(false)
	a.cfg.Language = code
	a.cfg.FirstRunDone = true
	a.saveConfig()
	a.langRev.Update(func(i int) int { return i + 1 })
	if a.tray != nil {
		a.tray.SetMenu(a.trayMenu())
	}
	a.maybePromptLegacyLocalSkinsLayout()
	a.maybePromptUpstreamInstall()
}
