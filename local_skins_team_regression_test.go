package main

import (
	"encoding/json"
	"testing"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

func TestLocalSkinsCTKnifeSavesUnderCanonicalCTTeamKey(t *testing.T) {
	const id = "76561198000000001"
	csgo, _ := localSkinsFixture(t, singleAccountLogin(id))
	a, tt := localSkinsTestApp(t, csgo)
	openLocalSkins(t, a, tt)
	if a.localSkinsTeam.Peek() != 0 {
		t.Fatalf("default team index = %d, want CT index 0", a.localSkinsTeam.Peek())
	}
	fillLocalSkinsKnife(t, a, "500", "", "", "", "", "")
	tt.Frame()
	if err := localSkinsClickSave(t, a, tt); err != nil {
		t.Fatalf("save CT knife: %v", err)
	}
	tt.Frame()
	store, err := core.LoadSkinStore(a.stateDir())
	if err != nil {
		t.Fatal(err)
	}
	item, ok := store.Records[id].Knives["3"]
	if !ok || item.Def == nil || *item.Def != 500 {
		t.Fatalf("CT knife saved = %+v, present=%v; want key \"3\"", item, ok)
	}
	if _, ok := store.Records[id].Knives["2"]; ok {
		t.Fatalf("CT knife also/incorrectly saved under T key \"2\": %+v", store.Records[id].Knives)
	}
	projection, err := core.ProjectSkinInventory(store)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]core.SkinInventory
	if err := json.Unmarshal(projection.JSON, &doc); err != nil {
		t.Fatal(err)
	}
	if got := doc[id].Knives["3"].Def; got == nil || *got != 500 {
		t.Fatalf("runtime projection knives = %+v", doc[id].Knives)
	}
	if _, ok := doc[id].Knives["2"]; ok {
		t.Fatalf("runtime projection has wrong T key: %+v", doc[id].Knives)
	}
}

func TestLocalSkinsKarambitPresetSelectsCanonicalTTeamAndSavesUnderKeyTwo(t *testing.T) {
	const id = "76561198000000001"
	csgo, _ := localSkinsFixture(t, singleAccountLogin(id))
	a, tt := localSkinsTestApp(t, csgo)
	openLocalSkins(t, a, tt)
	a.onLocalSkinsSlotChange()
	a.localSkinsTeam.Set(1)
	a.onLocalSkinsTeamChange()
	a.localSkinsPreset.Set("knife-karambit-doppler")
	a.loadLocalSkinsPresetForm()
	tt.Frame()
	if a.localSkinsTeam.Peek() != 1 {
		t.Fatalf("preset team index = %d, want T index 1", a.localSkinsTeam.Peek())
	}
	if err := localSkinsClickSave(t, a, tt); err != nil {
		t.Fatalf("save preset knife: %v", err)
	}
	tt.Frame()
	store, err := core.LoadSkinStore(a.stateDir())
	if err != nil {
		t.Fatal(err)
	}
	item, ok := store.Records[id].Knives["2"]
	if !ok || item.Def == nil || *item.Def != 507 || item.Paint == nil || *item.Paint != 415 {
		t.Fatalf("T preset knife = %+v, present=%v; want key \"2\"", item, ok)
	}
	if _, ok := store.Records[id].Knives["3"]; ok {
		t.Fatalf("preset knife incorrectly saved under CT key \"3\": %+v", store.Records[id].Knives)
	}
}

func TestLocalSkinsButterflyPresetDoesNotForceCTWhenTSelected(t *testing.T) {
	const id = "76561198000000001"
	csgo, _ := localSkinsFixture(t, singleAccountLogin(id))
	a, tt := localSkinsTestApp(t, csgo)
	openLocalSkins(t, a, tt)
	a.localSkinsSlot.Set(core.SkinSlotKnives)
	a.onLocalSkinsSlotChange()
	if a.localSkinsTeam.Peek() != 0 {
		t.Fatalf("default team index = %d, want CT", a.localSkinsTeam.Peek())
	}

	// Save the Butterfly Knife | Fade preset on CT first, as the user reported.
	a.localSkinsPreset.Set("knife-butterfly-fade")
	a.loadLocalSkinsPresetForm()
	tt.Frame()
	if a.localSkinsTeam.Peek() != 0 {
		t.Fatalf("selecting butterfly preset on CT moved team index to %d", a.localSkinsTeam.Peek())
	}
	if err := localSkinsClickSave(t, a, tt); err != nil {
		t.Fatalf("save CT butterfly: %v", err)
	}
	tt.Frame()
	store, err := core.LoadSkinStore(a.stateDir())
	if err != nil {
		t.Fatal(err)
	}
	if item := store.Records[id].Knives["3"]; item.Def == nil || *item.Def != 515 || item.Paint == nil || *item.Paint != 413 {
		t.Fatalf("CT butterfly saved = %+v", item)
	}

	// Switch to T manually, choose the same preset, and confirm it stays on T.
	a.localSkinsTeam.Set(1)
	a.onLocalSkinsTeamChange()
	tt.Frame()
	a.localSkinsPreset.Set("knife-butterfly-fade")
	a.loadLocalSkinsPresetForm()
	tt.Frame()
	if a.localSkinsTeam.Peek() != 1 {
		t.Fatalf("butterfly preset switched team from T to index %d (%s)", a.localSkinsTeam.Peek(), a.localSkinsTeamKey())
	}
	if a.localSkinsDef.Peek() != "515" || a.localSkinsPaint.Peek() != "413" {
		t.Fatalf("butterfly preset fields = def %q paint %q", a.localSkinsDef.Peek(), a.localSkinsPaint.Peek())
	}
	if err := localSkinsClickSave(t, a, tt); err != nil {
		t.Fatalf("save T butterfly: %v", err)
	}
	tt.Frame()
	store, err = core.LoadSkinStore(a.stateDir())
	if err != nil {
		t.Fatal(err)
	}
	if item := store.Records[id].Knives["2"]; item.Def == nil || *item.Def != 515 || item.Paint == nil || *item.Paint != 413 {
		t.Fatalf("T butterfly saved = %+v; want key \"2\"", item)
	}
	if item := store.Records[id].Knives["3"]; item.Def == nil || *item.Def != 515 {
		t.Fatalf("CT butterfly overwritten when saving T butterfly: %+v", item)
	}
}
