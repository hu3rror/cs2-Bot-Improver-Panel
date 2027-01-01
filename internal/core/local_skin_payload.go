package core

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

const (
	LocalSkinPluginVersion            = "3.8.4"
	LocalSkinPluginUpstreamRepository = "https://github.com/ianlucas/cs2-css-inventory-simulator"
	LocalSkinPluginUpstreamTag        = "3.8.4"
	// Upstream release tag 3.8.4 commit.
	LocalSkinPluginSourceCommit = "0fa7549f2bb84c9bc07d0762eb2e23c2f8425df6"
	// Upstream main commit recorded during initial resolution; not the build baseline.
	LocalSkinPluginEvaluatedCommit  = "22d6c4272e13f6ea5e64e492b5ffe37f64089b0e"
	LocalSkinPluginForkRepository   = "https://github.com/hu3rror/cs2-css-inventory-simulator"
	LocalSkinPluginForkBranch       = "panel-local"
	LocalSkinPluginForkTag          = "panel-local-v3.8.4"
	LocalSkinPluginPatchCommit      = "e0b8d56a5b0aa1d086abbc463711f63142064188"
	LocalSkinPluginArtifactCommit   = "147b1cab1c68409f208bbc9b8b0f801046262300"
	LocalSkinPluginProvenanceCommit = "ce001285537f503a77daf07dc8e835f7dcc34d2a"
	LocalSkinPluginArchiveName      = "InventorySimulator-v" + LocalSkinPluginVersion + ".zip"
	LocalSkinPluginArchiveSize      = int64(78012)
	LocalSkinPluginArchiveSHA256    = "934fc6714d6d8b3ac34a81760e825025904eeafb4ee18359bbaa5b04047e42c4"
	LocalSkinPluginLicenseName      = "MIT"
	LocalSkinPluginLicenseFile      = "License.txt"
	LocalSkinPluginLicenseSHA256    = "6a86b76d8990a9ea81a839d4426971831e34a4413ce9aa50ad052b1c21e638c8"
	LocalSkinPluginChecksumVerified = "verified"
	LocalSkinPluginChecksumMismatch = "mismatch"
)

type LocalSkinPluginPayloadStatus struct {
	Version            string `json:"version"`
	UpstreamRepository string `json:"upstream_repository"`
	UpstreamTag        string `json:"upstream_tag"`
	SourceCommit       string `json:"source_commit"`
	EvaluatedCommit    string `json:"evaluated_commit"`
	ForkRepository     string `json:"fork_repository"`
	ForkBranch         string `json:"fork_branch"`
	ForkTag            string `json:"fork_tag"`
	PatchCommit        string `json:"patch_commit"`
	ArtifactCommit     string `json:"artifact_commit"`
	ProvenanceCommit   string `json:"provenance_commit"`
	ArchiveName        string `json:"archive_name"`
	ArchiveSize        int64  `json:"archive_size"`
	SHA256             string `json:"sha256"`
	LicenseName        string `json:"license_name"`
	LicenseSHA256      string `json:"license_sha256"`
	ChecksumStatus     string `json:"checksum_status"`
}

type localSkinPluginProvenance struct {
	Version                 string `json:"version"`
	UpstreamRepository      string `json:"upstream_repository"`
	UpstreamTag             string `json:"upstream_tag"`
	UpstreamCommit          string `json:"upstream_commit"`
	EvaluatedUpstreamCommit string `json:"evaluated_upstream_commit"`
	ForkRepository          string `json:"fork_repository"`
	ForkBranch              string `json:"fork_branch"`
	ForkTag                 string `json:"fork_tag"`
	PatchCommit             string `json:"patch_commit"`
	ArtifactCommit          string `json:"artifact_commit"`
	ProvenanceCommit        string `json:"provenance_commit"`
	ArchiveName             string `json:"archive_name"`
	ArchiveSize             int64  `json:"archive_size"`
	ArchiveSHA256           string `json:"archive_sha256"`
	LicenseName             string `json:"license_name"`
	LicenseFile             string `json:"license_file"`
	LicenseSHA256           string `json:"license_sha256"`
}

//go:generate go run ../../tools/pluginsync -dir local_skin_plugin

//go:embed local_skin_plugin/InventorySimulator-v3.8.4.zip
var localSkinPluginArchive []byte

//go:embed local_skin_plugin/License.txt
var localSkinPluginLicense []byte

//go:embed local_skin_plugin/plugin-provenance.json
var localSkinPluginProvenanceJSON []byte

func InspectLocalSkinPluginPayload(archive []byte) LocalSkinPluginPayloadStatus {
	sum := sha256.Sum256(archive)
	digest := hex.EncodeToString(sum[:])
	status := LocalSkinPluginChecksumMismatch
	if int64(len(archive)) == LocalSkinPluginArchiveSize && digest == LocalSkinPluginArchiveSHA256 {
		status = LocalSkinPluginChecksumVerified
	}
	return LocalSkinPluginPayloadStatus{
		Version:            LocalSkinPluginVersion,
		UpstreamRepository: LocalSkinPluginUpstreamRepository,
		UpstreamTag:        LocalSkinPluginUpstreamTag,
		SourceCommit:       LocalSkinPluginSourceCommit,
		EvaluatedCommit:    LocalSkinPluginEvaluatedCommit,
		ForkRepository:     LocalSkinPluginForkRepository,
		ForkBranch:         LocalSkinPluginForkBranch,
		ForkTag:            LocalSkinPluginForkTag,
		PatchCommit:        LocalSkinPluginPatchCommit,
		ArtifactCommit:     LocalSkinPluginArtifactCommit,
		ProvenanceCommit:   LocalSkinPluginProvenanceCommit,
		ArchiveName:        LocalSkinPluginArchiveName,
		ArchiveSize:        int64(len(archive)),
		SHA256:             digest,
		LicenseName:        LocalSkinPluginLicenseName,
		LicenseSHA256:      LocalSkinPluginLicenseSHA256,
		ChecksumStatus:     status,
	}
}

func BundledLocalSkinPluginPayload() LocalSkinPluginPayloadStatus {
	return InspectLocalSkinPluginPayload(localSkinPluginArchive)
}

func bundledLocalSkinPluginArchive() []byte {
	return append([]byte(nil), localSkinPluginArchive...)
}

func bundledLocalSkinPluginLicense() []byte {
	return append([]byte(nil), localSkinPluginLicense...)
}

func ValidateLocalSkinPluginPayload(provenanceJSON, archive, license []byte) error {
	if len(provenanceJSON) == 0 {
		return errors.New("local skin plugin provenance is missing")
	}
	var provenance localSkinPluginProvenance
	decoder := json.NewDecoder(bytes.NewReader(provenanceJSON))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&provenance); err != nil {
		return fmt.Errorf("local skin plugin provenance: %w", err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			return errors.New("local skin plugin provenance has trailing data")
		}
		return fmt.Errorf("local skin plugin provenance: %w", err)
	}
	fields := []struct {
		name string
		got  string
		want string
	}{
		{"version", provenance.Version, LocalSkinPluginVersion},
		{"upstream_repository", provenance.UpstreamRepository, LocalSkinPluginUpstreamRepository},
		{"upstream_tag", provenance.UpstreamTag, LocalSkinPluginUpstreamTag},
		{"upstream_commit", provenance.UpstreamCommit, LocalSkinPluginSourceCommit},
		{"evaluated_upstream_commit", provenance.EvaluatedUpstreamCommit, LocalSkinPluginEvaluatedCommit},
		{"fork_repository", provenance.ForkRepository, LocalSkinPluginForkRepository},
		{"fork_branch", provenance.ForkBranch, LocalSkinPluginForkBranch},
		{"fork_tag", provenance.ForkTag, LocalSkinPluginForkTag},
		{"patch_commit", provenance.PatchCommit, LocalSkinPluginPatchCommit},
		{"artifact_commit", provenance.ArtifactCommit, LocalSkinPluginArtifactCommit},
		{"provenance_commit", provenance.ProvenanceCommit, LocalSkinPluginProvenanceCommit},
		{"archive_name", provenance.ArchiveName, LocalSkinPluginArchiveName},
		{"archive_sha256", provenance.ArchiveSHA256, LocalSkinPluginArchiveSHA256},
		{"license_name", provenance.LicenseName, LocalSkinPluginLicenseName},
		{"license_file", provenance.LicenseFile, LocalSkinPluginLicenseFile},
		{"license_sha256", provenance.LicenseSHA256, LocalSkinPluginLicenseSHA256},
	}
	for _, field := range fields {
		if field.got != field.want {
			return fmt.Errorf("local skin plugin provenance %s = %q, want %q", field.name, field.got, field.want)
		}
	}
	if provenance.ArchiveSize != LocalSkinPluginArchiveSize {
		return fmt.Errorf("local skin plugin provenance archive_size = %d, want %d", provenance.ArchiveSize, LocalSkinPluginArchiveSize)
	}
	if int64(len(archive)) != LocalSkinPluginArchiveSize {
		return fmt.Errorf("local skin plugin archive size = %d, want %d", len(archive), LocalSkinPluginArchiveSize)
	}
	archiveSum := sha256.Sum256(archive)
	if got := hex.EncodeToString(archiveSum[:]); got != LocalSkinPluginArchiveSHA256 {
		return fmt.Errorf("local skin plugin archive sha256 = %s, want %s", got, LocalSkinPluginArchiveSHA256)
	}
	if len(license) == 0 {
		return errors.New("local skin plugin license is missing")
	}
	licenseSum := sha256.Sum256(license)
	if got := hex.EncodeToString(licenseSum[:]); got != LocalSkinPluginLicenseSHA256 {
		return fmt.Errorf("local skin plugin license sha256 = %s, want %s", got, LocalSkinPluginLicenseSHA256)
	}
	return validateLocalSkinPluginArchiveLayout(archive)
}

func validateLocalSkinPluginArchiveLayout(archive []byte) error {
	zr, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return fmt.Errorf("local skin plugin archive: %w", err)
	}
	expectedDirs := map[string]bool{
		"addons/":                                                    true,
		"addons/counterstrikesharp/":                                 true,
		"addons/counterstrikesharp/gamedata/":                        true,
		"addons/counterstrikesharp/plugins/":                         true,
		"addons/counterstrikesharp/plugins/InventorySimulator/":      true,
		"addons/counterstrikesharp/plugins/InventorySimulator/lang/": true,
	}
	expectedFiles := map[string]bool{
		"addons/counterstrikesharp/gamedata/inventory-simulator.json":                       true,
		"addons/counterstrikesharp/plugins/InventorySimulator/InventorySimulator.deps.json": true,
		"addons/counterstrikesharp/plugins/InventorySimulator/InventorySimulator.dll":       true,
		"addons/counterstrikesharp/plugins/InventorySimulator/InventorySimulator.pdb":       true,
		"addons/counterstrikesharp/plugins/InventorySimulator/lang/en.json":                 true,
		"addons/counterstrikesharp/plugins/InventorySimulator/lang/pt-BR.json":              true,
		"addons/counterstrikesharp/plugins/InventorySimulator/lang/zh-Hans.json":            true,
	}
	seen := make(map[string]bool, len(expectedDirs)+len(expectedFiles))
	for _, file := range zr.File {
		if seen[file.Name] {
			return fmt.Errorf("local skin plugin archive has duplicate entry %q", file.Name)
		}
		seen[file.Name] = true
		if strings.HasSuffix(file.Name, "/") {
			if !expectedDirs[file.Name] {
				return fmt.Errorf("local skin plugin archive has unexpected directory %q", file.Name)
			}
			continue
		}
		if !expectedFiles[file.Name] {
			return fmt.Errorf("local skin plugin archive has unexpected file %q", file.Name)
		}
	}
	for name := range expectedDirs {
		if !seen[name] {
			return fmt.Errorf("local skin plugin archive is missing directory %q", name)
		}
	}
	for name := range expectedFiles {
		if !seen[name] {
			return fmt.Errorf("local skin plugin archive is missing file %q", name)
		}
	}
	return nil
}
