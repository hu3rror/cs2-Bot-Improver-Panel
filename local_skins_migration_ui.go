package main

import (
	"context"
	"errors"
	"log"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

func (a *App) localSkinsLegacyErrorText(err error) string {
	switch {
	case errors.Is(err, core.ErrComponentLocked):
		return a.T("skins.errorLocked")
	case errors.Is(err, core.ErrLegacyLocalSkinParse):
		return a.T("skins.legacyErrorParse")
	case errors.Is(err, core.ErrLegacyLocalSkinInvalid):
		return a.T("skins.legacyErrorInvalid")
	case errors.Is(err, core.ErrLegacyLocalSkinRead):
		return a.T("skins.legacyErrorRead")
	case errors.Is(err, core.ErrLegacyLocalSkinBackup):
		return a.T("skins.legacyErrorBackup")
	case errors.Is(err, core.ErrLegacyLocalSkinRemove):
		return a.T("skins.legacyErrorRemove")
	default:
		return a.T("skins.legacyErrorFailed")
	}
}

func (a *App) localSkinsLegacySummary(legacy core.LocalSkinLegacyInspection) {
	muted := s.Of(smallStyle(), s.TextColor(s.Palette.TextMuted))
	ui.Text(a.T("skins.legacyBody")).Style(muted)
	ui.Text(a.T("skins.legacyFiles")).Style(s.Of(smallStyle(), s.FontWeight(s.Semibold)))
	for _, file := range legacy.Files {
		ui.Text(file).Style(s.Of(muted, s.BreakAll(true)))
	}
}

func (a *App) openLocalSkinsLegacyMigration() {
	if a.localSkinsMigrating.Get() {
		return
	}
	a.refreshLocalSkins(false)
	a.localSkinsLegacyResult.Set(nil)
	a.localSkinsLegacyError.Set("")
	a.localSkinsMigrationProgress.Set(-1)
	a.localSkinsLegacyOpen.Set(true)
}

func (a *App) migrateLocalSkinsLegacy() {
	if a.localSkinsMigrating.Get() {
		return
	}
	svc := a.components
	if svc == nil {
		a.localSkinsLegacyError.Set(a.T("skins.legacyErrorFailed"))
		return
	}
	request := core.LocalSkinLegacyMigrationRequest{
		CSGO:     a.csgoPath(),
		StateDir: a.stateDir(),
		Confirm:  true,
	}
	a.localSkinsMigrating.Set(true)
	a.localSkinsMigrationProgress.Set(-1)
	a.localSkinsLegacyError.Set("")
	a.localSkinsLegacyResult.Set(nil)
	go func() {
		result, err := svc.MigrateLegacyLocalSkins(context.Background(), request, func(done, total int64) {
			fraction := -1.0
			if total > 0 {
				fraction = float64(done) / float64(total)
			}
			a.runOnUI(func() { a.localSkinsMigrationProgress.Set(fraction) })
		})
		a.runOnUI(func() {
			a.localSkinsMigrating.Set(false)
			a.localSkinsMigrationProgress.Set(-1)
			if err != nil {
				log.Printf("legacy local skins migration: %v", err)
				a.localSkinsLegacyError.Set(a.localSkinsLegacyErrorText(err))
				a.refreshLocalSkins(false)
				return
			}
			res := result
			a.localSkinsLegacyResult.Set(&res)
			a.notice.Set(a.T("skins.legacySuccess"))
			a.refreshLocalSkins(false)
		})
	}()
}

func (a *App) localSkinsLegacyResultView() {
	result := a.localSkinsLegacyResult.Peek()
	if result == nil {
		return
	}
	ui.ScrollView().Style(s.Height(360), s.Width(s.Fill), s.MinWidth(0)).Children(func() {
		ui.Column().Style(s.Gap(currentTheme().Space(1.5)), s.Width(s.Fill), s.MinWidth(0)).Children(func() {
			ui.Text(a.T("skins.legacySuccess"))
			a.upstreamResultList("skins.legacyResultImported", result.Imported)
			a.upstreamResultList("skins.legacyResultRemoved", result.Removed)
			a.upstreamResultList("skins.legacyResultBackedUp", result.BackedUp)
		})
	})
}

func (a *App) localSkinsLegacyDialog() {
	ui.Dialog(a.localSkinsLegacyOpen, func(panel ui.Element) {
		muted := s.Of(smallStyle(), s.TextColor(s.Palette.TextMuted))
		danger := s.Of(smallStyle(), s.TextColor(s.Palette.Danger))
		dialogColumn(panel, 560, currentTheme().Space(3)).Children(func() {
			ui.Text(a.T("skins.legacyDialogTitle")).Style(titleStyle())
			ui.Show(a.localSkinsMigrating, func() {
				ui.Text(a.T("skins.legacyProgress"))
				ui.ProgressBar(func() float64 { return a.localSkinsMigrationProgress.Get() }).Label(a.T("skins.legacyProgress"))
			})
			ui.Show(func() bool { return a.localSkinsLegacyResult.Get() != nil && !a.localSkinsMigrating.Get() }, func() {
				ui.Dynamic(func() { a.localSkinsLegacyResultView() })
				ui.Row().Style(s.Align(s.Center)).Children(func() {
					ui.Box().Style(s.Grow(1))
					ui.Button(a.T("common.ok")).OnClick(func() { a.localSkinsLegacyOpen.Set(false) })
				})
			})
			ui.Show(func() bool { return a.localSkinsLegacyResult.Get() == nil && !a.localSkinsMigrating.Get() }, func() {
				ui.Dynamic(func() {
					legacy := a.localSkins.Get().Legacy
					if legacy.Detected {
						ui.Text(a.T("skins.legacyBody")).Style(muted)
						ui.Text(a.T("skins.legacyFiles")).Style(s.Of(smallStyle(), s.FontWeight(s.Semibold)))
						ui.ScrollView().Style(s.Height(180), s.Width(s.Fill), s.MinWidth(0)).Children(func() {
							ui.Column().Style(s.Gap(currentTheme().Space(0.5)), s.Width(s.Fill), s.MinWidth(0)).Children(func() {
								for _, file := range legacy.Files {
									ui.Text(file).Style(s.Of(muted, s.BreakAll(true)))
								}
							})
						})
						ui.Text(a.T("skins.legacyConfirm")).Style(muted)
					}
					if errText := a.localSkinsLegacyError.Get(); errText != "" {
						ui.Text(errText).Style(danger)
					}
					ui.Row().Style(s.Align(s.Center)).Children(func() {
						ui.Box().Style(s.Grow(1))
						ui.Button(a.T("updates.cancel")).OnClick(func() { a.localSkinsLegacyOpen.Set(false) })
						ui.Show(func() bool { return legacy.Detected }, func() {
							ui.PrimaryButton(a.T("skins.legacyConfirmAction")).OnClick(func() { a.migrateLocalSkinsLegacy() })
						})
					})
				})
			})
		})
	})
}
