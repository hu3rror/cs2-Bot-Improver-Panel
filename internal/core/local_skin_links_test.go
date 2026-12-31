package core

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestLocalSkinPluginLinksExposeHiddenStoreAndUnlinkKeepsStore(t *testing.T) {
	csgo, stateDir := localSkinInstallFixture(t)
	sentinels := sentinelLocalSkinFiles(t, csgo)
	if _, err := InstallLocalSkinPlugin(context.Background(), LocalSkinPluginInstallRequest{CSGO: csgo, StateDir: stateDir}, nil); err != nil {
		t.Fatalf("install: %v", err)
	}
	if got := InspectLocalSkins(csgo, stateDir).Plugin; got.State != LocalSkinPluginStateStored || got.Enabled {
		t.Fatalf("stored status = %+v", got)
	}
	for _, spec := range localSkinLinkSpecs() {
		if _, err := os.Lstat(filepath.Join(csgo, filepath.FromSlash(spec.LinkRel))); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("link exists before link: %s err=%v", spec.LinkRel, err)
		}
	}
	if err := LinkLocalSkinPlugin(csgo, stateDir); err != nil {
		t.Fatalf("link: %v", err)
	}
	for _, spec := range localSkinLinkSpecs() {
		linkPath := filepath.Join(csgo, filepath.FromSlash(spec.LinkRel))
		targetPath := filepath.Join(csgo, filepath.FromSlash(spec.TargetRel))
		if !localSkinPathLinked(linkPath, targetPath) {
			t.Fatalf("link %s not pointing at %s", spec.LinkRel, spec.TargetRel)
		}
	}
	hiddenFile, err := os.ReadFile(filepath.Join(csgo, filepath.FromSlash(localSkinStoreRel(LocalSkinPluginGamedataRel))))
	if err != nil {
		t.Fatal(err)
	}
	linkedFile, err := os.ReadFile(filepath.Join(csgo, filepath.FromSlash(LocalSkinPluginGamedataRel)))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(hiddenFile, linkedFile) {
		t.Fatal("linked gamedata differs from hidden store")
	}
	inventory, err := os.ReadFile(LocalSkinPluginInventoryPath(csgo))
	if err != nil {
		t.Fatal(err)
	}
	linkedInventory, err := os.ReadFile(filepath.Join(csgo, filepath.FromSlash(LocalSkinPluginInventoryRelPath)))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(inventory, linkedInventory) {
		t.Fatal("linked inventory differs from hidden store")
	}
	manifest, found, err := LoadComponentManifest(stateDir, LocalSkinPluginComponentID)
	if err != nil || !found || !manifest.Enabled {
		t.Fatalf("manifest enabled=%v found=%v err=%v", manifest.Enabled, found, err)
	}
	if got := InspectLocalSkins(csgo, stateDir).Plugin; got.State != LocalSkinPluginStateEnabled || !got.Enabled {
		t.Fatalf("linked status = %+v", got)
	}
	if err := UnlinkLocalSkinPlugin(csgo, stateDir); err != nil {
		t.Fatalf("unlink: %v", err)
	}
	for _, spec := range localSkinLinkSpecs() {
		if _, err := os.Lstat(filepath.Join(csgo, filepath.FromSlash(spec.LinkRel))); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("link remains after unlink %s: %v", spec.LinkRel, err)
		}
		if _, err := os.Stat(filepath.Join(csgo, filepath.FromSlash(spec.TargetRel))); err != nil {
			t.Fatalf("hidden target missing after unlink %s: %v", spec.TargetRel, err)
		}
	}
	manifest, found, err = LoadComponentManifest(stateDir, LocalSkinPluginComponentID)
	if err != nil || !found || manifest.Enabled {
		t.Fatalf("manifest after unlink enabled=%v found=%v err=%v", manifest.Enabled, found, err)
	}
	if got := InspectLocalSkins(csgo, stateDir).Plugin; got.State != LocalSkinPluginStateStored || got.Enabled {
		t.Fatalf("status after unlink = %+v", got)
	}
	assertSentinelsUnchanged(t, csgo, sentinels)
}

func TestLocalSkinPluginLinkConflictCleansPartialLinks(t *testing.T) {
	csgo, stateDir := localSkinInstallFixture(t)
	if _, err := InstallLocalSkinPlugin(context.Background(), LocalSkinPluginInstallRequest{CSGO: csgo, StateDir: stateDir}, nil); err != nil {
		t.Fatalf("install: %v", err)
	}
	conflictPath := filepath.Join(csgo, filepath.FromSlash(LocalSkinPluginGamedataRel))
	if err := os.MkdirAll(filepath.Dir(conflictPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(conflictPath, []byte("user file"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := LinkLocalSkinPlugin(csgo, stateDir)
	if !errors.Is(err, ErrLocalSkinLinkConflict) {
		t.Fatalf("link error = %v, want conflict", err)
	}
	if got, readErr := os.ReadFile(conflictPath); readErr != nil || string(got) != "user file" {
		t.Fatalf("conflicting file changed = %q err=%v", got, readErr)
	}
	for _, spec := range localSkinLinkSpecs()[:2] {
		if _, statErr := os.Lstat(filepath.Join(csgo, filepath.FromSlash(spec.LinkRel))); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("partial link left %s: %v", spec.LinkRel, statErr)
		}
	}
	manifest, found, err := LoadComponentManifest(stateDir, LocalSkinPluginComponentID)
	if err != nil || !found || manifest.Enabled {
		t.Fatalf("manifest after conflict enabled=%v found=%v err=%v", manifest.Enabled, found, err)
	}
	if got := InspectLocalSkins(csgo, stateDir).Plugin; got.State != LocalSkinPluginStateStored || got.Enabled {
		t.Fatalf("status after conflict = %+v", got)
	}
}

func TestLocalSkinPluginLinksBlockedWhileCS2Running(t *testing.T) {
	csgo, stateDir := localSkinInstallFixture(t)
	if _, err := InstallLocalSkinPlugin(context.Background(), LocalSkinPluginInstallRequest{CSGO: csgo, StateDir: stateDir}, nil); err != nil {
		t.Fatalf("install: %v", err)
	}
	prev := upstreamCS2Running
	upstreamCS2Running = func() bool { return true }
	t.Cleanup(func() { upstreamCS2Running = prev })
	if err := LinkLocalSkinPlugin(csgo, stateDir); !errors.Is(err, ErrLocalSkinLinkCS2Running) {
		t.Fatalf("link error = %v", err)
	}
	if err := UnlinkLocalSkinPlugin(csgo, stateDir); !errors.Is(err, ErrLocalSkinLinkCS2Running) {
		t.Fatalf("unlink error = %v", err)
	}
	for _, spec := range localSkinLinkSpecs() {
		if _, err := os.Lstat(filepath.Join(csgo, filepath.FromSlash(spec.LinkRel))); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("link created while running %s: %v", spec.LinkRel, err)
		}
	}
}
