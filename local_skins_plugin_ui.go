package main

import (
	"context"
	"errors"
	"log"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

func (a *App) localSkinsEnableChanged() {
	if a.localSkinsInstalling != nil && a.localSkinsInstalling.Peek() {
		return
	}
	if !a.localSkinsEnable.Peek() {
		a.localSkinsEnable.Set(a.localSkins.Peek().Plugin.Enabled)
		return
	}
	if a.localSkins.Peek().Plugin.Enabled {
		return
	}
	if a.mode.Peek().Current != "bots" {
		a.localSkinsEnable.Set(false)
		a.localSkinsPlanAOpen.Set(true)
		return
	}
	a.enableLocalSkinPlugin()
}

func (a *App) enableLocalSkinPlugin() {
	if a.localSkinsInstalling.Peek() {
		return
	}
	svc := a.components
	if svc == nil {
		a.localSkinsError.Set(a.T("skins.errorInstallFailed"))
		a.localSkinsEnable.Set(false)
		return
	}
	csgo := a.csgoPath()
	stateDir := a.stateDir()
	request := core.LocalSkinPluginEnableRequest{CSGO: csgo, StateDir: stateDir}
	a.localSkinsInstalling.Set(true)
	a.localSkinsProgress.Set(-1)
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
				a.localSkinsError.Set(a.localSkinsInstallErrorText(err))
				a.localSkinsEnable.Set(false)
				a.refreshLocalSkins(false)
				a.localSkinsEnable.Set(false)
				return
			}
			a.refreshLocalSkins(false)
			if result.Installed || result.Enabled {
				a.localSkinsEnable.Set(true)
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
	case errors.Is(err, core.ErrLocalSkinPluginBlocked):
		return a.T("skins.errorBlocked")
	case errors.Is(err, core.ErrComponentLocked):
		return a.T("skins.errorLocked")
	default:
		return a.T("skins.errorInstallFailed")
	}
}

func (a *App) localSkinsPlanADialog() {
	ui.Dialog(a.localSkinsPlanAOpen, func(panel ui.Element) {
		ui.Column().Style(s.Gap(currentTheme().Space(3)), s.Width(440)).Children(func() {
			ui.Text(a.T("skins.planATitle")).Style(titleStyle())
			ui.Text(a.T("skins.planABody"))
			ui.Row().Style(s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Grow(1))
				ui.Button(a.T("common.dismiss")).OnClick(func() { a.localSkinsPlanAOpen.Set(false) })
			})
		})
	})
}
