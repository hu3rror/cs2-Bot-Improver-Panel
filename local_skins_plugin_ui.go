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
	a.reconcileLocalSkinsState()
}

func (a *App) localSkinsOverviewChanged() {
	if a.localSkinsInstalling.Peek() || a.localSkinsUninstalling.Peek() || a.localSkinsCS2Running() || a.modeTransitioning.Peek() || !a.localSkinsFeature.Peek() {
		a.syncLocalSkinsSignals()
		return
	}
	a.localSkinsEnable.Set(a.localSkinsOverview.Peek())
	a.syncLocalSkinsSignals()
	a.saveConfig()
	a.localSkinsInstallFailed.Set(false)
	a.localSkinsError.Set("")
	a.reconcileLocalSkinsState()
}

func (a *App) reconcileLocalSkinsState() {
	if a.components == nil || a.stateDir() == "" || a.localSkinsInstalling.Peek() || a.localSkinsUninstalling.Peek() || a.modeTransitioning.Peek() {
		return
	}
	if a.currentMode() != "bots" {
		csgo := a.csgoPath()
		if csgo != "" && a.components.InspectLocalSkins(csgo, a.stateDir()).Plugin.Installed {
			if err := a.cleanupOnlineComponentsSync(csgo); err != nil {
				a.modeScopedError(err)
			}
		}
		return
	}
	desired := a.localSkinsFeature.Peek() && a.localSkinsEnable.Peek()
	if a.localSkinsCS2Running() {
		if desired && !a.localSkins.Peek().Plugin.Enabled || !desired && a.localSkins.Peek().Plugin.Installed {
			a.localSkinsReconcileDeferred = true
		}
		return
	}
	a.localSkinsReconcileDeferred = false
	plugin := a.localSkins.Peek().Plugin
	if desired {
		if plugin.Enabled {
			return
		}
		a.enableLocalSkinPlugin()
		return
	}
	if plugin.Installed {
		a.uninstallLocalSkinPlugin()
	}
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
