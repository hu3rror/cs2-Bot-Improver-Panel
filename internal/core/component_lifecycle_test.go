package core

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestComponentLifecycleServiceInstallsUpdatesAndReportsState(t *testing.T) {
	isolatePreInstallFileBackupConfig(t)
	csgo := writeTestCS2Tree(t)
	writeTestModules(t, csgo)
	tmpRoot := t.TempDir()
	t.Setenv("TMPDIR", tmpRoot)
	t.Setenv("TMP", tmpRoot)
	t.Setenv("TEMP", tmpRoot)
	panelDir := t.TempDir()

	oldPayload := testInstallPayload()
	oldArchive := writeTestZip(t, entriesForPayload("", oldPayload))
	oldData, err := os.ReadFile(oldArchive)
	if err != nil {
		t.Fatal(err)
	}
	oldEntry := buildTestEntry(t, "v1.4.9", oldArchive, "27459479")

	served := oldData
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(served)
	}))
	defer srv.Close()
	oldEntry.Asset.URL = srv.URL + "/patch.zip"

	svc := NewComponentLifecycleService()
	seed := svc.SeedCatalog()
	if len(seed.Entries) == 0 {
		t.Fatal("SeedCatalog returned no entries")
	}
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	loaded, loadResult := svc.LoadCatalog(canceled)
	if loadResult.Kind != CatalogFromSeed || loadResult.Err == nil || len(loaded.Entries) != len(seed.Entries) {
		t.Fatalf("LoadCatalog fallback = %+v, entries=%d, seed=%d", loadResult, len(loaded.Entries), len(seed.Entries))
	}
	if _, err := svc.LatestUpstreamTag(canceled); err == nil {
		t.Fatal("LatestUpstreamTag succeeded with canceled context")
	}

	catalog := Catalog{Version: CatalogVersion, Entries: []CatalogEntry{oldEntry}}
	if got := svc.InspectUpstreamPatch(csgo, catalog); got.Installed.State != InstalledStateNotInstalled {
		t.Fatalf("inspection before install = %+v, want not installed", got)
	}
	result, err := svc.InstallUpstreamPatch(context.Background(), UpstreamPatchInstallRequest{
		CSGO:       csgo,
		Entry:      oldEntry,
		StateDir:   panelDir,
		Difficulty: "Normal",
	}, nil)
	if err != nil {
		t.Fatalf("InstallUpstreamPatch old: %v", err)
	}
	if result.BackupCount != 0 {
		t.Fatalf("fresh install result = %+v", result)
	}
	if got := svc.InspectUpstreamPatch(csgo, catalog); got.Installed.State != InstalledStateInstalled || got.Installed.Tag != "v1.4.9" || !got.Verified {
		t.Fatalf("inspection after old install = %+v", got)
	}

	if err := os.WriteFile(filepath.Join(csgo, "cfg", "autoexec.cfg"), []byte("my autoexec"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(csgo, "cfg", "bot_buy.cfg"), []byte("local bot buy\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, err := range []error{
		SetAim(csgo, "head"),
		SetBotItem(csgo, "skins", false),
		SetDifficulty(csgo, "High"),
	} {
		if err != nil {
			t.Fatalf("setup settings: %v", err)
		}
	}

	newPayload := testInstallPayload()
	newPayload["gameinfo.gi"] = []byte(testBotsGameInfo)
	newPayload["cfg/bot_buy.cfg"] = []byte("updated bot buy\n")
	newArchive := writeTestZip(t, entriesForPayload("", newPayload))
	newData, err := os.ReadFile(newArchive)
	if err != nil {
		t.Fatal(err)
	}
	newEntry := buildTestEntry(t, "v1.4.10", newArchive, "27459479")
	newEntry.Asset.URL = srv.URL + "/patch.zip"
	served = newData

	result, err = svc.InstallUpstreamPatch(context.Background(), UpstreamPatchInstallRequest{
		CSGO:           csgo,
		Entry:          newEntry,
		InstalledEntry: &oldEntry,
		StateDir:       panelDir,
		Difficulty:     "High",
	}, nil)
	if err != nil {
		t.Fatalf("InstallUpstreamPatch update: %v", err)
	}
	if result.BackupCount < 2 || result.BackupDir == "" {
		t.Fatalf("update result = %+v, want modified files backed up", result)
	}
	listing, err := svc.PreInstallFileBackups()
	if err != nil {
		t.Fatalf("PreInstallFileBackups: %v", err)
	}
	if listing.Count != 1 || listing.Latest == "" || listing.Dir != result.BackupDir {
		t.Fatalf("backup listing = %+v, result dir = %q", listing, result.BackupDir)
	}
	if got, err := os.ReadFile(filepath.Join(csgo, "cfg", "bot_buy.cfg")); err != nil || string(got) != "updated bot buy\n" {
		t.Fatalf("bot_buy = %q, %v", got, err)
	}
	if got, err := os.ReadFile(filepath.Join(csgo, "cfg", "autoexec.cfg")); err != nil || string(got) != "my autoexec" {
		t.Fatalf("autoexec = %q, %v", got, err)
	}
	presets := ReadPresets(csgo)
	items := ReadBotItems(csgo)
	difficulty := ReadDifficulty(csgo)
	if presets.Aim != "head" || items.Skins || difficulty.Current != "High" {
		t.Fatalf("settings after update: presets=%+v items=%+v difficulty=%+v", presets, items, difficulty)
	}
	updatedCatalog := Catalog{Version: CatalogVersion, Entries: []CatalogEntry{newEntry}}
	if got := svc.InspectUpstreamPatch(csgo, updatedCatalog); got.Installed.State != InstalledStateInstalled || got.Installed.Tag != "v1.4.10" || !got.Verified {
		t.Fatalf("inspection after update = %+v", got)
	}
}

func TestComponentLifecycleServiceRebuildsCustomDifficultyFromPanelStateDir(t *testing.T) {
	isolatePreInstallFileBackupConfig(t)
	csgo := writeTestCS2Tree(t)
	writeTestModules(t, csgo)
	writeCustomBaselines(t, csgo, 0)
	panelDir := t.TempDir()
	recipe := customTestRecipe(CustomRangeMediumHigh, 45, 35, 25)
	if err := ApplyCustomDifficulty(csgo, panelDir, recipe); err != nil {
		t.Fatalf("ApplyCustomDifficulty: %v", err)
	}
	payload := testInstallPayload()
	payload["overrides/Low/botprofile.vpk"] = customTestVPK(t, customTestBaselineFiles(1, 1))
	payload["overrides/Medium/botprofile.vpk"] = customTestVPK(t, customTestBaselineFiles(2, 1))
	payload["overrides/High/botprofile.vpk"] = customTestVPK(t, customTestBaselineFiles(3, 1))
	payload["overrides/botprofile.vpk"] = []byte("patch-active")
	archivePath := writeTestZip(t, entriesForPayload("", payload))
	data, err := os.ReadFile(archivePath)
	if err != nil {
		t.Fatal(err)
	}
	entry := buildTestEntry(t, "v1.4.12", archivePath, "27459479")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(data)
	}))
	defer srv.Close()
	entry.Asset.URL = srv.URL + "/patch.zip"
	t.Setenv("TMPDIR", t.TempDir())
	svc := NewComponentLifecycleService()
	result, err := svc.InstallUpstreamPatch(context.Background(), UpstreamPatchInstallRequest{
		CSGO:       csgo,
		Entry:      entry,
		StateDir:   panelDir,
		Difficulty: CustomDifficultyLevel,
	}, nil)
	if err != nil {
		t.Fatalf("InstallUpstreamPatch: %v", err)
	}
	if result.CustomDifficultyError != nil {
		t.Fatalf("custom difficulty error: %v", result.CustomDifficultyError)
	}
	want, err := BuildCustomProfile(csgo, recipe)
	if err != nil {
		t.Fatalf("BuildCustomProfile: %v", err)
	}
	active, err := os.ReadFile(filepath.Join(csgo, "overrides", "botprofile.vpk"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(active, want) {
		t.Fatal("panel state recipe was not rebuilt after patch install")
	}
	if _, ok, err := LoadCustomRecipe(panelDir); err != nil || !ok {
		t.Fatalf("panel state recipe missing: ok=%v err=%v", ok, err)
	}
}

func TestComponentLifecycleServiceFallsBackToSeedWhenTrustedSourceUnavailable(t *testing.T) {
	seed, err := SeedCatalog()
	if err != nil {
		t.Fatal(err)
	}
	svc := componentLifecycleService{
		source:  TrustedCatalogSource{seed: seed},
		loadErr: errors.New("trusted source unavailable"),
	}
	loaded, result := svc.LoadCatalog(context.Background())
	if result.Kind != CatalogFromSeed || result.Err == nil || len(loaded.Entries) != len(seed.Entries) || len(svc.SeedCatalog().Entries) != len(seed.Entries) {
		t.Fatalf("LoadCatalog fallback = %+v entries=%d seed=%d", result, len(loaded.Entries), len(seed.Entries))
	}
}
