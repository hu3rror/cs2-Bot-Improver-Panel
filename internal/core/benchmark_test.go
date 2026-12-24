package core

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

const (
	benchmarkServerCodeSize = 97 << 20
	benchmarkEngineCodeSize = 25 << 20
	benchmarkProbeCount     = 71
	benchmarkAnchorCount    = 66
	benchmarkServerAnchors  = 50
)

func benchmarkProbeSignature(index int) string {
	return fmt.Sprintf("48 89 %02X %02X 90 90 90 90 ?", byte(index>>8), byte(index))
}

func benchmarkModules(platform string) (string, string) {
	if platform == PlatformLinux {
		return "libserver.so", "libengine2.so"
	}
	return "server.dll", "engine2.dll"
}

func benchmarkProbes(platform string) ([]Probe, [][]byte) {
	serverModule, engineModule := benchmarkModules(platform)
	probes := make([]Probe, 0, benchmarkProbeCount)
	placements := make([][]byte, benchmarkAnchorCount)
	for i := 0; i < benchmarkAnchorCount; i++ {
		pattern := benchmarkProbeSignature(i)
		module := serverModule
		if i >= benchmarkServerAnchors {
			module = engineModule
		}
		probes = append(probes, Probe{
			Name:             fmt.Sprintf("benchmark probe %d", i),
			Module:           module,
			Pattern:          pattern,
			ExpectedOriginal: fmt.Sprintf("48 89 %02X %02X 90 90 90 90", byte(i>>8), byte(i)),
			Patch:            "90 90 90 90 90 90 90 90",
		})
		placements[i] = []byte{0x48, 0x89, byte(i >> 8), byte(i), 0x90, 0x90, 0x90, 0x90, 0x08}
	}
	for i := 0; i < benchmarkProbeCount-benchmarkAnchorCount; i++ {
		probes = append(probes, Probe{
			Name:             fmt.Sprintf("benchmark duplicate %d", i),
			Module:           probes[i].Module,
			Pattern:          probes[i].Pattern,
			ExpectedOriginal: probes[i].ExpectedOriginal,
			Patch:            probes[i].Patch,
		})
	}
	return probes, placements
}

func benchmarkModuleCode(size int, placements [][]byte, start, end int) []byte {
	code := make([]byte, size)
	for i := start; i < end; i++ {
		position := int((int64(i-start+1) * int64(size-len(placements[i])) / int64(end-start+2)))
		copy(code[position:], placements[i])
	}
	return code
}

func benchmarkPE64(code []byte) []byte {
	const (
		peOffset     = 0x80
		rawOffset    = 0x200
		optionSize   = 0xF0
		sectionStart = peOffset + 4 + 20 + optionSize
	)
	data := make([]byte, rawOffset+len(code))
	copy(data[rawOffset:], code)
	data[0], data[1] = 'M', 'Z'
	binary.LittleEndian.PutUint32(data[0x3c:0x40], peOffset)
	copy(data[peOffset:peOffset+4], []byte{'P', 'E', 0, 0})
	coff := peOffset + 4
	binary.LittleEndian.PutUint16(data[coff:coff+2], 0x8664)
	binary.LittleEndian.PutUint16(data[coff+2:coff+4], 1)
	binary.LittleEndian.PutUint16(data[coff+16:coff+18], optionSize)
	opt := coff + 20
	binary.LittleEndian.PutUint16(data[opt:opt+2], 0x20b)
	section := sectionStart
	binary.LittleEndian.PutUint32(data[section+8:section+12], uint32(len(code)))
	binary.LittleEndian.PutUint32(data[section+16:section+20], uint32(len(code)))
	binary.LittleEndian.PutUint32(data[section+20:section+24], rawOffset)
	binary.LittleEndian.PutUint32(data[section+36:section+40], 0x20000000)
	return data
}

func benchmarkELF64(code []byte) []byte {
	const (
		sectionTable = 64
		codeOffset   = 128
	)
	data := make([]byte, codeOffset+len(code))
	copy(data[codeOffset:], code)
	copy(data[0:4], []byte{0x7f, 'E', 'L', 'F'})
	data[4] = 2
	data[5] = 1
	data[6] = 1
	binary.LittleEndian.PutUint16(data[18:20], 0x3e)
	binary.LittleEndian.PutUint64(data[40:48], sectionTable)
	binary.LittleEndian.PutUint16(data[52:54], 64)
	binary.LittleEndian.PutUint16(data[58:60], 64)
	binary.LittleEndian.PutUint16(data[60:62], 1)
	binary.LittleEndian.PutUint32(data[sectionTable+4:sectionTable+8], 1)
	binary.LittleEndian.PutUint64(data[sectionTable+8:sectionTable+16], 0x4)
	binary.LittleEndian.PutUint64(data[sectionTable+24:sectionTable+32], codeOffset)
	binary.LittleEndian.PutUint64(data[sectionTable+32:sectionTable+40], uint64(len(code)))
	return data
}

func writeBenchmarkFixture(b *testing.B, platform string) (string, Catalog) {
	b.Helper()
	root := b.TempDir()
	game := filepath.Join(root, "steamapps", "common", "Counter-Strike Global Offensive", "game")
	csgo := filepath.Join(game, "csgo")
	if err := os.MkdirAll(filepath.Join(csgo, "bin", "win64"), 0o755); err != nil {
		b.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(game, "bin", "win64"), 0o755); err != nil {
		b.Fatal(err)
	}
	manifest := "\"AppState\"\n{\n\t\"appid\"\t\t\"730\"\n\t\"buildid\"\t\t\"27459479\"\n}\n"
	if err := os.WriteFile(filepath.Join(root, "steamapps", "appmanifest_730.acf"), []byte(manifest), 0o644); err != nil {
		b.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(csgo, "pak01_dir.vpk"), []byte("vpk"), 0o644); err != nil {
		b.Fatal(err)
	}
	steamInf := "ClientVersion=2000955\r\nServerVersion=2000955\r\nPatchVersion=1.42.0.2\r\nSourceRevision=11349698\r\nVersionDate=Dec 16 2026\r\n"
	if err := os.WriteFile(filepath.Join(csgo, "steam.inf"), []byte(steamInf), 0o644); err != nil {
		b.Fatal(err)
	}
	markerData := []byte("benchmark-marker")
	marker := CatalogFile{Path: "addons/marker.dll", Size: int64(len(markerData)), SHA256: sha256Hex(markerData)}
	markerPath := filepath.Join(csgo, "addons", "marker.dll")
	if err := os.MkdirAll(filepath.Dir(markerPath), 0o755); err != nil {
		b.Fatal(err)
	}
	if err := os.WriteFile(markerPath, markerData, 0o644); err != nil {
		b.Fatal(err)
	}
	probes, placements := benchmarkProbes(platform)
	serverCode := benchmarkModuleCode(benchmarkServerCodeSize, placements, 0, benchmarkServerAnchors)
	engineCode := benchmarkModuleCode(benchmarkEngineCodeSize, placements, benchmarkServerAnchors, benchmarkAnchorCount)
	serverModule, engineModule := benchmarkModules(platform)
	write := func(module string, data []byte) {
		path := modulePath(csgo, module)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			b.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			b.Fatal(err)
		}
	}
	if platform == PlatformLinux {
		write(serverModule, benchmarkELF64(serverCode))
		write(engineModule, benchmarkELF64(engineCode))
	} else {
		write(serverModule, benchmarkPE64(serverCode))
		write(engineModule, benchmarkPE64(engineCode))
	}
	entry := CatalogEntry{
		Tag:      "v1.4.10",
		Platform: platform,
		Asset:    CatalogAsset{Name: "patch.zip", URL: "https://example.com/patch.zip", Size: 1, SHA256: sha256Hex([]byte("asset"))},
		Files:    []CatalogFile{marker},
		Markers:  []CatalogFile{marker},
		Probes:   probes,
		Verification: Verification{
			BuildID:        "27459479",
			ProbeSetSHA256: ProbeSetHash(probes),
		},
	}
	catalog := Catalog{Version: CatalogVersion, Entries: []CatalogEntry{entry}}
	if err := ValidateCatalog(catalog); err != nil {
		b.Fatal(err)
	}
	return csgo, catalog
}

func BenchmarkInspectUpstreamPatch(b *testing.B) {
	for _, platform := range []string{PlatformWindows, PlatformLinux} {
		b.Run(platform, func(b *testing.B) {
			csgo, catalog := writeBenchmarkFixture(b, platform)
			serverModule, engineModule := benchmarkModules(platform)
			serverInfo, err := os.Stat(modulePath(csgo, serverModule))
			if err != nil {
				b.Fatal(err)
			}
			engineInfo, err := os.Stat(modulePath(csgo, engineModule))
			if err != nil {
				b.Fatal(err)
			}
			b.ReportMetric(float64(serverInfo.Size()), "server_bytes")
			b.ReportMetric(float64(engineInfo.Size()), "engine_bytes")
			b.ReportMetric(float64(len(catalog.Entries[0].Probes)), "probes")
			b.ReportAllocs()
			b.ResetTimer()
			var inspection UpstreamPatchInspection
			for i := 0; i < b.N; i++ {
				inspection = InspectUpstreamPatch(csgo, catalog)
			}
			b.StopTimer()
			if !inspection.Verified || len(inspection.Compatibility.Probes) != benchmarkProbeCount {
				b.Fatalf("inspection = %+v", inspection)
			}
		})
	}
}
