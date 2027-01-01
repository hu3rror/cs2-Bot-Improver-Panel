package main

import (
	"path/filepath"
	"testing"

	"github.com/egoist/mygo"
	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

func TestHideOnCloseOnlyInBotModeWithTray(t *testing.T) {
	for _, tc := range []struct {
		name     string
		mode     string
		tray     *mygo.Tray
		quitting bool
		want     bool
	}{
		{name: "online quits", mode: "online", tray: &mygo.Tray{}, want: false},
		{name: "bots hides to tray", mode: "bots", tray: &mygo.Tray{}, want: true},
		{name: "bots without tray quits", mode: "bots", want: false},
		{name: "online quitting", mode: "online", tray: &mygo.Tray{}, quitting: true, want: false},
		{name: "bots quitting", mode: "bots", tray: &mygo.Tray{}, quitting: true, want: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := core.DefaultConfig()
			cfg.Mode = tc.mode
			a := newApp(filepath.Join(t.TempDir(), "config.json"), cfg)
			a.tray = tc.tray
			a.quitting = tc.quitting
			if got := a.hideOnClose(); got != tc.want {
				t.Fatalf("hideOnClose() = %v, want %v", got, tc.want)
			}
		})
	}
}
