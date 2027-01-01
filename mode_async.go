package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

type modeTransitionSnapshot struct {
	csgo          string
	from          string
	components    core.ComponentLifecycleService
	catalog       core.Catalog
	suppressToast bool
}

type modeFilesResult struct {
	cancelled            bool
	err                  error
	launchOptionsUpdated int
	steamRunning         bool
	cs2Running           bool
}

var modeSyncLaunchOptions = core.SyncLaunchOptions

func (a *App) requestModeTransition(target string) {
	a.modeMu.Lock()
	a.modeDesired = target
	if a.modeWorkerRunning {
		a.modeMu.Unlock()
		return
	}
	a.modeWorkerRunning = true
	a.modeMu.Unlock()
	a.modeTransitioning.Set(true)
	go a.modeTransitionLoop()
}

func (a *App) modeRequestChanged(target string) bool {
	a.modeMu.Lock()
	defer a.modeMu.Unlock()
	return a.modeDesired != target
}

func (a *App) clearModeTargetIf(target string) bool {
	a.modeMu.Lock()
	defer a.modeMu.Unlock()
	if a.modeDesired != target {
		return false
	}
	a.modeDesired = ""
	return true
}

func (a *App) modeTransitionLoop() {
	for {
		a.modeMu.Lock()
		target := a.modeDesired
		if target == "" {
			a.modeWorkerRunning = false
			a.modeMu.Unlock()
			a.finishModeTransition()
			return
		}
		a.modeMu.Unlock()
		if target != "online" && target != "bots" {
			a.clearModeTargetIf(target)
			continue
		}
		var snap modeTransitionSnapshot
		a.uiSync(func() { snap = a.captureModeTransitionSnapshot(target) })
		if snap.csgo == "" {
			a.clearModeTargetIf(target)
			continue
		}
		if core.CS2Running() {
			a.uiSync(func() { a.applyDeferredModeTarget(target) })
			a.clearModeTargetIf(target)
			continue
		}
		var preconditionErr error
		if target == "bots" && snap.from != "bots" {
			if snap.components == nil {
				preconditionErr = core.ErrBotsModeRequiresUpstreamPatch
			} else if inspection := snap.components.InspectUpstreamPatch(snap.csgo, snap.catalog); inspection.Installed.State != core.InstalledStateInstalled {
				preconditionErr = core.ErrBotsModeRequiresUpstreamPatch
			}
		}
		if preconditionErr != nil {
			if a.modeRequestChanged(target) {
				continue
			}
			a.uiSync(func() { a.modeTransitionFailed(core.LocalSkinPluginUninstallResult{}, preconditionErr) })
			a.clearModeTargetIf(target)
			continue
		}
		if a.modeRequestChanged(target) {
			continue
		}
		if core.CS2Running() {
			a.uiSync(func() { a.applyDeferredModeTarget(target) })
			a.clearModeTargetIf(target)
			continue
		}
		res := runModeFilesSwitch(snap.csgo, target, target == "bots", func() bool {
			return !a.modeRequestChanged(target)
		}, modeSyncLaunchOptions)
		if res.cancelled {
			continue
		}
		if res.err != nil {
			if a.modeRequestChanged(target) {
				continue
			}
			a.uiSync(func() { a.applyModeTransitionFailure(res.err) })
			a.clearModeTargetIf(target)
			continue
		}
		a.uiSync(func() { a.commitModeTransition(snap, target, res) })
		if !a.clearModeTargetIf(target) {
			a.uiSync(func() {
				a.modeMu.Lock()
				desired := a.modeDesired
				a.modeMu.Unlock()
				if desired == "online" || desired == "bots" {
					a.modeIdx.Set(indexOf([]string{"online", "bots"}, desired))
				}
			})
		}
	}
}

func (a *App) captureModeTransitionSnapshot(target string) modeTransitionSnapshot {
	return modeTransitionSnapshot{
		csgo:          a.csgoPath(),
		from:          a.currentMode(),
		components:    a.components,
		catalog:       a.upstreamCatalog.Peek(),
		suppressToast: a.suppressModeToast,
	}
}

func (a *App) applyDeferredModeTarget(target string) {
	idx := indexOf([]string{"online", "bots"}, target)
	from := a.currentMode()
	if target == from {
		changed := a.resetPendingMode()
		a.modeIdx.Set(idx)
		if changed {
			a.saveConfig()
		}
		return
	}
	a.pendingMode.Set(true)
	a.pendingModeTarget = target
	a.modeIdx.Set(idx)
	a.saveConfig()
}

func (a *App) applyModeTransitionFailure(err error) {
	wasReapply := a.launchOptionsReapply
	a.launchOptionsReapply = false
	a.refresh(false)
	a.launchOptionsReapply = wasReapply
	a.modeTransitionFailed(core.LocalSkinPluginUninstallResult{}, err)
}

func (a *App) commitModeTransition(snap modeTransitionSnapshot, target string, res modeFilesResult) {
	a.modeCommit = true
	defer func() { a.modeCommit = false }()
	idx := indexOf([]string{"online", "bots"}, target)
	a.modeIdx.Set(idx)
	a.cfg.SetMode(target)
	if res.cs2Running {
		a.pendingMode.Set(true)
	} else {
		a.resetPendingMode()
		if !snap.suppressToast && (a.win != nil || a.postUI == nil) {
			a.toast(a.T("toast.modeChanged"))
		}
	}
	if res.launchOptionsUpdated > 0 && res.steamRunning {
		a.launchOptionsReapply = true
		a.notice.Set(a.T("notice.steamRunningLaunchOptions"))
	}
	if a.launchOptionsReapply && res.steamRunning {
		a.notice.Set(a.T("notice.steamRunningLaunchOptions"))
	}
	a.localSkinsReconcileDeferred = false
	a.skipLaunchOptionsSync = true
	a.refresh(false)
	a.skipLaunchOptionsSync = false
	a.reconcileLocalSkinsState()
	a.refreshUpstreamStatus(snap.csgo, true)
	a.refreshLocalSkins(false)
	a.skipLaunchOptionsSync = true
	a.refresh(false)
	a.skipLaunchOptionsSync = false
	a.saveConfig()
	a.modeMu.Lock()
	desired := a.modeDesired
	a.modeMu.Unlock()
	if (desired == "online" || desired == "bots") && desired != target {
		a.modeIdx.Set(indexOf([]string{"online", "bots"}, desired))
	}
}

func (a *App) finishModeTransition() {
	a.runOnUI(func() {
		a.modeMu.Lock()
		running := a.modeWorkerRunning
		empty := a.modeDesired == ""
		a.modeMu.Unlock()
		if running || !empty {
			return
		}
		a.modeTransitioning.Set(false)
		if a.pendingMode.Peek() {
			return
		}
		mode := a.mode.Peek().Current
		if mode == "online" || mode == "bots" {
			a.modeIdx.Set(indexOf([]string{"online", "bots"}, mode))
		}
	})
}

func (a *App) uiSync(fn func()) {
	if a.win != nil {
		done := make(chan struct{})
		a.win.Update(func() {
			fn()
			close(done)
		})
		<-done
		return
	}
	if a.postUI != nil {
		done := make(chan struct{})
		a.postUI(func() {
			fn()
			close(done)
		})
		<-done
		return
	}
	fn()
}

func runModeFilesSwitch(csgo, mode string, insecure bool, canCommit func() bool, syncLaunch func(string, bool) (int, error)) modeFilesResult {
	if err := core.PreflightLaunchOptions(csgo); err != nil {
		log.Printf("launch options preflight: %v", err)
		return modeFilesResult{err: fmt.Errorf("%s%w", core.LaunchOptionsErrorPrefix, err)}
	}
	snapshot, err := core.SnapshotLaunchOptions(csgo)
	if err != nil {
		log.Printf("launch options snapshot: %v", err)
		return modeFilesResult{err: fmt.Errorf("%ssteam launch options could not be read", core.LaunchOptionsErrorPrefix)}
	}
	gameinfoPath := filepath.Join(csgo, "gameinfo.gi")
	original, err := os.ReadFile(gameinfoPath)
	existed := err == nil
	if err != nil && !os.IsNotExist(err) {
		return modeFilesResult{err: err}
	}
	gameinfoMode := os.FileMode(0o644)
	if existed {
		if info, err := os.Stat(gameinfoPath); err == nil {
			gameinfoMode = info.Mode().Perm()
		}
	}
	if canCommit != nil && !canCommit() {
		return modeFilesResult{cancelled: true}
	}
	rollback := func(launchRestoreErr error) error {
		var restoreErrs []error
		if launchRestoreErr != nil {
			restoreErrs = append(restoreErrs, launchRestoreErr)
		}
		if existed {
			if err := core.WriteFileAtomic(gameinfoPath, original, gameinfoMode); err != nil {
				restoreErrs = append(restoreErrs, err)
			}
		} else if _, err := os.Stat(gameinfoPath); err == nil {
			if err := os.Remove(gameinfoPath); err != nil {
				restoreErrs = append(restoreErrs, err)
			}
		} else if !os.IsNotExist(err) {
			restoreErrs = append(restoreErrs, err)
		}
		if len(restoreErrs) > 0 {
			log.Printf("restore previous mode files: %v", errors.Join(restoreErrs...))
			return errors.New("restore previous mode files failed")
		}
		return nil
	}
	if err := setGameMode(csgo, mode); err != nil {
		if rollbackErr := rollback(nil); rollbackErr != nil {
			return modeFilesResult{err: fmt.Errorf("%w; %v", err, rollbackErr)}
		}
		return modeFilesResult{err: err}
	}
	updated, err := syncLaunch(csgo, insecure)
	if err != nil {
		launchErr := fmt.Errorf("%s%w", core.LaunchOptionsErrorPrefix, err)
		if rollbackErr := rollback(core.RestoreLaunchOptions(snapshot)); rollbackErr != nil {
			launchErr = fmt.Errorf("%w; %v", launchErr, rollbackErr)
		}
		return modeFilesResult{err: launchErr}
	}
	return modeFilesResult{
		launchOptionsUpdated: updated,
		steamRunning:         core.SteamRunning(),
		cs2Running:           core.CS2Running(),
	}
}
