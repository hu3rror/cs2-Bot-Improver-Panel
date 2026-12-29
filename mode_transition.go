package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

func (a *App) transitionMode(from, to, csgo string, switchMode func() error) (core.LocalSkinPluginUninstallResult, error) {
	if to != "online" || from == "online" {
		return core.LocalSkinPluginUninstallResult{}, switchMode()
	}
	result, err := a.uninstallLocalSkinForOnlineMode(csgo)
	if result.Incomplete && err == nil {
		if len(result.Residuals) > 0 {
			err = fmt.Errorf("%w: %s", core.ErrLocalSkinUninstallIncomplete, strings.Join(result.Residuals, ", "))
		} else {
			err = core.ErrLocalSkinUninstallIncomplete
		}
	}
	if err != nil {
		return result, err
	}
	return result, switchMode()
}

func (a *App) applyPendingModeTransition(csgo string) {
	target := a.pendingModeTarget
	if !a.pendingMode.Peek() || target == "" || csgo == "" || core.CS2Running() {
		return
	}
	a.resetPendingMode()
	from := a.currentMode()
	if target == from {
		a.saveConfig()
		return
	}
	a.runModeTransition(from, target, csgo)
}

func (a *App) uninstallLocalSkinForOnlineMode(csgo string) (core.LocalSkinPluginUninstallResult, error) {
	svc := a.components
	if svc == nil {
		svc = core.NewComponentLifecycleService()
	}
	stateDir := a.stateDir()
	inspection := svc.InspectLocalSkins(csgo, stateDir)
	if !inspection.Plugin.Installed {
		return core.LocalSkinPluginUninstallResult{}, nil
	}
	return svc.UninstallLocalSkinPlugin(context.Background(), core.LocalSkinPluginUninstallRequest{
		CSGO:     csgo,
		StateDir: stateDir,
	}, nil)
}
