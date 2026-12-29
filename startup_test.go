package main

import (
	"context"
	"errors"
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

func TestNewAppKeepsSeedCatalogWhenCatalogSourceConstructionFails(t *testing.T) {
	prev := newComponentLifecycleService
	t.Cleanup(func() { newComponentLifecycleService = prev })
	newComponentLifecycleService = func() core.ComponentLifecycleService {
		return core.NewComponentLifecycleServiceWithSource(func() (core.TrustedCatalogSource, error) {
			return core.TrustedCatalogSource{}, errors.New("embedded public key invalid")
		})
	}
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
	if len(got.Entries) == 0 || len(got.Entries) != len(seed.Entries) || got.Entries[0].Tag != seed.Entries[0].Tag {
		t.Fatalf("upstream seed catalog missing at startup: %+v", got)
	}
	_, result := a.components.LoadCatalog(context.Background())
	if result.Kind != core.CatalogFromSeed || result.Err == nil {
		t.Fatalf("load result = %+v", result)
	}
}
