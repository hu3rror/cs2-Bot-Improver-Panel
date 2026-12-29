package core

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
)

const (
	LocalSkinPluginVersion          = "3.8.4"
	LocalSkinPluginSourceCommit     = "0fa7549f2bb84c9bc07d0762eb2e23c2f8425df6"
	LocalSkinPluginEvaluatedCommit  = "22d6c4272e13f6ea5e64e492b5ffe37f64089b0e"
	LocalSkinPluginArchiveName      = "InventorySimulator-v" + LocalSkinPluginVersion + ".zip"
	LocalSkinPluginArchiveSize      = int64(78688)
	LocalSkinPluginArchiveSHA256    = "2c10a8ea1026c2e054aa7928a958a01b1695261381266ceb18c5459662268783"
	LocalSkinPluginChecksumVerified = "verified"
	LocalSkinPluginChecksumMismatch = "mismatch"
)

type LocalSkinPluginPayloadStatus struct {
	Version         string `json:"version"`
	SourceCommit    string `json:"source_commit"`
	EvaluatedCommit string `json:"evaluated_commit"`
	ArchiveName     string `json:"archive_name"`
	ArchiveSize     int64  `json:"archive_size"`
	SHA256          string `json:"sha256"`
	ChecksumStatus  string `json:"checksum_status"`
}

//go:embed local_skin_plugin/InventorySimulator-v3.8.4.zip
var localSkinPluginArchive []byte

//go:embed local_skin_plugin/License.txt
var localSkinPluginLicense []byte

func InspectLocalSkinPluginPayload(archive []byte) LocalSkinPluginPayloadStatus {
	sum := sha256.Sum256(archive)
	digest := hex.EncodeToString(sum[:])
	status := LocalSkinPluginChecksumMismatch
	if int64(len(archive)) == LocalSkinPluginArchiveSize && digest == LocalSkinPluginArchiveSHA256 {
		status = LocalSkinPluginChecksumVerified
	}
	return LocalSkinPluginPayloadStatus{
		Version:         LocalSkinPluginVersion,
		SourceCommit:    LocalSkinPluginSourceCommit,
		EvaluatedCommit: LocalSkinPluginEvaluatedCommit,
		ArchiveName:     LocalSkinPluginArchiveName,
		ArchiveSize:     int64(len(archive)),
		SHA256:          digest,
		ChecksumStatus:  status,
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
