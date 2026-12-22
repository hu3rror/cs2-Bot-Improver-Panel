package main

import (
	"context"
	"errors"
	"log"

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

type mygoUpdateService struct{}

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
		finish := func(notice string) {
			a.runOnUI(func() {
				a.updating.Set(false)
				a.updateOpen.Set(false)
				if notice != "" {
					a.notice.Set(notice)
				}
			})
		}
		if err != nil {
			log.Printf("panel update install: %v", err)
			finish(a.T("updates.installFailed"))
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
		ui.Column().Style(s.Gap(12), s.Width(460)).Children(func() {
			ui.Text(a.T("updates.confirmTitle")).Style(title)
			ui.Text(a.Tf("settings.version", map[string]string{"v": up.Version})).Style(body)
			if up.Notes != "" {
				ui.Text(up.Notes).Style(body)
			}
			ui.Row().Style(s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Grow(1))
				ui.Button(a.T("updates.cancel")).Disabled(func() bool { return a.updating.Get() }).OnClick(func() { a.updateOpen.Set(false) })
				ui.Show(func() bool { return !a.updating.Get() }, func() {
					ui.PrimaryButton(a.T("updates.install")).OnClick(func() { a.installPanelUpdate() })
				})
			})
			ui.Show(a.updating, func() {
				ui.Text(a.T("updates.progress")).Style(body)
				ui.ProgressBar(func() float64 { return a.updateProgress.Get() }).Label(a.T("updates.progress"))
			})
		})
	})
}
