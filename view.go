package main

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

//go:embed resources/icon.png
var appIconPNG []byte

func mustDecodeBitmap(data []byte) *ui.Bitmap {
	b, err := ui.DecodeBitmap(data)
	if err != nil {
		panic(err)
	}
	return b
}

var (
	divider = s.Of(s.Width(1), s.Background(s.Palette.Border))
	appIcon = mustDecodeBitmap(appIconPNG)
)

func currentTheme() *ui.Theme {
	return ui.Current().Theme()
}

func cardStyle() s.Attr {
	t := currentTheme()
	return s.Of(s.Padding(t.Space(4)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Gap(t.Space(3)))
}

func sectionStyle() s.Attr {
	return s.Of(s.Gap(currentTheme().Space(2.5)))
}

func rowStyle() s.Attr {
	t := currentTheme()
	return s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(t.Space(3)), s.Padding(t.Space(2.5), 0))
}

func titleStyle() s.Attr {
	t := currentTheme()
	return s.Of(s.FontSize(t.Rem(1.6)), s.FontWeight(s.Bold))
}

func headingStyle() s.Attr {
	t := currentTheme()
	return s.Of(s.FontSize(t.Rem(1.1)), s.FontWeight(s.Semibold))
}

func smallStyle() s.Attr {
	return s.FontSize(currentTheme().Rem(0.85))
}

func tinyStyle() s.Attr {
	return s.FontSize(currentTheme().Rem(0.75))
}

const (
	pageDashboard = "play"
	pageGameplay  = "gameplay"
	pageCommands  = "commands"
	pageSettings  = "settings"
)

const (
	gameplayTabRules = iota
	gameplayTabLocalSkins
	gameplayTabKnives
	gameplayTabItems
)

var pageTitles = map[string]string{
	pageDashboard: "nav.play",
	pageGameplay:  "nav.gameplay",
	pageCommands:  "cmd.title",
	pageSettings:  "nav.settings",
}

func (a *App) view() {
	c := ui.Current()
	c.Root().Style(s.Background(s.Palette.Surface))
	ui.Dynamic(func() {
		_ = a.langRev.Get()
		_ = ui.Current().Theme()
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
		a.patchDetailsDialog()
		a.upstreamDialog()
		a.upstreamUninstallDialog()
		a.upstreamAdoptionDialog()
		a.localSkinsLegacyDialog()
		a.localSkinsLegacyLayoutDialog()
		a.customGuardDialog()
		a.rulesResetDialog()
		a.botSkinsConfirmDialog()
	})
}

func (a *App) titleBar() {
	c := ui.Current()
	bar := c.TitleBar()
	t := c.Theme()
	basePad := t.Space(4)
	ui.Row().Style(s.Dynamic(func() s.Attr {
		b := bar.Get()
		return s.Of(
			s.Height(max(b.Height, t.Space(13))),
			s.NoShrink(true),
			s.Direction(s.Horizontal),
			s.Align(s.Center),
			s.Padding(0, max(b.Right, basePad), 0, max(b.Left, basePad)),
			s.Gap(t.Space(3)),
		)
	})).DragWindow().Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(t.Space(2))).Children(func() {
			ui.Image(appIcon).Style(s.Width(t.Space(5)), s.Height(t.Space(5)))
			ui.Text(appName).Style(s.FontWeight(s.Bold))
		})
		ui.Box().Style(s.Grow(1))
		ui.Show(func() bool { return a.updateInfo.Get() != nil }, func() {
			ui.Button(func() string { return a.updateButtonLabel() }).OnClick(func() { a.updateOpen.Set(true) })
		})
	})
	ui.Box().Style(s.Of(s.Height(1), s.Background(s.Palette.Border)))
}

func (a *App) sidebar() {
	t := currentTheme()
	ui.Column().Style(s.Of(s.Width(196), s.NoShrink(true), s.Align(s.Stretch), s.Background(s.Palette.Surface))).Children(func() {
		ui.Sidebar(a.page, func() {
			ui.SidebarItem(pageDashboard, nil, a.T("nav.play"))
			ui.SidebarItem(pageGameplay, nil, a.T("nav.gameplay"))
			ui.SidebarItem(pageCommands, nil, a.T("nav.commands"))
			ui.SidebarItem(pageSettings, nil, a.T("nav.settings"))
		}).Style(s.Grow(1))
		ui.Text("v" + a.version()).Style(s.Of(smallStyle(), s.TextColor(s.Palette.TextMuted), s.Padding(t.Space(2), t.Space(3))))
	})
}

func (a *App) firstRunDialog() {
	ui.Dialog(a.firstRun, func(panel ui.Element) {
		dialogColumn(panel, 560, currentTheme().Space(3)).Children(func() {
			ui.Text(a.T("first.title")).Style(titleStyle())
			ui.ScrollView().Style(s.Height(360), s.Width(s.Fill), s.MinWidth(0)).Children(func() {
				ui.Row().Style(s.Wrap(true), s.Gap(currentTheme().Space(2))).Children(func() {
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
		dialogColumn(panel, 460, currentTheme().Space(3.5)).Children(func() {
			ui.Text(a.T("err.title")).Style(titleStyle())
			ui.Text(func() string { return a.errorMessage() })
			ui.Button(func() string { return a.errValue.Get().Code }).
				Label(a.T("err.copyCode")).
				Tooltip(a.T("err.copyCode")).
				OnClick(func() { a.copyErrorCode() })
			ui.Row().Style(s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Grow(1))
				ui.Show(func() bool { return a.errRetry.Get() }, func() {
					ui.Button(a.T("common.ok")).OnClick(func() { a.clearError() })
					ui.PrimaryButton(a.T("skins.retryInstall")).OnClick(func() { a.retryFailedBotInstall() })
				})
				ui.Show(func() bool { return !a.errRetry.Get() }, func() {
					ui.PrimaryButton(a.T("common.ok")).OnClick(func() { a.clearError() })
				})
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
		return a.Tf("st.filesPresent", map[string]string{"present": strconv.Itoa(f.Present), "total": strconv.Itoa(f.Total)})
	}
	if len(f.Misplaced) > 0 {
		return a.T("st.wrongLocation")
	}
	return a.Tf("st.missing", map[string]string{"n": strconv.Itoa(len(f.Missing))})
}

func statusBarItem(label, value func() string, status func() string) ui.Element {
	return ui.Row().Style(s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(currentTheme().Space(1.5)), s.Padding(currentTheme().Space(0.75), currentTheme().Space(1.5)), s.Radius(currentTheme().Radius))).Children(func() {
		statusDot(status)
		ui.Text(label).Style(s.Of(smallStyle(), s.TextColor(s.Palette.TextMuted)))
		ui.Text(value).Style(s.Of(smallStyle(), s.TextColor(s.Palette.Text), s.NoWrap(true)))
	})
}

func (a *App) statusBar() {
	ui.Divider()
	ui.Row().Style(s.Of(s.Height(currentTheme().Space(8)), s.NoShrink(true), s.Padding(0, currentTheme().Space(2.5)), s.Gap(currentTheme().Space(1)), s.Align(s.Center), s.Background(s.Palette.Surface))).Role(ui.RoleStatus).Children(func() {
		statusBarItem(func() string { return a.T("st.cs2") }, a.cs2StatusText, a.cs2Status)
		ui.Divider().Style(s.Of(s.Height(currentTheme().Space(3.5)), s.AlignSelf(s.Center)))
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
		ui.Divider().Style(s.Of(s.Height(currentTheme().Space(3.5)), s.AlignSelf(s.Center)))
		ui.Dynamic(func() {
			state := a.patchHint()
			label := a.Tf("st.patchLabel", map[string]string{"state": state})
			item := statusBarItem(func() string { return a.T("st.patch") }, a.patchHint, a.patchStatus)
			item.Style(s.Of(s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover)))).
				Role(ui.RoleButton).Focusable().Label(label).Tooltip(label).OnClick(func() {
				a.patchOpen.Set(true)
			})
		})
	})
}

func (a *App) missingDialog() {
	ui.Dialog(a.missingOpen, func(panel ui.Element) {
		dialogColumn(panel, 540, currentTheme().Space(3)).Children(func() {
			ui.Text(func() string {
				return fmt.Sprintf("%s (%d)", a.T("err.missingFiles"), len(a.files.Get().Missing))
			}).Style(s.Of(s.FontSize(currentTheme().Rem(1.3)), s.FontWeight(s.Bold)))
			ui.ScrollView().Style(s.Height(280), s.Width(s.Fill), s.MinWidth(0)).Children(func() {
				ui.Dynamic(func() {
					f := a.files.Get()
					if len(f.Misplaced) > 0 {
						ui.Text(a.T("st.wrongLocation")).Style(s.Of(smallStyle(), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Warning)))
						for _, p := range f.Misplaced {
							ui.Text(p).Style(s.Of(tinyStyle(), s.TextColor(s.Palette.Warning), s.BreakAll(true)))
						}
					}
					for _, p := range f.Missing {
						ui.Text(p).Style(s.Of(tinyStyle(), s.TextColor(s.Palette.Danger), s.BreakAll(true)))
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
	ui.ScrollView().Style(s.Grow(1), s.Background(s.Palette.Surface)).Children(func() {
		ui.Column().Style(s.Of(s.Padding(currentTheme().Space(6), currentTheme().Space(7)), s.Gap(currentTheme().Space(4)), s.Width(s.Fill))).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(currentTheme().Space(1.5))).Children(func() {
				ui.Text(func() string { return a.T(pageTitles[a.page.Get()]) }).Style(titleStyle())
				ui.Show(func() bool { return a.page.Get() == pageCommands }, func() {
					infoIcon(func() string { return a.T("cmd.currentNote") })
				})
			})
			ui.Show(func() bool { return a.notice.Get() != "" }, func() {
				ui.Row().Style(s.Of(s.Padding(currentTheme().Space(3), currentTheme().Space(3.5)), s.Radius(currentTheme().Radius), s.Background(s.Palette.Warning), s.Align(s.Center), s.Gap(currentTheme().Space(2.5)))).Children(func() {
					ui.Text(func() string { return a.notice.Get() }).Style(s.Of(s.TextColor(s.Palette.Text)))
					ui.Box().Style(s.Grow(1))
					ui.Button(a.T("common.dismiss")).OnClick(func() { a.notice.Set("") })
				})
			})
			ui.Show(func() bool { return len(a.inconsistent.Get()) > 0 }, func() {
				ui.Row().Style(s.Of(s.Padding(currentTheme().Space(3), currentTheme().Space(3.5)), s.Radius(currentTheme().Radius), s.Background(s.Palette.Warning), s.Align(s.Center), s.Gap(currentTheme().Space(2.5)))).Children(func() {
					ui.Text(func() string {
						return a.Tf("notice.cfgInconsistent", map[string]string{"fields": a.inconsistentFields()})
					}).Style(s.Of(s.TextColor(s.Palette.Text)))
				})
			})
			ui.Dynamic(func() {
				if a.page.Get() == pageSettings {
					a.settingsPage()
					return
				}
				switch a.page.Get() {
				case pageGameplay:
					a.gameplayPage()
				case pageCommands:
					a.commandsPage()
				default:
					a.dashboardPage()
				}
			})
		})
	})
}

func (a *App) openGameplayTab(tab int) {
	a.page.Set(pageGameplay)
	a.gameplayTab.Set(tab)
}

func (a *App) dashboardPage() {
	ui.Column().Style(sectionStyle()).Children(func() {
		a.modeCard()
		if a.csgo.Get() == "" {
			return
		}
		a.difficultyCard()
		a.aimCard()
		a.nadesCard()
	})
}

type modeReadinessState struct {
	status      string
	text        string
	actionLabel string
	action      func()
	canStart    bool
}

func (a *App) modeReadiness() modeReadinessState {
	if a.csgo.Get() == "" {
		return modeReadinessState{
			status:      "yellow",
			text:        a.Tf("mode.statusBlocked", map[string]string{"reason": a.T("notice.chooseDirFirst")}),
			actionLabel: a.T("play.openSettings"),
			action:      func() { a.page.Set(pageSettings) },
		}
	}
	if a.modeTransitioning.Get() {
		return modeReadinessState{
			status: "yellow",
			text:   a.T("mode.statusUpdating"),
		}
	}
	if a.pendingMode.Get() || a.mode.Get().Pending {
		current := a.mode.Get().Current
		if current != "online" && current != "bots" {
			current = a.cfg.Mode
		}
		target := a.pendingModeTarget
		if target != "online" && target != "bots" {
			target = a.cfg.Mode
		}
		return modeReadinessState{
			status: "yellow",
			text:   a.Tf("mode.statusPending", map[string]string{"current": a.modeShortLabel(current), "target": a.modeShortLabel(target)}),
		}
	}
	if a.mode.Get().CS2Running || core.CS2Running() {
		return modeReadinessState{
			status: "green",
			text:   a.T("mode.statusRunning"),
		}
	}
	mode := a.mode.Get().Current
	if mode == "" {
		return modeReadinessState{
			status:      "red",
			text:        a.Tf("mode.statusBlocked", map[string]string{"reason": a.T("mode.reasonNoMode")}),
			actionLabel: a.T("play.openSettings"),
			action:      func() { a.page.Set(pageSettings) },
		}
	}
	if mode == "online" {
		return modeReadinessState{
			status:   "green",
			text:     a.T("mode.statusReady"),
			canStart: true,
		}
	}
	files := a.files.Get()
	var reasons []string
	filesIssue := a.filesStatus() != "green"
	if filesIssue {
		if len(files.Misplaced) > 0 {
			reasons = append(reasons, a.T("st.wrongLocation"))
		} else if len(files.Missing) > 0 {
			reasons = append(reasons, a.Tf("st.missing", map[string]string{"n": strconv.Itoa(len(files.Missing))}))
		}
	}
	patch := a.upstreamPatchCheck.Get()
	patchIssue := a.patchStatus() != "green"
	if patchIssue {
		if patch.Installed.State == core.InstalledStateNotInstalled {
			reasons = append(reasons, a.T("mode.reasonPatchMissing"))
		} else {
			reasons = append(reasons, a.T("mode.reasonPatchUnverified"))
		}
	}
	if len(reasons) > 0 {
		label := a.T("play.openSettings")
		action := func() { a.page.Set(pageSettings) }
		if filesIssue && !patchIssue {
			label = a.T("st.viewMissing")
			action = func() { a.missingOpen.Set(true) }
		}
		return modeReadinessState{
			status:      "yellow",
			text:        a.Tf("mode.statusBlocked", map[string]string{"reason": strings.Join(reasons, a.T("mode.separator"))}),
			actionLabel: label,
			action:      action,
		}
	}
	return modeReadinessState{
		status:   "green",
		text:     a.T("mode.statusReady"),
		canStart: true,
	}
}

func readinessTextStyle(status string) s.Attr {
	col := s.Palette.Text
	switch status {
	case "green":
		col = s.Palette.Success
	case "yellow":
		col = s.Palette.Warning
	case "red":
		col = s.Palette.Danger
	default:
		col = s.Palette.TextMuted
	}
	return s.Of(smallStyle(), s.TextColor(col))
}

func (a *App) modeStatus() string {
	if a.csgo.Get() == "" {
		return "off"
	}
	if a.modeTransitioning.Get() {
		return "yellow"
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
	return ui.Text("ⓘ").Style(s.Of(smallStyle(), s.TextColor(s.Palette.TextMuted))).Tooltip(tip)
}

func (a *App) cardTitle(label string, info func() string, pending func() bool, status func() string) {
	ui.Row().Style(s.Align(s.Center), s.Gap(currentTheme().Space(2))).Children(func() {
		statusDot(status)
		ui.Text(label).Style(headingStyle())
		if info != nil {
			infoIcon(info)
		}
		ui.Show(pending, func() {
			ui.Text(a.T("common.restart")).Style(s.Of(tinyStyle(), s.TextColor(s.Palette.Warning)))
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
	ui.Column().Style(cardStyle()).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(currentTheme().Space(2))).Children(func() {
			statusDot(func() string { return a.modeReadiness().status })
			ui.Text(a.T("mode.title")).Style(headingStyle())
			infoIcon(a.modeInfo)
		})
		inlineReadiness := func() bool {
			r := a.modeReadiness()
			return r.status == "green" && r.actionLabel == ""
		}
		ui.Row().Style(s.Gap(currentTheme().Space(2.5)), s.Align(s.Center)).Children(func() {
			ui.Segmented(a.modeIdx, a.T("mode.online"), a.T("mode.bot")).Label(a.T("mode.title")).Style(s.Width(240)).Disabled(func() bool { return a.csgo.Get() == "" }).
				OnChange(func() { a.applyMode(a.modeIdx.Peek()) })
			ui.Show(inlineReadiness, func() {
				ui.Text(func() string { return a.modeReadiness().text }).
					Style(s.Grow(1), s.Dynamic(func() s.Attr { return readinessTextStyle(a.modeReadiness().status) }))
			})
			ui.Show(func() bool { return !inlineReadiness() }, func() {
				ui.Box().Style(s.Grow(1))
			})
			ui.PrimaryButton(a.T("mode.launch")).Style(
				s.MinHeight(currentTheme().Space(12)),
				s.Padding(currentTheme().Space(1.5), currentTheme().Space(6)),
				s.FontSize(currentTheme().Rem(1.05)),
				s.FontWeight(s.Semibold),
			).Disabled(func() bool { return !a.modeReadiness().canStart }).OnClick(func() { a.launch() })
		})
		ui.Show(func() bool { return !inlineReadiness() }, func() {
			ui.Row().Style(s.Gap(currentTheme().Space(2.5)), s.Align(s.Center)).Children(func() {
				ui.Text(func() string { return a.modeReadiness().text }).
					Style(s.Grow(1), s.Dynamic(func() s.Attr { return readinessTextStyle(a.modeReadiness().status) }))
				ui.Show(func() bool { return a.modeReadiness().actionLabel != "" }, func() {
					ui.Button(func() string { return a.modeReadiness().actionLabel }).OnClick(func() {
						if action := a.modeReadiness().action; action != nil {
							action()
						}
					})
				})
			})
		})
		ui.Dynamic(func() {
			mode := a.mode.Get().Current
			if mode == "" {
				mode = a.cfg.Mode
			}
			if a.csgo.Get() != "" && mode == "bots" {
				a.overviewLocalSkinsRow()
			}
		})
	})
}

func (a *App) overviewLocalSkinsRow() {
	status, attention := a.localSkinsOverviewStatus()
	label := a.T("skins.plugin")
	value := strings.TrimPrefix(status, label)
	if value == status {
		label, value = status, ""
	}
	col := s.Palette.TextMuted
	if attention {
		col = s.Palette.Warning
	}
	ui.Row().Style(s.Gap(currentTheme().Space(2)), s.Align(s.Center)).Children(func() {
		ui.RichText(func() {
			ui.Box().Role(ui.RoleLink).Focusable().Label(label).
				Style(s.Of(smallStyle(), s.TextColor(col), s.Padding(currentTheme().Space(2), 0), s.Cursor(s.CursorPointer), s.Hover(s.Underline(true), s.TextColor(s.Palette.Accent)))).
				OnClick(func() { a.openGameplayTab(gameplayTabLocalSkins) }).
				Children(func() { ui.Text(label) })
			ui.Text(value)
		}).Style(s.Of(smallStyle(), s.TextColor(col)))
	})
}

func (a *App) difficultyCard() {
	ui.Column().Style(cardStyle()).Children(func() {
		a.cardTitle(a.T("diff.title"), a.diffInfo, func() bool { return a.pendingDiff.Get() }, a.diffStatus)
		seg := ui.Segmented(a.diffIdx, a.T("diff.low"), a.T("diff.medium"), a.T("diff.high"), a.T("diff.custom"))
		seg.Label(a.T("diff.title"))
		seg.Style(s.Width(380))
		seg.Disabled(func() bool { return a.csgo.Get() == "" })
		seg.OnChange(func() { a.onDifficultySelected() })
		for i := range core.DifficultyLevels {
			seg.Choice(i).Disabled(func() bool { return len(a.diff.Get().Available) == 0 })
		}
		seg.Choice(customDifficultyIndex).Disabled(func() bool { return len(a.diff.Get().CustomRanges) == 0 })
		ui.Show(func() bool { return a.customRangeUnavailableText() != "" }, func() {
			ui.Text(func() string { return a.customRangeUnavailableText() }).Style(s.Of(smallStyle(), s.TextColor(s.Palette.TextMuted)))
		})
		ui.Show(func() bool { return a.diffIdx.Get() == customDifficultyIndex && a.customSelected }, func() {
			a.customDifficultyControls()
		})
	})
}

func (a *App) directoryPromptCard() {
	ui.Column().Style(cardStyle()).Children(func() {
		ui.Text(a.T("notice.chooseDirFirst"))
	})
}
