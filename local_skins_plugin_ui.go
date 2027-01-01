package main

import (
	"context"
	"errors"
	"log"
	"strings"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

func (a *App) localSkinsFeatureChanged() {
	if a.localSkinsInstalling.Peek() || a.localSkinsUninstalling.Peek() || a.localSkinsCS2Running() {
		a.syncLocalSkinsSignals()
		return
	}
	feature := a.localSkinsFeature.Peek()
	a.localSkinsEnable.Set(feature)
	a.syncLocalSkinsSignals()
	a.saveConfig()
	a.localSkinsInstallFailed.Set(false)
	a.localSkinsError.Set("")
	a.refreshLocalSkins(false)
	if feature && a.localSkinsEnable.Peek() && a.localSkinsPluginNeedsUpdate() {
		a.enableLocalSkinPlugin()
		return
	}
	a.reconcileLocalSkinsState()
}

func (a *App) localSkinsPluginNeedsUpdate() bool {
	if a.components == nil || a.stateDir() == "" {
		return false
	}
	csgo := a.csgoPath()
	if csgo == "" {
		return false
	}
	return a.components.InspectLocalSkins(csgo, a.stateDir()).Plugin.State == core.LocalSkinPluginStateOutdated
}

func (a *App) localSkinsOverviewStatus() (string, bool) {
	if a.localSkinsInstalling.Peek() || a.localSkinsUninstalling.Peek() || a.modeTransitioning.Get() {
		return a.T("skins.overviewStatusUpdating"), false
	}
	if !a.localSkinsFeature.Peek() {
		return a.T("skins.overviewStatusFeatureOff"), true
	}
	plugin := a.localSkins.Peek().Plugin
	var key string
	switch {
	case !plugin.Installed:
		key = "skins.overviewStatusNotInstalled"
	case plugin.LegacyAddonsLayout:
		key = "skins.overviewStatusLegacyLayout"
	case plugin.State == core.LocalSkinPluginStateBroken:
		key = "skins.overviewStatusBroken"
	case plugin.State == core.LocalSkinPluginStateOutdated:
		key = "skins.overviewStatusOutdated"
	case !a.localSkinsEnable.Peek():
		key = "skins.overviewStatusStored"
	case plugin.State == core.LocalSkinPluginStateEnabled:
		key = "skins.overviewStatusEnabled"
	default:
		key = "skins.overviewStatusStoredOnly"
	}
	text := a.T(key)
	attention := key != "skins.overviewStatusEnabled"
	if a.localSkinsCS2Running() {
		text += " · " + a.T("skins.overviewCs2Short")
		attention = true
	}
	return text, attention
}

func (a *App) reconcileLocalSkinsState() {
	if a.components == nil || a.stateDir() == "" || a.localSkinsInstalling.Peek() || a.localSkinsUninstalling.Peek() || (a.modeTransitioning.Peek() && !a.modeCommit) {
		return
	}
	csgo := a.csgoPath()
	if csgo == "" {
		return
	}
	inspection := a.components.InspectLocalSkins(csgo, a.stateDir())
	plugin := inspection.Plugin
	feature := a.localSkinsFeature.Peek()
	pref := a.localSkinsEnable.Peek()
	mode := a.currentMode()
	if plugin.LegacyAddonsLayout && plugin.Installed {
		if mode != "online" && feature {
			return
		}
		if feature || pref {
			a.turnOffLocalSkinsFeature()
		}
		if a.localSkinsCS2Running() {
			a.localSkinsReconcileDeferred = true
			return
		}
		if result, err := a.uninstallLocalSkinPluginSync(csgo); err != nil {
			a.modeScopedUninstallError(result, err)
			return
		}
		a.refreshLocalSkins(false)
		return
	}
	if !feature {
		if plugin.Installed {
			if a.localSkinsCS2Running() {
				a.localSkinsReconcileDeferred = true
				return
			}
			a.uninstallLocalSkinPlugin()
		}
		return
	}
	if !plugin.Installed {
		if a.localSkinsCS2Running() {
			a.localSkinsReconcileDeferred = true
			return
		}
		a.enableLocalSkinPlugin()
		return
	}
	if plugin.State == core.LocalSkinPluginStateBroken {
		if !plugin.Enabled && !plugin.LinksPresent {
			return
		}
		if a.localSkinsCS2Running() {
			a.localSkinsReconcileDeferred = true
			return
		}
		if err := a.unlinkLocalSkinPluginSync(csgo); err != nil {
			a.modeScopedError(err)
			return
		}
		a.refreshLocalSkins(false)
		return
	}
	desiredLinked := pref && mode == "bots"
	if desiredLinked {
		if plugin.Enabled {
			return
		}
		if a.localSkinsCS2Running() {
			a.localSkinsReconcileDeferred = true
			return
		}
		a.localSkinsInstallFailed.Set(false)
		a.localSkinsError.Set("")
		if err := a.linkLocalSkinPluginSync(csgo); err != nil {
			a.modeScopedError(err)
			return
		}
		a.refreshLocalSkins(false)
		return
	}
	if !plugin.Enabled && !plugin.LinksPresent {
		return
	}
	if a.localSkinsCS2Running() {
		a.localSkinsReconcileDeferred = true
		return
	}
	if err := a.unlinkLocalSkinPluginSync(csgo); err != nil {
		a.modeScopedError(err)
		return
	}
	a.refreshLocalSkins(false)
}

func (a *App) enableLocalSkinPlugin() {
	if a.localSkinsInstalling.Peek() || a.localSkinsUninstalling.Peek() || a.modeTransitioning.Peek() {
		return
	}
	svc := a.components
	if svc == nil {
		a.localSkinsInstallFailed.Set(true)
		a.localSkinsError.Set(a.T("skins.errorInstallFailed"))
		return
	}
	csgo := a.csgoPath()
	stateDir := a.stateDir()
	request := core.LocalSkinPluginEnableRequest{CSGO: csgo, StateDir: stateDir}
	a.localSkinsInstalling.Set(true)
	a.localSkinsProgress.Set(-1)
	a.localSkinsInstallFailed.Set(false)
	a.localSkinsError.Set("")
	a.localSkinsSaved.Set(false)
	a.localSkinsRestart.Set(false)
	go func() {
		result, err := svc.EnableLocalSkinPlugin(context.Background(), request, func(done, total int64) {
			fraction := -1.0
			if total > 0 {
				fraction = float64(done) / float64(total)
			}
			a.runOnUI(func() { a.localSkinsProgress.Set(fraction) })
		})
		a.runOnUI(func() {
			a.localSkinsInstalling.Set(false)
			a.localSkinsProgress.Set(-1)
			if err != nil {
				log.Printf("local skin plugin enable: %v", err)
				a.localSkinsInstallFailed.Set(true)
				a.localSkinsError.Set(a.localSkinsInstallErrorText(err))
				a.refreshLocalSkins(false)
				return
			}
			a.localSkinsInstallFailed.Set(false)
			a.localSkinsError.Set("")
			a.refreshLocalSkins(false)
			if result.Installed || result.Enabled {
				a.syncLocalSkinsSignals()
				a.saveConfig()
			}
			a.reconcileLocalSkinsState()
			a.notice.Set(a.T("skins.installedNotice"))
		})
	}()
}

func (a *App) localSkinsInstallErrorText(err error) string {
	switch {
	case errors.Is(err, core.ErrLocalSkinCS2Running):
		return a.T("skins.errorCs2Running")
	case errors.Is(err, core.ErrLocalSkinPluginChecksum):
		return a.T("skins.errorChecksum")
	case errors.Is(err, core.ErrLegacyLocalSkinInventories):
		return a.T("skins.errorLegacyInventories")
	case errors.Is(err, core.ErrLocalSkinPluginBlocked):
		return a.T("skins.errorBlocked")
	case errors.Is(err, core.ErrLocalSkinLinkCS2Running):
		return a.T("skins.linkCs2Running")
	case errors.Is(err, core.ErrLocalSkinLinkConflict):
		return a.T("skins.linkConflict")
	case errors.Is(err, core.ErrLocalSkinLinkFailed):
		return a.T("skins.linkFailed")
	case errors.Is(err, core.ErrComponentLocked):
		return a.T("skins.errorLocked")
	default:
		return a.T("skins.errorInstallFailed")
	}
}

func (a *App) localSkinsUninstallErrorText(err error) string {
	switch {
	case errors.Is(err, core.ErrLocalSkinUninstallCS2Running):
		return a.T("skins.uninstallCs2Running")
	case errors.Is(err, core.ErrComponentLocked):
		return a.T("skins.errorLocked")
	default:
		return a.T("skins.uninstallFailed")
	}
}

func (a *App) localSkinsUninstallIncompleteText(result core.LocalSkinPluginUninstallResult, err error) (string, bool) {
	if result.Incomplete || errors.Is(err, core.ErrLocalSkinUninstallIncomplete) {
		return a.Tf("skins.uninstallIncomplete", map[string]string{"paths": strings.Join(result.Residuals, ", ")}), true
	}
	return "", false
}

func (a *App) uninstallLocalSkinPlugin() {
	if a.localSkinsUninstalling.Peek() || a.localSkinsInstalling.Peek() || a.modeTransitioning.Peek() {
		return
	}
	if a.localSkinsCS2Running() {
		a.localSkinsInstallFailed.Set(true)
		a.localSkinsError.Set(a.T("skins.uninstallCs2Running"))
		return
	}
	svc := a.components
	if svc == nil {
		a.localSkinsInstallFailed.Set(true)
		a.localSkinsError.Set(a.T("skins.uninstallFailed"))
		return
	}
	request := core.LocalSkinPluginUninstallRequest{CSGO: a.csgoPath(), StateDir: a.stateDir()}
	a.localSkinsUninstalling.Set(true)
	a.localSkinsInstallFailed.Set(false)
	a.localSkinsError.Set("")
	go func() {
		result, err := svc.UninstallLocalSkinPlugin(context.Background(), request, nil)
		a.runOnUI(func() {
			a.localSkinsUninstalling.Set(false)
			if err != nil {
				log.Printf("local skin plugin uninstall: %v", err)
				text := a.localSkinsUninstallErrorText(err)
				if incomplete, ok := a.localSkinsUninstallIncompleteText(result, err); ok {
					text = incomplete
				}
				a.localSkinsInstallFailed.Set(true)
				a.localSkinsError.Set(text)
				a.notice.Set(text)
				a.refreshLocalSkins(false)
				return
			}
			a.localSkinsInstallFailed.Set(false)
			a.localSkinsError.Set("")
			a.refreshLocalSkins(false)
			a.notice.Set(a.T("skins.uninstalledNotice"))
		})
	}()
}
