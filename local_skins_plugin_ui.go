package main

import (
	"context"
	"errors"
	"log"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

func (a *App) localSkinsFeatureChanged() {
	if a.localSkinsInstalling.Peek() || a.localSkinsUninstalling.Peek() {
		return
	}
	if a.localSkinsFeature.Peek() {
		a.localSkinsEnable.Set(true)
		a.syncLocalSkinsSignals()
		a.saveConfig()
		a.refreshLocalSkins(false)
		a.reconcileLocalSkinsInstall()
		return
	}
	if a.localSkins.Peek().Plugin.Installed {
		a.openLocalSkinsConfirm("feature")
		return
	}
	a.syncLocalSkinsSignals()
	a.saveConfig()
	a.refreshLocalSkins(false)
}

func (a *App) localSkinsEnableChanged() {
	if a.localSkinsInstalling.Peek() || a.localSkinsUninstalling.Peek() || a.localSkinsCS2Running() {
		return
	}
	if !a.localSkinsEnable.Peek() {
		a.requestLocalSkinsDisablePreference()
		return
	}
	if !a.localSkinsFeature.Peek() {
		a.localSkinsEnable.Set(false)
		a.syncLocalSkinsSignals()
		return
	}
	if a.currentMode() != "bots" {
		a.localSkinsEnable.Set(false)
		a.syncLocalSkinsSignals()
		a.localSkinsPlanAOpen.Set(true)
		return
	}
	a.syncLocalSkinsSignals()
	a.saveConfig()
	plugin := a.localSkins.Peek().Plugin
	if plugin.Installed && !plugin.Enabled {
		a.enableLocalSkinPlugin()
		return
	}
	a.reconcileLocalSkinsInstall()
}

func (a *App) localSkinsOverviewChanged() {
	if a.localSkinsInstalling.Peek() || a.localSkinsUninstalling.Peek() || a.localSkinsCS2Running() {
		return
	}
	if !a.localSkinsOverview.Peek() {
		a.localSkinsEnable.Set(false)
		a.requestLocalSkinsDisablePreference()
		return
	}
	a.syncLocalSkinsSignals()
}

func (a *App) requestLocalSkinsDisablePreference() {
	if a.localSkinsCS2Running() {
		a.syncLocalSkinsSignals()
		return
	}
	if a.localSkins.Peek().Plugin.Installed {
		a.openLocalSkinsConfirm("preference")
		return
	}
	a.syncLocalSkinsSignals()
	a.saveConfig()
	a.refreshLocalSkins(false)
}

func (a *App) enableLocalSkinPlugin() {
	if a.localSkinsInstalling.Peek() || a.localSkinsUninstalling.Peek() {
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
			a.refreshLocalSkins(false)
			if result.Installed || result.Enabled {
				a.localSkinsEnable.Set(true)
			}
			a.syncLocalSkinsSignals()
			a.saveConfig()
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

func (a *App) localSkinsPlanADialog() {
	ui.Dialog(a.localSkinsPlanAOpen, func(panel ui.Element) {
		dialogColumn(panel, 440, currentTheme().Space(3)).Children(func() {
			ui.Text(a.T("skins.planATitle")).Style(titleStyle())
			ui.Text(a.T("skins.planABody"))
			ui.Row().Style(s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Grow(1))
				ui.Button(a.T("common.dismiss")).OnClick(func() { a.localSkinsPlanAOpen.Set(false) })
			})
		})
	})
}

func (a *App) openLocalSkinsConfirm(action string) {
	if a.localSkinsUninstalling.Get() {
		return
	}
	a.refreshLocalSkins(false)
	a.localSkinsUninstallAction = action
	a.localSkinsUninstallPrevFeature = a.cfg.LocalSkinsFeatureEnabled
	a.localSkinsUninstallPrevPref = a.cfg.LocalSkinsBotLoad
	a.localSkinsUninstallResult.Set(nil)
	a.localSkinsUninstallError.Set("")
	a.localSkinsUninstallProgress.Set(-1)
	a.localSkinsUninstallOpen.Set(true)
}

func (a *App) openLocalSkinsUninstall() {
	a.openLocalSkinsConfirm("button")
}

func (a *App) restoreLocalSkinsPreviousState() {
	a.localSkinsFeature.Set(a.localSkinsUninstallPrevFeature)
	a.localSkinsEnable.Set(a.localSkinsUninstallPrevPref)
	a.syncLocalSkinsSignals()
}

func (a *App) cancelLocalSkinsUninstall() {
	if a.localSkinsUninstalling.Peek() {
		a.localSkinsUninstallOpen.Set(false)
		return
	}
	a.restoreLocalSkinsPreviousState()
	a.localSkinsUninstallOpen.Set(false)
	a.localSkinsUninstallAction = ""
}

func (a *App) applyLocalSkinsUninstallSuccess() {
	switch a.localSkinsUninstallAction {
	case "feature":
		a.localSkinsFeature.Set(false)
		a.localSkinsEnable.Set(false)
	case "preference", "button":
		a.localSkinsEnable.Set(false)
	}
	a.syncLocalSkinsSignals()
	a.saveConfig()
	a.localSkinsUninstallAction = ""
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
	if a.localSkinsUninstalling.Get() {
		return
	}
	if a.localSkinsCS2Running() {
		a.localSkinsUninstallError.Set(a.T("skins.uninstallCs2Running"))
		return
	}
	svc := a.components
	if svc == nil {
		a.localSkinsUninstallError.Set(a.T("skins.uninstallFailed"))
		return
	}
	request := core.LocalSkinPluginUninstallRequest{CSGO: a.csgoPath(), StateDir: a.stateDir()}
	a.localSkinsUninstalling.Set(true)
	a.localSkinsUninstallProgress.Set(-1)
	a.localSkinsUninstallError.Set("")
	a.localSkinsUninstallResult.Set(nil)
	go func() {
		result, err := svc.UninstallLocalSkinPlugin(context.Background(), request, func(done, total int64) {
			fraction := -1.0
			if total > 0 {
				fraction = float64(done) / float64(total)
			}
			a.runOnUI(func() { a.localSkinsUninstallProgress.Set(fraction) })
		})
		a.runOnUI(func() {
			a.localSkinsUninstalling.Set(false)
			a.localSkinsUninstallProgress.Set(-1)
			if err != nil {
				log.Printf("local skin plugin uninstall: %v", err)
				a.restoreLocalSkinsPreviousState()
				if text, incomplete := a.localSkinsUninstallIncompleteText(result, err); incomplete {
					res := result
					a.localSkinsUninstallResult.Set(&res)
					a.notice.Set(text)
				} else {
					a.localSkinsUninstallError.Set(a.localSkinsUninstallErrorText(err))
					a.notice.Set(a.T("skins.uninstallFailed"))
				}
				a.refreshLocalSkins(false)
				return
			}
			a.applyLocalSkinsUninstallSuccess()
			res := result
			a.localSkinsUninstallResult.Set(&res)
			a.notice.Set(a.T("skins.uninstalledNotice"))
			a.refreshLocalSkins(false)
		})
	}()
}

func (a *App) localSkinsUninstallResultView() {
	result := a.localSkinsUninstallResult.Peek()
	if result == nil {
		return
	}
	muted := s.Of(smallStyle(), s.TextColor(s.Palette.TextMuted))
	danger := s.Of(smallStyle(), s.TextColor(s.Palette.Danger))
	ui.ScrollView().Style(s.Height(360), s.Width(s.Fill), s.MinWidth(0)).Children(func() {
		ui.Column().Style(s.Gap(currentTheme().Space(1.5)), s.Width(s.Fill), s.MinWidth(0)).Children(func() {
			if result.Incomplete {
				ui.Text(a.Tf("skins.uninstallIncomplete", map[string]string{"paths": strings.Join(result.Residuals, ", ")})).Style(s.Of(danger, s.BreakAll(true)))
			} else {
				ui.Text(a.T("skins.uninstallSuccess"))
			}
			a.upstreamResultList("upstream.uninstallResultResiduals", result.Residuals)
			a.upstreamResultList("upstream.uninstallResultRemoved", result.Removed)
			a.upstreamResultList("upstream.uninstallResultRestored", result.Restored)
			a.upstreamResultList("upstream.uninstallResultBackedUp", result.BackedUp)
			a.upstreamResultList("upstream.uninstallResultSkipped", result.SkippedUnowned)
			if result.BackupArchive != "" {
				ui.Text(a.Tf("upstream.uninstallBackupArchive", map[string]string{"path": result.BackupArchive})).Style(s.Of(muted, s.BreakAll(true)))
			}
		})
	})
}

func (a *App) localSkinsUninstallDialog() {
	ui.Dialog(a.localSkinsUninstallOpen, func(panel ui.Element) {
		danger := s.Of(smallStyle(), s.TextColor(s.Palette.Danger))
		dialogColumn(panel, 520, currentTheme().Space(3)).Children(func() {
			ui.Text(a.T("skins.uninstallTitle")).Style(titleStyle())
			ui.Show(a.localSkinsUninstalling, func() {
				ui.Text(a.T("skins.uninstallProgress"))
				ui.ProgressBar(func() float64 { return a.localSkinsUninstallProgress.Get() }).Label(a.T("skins.uninstallProgress"))
				ui.Row().Style(s.Align(s.Center)).Children(func() {
					ui.Box().Style(s.Grow(1))
					ui.Button(a.T("updates.cancel")).OnClick(func() { a.cancelLocalSkinsUninstall() })
				})
			})
			ui.Show(func() bool { return a.localSkinsUninstallResult.Get() == nil && !a.localSkinsUninstalling.Get() }, func() {
				ui.Dynamic(func() {
					inspection := a.localSkins.Get()
					running := a.localSkinsCS2Running()
					eligible := inspection.Plugin.Installed && !running
					if running {
						ui.Text(a.T("skins.uninstallCs2Running")).Style(danger)
					} else if inspection.Plugin.Installed {
						ui.Text(a.T("skins.uninstallConfirm"))
						if a.localSkinsUninstallAction == "feature" {
							ui.Text(a.T("skins.uninstallFeatureAction"))
						} else if a.localSkinsUninstallAction == "preference" {
							ui.Text(a.T("skins.uninstallPreferenceAction"))
						}
						ui.Text(a.T("skins.uninstallRequirement"))
					}
					if errText := a.localSkinsUninstallError.Get(); errText != "" {
						ui.Text(errText).Style(danger)
					}
					ui.Row().Style(s.Align(s.Center)).Children(func() {
						ui.Box().Style(s.Grow(1))
						ui.Button(func() string {
							if eligible {
								return a.T("updates.cancel")
							}
							return a.T("common.dismiss")
						}).OnClick(func() { a.cancelLocalSkinsUninstall() })
						ui.Show(func() bool { return eligible }, func() {
							label := a.T("skins.uninstallAction")
							if a.localSkinsUninstallError.Get() != "" {
								label = a.T("skins.uninstallRetry")
							}
							ui.PrimaryButton(label).OnClick(func() { a.uninstallLocalSkinPlugin() })
						})
					})
				})
			})
			ui.Show(func() bool { return a.localSkinsUninstallResult.Get() != nil }, func() {
				ui.Column().Style(s.Gap(currentTheme().Space(2)), s.Width(s.Fill), s.MinWidth(0)).Children(func() {
					ui.Dynamic(func() { a.localSkinsUninstallResultView() })
					ui.Row().Style(s.Align(s.Center)).Children(func() {
						ui.Box().Style(s.Grow(1))
						if result := a.localSkinsUninstallResult.Peek(); result != nil && result.Incomplete {
							ui.Button(a.T("common.dismiss")).OnClick(func() { a.cancelLocalSkinsUninstall() })
							ui.PrimaryButton(a.T("skins.uninstallRetry")).OnClick(func() { a.uninstallLocalSkinPlugin() })
						} else {
							ui.Button(a.T("common.ok")).OnClick(func() { a.localSkinsUninstallOpen.Set(false) })
						}
					})
				})
			})
		})
	})
}
