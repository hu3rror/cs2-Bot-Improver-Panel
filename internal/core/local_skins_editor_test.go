package core

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestSupportedSkinSlotsCoverEverySlotWithPresets(t *testing.T) {
	if len(SupportedSkinSlots) != 10 {
		t.Fatalf("supported slots = %d", len(SupportedSkinSlots))
	}
	seen := map[string]bool{}
	for _, slot := range SupportedSkinSlots {
		if seen[slot.ID] {
			t.Fatalf("duplicate slot %q", slot.ID)
		}
		seen[slot.ID] = true
		if len(slot.Fields) == 0 {
			t.Fatalf("slot %q has no fields", slot.ID)
		}
		presets := SkinPresetsForSlot(slot.ID)
		if len(presets) == 0 {
			t.Fatalf("slot %q has no presets", slot.ID)
		}
	}
	for _, preset := range SkinPresets {
		if !seen[preset.Slot] {
			t.Fatalf("preset %q targets unsupported slot %q", preset.ID, preset.Slot)
		}
	}
	for _, slot := range SupportedSkinSlots {
		for _, preset := range SkinPresetsForSlot(slot.ID) {
			inv, err := ApplySkinPreset(NormalizeSkinInventory(SkinInventory{}), preset, "")
			if err != nil {
				t.Fatalf("apply preset %q: %v", preset.ID, err)
			}
			if err := ValidateSkinInventory(inv); err != nil {
				t.Fatalf("preset %q invalid: %v", preset.ID, err)
			}
			if slot.Kind == SkinSlotKindLoadout {
				def, ok := GetSkinLoadoutDef(inv, preset.Team, preset.Key)
				if !ok || preset.Item.Def == nil || def != *preset.Item.Def {
					t.Fatalf("loadout preset %q = %d, %v", preset.ID, def, ok)
				}
				continue
			}
			key := ""
			switch slot.Kind {
			case SkinSlotKindTeam:
				key = preset.Team
			case SkinSlotKindWeapon:
				key = preset.Key
			}
			item, ok := GetSkinSlotItem(inv, preset.Slot, key)
			if !ok || item.Def == nil || preset.Item.Def == nil || *item.Def != *preset.Item.Def {
				t.Fatalf("preset %q stored item = %+v, %v", preset.ID, item, ok)
			}
		}
	}
}

func TestProjectSkinInventoryDeterministicAndFollowsSelection(t *testing.T) {
	const first = "76561198000000001"
	const second = "76561198000000002"
	store := EmptySkinStore()
	store.SelectedSteamID = first
	invFirst := NormalizeSkinInventory(SkinInventory{})
	knifePreset, _ := SkinPresetByID("knife-karambit-doppler")
	var err error
	invFirst, err = ApplySkinPreset(invFirst, knifePreset, "2")
	if err != nil {
		t.Fatal(err)
	}
	invFirst.Knives["3"] = SkinInventoryItem{Def: presetInt(507), Paint: presetInt(415), Wear: presetFloat(0.04), Seed: presetInt(42)}
	store.Records[first] = invFirst
	invSecond := NormalizeSkinInventory(SkinInventory{})
	weaponPreset, _ := SkinPresetByID("ct-m4a1s-printstream")
	invSecond, err = ApplySkinPreset(invSecond, weaponPreset, "")
	if err != nil {
		t.Fatal(err)
	}
	store.Records[second] = invSecond
	stateDir := t.TempDir()
	if _, err := SaveSkinStore(stateDir, store); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadSkinStore(stateDir)
	if err != nil {
		t.Fatal(err)
	}
	firstProjection, err := ProjectSkinInventory(loaded)
	if err != nil {
		t.Fatal(err)
	}
	secondProjection, err := ProjectSkinInventory(loaded)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(firstProjection.JSON, secondProjection.JSON) {
		t.Fatalf("projection not deterministic:\n%s\n%s", firstProjection.JSON, secondProjection.JSON)
	}
	if len(firstProjection.Entry) != 1 || firstProjection.ActiveSteamID != first {
		t.Fatalf("projection active = %q, entry = %+v", firstProjection.ActiveSteamID, firstProjection.Entry)
	}
	var document map[string]SkinInventory
	if err := json.Unmarshal(firstProjection.JSON, &document); err != nil {
		t.Fatal(err)
	}
	if len(document) != 1 {
		t.Fatalf("projected entries = %d: %s", len(document), firstProjection.JSON)
	}
	if _, ok := document[first]; !ok {
		t.Fatalf("active entry missing: %s", firstProjection.JSON)
	}
	if _, ok := document[second]; ok {
		t.Fatalf("inactive entry present: %s", firstProjection.JSON)
	}
	loaded.SelectedSteamID = second
	switched, err := ProjectSkinInventory(loaded)
	if err != nil {
		t.Fatal(err)
	}
	if switched.ActiveSteamID != second || len(switched.Entry) != 1 {
		t.Fatalf("switched projection = %+v", switched)
	}
	document = map[string]SkinInventory{}
	if err := json.Unmarshal(switched.JSON, &document); err != nil {
		t.Fatal(err)
	}
	if _, ok := document[second]; !ok {
		t.Fatalf("selected entry missing: %s", switched.JSON)
	}
	if _, ok := document[first]; ok {
		t.Fatalf("unselected entry present: %s", switched.JSON)
	}
	if item := document[second].CTWeapons["60"]; item.Def == nil || *item.Def != 60 || item.Paint == nil || *item.Paint != 653 {
		t.Fatalf("selected inventory = %+v", item)
	}
	if bytes.Equal(switched.JSON, firstProjection.JSON) {
		t.Fatal("selection switch did not change generated inventory")
	}
	if _, err := ProjectSkinInventory(EmptySkinStore()); !errors.Is(err, ErrNoActiveSkinRecord) {
		t.Fatalf("empty projection error = %v", err)
	}
}

func TestProjectSkinInventoryFillsMissingRuntimeHashes(t *testing.T) {
	const id = "76561198000000001"
	store := EmptySkinStore()
	store.SelectedSteamID = id
	store.Records[id] = NormalizeSkinInventory(SkinInventory{
		Knives: map[string]SkinInventoryItem{
			"2": {Def: presetInt(515), Paint: presetInt(413), Wear: presetFloat(0.01), Seed: presetInt(777)},
		},
		CTWeapons: map[string]SkinInventoryItem{
			"60": {Def: presetInt(60), Paint: presetInt(653), Hash: "explicit-hash"},
		},
	})
	projection, err := ProjectSkinInventory(store)
	if err != nil {
		t.Fatal(err)
	}
	knife := projection.Inventory.Knives["2"]
	if !strings.HasPrefix(knife.Hash, "local-") || len(knife.Hash) != len("local-")+64 {
		t.Fatalf("generated hash = %q", knife.Hash)
	}
	if store.Records[id].Knives["2"].Hash != "" {
		t.Fatalf("projection mutated stored item hash: %q", store.Records[id].Knives["2"].Hash)
	}
	if got := projection.Inventory.CTWeapons["60"].Hash; got != "explicit-hash" {
		t.Fatalf("explicit hash = %q", got)
	}
	projectionAgain, err := ProjectSkinInventory(store)
	if err != nil {
		t.Fatal(err)
	}
	if projectionAgain.Inventory.Knives["2"].Hash != knife.Hash {
		t.Fatalf("hash not deterministic: %q vs %q", projectionAgain.Inventory.Knives["2"].Hash, knife.Hash)
	}
	changed := NormalizeSkinInventory(SkinInventory{Knives: map[string]SkinInventoryItem{"2": {Def: presetInt(515), Paint: presetInt(413), Wear: presetFloat(0.02), Seed: presetInt(777)}}})
	store.Records[id] = changed
	changedProjection, err := ProjectSkinInventory(store)
	if err != nil {
		t.Fatal(err)
	}
	if changedProjection.Inventory.Knives["2"].Hash == knife.Hash {
		t.Fatal("hash did not change after item edit")
	}
}

func TestSkinFieldErrorsIdentifyInvalidFields(t *testing.T) {
	for _, slot := range SupportedSkinSlots {
		err := ValidateSkinItem(slot.ID, SkinInventoryItem{})
		var fieldErr *SkinFieldError
		if !errors.As(err, &fieldErr) || fieldErr.Field != "def" {
			t.Fatalf("slot %q missing def error = %#v", slot.ID, err)
		}
	}
	cases := []struct {
		name  string
		item  SkinInventoryItem
		field string
	}{
		{"paint", SkinInventoryItem{Def: presetInt(1), Paint: presetInt(-1)}, "paint"},
		{"wear", SkinInventoryItem{Def: presetInt(1), Wear: presetFloat(2)}, "wear"},
		{"seed", SkinInventoryItem{Def: presetInt(1), Seed: presetInt(1001)}, "seed"},
		{"nametag", SkinInventoryItem{Def: presetInt(1), Nametag: string(make([]byte, 65))}, "nametag"},
		{"music", SkinInventoryItem{Def: presetInt(1), MusicID: presetInt(-1)}, "musicId"},
		{"pet", SkinInventoryItem{Def: presetInt(1), PetID: presetInt(0)}, "petId"},
		{"charges", SkinInventoryItem{Def: presetInt(1), Charges: presetInt(-1)}, "charges"},
	}
	for _, tc := range cases {
		err := ValidateSkinItem(SkinSlotKnives, tc.item)
		var fieldErr *SkinFieldError
		if !errors.As(err, &fieldErr) || fieldErr.Field != tc.field {
			t.Fatalf("%s error = %#v", tc.name, err)
		}
	}
}

func TestProjectSkinInventoryRejectsMissingSelectedRecord(t *testing.T) {
	for _, field := range []string{"SelectedSteamID", "ManualSteamID"} {
		store := EmptySkinStore()
		if field == "SelectedSteamID" {
			store.SelectedSteamID = "76561198000000001"
		} else {
			store.ManualSteamID = "76561198000000001"
		}
		if _, err := ProjectSkinInventory(store); !errors.Is(err, ErrNoActiveSkinRecord) {
			t.Fatalf("%s missing record error = %v", field, err)
		}
	}
}

func TestValidateSkinItemRejectsUnsupportedSlotFields(t *testing.T) {
	var fieldErr *SkinFieldError
	err := ValidateSkinItem("lost", SkinInventoryItem{Def: presetInt(1)})
	if !errors.As(err, &fieldErr) || fieldErr.Field != "slot" {
		t.Fatalf("unsupported slot error = %#v", err)
	}
	cases := []struct {
		slot  string
		item  SkinInventoryItem
		field string
	}{
		{SkinSlotCollectible, SkinInventoryItem{Def: presetInt(1), MusicID: presetInt(1)}, "musicId"},
		{SkinSlotPet, SkinInventoryItem{Def: presetInt(1), Paint: presetInt(1)}, "paint"},
		{SkinSlotGraffiti, SkinInventoryItem{Def: presetInt(1), Wear: presetFloat(0.1)}, "wear"},
		{SkinSlotMusicKit, SkinInventoryItem{Def: presetInt(1), Stickers: []SkinStickerItem{{Def: 1, Slot: 0}}}, "stickers"},
	}
	for _, tc := range cases {
		err := ValidateSkinItem(tc.slot, tc.item)
		fieldErr = nil
		if !errors.As(err, &fieldErr) || fieldErr.Field != tc.field || fieldErr.Reason != "not supported for slot" {
			t.Fatalf("slot %s field %s error = %#v", tc.slot, tc.field, err)
		}
	}
	if err := ValidateSkinItem(SkinSlotGraffiti, SkinInventoryItem{Def: presetInt(1122), Tint: presetInt(1), Charges: presetInt(5), UID: presetInt(1)}); err != nil {
		t.Fatalf("valid graffiti rejected: %v", err)
	}
}
