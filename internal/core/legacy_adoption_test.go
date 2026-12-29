package core

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

func writeLegacyPatchFiles(t *testing.T, csgo string, payload map[string][]byte) {
	t.Helper()
	for rel, data := range payload {
		target := filepath.Join(csgo, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func writeLegacyPreInstallBackup(t *testing.T, tag string, files map[string][]byte) string {
	t.Helper()
	dir, err := preInstallFileBackupDir()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	archivePath := filepath.Join(dir, preInstallFileBackupPrefix+now.Format(preInstallFileBackupTimestampFmt)+"-v1.4.9-"+tag+".zip")
	f, err := os.Create(archivePath)
	if err != nil {
		t.Fatal(err)
	}
	entries := make([]preInstallFileBackupFile, 0, len(files))
	for rel, data := range files {
		size, sum := fileContentSum(data)
		entries = append(entries, preInstallFileBackupFile{path: rel, data: data, size: size, sha256: sum})
	}
	if err := writePreInstallFileBackupArchive(f, now, entries); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return archivePath
}

func legacyCatalog(entry CatalogEntry) Catalog {
	entry.Platform = PlatformWindows
	return Catalog{Version: CatalogVersion, Entries: []CatalogEntry{entry}}
}

func TestInspectLegacyAdoptionClassifiesFilesAndMissingOriginals(t *testing.T) {
	csgo := writeTestCS2Tree(t)
	writeTestModules(t, csgo)
	stateDir, _ := manifestTestState(t)
	payload := testInstallPayload()
	entry, _ := installTestArchive(t, csgo, "v1.4.10", payload)
	writeLegacyPatchFiles(t, csgo, payload)
	if err := os.WriteFile(filepath.Join(csgo, "cfg", "bot_buy.cfg"), []byte("local bot buy edit"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(csgo, "cfg", "my_bot_rush_config.cfg"), []byte("local rush edit"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(csgo, "addons", "BotHider", "gamedata", "gamedata.json")); err != nil {
		t.Fatal(err)
	}
	writeLegacyPreInstallBackup(t, "v1.4.10", map[string][]byte{
		"cfg/bot_buy.cfg": []byte("original bot buy\n"),
	})

	svc := NewComponentLifecycleService()
	inspection := svc.InspectLegacyAdoption(csgo, stateDir, legacyCatalog(entry))
	if inspection.ManifestOwned || !inspection.LegacyDetected || inspection.Tag != "v1.4.10" {
		t.Fatalf("inspection identity = %+v", inspection)
	}
	byPath := map[string]LegacyAdoptionFile{}
	for _, f := range inspection.Files {
		byPath[f.Path] = f
	}
	if got := byPath["cfg/bot_buy.cfg"]; got.State != LegacyAdoptionFileModified || !got.OriginalBackupAvailable {
		t.Fatalf("modified file = %+v", got)
	}
	if got := byPath["cfg/my_bot_rush_config.cfg"]; got.State != LegacyAdoptionFileModified || got.OriginalBackupAvailable {
		t.Fatalf("modified without original = %+v", got)
	}
	if got := byPath["addons/BotHider/gamedata/gamedata.json"]; got.State != LegacyAdoptionFileMissing {
		t.Fatalf("missing file = %+v", got)
	}
	if got := byPath["addons/counterstrikesharp/configs/core.json"]; got.State != LegacyAdoptionFileMatching {
		t.Fatalf("matching file = %+v", got)
	}
	if !containsString(inspection.MissingOriginalBackups, "cfg/my_bot_rush_config.cfg") {
		t.Fatalf("missing originals = %+v", inspection.MissingOriginalBackups)
	}
	if containsString(inspection.MissingOriginalBackups, "cfg/bot_buy.cfg") {
		t.Fatalf("available original reported missing: %+v", inspection.MissingOriginalBackups)
	}
}

func TestInspectLegacyAdoptionSeparatesManifestOwnedAndFresh(t *testing.T) {
	csgo := writeTestCS2Tree(t)
	writeTestModules(t, csgo)
	stateDir, _ := manifestTestState(t)
	entry, _ := installTestArchive(t, csgo, "v1.4.10", testInstallPayload())
	svc := NewComponentLifecycleService()
	if fresh := svc.InspectLegacyAdoption(csgo, stateDir, legacyCatalog(entry)); fresh.ManifestOwned || fresh.LegacyDetected {
		t.Fatalf("fresh inspection = %+v", fresh)
	}
	installForUninstall(t, csgo, stateDir)
	if owned := svc.InspectLegacyAdoption(csgo, stateDir, legacyCatalog(entry)); !owned.ManifestOwned || owned.LegacyDetected {
		t.Fatalf("manifest-owned inspection = %+v", owned)
	}
}

func TestAdoptLegacyUpstreamPatchRequiresConfirmationAndCancels(t *testing.T) {
	csgo := writeTestCS2Tree(t)
	writeTestModules(t, csgo)
	stateDir, _ := manifestTestState(t)
	payload := testInstallPayload()
	entry, _ := installTestArchive(t, csgo, "v1.4.10", payload)
	writeLegacyPatchFiles(t, csgo, payload)
	if err := SetMode(csgo, "online"); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(filepath.Join(csgo, "cfg", "bot_buy.cfg"))
	if err != nil {
		t.Fatal(err)
	}
	svc := NewComponentLifecycleService()
	_, err = svc.AdoptLegacyUpstreamPatch(context.Background(), LegacyUpstreamPatchAdoptionRequest{
		CSGO: csgo, StateDir: stateDir, Catalog: legacyCatalog(entry),
	}, nil)
	if !errors.Is(err, ErrLegacyAdoptionRequiresConfirmation) {
		t.Fatalf("cancel error = %v", err)
	}
	if _, ok, err := LoadComponentManifest(stateDir, UpstreamPatchComponentID); err != nil || ok {
		t.Fatalf("cancel wrote manifest: ok=%v err=%v", ok, err)
	}
	after, err := os.ReadFile(filepath.Join(csgo, "cfg", "bot_buy.cfg"))
	if err != nil || string(after) != string(before) {
		t.Fatalf("cancel changed files: %q err=%v", after, err)
	}
}

func TestBackupLegacyUpstreamPatchCurrentFilesWithoutMutation(t *testing.T) {
	csgo := writeTestCS2Tree(t)
	writeTestModules(t, csgo)
	stateDir, _ := manifestTestState(t)
	payload := testInstallPayload()
	entry, _ := installTestArchive(t, csgo, "v1.4.10", payload)
	writeLegacyPatchFiles(t, csgo, payload)
	writeLegacyPatchFiles(t, csgo, map[string][]byte{
		"cfg/bot_buy.cfg":            []byte("local bot edit"),
		"cfg/my_bot_rush_config.cfg": []byte("local rush edit"),
	})
	svc := NewComponentLifecycleService()
	result, err := svc.AdoptLegacyUpstreamPatch(context.Background(), LegacyUpstreamPatchAdoptionRequest{
		CSGO: csgo, StateDir: stateDir, Catalog: legacyCatalog(entry), BackupOnly: true,
	}, nil)
	if err != nil {
		t.Fatalf("backup-only adoption: %v", err)
	}
	if result.SnapshotArchive == "" {
		t.Fatal("snapshot archive missing")
	}
	if data, ok := zipEntryData(t, result.SnapshotArchive, "cfg/my_bot_rush_config.cfg"); !ok || data != "local rush edit" {
		t.Fatalf("snapshot rush = %q ok=%v", data, ok)
	}
	if got, err := os.ReadFile(filepath.Join(csgo, "cfg", "bot_buy.cfg")); err != nil || string(got) != "local bot edit" {
		t.Fatalf("bot_buy changed = %q err=%v", got, err)
	}
	if _, ok, err := LoadComponentManifest(stateDir, UpstreamPatchComponentID); err != nil || ok {
		t.Fatalf("manifest written during backup-only: ok=%v err=%v", ok, err)
	}
}

func TestAdoptLegacyUpstreamPatchSnapshotsRestoresAndUninstalls(t *testing.T) {
	csgo := writeTestCS2Tree(t)
	writeTestModules(t, csgo)
	stateDir, _ := manifestTestState(t)
	payload := testInstallPayload()
	entry, _ := installTestArchive(t, csgo, "v1.4.10", payload)
	writeLegacyPatchFiles(t, csgo, payload)
	if err := os.WriteFile(filepath.Join(csgo, "cfg", "bot_buy.cfg"), []byte("local bot buy edit"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(csgo, "cfg", "my_bot_rush_config.cfg"), []byte("local rush edit"), 0o644); err != nil {
		t.Fatal(err)
	}
	originalBotBuy := []byte("original bot buy\n")
	writeLegacyPreInstallBackup(t, "v1.4.10", map[string][]byte{
		"cfg/bot_buy.cfg": originalBotBuy,
	})
	if err := SetMode(csgo, "online"); err != nil {
		t.Fatal(err)
	}
	var adoptedLegacy bool
	var backedUpPaths []string
	componentUninstallStepHook = func(stage, rel string) error {
		if stage == "backed-up" {
			m, ok, err := LoadComponentManifest(stateDir, UpstreamPatchComponentID)
			if err != nil || !ok {
				return errors.New("adopted manifest missing before uninstall")
			}
			adoptedLegacy = m.LegacyAdopted
			for _, b := range m.Backups {
				backedUpPaths = append(backedUpPaths, b.Path)
			}
		}
		return nil
	}
	defer func() { componentUninstallStepHook = nil }()
	svc := NewComponentLifecycleService()
	result, err := svc.AdoptLegacyUpstreamPatch(context.Background(), LegacyUpstreamPatchAdoptionRequest{
		CSGO: csgo, StateDir: stateDir, Catalog: legacyCatalog(entry), Confirm: true,
	}, nil)
	if err != nil {
		t.Fatalf("AdoptLegacyUpstreamPatch: %v", err)
	}
	if !adoptedLegacy {
		t.Fatal("adopted manifest was not written with LegacyAdopted=true")
	}
	sort.Strings(backedUpPaths)
	if !containsString(backedUpPaths, "cfg/bot_buy.cfg") {
		t.Fatalf("manifest backups = %+v", backedUpPaths)
	}
	if result.SnapshotArchive == "" {
		t.Fatal("snapshot archive missing")
	}
	if data, ok := zipEntryData(t, result.SnapshotArchive, "cfg/my_bot_rush_config.cfg"); !ok || data != "local rush edit" {
		t.Fatalf("snapshot rush = %q ok=%v", data, ok)
	}
	if !containsString(result.Uninstall.Restored, "cfg/bot_buy.cfg") {
		t.Fatalf("uninstall restored = %+v", result.Uninstall.Restored)
	}
	if got, err := os.ReadFile(filepath.Join(csgo, "cfg", "bot_buy.cfg")); err != nil || string(got) != string(originalBotBuy) {
		t.Fatalf("bot_buy restored = %q err=%v", got, err)
	}
	if got, err := os.ReadFile(filepath.Join(csgo, "cfg", "my_bot_rush_config.cfg")); err != nil || string(got) != "local rush edit" {
		t.Fatalf("rush preserved = %q err=%v", got, err)
	}
	if !containsString(result.Uninstall.Restored, "cfg/my_bot_rush_config.cfg") {
		t.Fatalf("uninstall restored = %+v", result.Uninstall.Restored)
	}
	if _, ok, err := LoadComponentManifest(stateDir, UpstreamPatchComponentID); err != nil || ok {
		t.Fatalf("manifest after adoption uninstall: ok=%v err=%v", ok, err)
	}
	if strings.Contains(strings.Join(result.Uninstall.Residuals, ","), "cfg/") {
		t.Fatalf("unexpected residual = %+v", result.Uninstall.Residuals)
	}
}
