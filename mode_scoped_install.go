package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

func (a *App) lifecycleService() core.ComponentLifecycleService {
	if a.components != nil {
		return a.components
	}
	return core.NewComponentLifecycleService()
}

func (a *App) modeScopedError(err error) {
	if err == nil {
		return
	}
	log.Printf("mode-scoped reconcile: %v", err)
	text := a.errText(err)
	a.localSkinsInstallFailed.Set(true)
	a.localSkinsError.Set(text)
	a.notice.Set(text)
	a.refreshLocalSkins(false)
}

func (a *App) retryLocalSkinsReconcile() {
	a.localSkinsInstallFailed.Set(false)
	a.localSkinsError.Set("")
	csgo := a.csgoPath()
	if csgo == "" || a.stateDir() == "" || a.components == nil {
		return
	}
	if a.currentMode() == "online" {
		if err := a.cleanupOnlineComponentsSync(csgo); err != nil {
			a.modeScopedError(err)
			return
		}
		a.refreshUpstreamStatus(csgo, true)
		a.refresh(false)
		return
	}
	if a.currentMode() == "bots" {
		a.reconcileModeScopedStartup(csgo)
	}
}

func (a *App) cleanupOnlineComponentsSync(csgo string) error {
	if csgo == "" || a.stateDir() == "" {
		return nil
	}
	svc := a.components
	if svc == nil {
		return nil
	}
	stateDir := a.stateDir()
	if a.localSkinsCS2Running() {
		if svc.InspectLocalSkins(csgo, stateDir).Plugin.Installed || svc.InspectUpstreamUninstall(csgo, stateDir).ManifestOwned {
			a.localSkinsReconcileDeferred = true
		}
		return nil
	}
	var errs []error
	if svc.InspectLocalSkins(csgo, stateDir).Plugin.Installed {
		result, err := svc.UninstallLocalSkinPlugin(context.Background(), core.LocalSkinPluginUninstallRequest{CSGO: csgo, StateDir: stateDir}, nil)
		if err == nil && result.Incomplete {
			err = localSkinIncompleteError(result)
		}
		if err != nil {
			errs = append(errs, err)
		}
	}
	if len(errs) == 0 && svc.InspectUpstreamUninstall(csgo, stateDir).ManifestOwned {
		result, err := svc.UninstallUpstreamPatch(context.Background(), core.UpstreamPatchUninstallRequest{CSGO: csgo, StateDir: stateDir}, nil)
		if err == nil && result.Incomplete {
			err = upstreamIncompleteError(result)
		}
		if err != nil {
			errs = append(errs, err)
		}
	}
	a.refreshUpstreamStatus(csgo, true)
	a.refreshLocalSkins(false)
	return errors.Join(errs...)
}

func localSkinIncompleteError(result core.ComponentUninstallResult) error {
	if len(result.Residuals) > 0 {
		return fmt.Errorf("%w: %s", core.ErrLocalSkinUninstallIncomplete, strings.Join(result.Residuals, ", "))
	}
	return core.ErrLocalSkinUninstallIncomplete
}

func upstreamIncompleteError(result core.ComponentUninstallResult) error {
	if len(result.Residuals) > 0 {
		return fmt.Errorf("%w: %s", core.ErrUninstallIncomplete, strings.Join(result.Residuals, ", "))
	}
	return core.ErrUninstallIncomplete
}

func (a *App) reconcileModeScopedStartup(csgo string) {
	if csgo == "" || a.stateDir() == "" || a.components == nil || a.pendingMode.Peek() {
		return
	}
	if a.modeTransitioning.Peek() || a.localSkinsInstalling.Peek() || a.localSkinsUninstalling.Peek() {
		return
	}
	switch a.currentMode() {
	case "online":
		if err := a.cleanupOnlineComponentsSync(csgo); err != nil {
			a.modeScopedError(err)
		}
	case "bots":
		a.reconcileBotModeScope(csgo)
	}
}

func (a *App) reconcileBotModeScope(csgo string) {
	entry := a.upstreamVerified.Peek()
	installed := a.upstreamInstalled.Peek()
	patchNeeded := entry != nil && !(installed.State == core.InstalledStateInstalled && installed.Tag == entry.Tag)
	pluginNeeded := a.localSkinsFeature.Peek() && a.localSkinsEnable.Peek() && !a.localSkins.Peek().Plugin.Enabled
	if !patchNeeded {
		a.reconcileLocalSkinsState()
		return
	}
	if a.localSkinsCS2Running() {
		a.localSkinsReconcileDeferred = true
		return
	}
	var installedEntry *core.CatalogEntry
	if installed.State == core.InstalledStateInstalled {
		if e, ok := catalogEntryByTag(a.upstreamCatalog.Peek(), installed.Tag, entry.Platform); ok {
			installedEntry = &e
		}
	}
	a.startBotComponentInstall(csgo, entry, installedEntry, pluginNeeded, true, false)
}

func (a *App) startBotComponentInstall(csgo string, entry *core.CatalogEntry, installedEntry *core.CatalogEntry, pluginNeeded, installPatch, rollbackToOnline bool) {
	svc := a.components
	stateDir := a.stateDir()
	a.modeTransitioning.Set(true)
	a.installingUpstream.Set(installPatch)
	a.upstreamProgress.Set(-1)
	if pluginNeeded {
		a.localSkinsInstalling.Set(true)
		a.localSkinsProgress.Set(-1)
	}
	var entryCopy core.CatalogEntry
	if entry != nil {
		entryCopy = *entry
	}
	var installedCopy *core.CatalogEntry
	if installedEntry != nil {
		e := *installedEntry
		installedCopy = &e
	}
	difficulty := a.cfg.Difficulty
	go func() {
		var stageErr error
		if installPatch {
			request := core.UpstreamPatchInstallRequest{
				CSGO:           csgo,
				Entry:          entryCopy,
				InstalledEntry: installedCopy,
				StateDir:       stateDir,
				Difficulty:     difficulty,
			}
			_, stageErr = svc.InstallUpstreamPatch(context.Background(), request, func(done, total int64) {
				fraction := -1.0
				if total > 0 {
					fraction = float64(done) / float64(total)
				}
				a.runOnUI(func() { a.upstreamProgress.Set(fraction) })
			})
			if stageErr != nil {
				log.Printf("mode-scoped patch install: %v", stageErr)
			}
		}
		if stageErr == nil && pluginNeeded {
			request := core.LocalSkinPluginEnableRequest{CSGO: csgo, StateDir: stateDir}
			_, stageErr = svc.EnableLocalSkinPlugin(context.Background(), request, func(done, total int64) {
				fraction := -1.0
				if total > 0 {
					fraction = float64(done) / float64(total)
				}
				a.runOnUI(func() { a.localSkinsProgress.Set(fraction) })
			})
			if stageErr != nil {
				log.Printf("mode-scoped local skin plugin install: %v", stageErr)
			}
		}
		a.runOnUI(func() {
			a.installingUpstream.Set(false)
			a.upstreamProgress.Set(-1)
			a.localSkinsInstalling.Set(false)
			a.localSkinsProgress.Set(-1)
			a.modeTransitioning.Set(false)
			if stageErr != nil {
				if rollbackToOnline {
					a.suppressModeToast = true
					rbErr := a.rollbackBotToOnline(csgo)
					a.suppressModeToast = false
					if rbErr != nil {
						stageErr = fmt.Errorf("%w; %v", stageErr, rbErr)
					}
					a.modeTransitionFailed(core.LocalSkinPluginUninstallResult{}, stageErr)
					if rbErr == nil && a.currentMode() == "online" {
						a.errRetry.Set(true)
					}
					return
				}
				a.modeScopedError(stageErr)
				a.refresh(false)
				return
			}
			a.localSkinsInstallFailed.Set(false)
			a.localSkinsError.Set("")
			a.refreshUpstreamStatus(csgo, true)
			a.refreshLocalSkins(false)
			a.refresh(false)
			a.saveConfig()
		})
	}()
}

func (a *App) rollbackBotToOnline(csgo string) error {
	if err := a.applyModeSwitch(csgo, 0, "online"); err != nil {
		return err
	}
	svc := a.components
	if svc == nil || a.stateDir() == "" {
		return nil
	}
	stateDir := a.stateDir()
	var errs []error
	if svc.InspectLocalSkins(csgo, stateDir).Plugin.Installed {
		result, err := svc.UninstallLocalSkinPlugin(context.Background(), core.LocalSkinPluginUninstallRequest{CSGO: csgo, StateDir: stateDir}, nil)
		if err == nil && result.Incomplete {
			err = localSkinIncompleteError(result)
		}
		if err != nil {
			errs = append(errs, err)
		}
	}
	if len(errs) == 0 && svc.InspectUpstreamUninstall(csgo, stateDir).ManifestOwned {
		result, err := svc.UninstallUpstreamPatch(context.Background(), core.UpstreamPatchUninstallRequest{CSGO: csgo, StateDir: stateDir}, nil)
		if err == nil && result.Incomplete {
			err = upstreamIncompleteError(result)
		}
		if err != nil {
			errs = append(errs, err)
		}
	}
	a.refreshUpstreamStatus(csgo, true)
	a.refreshLocalSkins(false)
	return errors.Join(errs...)
}

func (a *App) transitionToOnline(csgo string) {
	svc := a.lifecycleService()
	stateDir := a.stateDir()
	var localResult core.LocalSkinPluginUninstallResult
	pluginWasInstalled := svc != nil && stateDir != "" && svc.InspectLocalSkins(csgo, stateDir).Plugin.Installed
	if pluginWasInstalled {
		result, err := svc.UninstallLocalSkinPlugin(context.Background(), core.LocalSkinPluginUninstallRequest{CSGO: csgo, StateDir: stateDir}, nil)
		localResult = result
		if err == nil && result.Incomplete {
			err = localSkinIncompleteError(result)
		}
		if err != nil {
			a.modeTransitionFailed(result, err)
			return
		}
	}
	if err := a.applyModeSwitch(csgo, 0, "online"); err != nil {
		if pluginWasInstalled && svc != nil {
			if _, rerr := svc.EnableLocalSkinPlugin(context.Background(), core.LocalSkinPluginEnableRequest{CSGO: csgo, StateDir: stateDir}, nil); rerr != nil {
				err = fmt.Errorf("%w; %v", err, rerr)
			}
		}
		a.modeTransitionFailed(localResult, err)
		return
	}
	if svc != nil && stateDir != "" && svc.InspectUpstreamUninstall(csgo, stateDir).ManifestOwned {
		result, err := svc.UninstallUpstreamPatch(context.Background(), core.UpstreamPatchUninstallRequest{CSGO: csgo, StateDir: stateDir}, nil)
		if err == nil && result.Incomplete {
			err = upstreamIncompleteError(result)
		}
		if err != nil {
			rbErr := a.rollbackOnlineToBot(csgo, svc, stateDir, pluginWasInstalled)
			if rbErr != nil {
				err = fmt.Errorf("%w; %v", err, rbErr)
			}
			a.refreshUpstreamStatus(csgo, true)
			a.modeTransitionFailed(localResult, err)
			return
		}
	}
	a.refreshUpstreamStatus(csgo, true)
	a.refreshLocalSkins(false)
	a.refresh(false)
	a.saveConfig()
}

func (a *App) rollbackOnlineToBot(csgo string, svc core.ComponentLifecycleService, stateDir string, pluginWasInstalled bool) error {
	if err := a.applyModeSwitch(csgo, 1, "bots"); err != nil {
		return err
	}
	var errs []error
	installed := svc.InspectUpstreamPatch(csgo, a.upstreamCatalog.Peek())
	if installed.Installed.State != core.InstalledStateInstalled {
		if entry := a.upstreamVerified.Peek(); entry != nil {
			var installedEntry *core.CatalogEntry
			if prev := a.upstreamInstalled.Peek(); prev.State == core.InstalledStateInstalled {
				if e, ok := catalogEntryByTag(a.upstreamCatalog.Peek(), prev.Tag, entry.Platform); ok {
					installedEntry = &e
				}
			}
			request := core.UpstreamPatchInstallRequest{
				CSGO:           csgo,
				Entry:          *entry,
				InstalledEntry: installedEntry,
				StateDir:       stateDir,
				Difficulty:     a.cfg.Difficulty,
			}
			if _, err := svc.InstallUpstreamPatch(context.Background(), request, nil); err != nil {
				errs = append(errs, err)
			}
		}
	}
	if pluginWasInstalled {
		if _, err := svc.EnableLocalSkinPlugin(context.Background(), core.LocalSkinPluginEnableRequest{CSGO: csgo, StateDir: stateDir}, nil); err != nil {
			errs = append(errs, err)
		}
	}
	a.refreshUpstreamStatus(csgo, true)
	a.refreshLocalSkins(false)
	return errors.Join(errs...)
}

func (a *App) transitionToBot(csgo string) {
	svc := a.lifecycleService()
	stateDir := a.stateDir()
	entry := a.upstreamVerified.Peek()
	installed := a.upstreamInstalled.Peek()
	patchNeeded := svc != nil && stateDir != "" && entry != nil && !(installed.State == core.InstalledStateInstalled && installed.Tag == entry.Tag)
	pluginNeeded := svc != nil && stateDir != "" && a.localSkinsFeature.Peek() && a.localSkinsEnable.Peek() && !svc.InspectLocalSkins(csgo, stateDir).Plugin.Enabled
	if !patchNeeded && !pluginNeeded {
		if err := a.applyModeSwitch(csgo, 1, "bots"); err != nil {
			a.modeTransitionFailed(core.LocalSkinPluginUninstallResult{}, err)
			return
		}
		a.refreshUpstreamStatus(csgo, true)
		a.refreshLocalSkins(false)
		a.refresh(false)
		a.saveConfig()
		return
	}
	a.modeTransitioning.Set(true)
	if err := a.applyModeSwitch(csgo, 1, "bots"); err != nil {
		a.modeTransitioning.Set(false)
		a.modeTransitionFailed(core.LocalSkinPluginUninstallResult{}, err)
		return
	}
	var installedEntry *core.CatalogEntry
	if installed.State == core.InstalledStateInstalled {
		if e, ok := catalogEntryByTag(a.upstreamCatalog.Peek(), installed.Tag, entry.Platform); ok {
			installedEntry = &e
		}
	}
	a.startBotComponentInstall(csgo, entry, installedEntry, pluginNeeded, patchNeeded, true)
}

func (a *App) modeTransitionFailed(localResult core.LocalSkinPluginUninstallResult, err error) {
	log.Printf("mode transition: %v", err)
	if text, incomplete := a.localSkinsUninstallIncompleteText(localResult, err); incomplete {
		a.notice.Set(text)
	} else if strings.HasPrefix(err.Error(), core.LaunchOptionsErrorPrefix) {
		detail := strings.TrimPrefix(err.Error(), core.LaunchOptionsErrorPrefix)
		a.notice.Set(a.Tf("notice.launchOptionsFailed", map[string]string{"err": a.errTextMsg(detail)}))
	} else if errors.Is(err, core.ErrLocalSkinUninstallCS2Running) || errors.Is(err, core.ErrComponentLocked) {
		a.notice.Set(a.localSkinsUninstallErrorText(err))
	} else {
		a.notice.Set(a.errText(err))
	}
	a.fail(err)
	modeSel := a.mode.Peek().Current
	if modeSel != "online" && modeSel != "bots" {
		modeSel = a.cfg.Mode
	}
	a.modeIdx.Set(indexOf([]string{"online", "bots"}, modeSel))
	a.refreshLocalSkins(false)
	a.saveConfig()
}

func (a *App) retryFailedBotInstall() {
	if a.modeTransitioning.Peek() {
		return
	}
	a.clearError()
	a.applyMode(1)
}

func (a *App) runDeferredModeScopedReconciliation() {
	if !a.localSkinsReconcileDeferred || a.localSkinsCS2Running() {
		return
	}
	a.localSkinsReconcileDeferred = false
	csgo := a.csgoPath()
	if csgo == "" || a.stateDir() == "" || a.components == nil {
		return
	}
	if a.currentMode() == "online" {
		if err := a.cleanupOnlineComponentsSync(csgo); err != nil {
			a.modeScopedError(err)
		}
		return
	}
	a.reconcileBotModeScope(csgo)
}
