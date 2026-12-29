package core

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestLocalSkinPluginInstallWritesInventoryToPluginDefaultPath(t *testing.T) {
	csgo, stateDir := localSkinInstallFixture(t)
	if _, err := InstallLocalSkinPlugin(context.Background(), LocalSkinPluginInstallRequest{CSGO: csgo, StateDir: stateDir}, nil); err != nil {
		t.Fatalf("install: %v", err)
	}
	pluginInventory := filepath.Join(csgo, "addons", "counterstrikesharp", "configs", "plugins", "InventorySimulator", "inventories.json")
	got, err := os.ReadFile(pluginInventory)
	if err != nil {
		t.Fatalf("plugin default inventories.json missing: %v", err)
	}
	store, err := LoadSkinStore(stateDir)
	if err != nil {
		t.Fatal(err)
	}
	want, err := LocalSkinRuntimeInventoryBytes(store)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("plugin inventory = %s, want %s", got, want)
	}
}

func TestSaveLocalSkinStoreUpdatesPluginDefaultInventoryAndManifest(t *testing.T) {
	csgo, stateDir := localSkinInstallFixture(t)
	if _, err := InstallLocalSkinPlugin(context.Background(), LocalSkinPluginInstallRequest{CSGO: csgo, StateDir: stateDir}, nil); err != nil {
		t.Fatalf("install: %v", err)
	}
	saved := saveLocalSkinTestRecord(t, csgo, stateDir, "76561198000000001", SkinInventory{
		Knives: map[string]SkinInventoryItem{
			"2": {Def: ptrInt(507), Paint: ptrInt(415), Wear: ptrFloat(0.03), Seed: ptrInt(42)},
			"3": {Def: ptrInt(515), Paint: ptrInt(413), Wear: ptrFloat(0.01), Seed: ptrInt(777)},
		},
	})
	want, err := LocalSkinRuntimeInventoryBytes(saved)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(LocalSkinPluginInventoryPath(csgo))
	if err != nil {
		t.Fatalf("plugin default inventories.json missing: %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("plugin inventory = %s, want %s", got, want)
	}
	manifest, found, err := LoadComponentManifest(stateDir, LocalSkinPluginComponentID)
	if err != nil || !found {
		t.Fatalf("manifest found=%v err=%v", found, err)
	}
	if len(manifest.GeneratedFiles) != 1 {
		t.Fatalf("generated files = %+v", manifest.GeneratedFiles)
	}
	size, sum, err := fileChecksum(LocalSkinPluginInventoryPath(csgo))
	if err != nil {
		t.Fatal(err)
	}
	if manifest.GeneratedFiles[0].Path != LocalSkinPluginInventoryRelPath || manifest.GeneratedFiles[0].Size != size || manifest.GeneratedFiles[0].SHA256 != sum {
		t.Fatalf("manifest generated file = %+v, want size %d hash %s", manifest.GeneratedFiles[0], size, sum)
	}
	if inspection := InspectLocalSkins(csgo, stateDir); inspection.Plugin.State != LocalSkinPluginStateEnabled {
		t.Fatalf("plugin status = %+v", inspection.Plugin)
	}
}
