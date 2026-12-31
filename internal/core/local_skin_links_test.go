package core

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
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
	gamedataInfo, err := os.Lstat(filepath.Join(csgo, filepath.FromSlash(LocalSkinPluginGamedataRel)))
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && gamedataInfo.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("gamedata link mode = %v, want symlink", gamedataInfo.Mode())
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

func TestLocalSkinPluginLegacyLayoutIsDetectedAndRejected(t *testing.T) {
	csgo, stateDir := localSkinInstallFixture(t)
	if _, err := InstallLocalSkinPlugin(context.Background(), LocalSkinPluginInstallRequest{CSGO: csgo, StateDir: stateDir}, nil); err != nil {
		t.Fatalf("install: %v", err)
	}
	manifest, found, err := LoadComponentManifest(stateDir, LocalSkinPluginComponentID)
	if err != nil || !found {
		t.Fatalf("manifest found=%v err=%v", found, err)
	}
	prefix := LocalSkinPluginStoreRelPath + "/"
	for _, files := range [][]ManifestFile{manifest.OwnedFiles, manifest.GeneratedFiles} {
		for i := range files {
			rel := strings.TrimPrefix(files[i].Path, prefix)
			src := filepath.Join(csgo, filepath.FromSlash(files[i].Path))
			dst := filepath.Join(csgo, filepath.FromSlash(rel))
			if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Rename(src, dst); err != nil {
				t.Fatal(err)
			}
			files[i].Path = rel
		}
	}
	manifest.Enabled = false
	if err := SaveComponentManifest(stateDir, manifest); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(csgo, LocalSkinPluginStoreRelPath)); err != nil {
		t.Fatal(err)
	}
	got := InspectLocalSkins(csgo, stateDir).Plugin
	if !got.Installed || !got.LegacyAddonsLayout || got.State != LocalSkinPluginStateDisabled {
		t.Fatalf("legacy status = %+v", got)
	}
	if err := LinkLocalSkinPlugin(csgo, stateDir); !errors.Is(err, ErrLocalSkinLegacyLayout) {
		t.Fatalf("link error = %v", err)
	}
	if _, err := InstallLocalSkinPlugin(context.Background(), LocalSkinPluginInstallRequest{CSGO: csgo, StateDir: stateDir}, nil); !errors.Is(err, ErrLocalSkinPluginBlocked) {
		t.Fatalf("install error = %v", err)
	}
}

func TestUpstreamPatchArchiveFailurePreservesLocalSkinHiddenStore(t *testing.T) {
	csgo, stateDir := localSkinInstallFixture(t)
	if _, err := InstallLocalSkinPlugin(context.Background(), LocalSkinPluginInstallRequest{CSGO: csgo, StateDir: stateDir}, nil); err != nil {
		t.Fatalf("install local skin: %v", err)
	}
	if err := os.Remove(ComponentManifestPath(stateDir, UpstreamPatchComponentID)); err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	entry, _ := installTestArchive(t, csgo, "v1.4.10", testInstallPayload())
	if _, err := InstallPatchArchiveWithCustom(csgo, entry, nil, filepath.Join(t.TempDir(), "missing.zip"), nil, stateDir, ""); err == nil {
		t.Fatal("install with missing archive succeeded")
	}
	if _, ok, err := LoadComponentManifest(stateDir, LocalSkinPluginComponentID); err != nil || !ok {
		t.Fatalf("local skin manifest after archive failure: ok=%v err=%v", ok, err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "download failed", http.StatusBadGateway)
	}))
	defer srv.Close()
	entry.Asset.URL = srv.URL + "/patch.zip"
	if _, err := InstallUpstreamPatchWithCustom(context.Background(), csgo, entry, nil, nil, stateDir, ""); err == nil {
		t.Fatal("install with failing download succeeded")
	}
	if _, ok, err := LoadComponentManifest(stateDir, LocalSkinPluginComponentID); err != nil || !ok {
		t.Fatalf("local skin manifest after download failure: ok=%v err=%v", ok, err)
	}
	if got := InspectLocalSkins(csgo, stateDir).Plugin; got.State != LocalSkinPluginStateStored {
		t.Fatalf("local skin status after upstream failures = %+v", got)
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
