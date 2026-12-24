package core

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestInspectUpstreamPatchCombinedProbeReport(t *testing.T) {
	for _, platform := range []string{PlatformWindows, PlatformLinux} {
		t.Run(platform, func(t *testing.T) {
			csgo := writeTestCS2Tree(t)
			writeMarker(t, csgo, "marker")
			serverCode := []byte{
				0x11, 0x22, 0x33, 0x44, 0x55,
				0x90, 0x90,
				0xAA, 0xBB, 0xCC,
				0x90, 0x90,
				0xAA, 0xBB, 0xDD,
				0x90, 0x90,
				0xAA, 0xBB, 0xEE,
				0x90, 0x90,
				0xCC, 0xDD, 0xEE, 0x01,
				0x90, 0x90,
				0xDD, 0xEE, 0xFF, 0x02,
			}
			engineCode := []byte{0x55, 0x66, 0x77, 0x88, 0x99}
			serverModule := "server.dll"
			engineModule := "engine2.dll"
			if platform == PlatformLinux {
				serverModule = "libserver.so"
				engineModule = "libengine2.so"
				writeLinuxModule(t, csgo, serverModule, serverCode)
				writeLinuxModule(t, csgo, engineModule, engineCode)
			} else {
				writeModule(t, csgo, serverModule, serverCode)
				writeModule(t, csgo, engineModule, engineCode)
			}
			probes := []Probe{
				{Name: "missing", Module: serverModule, Pattern: "DE AD BE EF"},
				{Name: "engine-ok", Module: engineModule, Pattern: "55 66 77 ? 99"},
				{Name: "invalid", Module: serverModule, Pattern: "ZZ"},
				{Name: "server-ok", Module: serverModule, Pattern: "11 22 33 44 ?", ExpectedOriginal: "11 22 33 44 55", Patch: "90 90 90 90 90"},
				{Name: "ambiguous", Module: serverModule, Pattern: "AA BB ?"},
				{Name: "unsupported", Module: "client.dll", Pattern: "AA BB"},
				{Name: "patch-fail", Module: serverModule, Pattern: "CC DD EE ?", ExpectedOriginal: "CC DD EE 09", Patch: "90 90 90 90"},
				{Name: "out-section", Module: serverModule, Pattern: "DD EE FF ?", ExpectedOriginal: "DD EE FF 02", Patch: "90 90 90 90", Offset: len(serverCode)},
			}
			entry := inspectionTestEntry("v1.4.10", "27459479", "marker", probes...)
			entry.Platform = platform
			inspection := InspectUpstreamPatch(csgo, Catalog{Version: CatalogVersion, Entries: []CatalogEntry{entry}})
			if !inspection.MetadataMatch || inspection.Verified {
				t.Fatalf("inspection verdict = %+v", inspection)
			}
			report := inspection.Compatibility
			if report.Supported {
				t.Fatalf("combined report unexpectedly supported: %+v", report)
			}
			if len(report.Modules) != 2 {
				t.Fatalf("modules = %+v", report.Modules)
			}
			for i, name := range []string{serverModule, engineModule} {
				check := report.Modules[i]
				if check.Name != name || !check.Supported || check.Detail != "1 executable sections" {
					t.Fatalf("module check %d = %+v, want %s", i, check, name)
				}
			}
			expected := []struct {
				name      string
				module    string
				supported bool
				detail    string
			}{
				{"missing", serverModule, false, "MISSING"},
				{"engine-ok", engineModule, true, ""},
				{"invalid", serverModule, false, `invalid byte token "ZZ"`},
				{"server-ok", serverModule, true, ""},
				{"ambiguous", serverModule, false, "AMBIGUOUS (3 matches)"},
				{"unsupported", "client.dll", false, `client.dll: unsupported module "client.dll"`},
				{"patch-fail", serverModule, false, "PATCH FAIL: expected original bytes do not match"},
				{"out-section", serverModule, false, "PATCH FAIL: patch range is outside executable section"},
			}
			if len(report.Probes) != len(expected) {
				t.Fatalf("probes = %+v", report.Probes)
			}
			for i, want := range expected {
				got := report.Probes[i]
				if got.Name != want.name || got.Module != want.module || got.Supported != want.supported || got.Detail != want.detail {
					t.Fatalf("probe %d = %+v, want %+v", i, got, want)
				}
			}
		})
	}
}

func TestInspectUpstreamPatchOverlappingAndDuplicateProbes(t *testing.T) {
	csgo := writeTestCS2Tree(t)
	writeMarker(t, csgo, "marker")
	code := make([]byte, 2*inspectionChunkSize+123)
	copy(code[inspectionChunkSize-2:], []byte{0x48, 0x89, 0x5C, 0x24, 0x08})
	copy(code[100:], []byte{0x77, 0x88, 0x77, 0x88, 0x77, 0x88})
	writeModule(t, csgo, "server.dll", code)
	boundary := Probe{Name: "boundary", Module: "server.dll", Pattern: "48 89 5C 24 ?"}
	overlap := Probe{Name: "overlap", Module: "server.dll", Pattern: "77 88 77 88"}
	boundaryDuplicate := boundary
	boundaryDuplicate.Name = "boundary-duplicate"
	overlapDuplicate := overlap
	overlapDuplicate.Name = "overlap-duplicate"
	entry := inspectionTestEntry("v1.4.10", "27459479", "marker", boundary, overlap, boundaryDuplicate, overlapDuplicate)
	catalog := testInspectionCatalog(t, entry)
	inspection := InspectUpstreamPatch(csgo, catalog)
	report := inspection.Compatibility
	if report.Supported || len(report.Probes) != 4 {
		t.Fatalf("report = %+v", report)
	}
	expected := []struct {
		name      string
		supported bool
		detail    string
	}{
		{"boundary", true, ""},
		{"overlap", false, "AMBIGUOUS (2 matches)"},
		{"boundary-duplicate", true, ""},
		{"overlap-duplicate", false, "AMBIGUOUS (2 matches)"},
	}
	for i, want := range expected {
		got := report.Probes[i]
		if got.Name != want.name || got.Module != "server.dll" || got.Supported != want.supported || got.Detail != want.detail {
			t.Fatalf("probe %d = %+v, want %+v", i, got, want)
		}
	}
}

func TestInspectUpstreamPatchCorruptModuleDetail(t *testing.T) {
	csgo := writeTestCS2Tree(t)
	writeMarker(t, csgo, "marker")
	serverPath := modulePath(csgo, "server.dll")
	if err := os.WriteFile(serverPath, []byte("bad"), 0o644); err != nil {
		t.Fatal(err)
	}
	probe := Probe{Name: "server", Module: "server.dll", Pattern: "48 89 5C 24 ?"}
	catalog := testInspectionCatalog(t, inspectionTestEntry("v1.4.10", "27459479", "marker", probe))
	inspection := InspectUpstreamPatch(csgo, catalog)
	report := inspection.Compatibility
	if report.Supported || len(report.Modules) != 2 || len(report.Probes) != 1 {
		t.Fatalf("report = %+v", report)
	}
	detail := serverPath + ": not a PE file"
	if report.Modules[0].Name != "server.dll" || report.Modules[0].Supported || report.Modules[0].Detail != detail {
		t.Fatalf("server module check = %+v", report.Modules[0])
	}
	if report.Modules[1].Name != "engine2.dll" || !report.Modules[1].Supported {
		t.Fatalf("engine module check = %+v", report.Modules[1])
	}
	if report.Probes[0].Supported || report.Probes[0].Detail != "server.dll: "+detail {
		t.Fatalf("probe = %+v", report.Probes[0])
	}
}

func TestInspectUpstreamPatchConcurrentFoldersAndCatalogs(t *testing.T) {
	csgo1 := writeTestCS2Tree(t)
	writeModule(t, csgo1, "server.dll", []byte{0x11, 0x22, 0x33, 0x44, 0x55, 0x66, 0x77, 0x88, 0x99, 0xAA, 0xBB, 0xCC})
	writeMarker(t, csgo1, "marker-v1")
	csgo2 := writeTestCS2Tree(t)
	if err := os.WriteFile(filepath.Join(SteamRootFromCSGO(csgo2), "steamapps", "appmanifest_730.acf"), []byte("\"AppState\"\n{\n\t\"appid\"\t\t\"730\"\n\t\"buildid\"\t\t\"27459480\"\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	writeModule(t, csgo2, "server.dll", []byte{0xAA, 0xBB, 0xCC, 0xDD, 0xEE, 0xFF, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06})
	writeMarker(t, csgo2, "marker-v2")
	probes1 := []Probe{
		{Name: "c1-p1", Module: "server.dll", Pattern: "11 22 33 44"},
		{Name: "c1-p2", Module: "server.dll", Pattern: "22 33 44 55"},
		{Name: "c1-p3", Module: "server.dll", Pattern: "33 44 55 66"},
		{Name: "c1-p4", Module: "server.dll", Pattern: "44 55 66 77"},
	}
	probes2 := []Probe{
		{Name: "c2-p1", Module: "server.dll", Pattern: "AA BB CC DD"},
		{Name: "c2-p2", Module: "server.dll", Pattern: "BB CC DD EE"},
		{Name: "c2-p3", Module: "server.dll", Pattern: "CC DD EE FF"},
		{Name: "c2-p4", Module: "server.dll", Pattern: "DD EE FF 01"},
	}
	catalog1 := testInspectionCatalog(t, inspectionTestEntry("v1.4.10", "27459479", "marker-v1", probes1...))
	catalog2 := testInspectionCatalog(t, inspectionTestEntry("v1.4.11", "27459480", "marker-v2", probes2...))
	var wg sync.WaitGroup
	errs := make(chan string, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for n := 0; n < 5; n++ {
				csgo, catalog, tag := csgo1, catalog1, "v1.4.10"
				if (i+n)%2 == 1 {
					csgo, catalog, tag = csgo2, catalog2, "v1.4.11"
				}
				got := InspectUpstreamPatch(csgo, catalog)
				if !got.Verified || len(got.Compatibility.Probes) != 4 || got.Installed.Tag != tag || got.VerifiedEntry == nil || got.VerifiedEntry.Tag != tag {
					errs <- fmt.Sprintf("inspection(%s) = %+v, want %s", csgo, got, tag)
					return
				}
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for msg := range errs {
		t.Error(msg)
	}
}
