package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *App) playReadinessCard() {
	ui.Column().Style(cardStyle()).Children(func() {
		ui.Text(a.T("play.checkTitle")).Style(headingStyle())
		ui.Dynamic(func() {
			ready := a.csgo.Get() != "" && a.filesStatus() == "green" && a.patchStatus() == "green"
			title := a.T("play.notReady")
			status := func() string { return "yellow" }
			if ready {
				title = a.T("play.ready")
				status = func() string { return "green" }
			}
			ui.Row().Style(s.Gap(currentTheme().Space(2.5)), s.Align(s.Center)).Children(func() {
				statusDot(status)
				ui.Text(title).Style(s.FontWeight(s.Semibold))
				ui.Box().Style(s.Grow(1))
				ui.Button(a.T("play.openSettings")).OnClick(func() { a.page.Set(pageSettings) })
			})
		})
	})
}

func (a *App) gameplayPage() {
	ui.Column().Style(sectionStyle()).Children(func() {
		seg := ui.Segmented(a.gameplayTab,
			a.T("gameplay.rules"),
			a.T("skins.title"),
			a.T("gameplay.knives"),
			a.T("bi.title"))
		seg.Label(a.T("nav.gameplay"))
		seg.Style(s.Wrap(true))
		ui.Dynamic(func() {
			if a.csgo.Get() == "" && a.gameplayTab.Get() != gameplayTabLocalSkins {
				a.directoryPromptCard()
				return
			}
			switch a.gameplayTab.Get() {
			case gameplayTabLocalSkins:
				a.localSkinsPage()
			case gameplayTabKnives:
				a.dropKnivesPage()
			case gameplayTabItems:
				a.itemsPage()
			default:
				a.rulesPage()
			}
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
