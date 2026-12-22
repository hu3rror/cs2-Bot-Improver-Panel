package main

import (
	"fmt"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	pageBG  = s.LightDark(s.Hex("#f5f5f7"), s.Hex("#1c1c1e"))
	cardBG  = s.LightDark(s.Hex("#ffffff"), s.Hex("#2c2c2e"))
	card    = s.Of(s.Padding(18), s.Radius(14), s.Background(cardBG), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Gap(12))
	title   = s.Of(s.FontSize(22), s.FontWeight(s.Bold))
	body    = s.FontSize(14)
	divider = s.Of(s.Width(1), s.Background(s.Palette.Border))
)

const (
	pageDashboard = "dashboard"
	pagePresets   = "presets"
	pageItems     = "items"
	pageRules     = "rules"
	pageCommands  = "commands"
	pageSettings  = "settings"
)

var pageTitles = map[string]string{
	pageDashboard: "nav.overview",
	pagePresets:   "pre.dropKnives",
	pageItems:     "bi.title",
	pageRules:     "rules.title",
	pageCommands:  "cmd.title",
	pageSettings:  "set.title",
}

func (a *App) view() {
	c := ui.Current()
	c.Root().Style(s.Background(pageBG))
	ui.Dynamic(func() {
		_ = a.langRev.Get()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			a.titleBar()
			ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.Align(s.Stretch)).Children(func() {
				a.sidebar()
				ui.Box().Style(divider)
				a.content()
			})
			a.statusBar()
		})
		a.firstRunDialog()
		a.errorDialog()
		a.missingDialog()
		a.updateDialog()
	})
}

func (a *App) dot(color s.Color, label string, onclick func()) {
	ui.Box().Style(s.Of(s.Width(12), s.Height(12), s.Radius(6), s.Background(color))).
		Role(ui.RoleButton).Focusable().Label(label).Tooltip(label).OnClick(onclick)
}

func (a *App) titleBar() {
	ui.Row().Style(s.Of(s.Height(52), s.NoShrink(true), s.Direction(s.Horizontal), s.Align(s.Center), s.Padding(14, 16), s.Gap(12))).DragWindow().Children(func() {
		ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
			a.dot(s.Hex("#ff5f57"), a.T("tb.close"), func() { a.win.Close() })
			a.dot(s.Hex("#febc2e"), a.T("tb.minimize"), func() { a.win.Minimize() })
			a.dot(s.Hex("#28c840"), a.T("tb.maximize"), func() { a.win.ToggleMaximize() })
		})
		ui.Text(appName).Style(s.Of(s.FontSize(13), s.FontWeight(s.Bold)))
		ui.Box().Style(s.Grow(1))
		ui.Show(func() bool { return a.updateInfo.Get() != nil }, func() {
			ui.Button(func() string { return a.updateButtonLabel() }).OnClick(func() { a.updateOpen.Set(true) })
		})
	})
	ui.Box().Style(s.Of(s.Height(1), s.Background(s.Palette.Border)))
}

func (a *App) navItem(id, key string) {
	label := a.T(key)
	ui.Box().Style(s.Dynamic(func() s.Attr {
		base := s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10), s.Padding(9, 12), s.Radius(8),
			s.Cursor(s.CursorPointer), s.FontSize(13))
		if a.page.Get() == id {
			return s.Of(base, s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))
		}
		return s.Of(base, s.Hover(s.Background(s.Palette.SurfaceHover)))
	})).Role(ui.RoleButton).Focusable().Label(label).OnClick(func() {
		a.page.Set(id)
	}).Children(func() {
		ui.Text(label)
	})
}

func (a *App) sidebar() {
	ui.Column().Style(s.Of(s.Width(196), s.NoShrink(true), s.Padding(10, 10), s.Gap(3))).Children(func() {
		a.navItem(pageDashboard, "nav.overview")
		a.navItem(pagePresets, "pre.dropKnives")
		a.navItem(pageItems, "bi.title")
		a.navItem(pageRules, "rules.title")
		a.navItem(pageCommands, "cmd.title")
		a.navItem(pageSettings, "set.title")
		ui.Box().Style(s.Grow(1))
		ui.Text("v" + a.version()).Style(s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.Padding(8, 12)))
	})
}

func (a *App) firstRunDialog() {
	ui.Dialog(a.firstRun, func(panel ui.Element) {
		ui.Column().Style(s.Gap(12), s.Width(560)).Children(func() {
			ui.Text(a.T("first.title")).Style(title)
			ui.ScrollView().Style(s.Height(360)).Children(func() {
				ui.Row().Style(s.Wrap(true), s.Gap(8)).Children(func() {
					for _, language := range Languages {
						language := language
						ui.Button(language.Native).OnClick(func() {
							a.setLanguage(language.Code)
							a.firstRun.Set(false)
						})
					}
				})
			})
		})
	})
}

func (a *App) errorDialog() {
	ui.Dialog(a.errOpen, func(panel ui.Element) {
		ui.Column().Style(s.Gap(14), s.Width(460)).Children(func() {
			ui.Text(a.T("err.title")).Style(title)
			ui.Text(func() string { return a.errorMessage() }).Style(body)
			ui.Button(func() string { return a.errValue.Get().Code }).
				Label(a.T("err.copyCode")).
				Tooltip(a.T("err.copyCode")).
				OnClick(func() { a.copyErrorCode() })
			ui.Row().Style(s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Grow(1))
				ui.PrimaryButton(a.T("common.ok")).OnClick(func() { a.clearError() })
			})
		})
	})
}

func (a *App) aimLabel(value string) string {
	return a.T("aim." + value)
}

func (a *App) nadesLabel(value string) string {
	return a.T("nades." + value)
}

func (a *App) levelLabel(value string) string {
	return a.T("diff." + strings.ToLower(value))
}

func (a *App) cs2Status() string {
	if a.mode.Get().CS2Running {
		return "green"
	}
	return "off"
}

func (a *App) cs2StatusText() string {
	if a.mode.Get().CS2Running {
		return a.T("app.running")
	}
	return a.T("app.closed")
}

func (a *App) filesStatus() string {
	if a.csgo.Get() == "" {
		return "off"
	}
	f := a.files.Get()
	if f.Total == 0 {
		return "off"
	}
	if f.OK {
		return "green"
	}
	return "red"
}

func (a *App) filesHint() string {
	if a.csgo.Get() == "" {
		return "—"
	}
	f := a.files.Get()
	if f.Total == 0 {
		return "—"
	}
	if f.OK {
		return a.T("st.allPresent")
	}
	if len(f.Misplaced) > 0 {
		return a.T("st.wrongLocation")
	}
	return a.Tf("st.missing", map[string]string{"n": strconv.Itoa(len(f.Missing))})
}

func statusBarItem(label, value func() string, status func() string) ui.Element {
	return ui.Row().Style(s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6), s.Padding(3, 6), s.Radius(6))).Children(func() {
		statusDot(status)
		ui.Text(label).Style(s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted)))
		ui.Text(value).Style(s.Of(s.FontSize(12), s.TextColor(s.Palette.Text), s.NoWrap(true)))
	})
}

func (a *App) statusBar() {
	ui.Divider()
	ui.Row().Style(s.Of(s.Height(32), s.NoShrink(true), s.Padding(0, 10), s.Gap(4), s.Align(s.Center), s.Background(s.Palette.Surface))).Role(ui.RoleStatus).Children(func() {
		statusBarItem(func() string { return a.T("st.cs2") }, a.cs2StatusText, a.cs2Status)
		ui.Divider().Style(s.Of(s.Height(14), s.AlignSelf(s.Center)))
		ui.Dynamic(func() {
			tooltip := func() string {
				if a.filesStatus() == "red" {
					return a.T("st.viewMissing")
				}
				return a.filesHint()
			}
			item := statusBarItem(func() string { return a.T("st.files") }, a.filesHint, a.filesStatus)
			if a.filesStatus() == "red" {
				item.Style(s.Of(s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover)))).
					Role(ui.RoleButton).Focusable().Label(tooltip()).Tooltip(tooltip).OnClick(func() {
					a.missingOpen.Set(true)
				})
			}
		})
	})
}

func (a *App) missingDialog() {
	ui.Dialog(a.missingOpen, func(panel ui.Element) {
		ui.Column().Style(s.Gap(12), s.Width(540)).Children(func() {
			ui.Text(func() string {
				return fmt.Sprintf("%s (%d)", a.T("err.missingFiles"), len(a.files.Get().Missing))
			}).Style(s.Of(s.FontSize(18), s.FontWeight(s.Bold)))
			ui.ScrollView().Style(s.Height(280)).Children(func() {
				ui.Dynamic(func() {
					f := a.files.Get()
					if len(f.Misplaced) > 0 {
						ui.Text(a.T("st.wrongLocation")).Style(s.Of(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Warning)))
						for _, p := range f.Misplaced {
							ui.Text(p).Style(s.Of(s.FontSize(11), s.TextColor(s.Palette.Warning)))
						}
					}
					for _, p := range f.Missing {
						ui.Text(p).Style(s.Of(s.FontSize(11), s.TextColor(s.Palette.Danger)))
					}
				})
			})
			ui.Row().Style(s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Grow(1))
				ui.PrimaryButton(a.T("common.ok")).OnClick(func() { a.missingOpen.Set(false) })
			})
		})
	})
}

func inconsistentLabelKey(field string) string {
	switch field {
	case "aim":
		return "pre.aim"
	case "nades":
		return "pre.nades"
	case "profiles":
		return "bi.profiles"
	case "agents":
		return "bi.agents"
	case "music":
		return "bi.music"
	case "weapons":
		return "bi.weapons"
	case "knives":
		return "bi.knives"
	case "gloves":
		return "bi.gloves"
	case "stickers":
		return "bi.stickers"
	case "charms":
		return "bi.charms"
	case "overtime":
		return "rules.overtime"
	case "friendly_fire":
		return "rules.friendly"
	case "boosting":
		return "rules.boosting"
	case "bhop":
		return "rules.bhop"
	case "c4_timer":
		return "rules.c4"
	case "molotov_multiplier":
		return "rules.molotov"
	case "drop_knives":
		return "pre.dropKnives"
	}
	return field
}

func (a *App) inconsistentFields() string {
	fields := a.inconsistent.Get()
	labels := make([]string, 0, len(fields))
	for _, field := range fields {
		labels = append(labels, a.T(inconsistentLabelKey(field)))
	}
	return strings.Join(labels, ", ")
}
func (a *App) content() {
	ui.ScrollView().Style(s.Grow(1)).Children(func() {
		ui.Column().Style(s.Of(s.Padding(24, 28), s.Gap(16), s.Width(s.Fill))).Children(func() {
			ui.Text(func() string { return a.T(pageTitles[a.page.Get()]) }).Style(title)
			ui.Show(func() bool { return a.notice.Get() != "" }, func() {
				ui.Row().Style(s.Of(s.Padding(12, 14), s.Radius(10), s.Background(s.Palette.Warning), s.Align(s.Center), s.Gap(10))).Children(func() {
					ui.Text(func() string { return a.notice.Get() }).Style(s.Of(s.FontSize(13), s.TextColor(s.Palette.Text)))
					ui.Box().Style(s.Grow(1))
					ui.Button(a.T("common.dismiss")).OnClick(func() { a.notice.Set("") })
				})
			})
			ui.Show(func() bool { return len(a.inconsistent.Get()) > 0 }, func() {
				ui.Row().Style(s.Of(s.Padding(12, 14), s.Radius(10), s.Background(s.Palette.Warning), s.Align(s.Center), s.Gap(10))).Children(func() {
					ui.Text(func() string {
						return a.Tf("notice.cfgInconsistent", map[string]string{"fields": a.inconsistentFields()})
					}).Style(s.Of(s.FontSize(13), s.TextColor(s.Palette.Text)))
				})
			})
			ui.Dynamic(func() {
				if a.page.Get() == pageSettings {
					a.settingsPage()
					return
				}
				if a.csgo.Get() == "" && a.page.Get() != pageCommands {
					a.directoryPromptCard()
					return
				}
				switch a.page.Get() {
				case pagePresets:
					a.dropKnivesPage()
				case pageItems:
					a.itemsPage()
				case pageRules:
					a.rulesPage()
				case pageCommands:
					a.commandsPage()
				default:
					a.dashboardPage()
				}
			})
		})
	})
}

func (a *App) dashboardPage() {
	ui.Column().Style(section).Children(func() {
		a.modeCard()
		a.difficultyCard()
		a.aimCard()
		a.nadesCard()
	})
}

func (a *App) modeStatus() string {
	if a.csgo.Get() == "" {
		return "off"
	}
	m := a.mode.Get()
	if m.Current == "" {
		return "red"
	}
	if m.CS2Running && (a.pendingMode.Get() || m.Pending) {
		return "yellow"
	}
	return "green"
}

func (a *App) diffStatus() string {
	if a.csgo.Get() == "" {
		return "off"
	}
	d := a.diff.Get()
	if !d.ActivePresent || len(d.Available) == 0 || d.Current == "" {
		return "red"
	}
	if a.pendingDiff.Get() && d.CS2Running {
		return "yellow"
	}
	return "green"
}

func (a *App) presetsStatus(pending *ui.Signal[bool]) string {
	p := a.presets.Get()
	if !p.CfgPresent {
		return "red"
	}
	if pending.Get() && p.CS2Running {
		return "yellow"
	}
	return "green"
}

func (a *App) aimStatus() string {
	return a.presetsStatus(a.pendingAim)
}

func (a *App) nadesStatus() string {
	return a.presetsStatus(a.pendingNades)
}

func (a *App) itemsStatus() string {
	p := a.items.Get()
	if !p.CfgPresent {
		return "red"
	}
	if a.pendingItems.Get() && p.CS2Running {
		return "yellow"
	}
	return "green"
}

func (a *App) rulesStatus() string {
	r := a.rules.Get()
	if !r.CfgPresent {
		return "red"
	}
	if a.pendingRules.Get() && r.CS2Running {
		return "yellow"
	}
	return "green"
}

func (a *App) knivesStatus() string {
	k := a.knives.Get()
	if !k.CfgPresent {
		return "red"
	}
	if a.pendingKnives.Get() && k.CS2Running {
		return "yellow"
	}
	return "green"
}

func statusDot(status func() string) {
	ui.Box().Style(s.Dynamic(func() s.Attr {
		col := s.Palette.TextMuted
		switch status() {
		case "green":
			col = s.Palette.Success
		case "yellow":
			col = s.Palette.Warning
		case "red":
			col = s.Palette.Danger
		}
		return s.Of(s.Width(8), s.Height(8), s.Radius(4), s.Background(col))
	}))
}

func infoIcon(tip func() string) ui.Element {
	return ui.Text("ⓘ").Style(s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted))).Tooltip(tip)
}

func (a *App) cardTitle(label string, info func() string, pending func() bool, status func() string) {
	ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
		statusDot(status)
		ui.Text(label).Style(s.Of(s.FontSize(15), s.FontWeight(s.Semibold)))
		if info != nil {
			infoIcon(info)
		}
		ui.Show(pending, func() {
			ui.Text(a.T("common.restart")).Style(s.Of(s.FontSize(10), s.TextColor(s.Palette.Warning)))
		})
	})
}

func (a *App) modeInfo() string {
	m := a.mode.Get()
	parts := []string{}
	if m.OnlinePresent {
		parts = append(parts, a.T("mode.onlineReady"))
	}
	if m.BotsPresent {
		parts = append(parts, a.T("mode.botsReady"))
	}
	if m.UserCount > 0 {
		parts = append(parts, a.Tf("mode.steamUsers", map[string]string{"n": fmt.Sprintf("%d", m.UserCount)}))
	}
	if len(parts) == 0 {
		return a.T("mode.desc") + " " + a.T("mode.noFiles")
	}
	return a.T("mode.desc") + " " + a.Tf("mode.info", map[string]string{"text": strings.Join(parts, a.T("mode.separator"))})
}

func (a *App) diffInfo() string {
	if a.diff.Get().Current == "" {
		return a.T("diff.desc") + " " + a.T("diff.none")
	}
	return a.T("diff.desc")
}

func (a *App) modeCard() {
	ui.Column().Style(card).Children(func() {
		a.cardTitle(a.T("mode.title"), a.modeInfo, func() bool { return a.pendingMode.Get() || a.mode.Get().Pending }, a.modeStatus)
		ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Segmented(a.modeIdx, a.T("mode.online"), a.T("mode.bot")).Label(a.T("mode.title")).Style(s.Width(240)).Disabled(func() bool { return a.csgo.Get() == "" }).
				OnChange(func() { a.applyMode(a.modeIdx.Peek()) })
			ui.PrimaryButton(a.T("mode.launch")).OnClick(func() { a.launch() })
		})
	})
}

func (a *App) difficultyCard() {
	ui.Column().Style(card).Children(func() {
		a.cardTitle(a.T("diff.title"), a.diffInfo, func() bool { return a.pendingDiff.Get() }, a.diffStatus)
		ui.Segmented(a.diffIdx, a.T("diff.low"), a.T("diff.medium"), a.T("diff.high")).Label(a.T("diff.title")).Style(s.Width(300)).Disabled(func() bool { return a.csgo.Get() == "" || len(a.diff.Get().Available) == 0 }).
			OnChange(func() { a.applyDifficulty(a.diffIdx.Peek()) })
	})
}

func (a *App) directoryPromptCard() {
	ui.Column().Style(card).Children(func() {
		ui.Text(a.T("notice.chooseDirFirst")).Style(body)
	})
}
