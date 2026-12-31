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
			ui.Segmented(side, a.T("team.ct"), a.T("team.t")).Label(a.T("side.label")).Style(s.Width(120))
			ui.Button(a.T("pre.copyBlock")).OnClick(func() {
				t := byName[teamName.Peek()]
				text := t.CT
				if side.Peek() == 1 {
					text = t.T
				}
				a.copyConsoleText(text)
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

func (a *App) knifeName(id string) string {
	return a.T("knife." + id)
}

func (a *App) visibleKnifeIDs(query string) []string {
	query = strings.ToLower(strings.TrimSpace(query))
	ids := make([]string, 0, len(core.KnifeIDs))
	for _, id := range core.KnifeIDs {
		if query == "" || strings.Contains(strings.ToLower(a.knifeName(id)), query) || strings.Contains(strings.ToLower(knifeNames[id]), query) || strings.Contains(id, query) {
			ids = append(ids, id)
		}
	}
	return ids
}

func (a *App) dropKnivesCard() {
	k := a.knives.Peek()
	bind := ui.NewSignal(k.BindKey)
	enabled := ui.NewSignal(k.Enabled)
	selected := ui.NewSignalFunc(append([]string{}, k.Selected...), nil)
	capturing := ui.NewSignal(false)
	muted := s.Of(smallStyle(), s.TextColor(s.Palette.TextMuted))

	applySelection := func(ids []string) {
		ids = sortKnives(append([]string{}, ids...))
		selected.Set(ids)
		a.applyDropKnives(bind.Peek(), ids, enabled.Peek())
	}

	ui.Column().Style(cardStyle()).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(currentTheme().Space(2.5))).Children(func() {
			statusDot(a.knivesStatus)
			ui.Text(a.T("pre.dropKnives")).Style(headingStyle())
			infoIcon(func() string { return a.T("knives.info") })
			ui.Show(func() bool { return len(selected.Get()) > 0 }, func() {
				ui.Text(func() string {
					return a.Tf("pre.selectedCount", map[string]string{"n": strconv.Itoa(len(selected.Get()))})
				}).Style(muted)
			})
			ui.Show(func() bool { return a.pendingKnives.Get() }, func() {
				ui.Text(a.T("common.restart")).Style(s.Of(tinyStyle(), s.TextColor(s.Palette.Warning)))
			})
			ui.Box().Style(s.Grow(1))
			ui.Switch(enabled, "").Label(a.T("pre.enabled")).Disabled(func() bool { return !a.knives.Get().CfgPresent }).OnChange(func() {
				a.applyDropKnivesEnabled(enabled.Peek())
			})
		})
		ui.Row().Style(s.Gap(currentTheme().Space(2.5)), s.Align(s.Center), s.Wrap(true)).Children(func() {
			ui.Text(a.T("knives.triggerKey"))
			var box ui.Element
			box = ui.Box().Style(s.Dynamic(func() s.Attr {
				t := currentTheme()
				st := s.Of(s.Width(120), s.Height(t.Space(8)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
					s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer))
				if capturing.Get() {
					return s.Of(st, s.BorderColor(s.Palette.Accent), s.Background(s.Palette.SurfaceHover))
				}
				return st
			})).Role(ui.RoleButton).Focusable().Checked(capturing).Label(a.T("knives.triggerKey")).OnClick(func() {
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
					return bind.Get()
				}).Style(muted)
			})
			ui.Show(func() bool { return capturing.Get() }, func() {
				ui.Button(a.T("pre.cancel")).OnClick(func() { capturing.Set(false) })
			})
		})
		ui.Row().Style(s.Gap(currentTheme().Space(2)), s.Align(s.Center)).Children(func() {
			ui.TextInput(a.knifeSearch).Label(a.T("knives.searchPlaceholder")).Placeholder(a.T("knives.searchPlaceholder")).Style(s.Grow(1))
			ui.Button(a.T("knives.clear")).Disabled(func() bool { return len(selected.Get()) == 0 }).OnClick(func() {
				applySelection(nil)
			})
			ui.Button(a.T("knives.selectAll")).Disabled(func() bool {
				visible := a.visibleKnifeIDs(a.knifeSearch.Get())
				if len(visible) == 0 {
					return true
				}
				return len(selected.Get()) >= len(visible) && allKnivesSelected(selected.Get(), visible)
			}).OnClick(func() {
				ids := append([]string{}, selected.Peek()...)
				for _, id := range a.visibleKnifeIDs(a.knifeSearch.Peek()) {
					if !knifeSelected(ids, id) {
						ids = append(ids, id)
					}
				}
				applySelection(ids)
			})
		})
		ui.Show(func() bool { return len(selected.Get()) == 0 }, func() {
			ui.Text(a.T("pre.noKnives")).Style(muted)
		})
		ui.Dynamic(func() {
			visible := a.visibleKnifeIDs(a.knifeSearch.Get())
			if len(visible) == 0 {
				ui.Text(a.T("knives.noMatches")).Style(muted)
				return
			}
			ui.Row().Style(s.Wrap(true), s.Gap(currentTheme().Space(2))).Children(func() {
				for _, id := range visible {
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
					})).Role(ui.RoleButton).Focusable().Checked(func() bool { return knifeSelected(selected.Get(), knife) }).Label(a.knifeName(knife) + " (" + knife + ")").OnClick(func() {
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
						applySelection(ids)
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
							ui.Text(a.knifeName(knife)).Style(s.Of(s.FontWeight(s.Semibold), s.NoWrap(true)))
						})
					})
				}
			})
		})
	})
}

func allKnivesSelected(selected, visible []string) bool {
	for _, id := range visible {
		if !knifeSelected(selected, id) {
			return false
		}
	}
	return true
}

func (a *App) botItemRow(label, key string, sig *ui.Signal[bool]) {
	pending := a.pendingBot[key]
	descKey := "bi." + key + "Desc"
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
		ui.Column().Style(s.Gap(currentTheme().Space(0.75)), s.Grow(1)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(currentTheme().Space(1))).Children(func() {
				ui.Text(label)
				infoIcon(func() string { return a.T(descKey) })
			})
			ui.Text(func() string {
				if sig.Get() {
					return a.T("bi.on")
				}
				return a.T("bi.off")
			}).Style(s.Of(smallStyle(), s.TextColor(s.Palette.TextMuted)))
		})
		ui.Checkbox(sig, "").Label(label).Disabled(func() bool {
			if key == "skins" {
				return a.csgo.Get() == "" || !a.items.Get().SkinsAvailable
			}
			return !a.items.Get().CfgPresent
		}).OnChange(func() {
			if key == "skins" && sig.Peek() {
				sig.Set(false)
				a.botSkinsConfirmOpen.Set(true)
				return
			}
			a.applyBotItem(key, sig.Peek())
		})
	})
}

func (a *App) itemsPage() {
	ui.Column().Style(cardStyle()).Children(func() {
		a.cardTitle(a.T("bi.title"), func() string { return a.T("bi.advanced") }, func() bool { return a.pendingItems.Get() }, a.itemsStatus)
		a.botItemRow(a.T("bi.skins"), "skins", a.skins)
		a.botItemRow(a.T("bi.profiles"), "profiles", a.profiles)
		a.botItemRow(a.T("bi.agents"), "agents", a.agents)
		a.botItemRow(a.T("bi.music"), "music", a.music)
		a.botItemRow(a.T("bi.weapons"), "weapons", a.weapons)
		a.botItemRow(a.T("bi.knives"), "knives", a.knivesItem)
		a.botItemRow(a.T("bi.gloves"), "gloves", a.gloves)
		a.botItemRow(a.T("bi.stickers"), "stickers", a.stickers)
		a.botItemRow(a.T("bi.charms"), "charms", a.charms)
		ui.Dynamic(func() {
			if a.items.Get().Skins {
				ui.Text(a.T("bi.guidelinesOff")).Style(s.Of(smallStyle(), s.TextColor(s.Palette.Warning)))
			}
		})
	})
}

func (a *App) ruleRow(label, desc, key string, sig *ui.Signal[bool]) {
	ui.Row().Style(rowStyle()).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(currentTheme().Space(1.5)), s.Grow(1)).Children(func() {
			ui.Text(label)
			infoIcon(func() string { return desc })
		})
		ui.Checkbox(sig, "").Label(label).Disabled(func() bool { return !a.rules.Get().CfgPresent }).OnChange(func() { a.applyRule(key, sig.Peek()) })
	})
}

func (a *App) rulesPage() {
	ui.Column().Style(sectionStyle()).Children(func() {
		ui.Column().Style(cardStyle()).Children(func() {
			a.cardTitle(a.T("rules.game"), func() string { return a.T("rules.desc") }, func() bool { return a.pendingRules.Get() }, a.rulesStatus)
			a.ruleRow(a.T("rules.overtime"), a.T("rules.overtimeDesc"), "overtime", a.ruleOvertime)
			a.ruleRow(a.T("rules.friendly"), a.T("rules.friendlyDesc"), "friendly_fire", a.ruleFriendly)
			a.ruleRow(a.T("rules.boosting"), a.T("rules.boostingDesc"), "boosting", a.ruleBoosting)
			a.ruleRow(a.T("rules.bhop"), a.T("rules.bhopDesc"), "bhop", a.ruleBhop)
		})
		ui.Column().Style(cardStyle()).Children(func() {
			ui.Text(a.T("rules.numbers")).Style(headingStyle())
			ui.Column().Style(s.Of(s.Gap(currentTheme().Space(1)))).Children(func() {
				ui.Row().Style(rowStyle()).Children(func() {
					ui.Row().Style(s.Align(s.Center), s.Gap(currentTheme().Space(1.5)), s.Grow(1)).Children(func() {
						ui.Text(a.T("rules.c4Label"))
						infoIcon(func() string { return a.T("rules.c4hint") })
					})
					ui.TextInput(a.c4Text).InputMethod(false).OnSubmit(func() { a.applyC4() }).OnFocusLeave(func() { a.applyC4() }).Label(a.T("rules.c4")).Style(s.Width(100)).Disabled(func() bool { return !a.rules.Get().CfgPresent })
				})
			})
			ui.Column().Style(s.Of(s.Gap(currentTheme().Space(1)))).Children(func() {
				ui.Row().Style(rowStyle()).Children(func() {
					ui.Row().Style(s.Align(s.Center), s.Gap(currentTheme().Space(1.5)), s.Grow(1)).Children(func() {
						ui.Text(a.T("rules.molotovLabel"))
						infoIcon(func() string { return a.T("rules.molotovhint") })
					})
					ui.TextInput(a.molotovText).InputMethod(false).OnSubmit(func() { a.applyMolotov() }).OnFocusLeave(func() { a.applyMolotov() }).Label(a.T("rules.molotov")).Style(s.Width(100)).Disabled(func() bool { return !a.rules.Get().CfgPresent })
				})
			})
		})
		ui.Button(a.T("rules.reset")).Disabled(func() bool { return !a.rules.Get().CfgPresent }).OnClick(func() { a.rulesResetOpen.Set(true) })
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
	ui.Column().Style(sectionStyle()).Children(func() {
		a.settingsGeneralCard()
		a.settingsInstallationCard()
		a.settingsMaintenanceCard()
		a.settingsAboutCard()
	})
}

func (a *App) commandsPage() {
	ui.Column().Style(sectionStyle()).Children(func() {
		a.quickCommandsCard()
		a.botManagementCard()
		a.teamsCard()
		a.coordinatedBuyCard()
		a.commandCard("cmd.h.aimStyle", headerAimStyle, "cmd.aimHint")
		a.commandCard("cmd.h.nadeThrowing", headerNadeThrowing, "cmd.nadeHint")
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

func (a *App) commandCard(titleKey, sectionTitle, hintKey string) {
	ui.Column().Style(cardStyle()).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(currentTheme().Space(1.5))).Children(func() {
			ui.Text(a.T(titleKey)).Style(headingStyle())
			infoIcon(func() string { return a.T(hintKey) })
		})
		ui.Row().Style(s.Gap(currentTheme().Space(2)), s.Wrap(true), s.Align(s.Center)).Children(func() {
			for _, cmd := range commandSectionLines(sectionTitle) {
				a.copyCommandButton(cmd)
			}
		})
	})
}

func (a *App) copyCommandButton(command string) ui.Element {
	return ui.Button(a.Tf("cmd.copyButton", map[string]string{"cmd": command})).OnClick(func() { a.copyConsoleText(command) })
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
		ui.Button(a.Tf("cmd.copyButton", map[string]string{"cmd": command})).Disabled(func() bool { return strings.TrimSpace(value.Get()) == "" }).OnClick(func() {
			text := strings.TrimSpace(value.Peek())
			if text == "" {
				return
			}
			a.copyConsoleText(command + " " + text)
		})
	})
}

func (a *App) splitParameterizedCommand(command, hintKey string, variants []string) {
	ui.Row().Style(s.Gap(currentTheme().Space(2)), s.Align(s.Center)).Children(func() {
		value := a.commandInput(hintKey, false)
		parts := ui.SplitButton(a.Tf("cmd.copyButton", map[string]string{"cmd": command}))
		parts.Button.Disabled(func() bool { return strings.TrimSpace(value.Get()) == "" }).OnClick(func() {
			text := strings.TrimSpace(value.Peek())
			if text == "" {
				return
			}
			a.copyConsoleText(command + " " + text)
		})
		parts.Arrow.Label(strings.Join(variants, " / ")).PopoverMenuButton(func(m *ui.Menu) {
			for _, variant := range variants {
				variant := variant
				m.Item(variant).OnClick(func() { a.copyConsoleText(variant) })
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
					ui.Button(a.Tf("cmd.copyButton", map[string]string{"cmd": "bot_buy"})).OnClick(func() {
						a.copyConsoleText("bot_buy " + weapon.Peek())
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
