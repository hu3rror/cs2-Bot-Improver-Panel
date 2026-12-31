package main

import (
	"context"
	"errors"
	"log"
	"runtime"
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

type panelUpdate struct {
	Version string
	Notes   string
	raw     *mygo.Update
}
type updateCheckState int

const (
	updateCheckIdle updateCheckState = iota
	updateCheckRunning
	updateCheckUpToDate
	updateCheckFailed
	updateCheckAvailable
)

type updateService interface {
	CheckPanelUpdate(context.Context) (*panelUpdate, error)
	InstallPanelUpdate(context.Context, *panelUpdate, func(int64, int64)) error
	Relaunch()
}

type mygoUpdateService struct{}

func (mygoUpdateService) PanelUpdateManaged() bool {
	return runtime.GOOS == "linux" && !mygo.Updater.Enabled()
}

func (mygoUpdateService) CheckPanelUpdate(ctx context.Context) (*panelUpdate, error) {
	up, err := mygo.Updater.Check(ctx)
	if errors.Is(err, mygo.ErrUpdatesDisabled) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if up == nil {
		return nil, nil
	}
	return &panelUpdate{Version: up.Version, Notes: up.Notes, raw: up}, nil
}

func (mygoUpdateService) InstallPanelUpdate(ctx context.Context, up *panelUpdate, progress func(int64, int64)) error {
	if up == nil || up.raw == nil {
		return errors.New("no available update")
	}
	return up.raw.Install(ctx, progress)
}

func (mygoUpdateService) Relaunch() {
	mygo.App.Relaunch()
}

func (a *App) panelUpdateManaged() bool {
	s, ok := a.updates.(interface{ PanelUpdateManaged() bool })
	return ok && s.PanelUpdateManaged()
}

func (a *App) runOnUI(fn func()) {
	if a.win != nil {
		a.win.Update(fn)
		return
	}
	if a.postUI != nil {
		a.postUI(fn)
		return
	}
	fn()
}

func (a *App) performUpdateCheck() {
	up, err := a.updates.CheckPanelUpdate(context.Background())
	if err != nil {
		log.Printf("panel update check: %v", err)
		a.runOnUI(func() { a.updateState.Set(updateCheckFailed) })
	} else if up != nil {
		a.runOnUI(func() {
			a.updateInfo.Set(up)
			a.updateState.Set(updateCheckAvailable)
		})
	} else {
		a.runOnUI(func() {
			a.updateInfo.Set(nil)
			a.updateState.Set(updateCheckUpToDate)
		})
	}
	if a.components != nil {
		catalog := a.resolveUpstreamCatalog()
		a.runOnUI(func() { a.setUpstreamCatalog(catalog) })
		tag, err := a.components.LatestUpstreamTag(context.Background())
		if err != nil {
			log.Printf("upstream patch check: %v", err)
			a.runOnUI(func() {
				a.upstreamTag.Set("")
				a.upstreamHasUpdate.Set(false)
			})
			return
		}
		a.runOnUI(func() {
			a.upstreamTag.Set(tag)
			isNew := tag != "" && tag != a.cfg.UpstreamTag
			a.upstreamHasUpdate.Set(isNew)
			if isNew {
				a.cfg.UpstreamTag = tag
				a.saveConfig()
			}
		})
	}
}

func (a *App) beginUpdateCheck() bool {
	if a.updates == nil || a.updateState.Peek() == updateCheckRunning {
		return false
	}
	if !a.checkInFlight.CompareAndSwap(false, true) {
		return false
	}
	a.updateInfo.Set(nil)
	a.updateState.Set(updateCheckRunning)
	return true
}

func (a *App) checkUpdatesOnce() {
	if !a.beginUpdateCheck() {
		return
	}
	defer a.checkInFlight.Store(false)
	a.performUpdateCheck()
}

func upstreamReleaseURL(tag string) string {
	return projectURL + "/releases/tag/" + tag
}

func (a *App) openUpstreamRelease() {
	tag := a.upstreamTag.Get()
	if tag == "" {
		return
	}
	if err := mygo.Shell.OpenExternal(upstreamReleaseURL(tag)); err != nil {
		a.fail(err)
	}
}

func (a *App) startUpdateCheck() {
	if !a.beginUpdateCheck() {
		return
	}
	go func() {
		defer a.checkInFlight.Store(false)
		a.performUpdateCheck()
	}()
}

func (a *App) installPanelUpdate() {
	up := a.updateInfo.Get()
	if up == nil || a.updating.Get() {
		return
	}
	a.updating.Set(true)
	a.updateProgress.Set(-1)
	go func() {
		err := a.updates.InstallPanelUpdate(context.Background(), up, func(downloaded, total int64) {
			fraction := -1.0
			if total > 0 {
				fraction = float64(downloaded) / float64(total)
			}
			a.runOnUI(func() { a.updateProgress.Set(fraction) })
		})
		finish := func(noticeKey string) {
			a.runOnUI(func() {
				a.updating.Set(false)
				a.updateOpen.Set(false)
				if noticeKey != "" {
					a.notice.Set(a.T(noticeKey))
				}
			})
		}
		if err != nil {
			log.Printf("panel update install: %v", err)
			finish("updates.installFailed")
			return
		}
		finish("")
		a.updates.Relaunch()
	}()
}

func (a *App) updateButtonLabel() string {
	if up := a.updateInfo.Get(); up != nil {
		return a.Tf("app.update", map[string]string{"tag": up.Version})
	}
	return ""
}

func (a *App) updateDialog() {
	ui.Dialog(a.updateOpen, func(panel ui.Element) {
		up := a.updateInfo.Peek()
		if up == nil {
			return
		}
		dialogColumn(panel, 460, currentTheme().Space(3)).Children(func() {
			ui.Text(a.T("updates.confirmTitle")).Style(titleStyle())
			ui.Text(a.Tf("settings.version", map[string]string{"v": up.Version}))
			if up.Notes != "" {
				ui.Text(up.Notes)
			}
			ui.Row().Style(s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Grow(1))
				ui.Button(a.T("updates.cancel")).Disabled(func() bool { return a.updating.Get() }).OnClick(func() { a.updateOpen.Set(false) })
				ui.Show(func() bool { return !a.updating.Get() }, func() {
					ui.PrimaryButton(a.T("updates.install")).OnClick(func() { a.installPanelUpdate() })
				})
			})
			ui.Show(a.updating, func() {
				ui.Text(a.T("updates.progress"))
				ui.ProgressBar(func() float64 { return a.updateProgress.Get() }).Label(a.T("updates.progress"))
			})
		})
	})
}

func (a *App) resolveUpstreamCatalog() core.Catalog {
	catalog, result := a.components.LoadCatalog(context.Background())
	if result.Err != nil {
		log.Printf("upstream catalog: %v", result.Err)
	}
	return catalog
}

func (a *App) setUpstreamCatalog(catalog core.Catalog) {
	a.upstreamCatalog.Set(catalog)
	a.upstreamCatalogRev++
	a.refreshUpstreamStatus(a.csgoPath(), true)
	a.refresh(false)
}

func catalogEntryByTag(catalog core.Catalog, tag, platform string) (core.CatalogEntry, bool) {
	wantPlatform, err := core.NormalizePlatform(platform)
	if err != nil {
		return core.CatalogEntry{}, false
	}
	for _, entry := range catalog.Entries {
		entryPlatform, err := core.NormalizePlatform(entry.Platform)
		if err != nil {
			continue
		}
		if entry.Tag == tag && entryPlatform == wantPlatform {
			return entry, true
		}
	}
	return core.CatalogEntry{}, false
}

func notInstalledPatchInspection() core.UpstreamPatchInspection {
	return core.UpstreamPatchInspection{Installed: core.InstalledPatch{State: core.InstalledStateNotInstalled}}
}

func (a *App) refreshUpstreamStatus(csgo string, force bool) {
	if csgo == "" {
		a.upstreamInstalled.Set(core.InstalledPatch{State: core.InstalledStateNotInstalled})
		a.upstreamVerified.Set(nil)
		a.upstreamPatchCheck.Set(notInstalledPatchInspection())
		a.upstreamUninstallCheck.Set(core.UpstreamPatchUninstallInspection{})
		a.upstreamAdoptionCheck.Set(core.LegacyAdoptionInspection{})
		a.upstreamStatusCSGO = ""
		a.upstreamStatusRev = a.upstreamCatalogRev
		return
	}
	if !force && a.upstreamStatusCSGO == csgo && a.upstreamStatusRev == a.upstreamCatalogRev {
		return
	}
	catalog := a.upstreamCatalog.Peek()
	var inspection core.UpstreamPatchInspection
	if a.components != nil {
		inspection = a.components.InspectUpstreamPatch(csgo, catalog)
		a.upstreamUninstallCheck.Set(a.components.InspectUpstreamUninstall(csgo, a.stateDir()))
		a.upstreamAdoptionCheck.Set(a.components.InspectLegacyAdoption(csgo, a.stateDir(), catalog))
	} else {
		inspection = notInstalledPatchInspection()
		a.upstreamUninstallCheck.Set(core.UpstreamPatchUninstallInspection{})
		a.upstreamAdoptionCheck.Set(core.LegacyAdoptionInspection{})
	}
	a.upstreamPatchCheck.Set(inspection)
	a.upstreamInstalled.Set(inspection.Installed)
	a.upstreamVerified.Set(inspection.VerifiedEntry)
	a.upstreamStatusCSGO = csgo
	a.upstreamStatusRev = a.upstreamCatalogRev
}

func (a *App) maybePromptUpstreamInstall() {
	if a.upstreamInstallPrompted || a.firstRun.Peek() || a.installingUpstream.Peek() {
		return
	}
	if a.csgoPath() == "" || a.stateDir() == "" {
		return
	}
	if a.upstreamInstalled.Peek().State != core.InstalledStateNotInstalled {
		return
	}
	entry := a.upstreamActionEntry()
	if entry == nil {
		return
	}
	a.upstreamInstallPrompted = true
	a.openUpstreamInstall(entry)
}

func (a *App) upstreamActionEntry() *core.CatalogEntry {
	entry := a.upstreamVerified.Get()
	if entry == nil {
		return nil
	}
	if a.components == nil {
		return nil
	}
	installed := a.upstreamInstalled.Get()
	if installed.State == core.InstalledStateInstalled && installed.Tag == entry.Tag {
		return nil
	}
	return entry
}

func (a *App) upstreamActionLabel() string {
	entry := a.upstreamActionEntry()
	if entry == nil {
		return ""
	}
	key := "upstream.install"
	if a.upstreamInstalled.Get().State == core.InstalledStateInstalled {
		key = "upstream.update"
	}
	return a.Tf(key, map[string]string{"tag": entry.Tag})
}

func (a *App) upstreamInstalledLabel() string {
	installed := a.upstreamInstalled.Get()
	uninstall := a.upstreamUninstallCheck.Peek()
	if installed.State != core.InstalledStateInstalled && uninstall.ManifestOwned && uninstall.Tag != "" {
		return a.Tf("upstream.installed", map[string]string{"tag": uninstall.Tag})
	}
	switch installed.State {
	case core.InstalledStateInstalled:
		return a.Tf("upstream.installed", map[string]string{"tag": installed.Tag})
	case core.InstalledStateUnknown:
		return a.T("upstream.unknownInstalled")
	default:
		return a.T("upstream.notInstalled")
	}
}

func (a *App) upstreamVerifiedLabel() string {
	entry := a.upstreamVerified.Get()
	if entry == nil {
		if uninstall := a.upstreamUninstallCheck.Peek(); uninstall.ManifestOwned && uninstall.Tag != "" {
			return ""
		}
		return a.T("upstream.noVerified")
	}
	return a.Tf("upstream.verified", map[string]string{"tag": entry.Tag})
}

func (a *App) upstreamPlatformLabel() string {
	platform := a.upstreamPatchCheck.Peek().Platform
	if platform == "" {
		return ""
	}
	return a.Tf("upstream.platform", map[string]string{"platform": a.T("platform." + platform)})
}

func (a *App) upstreamConfirmTitle(entry core.CatalogEntry) string {
	if a.upstreamInstalled.Get().State == core.InstalledStateInstalled {
		return a.Tf("upstream.confirmUpdate", map[string]string{"tag": entry.Tag})
	}
	return a.Tf("upstream.confirmInstall", map[string]string{"tag": entry.Tag})
}

func (a *App) openUpstreamInstall(entry *core.CatalogEntry) {
	if entry == nil {
		return
	}
	a.upstreamTarget.Set(entry)
	a.upstreamOpen.Set(true)
}

func (a *App) installUpstreamPatch() {
	entry := a.upstreamTarget.Peek()
	if entry == nil || a.installingUpstream.Get() {
		return
	}
	svc := a.components
	if svc == nil {
		log.Printf("upstream patch install: service unavailable")
		a.notice.Set(a.T("upstream.failed"))
		return
	}
	csgo := a.csgoPath()
	if csgo == "" {
		log.Printf("upstream patch install: CS2 directory not set")
		a.notice.Set(a.T("upstream.failed"))
		return
	}
	var installedEntry *core.CatalogEntry
	if installed := a.upstreamInstalled.Get(); installed.State == core.InstalledStateInstalled {
		if installedCatalogEntry, ok := catalogEntryByTag(a.upstreamCatalog.Peek(), installed.Tag, entry.Platform); ok {
			installedEntry = &installedCatalogEntry
		}
	}
	target := *entry
	request := core.UpstreamPatchInstallRequest{
		CSGO:           csgo,
		Entry:          target,
		InstalledEntry: installedEntry,
		StateDir:       a.stateDir(),
		Difficulty:     a.cfg.Difficulty,
	}
	a.installingUpstream.Set(true)
	a.upstreamProgress.Set(-1)
	go func() {
		result, err := svc.InstallUpstreamPatch(context.Background(), request, func(done, total int64) {
			fraction := -1.0
			if total > 0 {
				fraction = float64(done) / float64(total)
			}
			a.runOnUI(func() { a.upstreamProgress.Set(fraction) })
		})
		if err != nil {
			log.Printf("upstream patch install: %v", err)
			a.runOnUI(func() {
				a.installingUpstream.Set(false)
				a.upstreamOpen.Set(false)
				a.patchOpen.Set(false)
				a.upstreamProgress.Set(-1)
				a.notice.Set(a.T("upstream.failed"))
				a.syncLocalSkinsAfterUpstreamFailure()
				a.refresh(false)
			})
			return
		}
		a.runOnUI(func() {
			a.installingUpstream.Set(false)
			a.upstreamOpen.Set(false)
			a.patchOpen.Set(false)
			a.upstreamProgress.Set(-1)
			a.upstreamTarget.Set(nil)
			a.turnOffLocalSkinsFeature()
			log.Printf("upstream patch installed: %s", target.Tag)
			if result.BackupCount > 0 {
				a.notice.Set(a.Tf("upstream.successPreInstallFileBackup", map[string]string{
					"tag":   target.Tag,
					"count": strconv.Itoa(result.BackupCount),
					"dir":   result.BackupDir,
				}))
			} else {
				a.notice.Set(a.Tf("upstream.success", map[string]string{"tag": target.Tag}))
			}
			a.refreshPreInstallFileBackups()
			a.refreshUpstreamStatus(csgo, true)
			a.refresh(false)
			if result.CustomDifficultyError != nil {
				var customErr *core.CustomDifficultyError
				if errors.As(result.CustomDifficultyError, &customErr) {
					if level := customOutcomeDifficulty(customErr.Outcome); level != "" {
						a.cfg.Difficulty = level
					}
				}
				a.customPreviewing = false
				a.refresh(false)
				a.saveConfig()
				a.fail(result.CustomDifficultyError)
			}
		})
	}()
}

func (a *App) upstreamDialog() {
	ui.Dialog(a.upstreamOpen, func(panel ui.Element) {
		entry := a.upstreamTarget.Peek()
		if entry == nil {
			return
		}
		dialogColumn(panel, 460, currentTheme().Space(3)).Children(func() {
			ui.Text(a.upstreamConfirmTitle(*entry)).Style(titleStyle())
			ui.Text(a.T("upstream.confirmRequirement"))
			ui.Show(func() bool { return a.localSkins.Peek().Plugin.Installed || a.localSkinsFeature.Peek() }, func() {
				ui.Text(a.T("upstream.confirmResetsLocalSkins"))
			})
			ui.Show(func() bool { return a.upstreamPlatformLabel() != "" }, func() {
				ui.Text(a.upstreamPlatformLabel()).Style(s.Of(smallStyle(), s.TextColor(s.Palette.TextMuted)))
			})
			ui.Row().Style(s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Grow(1))
				ui.Button(a.T("updates.cancel")).Disabled(func() bool { return a.installingUpstream.Get() }).OnClick(func() { a.upstreamOpen.Set(false) })
				ui.Show(func() bool { return !a.installingUpstream.Get() }, func() {
					ui.PrimaryButton(a.T("upstream.confirmButton")).OnClick(func() { a.installUpstreamPatch() })
				})
			})
			ui.Show(a.installingUpstream, func() {
				ui.Text(a.T("upstream.progress"))
				ui.ProgressBar(func() float64 { return a.upstreamProgress.Get() }).Label(a.T("upstream.progress"))
			})
		})
	})
}

func (a *App) openUpstreamUninstall() {
	if a.uninstallingUpstream.Get() {
		return
	}
	inspection := a.upstreamUninstallCheck.Get()
	if a.components != nil {
		inspection = a.components.InspectUpstreamUninstall(a.csgoPath(), a.stateDir())
		a.upstreamUninstallCheck.Set(inspection)
	}
	a.upstreamUninstallResult.Set(nil)
	a.upstreamUninstallError.Set("")
	a.upstreamUninstallProgress.Set(-1)
	a.upstreamUninstallOpen.Set(true)
}

func (a *App) adoptionActionErrorText(err error, fallback string) string {
	if err == nil {
		return ""
	}
	switch classifyError(err).Code {
	case "E1045":
		return a.T("upstream.uninstallCs2Running")
	case "E1046":
		return a.T("upstream.uninstallRequiresOnline") + " " + a.T("upstream.uninstallManualSwitch")
	case "E1047", "E1048":
		return a.errTextMsg(err.Error())
	}
	return fallback
}

func (a *App) uninstallErrorText(err error) string {
	return a.adoptionActionErrorText(err, a.T("upstream.uninstallFailed"))
}

func (a *App) uninstallUpstreamPatch() {
	if a.uninstallingUpstream.Get() {
		return
	}
	svc := a.components
	if svc == nil {
		log.Printf("upstream patch uninstall: service unavailable")
		a.upstreamUninstallError.Set(a.T("upstream.uninstallFailed"))
		return
	}
	csgo := a.csgoPath()
	request := core.UpstreamPatchUninstallRequest{CSGO: csgo, StateDir: a.stateDir()}
	a.uninstallingUpstream.Set(true)
	a.upstreamUninstallProgress.Set(-1)
	a.upstreamUninstallError.Set("")
	a.upstreamUninstallResult.Set(nil)
	go func() {
		result, err := svc.UninstallUpstreamPatch(context.Background(), request, func(done, total int64) {
			fraction := -1.0
			if total > 0 {
				fraction = float64(done) / float64(total)
			}
			a.runOnUI(func() { a.upstreamUninstallProgress.Set(fraction) })
		})
		a.runOnUI(func() {
			a.uninstallingUpstream.Set(false)
			a.upstreamUninstallProgress.Set(-1)
			if err != nil {
				log.Printf("upstream patch uninstall: %v", err)
				if result.Incomplete || errors.Is(err, core.ErrUninstallIncomplete) {
					res := result
					a.upstreamUninstallResult.Set(&res)
					a.notice.Set(a.uninstallErrorText(err))
				} else {
					a.upstreamUninstallError.Set(a.uninstallErrorText(err))
					a.notice.Set(a.T("upstream.uninstallFailed"))
				}
				a.syncLocalSkinsAfterUpstreamFailure()
				a.refreshPreInstallFileBackups()
				a.refreshUpstreamStatus(csgo, true)
				a.refresh(false)
				return
			}
			res := result
			if res.Tag == "" {
				res.Tag = a.upstreamUninstallCheck.Peek().Tag
			}
			a.upstreamUninstallResult.Set(&res)
			a.turnOffLocalSkinsFeature()
			a.notice.Set(a.Tf("upstream.uninstallSuccess", map[string]string{"tag": res.Tag}))
			a.refreshPreInstallFileBackups()
			a.refreshUpstreamStatus(csgo, true)
			a.refresh(false)
		})
	}()
}

func (a *App) upstreamResultList(titleKey string, paths []string) {
	if len(paths) == 0 {
		return
	}
	muted := s.Of(smallStyle(), s.TextColor(s.Palette.TextMuted))
	ui.Text(a.T(titleKey)).Style(s.Of(smallStyle(), s.FontWeight(s.Semibold), s.BreakAll(true)))
	ui.ScrollView().Style(s.Height(72), s.Width(s.Fill), s.MinWidth(0)).Children(func() {
		ui.Column().Style(s.Gap(currentTheme().Space(0.5)), s.Width(s.Fill), s.MinWidth(0)).Children(func() {
			for _, p := range paths {
				ui.Text(p).Style(s.Of(muted, s.BreakAll(true)))
			}
		})
	})
}

func (a *App) upstreamUninstallResultView() {
	result := a.upstreamUninstallResult.Peek()
	if result == nil {
		return
	}
	muted := s.Of(smallStyle(), s.TextColor(s.Palette.TextMuted))
	danger := s.Of(smallStyle(), s.TextColor(s.Palette.Danger))
	ui.ScrollView().Style(s.Height(360), s.Width(s.Fill), s.MinWidth(0)).Children(func() {
		ui.Column().Style(s.Gap(currentTheme().Space(1.5)), s.Width(s.Fill), s.MinWidth(0)).Children(func() {
			if result.Incomplete {
				ui.Text(a.Tf("upstream.uninstallIncomplete", map[string]string{"paths": strings.Join(result.Residuals, ", ")})).Style(s.Of(danger, s.BreakAll(true)))
			} else {
				ui.Text(a.Tf("upstream.uninstallSuccess", map[string]string{"tag": result.Tag}))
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

func (a *App) upstreamUninstallDialog() {
	ui.Dialog(a.upstreamUninstallOpen, func(panel ui.Element) {
		muted := s.Of(smallStyle(), s.TextColor(s.Palette.TextMuted))
		danger := s.Of(smallStyle(), s.TextColor(s.Palette.Danger))
		dialogColumn(panel, 520, currentTheme().Space(3)).Children(func() {
			ui.Text(a.T("upstream.uninstallTitle")).Style(titleStyle())
			ui.Show(a.uninstallingUpstream, func() {
				ui.Text(a.T("upstream.uninstallProgress"))
				ui.ProgressBar(func() float64 { return a.upstreamUninstallProgress.Get() }).Label(a.T("upstream.uninstallProgress"))
			})
			ui.Show(func() bool { return a.upstreamUninstallResult.Get() != nil }, func() {
				ui.Dynamic(func() { a.upstreamUninstallResultView() })
			})
			ui.Show(func() bool { return a.upstreamUninstallResult.Get() == nil && !a.uninstallingUpstream.Get() }, func() {
				ui.Dynamic(func() {
					inspection := a.upstreamUninstallCheck.Get()
					eligible := inspection.Eligible
					if inspection.CS2Running {
						ui.Text(a.T("upstream.uninstallCs2Running")).Style(danger)
					} else if !inspection.Online {
						ui.Text(a.T("upstream.uninstallRequiresOnline")).Style(danger)
						ui.Text(a.T("upstream.uninstallManualSwitch")).Style(muted)
					} else if len(inspection.Dependents) > 0 {
						ui.Text(a.Tf("upstream.uninstallBlockedDependents", map[string]string{"components": strings.Join(inspection.Dependents, ", ")})).Style(danger)
					} else if eligible {
						ui.Text(a.Tf("upstream.uninstallConfirm", map[string]string{"tag": inspection.Tag}))
						ui.Text(a.T("upstream.uninstallRequirement"))
						ui.Show(func() bool { return inspection.LocalSkinsPresent }, func() {
							ui.Text(a.T("upstream.uninstallResetsLocalSkins"))
						})
					}
					if errText := a.upstreamUninstallError.Get(); errText != "" {
						ui.Text(errText).Style(danger)
					}
					ui.Row().Style(s.Align(s.Center)).Children(func() {
						ui.Box().Style(s.Grow(1))
						ui.Button(func() string {
							if eligible {
								return a.T("updates.cancel")
							}
							return a.T("common.dismiss")
						}).OnClick(func() { a.upstreamUninstallOpen.Set(false) })
						ui.Show(func() bool { return eligible }, func() {
							label := a.T("upstream.uninstallAction")
							if a.upstreamUninstallError.Get() != "" {
								label = a.T("upstream.uninstallRetry")
							}
							ui.PrimaryButton(label).OnClick(func() { a.uninstallUpstreamPatch() })
						})
					})
				})
			})
			ui.Show(func() bool { return a.upstreamUninstallResult.Get() != nil }, func() {
				ui.Row().Style(s.Align(s.Center)).Children(func() {
					ui.Box().Style(s.Grow(1))
					ui.Button(a.T("common.ok")).OnClick(func() { a.upstreamUninstallOpen.Set(false) })
				})
			})
		})
	})
}

func (a *App) openUpstreamAdoption() {
	if a.adoptingUpstream.Get() {
		return
	}
	inspection := a.upstreamAdoptionCheck.Get()
	if a.components != nil {
		inspection = a.components.InspectLegacyAdoption(a.csgoPath(), a.stateDir(), a.upstreamCatalog.Peek())
		a.upstreamAdoptionCheck.Set(inspection)
	}
	a.upstreamAdoptionResult.Set(nil)
	a.upstreamAdoptionError.Set("")
	a.upstreamAdoptionProgress.Set(-1)
	a.upstreamAdoptionSnapshot.Set("")
	a.upstreamAdoptionBackup.Set(false)
	a.upstreamAdoptionOpen.Set(true)
}

func (a *App) adoptionErrorText(err error) string {
	return a.adoptionActionErrorText(err, a.T("upstream.adoptFailed"))
}

func (a *App) backupLegacyCurrentFiles() {
	if a.adoptingUpstream.Get() {
		return
	}
	svc := a.components
	if svc == nil {
		log.Printf("upstream patch adoption backup: service unavailable")
		a.upstreamAdoptionError.Set(a.T("upstream.adoptFailed"))
		return
	}
	request := core.LegacyUpstreamPatchAdoptionRequest{
		CSGO:       a.csgoPath(),
		StateDir:   a.stateDir(),
		Catalog:    a.upstreamCatalog.Peek(),
		BackupOnly: true,
	}
	a.adoptingUpstream.Set(true)
	a.upstreamAdoptionBackup.Set(true)
	a.upstreamAdoptionProgress.Set(-1)
	a.upstreamAdoptionError.Set("")
	go func() {
		result, err := svc.AdoptLegacyUpstreamPatch(context.Background(), request, func(done, total int64) {
			fraction := -1.0
			if total > 0 {
				fraction = float64(done) / float64(total)
			}
			a.runOnUI(func() { a.upstreamAdoptionProgress.Set(fraction) })
		})
		a.runOnUI(func() {
			a.adoptingUpstream.Set(false)
			a.upstreamAdoptionBackup.Set(false)
			a.upstreamAdoptionProgress.Set(-1)
			if err != nil {
				log.Printf("upstream patch adoption backup: %v", err)
				a.upstreamAdoptionError.Set(a.adoptionErrorText(err))
				return
			}
			a.upstreamAdoptionSnapshot.Set(result.SnapshotArchive)
		})
	}()
}

func (a *App) adoptUpstreamPatch() {
	if a.adoptingUpstream.Get() {
		return
	}
	svc := a.components
	if svc == nil {
		log.Printf("upstream patch adoption: service unavailable")
		a.upstreamAdoptionError.Set(a.T("upstream.adoptFailed"))
		return
	}
	csgo := a.csgoPath()
	request := core.LegacyUpstreamPatchAdoptionRequest{
		CSGO:     csgo,
		StateDir: a.stateDir(),
		Catalog:  a.upstreamCatalog.Peek(),
		Confirm:  true,
	}
	a.adoptingUpstream.Set(true)
	a.upstreamAdoptionBackup.Set(false)
	a.upstreamAdoptionProgress.Set(-1)
	a.upstreamAdoptionError.Set("")
	a.upstreamAdoptionResult.Set(nil)
	go func() {
		result, err := svc.AdoptLegacyUpstreamPatch(context.Background(), request, func(done, total int64) {
			fraction := -1.0
			if total > 0 {
				fraction = float64(done) / float64(total)
			}
			a.runOnUI(func() { a.upstreamAdoptionProgress.Set(fraction) })
		})
		a.runOnUI(func() {
			a.adoptingUpstream.Set(false)
			a.upstreamAdoptionProgress.Set(-1)
			if err != nil {
				log.Printf("upstream patch adoption: %v", err)
				if result.Uninstall.Incomplete || errors.Is(err, core.ErrUninstallIncomplete) {
					res := result
					a.upstreamAdoptionResult.Set(&res)
					a.notice.Set(a.uninstallErrorText(err))
				} else {
					a.upstreamAdoptionError.Set(a.adoptionErrorText(err))
					a.notice.Set(a.T("upstream.adoptFailed"))
				}
				a.refreshPreInstallFileBackups()
				a.refreshUpstreamStatus(csgo, true)
				a.refresh(false)
				return
			}
			res := result
			if res.Tag == "" {
				res.Tag = a.upstreamAdoptionCheck.Peek().Tag
			}
			a.upstreamAdoptionResult.Set(&res)
			a.notice.Set(a.Tf("upstream.adoptSuccess", map[string]string{"tag": res.Tag}))
			a.refreshPreInstallFileBackups()
			a.refreshUpstreamStatus(csgo, true)
			a.refresh(false)
		})
	}()
}

func (a *App) upstreamAdoptionResultView() {
	result := a.upstreamAdoptionResult.Peek()
	if result == nil {
		return
	}
	muted := s.Of(smallStyle(), s.TextColor(s.Palette.TextMuted))
	danger := s.Of(smallStyle(), s.TextColor(s.Palette.Danger))
	ui.ScrollView().Style(s.Height(360), s.Width(s.Fill), s.MinWidth(0)).Children(func() {
		ui.Column().Style(s.Gap(currentTheme().Space(1.5)), s.Width(s.Fill), s.MinWidth(0)).Children(func() {
			if result.Uninstall.Incomplete {
				ui.Text(a.Tf("upstream.uninstallIncomplete", map[string]string{"paths": strings.Join(result.Uninstall.Residuals, ", ")})).Style(s.Of(danger, s.BreakAll(true)))
			} else {
				ui.Text(a.Tf("upstream.adoptSuccess", map[string]string{"tag": result.Tag})).Style(s.BreakAll(true))
			}
			if result.SnapshotArchive != "" {
				ui.Text(a.Tf("upstream.adoptSnapshotArchive", map[string]string{"path": result.SnapshotArchive})).Style(s.Of(muted, s.BreakAll(true)))
			}
			if result.ManifestPath != "" {
				ui.Text(a.Tf("upstream.adoptManifestPath", map[string]string{"path": result.ManifestPath})).Style(s.Of(muted, s.BreakAll(true)))
			}
			a.upstreamResultList("upstream.uninstallResultResiduals", result.Uninstall.Residuals)
			a.upstreamResultList("upstream.uninstallResultRemoved", result.Uninstall.Removed)
			a.upstreamResultList("upstream.uninstallResultRestored", result.Uninstall.Restored)
			a.upstreamResultList("upstream.uninstallResultBackedUp", result.Uninstall.BackedUp)
			a.upstreamResultList("upstream.uninstallResultSkipped", result.Uninstall.SkippedUnowned)
			if result.Uninstall.BackupArchive != "" {
				ui.Text(a.Tf("upstream.uninstallBackupArchive", map[string]string{"path": result.Uninstall.BackupArchive})).Style(s.Of(muted, s.BreakAll(true)))
			}
		})
	})
}

func (a *App) upstreamAdoptionDialog() {
	ui.Dialog(a.upstreamAdoptionOpen, func(panel ui.Element) {
		muted := s.Of(smallStyle(), s.TextColor(s.Palette.TextMuted))
		danger := s.Of(smallStyle(), s.TextColor(s.Palette.Danger))
		dialogColumn(panel, 560, currentTheme().Space(3)).Children(func() {
			ui.Text(a.T("upstream.adoptTitle")).Style(titleStyle())
			ui.Show(a.adoptingUpstream, func() {
				ui.Text(func() string {
					if a.upstreamAdoptionBackup.Get() {
						return a.T("upstream.adoptBackupProgress")
					}
					return a.T("upstream.adoptProgress")
				})
				ui.ProgressBar(func() float64 { return a.upstreamAdoptionProgress.Get() }).Label(a.T("upstream.adoptProgress"))
			})
			ui.Show(func() bool { return a.upstreamAdoptionResult.Get() != nil }, func() {
				ui.Dynamic(func() { a.upstreamAdoptionResultView() })
			})
			ui.Show(func() bool { return a.upstreamAdoptionResult.Get() == nil && !a.adoptingUpstream.Get() }, func() {
				ui.Dynamic(func() {
					inspection := a.upstreamAdoptionCheck.Get()
					eligible := inspection.Eligible
					if inspection.LegacyDetected {
						ui.Text(a.Tf("upstream.adoptLegacyDetected", map[string]string{"tag": inspection.Tag}))
						ui.ScrollView().Style(s.Height(180), s.Width(s.Fill), s.MinWidth(0)).Children(func() {
							ui.Column().Style(s.Gap(currentTheme().Space(0.5)), s.Width(s.Fill)).Children(func() {
								ui.Text(a.T("upstream.adoptFilesTitle")).Style(s.Of(smallStyle(), s.FontWeight(s.Semibold)))
								for _, f := range inspection.Files {
									stateKey := "upstream.adoptFileMatching"
									switch f.State {
									case core.LegacyAdoptionFileModified:
										stateKey = "upstream.adoptFileModified"
									case core.LegacyAdoptionFileMissing:
										stateKey = "upstream.adoptFileMissing"
									}
									ui.Text(a.Tf("upstream.adoptFileLine", map[string]string{"state": a.T(stateKey), "path": f.Path})).Style(s.Of(muted, s.BreakAll(true)))
								}
								if len(inspection.MissingOriginalBackups) > 0 {
									ui.Text(a.Tf("upstream.adoptMissingOriginals", map[string]string{"count": strconv.Itoa(len(inspection.MissingOriginalBackups))})).Style(s.Of(danger, s.BreakAll(true)))
									for _, p := range inspection.MissingOriginalBackups {
										ui.Text(p).Style(s.Of(muted, s.BreakAll(true)))
									}
								}
								if snapshot := a.upstreamAdoptionSnapshot.Get(); snapshot != "" {
									ui.Text(a.Tf("upstream.adoptSnapshotArchive", map[string]string{"path": snapshot})).Style(s.Of(muted, s.BreakAll(true)))
								}
							})
						})
					}
					if inspection.CS2Running {
						ui.Text(a.T("upstream.uninstallCs2Running")).Style(danger)
					} else if !inspection.Online {
						ui.Text(a.T("upstream.uninstallRequiresOnline")).Style(danger)
						ui.Text(a.T("upstream.uninstallManualSwitch")).Style(muted)
					} else if len(inspection.Dependents) > 0 {
						ui.Text(a.Tf("upstream.uninstallBlockedDependents", map[string]string{"components": strings.Join(inspection.Dependents, ", ")})).Style(danger)
					} else if eligible && inspection.LegacyDetected {
						ui.Text(a.Tf("upstream.adoptConfirm", map[string]string{"tag": inspection.Tag}))
						ui.Text(a.T("upstream.adoptRequirement"))
						ui.Text(a.T("upstream.adoptCancelHint")).Style(muted)
					}
					if errText := a.upstreamAdoptionError.Get(); errText != "" {
						ui.Text(errText).Style(danger)
					}
					ui.Row().Style(s.Align(s.Center)).Children(func() {
						ui.Box().Style(s.Grow(1))
						ui.Button(func() string {
							if eligible && inspection.LegacyDetected {
								return a.T("updates.cancel")
							}
							return a.T("common.dismiss")
						}).OnClick(func() { a.upstreamAdoptionOpen.Set(false) })
						ui.Show(func() bool { return inspection.LegacyDetected }, func() {
							ui.Button(a.T("upstream.adoptBackup")).Disabled(func() bool { return a.adoptingUpstream.Get() }).OnClick(func() { a.backupLegacyCurrentFiles() })
						})
						ui.Show(func() bool { return eligible && inspection.LegacyDetected }, func() {
							label := a.T("upstream.adoptAction")
							if a.upstreamAdoptionError.Get() != "" {
								label = a.T("upstream.adoptRetry")
							}
							ui.PrimaryButton(label).OnClick(func() { a.adoptUpstreamPatch() })
						})
					})
				})
			})
			ui.Show(func() bool { return a.upstreamAdoptionResult.Get() != nil }, func() {
				ui.Row().Style(s.Align(s.Center)).Children(func() {
					ui.Box().Style(s.Grow(1))
					ui.Button(a.T("common.ok")).OnClick(func() { a.upstreamAdoptionOpen.Set(false) })
				})
			})
		})
	})
}

func (a *App) patchStatus() string {
	if a.csgo.Get() == "" {
		return "off"
	}
	check := a.upstreamPatchCheck.Get()
	switch check.Installed.State {
	case core.InstalledStateNotInstalled:
		return "off"
	case core.InstalledStateInstalled:
		if check.Verified {
			return "green"
		}
	}
	return "red"
}

func (a *App) patchHint() string {
	if a.csgo.Get() == "" {
		return "—"
	}
	check := a.upstreamPatchCheck.Get()
	if check.Installed.State == core.InstalledStateNotInstalled {
		return a.T("st.notInstalled")
	}
	if check.Installed.State == core.InstalledStateInstalled && check.Verified {
		return a.T("st.verified")
	}
	return a.T("st.unverified")
}

func (a *App) patchInstalledDetail() string {
	installed := a.upstreamPatchCheck.Get().Installed
	switch installed.State {
	case core.InstalledStateInstalled:
		return a.Tf("upstream.installed", map[string]string{"tag": installed.Tag})
	case core.InstalledStateUnknown:
		return a.T("upstream.unknownInstalled")
	default:
		return a.T("upstream.notInstalled")
	}
}

func (a *App) patchDetailsDialog() {
	ui.Dialog(a.patchOpen, func(panel ui.Element) {
		check := a.upstreamPatchCheck.Peek()
		muted := s.Of(smallStyle(), s.TextColor(s.Palette.TextMuted))
		dialogColumn(panel, 520, currentTheme().Space(3)).Children(func() {
			ui.Text(a.T("patch.title")).Style(titleStyle())
			ui.Text(func() string { return a.patchInstalledDetail() })
			ui.Text(a.Tf("patch.buildID", map[string]string{"buildID": func() string {
				if check.BuildID == "" {
					return a.T("patch.unknown")
				}
				return check.BuildID
			}()}))
			ui.Text(a.Tf("patch.metadata", map[string]string{"result": func() string {
				if check.MetadataMatch {
					return a.T("patch.matched")
				}
				return a.T("patch.notMatched")
			}()}))
			passed := 0
			failed := 0
			for _, module := range check.Compatibility.Modules {
				if !module.Supported {
					failed++
				}
			}
			for _, probe := range check.Compatibility.Probes {
				if probe.Supported {
					passed++
				} else {
					failed++
				}
			}
			ui.Text(a.Tf("patch.probes", map[string]string{
				"passed": strconv.Itoa(passed),
				"total":  strconv.Itoa(len(check.Compatibility.Probes)),
			}))
			if failed > 0 {
				ui.Text(a.T("patch.failed")).Style(s.Of(smallStyle(), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Danger)))
				ui.ScrollView().Style(s.Height(180), s.Width(s.Fill), s.MinWidth(0)).Children(func() {
					ui.Column().Style(s.Gap(currentTheme().Space(1.5)), s.Width(s.Fill), s.MinWidth(0)).Children(func() {
						for _, module := range check.Compatibility.Modules {
							if module.Supported {
								continue
							}
							ui.Text(module.Name).Style(s.Of(smallStyle(), s.FontWeight(s.Semibold), s.BreakAll(true)))
							if module.Detail != "" {
								ui.Text(module.Detail).Style(s.Of(tinyStyle(), s.TextColor(s.Palette.Danger)))
							}
						}
						for _, probe := range check.Compatibility.Probes {
							if probe.Supported {
								continue
							}
							ui.Text(probe.Name).Style(s.Of(smallStyle(), s.FontWeight(s.Semibold), s.BreakAll(true)))
							if probe.Detail != "" {
								ui.Text(probe.Detail).Style(s.Of(tinyStyle(), s.TextColor(s.Palette.Danger)))
							}
						}
					})
				})
			} else {
				ui.Text(a.T("patch.noFailed")).Style(muted)
			}
			ui.Row().Style(s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Grow(1))
				ui.Button(a.T("common.ok")).OnClick(func() { a.patchOpen.Set(false) })
				ui.Show(func() bool { return a.upstreamUninstallCheck.Get().ManifestOwned }, func() {
					ui.Button(a.T("upstream.uninstall")).Disabled(func() bool { return a.uninstallingUpstream.Get() }).OnClick(func() {
						a.patchOpen.Set(false)
						a.openUpstreamUninstall()
					})
				})
				ui.Show(func() bool { return a.upstreamActionEntry() != nil }, func() {
					ui.Button(func() string { return a.upstreamActionLabel() }).OnClick(func() {
						entry := a.upstreamActionEntry()
						a.patchOpen.Set(false)
						a.openUpstreamInstall(entry)
					})
				})
			})
		})
	})
}
