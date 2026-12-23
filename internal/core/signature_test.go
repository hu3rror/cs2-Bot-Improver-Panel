package core

import (
	"testing"
)

func TestInspectUpstreamPatchFindsSignaturesAcrossChunkBoundaries(t *testing.T) {
	csgo := writeTestCS2Tree(t)
	code := make([]byte, 2*inspectionChunkSize+123)
	pat := []byte{0x48, 0x89, 0x5C, 0x24, 0x08}
	for _, off := range []int{inspectionChunkSize - 2, 2 * inspectionChunkSize, len(code) - len(pat)} {
		copy(code[off:], pat)
	}
	writeModule(t, csgo, "server.dll", code)
	probe := Probe{Name: "boundary", Module: "server.dll", Pattern: "48 89 5C 24 ?"}
	e := inspectionTestEntry("v1.4.10", "27459479", "marker-v1", probe)
	c := testInspectionCatalog(t, e)
	writeMarker(t, csgo, "marker-v1")

	insp := InspectUpstreamPatch(csgo, c)
	if insp.Compatibility.Supported || len(insp.Compatibility.Probes) != 1 || insp.Compatibility.Probes[0].Detail != "AMBIGUOUS (3 matches)" {
		t.Fatalf("matches across chunk boundaries = %+v", insp.Compatibility)
	}
}
