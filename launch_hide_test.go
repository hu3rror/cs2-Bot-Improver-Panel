package main

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

func TestHideOnLaunchSettingTogglePersists(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	cfg := core.DefaultConfig()
	cfg.FirstRunDone = true
	cfg.Language = "english"
	a := newApp(cfgPath, cfg)
	if !a.hideOnLaunch.Peek() {
		t.Fatal("hideOnLaunch signal should start on")
	}
	tt := ui.NewTester(a.view, 980, 900)
	tt.Frame()
	if err := tt.Click(a.T("nav.settings")); err != nil {
		t.Fatalf("click Settings: %v", err)
	}
	tt.Frame()
	if err := tt.Click(a.T("settings.hideOnLaunch")); err != nil {
		t.Fatalf("click hide on launch: %v", err)
	}
	tt.Frame()
	if a.hideOnLaunch.Peek() {
		t.Fatal("checkbox did not turn hideOnLaunch off")
	}
	saved, err := core.LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if saved.HideOnLaunch {
		t.Fatal("hide_on_launch=false not saved")
	}
}

func recordPanelHides(t *testing.T) *[]*mygo.Window {
	t.Helper()
	var hidden []*mygo.Window
	prev := hidePanelWindow
	hidePanelWindow = func(w *mygo.Window) { hidden = append(hidden, w) }
	t.Cleanup(func() { hidePanelWindow = prev })
	return &hidden
}

func TestLaunchHidesPanelAfterSuccessfulLaunch(t *testing.T) {
	requireIsolatedSteam(t)
	if runtime.GOOS == "windows" {
		t.Skip("fake Steam script requires a POSIX shell")
	}
	for _, mode := range []string{"bots", "online"} {
		t.Run(mode, func(t *testing.T) {
			a, _ := newLaunchTestApp(t, modeTestLocalConfig)
			a.cfg.SetMode(mode)
			a.tray = &mygo.Tray{}
			a.win = &mygo.Window{}
			hidden := recordPanelHides(t)
			installFakeSteamScript(t, false)
			tt := ui.NewTester(a.view, 980, 900)
			tt.Frame()
			if err := tt.Click("Start CS2"); err != nil {
				t.Fatalf("click launch: %v", err)
			}
			tt.Frame()
			if len(*hidden) != 1 || (*hidden)[0] != a.win {
				t.Fatalf("hidden windows = %v, want one hide of panel window", *hidden)
			}
		})
	}
}

func TestLaunchDoesNotHidePanelWhenDisabledOrWithoutTray(t *testing.T) {
	requireIsolatedSteam(t)
	if runtime.GOOS == "windows" {
		t.Skip("fake Steam script requires a POSIX shell")
	}
	for _, tc := range []struct {
		name  string
		setup func(*App)
	}{{
		name: "setting off",
		setup: func(a *App) {
			a.hideOnLaunch.Set(false)
			a.tray = &mygo.Tray{}
		},
	}, {
		name: "no tray",
		setup: func(a *App) {
			a.tray = nil
		},
	}, {
		name: "no window",
		setup: func(a *App) {
			a.tray = &mygo.Tray{}
			a.win = nil
		},
	}} {
		t.Run(tc.name, func(t *testing.T) {
			a, _ := newLaunchTestApp(t, modeTestLocalConfig)
			a.win = &mygo.Window{}
			tc.setup(a)
			hidden := recordPanelHides(t)
			installFakeSteamScript(t, false)
			tt := ui.NewTester(a.view, 980, 900)
			tt.Frame()
			if err := tt.Click("Start CS2"); err != nil {
				t.Fatalf("click launch: %v", err)
			}
			tt.Frame()
			if len(*hidden) != 0 {
				t.Fatalf("hidden windows = %v, want none", *hidden)
			}
		})
	}
}

func TestLaunchDoesNotHidePanelWhenLaunchFails(t *testing.T) {
	a, _ := newLaunchTestApp(t, modeTestLocalConfig)
	a.tray = &mygo.Tray{}
	a.win = &mygo.Window{}
	hidden := recordPanelHides(t)
	t.Setenv("PATH", t.TempDir())
	tt := ui.NewTester(a.view, 980, 900)
	tt.Frame()
	a.launch()
	if len(*hidden) != 0 {
		t.Fatalf("hidden windows = %v, want none on launch failure", *hidden)
	}
}
