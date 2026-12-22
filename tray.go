package main

import (
	_ "embed"
	"log"

	"github.com/egoist/mygo"
)

//go:embed data/tray.png
var trayIconPNG []byte

func (a *App) trayMenu() *mygo.Menu {
	return mygo.NewMenu([]*mygo.MenuItem{
		{Label: a.T("tray.show"), Click: func(*mygo.MenuItem, *mygo.Window) { a.showWindow() }},
		mygo.Separator(),
		{Label: a.T("tray.quit"), Role: mygo.RoleQuit},
	})
}

func (a *App) setupTray() {
	tray, err := mygo.NewTray(mygo.TrayOptions{
		ID:      "main",
		Icon:    trayIconPNG,
		ToolTip: appName,
		Menu:    a.trayMenu(),
	})
	if err != nil {
		log.Printf("tray: %v", err)
		return
	}
	tray.OnClick(a.showWindow)
	a.tray = tray
}

func (a *App) showWindow() {
	if a.win == nil {
		a.showPending = true
		return
	}
	a.win.Restore()
	a.win.Show()
	a.win.Focus()
}
