package core

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestInstallUpstreamPatchWithCustomAllowsOnlineModeAndPreservesMode(t *testing.T) {
	csgo := writeTestCS2Tree(t)
	writeTestModules(t, csgo)
	if err := os.WriteFile(filepath.Join(csgo, "gameinfo.gi"), []byte(testOnlineGameInfo), 0o644); err != nil {
		t.Fatal(err)
	}
	payload := testInstallPayload()
	entry, archivePath := installTestArchive(t, csgo, "v1.4.10", payload)
	requests := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		http.ServeFile(w, r, archivePath)
	}))
	defer srv.Close()
	entry.Asset.URL = srv.URL + "/patch.zip"
	stateDir := t.TempDir()
	if _, err := InstallUpstreamPatchWithCustom(context.Background(), csgo, entry, nil, nil, stateDir, ""); err != nil {
		t.Fatalf("install in online mode: %v", err)
	}
	if requests != 1 {
		t.Fatalf("requests = %d, want 1", requests)
	}
	if _, ok, err := LoadComponentManifest(stateDir, UpstreamPatchComponentID); err != nil || !ok {
		t.Fatalf("manifest not installed in online mode: ok=%v err=%v", ok, err)
	}
	if got := ReadMode(csgo, ""); got.Current != "online" {
		t.Fatalf("mode after online install = %+v, want online", got)
	}
}

func TestInstallUpstreamPatchWithCustomCachesArchiveInStateDir(t *testing.T) {
	csgo := writeTestCS2Tree(t)
	writeTestModules(t, csgo)
	if err := os.WriteFile(filepath.Join(csgo, "gameinfo.gi"), []byte(testBotsGameInfo), 0o644); err != nil {
		t.Fatal(err)
	}
	payload := testInstallPayload()
	entry, archivePath := installTestArchive(t, csgo, "v1.4.10", payload)
	requests := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		http.ServeFile(w, r, archivePath)
	}))
	defer srv.Close()
	entry.Asset.URL = srv.URL + "/patch.zip"
	stateDir := t.TempDir()
	if _, err := InstallUpstreamPatchWithCustom(context.Background(), csgo, entry, nil, nil, stateDir, ""); err != nil {
		t.Fatalf("first install: %v", err)
	}
	if requests != 1 {
		t.Fatalf("first install requests = %d, want 1", requests)
	}
	if _, err := InstallUpstreamPatchWithCustom(context.Background(), csgo, entry, nil, nil, stateDir, ""); err != nil {
		t.Fatalf("second install: %v", err)
	}
	if requests != 1 {
		t.Fatalf("second install redownloaded archive: requests = %d, want 1", requests)
	}
}

func TestUninstallUpstreamPatchSavesAndRestoresPanelSettings(t *testing.T) {
	csgo := writeTestCS2Tree(t)
	writeTestModules(t, csgo)
	if err := os.WriteFile(filepath.Join(csgo, "gameinfo.gi"), []byte(testBotsGameInfo), 0o644); err != nil {
		t.Fatal(err)
	}
	payload := testInstallPayload()
	entry, archivePath := installTestArchive(t, csgo, "v1.4.10", payload)
	stateDir := t.TempDir()
	if _, err := InstallPatchArchiveWithCustom(csgo, entry, nil, archivePath, nil, stateDir, ""); err != nil {
		t.Fatalf("install: %v", err)
	}
	for _, err := range []error{
		SetAim(csgo, "head"),
		SetRule(csgo, "friendly_fire", true),
		SetC4Timer(csgo, 35),
		SetDifficulty(csgo, "High"),
		SetMode(csgo, "online"),
	} {
		if err != nil {
			t.Fatalf("setup settings: %v", err)
		}
	}
	if _, err := UninstallUpstreamPatchWithProgress(context.Background(), csgo, stateDir, nil); err != nil {
		t.Fatalf("uninstall: %v", err)
	}
	if got := ReadDifficulty(csgo); got.Current != "" {
		t.Fatalf("difficulty after uninstall = %+v, want patch files removed", got)
	}
	if err := os.WriteFile(filepath.Join(csgo, "gameinfo.gi"), []byte(testBotsGameInfo), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := InstallPatchArchiveWithCustom(csgo, entry, nil, archivePath, nil, stateDir, ""); err != nil {
		t.Fatalf("reinstall: %v", err)
	}
	if got := ReadPresets(csgo); got.Aim != "head" {
		t.Fatalf("aim after reinstall = %q, want head", got.Aim)
	}
	if got := ReadRules(csgo); !got.FriendlyFire || got.C4Timer != 35 {
		t.Fatalf("rules after reinstall = %+v", got)
	}
	if got := ReadDifficulty(csgo); got.Current != "High" {
		t.Fatalf("difficulty after reinstall = %+v, want High", got)
	}
	if got := ReadMode(csgo, ""); got.Current != "bots" {
		t.Fatalf("mode after reinstall = %+v, want bots", got)
	}
}

func TestUninstallUpstreamPatchWritesSavedSettingsBeforeRemovingFiles(t *testing.T) {
	csgo := writeTestCS2Tree(t)
	writeTestModules(t, csgo)
	if err := os.WriteFile(filepath.Join(csgo, "gameinfo.gi"), []byte(testBotsGameInfo), 0o644); err != nil {
		t.Fatal(err)
	}
	payload := testInstallPayload()
	entry, archivePath := installTestArchive(t, csgo, "v1.4.10", payload)
	stateDir := t.TempDir()
	if _, err := InstallPatchArchiveWithCustom(csgo, entry, nil, archivePath, nil, stateDir, ""); err != nil {
		t.Fatalf("install: %v", err)
	}
	if err := SetMode(csgo, "online"); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(savedPatchSettingsPath(stateDir), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := UninstallUpstreamPatchWithProgress(context.Background(), csgo, stateDir, nil); err == nil {
		t.Fatal("uninstall succeeded without saving settings")
	}
	if _, ok, err := LoadComponentManifest(stateDir, UpstreamPatchComponentID); err != nil || !ok {
		t.Fatalf("manifest removed before settings were saved: ok=%v err=%v", ok, err)
	}
	if _, err := os.Stat(filepath.Join(csgo, "cfg", "my_bot_rush_config.cfg")); err != nil {
		t.Fatalf("owned file removed before settings were saved: %v", err)
	}
}
