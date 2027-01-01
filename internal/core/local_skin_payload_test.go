package core

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
)

func TestBundledLocalSkinPluginPayloadVerifiesAndInspects(t *testing.T) {
	status := BundledLocalSkinPluginPayload()
	if status.Version != "3.8.4" ||
		status.UpstreamRepository != "https://github.com/ianlucas/cs2-css-inventory-simulator" ||
		status.UpstreamTag != "3.8.4" ||
		status.SourceCommit != "0fa7549f2bb84c9bc07d0762eb2e23c2f8425df6" ||
		status.EvaluatedCommit != "22d6c4272e13f6ea5e64e492b5ffe37f64089b0e" ||
		status.ForkRepository != "https://github.com/hu3rror/cs2-css-inventory-simulator" ||
		status.ForkBranch != "panel-local" ||
		status.ForkTag != "panel-local-v3.8.4" ||
		status.PatchCommit != "e0b8d56a5b0aa1d086abbc463711f63142064188" ||
		status.ArtifactCommit != "147b1cab1c68409f208bbc9b8b0f801046262300" ||
		status.ProvenanceCommit != "ce001285537f503a77daf07dc8e835f7dcc34d2a" ||
		status.ArchiveName != "InventorySimulator-v3.8.4.zip" ||
		status.ArchiveSize != 78012 ||
		status.SHA256 != "934fc6714d6d8b3ac34a81760e825025904eeafb4ee18359bbaa5b04047e42c4" ||
		status.LicenseName != "MIT" ||
		status.LicenseSHA256 != "6a86b76d8990a9ea81a839d4426971831e34a4413ce9aa50ad052b1c21e638c8" ||
		status.ChecksumStatus != LocalSkinPluginChecksumVerified {
		t.Fatalf("bundled payload status = %+v", status)
	}
	archive := bundledLocalSkinPluginArchive()
	if int64(len(archive)) != LocalSkinPluginArchiveSize {
		t.Fatalf("archive size = %d, want %d", len(archive), LocalSkinPluginArchiveSize)
	}
	sum := sha256.Sum256(archive)
	if got := hex.EncodeToString(sum[:]); got != LocalSkinPluginArchiveSHA256 {
		t.Fatalf("archive sha256 = %q", got)
	}
	if got := InspectLocalSkinPluginPayload(archive); got != status {
		t.Fatalf("inspection = %+v, want %+v", got, status)
	}
	mutated := append([]byte(nil), archive...)
	mutated[len(mutated)-1] ^= 0xff
	bad := InspectLocalSkinPluginPayload(mutated)
	if bad.ChecksumStatus != LocalSkinPluginChecksumMismatch || bad.SHA256 == status.SHA256 || bad.ArchiveSize != status.ArchiveSize {
		t.Fatalf("mutated payload status = %+v", bad)
	}
	archivePath := filepath.Join(t.TempDir(), LocalSkinPluginArchiveName)
	if err := os.WriteFile(archivePath, archive, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, platform := range []string{PlatformWindows, PlatformLinux} {
		inspection, err := InspectArchiveForPlatform(archivePath, platform)
		if err != nil {
			t.Fatalf("%s: InspectArchiveForPlatform: %v", platform, err)
		}
		if len(inspection.Files) != 7 || len(inspection.Markers) != 1 || len(inspection.Probes) != 19 {
			t.Fatalf("%s: files=%d markers=%d probes=%d", platform, len(inspection.Files), len(inspection.Markers), len(inspection.Probes))
		}
		for _, p := range inspection.Probes {
			if !strings.HasPrefix(p.Name, "addons/counterstrikesharp/gamedata/inventory-simulator.json:") {
				t.Fatalf("%s: unexpected probe %q", platform, p.Name)
			}
		}
	}
}

func TestBundledLocalSkinPluginCarriesStartupSafetyPatch(t *testing.T) {
	archive := bundledLocalSkinPluginArchive()
	zr, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		t.Fatal(err)
	}
	const dllPath = "addons/counterstrikesharp/plugins/InventorySimulator/InventorySimulator.dll"
	for _, f := range zr.File {
		if f.Name != dllPath {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(data, []byte("defer-getplayers-until-hotreload")) {
			t.Fatal("bundled plugin DLL lacks the startup-safety patch; initial Load must not enumerate players before CS2 globals are initialized")
		}
		return
	}
	t.Fatalf("plugin archive missing %s", dllPath)
}

func TestBundledLocalSkinPluginProvenanceAndLayout(t *testing.T) {
	provenance := append([]byte(nil), localSkinPluginProvenanceJSON...)
	archive := bundledLocalSkinPluginArchive()
	license := bundledLocalSkinPluginLicense()
	if err := ValidateLocalSkinPluginPayload(provenance, archive, license); err != nil {
		t.Fatalf("ValidateLocalSkinPluginPayload: %v", err)
	}
	licenseSum := sha256.Sum256(license)
	if got := hex.EncodeToString(licenseSum[:]); got != LocalSkinPluginLicenseSHA256 {
		t.Fatalf("license sha256 = %q", got)
	}
	zr, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		t.Fatal(err)
	}
	got := make([]string, 0, len(zr.File))
	for _, f := range zr.File {
		got = append(got, f.Name)
	}
	sort.Strings(got)
	want := []string{
		"addons/",
		"addons/counterstrikesharp/",
		"addons/counterstrikesharp/gamedata/",
		"addons/counterstrikesharp/gamedata/inventory-simulator.json",
		"addons/counterstrikesharp/plugins/",
		"addons/counterstrikesharp/plugins/InventorySimulator/",
		"addons/counterstrikesharp/plugins/InventorySimulator/InventorySimulator.deps.json",
		"addons/counterstrikesharp/plugins/InventorySimulator/InventorySimulator.dll",
		"addons/counterstrikesharp/plugins/InventorySimulator/InventorySimulator.pdb",
		"addons/counterstrikesharp/plugins/InventorySimulator/lang/",
		"addons/counterstrikesharp/plugins/InventorySimulator/lang/en.json",
		"addons/counterstrikesharp/plugins/InventorySimulator/lang/pt-BR.json",
		"addons/counterstrikesharp/plugins/InventorySimulator/lang/zh-Hans.json",
	}
	sort.Strings(want)
	if !slices.Equal(got, want) {
		t.Fatalf("archive entries = %v, want %v", got, want)
	}
}

func TestValidateLocalSkinPluginPayloadRejectsInvalidInput(t *testing.T) {
	validProvenance := append([]byte(nil), localSkinPluginProvenanceJSON...)
	validArchive := bundledLocalSkinPluginArchive()
	validLicense := bundledLocalSkinPluginLicense()
	replaceProvenance := func(old, replacement string) []byte {
		mutated := bytes.Replace(validProvenance, []byte(old), []byte(replacement), 1)
		if bytes.Equal(mutated, validProvenance) {
			t.Fatalf("provenance does not contain %q", old)
		}
		return mutated
	}
	mutatedArchive := append([]byte(nil), validArchive...)
	mutatedArchive[len(mutatedArchive)-1] ^= 0xff
	mutatedLicense := append([]byte(nil), validLicense...)
	mutatedLicense[0] ^= 0xff
	tests := []struct {
		name       string
		provenance []byte
		archive    []byte
		license    []byte
		wantErr    string
	}{
		{"missing provenance", nil, validArchive, validLicense, "provenance"},
		{"archive replaced", validProvenance, mutatedArchive, validLicense, "archive sha256"},
		{"archive size mismatch", validProvenance, validArchive[:len(validArchive)-1], validLicense, "archive size"},
		{"version mismatch", replaceProvenance(`"version": "3.8.4"`, `"version": "3.8.3"`), validArchive, validLicense, "version"},
		{"archive hash metadata mismatch", replaceProvenance(LocalSkinPluginArchiveSHA256, strings.Repeat("0", 64)), validArchive, validLicense, "archive_sha256"},
		{"archive size metadata mismatch", replaceProvenance(`"archive_size": 78012`, `"archive_size": 78013`), validArchive, validLicense, "archive_size"},
		{"upstream commit mismatch", replaceProvenance(LocalSkinPluginSourceCommit, strings.Repeat("1", 40)), validArchive, validLicense, "upstream_commit"},
		{"fork repository mismatch", replaceProvenance(LocalSkinPluginForkRepository, "https://example.com/fork"), validArchive, validLicense, "fork_repository"},
		{"fork branch mismatch", replaceProvenance(`"fork_branch": "panel-local"`, `"fork_branch": "main"`), validArchive, validLicense, "fork_branch"},
		{"fork tag mismatch", replaceProvenance(`"fork_tag": "panel-local-v3.8.4"`, `"fork_tag": "v3.8.4"`), validArchive, validLicense, "fork_tag"},
		{"patch commit mismatch", replaceProvenance(LocalSkinPluginPatchCommit, strings.Repeat("2", 40)), validArchive, validLicense, "patch_commit"},
		{"artifact commit mismatch", replaceProvenance(LocalSkinPluginArtifactCommit, strings.Repeat("3", 40)), validArchive, validLicense, "artifact_commit"},
		{"provenance commit mismatch", replaceProvenance(LocalSkinPluginProvenanceCommit, strings.Repeat("4", 40)), validArchive, validLicense, "provenance_commit"},
		{"license missing", validProvenance, validArchive, nil, "license"},
		{"license hash mismatch", validProvenance, validArchive, mutatedLicense, "license sha256"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateLocalSkinPluginPayload(tc.provenance, tc.archive, tc.license)
			if err == nil {
				t.Fatal("ValidateLocalSkinPluginPayload accepted invalid payload")
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("ValidateLocalSkinPluginPayload error = %q, want substring %q", err, tc.wantErr)
			}
		})
	}
}

func TestValidateLocalSkinPluginArchiveLayoutRejectsChangedLayout(t *testing.T) {
	base := map[string]string{
		"addons/":                             "",
		"addons/counterstrikesharp/":          "",
		"addons/counterstrikesharp/gamedata/": "",
		"addons/counterstrikesharp/gamedata/inventory-simulator.json":                       "{}",
		"addons/counterstrikesharp/plugins/":                                                "",
		"addons/counterstrikesharp/plugins/InventorySimulator/":                             "",
		"addons/counterstrikesharp/plugins/InventorySimulator/InventorySimulator.deps.json": "{}",
		"addons/counterstrikesharp/plugins/InventorySimulator/InventorySimulator.dll":       "dll",
		"addons/counterstrikesharp/plugins/InventorySimulator/InventorySimulator.pdb":       "pdb",
		"addons/counterstrikesharp/plugins/InventorySimulator/lang/":                        "",
		"addons/counterstrikesharp/plugins/InventorySimulator/lang/en.json":                 "{}",
		"addons/counterstrikesharp/plugins/InventorySimulator/lang/pt-BR.json":              "{}",
		"addons/counterstrikesharp/plugins/InventorySimulator/lang/zh-Hans.json":            "{}",
	}
	build := func(t *testing.T, mutate func(map[string]string)) []byte {
		t.Helper()
		entries := make(map[string]string, len(base))
		for name, content := range base {
			entries[name] = content
		}
		if mutate != nil {
			mutate(entries)
		}
		names := make([]string, 0, len(entries))
		for name := range entries {
			names = append(names, name)
		}
		sort.Strings(names)
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		for _, name := range names {
			if strings.HasSuffix(name, "/") {
				if _, err := zw.Create(name); err != nil {
					t.Fatal(err)
				}
				continue
			}
			w, err := zw.Create(name)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := io.WriteString(w, entries[name]); err != nil {
				t.Fatal(err)
			}
		}
		if err := zw.Close(); err != nil {
			t.Fatal(err)
		}
		return buf.Bytes()
	}
	if err := validateLocalSkinPluginArchiveLayout(build(t, nil)); err != nil {
		t.Fatalf("valid layout rejected: %v", err)
	}
	for _, tc := range []struct {
		name   string
		mutate func(map[string]string)
	}{
		{"missing plugin dll", func(entries map[string]string) {
			delete(entries, "addons/counterstrikesharp/plugins/InventorySimulator/InventorySimulator.dll")
		}},
		{"unexpected file", func(entries map[string]string) {
			entries["addons/counterstrikesharp/plugins/Other/Other.dll"] = "dll"
		}},
		{"wrong gamedata path", func(entries map[string]string) {
			delete(entries, "addons/counterstrikesharp/gamedata/inventory-simulator.json")
			entries["addons/counterstrikesharp/gamedata/other.json"] = "{}"
		}},
		{"missing directory entry", func(entries map[string]string) {
			delete(entries, "addons/counterstrikesharp/plugins/InventorySimulator/lang/")
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := validateLocalSkinPluginArchiveLayout(build(t, tc.mutate)); err == nil {
				t.Fatal("layout validation accepted invalid archive")
			}
		})
	}
}

func TestThirdPartyNoticesIncludeLocalSkinPluginLicense(t *testing.T) {
	license := string(bundledLocalSkinPluginLicense())
	if !strings.Contains(license, "MIT License") ||
		!strings.Contains(license, "Copyright (c) 2024 - present") ||
		!strings.Contains(license, "Permission is hereby granted") {
		t.Fatalf("bundled license is incomplete: %q", license)
	}
	noticeBytes, err := os.ReadFile(filepath.Join("..", "..", "THIRD_PARTY_NOTICES.md"))
	if err != nil {
		t.Fatal(err)
	}
	notice := string(noticeBytes)
	for _, want := range []string{
		"Valve Corporation",
		"Inventory Simulator",
		LocalSkinPluginVersion,
		LocalSkinPluginUpstreamRepository,
		LocalSkinPluginUpstreamTag,
		LocalSkinPluginSourceCommit,
		LocalSkinPluginEvaluatedCommit,
		LocalSkinPluginForkRepository,
		LocalSkinPluginForkBranch,
		LocalSkinPluginForkTag,
		LocalSkinPluginPatchCommit,
		LocalSkinPluginArtifactCommit,
		LocalSkinPluginProvenanceCommit,
		LocalSkinPluginArchiveName,
		"78012 bytes",
		LocalSkinPluginArchiveSHA256,
		LocalSkinPluginLicenseSHA256,
		strings.TrimSpace(license),
	} {
		if !strings.Contains(notice, want) {
			t.Fatalf("THIRD_PARTY_NOTICES.md missing %q", want)
		}
	}
}

func TestLocalSkinsServiceReportsBundledPayloadStatus(t *testing.T) {
	got := NewComponentLifecycleService().InspectLocalSkins("", t.TempDir())
	if got.Payload.Version != LocalSkinPluginVersion || got.Payload.ChecksumStatus != LocalSkinPluginChecksumVerified {
		t.Fatalf("payload status = %+v", got.Payload)
	}
}
