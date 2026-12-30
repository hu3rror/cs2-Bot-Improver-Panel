package main

import (
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

func (a *App) settingsGeneralCard() {
	muted := s.Of(smallStyle(), s.TextColor(s.Palette.TextMuted))
	ui.Column().Style(cardStyle()).Children(func() {
		ui.Text(a.T("settings.groupGeneral")).Style(headingStyle())
		ui.Row().Style(s.Gap(currentTheme().Space(4)), s.Wrap(true)).Children(func() {
			ui.Column().Style(s.Gap(currentTheme().Space(1.5))).Children(func() {
				ui.Text(a.T("settings.language")).Style(muted)
				ui.SelectNamed(a.language, languageCodes(), languageNative).Label(a.T("settings.language")).Style(s.Width(240)).OnChange(func() {
					a.setLanguage(a.language.Peek())
				})
			})
			ui.Column().Style(s.Gap(currentTheme().Space(1.5))).Children(func() {
				ui.Text(a.T("settings.appearance")).Style(muted)
				ui.Segmented(a.appearance, a.T("appearance.system"), a.T("appearance.light"), a.T("appearance.dark")).
					FillEqually().Label(a.T("settings.appearance")).Style(s.Width(320)).OnChange(func() {
					a.setAppearance()
				})
			})
		})
	})
}

func (a *App) settingsInstallationCard() {
	ui.Column().Style(cardStyle()).Children(func() {
		ui.Text(a.T("settings.install")).Style(headingStyle())
		ui.Text(func() string {
			path := a.csgo.Get()
			if path == "" {
				return a.T("settings.noFolder")
			}
			return path
		})
		ui.Row().Style(s.Gap(currentTheme().Space(2))).Children(func() {
			ui.Button(a.T("settings.choose")).OnClick(func() { a.chooseDirectory() })
			ui.Button(a.T("settings.open")).Disabled(func() bool { return !a.dirValid(a.csgo.Get()) }).OnClick(func() { a.openDirectory() })
		})
		ui.Dynamic(func() {
			d := a.dir.Get()
			selected := a.csgo.Get()
			alternatives := make([]string, 0, len(d.Candidates))
			for _, candidate := range d.Candidates {
				if selected == "" || !core.SamePath(candidate, selected) {
					alternatives = append(alternatives, candidate)
				}
			}
			if len(alternatives) == 0 {
				return
			}
			if len(d.Candidates) > 1 {
				ui.Text(a.T("dir.candidates")).Style(s.Of(smallStyle(), s.FontWeight(s.Semibold)))
			}
			for _, candidate := range alternatives {
				candidate := candidate
				ui.Button(candidate).Style(s.Width(s.Fill)).OnClick(func() { a.setDirectory(candidate) })
			}
		})
	})
}

func (a *App) settingsMaintenanceCard() {
	muted := s.Of(smallStyle(), s.TextColor(s.Palette.TextMuted))
	ui.Column().Style(cardStyle()).Children(func() {
		ui.Text(a.T("settings.groupMaintenance")).Style(headingStyle())
		ui.Row().Style(s.Align(s.Center), s.Gap(currentTheme().Space(2))).Children(func() {
			statusDot(a.patchStatus)
			ui.Text(func() string { return a.patchHint() })
			ui.Box().Style(s.Grow(1))
			ui.Button(a.T("patch.title")).OnClick(func() { a.patchOpen.Set(true) })
		})
		ui.Dynamic(func() {
			ui.Text(func() string { return a.upstreamInstalledLabel() }).Style(muted)
			ui.Text(func() string { return a.upstreamVerifiedLabel() }).Style(muted)
			if platform := a.upstreamPlatformLabel(); platform != "" {
				ui.Text(platform).Style(muted)
			}
		})
		ui.Row().Style(s.Gap(currentTheme().Space(2)), s.Align(s.Center)).Children(func() {
			ui.Show(func() bool { return a.upstreamActionEntry() != nil }, func() {
				ui.PrimaryButton(func() string { return a.upstreamActionLabel() }).OnClick(func() { a.openUpstreamInstall(a.upstreamActionEntry()) })
			})
			ui.Show(func() bool { return a.upstreamUninstallCheck.Get().ManifestOwned }, func() {
				ui.Button(a.T("upstream.uninstall")).Disabled(func() bool { return a.uninstallingUpstream.Get() }).OnClick(func() { a.openUpstreamUninstall() })
			})
			ui.Show(func() bool {
				return a.upstreamAdoptionCheck.Get().LegacyDetected && !a.upstreamAdoptionCheck.Get().ManifestOwned
			}, func() {
				ui.Button(a.T("upstream.adopt")).Disabled(func() bool { return a.adoptingUpstream.Get() || a.uninstallingUpstream.Get() }).OnClick(func() { a.openUpstreamAdoption() })
			})
			ui.Show(func() bool { return a.upstreamHasUpdate.Get() && a.upstreamTag.Get() != "" }, func() {
				ui.Button(a.T("updates.open")).OnClick(func() { a.openUpstreamRelease() })
			})
		})
		ui.Column().Style(s.Gap(currentTheme().Space(1))).Children(func() {
			ui.Text(a.T("settings.preInstallFileBackups")).Style(headingStyle())
			ui.Dynamic(func() {
				backups := a.preInstallFileBackups.Get()
				ui.Text(a.Tf("settings.preInstallFileBackupsCount", map[string]string{"count": strconv.Itoa(backups.Count)}))
				if backups.Latest != "" {
					ui.Text(a.Tf("settings.preInstallFileBackupsLatest", map[string]string{"name": backups.Latest}))
				} else {
					ui.Text(a.T("settings.preInstallFileBackupsEmpty")).Style(muted)
				}
				ui.Button(a.T("settings.preInstallFileBackupsOpen")).Disabled(func() bool { return backups.Count == 0 || backups.Dir == "" }).OnClick(func() { a.openPreInstallFileBackupDirectory() })
			})
		})
	})
}

func (a *App) settingsAboutCard() {
	muted := s.Of(smallStyle(), s.TextColor(s.Palette.TextMuted))
	ui.Column().Style(cardStyle()).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(currentTheme().Space(3))).Children(func() {
			ui.Text(a.T("settings.about")).Style(headingStyle())
			ui.Box().Style(s.Grow(1))
			ui.Button(func() string {
				if a.updateState.Get() == updateCheckRunning {
					return a.T("updates.checking")
				}
				return a.T("updates.check")
			}).Disabled(func() bool { return a.panelUpdateManaged() || a.updateState.Get() == updateCheckRunning }).OnClick(func() { a.startUpdateCheck() })
		})
		ui.Row().Style(rowStyle()).Children(func() {
			ui.Column().Style(s.Gap(currentTheme().Space(0.5)), s.Grow(1)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(currentTheme().Space(1))).Children(func() {
					ui.Text(appName).Style(s.FontWeight(s.Semibold))
					infoIcon(func() string { return a.T("settings.aboutText") })
				})
				ui.Row().Style(s.Align(s.Center), s.Gap(currentTheme().Space(1.5))).Children(func() {
					ui.Text(a.Tf("settings.version", map[string]string{"v": a.version()})).Style(muted)
					ui.Box().Style(s.Of(s.Width(16), s.Height(16), s.AlignSelf(s.Center), s.Cursor(s.CursorPointer),
						s.TextColor(s.Palette.TextMuted), s.Hover(s.TextColor(s.Palette.Accent)))).
						Role(ui.RoleLink).Focusable().Label(a.T("settings.panelRepo")).Tooltip(a.T("settings.panelRepo")).OnClick(func() {
						ui.Current().OpenURL(panelRepoURL)
					}).Children(func() {
						ui.Icon(githubIcon).Style(s.Width(16), s.Height(16))
					})
				})
				ui.Show(func() bool { return a.updateState.Get() == updateCheckUpToDate && !a.panelUpdateManaged() }, func() {
					ui.Text(a.T("updates.upToDate")).Style(muted)
				})
				ui.Show(func() bool { return a.updateState.Get() == updateCheckFailed }, func() {
					ui.Text(a.T("updates.checkFailed")).Style(s.Of(smallStyle(), s.TextColor(s.Palette.Danger)))
				})
			})
			ui.Show(func() bool { return a.panelUpdateManaged() }, func() {
				ui.Text(a.T("updates.managed")).Style(muted)
			})
			ui.Show(func() bool {
				return a.updateState.Get() == updateCheckAvailable && a.updateInfo.Get() != nil && !a.panelUpdateManaged()
			}, func() {
				ui.Button(func() string { return a.updateButtonLabel() }).OnClick(func() { a.updateOpen.Set(true) })
			})
		})
		ui.Row().Style(rowStyle()).Children(func() {
			ui.Column().Style(s.Gap(currentTheme().Space(0.5)), s.Grow(1)).Children(func() {
				ui.Text(upstreamRepoSlug).Style(s.FontWeight(s.Semibold))
				ui.Row().Style(s.Align(s.Center), s.Gap(currentTheme().Space(1.5))).Children(func() {
					ui.Show(func() bool { return a.upstreamTag.Get() != "" }, func() {
						ui.Text(func() string {
							return a.Tf("settings.version", map[string]string{"v": a.upstreamTag.Get()})
						}).Style(muted)
					})
					ui.Box().Style(s.Of(s.Width(16), s.Height(16), s.AlignSelf(s.Center), s.Cursor(s.CursorPointer),
						s.TextColor(s.Palette.TextMuted), s.Hover(s.TextColor(s.Palette.Accent)))).
						Role(ui.RoleLink).Focusable().Label(a.T("settings.upstreamRepo")).Tooltip(a.T("settings.upstreamRepo")).OnClick(func() {
						ui.Current().OpenURL(projectURL)
					}).Children(func() {
						ui.Icon(githubIcon).Style(s.Width(16), s.Height(16))
					})
				})
			})
		})
		ui.Column().Style(s.Gap(currentTheme().Space(1.5))).Children(func() {
			ui.Text(a.T("settings.devs")).Style(headingStyle())
			ui.Text(strings.Join(devs, " · ")).Style(s.TextColor(s.Palette.TextMuted))
		})
	})
}
