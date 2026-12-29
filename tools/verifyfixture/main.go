package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/testfixture"
)

const (
	steamID64       = "76561198000000001"
	fixtureMarker   = "addons/counterstrikesharp/plugins/VerifyFixture/VerifyFixture.dll"
	fixtureRuntime  = "addons/counterstrikesharp/bin/win64/counterstrikesharp.dll"
	fixtureProbeTag = "DE AD BE EF"
)

func main() {
	instance := flag.String("instance", "", "isolated panel instance directory")
	csgo := flag.String("csgo", "", "isolated CS2 csgo directory")
	profile := flag.String("profile", "baseline", "fixture profile: baseline, components, or legacy")
	flag.Parse()
	if *instance == "" || *csgo == "" {
		fmt.Fprintln(os.Stderr, "verifyfixture: -instance and -csgo are required")
		os.Exit(2)
	}
	switch *profile {
	case "baseline", "components", "legacy":
	default:
		fmt.Fprintf(os.Stderr, "verifyfixture: unknown profile %q\n", *profile)
		os.Exit(2)
	}
	if err := seed(*instance, *csgo, *profile); err != nil {
		fmt.Fprintf(os.Stderr, "verifyfixture: %v\n", err)
		os.Exit(1)
	}
}

func seed(instance, csgo, profile string) error {
	if profile == "baseline" {
		return nil
	}
	steamRoot := filepath.Clean(filepath.Join(csgo, "..", "..", "..", "..", ".."))
	if err := writeMetadata(steamRoot, csgo); err != nil {
		return err
	}
	if err := writeLoginUsers(steamRoot); err != nil {
		return err
	}
	descriptor, ok, err := core.LocalSkinCompatibilityDescriptorForPlatform(core.PlatformWindows)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("missing %s compatibility descriptor", core.PlatformWindows)
	}
	probes := append([]core.Probe{}, descriptor.Probes...)
	if profile == "legacy" {
		probes = append(probes, fixtureProbe())
	}
	if err := writeModules(csgo, probes); err != nil {
		return err
	}
	runtimePath := filepath.Join(csgo, filepath.FromSlash(descriptor.RuntimeDependency.Path))
	if err := writeFile(runtimePath, testfixture.WindowsRuntime(core.LocalSkinRequiredRuntimeName, core.LocalSkinRequiredRuntimeVersion)); err != nil {
		return err
	}
	stateDir := filepath.Join(instance, "config", "CS2 Bot Improver Panel")
	if profile == "components" {
		return seedComponents(csgo, stateDir)
	}
	if profile == "legacy" {
		return seedLegacy(instance, csgo)
	}
	return nil
}

func writeMetadata(steamRoot, csgo string) error {
	if err := writeFile(filepath.Join(steamRoot, "steamapps", "appmanifest_730.acf"), []byte("\"AppState\"\n{\n\t\"appid\"\t\t\"730\"\n\t\"buildid\"\t\t\"27459479\"\n}\n")); err != nil {
		return err
	}
	steamInf := "\xef\xbb\xbfClientVersion=2000955\r\nServerVersion=2000955\r\nPatchVersion=1.42.0.2\r\nSourceRevision=11349698\r\nVersionDate=Dec 16 2026\r\n"
	return writeFile(filepath.Join(csgo, "steam.inf"), []byte(steamInf))
}

func writeLoginUsers(steamRoot string) error {
	body := fmt.Sprintf("\"users\"\n{\n\t\"%s\"\n\t{\n\t\t\"MostRecent\"\t\t\"1\"\n\t}\n}\n", steamID64)
	path := filepath.Join(steamRoot, "config", "loginusers.vdf")
	if _, err := os.Stat(path); err == nil {
		return nil
	}
	return writeFile(path, []byte(body))
}

func writeModules(csgo string, probes []core.Probe) error {
	serverCode, err := probeCode(probes, "server.dll")
	if err != nil {
		return err
	}
	engineCode, err := probeCode(probes, "engine2.dll")
	if err != nil {
		return err
	}
	if err := writeFile(modulePath(csgo, "server.dll"), makePE64(serverCode)); err != nil {
		return err
	}
	return writeFile(modulePath(csgo, "engine2.dll"), makePE64(engineCode))
}

func modulePath(csgo, module string) string {
	if module == "engine2.dll" {
		return filepath.Join(csgo, "..", "bin", "win64", module)
	}
	return filepath.Join(csgo, "bin", "win64", module)
}

func probeCode(probes []core.Probe, module string) ([]byte, error) {
	var out []byte
	for _, probe := range probes {
		if probe.Module != module {
			continue
		}
		pattern, err := core.ParseSignaturePattern(probe.Pattern)
		if err != nil {
			return nil, fmt.Errorf("parse probe %q: %w", probe.Name, err)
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
	return out, nil
}

func makePE64(code []byte) []byte {
	const (
		peOff      = 0x80
		rawOffset  = 0x200
		optSize    = 0xF0
		sectionOff = peOff + 4 + 20 + optSize
	)
	data := make([]byte, rawOffset+len(code))
	copy(data[rawOffset:], code)
	data[0], data[1] = 'M', 'Z'
	binary.LittleEndian.PutUint32(data[0x3c:0x40], peOff)
	copy(data[peOff:peOff+4], []byte{'P', 'E', 0, 0})
	coff := peOff + 4
	binary.LittleEndian.PutUint16(data[coff:coff+2], 0x8664)
	binary.LittleEndian.PutUint16(data[coff+2:coff+4], 1)
	binary.LittleEndian.PutUint16(data[coff+16:coff+18], optSize)
	opt := coff + 20
	binary.LittleEndian.PutUint16(data[opt:opt+2], 0x20b)
	sec := sectionOff
	binary.LittleEndian.PutUint32(data[sec+8:sec+12], uint32(len(code)))
	binary.LittleEndian.PutUint32(data[sec+16:sec+20], uint32(len(code)))
	binary.LittleEndian.PutUint32(data[sec+20:sec+24], rawOffset)
	binary.LittleEndian.PutUint32(data[sec+36:sec+40], 0x20000000)
	return data
}

func seedComponents(csgo, stateDir string) error {
	marker := []byte("fixture-upstream-marker")
	if err := writeFile(filepath.Join(csgo, filepath.FromSlash(fixtureMarker)), marker); err != nil {
		return err
	}
	runtimePath := filepath.Join(csgo, filepath.FromSlash(fixtureRuntime))
	runtimeData, err := os.ReadFile(runtimePath)
	if err != nil {
		return err
	}
	manifest := core.ComponentManifest{
		SchemaVersion: core.ComponentManifestVersion,
		Component:     core.UpstreamPatchComponentID,
		Platform:      core.PlatformWindows,
		Version:       "v1.4.10-fixture",
		Tag:           "v1.4.10-fixture",
		PayloadSHA256: sha256Hex([]byte("fixture-upstream-payload")),
		OwnedFiles: []core.ManifestFile{
			manifestFile(fixtureMarker, marker),
			manifestFile(fixtureRuntime, runtimeData),
		},
		GeneratedFiles:     []core.ManifestFile{},
		CreatedDirectories: []string{},
		Backups:            []core.ManifestBackup{},
		Dependencies:       []string{},
		Enabled:            true,
	}
	return core.SaveComponentManifest(stateDir, manifest)
}

func seedLegacy(instance, csgo string) error {
	marker := []byte("fixture-legacy-marker")
	if err := writeFile(filepath.Join(csgo, filepath.FromSlash(fixtureMarker)), marker); err != nil {
		return err
	}
	markerFile := manifestFile(fixtureMarker, marker)
	probe := fixtureProbe()
	probes := []core.Probe{probe}
	entry := core.CatalogEntry{
		Tag:      "v1.4.11-fixture",
		Platform: core.PlatformWindows,
		Asset: core.CatalogAsset{
			Name:   "verify-fixture-patch.zip",
			URL:    "https://example.invalid/verify-fixture-patch.zip",
			Size:   1,
			SHA256: sha256Hex([]byte("fixture-asset")),
		},
		Files: []core.CatalogFile{{
			Path:   markerFile.Path,
			Size:   markerFile.Size,
			SHA256: markerFile.SHA256,
		}},
		Markers: []core.CatalogFile{{
			Path:   markerFile.Path,
			Size:   markerFile.Size,
			SHA256: markerFile.SHA256,
		}},
		Probes: probes,
		Verification: core.Verification{
			BuildID:        "27459479",
			PatchVersion:   "1.42.0.2",
			SourceRevision: "11349698",
			ProbeSetSHA256: core.ProbeSetHash(probes),
		},
	}
	data, err := core.MarshalCatalog(core.Catalog{Version: core.CatalogVersion, Entries: []core.CatalogEntry{entry}})
	if err != nil {
		return err
	}
	return writeFile(filepath.Join(instance, "fixture", "catalog.json"), data)
}

func fixtureProbe() core.Probe {
	return core.Probe{Name: "verify-fixture-probe", Module: "server.dll", Pattern: fixtureProbeTag}
}

func manifestFile(path string, data []byte) core.ManifestFile {
	return core.ManifestFile{Path: path, Size: int64(len(data)), SHA256: sha256Hex(data)}
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func writeFile(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".verifyfixture-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	if err := tmp.Chmod(0o644); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpPath, path)
}
