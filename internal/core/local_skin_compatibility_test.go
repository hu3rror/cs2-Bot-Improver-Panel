package core

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/testfixture"
)

func localSkinProbeCode(t *testing.T, probes []Probe, module string) []byte {
	t.Helper()
	var out []byte
	for _, probe := range probes {
		if probe.Module != module {
			continue
		}
		pattern, err := ParseSignaturePattern(probe.Pattern)
		if err != nil {
			t.Fatalf("parse probe %q: %v", probe.Name, err)
		}
		for _, b := range pattern {
			if b < 0 {
				out = append(out, 0x90)
			} else {
				out = append(out, byte(b))
			}
		}
		out = append(out, 0xCC, 0xCC, 0xCC, 0xCC)
	}
	return out
}

func writeLocalSkinModules(t *testing.T, csgo string, probes []Probe, platform string, failEngine bool) {
	t.Helper()
	serverModule, engineModule := "server.dll", "engine2.dll"
	if platform == PlatformLinux {
		serverModule, engineModule = "libserver.so", "libengine2.so"
	}
	engineCode := localSkinProbeCode(t, probes, engineModule)
	if failEngine {
		engineCode = []byte{0xCC, 0xCC, 0xCC, 0xCC}
	}
	serverCode := localSkinProbeCode(t, probes, serverModule)
	if platform == PlatformLinux {
		writeLinuxModule(t, csgo, serverModule, serverCode)
		writeLinuxModule(t, csgo, engineModule, engineCode)
		return
	}
	writeModule(t, csgo, serverModule, serverCode)
	writeModule(t, csgo, engineModule, engineCode)
}

func saveLocalSkinTestManifest(t *testing.T, stateDir, component, platform, version string) {
	t.Helper()
	manifest := ComponentManifest{
		SchemaVersion: ComponentManifestVersion,
		Component:     component,
		Platform:      platform,
		Version:       version,
		Tag:           version,
		PayloadSHA256: func() string {
			if component == LocalSkinPluginComponentID && version == LocalSkinPluginVersion {
				return LocalSkinPluginArchiveSHA256
			}
			return strings.Repeat("b", 64)
		}(),
		OwnedFiles:         []ManifestFile{},
		GeneratedFiles:     []ManifestFile{},
		CreatedDirectories: []string{},
		Backups:            []ManifestBackup{},
		Dependencies:       []string{},
		Enabled:            true,
	}
	if component == LocalSkinPluginComponentID {
		manifest.Dependencies = []string{UpstreamPatchComponentID}
	}
	if err := SaveComponentManifest(stateDir, manifest); err != nil {
		t.Fatalf("save %s manifest: %v", component, err)
	}
}

func writeLocalSkinRuntime(t *testing.T, csgo, platform string) {
	t.Helper()
	descriptor, ok, err := LocalSkinCompatibilityDescriptorForPlatform(platform)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatalf("descriptor missing for %q", platform)
	}
	runtimePath := filepath.Join(csgo, filepath.FromSlash(descriptor.RuntimeDependency.Path))
	if err := os.MkdirAll(filepath.Dir(runtimePath), 0o755); err != nil {
		t.Fatal(err)
	}
	var data []byte
	if platform == PlatformLinux {
		data = testfixture.LinuxRuntime(LocalSkinRequiredRuntimeName, LocalSkinRequiredRuntimeVersion)
	} else {
		data = testfixture.WindowsRuntime(LocalSkinRequiredRuntimeName, LocalSkinRequiredRuntimeVersion)
	}
	if platform == PlatformLinux {
		key := PlatformLinux + "/" + LocalSkinRequiredRuntimeVersion
		localSkinTrustedRuntimeHashesMu.Lock()
		prev, had := localSkinTrustedRuntimeHashes[key]
		sum := sha256.Sum256(data)
		localSkinTrustedRuntimeHashes[key] = hex.EncodeToString(sum[:])
		localSkinTrustedRuntimeHashesMu.Unlock()
		t.Cleanup(func() {
			localSkinTrustedRuntimeHashesMu.Lock()
			defer localSkinTrustedRuntimeHashesMu.Unlock()
			if had {
				localSkinTrustedRuntimeHashes[key] = prev
			} else {
				delete(localSkinTrustedRuntimeHashes, key)
			}
		})
	}
	if err := os.WriteFile(runtimePath, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func localSkinCompatibilityFixture(t *testing.T, platform string) (string, string, LocalSkinCompatibilityDescriptor) {
	t.Helper()
	csgo := writeTestCS2Tree(t)
	descriptor, ok, err := LocalSkinCompatibilityDescriptorForPlatform(platform)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatalf("descriptor missing for %q", platform)
	}
	writeLocalSkinModules(t, csgo, descriptor.Probes, platform, false)
	stateDir := t.TempDir()
	saveLocalSkinTestManifest(t, stateDir, UpstreamPatchComponentID, platform, "v1.4.10")
	saveLocalSkinTestManifest(t, stateDir, LocalSkinPluginComponentID, platform, LocalSkinPluginVersion)
	writeLocalSkinRuntime(t, csgo, platform)
	return csgo, stateDir, descriptor
}

func hasLocalSkinReason(result LocalSkinCompatibilityStatus, code string) bool {
	for _, reason := range result.BlockingReasons {
		if reason.Code == code {
			return true
		}
	}
	return false
}

func TestLocalSkinCompatibilityDescriptorsCoverBothPlatforms(t *testing.T) {
	descriptors, err := LocalSkinCompatibilityDescriptors()
	if err != nil {
		t.Fatal(err)
	}
	if len(descriptors) != 2 {
		t.Fatalf("descriptors = %d, want 2", len(descriptors))
	}
	seen := map[string]bool{}
	for _, descriptor := range descriptors {
		seen[descriptor.Platform] = true
		if descriptor.Component != LocalSkinPluginComponentID || descriptor.PluginVersion != LocalSkinPluginVersion {
			t.Fatalf("descriptor identity = %+v", descriptor)
		}
		if descriptor.CS2Build.BuildID != "27459479" || descriptor.CS2Build.PatchVersion != "1.42.0.2" || descriptor.CS2Build.SourceRevision != "11349698" {
			t.Fatalf("descriptor CS2 build = %+v", descriptor.CS2Build)
		}
		if descriptor.RuntimeDependency.Name != "CounterStrikeSharp" || descriptor.RuntimeDependency.Version != "1.0.381" ||
			descriptor.RuntimeDependency.PluginAPI != "1.0.380" ||
			descriptor.RuntimeDependency.APICompatibility != LocalSkinRuntimeAPIUnverified {
			t.Fatalf("descriptor runtime = %+v", descriptor.RuntimeDependency)
		}
		if len(descriptor.Dependencies) != 1 || descriptor.Dependencies[0] != UpstreamPatchComponentID {
			t.Fatalf("descriptor dependencies = %+v", descriptor.Dependencies)
		}
		if len(descriptor.Probes) != 19 {
			t.Fatalf("%s probes = %d, want 19", descriptor.Platform, len(descriptor.Probes))
		}
		if descriptor.NumericOffsetCount != 17 || descriptor.NumericOffsetsVerifiable {
			t.Fatalf("descriptor offsets = count %d verifiable %v", descriptor.NumericOffsetCount, descriptor.NumericOffsetsVerifiable)
		}
		wantModule := map[string]bool{"server.dll": true, "engine2.dll": true}
		if descriptor.Platform == PlatformLinux {
			wantModule = map[string]bool{"libserver.so": true, "libengine2.so": true}
		}
		for _, probe := range descriptor.Probes {
			if !wantModule[probe.Module] {
				t.Fatalf("%s probe %q module = %q", descriptor.Platform, probe.Name, probe.Module)
			}
			if strings.Contains(probe.Name, "offsets") {
				t.Fatalf("%s probe includes numeric offset: %q", descriptor.Platform, probe.Name)
			}
		}
	}
	if !seen[PlatformWindows] || !seen[PlatformLinux] {
		t.Fatalf("platform descriptors = %+v", seen)
	}
}

func TestLocalSkinCompatibilityMatchesOnBothPlatforms(t *testing.T) {
	for _, platform := range []string{PlatformWindows, PlatformLinux} {
		t.Run(platform, func(t *testing.T) {
			csgo, stateDir, descriptor := localSkinCompatibilityFixture(t, platform)
			result := InspectLocalSkinCompatibility(csgo, stateDir)
			if !result.Compatible || len(result.BlockingReasons) != 0 {
				t.Fatalf("compatibility = %+v", result)
			}
			if result.Platform != platform || !result.PlatformMatch || !result.BuildMatch || !result.ProbesPassed {
				t.Fatalf("compatibility checks = %+v", result)
			}
			if !result.Dependencies.UpstreamPatchInstalled || !result.Dependencies.RuntimeInstalled {
				t.Fatalf("dependencies = %+v", result.Dependencies)
			}
			if result.Descriptor.Platform != platform || len(result.Descriptor.Probes) != 19 || result.Descriptor.RuntimeDependency.Path != descriptor.RuntimeDependency.Path {
				t.Fatalf("result descriptor = %+v", result.Descriptor)
			}
		})
	}
}

func TestLocalSkinCompatibilityBlocksEachGateOnBothPlatforms(t *testing.T) {
	for _, platform := range []string{PlatformWindows, PlatformLinux} {
		t.Run(platform, func(t *testing.T) {
			tests := []struct {
				name  string
				code  string
				setup func(t *testing.T, csgo, stateDir string, descriptor LocalSkinCompatibilityDescriptor)
			}{
				{
					name: "missing dependency",
					code: LocalSkinCompatibilityReasonMissingUpstreamPatch,
					setup: func(t *testing.T, csgo, stateDir string, descriptor LocalSkinCompatibilityDescriptor) {
						if err := os.Remove(ComponentManifestPath(stateDir, UpstreamPatchComponentID)); err != nil {
							t.Fatal(err)
						}
					},
				},
				{
					name: "missing runtime",
					code: LocalSkinCompatibilityReasonMissingRuntime,
					setup: func(t *testing.T, csgo, stateDir string, descriptor LocalSkinCompatibilityDescriptor) {
						if err := os.Remove(filepath.Join(csgo, filepath.FromSlash(descriptor.RuntimeDependency.Path))); err != nil {
							t.Fatal(err)
						}
					},
				},
				{
					name: "incompatible runtime",
					code: LocalSkinCompatibilityReasonRuntimeIncompatible,
					setup: func(t *testing.T, csgo, stateDir string, descriptor LocalSkinCompatibilityDescriptor) {
						runtimePath := filepath.Join(csgo, filepath.FromSlash(descriptor.RuntimeDependency.Path))
						if err := os.WriteFile(runtimePath, nil, 0o644); err != nil {
							t.Fatal(err)
						}
					},
				},
				{
					name: "platform mismatch",
					code: LocalSkinCompatibilityReasonPlatformMismatch,
					setup: func(t *testing.T, csgo, stateDir string, descriptor LocalSkinCompatibilityDescriptor) {
						other := PlatformWindows
						if platform == PlatformWindows {
							other = PlatformLinux
						}
						saveLocalSkinTestManifest(t, stateDir, LocalSkinPluginComponentID, other, LocalSkinPluginVersion)
					},
				},
				{
					name: "build mismatch",
					code: LocalSkinCompatibilityReasonBuildMismatch,
					setup: func(t *testing.T, csgo, stateDir string, descriptor LocalSkinCompatibilityDescriptor) {
						manifestPath := filepath.Join(SteamRootFromCSGO(csgo), "steamapps", "appmanifest_730.acf")
						data, err := os.ReadFile(manifestPath)
						if err != nil {
							t.Fatal(err)
						}
						updated := strings.Replace(string(data), "27459479", "27459478", 1)
						if updated == string(data) {
							t.Fatalf("build fixture did not contain build id: %s", data)
						}
						if err := os.WriteFile(manifestPath, []byte(updated), 0o644); err != nil {
							t.Fatal(err)
						}
					},
				},
				{
					name: "probe failure",
					code: LocalSkinCompatibilityReasonProbeFailure,
					setup: func(t *testing.T, csgo, stateDir string, descriptor LocalSkinCompatibilityDescriptor) {
						writeLocalSkinModules(t, csgo, descriptor.Probes, platform, true)
					},
				},
			}
			for _, tc := range tests {
				t.Run(tc.name, func(t *testing.T) {
					csgo, stateDir, descriptor := localSkinCompatibilityFixture(t, platform)
					tc.setup(t, csgo, stateDir, descriptor)
					result := InspectLocalSkinCompatibility(csgo, stateDir)
					if result.Compatible {
						t.Fatalf("compatibility unexpectedly allowed: %+v", result)
					}
					if !hasLocalSkinReason(result, tc.code) {
						t.Fatalf("missing reason %q: %+v", tc.code, result.BlockingReasons)
					}
					for _, reason := range result.BlockingReasons {
						if strings.TrimSpace(reason.Message) == "" {
							t.Fatalf("reason %q has no actionable message", reason.Code)
						}
					}
				})
			}
		})
	}
}

func TestLocalSkinCompatibilityRejectsArbitraryAndWrongRuntimeVersion(t *testing.T) {
	for _, platform := range []string{PlatformWindows, PlatformLinux} {
		for name, content := range map[string]string{
			"arbitrary":     "runtime",
			"spoofed":       "not a real PE binary\nCounterStrikeSharp 1.0.381\n",
			"wrong-version": "CounterStrikeSharp 1.0.380\n",
			"wrong-prefix":  "CounterStrikeSharp 11.0.381\n",
			"wrong-suffix":  "CounterStrikeSharp 1.0.3810\n",
			"wrong-dotted":  "CounterStrikeSharp 1.0.381.2\n",
		} {
			t.Run(platform+"/"+name, func(t *testing.T) {
				csgo, stateDir, descriptor := localSkinCompatibilityFixture(t, platform)
				runtimePath := filepath.Join(csgo, filepath.FromSlash(descriptor.RuntimeDependency.Path))
				if err := os.WriteFile(runtimePath, []byte(content), 0o644); err != nil {
					t.Fatal(err)
				}
				result := InspectLocalSkinCompatibility(csgo, stateDir)
				if result.Compatible || result.Dependencies.RuntimeInstalled {
					t.Fatalf("unverified runtime accepted: %+v", result)
				}
				if !hasLocalSkinReason(result, LocalSkinCompatibilityReasonRuntimeIncompatible) {
					t.Fatalf("missing runtime_incompatible: %+v", result.BlockingReasons)
				}
				for _, reason := range result.BlockingReasons {
					if strings.Contains(reason.Message, "1.0.381") && strings.Contains(reason.Message, "Install") {
						return
					}
				}
				t.Fatalf("runtime reason not actionable: %+v", result.BlockingReasons)
			})
		}
	}
}

func TestLocalSkinCompatibilityRejectsRuntimeMarkerWithoutMetadata(t *testing.T) {
	csgo, stateDir, descriptor := localSkinCompatibilityFixture(t, PlatformWindows)
	runtimePath := filepath.Join(csgo, filepath.FromSlash(descriptor.RuntimeDependency.Path))
	if err := os.WriteFile(runtimePath, makePE64(t, []byte("CounterStrikeSharp 1.0.381")), 0o644); err != nil {
		t.Fatal(err)
	}
	result := InspectLocalSkinCompatibility(csgo, stateDir)
	if result.Compatible || result.Dependencies.RuntimeInstalled || !hasLocalSkinReason(result, LocalSkinCompatibilityReasonRuntimeIncompatible) {
		t.Fatalf("PE with marker but no version metadata accepted: %+v", result)
	}
	csgo, stateDir, descriptor = localSkinCompatibilityFixture(t, PlatformLinux)
	runtimePath = filepath.Join(csgo, filepath.FromSlash(descriptor.RuntimeDependency.Path))
	if err := os.WriteFile(runtimePath, makeELF64(t, []byte("CounterStrikeSharp 1.0.381")), 0o644); err != nil {
		t.Fatal(err)
	}
	result = InspectLocalSkinCompatibility(csgo, stateDir)
	if result.Compatible || result.Dependencies.RuntimeInstalled || !hasLocalSkinReason(result, LocalSkinCompatibilityReasonRuntimeIncompatible) {
		t.Fatalf("ELF with marker but no metadata section accepted: %+v", result)
	}
}

func makeLooseELFRodataRuntime(t *testing.T, content string) []byte {
	t.Helper()
	const sectionTable = 64
	const codeOffset = 0x100
	const rodataOffset = 0x110
	rodata := append([]byte(content), 0)
	data := make([]byte, rodataOffset+len(rodata))
	copy(data[codeOffset:], []byte{0xC3, 0x90, 0x90, 0x90})
	copy(data[rodataOffset:], rodata)
	copy(data[0:4], []byte{0x7f, 'E', 'L', 'F'})
	data[4] = 2
	data[5] = 1
	data[6] = 1
	binary.LittleEndian.PutUint16(data[16:18], 3)
	binary.LittleEndian.PutUint16(data[18:20], 0x3e)
	binary.LittleEndian.PutUint32(data[20:24], 1)
	binary.LittleEndian.PutUint64(data[40:48], sectionTable)
	binary.LittleEndian.PutUint16(data[52:54], 64)
	binary.LittleEndian.PutUint16(data[58:60], 64)
	binary.LittleEndian.PutUint16(data[60:62], 2)
	writeSection := func(off int, secType uint32, flags uint64, offset uint64, size uint64) {
		binary.LittleEndian.PutUint32(data[off+4:off+8], secType)
		binary.LittleEndian.PutUint64(data[off+8:off+16], flags)
		binary.LittleEndian.PutUint64(data[off+24:off+32], offset)
		binary.LittleEndian.PutUint64(data[off+32:off+40], size)
		binary.LittleEndian.PutUint64(data[off+48:off+56], 1)
	}
	writeSection(sectionTable, 1, 0x6, codeOffset, 4)
	writeSection(sectionTable+64, 1, 0x2, rodataOffset, uint64(len(rodata)))
	return data
}

func TestLocalSkinCompatibilityRejectsLooseELFRodataMarker(t *testing.T) {
	for name, content := range map[string]string{
		"space-separated": "CounterStrikeSharp 1.0.381",
		"nul-separated":   "CounterStrikeSharp\x001.0.381\x00",
		"build-tokens":    "v1.0.381 @ 832d389\x00Nov 24 2026 09:32:02\x00CSSHARP\x00Roflmuffin\x00CounterStrikeSharp\x00",
	} {
		t.Run(name, func(t *testing.T) {
			csgo, stateDir, descriptor := localSkinCompatibilityFixture(t, PlatformLinux)
			runtimePath := filepath.Join(csgo, filepath.FromSlash(descriptor.RuntimeDependency.Path))
			if err := os.WriteFile(runtimePath, makeLooseELFRodataRuntime(t, content), 0o644); err != nil {
				t.Fatal(err)
			}
			result := InspectLocalSkinCompatibility(csgo, stateDir)
			if result.Compatible || result.Dependencies.RuntimeInstalled || !hasLocalSkinReason(result, LocalSkinCompatibilityReasonRuntimeIncompatible) {
				t.Fatalf("loose ELF marker accepted: %+v", result)
			}
		})
	}
}

func TestVerifyLocalSkinRuntimeRejectsSyntheticLinuxRuntimeWithFullMetadata(t *testing.T) {
	data := testfixture.LinuxRuntime(LocalSkinRequiredRuntimeName, LocalSkinRequiredRuntimeVersion)
	runtimePath := "addons/counterstrikesharp/bin/linuxsteamrt64/counterstrikesharp.so"
	if verifyLocalSkinRuntime(data, runtimePath, LocalSkinRequiredRuntimeVersion) {
		t.Fatal("synthetic Linux runtime with public metadata block was accepted")
	}
}

func TestLocalSkinCompatibilityRejectsWrongRuntimeMetadata(t *testing.T) {
	for _, platform := range []string{PlatformWindows, PlatformLinux} {
		t.Run(platform, func(t *testing.T) {
			csgo, stateDir, descriptor := localSkinCompatibilityFixture(t, platform)
			runtimePath := filepath.Join(csgo, filepath.FromSlash(descriptor.RuntimeDependency.Path))
			var data []byte
			if platform == PlatformLinux {
				data = testfixture.LinuxRuntime(LocalSkinRequiredRuntimeName, "1.0.380")
			} else {
				data = testfixture.WindowsRuntime(LocalSkinRequiredRuntimeName, "1.0.380")
			}
			if err := os.WriteFile(runtimePath, data, 0o644); err != nil {
				t.Fatal(err)
			}
			result := InspectLocalSkinCompatibility(csgo, stateDir)
			if result.Compatible || result.Dependencies.RuntimeInstalled || !hasLocalSkinReason(result, LocalSkinCompatibilityReasonRuntimeIncompatible) {
				t.Fatalf("wrong runtime metadata accepted: %+v", result)
			}
		})
	}
}

func TestLocalSkinCompatibilityRejectsLinuxRuntimeWithUnverifiedReleaseMetadata(t *testing.T) {
	for name, replace := range map[string][2]string{
		"wrong-commit": {"832d389", "deadbee"},
		"wrong-date":   {"Nov 24 2026 09:32:02", "Nov 25 2026 09:32:02"},
	} {
		t.Run(name, func(t *testing.T) {
			csgo, stateDir, descriptor := localSkinCompatibilityFixture(t, PlatformLinux)
			runtimePath := filepath.Join(csgo, filepath.FromSlash(descriptor.RuntimeDependency.Path))
			data := testfixture.LinuxRuntime(LocalSkinRequiredRuntimeName, LocalSkinRequiredRuntimeVersion)
			if !strings.Contains(string(data), replace[0]) {
				t.Fatalf("fixture missing %q", replace[0])
			}
			data = []byte(strings.Replace(string(data), replace[0], replace[1], 1))
			if err := os.WriteFile(runtimePath, data, 0o644); err != nil {
				t.Fatal(err)
			}
			result := InspectLocalSkinCompatibility(csgo, stateDir)
			if result.Compatible || result.Dependencies.RuntimeInstalled || !hasLocalSkinReason(result, LocalSkinCompatibilityReasonRuntimeIncompatible) {
				t.Fatalf("unverified Linux release metadata accepted: %+v", result)
			}
		})
	}
}

func TestInspectLocalSkinsReportsTamperedAndMissingFilesBroken(t *testing.T) {
	csgo, stateDir := localSkinInstallFixture(t)
	if _, err := InstallLocalSkinPlugin(context.Background(), LocalSkinPluginInstallRequest{CSGO: csgo, StateDir: stateDir}, nil); err != nil {
		t.Fatalf("install: %v", err)
	}
	manifest, found, err := LoadComponentManifest(stateDir, LocalSkinPluginComponentID)
	if err != nil || !found || len(manifest.OwnedFiles) == 0 || len(manifest.GeneratedFiles) == 0 {
		t.Fatalf("manifest = %+v found=%v err=%v", manifest, found, err)
	}
	ownedPath := filepath.Join(csgo, filepath.FromSlash(manifest.OwnedFiles[0].Path))
	if err := os.WriteFile(ownedPath, []byte("tampered"), 0o644); err != nil {
		t.Fatal(err)
	}
	inspection := InspectLocalSkins(csgo, stateDir)
	if inspection.Plugin.State != LocalSkinPluginStateBroken || inspection.Plugin.Enabled || !inspection.Plugin.Installed {
		t.Fatalf("tampered status = %+v", inspection.Plugin)
	}
	if !strings.Contains(inspection.Plugin.Detail, manifest.OwnedFiles[0].Path) || !strings.Contains(inspection.Plugin.Detail, "Repair or reinstall") {
		t.Fatalf("tampered detail = %q", inspection.Plugin.Detail)
	}
	if inspection.Compatibility.Compatible || !hasLocalSkinReason(inspection.Compatibility, LocalSkinCompatibilityReasonPluginStateInvalid) {
		t.Fatalf("tampered compatibility = %+v", inspection.Compatibility)
	}
	generatedPath := filepath.Join(csgo, filepath.FromSlash(manifest.GeneratedFiles[0].Path))
	if err := os.Remove(generatedPath); err != nil {
		t.Fatal(err)
	}
	inspection = InspectLocalSkins(csgo, stateDir)
	if inspection.Plugin.State != LocalSkinPluginStateBroken || !strings.Contains(inspection.Plugin.Detail, manifest.GeneratedFiles[0].Path) {
		t.Fatalf("missing generated status = %+v", inspection.Plugin)
	}
}

func TestLocalSkinRepairBacksUpModifiedOwnedFile(t *testing.T) {
	csgo, stateDir := localSkinInstallFixture(t)
	if _, err := InstallLocalSkinPlugin(context.Background(), LocalSkinPluginInstallRequest{CSGO: csgo, StateDir: stateDir}, nil); err != nil {
		t.Fatalf("install: %v", err)
	}
	before, found, err := LoadComponentManifest(stateDir, LocalSkinPluginComponentID)
	if err != nil || !found || len(before.OwnedFiles) == 0 {
		t.Fatalf("manifest = %+v found=%v err=%v", before, found, err)
	}
	targetRel := before.OwnedFiles[0].Path
	targetPath := filepath.Join(csgo, filepath.FromSlash(targetRel))
	if err := os.WriteFile(targetPath, []byte("user modified"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := InstallLocalSkinPlugin(context.Background(), LocalSkinPluginInstallRequest{CSGO: csgo, StateDir: stateDir}, nil); err != nil {
		t.Fatalf("repair: %v", err)
	}
	after, found, err := LoadComponentManifest(stateDir, LocalSkinPluginComponentID)
	if err != nil || !found {
		t.Fatalf("manifest after repair found=%v err=%v", found, err)
	}
	var backup *ManifestBackup
	for i := range after.Backups {
		if strings.EqualFold(after.Backups[i].Path, targetRel) {
			backup = &after.Backups[i]
			break
		}
	}
	if backup == nil {
		t.Fatalf("repair did not record backup: %+v", after.Backups)
	}
	data, err := os.ReadFile(filepath.Join(ComponentDir(stateDir, LocalSkinPluginComponentID), filepath.FromSlash(backup.Backup)))
	if err != nil || string(data) != "user modified" {
		t.Fatalf("repair backup content = %q err=%v", data, err)
	}
	data, err = os.ReadFile(targetPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) == "user modified" {
		t.Fatal("repair did not restore owned file")
	}
}
func TestInspectLocalSkinsIncludesCompatibility(t *testing.T) {
	csgo, stateDir, _ := localSkinCompatibilityFixture(t, PlatformLinux)
	inspection := InspectLocalSkins(csgo, stateDir)
	if !inspection.Compatibility.Compatible || inspection.Compatibility.Platform != PlatformLinux {
		t.Fatalf("inspection compatibility = %+v", inspection.Compatibility)
	}
}
