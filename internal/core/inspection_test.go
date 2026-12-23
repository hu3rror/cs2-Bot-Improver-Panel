package core

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func inspectionTestEntry(tag, buildID, markerContent string, probes ...Probe) CatalogEntry {
	markerData := []byte(markerContent)
	marker := CatalogFile{Path: "addons/marker.dll", Size: int64(len(markerData)), SHA256: sha256Hex(markerData)}
	e := testEntryWithProbes(tag, buildID, probes...)
	e.Files = []CatalogFile{marker}
	e.Markers = []CatalogFile{marker}
	return e
}

func writeMarker(t *testing.T, csgo, content string) {
	t.Helper()
	p := filepath.Join(csgo, "addons", "marker.dll")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func testInspectionCatalog(t *testing.T, entries ...CatalogEntry) Catalog {
	t.Helper()
	c := Catalog{Version: CatalogVersion, Entries: entries}
	if err := ValidateCatalog(c); err != nil {
		t.Fatalf("fixture catalog invalid: %v", err)
	}
	return c
}

func TestInspectUpstreamPatchReadsFreshFileDataAcrossInspections(t *testing.T) {
	csgo := writeTestCS2Tree(t)
	goodCode := []byte{0x48, 0x89, 0x5C, 0x24, 0x08, 0x90, 0x90, 0x90}
	badCode := []byte{0x90, 0x90, 0x90, 0x90, 0x90, 0x90, 0x90, 0x90}
	writeModule(t, csgo, "server.dll", goodCode)
	probe := Probe{Name: "server probe", Module: "server.dll", Pattern: "48 89 5C 24 ?"}
	e := inspectionTestEntry("v1.4.10", "27459479", "marker-v1", probe)
	c := testInspectionCatalog(t, e)
	writeMarker(t, csgo, "marker-v1")

	inspection := InspectUpstreamPatch(csgo, c)
	if !inspection.Verified || !inspection.Compatibility.Supported {
		t.Fatalf("initial inspection not verified: %+v", inspection)
	}
	serverPath := modulePath(csgo, "server.dll")
	info, err := os.Stat(serverPath)
	if err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(serverPath, makePE64(t, badCode), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(serverPath, info.ModTime(), info.ModTime()); err != nil {
		t.Fatal(err)
	}
	inspection = InspectUpstreamPatch(csgo, c)
	if inspection.Verified || len(inspection.Compatibility.Probes) != 1 || inspection.Compatibility.Probes[0].Supported {
		t.Fatalf("same size and mtime change must not reuse cached module data: %+v", inspection)
	}

	changed := info.ModTime().Add(2 * time.Second)
	if err := os.Chtimes(serverPath, changed, changed); err != nil {
		t.Fatal(err)
	}
	inspection = InspectUpstreamPatch(csgo, c)
	if inspection.Verified || len(inspection.Compatibility.Probes) != 1 || inspection.Compatibility.Probes[0].Supported {
		t.Fatalf("mtime change must invalidate cached module data: %+v", inspection)
	}

	if err := os.WriteFile(serverPath, makePE64(t, append(append([]byte(nil), goodCode...), 0x90)), 0o644); err != nil {
		t.Fatal(err)
	}
	inspection = InspectUpstreamPatch(csgo, c)
	if !inspection.Verified || !inspection.Compatibility.Probes[0].Supported {
		t.Fatalf("size change must load the new module: %+v", inspection)
	}
}

func TestInspectUpstreamPatchReadsFreshMetadataAcrossInspections(t *testing.T) {
	csgo := writeTestCS2Tree(t)
	goodCode := []byte{0x48, 0x89, 0x5C, 0x24, 0x08, 0x90, 0x90, 0x90}
	writeModule(t, csgo, "server.dll", goodCode)
	probe := Probe{Name: "server probe", Module: "server.dll", Pattern: "48 89 5C 24 ?"}
	e := inspectionTestEntry("v1.4.10", "27459479", "marker-v1", probe)
	c := testInspectionCatalog(t, e)
	writeMarker(t, csgo, "marker-v1")
	root := SteamRootFromCSGO(csgo)
	manifestPath := filepath.Join(root, "steamapps", "appmanifest_730.acf")
	manifest, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	manifestInfo, err := os.Stat(manifestPath)
	if err != nil {
		t.Fatal(err)
	}

	inspection := InspectUpstreamPatch(csgo, c)
	if inspection.BuildID != "27459479" || !inspection.Verified {
		t.Fatalf("initial inspection = %+v", inspection)
	}
	updatedManifest := strings.Replace(string(manifest), "27459479", "27459480", 1)
	if err := os.WriteFile(manifestPath, []byte(updatedManifest), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(manifestPath, manifestInfo.ModTime(), manifestInfo.ModTime()); err != nil {
		t.Fatal(err)
	}
	inspection = InspectUpstreamPatch(csgo, c)
	if inspection.BuildID != "27459480" || inspection.MetadataMatch || inspection.Verified {
		t.Fatalf("same size and mtime change must reload metadata: %+v", inspection)
	}
	if err := os.WriteFile(manifestPath, manifest, 0o644); err != nil {
		t.Fatal(err)
	}
	changed := manifestInfo.ModTime().Add(2 * time.Second)
	if err := os.Chtimes(manifestPath, changed, changed); err != nil {
		t.Fatal(err)
	}
	inspection = InspectUpstreamPatch(csgo, c)
	if inspection.BuildID != "27459479" || !inspection.MetadataMatch || !inspection.Verified {
		t.Fatalf("restored metadata not reloaded: %+v", inspection)
	}
}

func TestInspectUpstreamPatchDoesNotCacheFailedReads(t *testing.T) {
	csgo := writeTestCS2Tree(t)
	goodCode := []byte{0x48, 0x89, 0x5C, 0x24, 0x08, 0x90, 0x90, 0x90}
	writeModule(t, csgo, "server.dll", goodCode)
	probe := Probe{Name: "server probe", Module: "server.dll", Pattern: "48 89 5C 24 ?"}
	e := inspectionTestEntry("v1.4.10", "27459479", "marker-v1", probe)
	c := testInspectionCatalog(t, e)
	writeMarker(t, csgo, "marker-v1")
	serverPath := modulePath(csgo, "server.dll")
	serverData, err := os.ReadFile(serverPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(serverPath); err != nil {
		t.Fatal(err)
	}
	inspection := InspectUpstreamPatch(csgo, c)
	if inspection.Compatibility.Supported || inspection.Verified {
		t.Fatalf("missing module reported compatible: %+v", inspection)
	}
	if err := os.WriteFile(serverPath, serverData, 0o644); err != nil {
		t.Fatal(err)
	}
	inspection = InspectUpstreamPatch(csgo, c)
	if !inspection.Verified || !inspection.Compatibility.Supported {
		t.Fatalf("restored module not re-read: %+v", inspection)
	}

	steamInfPath := filepath.Join(csgo, "steam.inf")
	steamInf, err := os.ReadFile(steamInfPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(steamInfPath); err != nil {
		t.Fatal(err)
	}
	inspection = InspectUpstreamPatch(csgo, c)
	if inspection.BuildID != "" || inspection.MetadataMatch || inspection.Verified || !inspection.Compatibility.Probes[0].Supported {
		t.Fatalf("metadata read failure changed probe behavior: %+v", inspection)
	}
	if err := os.WriteFile(steamInfPath, steamInf, 0o644); err != nil {
		t.Fatal(err)
	}
	inspection = InspectUpstreamPatch(csgo, c)
	if inspection.BuildID != "27459479" || !inspection.Verified {
		t.Fatalf("restored metadata not re-read: %+v", inspection)
	}
}

func TestInspectUpstreamPatchSwitchesFolderAndCatalog(t *testing.T) {
	probe := Probe{Name: "server probe", Module: "server.dll", Pattern: "48 89 5C 24 ?"}
	e10 := inspectionTestEntry("v1.4.10", "27459479", "marker-v1", probe)
	e11 := inspectionTestEntry("v1.4.11", "27459480", "marker-v2", probe)
	c := testInspectionCatalog(t, e10, e11)
	csgo1 := writeTestCS2Tree(t)
	writeModule(t, csgo1, "server.dll", []byte{0x48, 0x89, 0x5C, 0x24, 0x08, 0x90})
	writeMarker(t, csgo1, "marker-v1")
	csgo2 := writeTestCS2Tree(t)
	if err := os.WriteFile(filepath.Join(SteamRootFromCSGO(csgo2), "steamapps", "appmanifest_730.acf"), []byte("\"AppState\"\n{\n\t\"appid\"\t\t\"730\"\n\t\"buildid\"\t\t\"27459480\"\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	writeModule(t, csgo2, "server.dll", []byte{0x48, 0x89, 0x5C, 0x24, 0x08, 0x90})
	writeMarker(t, csgo2, "marker-v2")

	inspection := InspectUpstreamPatch(csgo1, c)
	if !inspection.Verified || inspection.Installed.Tag != "v1.4.10" || inspection.VerifiedEntry == nil || inspection.VerifiedEntry.Tag != "v1.4.10" {
		t.Fatalf("csgo1 inspection = %+v", inspection)
	}
	inspection = InspectUpstreamPatch(csgo2, c)
	if !inspection.Verified || inspection.Installed.Tag != "v1.4.11" || inspection.VerifiedEntry == nil || inspection.VerifiedEntry.Tag != "v1.4.11" {
		t.Fatalf("csgo2 inspection = %+v", inspection)
	}
	inspection = InspectUpstreamPatch(csgo1, c)
	if !inspection.Verified || inspection.Installed.Tag != "v1.4.10" || inspection.VerifiedEntry == nil || inspection.VerifiedEntry.Tag != "v1.4.10" {
		t.Fatalf("csgo1 inspection after switch = %+v", inspection)
	}

	badProbe := Probe{Name: "missing probe", Module: "server.dll", Pattern: "DE AD BE EF"}
	c2 := testInspectionCatalog(t, inspectionTestEntry("v1.4.10", "27459479", "marker-v1", badProbe))
	inspection = InspectUpstreamPatch(csgo1, c2)
	if inspection.Verified || inspection.Compatibility.Supported || inspection.VerifiedEntry != nil {
		t.Fatalf("catalog change must recompute conclusions: %+v", inspection)
	}
	if len(inspection.Compatibility.Probes) != 1 || inspection.Compatibility.Probes[0].Supported || !strings.Contains(inspection.Compatibility.Probes[0].Detail, "MISSING") {
		t.Fatalf("catalog change probe result = %+v", inspection.Compatibility)
	}
}

func TestInspectUpstreamPatchConcurrent(t *testing.T) {
	probe := Probe{Name: "server probe", Module: "server.dll", Pattern: "48 89 5C 24 ?"}
	e10 := inspectionTestEntry("v1.4.10", "27459479", "marker-v1", probe)
	e11 := inspectionTestEntry("v1.4.11", "27459480", "marker-v2", probe)
	c := testInspectionCatalog(t, e10, e11)
	csgo1 := writeTestCS2Tree(t)
	writeModule(t, csgo1, "server.dll", []byte{0x48, 0x89, 0x5C, 0x24, 0x08, 0x90})
	writeMarker(t, csgo1, "marker-v1")
	csgo2 := writeTestCS2Tree(t)
	if err := os.WriteFile(filepath.Join(SteamRootFromCSGO(csgo2), "steamapps", "appmanifest_730.acf"), []byte("\"AppState\"\n{\n\t\"appid\"\t\t\"730\"\n\t\"buildid\"\t\t\"27459480\"\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	writeModule(t, csgo2, "server.dll", []byte{0x48, 0x89, 0x5C, 0x24, 0x08, 0x90})
	writeMarker(t, csgo2, "marker-v2")

	var wg sync.WaitGroup
	errs := make(chan string, 16)
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for n := 0; n < 10; n++ {
				csgo, want := csgo1, "v1.4.10"
				if (i+n)%2 == 1 {
					csgo, want = csgo2, "v1.4.11"
				}
				entry := e10
				if (i+n)%2 == 1 {
					entry = e11
				}
				if err := preflightInstall(csgo, entry); err != nil {
					errs <- fmt.Sprintf("preflightInstall(%s) = %v", csgo, err)
					return
				}
				got := InspectUpstreamPatch(csgo, c)
				if !got.Verified || got.VerifiedEntry == nil || got.VerifiedEntry.Tag != want || got.Installed.Tag != want {
					errs <- fmt.Sprintf("inspection(%s) = %+v, want %s", csgo, got, want)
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
