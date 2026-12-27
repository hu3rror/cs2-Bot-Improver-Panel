package main

import (
	"context"
	"errors"
	"log"
	"runtime"
	"strconv"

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
	LatestUpstreamTag(context.Context) (string, error)
}

type customUpstreamPatchService interface {
	InstallUpstreamPatchWithCustom(context.Context, string, core.CatalogEntry, *core.CatalogEntry, func(int64, int64), string, string) (core.PatchInstallResult, error)
}
type catalogSource interface {
	Seed() core.Catalog
	Load(context.Context) (core.Catalog, core.CatalogLoadResult)
}

type upstreamPatchService interface {
	InstallUpstreamPatch(context.Context, string, core.CatalogEntry, *core.CatalogEntry, func(int64, int64)) (core.PatchInstallResult, error)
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

func (mygoUpdateService) LatestUpstreamTag(ctx context.Context) (string, error) {
	return core.LatestReleaseTag(ctx)
}

type mygoUpstreamPatchService struct{}

func (a *App) panelUpdateManaged() bool {
	s, ok := a.updates.(interface{ PanelUpdateManaged() bool })
	return ok && s.PanelUpdateManaged()
}

func (mygoUpstreamPatchService) InstallUpstreamPatch(ctx context.Context, csgo string, entry core.CatalogEntry, installedEntry *core.CatalogEntry, progress func(int64, int64)) (core.PatchInstallResult, error) {
	return core.InstallUpstreamPatch(ctx, csgo, entry, installedEntry, progress)
}

func (mygoUpstreamPatchService) InstallUpstreamPatchWithCustom(ctx context.Context, csgo string, entry core.CatalogEntry, installedEntry *core.CatalogEntry, progress func(int64, int64), stateDir, recorded string) (core.PatchInstallResult, error) {
	return core.InstallUpstreamPatchWithCustom(ctx, csgo, entry, installedEntry, progress, stateDir, recorded)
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
	if a.catalogSource != nil {
		catalog := a.resolveUpstreamCatalog()
		a.runOnUI(func() { a.setUpstreamCatalog(catalog) })
	}
	tag, err := a.updates.LatestUpstreamTag(context.Background())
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
		ui.Column().Style(s.Gap(currentTheme().Space(3)), s.Width(460)).Children(func() {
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
	catalog, result := a.catalogSource.Load(context.Background())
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

func (a *App) refreshUpstreamStatus(csgo string, force bool) {
	if csgo == "" {
		a.upstreamInstalled.Set(core.InstalledPatch{State: core.InstalledStateNotInstalled})
		a.upstreamVerified.Set(nil)
		a.upstreamPatchCheck.Set(core.UpstreamPatchInspection{Installed: core.InstalledPatch{State: core.InstalledStateNotInstalled}})
		a.upstreamStatusCSGO = ""
		a.upstreamStatusRev = a.upstreamCatalogRev
		return
	}
	if !force && a.upstreamStatusCSGO == csgo && a.upstreamStatusRev == a.upstreamCatalogRev {
		return
	}
	catalog := a.upstreamCatalog.Peek()
	inspection := core.InspectUpstreamPatch(csgo, catalog)
	a.upstreamPatchCheck.Set(inspection)
	a.upstreamInstalled.Set(inspection.Installed)
	a.upstreamVerified.Set(inspection.VerifiedEntry)
	a.upstreamStatusCSGO = csgo
	a.upstreamStatusRev = a.upstreamCatalogRev
}

func (a *App) upstreamActionEntry() *core.CatalogEntry {
	entry := a.upstreamVerified.Get()
	if entry == nil {
		return nil
	}
	if a.upstreams == nil {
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
	svc := a.upstreams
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
	a.installingUpstream.Set(true)
	a.upstreamProgress.Set(-1)
	go func() {
		install := func(progress func(int64, int64)) (core.PatchInstallResult, error) {
			return svc.InstallUpstreamPatch(context.Background(), csgo, target, installedEntry, progress)
		}
		if custom, ok := svc.(customUpstreamPatchService); ok {
			install = func(progress func(int64, int64)) (core.PatchInstallResult, error) {
				return custom.InstallUpstreamPatchWithCustom(context.Background(), csgo, target, installedEntry, progress, a.stateDir(), a.cfg.Difficulty)
			}
		}
		result, err := install(func(done, total int64) {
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
					switch customErr.Outcome {
					case core.CustomOutcomeLastGood:
						a.cfg.Difficulty = core.CustomDifficultyLevel
					case core.CustomOutcomeMedium:
						a.cfg.Difficulty = "Medium"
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
		ui.Column().Style(s.Gap(currentTheme().Space(3)), s.Width(460)).Children(func() {
			ui.Text(a.upstreamConfirmTitle(*entry)).Style(titleStyle())
			ui.Text(a.T("upstream.confirmRequirement"))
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
		ui.Column().Style(s.Gap(currentTheme().Space(3)), s.Width(520)).Children(func() {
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
				ui.ScrollView().Style(s.Height(180)).Children(func() {
					ui.Column().Style(s.Gap(currentTheme().Space(1.5))).Children(func() {
						for _, module := range check.Compatibility.Modules {
							if module.Supported {
								continue
							}
							ui.Text(module.Name).Style(s.Of(smallStyle(), s.FontWeight(s.Semibold)))
							if module.Detail != "" {
								ui.Text(module.Detail).Style(s.Of(tinyStyle(), s.TextColor(s.Palette.Danger)))
							}
						}
						for _, probe := range check.Compatibility.Probes {
							if probe.Supported {
								continue
							}
							ui.Text(probe.Name).Style(s.Of(smallStyle(), s.FontWeight(s.Semibold)))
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
