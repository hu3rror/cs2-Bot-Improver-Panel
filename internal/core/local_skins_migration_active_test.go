package core

import (
	"context"
	"os"
	"strings"
	"testing"
)

func TestMigrateLegacyLocalSkinsPreservesActiveHiddenStore(t *testing.T) {
	csgo, stateDir := localSkinInstallFixture(t)
	if _, err := InstallLocalSkinPlugin(context.Background(), LocalSkinPluginInstallRequest{CSGO: csgo, StateDir: stateDir}, nil); err != nil {
		t.Fatalf("install: %v", err)
	}
	if err := LinkLocalSkinPlugin(csgo, stateDir); err != nil {
		t.Fatalf("link: %v", err)
	}
	const steamID = "76561198000000001"
	rootBody := `{"` + steamID + `":{"knives":{"2":{"def":507}}}}`
	rootPath := writeLegacyInventoryFile(t, csgo, LocalSkinRuntimeInventoryName, rootBody)

	inspection := InspectLocalSkins(csgo, stateDir)
	if len(inspection.Legacy.Files) != 1 || inspection.Legacy.Files[0] != LocalSkinRuntimeInventoryName {
		t.Fatalf("legacy files = %+v", inspection.Legacy.Files)
	}

	result, err := MigrateLegacyLocalSkinsContext(context.Background(), LocalSkinLegacyMigrationRequest{CSGO: csgo, StateDir: stateDir, Confirm: true}, nil)
	if err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if len(result.Removed) != 1 || result.Removed[0] != LocalSkinRuntimeInventoryName {
		t.Fatalf("removed = %+v", result.Removed)
	}
	if _, err := os.Stat(rootPath); !os.IsNotExist(err) {
		t.Fatalf("legacy root file remains: %v", err)
	}
	data, err := os.ReadFile(LocalSkinPluginInventoryPath(csgo))
	if err != nil {
		t.Fatalf("hidden store inventory missing after migration: %v", err)
	}
	if !strings.Contains(string(data), steamID) {
		t.Fatalf("runtime inventory missing imported record: %s", data)
	}
	if got := InspectLocalSkins(csgo, stateDir).Plugin; got.State != LocalSkinPluginStateEnabled || !got.Enabled {
		t.Fatalf("plugin status after migration = %+v", got)
	}
}
