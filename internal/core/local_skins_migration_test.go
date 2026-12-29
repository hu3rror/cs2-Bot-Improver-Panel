package core

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeLegacyInventoryFile(t *testing.T, csgo, rel string, body string) string {
	t.Helper()
	path := filepath.Join(csgo, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLegacyLocalSkinInventoryInspectionDetectsBothLocationsWithoutChangingFiles(t *testing.T) {
	csgo := t.TempDir()
	pluginBody := `{"76561198000000001":{"knives":{"2":{"def":507,"paint":1234,"wear":0.05}}}}`
	rootBody := `{"76561198000000002":{"gloves":{"3":{"def":10006}}}}`
	pluginPath := writeLegacyInventoryFile(t, csgo, "addons/counterstrikesharp/configs/plugins/InventorySimulator/inventories.json", pluginBody)
	rootPath := writeLegacyInventoryFile(t, csgo, "inventories.json", rootBody)
	stateDir := t.TempDir()

	inspection := InspectLocalSkins(csgo, stateDir)
	if !inspection.Legacy.Detected || len(inspection.Legacy.Files) != 2 {
		t.Fatalf("legacy inspection = %+v", inspection.Legacy)
	}
	if inspection.Legacy.Files[0] != "addons/counterstrikesharp/configs/plugins/InventorySimulator/inventories.json" || inspection.Legacy.Files[1] != "inventories.json" {
		t.Fatalf("files = %+v", inspection.Legacy.Files)
	}
	for path, want := range map[string]string{pluginPath: pluginBody, rootPath: rootBody} {
		got, err := os.ReadFile(path)
		if err != nil || string(got) != want {
			t.Fatalf("original %s changed: %q err=%v", path, got, err)
		}
	}
	if _, err := os.Stat(SkinStorePath(stateDir)); !os.IsNotExist(err) {
		t.Fatalf("inspection created store: %v", err)
	}
	for _, path := range []string{pluginPath, rootPath} {
		backup, err := backupPath(path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(backup); !os.IsNotExist(err) {
			t.Fatalf("inspection created backup %s: %v", backup, err)
		}
	}
}

func TestMigrateLegacyLocalSkinsBacksUpImportsAndRemovesAfterConfirmation(t *testing.T) {
	csgo := t.TempDir()
	pluginRel := "addons/counterstrikesharp/configs/plugins/InventorySimulator/inventories.json"
	pluginBody := `{"76561198000000001":{"knives":{"2":{"def":507,"paint":1234,"wear":0.05}}},"76561198000000002":null}`
	rootBody := `{"76561198000000002":{"gloves":{"3":{"def":10006}}},"76561198000000001":{"knives":{"3":{"def":508}}}`
	rootBody += `}`
	pluginPath := writeLegacyInventoryFile(t, csgo, pluginRel, pluginBody)
	rootPath := writeLegacyInventoryFile(t, csgo, "inventories.json", rootBody)
	stateDir := t.TempDir()

	result, err := MigrateLegacyLocalSkinsContext(context.Background(), LocalSkinLegacyMigrationRequest{CSGO: csgo, StateDir: stateDir, Confirm: true}, nil)
	if err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if len(result.BackedUp) != 2 || len(result.Removed) != 2 {
		t.Fatalf("result = %+v", result)
	}
	for _, path := range []string{pluginPath, rootPath} {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatalf("legacy file not removed: %s err=%v", path, err)
		}
		backup, err := backupPath(path)
		if err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(backup)
		if err != nil {
			t.Fatalf("backup missing for %s: %v", path, err)
		}
		want := pluginBody
		if path == rootPath {
			want = rootBody
		}
		if string(got) != want {
			t.Fatalf("backup %s = %q, want %q", backup, got, want)
		}
	}
	store, err := LoadSkinStore(stateDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(store.Records) != 2 {
		t.Fatalf("records = %+v", store.Records)
	}
	if got := store.Records["76561198000000001"].Knives["2"].Def; got == nil || *got != 507 {
		t.Fatalf("plugin record not imported: %+v", store.Records["76561198000000001"])
	}
	if got := store.Records["76561198000000002"].Gloves["3"].Def; got == nil || *got != 10006 {
		t.Fatalf("root record not imported: %+v", store.Records["76561198000000002"])
	}
	if len(result.Imported) != 2 {
		t.Fatalf("imported = %+v", result.Imported)
	}
}

func TestMigrateLegacyLocalSkinsRequiresConfirmationWithoutChangingAnything(t *testing.T) {
	csgo := t.TempDir()
	path := writeLegacyInventoryFile(t, csgo, "inventories.json", `{"76561198000000001":{"knives":{"2":{"def":507}}}}`)
	stateDir := t.TempDir()
	_, err := MigrateLegacyLocalSkinsContext(context.Background(), LocalSkinLegacyMigrationRequest{CSGO: csgo, StateDir: stateDir}, nil)
	if !errors.Is(err, ErrLegacyLocalSkinRequiresConfirmation) {
		t.Fatalf("err = %v", err)
	}
	if _, statErr := os.Stat(path); statErr != nil {
		t.Fatalf("legacy file changed on cancellation: %v", statErr)
	}
	if _, statErr := os.Stat(SkinStorePath(stateDir)); !os.IsNotExist(statErr) {
		t.Fatalf("store created on cancellation: %v", statErr)
	}
	backup, _ := backupPath(path)
	if _, statErr := os.Stat(backup); !os.IsNotExist(statErr) {
		t.Fatalf("backup created on cancellation: %v", statErr)
	}
}

func TestMigrateLegacyLocalSkinsParseFailureKeepsOriginalAndBackup(t *testing.T) {
	csgo := t.TempDir()
	body := `{"76561198000000001":`
	path := writeLegacyInventoryFile(t, csgo, "inventories.json", body)
	stateDir := t.TempDir()
	_, err := MigrateLegacyLocalSkinsContext(context.Background(), LocalSkinLegacyMigrationRequest{CSGO: csgo, StateDir: stateDir, Confirm: true}, nil)
	if err == nil || !strings.HasPrefix(err.Error(), "legacy skin inventory parse: ") {
		t.Fatalf("err = %v", err)
	}
	if got, readErr := os.ReadFile(path); readErr != nil || string(got) != body {
		t.Fatalf("original changed: %q err=%v", got, readErr)
	}
	backup, _ := backupPath(path)
	if got, readErr := os.ReadFile(backup); readErr != nil || string(got) != body {
		t.Fatalf("backup changed: %q err=%v", got, readErr)
	}
	if _, err := os.Stat(SkinStorePath(stateDir)); !os.IsNotExist(err) {
		t.Fatalf("store written after parse failure: %v", err)
	}
}

func TestMigrateLegacyLocalSkinsInvalidRecordKeepsOriginalAndBackup(t *testing.T) {
	csgo := t.TempDir()
	body := `{"76561198000000001":{"knives":{"1":{"def":507}}}}`
	path := writeLegacyInventoryFile(t, csgo, "inventories.json", body)
	stateDir := t.TempDir()
	_, err := MigrateLegacyLocalSkinsContext(context.Background(), LocalSkinLegacyMigrationRequest{CSGO: csgo, StateDir: stateDir, Confirm: true}, nil)
	if err == nil || !strings.HasPrefix(err.Error(), "legacy skin inventory invalid: ") {
		t.Fatalf("err = %v", err)
	}
	if got, readErr := os.ReadFile(path); readErr != nil || string(got) != body {
		t.Fatalf("original changed: %q err=%v", got, readErr)
	}
	backup, _ := backupPath(path)
	if got, readErr := os.ReadFile(backup); readErr != nil || string(got) != body {
		t.Fatalf("backup changed: %q err=%v", got, readErr)
	}
	if _, err := os.Stat(SkinStorePath(stateDir)); !os.IsNotExist(err) {
		t.Fatalf("store written after invalid record: %v", err)
	}
}

func TestMigrateLegacyLocalSkinsRemoveFailureKeepsOriginalAndBackup(t *testing.T) {
	csgo := t.TempDir()
	body := `{"76561198000000001":{"knives":{"2":{"def":507}}}}`
	rel := "addons/counterstrikesharp/configs/plugins/InventorySimulator/inventories.json"
	path := writeLegacyInventoryFile(t, csgo, rel, body)
	stateDir := t.TempDir()
	isolatePreInstallFileBackupConfig(t)
	_, err := migrateLegacyLocalSkinsContext(context.Background(), LocalSkinLegacyMigrationRequest{CSGO: csgo, StateDir: stateDir, Confirm: true}, nil, func(string) error { return errors.New("remove blocked") })
	if err == nil || !strings.HasPrefix(err.Error(), "legacy skin inventory remove: ") {
		t.Fatalf("err = %v", err)
	}
	if got, readErr := os.ReadFile(path); readErr != nil || string(got) != body {
		t.Fatalf("original changed: %q err=%v", got, readErr)
	}
	backup, _ := backupPath(path)
	if got, readErr := os.ReadFile(backup); readErr != nil || string(got) != body {
		t.Fatalf("backup changed: %q err=%v", got, readErr)
	}
	store, loadErr := LoadSkinStore(stateDir)
	if loadErr != nil || len(store.Records) != 1 {
		t.Fatalf("import not saved before remove failure: %+v err=%v", store, loadErr)
	}
}

func TestMigrateLegacyLocalSkinsBacksUpExistingStoreBeforeImport(t *testing.T) {
	csgo := t.TempDir()
	stateDir := t.TempDir()
	const existingID = "76561198000000001"
	const otherID = "76561198000000002"
	oldDef := 500
	if _, err := SaveSkinStore(stateDir, SkinRecordStore{
		SchemaVersion: SkinStoreVersion,
		Records: map[string]SkinInventory{
			existingID: {Knives: map[string]SkinInventoryItem{"2": {Def: &oldDef}}},
			otherID:    {Gloves: map[string]SkinInventoryItem{"3": {Def: &oldDef}}},
		},
	}); err != nil {
		t.Fatal(err)
	}
	storeBefore, err := os.ReadFile(SkinStorePath(stateDir))
	if err != nil {
		t.Fatal(err)
	}
	body := `{"` + existingID + `":{"knives":{"2":{"def":507}}}}`
	path := writeLegacyInventoryFile(t, csgo, "inventories.json", body)
	result, err := MigrateLegacyLocalSkinsContext(context.Background(), LocalSkinLegacyMigrationRequest{CSGO: csgo, StateDir: stateDir, Confirm: true}, nil)
	if err != nil {
		t.Fatalf("migrate: %v", err)
	}
	storeBackup, err := backupPath(SkinStorePath(stateDir))
	if err != nil {
		t.Fatal(err)
	}
	if len(result.BackedUp) != 2 || result.BackedUp[1] != storeBackup {
		t.Fatalf("backed up = %+v", result.BackedUp)
	}
	if got, readErr := os.ReadFile(storeBackup); readErr != nil || string(got) != string(storeBefore) {
		t.Fatalf("store backup changed: %q err=%v", got, readErr)
	}
	store, err := LoadSkinStore(stateDir)
	if err != nil {
		t.Fatal(err)
	}
	if got := store.Records[existingID].Knives["2"].Def; got == nil || *got != 507 {
		t.Fatalf("imported record = %+v", store.Records[existingID])
	}
	if got := store.Records[otherID].Gloves["3"].Def; got == nil || *got != 500 {
		t.Fatalf("unrelated record changed = %+v", store.Records[otherID])
	}
	if _, statErr := os.Stat(path); !os.IsNotExist(statErr) {
		t.Fatalf("legacy file not removed: %v", statErr)
	}
}

func TestMigrateLegacyLocalSkinsBackupFailureKeepsOriginal(t *testing.T) {
	csgo := t.TempDir()
	body := `{"76561198000000001":{"knives":{"2":{"def":507}}}}`
	path := writeLegacyInventoryFile(t, csgo, "inventories.json", body)
	stateDir := t.TempDir()
	isolatePreInstallFileBackupConfig(t)
	configDir, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	backupsDir := filepath.Join(configDir, "com.cs2botimprover.panel", "backups")
	if err := os.MkdirAll(filepath.Dir(backupsDir), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(backupsDir, []byte("blocked"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = MigrateLegacyLocalSkinsContext(context.Background(), LocalSkinLegacyMigrationRequest{CSGO: csgo, StateDir: stateDir, Confirm: true}, nil)
	if !errors.Is(err, ErrLegacyLocalSkinBackup) {
		t.Fatalf("err = %v", err)
	}
	if got, readErr := os.ReadFile(path); readErr != nil || string(got) != body {
		t.Fatalf("original changed: %q err=%v", got, readErr)
	}
	if _, statErr := os.Stat(SkinStorePath(stateDir)); !os.IsNotExist(statErr) {
		t.Fatalf("store created after backup failure: %v", statErr)
	}
}
