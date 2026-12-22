package main

import (
	"bytes"
	"image/png"
	"path/filepath"
	"testing"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

func TestTrayIconPNG(t *testing.T) {
	cfg, err := png.DecodeConfig(bytes.NewReader(trayIconPNG))
	if err != nil {
		t.Fatalf("decode tray icon: %v", err)
	}
	if cfg.Width != 32 || cfg.Height != 32 {
		t.Fatalf("tray icon = %dx%d, want 32x32", cfg.Width, cfg.Height)
	}
}

func TestTrayMenuLabels(t *testing.T) {
	cfg := core.DefaultConfig()
	cfg.Language = "tchinese"
	a := newApp(filepath.Join(t.TempDir(), "config.json"), cfg)
	items := a.trayMenu().Items()
	if len(items) != 3 || items[0].Label != a.T("tray.show") || items[2].Label != a.T("tray.quit") {
		t.Fatalf("tray menu items = %+v", items)
	}
}
