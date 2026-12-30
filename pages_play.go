package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *App) playReadinessCard() {
	muted := s.Of(smallStyle(), s.TextColor(s.Palette.TextMuted))
	ui.Column().Style(cardStyle()).Children(func() {
		ui.Text(a.T("play.checkTitle")).Style(headingStyle())
		ui.Dynamic(func() {
			ready := a.csgo.Get() != "" && a.filesStatus() == "green" && a.patchStatus() == "green"
			title := a.T("play.notReady")
			hint := a.T("play.notReadyHint")
			status := func() string { return "yellow" }
			if ready {
				title = a.T("play.ready")
				hint = a.T("play.readyHint")
				status = func() string { return "green" }
			}
			ui.Row().Style(s.Gap(currentTheme().Space(2.5)), s.Align(s.Center)).Children(func() {
				statusDot(status)
				ui.Column().Style(s.Gap(currentTheme().Space(0.5))).Children(func() {
					ui.Text(title).Style(s.FontWeight(s.Semibold))
					ui.Text(hint).Style(muted)
				})
			})
		})
		ui.Row().Style(s.Gap(currentTheme().Space(2.5)), s.Wrap(true), s.Align(s.Center)).Children(func() {
			ui.Row().Style(s.Gap(currentTheme().Space(1.5)), s.Align(s.Center)).Children(func() {
				statusDot(a.patchStatus)
				ui.Text(a.T("play.patchCheck")).Style(muted)
				ui.Text(func() string { return a.patchHint() })
			})
			ui.Row().Style(s.Gap(currentTheme().Space(1.5)), s.Align(s.Center)).Children(func() {
				statusDot(a.filesStatus)
				ui.Text(a.T("play.fileCheck")).Style(muted)
				ui.Text(func() string { return a.filesHint() })
			})
			ui.Box().Style(s.Grow(1))
			ui.Button(a.T("play.patchDetails")).OnClick(func() { a.patchOpen.Set(true) })
			ui.Show(func() bool { return a.filesStatus() == "red" }, func() {
				ui.Button(a.T("play.viewMissing")).OnClick(func() { a.missingOpen.Set(true) })
			})
			ui.Button(a.T("play.openSettings")).OnClick(func() { a.page.Set(pageSettings) })
		})
		ui.Show(func() bool { return a.upstreamActionEntry() != nil }, func() {
			ui.Row().Style(s.Gap(currentTheme().Space(2)), s.Align(s.Center)).Children(func() {
				ui.PrimaryButton(func() string { return a.upstreamActionLabel() }).OnClick(func() { a.openUpstreamInstall(a.upstreamActionEntry()) })
			})
		})
	})
}

func (a *App) gameplayPage() {
	ui.Column().Style(sectionStyle()).Children(func() {
		ui.Segmented(a.gameplayTab, a.T("gameplay.rules"), a.T("gameplay.knives")).
			Label(a.T("nav.gameplay")).Style(s.Width(360))
		ui.Dynamic(func() {
			if a.gameplayTab.Get() == 1 {
				a.dropKnivesPage()
				return
			}
			a.rulesPage()
		})
	})
}

func (a *App) rulesResetDialog() {
	ui.Dialog(a.rulesResetOpen, func(panel ui.Element) {
		dialogColumn(panel, 460, currentTheme().Space(3)).Children(func() {
			ui.Text(a.T("rules.resetConfirmTitle")).Style(titleStyle())
			ui.Text(a.T("rules.resetConfirmBody"))
			ui.Row().Style(s.Gap(currentTheme().Space(2)), s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Grow(1))
				ui.Button(a.T("updates.cancel")).OnClick(func() { a.rulesResetOpen.Set(false) })
				ui.PrimaryButton(a.T("rules.resetConfirmAction")).OnClick(func() {
					a.rulesResetOpen.Set(false)
					a.resetRules()
				})
			})
		})
	})
}

func (a *App) botSkinsConfirmDialog() {
	ui.Dialog(a.botSkinsConfirmOpen, func(panel ui.Element) {
		dialogColumn(panel, 480, currentTheme().Space(3)).Children(func() {
			ui.Text(a.T("bi.skinsConfirmTitle")).Style(titleStyle())
			ui.Text(a.T("bi.skinsConfirmBody"))
			ui.Row().Style(s.Gap(currentTheme().Space(2)), s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Grow(1))
				ui.Button(a.T("updates.cancel")).OnClick(func() { a.botSkinsConfirmOpen.Set(false) })
				ui.PrimaryButton(a.T("bi.skinsConfirmAction")).OnClick(func() {
					a.botSkinsConfirmOpen.Set(false)
					a.applyBotItem("skins", true)
				})
			})
		})
	})
}

func (a *App) copyConsoleText(text string) {
	if text == "" {
		return
	}
	ui.Current().WriteClipboardThen(text, func(err error) {
		if err != nil {
			a.toast(a.T("common.copyFailed"))
			return
		}
		a.toast(a.T("cmd.copied"))
	})
}
