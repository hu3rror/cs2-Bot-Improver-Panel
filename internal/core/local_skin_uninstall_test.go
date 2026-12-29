package core

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func installLocalSkinForUninstall(t *testing.T) (string, string, map[string][]byte, []byte, []byte) {
	t.Helper()
	csgo, stateDir := localSkinInstallFixture(t)
	sentinels := sentinelLocalSkinFiles(t, csgo)
	if _, err := SaveSkinRecord(stateDir, "76561198000000001", SkinInventory{
		Knives: map[string]SkinInventoryItem{
			"2": {Def: ptrInt(507), Paint: ptrInt(1234), Wear: ptrFloat(0.05), Seed: ptrInt(321)},
		},
	}); err != nil {
		t.Fatal(err)
	}
	upstreamManifest, err := os.ReadFile(ComponentManifestPath(stateDir, UpstreamPatchComponentID))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := InstallLocalSkinPlugin(context.Background(), LocalSkinPluginInstallRequest{CSGO: csgo, StateDir: stateDir}, nil); err != nil {
		t.Fatalf("install local skin plugin: %v", err)
	}
	skinStore, err := os.ReadFile(SkinStorePath(stateDir))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(LocalSkinRuntimeInventoryPath(stateDir)); err != nil {
		t.Fatalf("runtime inventory missing after install: %v", err)
	}
	return csgo, stateDir, sentinels, upstreamManifest, skinStore
}

func TestLocalSkinUninstallRemovesOwnedRuntimeConfigAndEmptyDirsAndPreservesShared(t *testing.T) {
	csgo, stateDir, sentinels, upstreamManifest, skinStore := installLocalSkinForUninstall(t)
	var lastDone, lastTotal int64
	svc := NewComponentLifecycleService()
	result, err := svc.UninstallLocalSkinPlugin(context.Background(), LocalSkinPluginUninstallRequest{CSGO: csgo, StateDir: stateDir}, func(done, total int64) {
		lastDone, lastTotal = done, total
	})
	if err != nil {
		t.Fatalf("uninstall local skin plugin: %v", err)
	}
	if result.Incomplete || lastTotal <= 0 || lastDone != lastTotal {
		t.Fatalf("result=%+v progress=%d/%d", result, lastDone, lastTotal)
	}
	removed := map[string]bool{}
	for _, rel := range result.Removed {
		removed[rel] = true
	}
	for _, want := range []string{
		"addons/counterstrikesharp/plugins/InventorySimulator/InventorySimulator.dll",
		"addons/counterstrikesharp/gamedata/inventory-simulator.json",
		LocalSkinPluginConfigRelPath,
		LocalSkinRuntimeInventoryPath(stateDir),
	} {
		if !removed[want] {
			t.Fatalf("removed missing %q: %+v", want, result.Removed)
		}
	}
	for _, rel := range []string{
		"addons/counterstrikesharp/plugins/InventorySimulator/InventorySimulator.dll",
		"addons/counterstrikesharp/gamedata/inventory-simulator.json",
		LocalSkinPluginConfigRelPath,
	} {
		if _, err := os.Stat(filepath.Join(csgo, filepath.FromSlash(rel))); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("owned file still present %s: %v", rel, err)
		}
	}
	if _, err := os.Stat(ComponentDir(stateDir, LocalSkinPluginComponentID)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("plugin component dir left: %v", err)
	}
	if _, err := os.Stat(LocalSkinRuntimeInventoryPath(stateDir)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("runtime inventory left: %v", err)
	}
	if _, err := os.Stat(filepath.Join(csgo, "addons/counterstrikesharp/plugins/InventorySimulator")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("empty plugin dir left: %v", err)
	}
	assertSentinelsUnchanged(t, csgo, sentinels)
	gotUpstream, err := os.ReadFile(ComponentManifestPath(stateDir, UpstreamPatchComponentID))
	if err != nil || !bytes.Equal(gotUpstream, upstreamManifest) {
		t.Fatalf("upstream manifest changed: err=%v", err)
	}
	gotStore, err := os.ReadFile(SkinStorePath(stateDir))
	if err != nil || !bytes.Equal(gotStore, skinStore) {
		t.Fatalf("skin store changed: err=%v", err)
	}
	second, err := svc.UninstallLocalSkinPlugin(context.Background(), LocalSkinPluginUninstallRequest{CSGO: csgo, StateDir: stateDir}, nil)
	if err != nil || second.Incomplete || len(second.Removed) != 0 {
		t.Fatalf("second uninstall = %+v err=%v", second, err)
	}
}

func TestLocalSkinUninstallBacksUpModifiedOwnedFiles(t *testing.T) {
	csgo, stateDir, sentinels, _, _ := installLocalSkinForUninstall(t)
	pluginRel := "addons/counterstrikesharp/plugins/InventorySimulator/InventorySimulator.dll"
	modified := map[string][]byte{
		pluginRel:                    []byte("modified plugin binary"),
		LocalSkinPluginConfigRelPath: []byte("{\"modified\":true}\n"),
	}
	for rel, data := range modified {
		if err := os.WriteFile(filepath.Join(csgo, filepath.FromSlash(rel)), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	result, err := UninstallLocalSkinPlugin(context.Background(), LocalSkinPluginUninstallRequest{CSGO: csgo, StateDir: stateDir}, nil)
	if err != nil {
		t.Fatalf("uninstall: %v", err)
	}
	backedUp := map[string]bool{}
	for _, rel := range result.BackedUp {
		backedUp[rel] = true
	}
	for rel := range modified {
		if !backedUp[rel] {
			t.Fatalf("modified file %q not backed up: %+v", rel, result.BackedUp)
		}
		if _, err := os.Stat(filepath.Join(csgo, filepath.FromSlash(rel))); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("modified file left %s: %v", rel, err)
		}
	}
	if result.BackupArchive == "" || result.BackupDir == "" {
		t.Fatalf("backup archive missing: %+v", result)
	}
	if info, err := os.Stat(result.BackupArchive); err != nil || info.IsDir() {
		t.Fatalf("backup archive invalid: %v path=%s", err, result.BackupArchive)
	}
	assertSentinelsUnchanged(t, csgo, sentinels)
}

func TestLocalSkinUninstallResidualFailsClosedAndRetryConverges(t *testing.T) {
	csgo, stateDir, sentinels, _, _ := installLocalSkinForUninstall(t)
	residualRel := "addons/counterstrikesharp/plugins/InventorySimulator/keep-me.txt"
	residualPath := filepath.Join(csgo, filepath.FromSlash(residualRel))
	if err := os.WriteFile(residualPath, []byte("unowned"), 0o644); err != nil {
		t.Fatal(err)
	}
	result, err := UninstallLocalSkinPlugin(context.Background(), LocalSkinPluginUninstallRequest{CSGO: csgo, StateDir: stateDir}, nil)
	if !errors.Is(err, ErrLocalSkinUninstallIncomplete) || !result.Incomplete {
		t.Fatalf("result=%+v err=%v", result, err)
	}
	foundResidual := false
	for _, rel := range result.Residuals {
		if strings.EqualFold(rel, residualRel) {
			foundResidual = true
		}
	}
	if !foundResidual {
		t.Fatalf("residual %q not reported: %+v", residualRel, result.Residuals)
	}
	if _, err := os.Stat(ComponentManifestPath(stateDir, LocalSkinPluginComponentID)); err != nil {
		t.Fatalf("manifest should remain after residual failure: %v", err)
	}
	if err := os.Remove(residualPath); err != nil {
		t.Fatal(err)
	}
	retry, err := UninstallLocalSkinPlugin(context.Background(), LocalSkinPluginUninstallRequest{CSGO: csgo, StateDir: stateDir}, nil)
	if err != nil || retry.Incomplete || len(retry.Residuals) != 0 {
		t.Fatalf("retry result=%+v err=%v", retry, err)
	}
	if _, err := os.Stat(ComponentManifestPath(stateDir, LocalSkinPluginComponentID)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("manifest left after retry: %v", err)
	}
	assertSentinelsUnchanged(t, csgo, sentinels)
}

func TestLocalSkinUninstallAfterOutdatedUpgradeArchivesModifiedConfigWithoutResidual(t *testing.T) {
	csgo, stateDir, sentinels, _, _ := installLocalSkinForUninstall(t)
	manifest, found, err := LoadComponentManifest(stateDir, LocalSkinPluginComponentID)
	if err != nil || !found {
		t.Fatalf("load manifest found=%v err=%v", found, err)
	}
	manifest.Version = "3.8.3"
	manifest.Tag = "3.8.3"
	manifest.PayloadSHA256 = strings.Repeat("c", 64)
	if err := SaveComponentManifest(stateDir, manifest); err != nil {
		t.Fatalf("save outdated manifest: %v", err)
	}
	modifiedConfig := []byte("{\"user\":true}\n")
	configPath := filepath.Join(csgo, filepath.FromSlash(LocalSkinPluginConfigRelPath))
	if err := os.WriteFile(configPath, modifiedConfig, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := InstallLocalSkinPlugin(context.Background(), LocalSkinPluginInstallRequest{CSGO: csgo, StateDir: stateDir}, nil); err != nil {
		t.Fatalf("upgrade local skin plugin: %v", err)
	}
	result, err := UninstallLocalSkinPlugin(context.Background(), LocalSkinPluginUninstallRequest{CSGO: csgo, StateDir: stateDir}, nil)
	if err != nil || result.Incomplete || len(result.Residuals) != 0 {
		t.Fatalf("uninstall result=%+v err=%v", result, err)
	}
	if _, err := os.Stat(ComponentManifestPath(stateDir, LocalSkinPluginComponentID)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("manifest left after uninstall: %v", err)
	}
	if _, err := os.Stat(configPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("owned config left after uninstall: %v", err)
	}
	if _, err := os.Stat(filepath.Dir(configPath)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("created config directory left after uninstall: %v", err)
	}
	foundBackedUp := false
	for _, rel := range result.BackedUp {
		if strings.EqualFold(rel, LocalSkinPluginConfigRelPath) {
			foundBackedUp = true
		}
	}
	if !foundBackedUp || result.BackupArchive == "" {
		t.Fatalf("modified config not archived: %+v", result)
	}
	if archived, ok := zipEntryData(t, result.BackupArchive, LocalSkinPluginConfigRelPath); !ok || archived != string(modifiedConfig) {
		t.Fatalf("archived config = %q ok=%v", archived, ok)
	}
	retry, err := UninstallLocalSkinPlugin(context.Background(), LocalSkinPluginUninstallRequest{CSGO: csgo, StateDir: stateDir}, nil)
	if err != nil || retry.Incomplete || len(retry.Residuals) != 0 || len(retry.Removed) != 0 {
		t.Fatalf("retry result=%+v err=%v", retry, err)
	}
	assertSentinelsUnchanged(t, csgo, sentinels)
}

func TestLocalSkinUninstallMigratesLegacyUntaggedModifiedBackupInCreatedDirectory(t *testing.T) {
	csgo, stateDir, sentinels, _, _ := installLocalSkinForUninstall(t)
	manifest, found, err := LoadComponentManifest(stateDir, LocalSkinPluginComponentID)
	if err != nil || !found {
		t.Fatalf("load manifest found=%v err=%v", found, err)
	}
	manifest.Version = "3.8.3"
	manifest.Tag = "3.8.3"
	manifest.PayloadSHA256 = strings.Repeat("c", 64)
	if err := SaveComponentManifest(stateDir, manifest); err != nil {
		t.Fatalf("save outdated manifest: %v", err)
	}
	modifiedConfig := []byte("{\"legacy_user\":true}\n")
	configPath := filepath.Join(csgo, filepath.FromSlash(LocalSkinPluginConfigRelPath))
	if err := os.WriteFile(configPath, modifiedConfig, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := InstallLocalSkinPlugin(context.Background(), LocalSkinPluginInstallRequest{CSGO: csgo, StateDir: stateDir}, nil); err != nil {
		t.Fatalf("upgrade local skin plugin: %v", err)
	}
	manifest, found, err = LoadComponentManifest(stateDir, LocalSkinPluginComponentID)
	if err != nil || !found {
		t.Fatalf("reload manifest found=%v err=%v", found, err)
	}
	backupIndex := -1
	for i := range manifest.Backups {
		if strings.EqualFold(manifest.Backups[i].Path, LocalSkinPluginConfigRelPath) {
			backupIndex = i
			break
		}
	}
	if backupIndex < 0 || manifest.Backups[backupIndex].Kind != ManifestBackupKindModifiedOwned {
		t.Fatalf("upgrade backup = %+v", manifest.Backups)
	}
	manifest.Backups[backupIndex].Kind = ""
	if err := SaveComponentManifest(stateDir, manifest); err != nil {
		t.Fatalf("save legacy manifest: %v", err)
	}
	result, err := UninstallLocalSkinPlugin(context.Background(), LocalSkinPluginUninstallRequest{CSGO: csgo, StateDir: stateDir}, nil)
	if err != nil || result.Incomplete || len(result.Residuals) != 0 {
		t.Fatalf("uninstall result=%+v err=%v", result, err)
	}
	if _, err := os.Stat(configPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("legacy modified config left after uninstall: %v", err)
	}
	if _, err := os.Stat(filepath.Dir(configPath)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("legacy config directory left after uninstall: %v", err)
	}
	if !containsString(result.BackedUp, LocalSkinPluginConfigRelPath) || result.BackupArchive == "" {
		t.Fatalf("legacy modified config not archived: %+v", result)
	}
	if data, ok := zipEntryData(t, result.BackupArchive, LocalSkinPluginConfigRelPath); !ok || data != string(modifiedConfig) {
		t.Fatalf("archived legacy config = %q ok=%v", data, ok)
	}
	retry, err := UninstallLocalSkinPlugin(context.Background(), LocalSkinPluginUninstallRequest{CSGO: csgo, StateDir: stateDir}, nil)
	if err != nil || retry.Incomplete || len(retry.Residuals) != 0 || len(retry.Removed) != 0 {
		t.Fatalf("retry result=%+v err=%v", retry, err)
	}
	assertSentinelsUnchanged(t, csgo, sentinels)
}

func TestLocalSkinUninstallRollsBackOnFailure(t *testing.T) {
	csgo, stateDir, sentinels, upstreamManifest, skinStore := installLocalSkinForUninstall(t)
	pluginRel := "addons/counterstrikesharp/plugins/InventorySimulator/InventorySimulator.dll"
	modified := []byte("modified plugin binary")
	if err := os.WriteFile(filepath.Join(csgo, filepath.FromSlash(pluginRel)), modified, 0o644); err != nil {
		t.Fatal(err)
	}
	prev := componentUninstallStepHook
	componentUninstallStepHook = func(stage, rel string) error {
		if stage == "removed" && strings.Contains(rel, "InventorySimulator") {
			return errors.New("injected uninstall failure")
		}
		return nil
	}
	t.Cleanup(func() { componentUninstallStepHook = prev })
	result, err := UninstallLocalSkinPlugin(context.Background(), LocalSkinPluginUninstallRequest{CSGO: csgo, StateDir: stateDir}, nil)
	if err == nil || !strings.Contains(err.Error(), "injected uninstall failure") {
		t.Fatalf("err = %v", err)
	}
	if got, readErr := os.ReadFile(filepath.Join(csgo, filepath.FromSlash(pluginRel))); readErr != nil || !bytes.Equal(got, modified) {
		t.Fatalf("owned file not restored: got=%q err=%v", got, readErr)
	}
	if _, err := os.Stat(filepath.Join(csgo, filepath.FromSlash(LocalSkinPluginConfigRelPath))); err != nil {
		t.Fatalf("config not restored: %v", err)
	}
	if _, err := os.Stat(LocalSkinRuntimeInventoryPath(stateDir)); err != nil {
		t.Fatalf("runtime inventory not restored: %v", err)
	}
	if _, err := os.Stat(ComponentManifestPath(stateDir, LocalSkinPluginComponentID)); err != nil {
		t.Fatalf("manifest not restored: %v", err)
	}
	if result.BackupArchive != "" {
		if _, err := os.Stat(result.BackupArchive); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("backup archive left after rollback: %v", err)
		}
	}
	assertSentinelsUnchanged(t, csgo, sentinels)
	gotUpstream, readErr := os.ReadFile(ComponentManifestPath(stateDir, UpstreamPatchComponentID))
	if readErr != nil || !bytes.Equal(gotUpstream, upstreamManifest) {
		t.Fatalf("upstream manifest changed: %v", readErr)
	}
	gotStore, readErr := os.ReadFile(SkinStorePath(stateDir))
	if readErr != nil || !bytes.Equal(gotStore, skinStore) {
		t.Fatalf("skin store changed: %v", readErr)
	}
}

func TestLocalSkinUninstallBlockedWhileCS2Running(t *testing.T) {
	csgo, stateDir, sentinels, _, _ := installLocalSkinForUninstall(t)
	prev := upstreamCS2Running
	upstreamCS2Running = func() bool { return true }
	t.Cleanup(func() { upstreamCS2Running = prev })
	result, err := UninstallLocalSkinPlugin(context.Background(), LocalSkinPluginUninstallRequest{CSGO: csgo, StateDir: stateDir}, nil)
	if !errors.Is(err, ErrLocalSkinUninstallCS2Running) || result.Incomplete {
		t.Fatalf("result=%+v err=%v", result, err)
	}
	if _, err := os.Stat(ComponentManifestPath(stateDir, LocalSkinPluginComponentID)); err != nil {
		t.Fatalf("manifest removed while CS2 running: %v", err)
	}
	if _, err := os.Stat(LocalSkinRuntimeInventoryPath(stateDir)); err != nil {
		t.Fatalf("runtime inventory removed while CS2 running: %v", err)
	}
	assertSentinelsUnchanged(t, csgo, sentinels)
}

func TestUpstreamGatesBlockWhenLocalSkinPluginInstalledOrDisabled(t *testing.T) {
	for _, enabled := range []bool{true, false} {
		name := "disabled"
		if enabled {
			name = "enabled"
		}
		t.Run(name, func(t *testing.T) {
			csgo, stateDir, _, upstreamManifest, _ := installLocalSkinForUninstall(t)
			manifest, found, err := LoadComponentManifest(stateDir, LocalSkinPluginComponentID)
			if err != nil || !found {
				t.Fatalf("manifest found=%v err=%v", found, err)
			}
			manifest.Enabled = enabled
			if err := SaveComponentManifest(stateDir, manifest); err != nil {
				t.Fatal(err)
			}
			svc := NewComponentLifecycleService()
			inspection := svc.InspectUpstreamUninstall(csgo, stateDir)
			if inspection.Eligible || len(inspection.Dependents) == 0 || !containsString(inspection.Dependents, LocalSkinPluginComponentID) {
				t.Fatalf("inspection = %+v", inspection)
			}
			if _, err := svc.UninstallUpstreamPatch(context.Background(), UpstreamPatchUninstallRequest{CSGO: csgo, StateDir: stateDir}, nil); !errors.Is(err, ErrComponentHasDependents) {
				t.Fatalf("uninstall upstream err = %v", err)
			}
			if _, err := svc.InstallUpstreamPatch(context.Background(), UpstreamPatchInstallRequest{CSGO: csgo, StateDir: stateDir}, nil); !errors.Is(err, ErrLocalSkinPluginBlocksUpstream) {
				t.Fatalf("update upstream err = %v", err)
			}
			gotUpstream, readErr := os.ReadFile(ComponentManifestPath(stateDir, UpstreamPatchComponentID))
			if readErr != nil || !bytes.Equal(gotUpstream, upstreamManifest) {
				t.Fatalf("upstream manifest changed: %v", readErr)
			}
			if _, err := UninstallLocalSkinPlugin(context.Background(), LocalSkinPluginUninstallRequest{CSGO: csgo, StateDir: stateDir}, nil); err != nil {
				t.Fatalf("uninstall local skin: %v", err)
			}
			if _, err := svc.InstallUpstreamPatch(context.Background(), UpstreamPatchInstallRequest{CSGO: csgo, StateDir: stateDir}, nil); errors.Is(err, ErrLocalSkinPluginBlocksUpstream) {
				t.Fatalf("upstream update still blocked after plugin uninstall")
			}
		})
	}
}
