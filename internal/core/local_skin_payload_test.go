package core

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBundledLocalSkinPluginPayloadVerifiesAndInspects(t *testing.T) {
	status := BundledLocalSkinPluginPayload()
	if status.Version != "3.8.4" ||
		status.SourceCommit != "0fa7549f2bb84c9bc07d0762eb2e23c2f8425df6" ||
		status.EvaluatedCommit != "22d6c4272e13f6ea5e64e492b5ffe37f64089b0e" ||
		status.ArchiveName != "InventorySimulator-v3.8.4.zip" ||
		status.ArchiveSize != 84979 ||
		status.SHA256 != "3529cf1d032d710e051a5cd21afbaed436d3eb6aee47dd1d0dbaa5dca30c10ca" ||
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
		LocalSkinPluginSourceCommit,
		LocalSkinPluginEvaluatedCommit,
		"releases/download/3.8.4/InventorySimulator-v3.8.4.zip",
		LocalSkinPluginArchiveSHA256,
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
