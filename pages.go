package main

import (
	"sort"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

var (
	githubIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16"><path fill="#000" d="M8 0C3.58 0 0 3.58 0 8c0 3.54 2.29 6.53 5.47 7.59.4.07.55-.17.55-.38 0-.19-.01-.82-.01-1.49-2.01.37-2.53-.49-2.69-.94-.09-.23-.48-.94-.82-1.13-.28-.15-.68-.52-.01-.53.63-.01 1.08.58 1.23.82.72 1.21 1.87.87 2.33.66.07-.52.28-.87.51-1.07-1.78-.2-3.64-.89-3.64-3.95 0-.87.31-1.59.82-2.15-.08-.2-.36-1.02.08-2.12 0 0 .67-.21 2.2.82.64-.18 1.32-.27 2-.27s1.36.09 2 .27c1.53-1.04 2.2-.82 2.2-.82.44 1.1.16 1.92.08 2.12.51.56.82 1.27.82 2.15 0 3.07-1.87 3.75-3.65 3.95.29.25.54.73.54 1.48 0 1.07-.01 1.93-.01 2.2 0 .21.15.46.55.38A8.01 8.01 0 0 0 16 8c0-4.42-3.58-8-8-8Z"/></svg>`))
)

func (a *App) dropKnivesPage() {
	ui.Column().Style(sectionStyle()).Children(func() {
		a.dropKnivesCard()
	})
}

func (a *App) aimCard() {
	ui.Column().Style(cardStyle()).Children(func() {
		a.cardTitle(a.T("pre.aim"), func() string { return a.T("pre.aimDesc") }, func() bool { return a.pendingAim.Get() }, a.aimStatus)
		ui.Segmented(a.aimIdx, a.T("aim.head"), a.T("aim.mixed"), a.T("aim.body")).Label(a.T("pre.aim")).Style(s.Width(280)).Disabled(func() bool { return !a.presets.Get().CfgPresent }).
			OnChange(func() { a.applyAim(a.aimIdx.Peek()) })
	})
}

func (a *App) nadesCard() {
	ui.Column().Style(cardStyle()).Children(func() {
		a.cardTitle(a.T("pre.nades"), func() string { return a.T("pre.nadesDesc") }, func() bool { return a.pendingNades.Get() }, a.nadesStatus)
		ui.Segmented(a.nadesIdx, a.T("nades.max"), a.T("nades.more"), a.T("nades.normal"), a.T("nades.less"), a.T("nades.off")).Label(a.T("pre.nades")).Style(s.Width(380)).Disabled(func() bool { return !a.presets.Get().CfgPresent }).
			OnChange(func() { a.applyNades(a.nadesIdx.Peek()) })
	})
}

func (a *App) teamsCard() {
	if len(teams) == 0 {
		return
	}
	names := make([]string, 0, len(teams))
	byName := map[string]Team{}
	for _, t := range teams {
		names = append(names, t.Name)
		byName[t.Name] = t
	}
	if len(names) == 0 {
		return
	}
	teamName := ui.NewSignal(names[0])
	side := ui.NewSignal(0)
	ui.Column().Style(cardStyle()).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(currentTheme().Space(1.5))).Children(func() {
			ui.Text(a.T("cmd.h.addTeams")).Style(headingStyle())
			infoIcon(func() string { return a.T("pre.teamsDesc") })
		})
		ui.Row().Style(s.Gap(currentTheme().Space(2.5)), s.Wrap(true), s.Align(s.Center)).Children(func() {
			ui.Select(teamName, names).Label(a.T("pre.team")).Style(s.Width(300))
			ui.Segmented(side, "CT", "T").Label(a.T("side.label")).Style(s.Width(120))
			ui.Button(a.T("pre.copyBlock")).OnClick(func() {
				t := byName[teamName.Peek()]
				text := t.CT
				if side.Peek() == 1 {
					text = t.T
				}
				a.copyText(text)
			})
		})
	})
}

func knifeSelected(selected []string, id string) bool {
	for _, s := range selected {
		if s == id {
			return true
		}
	}
	return false
}

func sortKnives(ids []string) []string {
	order := map[string]int{}
	for i, id := range core.KnifeIDs {
		order[id] = i
	}
	sort.SliceStable(ids, func(i, j int) bool { return order[ids[i]] < order[ids[j]] })
	return ids
}

func (a *App) dropKnivesCard() {
	k := a.knives.Peek()
	bind := ui.NewSignal(k.BindKey)
	enabled := ui.NewSignal(k.Enabled)
	selected := ui.NewSignalFunc(append([]string{}, k.Selected...), nil)
	capturing := ui.NewSignal(false)

	ui.Column().Style(cardStyle()).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(currentTheme().Space(2.5))).Children(func() {
			statusDot(a.knivesStatus)
			ui.Text(a.T("pre.dropKnives")).Style(headingStyle())
			infoIcon(func() string { return a.T("pre.dropDesc") })
			ui.Show(func() bool { return len(selected.Get()) > 0 }, func() {
				ui.Text(func() string {
					return a.Tf("pre.selectedCount", map[string]string{"n": strconv.Itoa(len(selected.Get()))})
				}).Style(s.Of(smallStyle(), s.TextColor(s.Palette.TextMuted)))
			})
			ui.Show(func() bool { return a.pendingKnives.Get() }, func() {
				ui.Text(a.T("common.restart")).Style(s.Of(tinyStyle(), s.TextColor(s.Palette.Warning)))
			})
			ui.Box().Style(s.Grow(1))
			ui.Switch(enabled, "").Label(a.T("pre.enabled")).Disabled(func() bool { return !a.knives.Get().CfgPresent }).OnChange(func() {
				a.applyDropKnivesEnabled(enabled.Peek())
			})
		})
		ui.Row().Style(s.Gap(currentTheme().Space(2.5)), s.Align(s.Center)).Children(func() {
			ui.Text(a.T("pre.bindKey"))
			var box ui.Element
			box = ui.Box().Style(s.Dynamic(func() s.Attr {
				t := currentTheme()
				st := s.Of(s.Width(120), s.Height(t.Space(8)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
					s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer))
				if capturing.Get() {
					return s.Of(st, s.BorderColor(s.Palette.Accent), s.Background(s.Palette.SurfaceHover))
				}
				return st
			})).Role(ui.RoleButton).Focusable().Checked(capturing).Label(a.T("pre.bindKey")).OnClick(func() {
				if !a.knives.Get().CfgPresent {
					return
				}
				capturing.Set(true)
				box.Focus()
			}).OnFocus(func(focused bool) {
				if !focused {
					capturing.Set(false)
				}
			}).OnKey(func(ev ui.KeyEvent) bool {
				if !capturing.Peek() {
					return false
				}
				if ev.Key == ui.KeyEscape {
					capturing.Set(false)
					return true
				}
				key := keyFromEvent(ev)
				if key == "" {
					return true
				}
				capturing.Set(false)
				if a.applyDropKnives(key, selected.Peek(), enabled.Peek()) {
					bind.Set(key)
				}
				return true
			})
			box.Children(func() {
				ui.Text(func() string {
					if capturing.Get() {
						return a.T("pre.pressKey")
					}
					if bind.Get() == `\` {
						return `\`
					}
					return bind.Get()
				}).Style(s.Of(smallStyle(), s.TextColor(s.Palette.TextMuted)))
			})
			ui.Show(func() bool { return capturing.Get() }, func() {
				ui.Button(a.T("pre.cancel")).OnClick(func() { capturing.Set(false) })
			})
		})
		ui.Show(func() bool { return len(selected.Get()) == 0 }, func() {
			ui.Text(a.T("pre.noKnives")).Style(s.Of(smallStyle(), s.TextColor(s.Palette.TextMuted)))
		})
		ui.Row().Style(s.Wrap(true), s.Gap(currentTheme().Space(2))).Children(func() {
			for _, id := range core.KnifeIDs {
				knife := id
				ui.Column().Style(s.Dynamic(func() s.Attr {
					st := s.Of(s.Width(156), s.Padding(currentTheme().Space(2.5)), s.Radius(currentTheme().Radius), s.Gap(currentTheme().Space(2)),
						s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Cursor(s.CursorPointer))
					if knifeSelected(selected.Get(), knife) {
						t := currentTheme()
						return s.Of(st, s.BorderWidth(2), s.BorderColor(s.Palette.Accent),
							s.Background(t.Resolve(s.Palette.Accent).Mix(t.Resolve(s.Palette.SurfaceHover), 0.88)))
					}
					return s.Of(st, s.Hover(s.Background(s.Palette.SurfaceHover)))
				})).Role(ui.RoleButton).Focusable().Checked(func() bool { return knifeSelected(selected.Get(), knife) }).Label(knifeNames[knife] + " (" + knife + ")").OnClick(func() {
					if !a.knives.Get().CfgPresent {
						return
					}
					ids := append([]string{}, selected.Peek()...)
					if knifeSelected(ids, knife) {
						next := ids[:0]
						for _, id := range ids {
							if id != knife {
								next = append(next, id)
							}
						}
						ids = next
					} else {
						ids = append(ids, knife)
					}
					ids = sortKnives(ids)
					selected.Set(ids)
					a.applyDropKnives(bind.Peek(), ids, enabled.Peek())
				}).Children(func() {
					ui.Box().Style(s.Of(s.Width(s.Fill), s.AspectRatio(4.0/3), s.Padding(currentTheme().Space(1.5)), s.Radius(currentTheme().Radius),
						s.Background(s.Palette.SurfaceHover), s.Align(s.Center), s.Justify(s.Center))).Children(func() {
						ui.Image(knifeBitmaps[knife]).Fit(ui.Contain).Style(s.Width(s.Fill), s.Height(s.Fill))
						ui.Show(func() bool { return knifeSelected(selected.Get(), knife) }, func() {
							ui.Box().Style(s.Of(s.Position(s.Absolute), s.Top(6), s.Right(6), s.Width(20), s.Height(20), s.Radius(10),
								s.Background(s.Palette.Accent), s.Align(s.Center), s.Justify(s.Center))).Children(func() {
								ui.Text("✓").Style(s.Of(smallStyle(), s.FontWeight(s.Bold), s.TextColor(s.Palette.AccentText)))
							})
						})
					})
					ui.Column().Style(s.Gap(currentTheme().Space(0.5))).Children(func() {
						ui.Text(knifeNames[knife]).Style(s.Of(s.FontWeight(s.Semibold), s.NoWrap(true)))
						ui.Text(knife).Style(s.Of(tinyStyle(), s.TextColor(s.Palette.TextMuted)))
					})
				})
			}
		})
	})
}

func (a *App) botItemRow(label, key string, sig *ui.Signal[bool]) {
	pending := a.pendingBot[key]
	ui.Row().Style(rowStyle()).Children(func() {
		statusDot(func() string {
			if key == "skins" {
				if a.csgo.Get() == "" {
					return "off"
				}
				if !a.items.Get().SkinsAvailable {
					return "red"
				}
			} else if !a.items.Get().CfgPresent {
				return "red"
			}
			if pending != nil && pending.Get() && a.items.Get().CS2Running {
				return "yellow"
			}
			return "green"
		})
		ui.Column().Style(s.Grow(1)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(currentTheme().Space(1))).Children(func() {
				ui.Text(label)
				infoIcon(func() string {
					if key == "skins" {
						return "FollowCS2ServerGuidelines = " + strconv.FormatBool(!a.items.Get().Skins)
					}
					return "bot_randomizer " + "github.com/ed0ard/CS2-Bot-Randomizer" + " " + key
				})
			})
		})
		ui.Checkbox(sig, "").Label(label).Disabled(func() bool {
			if key == "skins" {
				return a.csgo.Get() == "" || !a.items.Get().SkinsAvailable
			}
			return !a.items.Get().CfgPresent
		}).OnChange(func() {
			a.applyBotItem(key, sig.Peek())
		})
	})
}

func (a *App) itemsPage() {
	ui.Column().Style(cardStyle()).Children(func() {
		a.cardTitle(a.T("bi.title"), func() string { return a.T("bi.desc") }, func() bool { return a.pendingItems.Get() }, a.itemsStatus)
		a.botItemRow(a.T("bi.skins"), "skins", a.skins)
		a.botItemRow(a.T("bi.profiles"), "profiles", a.profiles)
		a.botItemRow(a.T("bi.agents"), "agents", a.agents)
		a.botItemRow(a.T("bi.music"), "music", a.music)
		a.botItemRow(a.T("bi.weapons"), "weapons", a.weapons)
		a.botItemRow(a.T("bi.knives"), "knives", a.knivesItem)
		a.botItemRow(a.T("bi.gloves"), "gloves", a.gloves)
		a.botItemRow(a.T("bi.stickers"), "stickers", a.stickers)
		a.botItemRow(a.T("bi.charms"), "charms", a.charms)
	})
}

func (a *App) ruleRow(label, key string, sig *ui.Signal[bool]) {
	ui.Row().Style(rowStyle()).Children(func() {
		ui.Text(label).Style(s.Grow(1))
		ui.Checkbox(sig, "").Label(label).Disabled(func() bool { return !a.rules.Get().CfgPresent }).OnChange(func() { a.applyRule(key, sig.Peek()) })
	})
}

func (a *App) rulesPage() {
	ui.Column().Style(sectionStyle()).Children(func() {
		ui.Column().Style(cardStyle()).Children(func() {
			a.cardTitle(a.T("rules.game"), func() string { return a.T("rules.desc") }, func() bool { return a.pendingRules.Get() }, a.rulesStatus)
			a.ruleRow(a.T("rules.overtime"), "overtime", a.ruleOvertime)
			a.ruleRow(a.T("rules.friendly"), "friendly_fire", a.ruleFriendly)
			a.ruleRow(a.T("rules.boosting"), "boosting", a.ruleBoosting)
			a.ruleRow(a.T("rules.bhop"), "bhop", a.ruleBhop)
		})
		ui.Column().Style(cardStyle()).Children(func() {
			ui.Text(a.T("rules.numbers")).Style(headingStyle())
			ui.Row().Style(rowStyle()).Children(func() {
				ui.Row().Style(s.Grow(1), s.Align(s.Center), s.Gap(currentTheme().Space(1.5))).Children(func() {
					ui.Text(a.T("rules.c4"))
					infoIcon(func() string { return a.T("rules.c4hint") })
				})
				ui.TextInput(a.c4Text).InputMethod(false).OnSubmit(func() { a.applyC4() }).OnFocusLeave(func() { a.applyC4() }).Label(a.T("rules.c4")).Style(s.Width(100)).Disabled(func() bool { return !a.rules.Get().CfgPresent })
			})
			ui.Row().Style(rowStyle()).Children(func() {
				ui.Row().Style(s.Grow(1), s.Align(s.Center), s.Gap(currentTheme().Space(1.5))).Children(func() {
					ui.Text(a.T("rules.molotov"))
					infoIcon(func() string { return a.T("rules.molotovhint") })
				})
				ui.TextInput(a.molotovText).InputMethod(false).OnSubmit(func() { a.applyMolotov() }).OnFocusLeave(func() { a.applyMolotov() }).Label(a.T("rules.molotov")).Style(s.Width(100)).Disabled(func() bool { return !a.rules.Get().CfgPresent })
			})
		})
		ui.Button(a.T("rules.reset")).Disabled(func() bool { return !a.rules.Get().CfgPresent }).OnClick(func() { a.resetRules() })
	})
}

func (a *App) resetRules() {
	csgo := a.csgoPath()
	if csgo == "" {
		return
	}
	if err := core.ResetRules(csgo); err != nil {
		a.fail(err)
		return
	}
	a.refresh(true)
	a.saveConfig()
	a.toast(a.T("toast.rulesReset"))
}

func (a *App) settingsPage() {
	a.refreshPreInstallFileBackups()
	muted := s.Of(smallStyle(), s.TextColor(s.Palette.TextMuted))
	ui.Column().Style(sectionStyle()).Children(func() {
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
		ui.Column().Style(cardStyle()).Children(func() {
			ui.Text(a.T("settings.language")).Style(headingStyle())
			ui.SelectNamed(a.language, languageCodes(), languageNative).Label(a.T("settings.language")).Style(s.Width(240)).OnChange(func() {
				a.setLanguage(a.language.Peek())
			})
		})
		ui.Column().Style(cardStyle()).Children(func() {
			ui.Text(a.T("settings.appearance")).Style(headingStyle())
			ui.Segmented(a.appearance, a.T("appearance.system"), a.T("appearance.light"), a.T("appearance.dark")).
				FillEqually().Label(a.T("settings.appearance")).Style(s.Width(320)).OnChange(func() {
				a.setAppearance()
			})
		})
		ui.Column().Style(cardStyle()).Children(func() {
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
					ui.Text(func() string { return a.upstreamInstalledLabel() }).Style(muted)
					ui.Text(func() string { return a.upstreamVerifiedLabel() }).Style(muted)
					ui.Show(func() bool { return a.upstreamPlatformLabel() != "" }, func() {
						ui.Text(func() string { return a.upstreamPlatformLabel() }).Style(muted)
					})
				})
				ui.Row().Style(s.Gap(currentTheme().Space(2)), s.Align(s.Center)).Children(func() {
					ui.Show(func() bool { return a.upstreamActionEntry() != nil }, func() {
						ui.Button(func() string { return a.upstreamActionLabel() }).OnClick(func() { a.openUpstreamInstall(a.upstreamActionEntry()) })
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
			})
			ui.Column().Style(s.Gap(currentTheme().Space(1.5))).Children(func() {
				ui.Text(a.T("settings.devs")).Style(headingStyle())
				ui.Text(strings.Join(devs, " · ")).Style(s.TextColor(s.Palette.TextMuted))
			})
		})
	})
}

func (a *App) commandsPage() {
	ui.Column().Style(sectionStyle()).Children(func() {
		a.quickCommandsCard()
		a.botManagementCard()
		a.teamsCard()
		a.coordinatedBuyCard()
		a.commandCard("cmd.h.aimStyle", headerAimStyle)
		a.commandCard("cmd.h.nadeThrowing", headerNadeThrowing)
	})
}

func (a *App) quickCommandsCard() {
	ui.Column().Style(cardStyle()).Children(func() {
		a.quickCommandRow("cmd.h.gameMode", commandSectionLines(headerGameMode))
		a.quickCommandRow("cmd.h.connection", commandSectionLines(headerConnection))
		a.quickCommandRow("cmd.h.restart", []string{"mp_restartgame 1"})
	})
}

func (a *App) quickCommandRow(labelKey string, commands []string) {
	ui.Row().Style(s.Gap(currentTheme().Space(2)), s.Align(s.Center)).Children(func() {
		ui.Text(a.T(labelKey)).Style(s.Of(s.Width(140), s.FontWeight(s.Semibold)))
		for _, cmd := range commands {
			a.copyCommandButton(cmd)
		}
	})
}

func (a *App) commandCard(titleKey, sectionTitle string) {
	ui.Column().Style(cardStyle()).Children(func() {
		ui.Text(a.T(titleKey)).Style(headingStyle())
		ui.Row().Style(s.Gap(currentTheme().Space(2)), s.Wrap(true), s.Align(s.Center)).Children(func() {
			for _, cmd := range commandSectionLines(sectionTitle) {
				a.copyCommandButton(cmd)
			}
		})
	})
}

func (a *App) copyCommandButton(command string) ui.Element {
	return ui.Button(command).OnClick(func() { a.copyText(command) })
}

func (a *App) commandInput(hintKey string, numeric bool) *ui.Signal[string] {
	value := ui.NewSignal("")
	input := ui.TextInput(value)
	if numeric {
		input.InputMethod(false)
		input.OnChange(func() {
			raw := value.Peek()
			filtered := strings.Map(func(r rune) rune {
				if r >= '0' && r <= '9' {
					return r
				}
				return -1
			}, raw)
			if filtered != raw {
				value.Set(filtered)
			}
		})
	}
	input.Placeholder(a.T(hintKey)).Label(a.T(hintKey)).Style(s.Width(220))
	return value
}

func (a *App) parameterizedCommand(command, hintKey string, numeric bool) {
	ui.Row().Style(s.Gap(currentTheme().Space(2)), s.Align(s.Center)).Children(func() {
		value := a.commandInput(hintKey, numeric)
		ui.Button(command).Disabled(func() bool { return strings.TrimSpace(value.Get()) == "" }).OnClick(func() {
			text := strings.TrimSpace(value.Peek())
			if text == "" {
				return
			}
			a.copyText(command + " " + text)
		})
	})
}

func (a *App) splitParameterizedCommand(command, hintKey string, variants []string) {
	ui.Row().Style(s.Gap(currentTheme().Space(2)), s.Align(s.Center)).Children(func() {
		value := a.commandInput(hintKey, false)
		parts := ui.SplitButton(command)
		parts.Button.Disabled(func() bool { return strings.TrimSpace(value.Get()) == "" }).OnClick(func() {
			text := strings.TrimSpace(value.Peek())
			if text == "" {
				return
			}
			a.copyText(command + " " + text)
		})
		parts.Arrow.Label(strings.Join(variants, " / ")).PopoverMenuButton(func(m *ui.Menu) {
			for _, variant := range variants {
				variant := variant
				m.Item(variant).OnClick(func() { a.copyText(variant) })
			}
		})
	})
}

func botCommandVariants(lines []string, command string) []string {
	var variants []string
	for _, line := range lines {
		if line != command && strings.HasPrefix(line, command) {
			variants = append(variants, line)
		}
	}
	return variants
}

func (a *App) botManagementCard() {
	ui.Column().Style(cardStyle()).Children(func() {
		ui.Text(a.T("cmd.h.botManagement")).Style(headingStyle())
		ui.Column().Style(s.Gap(currentTheme().Space(2))).Children(func() {
			lines := commandSectionLines(headerBotManagement)
			a.splitParameterizedCommand("bot_kick", "cmd.hint.botName", botCommandVariants(lines, "bot_kick"))
			a.splitParameterizedCommand("bot_add", "cmd.hint.botName", botCommandVariants(lines, "bot_add"))
			a.parameterizedCommand("bot_quota", "cmd.hint.number", true)
		})
	})
}

func (a *App) coordinatedBuyCard() {
	weapons := []string{}
	botBuy := false
	for _, line := range commandSectionLines(headerCoordinatedBuy) {
		if line == "bot_buy" {
			botBuy = true
			continue
		}
		weapons = append(weapons, line)
	}
	initial := ""
	if len(weapons) > 0 {
		initial = weapons[0]
	}
	weapon := ui.NewSignal(initial)
	ui.Column().Style(cardStyle()).Children(func() {
		ui.Text(a.T("cmd.h.coordinatedBuy")).Style(headingStyle())
		if len(weapons) > 0 {
			ui.Row().Style(s.Gap(currentTheme().Space(2)), s.Align(s.Center)).Children(func() {
				ui.Select(weapon, weapons).Label(a.T("cmd.h.coordinatedBuy")).Style(s.Width(220))
				if botBuy {
					ui.Button("bot_buy").OnClick(func() {
						a.copyText("bot_buy " + weapon.Peek())
					})
				}
			})
		}
	})
}

func (a *App) copyText(text string) {
	if text == "" {
		return
	}
	ui.Current().WriteClipboardThen(text, func(err error) {
		if err != nil {
			a.toast(a.T("common.copyFailed"))
			return
		}
		a.toast(a.T("common.copied"))
	})
}

var namedKeyBinds = map[ui.Key]string{
	ui.KeyBackslash:    `\`,
	ui.KeySpace:        "space",
	ui.KeyEnter:        "enter",
	ui.KeyTab:          "tab",
	ui.KeyEscape:       "escape",
	ui.KeyBackspace:    "backspace",
	ui.KeySemicolon:    "semicolon",
	ui.KeyQuote:        "'",
	ui.KeyComma:        ",",
	ui.KeyPeriod:       ".",
	ui.KeySlash:        "/",
	ui.KeyMinus:        "-",
	ui.KeyEqual:        "=",
	ui.KeyBracketLeft:  "[",
	ui.KeyBracketRight: "]",
	ui.KeyBackquote:    "`",
	ui.KeyUp:           "uparrow",
	ui.KeyDown:         "downarrow",
	ui.KeyLeft:         "leftarrow",
	ui.KeyRight:        "rightarrow",
	ui.KeyInsert:       "ins",
	ui.KeyDelete:       "del",
	ui.KeyHome:         "home",
	ui.KeyEnd:          "end",
	ui.KeyPageUp:       "pgup",
	ui.KeyPageDown:     "pgdn",
}

var codeKeyBinds = map[ui.KeyCode]string{
	ui.CodeNumpad0:      "kp_0",
	ui.CodeNumpad1:      "kp_1",
	ui.CodeNumpad2:      "kp_2",
	ui.CodeNumpad3:      "kp_3",
	ui.CodeNumpad4:      "kp_4",
	ui.CodeNumpad5:      "kp_5",
	ui.CodeNumpad6:      "kp_6",
	ui.CodeNumpad7:      "kp_7",
	ui.CodeNumpad8:      "kp_8",
	ui.CodeNumpad9:      "kp_9",
	ui.CodeNumpadEnter:  "kp_enter",
	ui.CodeShiftLeft:    "shift",
	ui.CodeShiftRight:   "rshift",
	ui.CodeControlLeft:  "ctrl",
	ui.CodeControlRight: "rctrl",
	ui.CodeAltLeft:      "alt",
	ui.CodeAltRight:     "ralt",
	ui.CodeCapsLock:     "capslock",
}

func keyFromEvent(ev ui.KeyEvent) string {
	k := ev.Key
	if ev.Physical != ui.KeyUnknown {
		k = ev.Physical
	}
	switch {
	case k >= ui.KeyA && k <= ui.KeyZ:
		return string(rune('a' + k - ui.KeyA))
	case k >= ui.Key0 && k <= ui.Key9:
		return string(rune('0' + k - ui.Key0))
	case k >= ui.KeyF1 && k <= ui.KeyF12:
		return "f" + itoa(int(k-ui.KeyF1)+1)
	}
	if bind, ok := namedKeyBinds[k]; ok {
		return bind
	}
	return codeKeyBinds[ev.Code]
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [4]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
