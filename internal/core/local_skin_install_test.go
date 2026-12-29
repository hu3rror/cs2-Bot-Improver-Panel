package core

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func localSkinInstallFixture(t *testing.T) (string, string) {
	t.Helper()
	csgo, stateDir, _ := localSkinCompatibilityFixture(t, PlatformLinux)
	if err := os.Remove(ComponentManifestPath(stateDir, LocalSkinPluginComponentID)); err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	prev := upstreamCS2Running
	upstreamCS2Running = func() bool { return false }
	t.Cleanup(func() { upstreamCS2Running = prev })
	return csgo, stateDir
}

func sentinelLocalSkinFiles(t *testing.T, csgo string) map[string][]byte {
	t.Helper()
	files := map[string][]byte{
		"gameinfo.gi": []byte("Game\tcsgo\n"),
		"core.json":   []byte("{}\n"),
		"addons/metamod/bin/linuxsteamrt64/metamod.2.cs2.so": []byte("metamod"),
		"addons/counterstrikesharp/plugins/BotAI/BotAI.dll":  []byte("bot plugin"),
	}
	for rel, data := range files {
		target := filepath.Join(csgo, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return files
}

func assertSentinelsUnchanged(t *testing.T, csgo string, files map[string][]byte) {
	t.Helper()
	for rel, want := range files {
		got, err := os.ReadFile(filepath.Join(csgo, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatalf("read sentinel %s: %v", rel, err)
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("sentinel %s changed: %q", rel, got)
		}
	}
}

func TestLocalSkinPluginInstallWritesOfflineConfigAndOwnedManifest(t *testing.T) {
	csgo, stateDir := localSkinInstallFixture(t)
	sentinels := sentinelLocalSkinFiles(t, csgo)
	result, err := InstallLocalSkinPlugin(context.Background(), LocalSkinPluginInstallRequest{CSGO: csgo, StateDir: stateDir}, nil)
	if err != nil {
		t.Fatalf("install: %v", err)
	}
	if !result.Installed || !result.Enabled || result.ManifestPath != ComponentManifestPath(stateDir, LocalSkinPluginComponentID) {
		t.Fatalf("result = %+v", result)
	}
	manifest, found, err := LoadComponentManifest(stateDir, LocalSkinPluginComponentID)
	if err != nil || !found {
		t.Fatalf("manifest found=%v err=%v", found, err)
	}
	if !manifest.Enabled || manifest.Version != LocalSkinPluginVersion || manifest.PayloadSHA256 != LocalSkinPluginArchiveSHA256 {
		t.Fatalf("manifest identity = %+v", manifest)
	}
	if len(manifest.Dependencies) != 1 || manifest.Dependencies[0] != UpstreamPatchComponentID {
		t.Fatalf("manifest dependencies = %+v", manifest.Dependencies)
	}
	bundle, err := readLocalSkinBundle(bundledLocalSkinPluginArchive())
	if err != nil {
		t.Fatal(err)
	}
	if len(manifest.OwnedFiles) != len(bundle) {
		t.Fatalf("owned files = %d, want %d", len(manifest.OwnedFiles), len(bundle))
	}
	for _, f := range manifest.OwnedFiles {
		allowed := strings.HasPrefix(f.Path, "addons/counterstrikesharp/plugins/InventorySimulator/") || f.Path == "addons/counterstrikesharp/gamedata/inventory-simulator.json"
		if !allowed {
			t.Fatalf("unexpected owned file %q", f.Path)
		}
	}
	for _, forbidden := range []string{
		"addons/counterstrikesharp/bin/linuxsteamrt64/counterstrikesharp.so",
		"addons/metamod/",
		"addons/counterstrikesharp/plugins/BotAI/",
		"core.json",
		"gameinfo.gi",
	} {
		for _, f := range append(append([]ManifestFile{}, manifest.OwnedFiles...), manifest.GeneratedFiles...) {
			if f.Path == forbidden || strings.HasPrefix(f.Path, forbidden) {
				t.Fatalf("manifest owns forbidden path %q", f.Path)
			}
		}
	}
	if len(manifest.GeneratedFiles) != 1 || manifest.GeneratedFiles[0].Path != LocalSkinPluginConfigRelPath {
		t.Fatalf("generated files = %+v", manifest.GeneratedFiles)
	}
	for _, dir := range manifest.CreatedDirectories {
		for _, forbidden := range []string{"addons", "addons/counterstrikesharp", "addons/counterstrikesharp/plugins", "addons/metamod"} {
			if dir == forbidden {
				t.Fatalf("manifest owns shared directory %q", dir)
			}
		}
	}
	configPath := filepath.Join(csgo, filepath.FromSlash(LocalSkinPluginConfigRelPath))
	rawConfig, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	var cfg map[string]any
	if err := json.Unmarshal(rawConfig, &cfg); err != nil {
		t.Fatalf("config JSON: %v\n%s", err, rawConfig)
	}
	inventoryPath, _ := cfg["invsim_file"].(string)
	runtimePath := LocalSkinRuntimeInventoryPath(stateDir)
	if !filepath.IsAbs(inventoryPath) || inventoryPath != runtimePath {
		t.Fatalf("invsim_file = %q, want %q", inventoryPath, runtimePath)
	}
	if !strings.HasPrefix(inventoryPath, stateDir) {
		t.Fatalf("invsim_file outside state dir: %q", inventoryPath)
	}
	checks := map[string]any{
		"invsim_url":                           LocalSkinOfflineRemoteURL,
		"invsim_apikey":                        "",
		"invsim_ws_enabled":                    false,
		"invsim_wslogin":                       false,
		"invsim_persist_inventory":             false,
		"invsim_spray_enabled":                 false,
		"invsim_public_api_stattrak_increment": false,
		"invsim_public_api_spray_consume":      false,
	}
	for k, want := range checks {
		got, ok := cfg[k]
		if !ok || got != want {
			t.Fatalf("config %s = %#v (present=%v), want %#v", k, got, ok, want)
		}
	}
	if _, err := os.Stat(filepath.Join(stateDir, "inventories.json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unexpected inventories.json in state root: %v", err)
	}
	runtimeData, err := os.ReadFile(runtimePath)
	if err != nil {
		t.Fatalf("runtime inventory missing: %v", err)
	}
	store, err := LoadSkinStore(stateDir)
	if err != nil {
		t.Fatal(err)
	}
	wantRuntime, err := LocalSkinRuntimeInventoryBytes(store)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(runtimeData, wantRuntime) {
		t.Fatalf("runtime inventory mismatch: %s vs %s", runtimeData, wantRuntime)
	}
	assertSentinelsUnchanged(t, csgo, sentinels)
}

func TestLocalSkinPluginInstallBlocksOnPreflightGates(t *testing.T) {
	cases := []struct {
		name  string
		setup func(t *testing.T, csgo, stateDir string)
		want  error
	}{
		{
			name: "cs2 running",
			setup: func(t *testing.T, csgo, stateDir string) {
				upstreamCS2Running = func() bool { return true }
			},
			want: ErrLocalSkinCS2Running,
		},
		{
			name: "missing upstream",
			setup: func(t *testing.T, csgo, stateDir string) {
				if err := os.Remove(ComponentManifestPath(stateDir, UpstreamPatchComponentID)); err != nil {
					t.Fatal(err)
				}
			},
			want: ErrLocalSkinPluginBlocked,
		},
		{
			name: "missing runtime",
			setup: func(t *testing.T, csgo, stateDir string) {
				descriptor, _, _ := LocalSkinCompatibilityDescriptorForPlatform(PlatformLinux)
				if err := os.Remove(filepath.Join(csgo, filepath.FromSlash(descriptor.RuntimeDependency.Path))); err != nil {
					t.Fatal(err)
				}
			},
			want: ErrLocalSkinPluginBlocked,
		},
		{
			name: "build mismatch",
			setup: func(t *testing.T, csgo, stateDir string) {
				steamInf := filepath.Join(csgo, "steam.inf")
				data, err := os.ReadFile(steamInf)
				if err != nil {
					t.Fatal(err)
				}
				data = bytes.Replace(data, []byte("1.42.0.2"), []byte("1.40.0.0"), 1)
				if err := os.WriteFile(steamInf, data, 0o644); err != nil {
					t.Fatal(err)
				}
			},
			want: ErrLocalSkinPluginBlocked,
		},
		{
			name: "platform mismatch",
			setup: func(t *testing.T, csgo, stateDir string) {
				manifest, found, err := LoadComponentManifest(stateDir, UpstreamPatchComponentID)
				if err != nil || !found {
					t.Fatalf("manifest found=%v err=%v", found, err)
				}
				manifest.Platform = PlatformWindows
				if err := SaveComponentManifest(stateDir, manifest); err != nil {
					t.Fatal(err)
				}
			},
			want: ErrLocalSkinPluginBlocked,
		},
		{
			name: "probe failure",
			setup: func(t *testing.T, csgo, stateDir string) {
				descriptor, _, _ := LocalSkinCompatibilityDescriptorForPlatform(PlatformLinux)
				writeLocalSkinModules(t, csgo, descriptor.Probes, PlatformLinux, true)
			},
			want: ErrLocalSkinPluginBlocked,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			csgo, stateDir := localSkinInstallFixture(t)
			tc.setup(t, csgo, stateDir)
			_, err := InstallLocalSkinPlugin(context.Background(), LocalSkinPluginInstallRequest{CSGO: csgo, StateDir: stateDir}, nil)
			if !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
			if _, err := os.Stat(filepath.Join(csgo, "addons/counterstrikesharp/plugins/InventorySimulator/InventorySimulator.dll")); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("blocked install wrote plugin file: %v", err)
			}
			if _, err := os.Stat(ComponentManifestPath(stateDir, LocalSkinPluginComponentID)); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("blocked install wrote manifest: %v", err)
			}
		})
	}
}

func TestLocalSkinPluginInstallRollbackRemovesResidue(t *testing.T) {
	csgo, stateDir := localSkinInstallFixture(t)
	sentinels := sentinelLocalSkinFiles(t, csgo)
	prev := localSkinInstallStepHook
	localSkinInstallStepHook = func(stage, rel string) error {
		if stage == "manifest" {
			return errors.New("injected manifest failure")
		}
		return nil
	}
	t.Cleanup(func() { localSkinInstallStepHook = prev })
	_, err := InstallLocalSkinPlugin(context.Background(), LocalSkinPluginInstallRequest{CSGO: csgo, StateDir: stateDir}, nil)
	if err == nil || !strings.Contains(err.Error(), "injected manifest failure") {
		t.Fatalf("err = %v", err)
	}
	for _, rel := range []string{
		"addons/counterstrikesharp/plugins/InventorySimulator/InventorySimulator.dll",
		"addons/counterstrikesharp/plugins/InventorySimulator/lang/en.json",
		"addons/counterstrikesharp/gamedata/inventory-simulator.json",
		LocalSkinPluginConfigRelPath,
	} {
		if _, err := os.Stat(filepath.Join(csgo, filepath.FromSlash(rel))); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("residue left at %s: %v", rel, err)
		}
	}
	if _, err := os.Stat(ComponentManifestPath(stateDir, LocalSkinPluginComponentID)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("manifest left after rollback: %v", err)
	}
	if _, err := os.Stat(LocalSkinRuntimeInventoryPath(stateDir)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("runtime inventory left after rollback: %v", err)
	}
	assertSentinelsUnchanged(t, csgo, sentinels)
}

func TestLocalSkinPluginEnableBlockedByLegacyRelativeInventory(t *testing.T) {
	csgo, stateDir := localSkinInstallFixture(t)
	legacyRel := "addons/counterstrikesharp/configs/plugins/InventorySimulator/inventories.json"
	legacyPath := filepath.Join(csgo, filepath.FromSlash(legacyRel))
	if err := os.MkdirAll(filepath.Dir(legacyPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(legacyPath, []byte("legacy sentinel"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := InstallLocalSkinPlugin(context.Background(), LocalSkinPluginInstallRequest{CSGO: csgo, StateDir: stateDir}, nil); !errors.Is(err, ErrLocalSkinPluginBlocked) {
		t.Fatalf("install err = %v", err)
	}
	if got, err := os.ReadFile(legacyPath); err != nil || string(got) != "legacy sentinel" {
		t.Fatalf("legacy file changed = %q err=%v", got, err)
	}
	if _, found, err := LoadComponentManifest(stateDir, LocalSkinPluginComponentID); err != nil || found {
		t.Fatalf("manifest created despite legacy gate: found=%v err=%v", found, err)
	}
	if err := os.Remove(legacyPath); err != nil {
		t.Fatal(err)
	}
	if _, err := InstallLocalSkinPlugin(context.Background(), LocalSkinPluginInstallRequest{CSGO: csgo, StateDir: stateDir}, nil); err != nil {
		t.Fatalf("install after removing legacy: %v", err)
	}
}

func TestLocalSkinRuntimeInventoryRegeneratesOnStoreSaveWhenInstalled(t *testing.T) {
	csgo, stateDir := localSkinInstallFixture(t)
	if _, err := InstallLocalSkinPlugin(context.Background(), LocalSkinPluginInstallRequest{CSGO: csgo, StateDir: stateDir}, nil); err != nil {
		t.Fatal(err)
	}
	inventory := SkinInventory{
		Knives: map[string]SkinInventoryItem{
			"2": {Def: ptrInt(507), Paint: ptrInt(1234), Wear: ptrFloat(0.05), Seed: ptrInt(321)},
		},
	}
	store, err := SaveSkinRecord(stateDir, "76561198000000001", inventory)
	if err != nil {
		t.Fatal(err)
	}
	projection, err := ProjectSkinInventory(store)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(LocalSkinRuntimeInventoryPath(stateDir))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, projection.JSON) {
		t.Fatalf("runtime inventory not regenerated:\n%s\n%s", got, projection.JSON)
	}
	if _, err := os.Stat(filepath.Join(csgo, "inventories.json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unexpected game inventories.json: %v", err)
	}
}

func TestLocalSkinPluginInstallBlocksOnChecksumMismatch(t *testing.T) {
	csgo, stateDir := localSkinInstallFixture(t)
	_, err := installLocalSkinPluginArchive(context.Background(), csgo, stateDir, []byte("corrupt archive"), nil)
	if !errors.Is(err, ErrLocalSkinPluginChecksum) {
		t.Fatalf("err = %v, want checksum mismatch", err)
	}
	if _, err := os.Stat(filepath.Join(csgo, "addons/counterstrikesharp/plugins/InventorySimulator/InventorySimulator.dll")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("blocked install wrote plugin file: %v", err)
	}
}

func TestLocalSkinPluginInstallMakesNoNetworkRequests(t *testing.T) {
	csgo, stateDir := localSkinInstallFixture(t)
	spy := &countingRoundTripper{}
	prev := http.DefaultTransport
	http.DefaultTransport = spy
	t.Cleanup(func() { http.DefaultTransport = prev })
	if _, err := InstallLocalSkinPlugin(context.Background(), LocalSkinPluginInstallRequest{CSGO: csgo, StateDir: stateDir}, nil); err != nil {
		t.Fatal(err)
	}
	_ = InspectLocalSkins(csgo, stateDir)
	if _, err := UninstallLocalSkinPlugin(context.Background(), LocalSkinPluginUninstallRequest{CSGO: csgo, StateDir: stateDir}, nil); err != nil {
		t.Fatal(err)
	}
	if spy.calls.Load() != 0 {
		t.Fatalf("network requests = %d", spy.calls.Load())
	}
}

type countingRoundTripper struct {
	calls atomic.Int32
}

func (c *countingRoundTripper) RoundTrip(*http.Request) (*http.Response, error) {
	c.calls.Add(1)
	return nil, errors.New("network disabled")
}

func TestLocalSkinRuntimeInventoryRegeneratesWhenInstalledAndDisabled(t *testing.T) {
	csgo, stateDir := localSkinInstallFixture(t)
	if _, err := InstallLocalSkinPlugin(context.Background(), LocalSkinPluginInstallRequest{CSGO: csgo, StateDir: stateDir}, nil); err != nil {
		t.Fatal(err)
	}
	manifest, found, err := LoadComponentManifest(stateDir, LocalSkinPluginComponentID)
	if err != nil || !found {
		t.Fatalf("manifest found=%v err=%v", found, err)
	}
	manifest.Enabled = false
	if err := SaveComponentManifest(stateDir, manifest); err != nil {
		t.Fatal(err)
	}
	store, err := SaveSkinRecord(stateDir, "76561198000000001", SkinInventory{
		Knives: map[string]SkinInventoryItem{
			"2": {Def: ptrInt(507), Paint: ptrInt(99), Wear: ptrFloat(0.1), Seed: ptrInt(7)},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	want, err := LocalSkinRuntimeInventoryBytes(store)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(LocalSkinRuntimeInventoryPath(stateDir))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("runtime inventory not regenerated for disabled install")
	}
}
