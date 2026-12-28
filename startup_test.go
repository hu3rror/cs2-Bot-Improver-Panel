package main

import (
	"path/filepath"
	"testing"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

func TestNewAppStartsWithComponentLifecycleServiceAndSeedCatalog(t *testing.T) {
	cfg := core.DefaultConfig()
	cfg.FirstRunDone = true
	cfg.Language = "english"
	a := newApp(filepath.Join(t.TempDir(), "config.json"), cfg)
	if a.components == nil {
		t.Fatal("components service is nil")
	}
	seed, err := core.SeedCatalog()
	if err != nil {
		t.Fatalf("SeedCatalog: %v", err)
	}
	got := a.upstreamCatalog.Get()
	if len(got.Entries) != len(seed.Entries) || len(got.Entries) == 0 || got.Entries[0].Tag != seed.Entries[0].Tag {
		t.Fatalf("upstream seed catalog missing at startup: %+v", got)
	}
}
