package main

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

func TestNewAppKeepsSeedCatalogWhenCatalogSourceConstructionFails(t *testing.T) {
	cfg := core.DefaultConfig()
	cfg.FirstRunDone = true
	cfg.Language = "english"
	a := newAppWithCatalogSource(filepath.Join(t.TempDir(), "config.json"), cfg, func() (catalogSource, error) {
		return nil, errors.New("embedded public key invalid")
	})
	if a.catalogSource != nil {
		t.Fatalf("catalogSource = %T, want nil", a.catalogSource)
	}
	seed, err := core.SeedCatalog()
	if err != nil {
		t.Fatalf("SeedCatalog: %v", err)
	}
	got := a.upstreamCatalog.Get()
	if len(got.Entries) != len(seed.Entries) || len(got.Entries) == 0 || got.Entries[0].Tag != seed.Entries[0].Tag {
		t.Fatalf("upstream seed catalog missing after source failure: %+v", got)
	}
}
