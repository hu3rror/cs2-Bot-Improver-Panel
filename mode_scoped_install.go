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
	log.Printf("local skins reconcile: %v", err)
	text := a.localSkinsInstallErrorText(err)
	a.localSkinsInstallFailed.Set(true)
	a.localSkinsError.Set(text)
	a.notice.Set(text)
	a.refreshLocalSkins(false)
}

func (a *App) modeScopedUninstallError(result core.LocalSkinPluginUninstallResult, err error) {
	if err == nil {
		return
	}
	log.Printf("local skins reconcile: %v", err)
	text := a.localSkinsUninstallErrorText(err)
	if incomplete, ok := a.localSkinsUninstallIncompleteText(result, err); ok {
		text = incomplete
	}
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
	a.reconcileLocalSkinsState()
}

func (a *App) localSkinIncompleteError(result core.ComponentUninstallResult) error {
	if len(result.Residuals) > 0 {
		return fmt.Errorf("%w: %s", core.ErrLocalSkinUninstallIncomplete, strings.Join(result.Residuals, ", "))
	}
	return core.ErrLocalSkinUninstallIncomplete
}

func (a *App) linkLocalSkinPluginSync(csgo string) error {
	if a.components == nil || csgo == "" || a.stateDir() == "" {
		return nil
	}
	return a.components.LinkLocalSkinPlugin(csgo, a.stateDir())
}

func (a *App) unlinkLocalSkinPluginSync(csgo string) error {
	if a.components == nil || csgo == "" || a.stateDir() == "" {
		return nil
	}
	return a.components.UnlinkLocalSkinPlugin(csgo, a.stateDir())
}

func (a *App) uninstallLocalSkinPluginSync(csgo string) (core.LocalSkinPluginUninstallResult, error) {
	if a.components == nil || csgo == "" || a.stateDir() == "" {
		return core.LocalSkinPluginUninstallResult{}, nil
	}
	result, err := a.components.UninstallLocalSkinPlugin(context.Background(), core.LocalSkinPluginUninstallRequest{CSGO: csgo, StateDir: a.stateDir()}, nil)
	if err == nil && result.Incomplete {
		err = a.localSkinIncompleteError(result)
	}
	return result, err
}

func (a *App) turnOffLocalSkinsFeature() {
	if !a.localSkinsFeature.Peek() && !a.localSkinsEnable.Peek() {
		return
	}
	a.localSkinsFeature.Set(false)
	a.localSkinsEnable.Set(false)
	a.syncLocalSkinsSignals()
	a.saveConfig()
}

func (a *App) syncLocalSkinsAfterUpstreamFailure() {
	if !a.localSkinsFeature.Peek() && !a.localSkinsEnable.Peek() {
		return
	}
	csgo := a.csgoPath()
	if a.components == nil || csgo == "" || a.stateDir() == "" {
		return
	}
	if !a.components.InspectLocalSkins(csgo, a.stateDir()).Plugin.Installed {
		a.turnOffLocalSkinsFeature()
	}
}

func (a *App) reconcileModeScopedStartup(csgo string) {
	if csgo == "" || a.stateDir() == "" || a.components == nil || a.pendingMode.Peek() {
		return
	}
	if a.modeTransitioning.Peek() || a.localSkinsInstalling.Peek() || a.localSkinsUninstalling.Peek() {
		return
	}
	a.reconcileLocalSkinsState()
}

func (a *App) transitionToOnline(csgo string) {
	if err := a.applyModeSwitch(csgo, 0, "online"); err != nil {
		a.modeTransitionFailed(core.LocalSkinPluginUninstallResult{}, err)
		return
	}
	a.localSkinsReconcileDeferred = false
	a.reconcileLocalSkinsState()
	a.refreshUpstreamStatus(csgo, true)
	a.refreshLocalSkins(false)
	a.refresh(false)
	a.saveConfig()
}

func (a *App) transitionToBot(csgo string) {
	svc := a.lifecycleService()
	if svc == nil {
		a.modeTransitionFailed(core.LocalSkinPluginUninstallResult{}, core.ErrBotsModeRequiresUpstreamPatch)
		return
	}
	inspection := svc.InspectUpstreamPatch(csgo, a.upstreamCatalog.Peek())
	if inspection.Installed.State != core.InstalledStateInstalled {
		a.modeTransitionFailed(core.LocalSkinPluginUninstallResult{}, core.ErrBotsModeRequiresUpstreamPatch)
		return
	}
	if err := a.applyModeSwitch(csgo, 1, "bots"); err != nil {
		a.modeTransitionFailed(core.LocalSkinPluginUninstallResult{}, err)
		return
	}
	a.localSkinsReconcileDeferred = false
	a.reconcileLocalSkinsState()
	a.refreshUpstreamStatus(csgo, true)
	a.refreshLocalSkins(false)
	a.refresh(false)
	a.saveConfig()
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
	if !a.localSkinsReconcileDeferred || a.localSkinsCS2Running() || (a.modeTransitioning.Peek() && !a.modeCommit) {
		return
	}
	a.localSkinsReconcileDeferred = false
	csgo := a.csgoPath()
	if csgo == "" || a.stateDir() == "" || a.components == nil {
		return
	}
	a.reconcileLocalSkinsState()
}
