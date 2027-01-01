package core

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

const goldenSkinSteamID = "76561198000000000"

func TestLocalSkinGoldenFixturesRoundTripProjectionAndReadback(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("testdata", "local_skins", "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no golden skin fixtures found")
	}
	sort.Strings(files)
	for _, file := range files {
		name := filepath.Base(file)
		t.Run(name, func(t *testing.T) {
			raw, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			var rawMap map[string]any
			if err := json.Unmarshal(raw, &rawMap); err != nil {
				t.Fatalf("fixture JSON invalid: %v", err)
			}
			var inventory SkinInventory
			if err := json.Unmarshal(raw, &inventory); err != nil {
				t.Fatalf("decode inventory: %v", err)
			}
			inventory = NormalizeSkinInventory(inventory)
			if err := ValidateSkinInventory(inventory); err != nil {
				t.Fatalf("validate inventory: %v", err)
			}
			validateGoldenSkinItems(t, inventory)

			stateDir := t.TempDir()
			store := EmptySkinStore()
			store.SelectedSteamID = goldenSkinSteamID
			store.Records[goldenSkinSteamID] = inventory
			saved, err := SaveSkinStore(stateDir, store)
			if err != nil {
				t.Fatalf("save skins.json: %v", err)
			}
			loaded, err := LoadSkinStore(stateDir)
			if err != nil {
				t.Fatalf("load skins.json: %v", err)
			}
			if !reflect.DeepEqual(loaded.Records[goldenSkinSteamID], saved.Records[goldenSkinSteamID]) {
				t.Fatalf("skins.json readback changed record:\n%+v\n%+v", loaded.Records[goldenSkinSteamID], saved.Records[goldenSkinSteamID])
			}

			projection, err := ProjectSkinInventory(loaded)
			if err != nil {
				t.Fatalf("project plugin inventory: %v", err)
			}
			runtime, err := LocalSkinRuntimeInventoryBytes(loaded)
			if err != nil {
				t.Fatalf("runtime inventory bytes: %v", err)
			}
			if !bytes.Equal(runtime, projection.JSON) {
				t.Fatal("runtime inventory bytes differ from projection")
			}

			var projectedDoc map[string]map[string]any
			if err := json.Unmarshal(projection.JSON, &projectedDoc); err != nil {
				t.Fatalf("plugin inventory JSON invalid: %v", err)
			}
			if len(projectedDoc) != 1 {
				t.Fatalf("projected entries = %d", len(projectedDoc))
			}
			projectedMap, ok := projectedDoc[goldenSkinSteamID]
			if !ok {
				t.Fatalf("active entry missing from plugin inventory: %s", projection.JSON)
			}

			encoded, err := json.Marshal(inventory)
			if err != nil {
				t.Fatal(err)
			}
			var expectedMap map[string]any
			if err := json.Unmarshal(encoded, &expectedMap); err != nil {
				t.Fatal(err)
			}
			stripLocalRuntimeHashes(projectedMap)
			if !reflect.DeepEqual(expectedMap, projectedMap) {
				wantJSON, _ := json.Marshal(expectedMap)
				gotJSON, _ := json.Marshal(projectedMap)
				t.Fatalf("projection mismatch:\nwant %s\ngot  %s", wantJSON, gotJSON)
			}

			var readBackDoc map[string]SkinInventory
			if err := json.Unmarshal(projection.JSON, &readBackDoc); err != nil {
				t.Fatalf("decode plugin inventory: %v", err)
			}
			readBack := readBackDoc[goldenSkinSteamID]
			if err := ValidateSkinInventory(readBack); err != nil {
				t.Fatalf("projected record rejected on readback: %v", err)
			}
			validateGoldenSkinItems(t, readBack)

			switch name {
			case "all-top-level-slots.json":
				for _, slot := range []string{
					SkinSlotAgents, SkinSlotCollectible, SkinSlotCTWeapons, SkinSlotGloves, SkinSlotGraffiti,
					SkinSlotKnives, SkinSlotLoadout, SkinSlotMusicKit, SkinSlotPet, SkinSlotTWeapons,
				} {
					if _, ok := projectedMap[slot]; !ok {
						t.Fatalf("top-level slot %q missing from projection", slot)
					}
				}
			case "sticker-schema-zero.json":
				sticker := readBack.CTWeapons["60"].Stickers[0]
				if sticker.Schema == nil || *sticker.Schema != 0 {
					t.Fatalf("sticker schema = %v", sticker.Schema)
				}
			case "pet-style-nametag.json":
				pet := readBack.Pet
				if pet == nil || pet.Style == nil || *pet.Style != 5 || pet.Nametag != "Nugget" || pet.Seed == nil || *pet.Seed != 100 {
					t.Fatalf("pet = %+v", pet)
				}
			case "pet-seed-large.json":
				if readBack.Pet == nil || readBack.Pet.Seed == nil || *readBack.Pet.Seed != 1234 {
					t.Fatalf("pet = %+v", readBack.Pet)
				}
			case "loadout-teams-slots-14-18.json":
				expect := map[string]map[string]int{
					"2": {"14": 13, "15": 7, "16": 36, "17": 39, "18": 9},
					"3": {"14": 24, "15": 60, "16": 36, "17": 27, "18": 9},
				}
				for team, slots := range expect {
					for slot, def := range slots {
						got, ok := GetSkinLoadoutDef(readBack, team, slot)
						if !ok || got != def {
							t.Fatalf("loadout team %s slot %s = %d, %v; want %d", team, slot, got, ok, def)
						}
					}
				}
			case "music-kit-no-def.json":
				music := readBack.MusicKit
				if music == nil || music.Def != nil || music.MusicID == nil || *music.MusicID != 1 {
					t.Fatalf("music kit = %+v", music)
				}
			case "souvenir-weapon.json":
				weapon := readBack.TWeapons["1"]
				if weapon.Souvenir == nil || !*weapon.Souvenir {
					t.Fatalf("souvenir weapon = %+v", weapon)
				}
			case "keychain-highlight.json":
				keychain := readBack.TWeapons["1"].Keychains[0]
				if keychain.Highlight == nil || *keychain.Highlight != 3 {
					t.Fatalf("keychain = %+v", keychain)
				}
			case "keychain-sticker.json":
				keychain := readBack.CTWeapons["60"].Keychains[0]
				if keychain.Sticker == nil || *keychain.Sticker != 5 {
					t.Fatalf("keychain = %+v", keychain)
				}
			case "keychain-seed-large.json":
				keychain := readBack.TWeapons["1"].Keychains[0]
				if keychain.Seed != 1234 {
					t.Fatalf("keychain = %+v", keychain)
				}
			case "unknown-fields.json":
				for _, key := range []string{"stats", "futureTopLevel"} {
					if _, ok := rawMap[key]; !ok {
						t.Fatalf("fixture is missing unknown key %q", key)
					}
				}
				for _, unknown := range []string{`"stats"`, `"futureTopLevel"`, `"extraStat"`, `"extraSticker"`} {
					if !strings.Contains(string(projection.JSON), unknown) {
						t.Fatalf("projection lost unknown field %s: %s", unknown, projection.JSON)
					}
				}
				stats, ok := projectedMap["stats"].(map[string]any)
				if !ok || stats["kills"] != float64(12) {
					t.Fatalf("stats = %#v", projectedMap["stats"])
				}
				ctWeapon := projectedMap["ctWeapons"].(map[string]any)["60"].(map[string]any)
				if ctWeapon["extraStat"] != float64(7) {
					t.Fatalf("extraStat = %#v", ctWeapon["extraStat"])
				}
				sticker := ctWeapon["stickers"].([]any)[0].(map[string]any)
				if sticker["extraSticker"] != "x" {
					t.Fatalf("extraSticker = %#v", sticker["extraSticker"])
				}
			}
		})
	}
}

func validateGoldenSkinItems(t *testing.T, inventory SkinInventory) {
	t.Helper()
	for _, slot := range SupportedSkinSlots {
		switch slot.Kind {
		case SkinSlotKindTeam:
			items := map[string]SkinInventoryItem{}
			switch slot.ID {
			case SkinSlotAgents:
				items = inventory.Agents
			case SkinSlotGloves:
				items = inventory.Gloves
			case SkinSlotKnives:
				items = inventory.Knives
			}
			for key, item := range items {
				if err := ValidateSkinItem(slot.ID, item); err != nil {
					t.Fatalf("validate %s.%s: %v", slot.ID, key, err)
				}
			}
		case SkinSlotKindWeapon:
			items := inventory.CTWeapons
			if slot.ID == SkinSlotTWeapons {
				items = inventory.TWeapons
			}
			for key, item := range items {
				if err := ValidateSkinItem(slot.ID, item); err != nil {
					t.Fatalf("validate %s.%s: %v", slot.ID, key, err)
				}
			}
		case SkinSlotKindSingle:
			var item *SkinInventoryItem
			switch slot.ID {
			case SkinSlotCollectible:
				item = inventory.Collectible
			case SkinSlotGraffiti:
				item = inventory.Graffiti
			case SkinSlotMusicKit:
				item = inventory.MusicKit
			case SkinSlotPet:
				item = inventory.Pet
			}
			if item != nil {
				if err := ValidateSkinItem(slot.ID, *item); err != nil {
					t.Fatalf("validate %s: %v", slot.ID, err)
				}
			}
		}
	}
}

func stripLocalRuntimeHashes(value any) {
	switch current := value.(type) {
	case map[string]any:
		if hash, ok := current["hash"].(string); ok && strings.HasPrefix(hash, "local-") {
			delete(current, "hash")
		}
		for _, child := range current {
			stripLocalRuntimeHashes(child)
		}
	case []any:
		for _, child := range current {
			stripLocalRuntimeHashes(child)
		}
	}
}

func TestLocalSkinGoldenValidationRejectsInvalidBoundaries(t *testing.T) {
	cases := []struct {
		name  string
		slot  string
		item  SkinInventoryItem
		field string
	}{
		{"sticker negative def", SkinSlotCTWeapons, SkinInventoryItem{Def: presetInt(60), Stickers: []SkinStickerItem{{Def: -1, Slot: 0}}}, "sticker"},
		{"sticker negative schema", SkinSlotCTWeapons, SkinInventoryItem{Def: presetInt(60), Stickers: []SkinStickerItem{{Def: 1, Slot: 0, Schema: presetInt(-1)}}}, "sticker"},
		{"sticker slot out of range", SkinSlotCTWeapons, SkinInventoryItem{Def: presetInt(60), Stickers: []SkinStickerItem{{Def: 1, Slot: 5}}}, "sticker"},
		{"keychain negative def", SkinSlotCTWeapons, SkinInventoryItem{Def: presetInt(60), Keychains: []SkinKeychainItem{{Def: -1, Slot: 0}}}, "keychain"},
		{"keychain negative highlight", SkinSlotCTWeapons, SkinInventoryItem{Def: presetInt(60), Keychains: []SkinKeychainItem{{Def: 2, Slot: 0, Highlight: presetInt(-1)}}}, "keychain"},
		{"keychain negative sticker", SkinSlotCTWeapons, SkinInventoryItem{Def: presetInt(60), Keychains: []SkinKeychainItem{{Def: 2, Slot: 0, Sticker: presetInt(-1)}}}, "keychain"},
		{"keychain seed over limit", SkinSlotCTWeapons, SkinInventoryItem{Def: presetInt(60), Keychains: []SkinKeychainItem{{Def: 2, Slot: 0, Seed: 100001}}}, "keychain"},
		{"pet seed over limit", SkinSlotPet, SkinInventoryItem{Def: presetInt(13000), PetID: presetInt(1), Seed: presetInt(100001)}, "seed"},
		{"pet negative style", SkinSlotPet, SkinInventoryItem{Def: presetInt(13000), PetID: presetInt(1), Style: presetInt(-1)}, "style"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateSkinItem(tc.slot, tc.item)
			var fieldErr *SkinFieldError
			if !errors.As(err, &fieldErr) || fieldErr.Field != tc.field {
				t.Fatalf("error = %#v, want field %q", err, tc.field)
			}
		})
	}
	if err := ValidateSkinItem(SkinSlotCTWeapons, SkinInventoryItem{Def: presetInt(60), Stickers: []SkinStickerItem{{Def: 0, Slot: 0, Schema: presetInt(0)}}}); err != nil {
		t.Fatalf("zero sticker def/schema rejected: %v", err)
	}
	if err := ValidateSkinItem(SkinSlotMusicKit, SkinInventoryItem{MusicID: presetInt(1), UID: presetInt(2)}); err != nil {
		t.Fatalf("music kit without def rejected: %v", err)
	}
	if err := ValidateSkinItem(SkinSlotCTWeapons, SkinInventoryItem{Def: presetInt(60), UID: presetInt(4)}); err != nil {
		t.Fatalf("weapon uid rejected: %v", err)
	}
	if err := ValidateSkinItem(SkinSlotKnives, SkinInventoryItem{Def: presetInt(507), UID: presetInt(5)}); err != nil {
		t.Fatalf("knife uid rejected: %v", err)
	}
	if err := ValidateSkinItem(SkinSlotPet, SkinInventoryItem{Def: presetInt(13000), PetID: presetInt(1), Style: presetInt(5), Nametag: "Nugget", UID: presetInt(3), Hash: "pet-hash"}); err != nil {
		t.Fatalf("pet fields rejected: %v", err)
	}
	emptyMusic := NormalizeSkinInventory(SkinInventory{MusicKit: &SkinInventoryItem{}})
	err := ValidateSkinInventory(emptyMusic)
	var fieldErr *SkinFieldError
	if !errors.As(err, &fieldErr) || fieldErr.Field != "def" {
		t.Fatalf("empty music kit error = %#v", err)
	}
	badTeam := NormalizeSkinInventory(SkinInventory{Loadout: map[string]map[string]*int{"1": {"15": presetInt(7)}}})
	if err := ValidateSkinInventory(badTeam); !errors.Is(err, ErrInvalidSkinRecord) {
		t.Fatalf("invalid loadout team error = %v", err)
	}
	badDef := NormalizeSkinInventory(SkinInventory{Loadout: map[string]map[string]*int{"2": {"15": presetInt(0)}}})
	if err := ValidateSkinInventory(badDef); !errors.Is(err, ErrInvalidSkinRecord) {
		t.Fatalf("invalid loadout def error = %v", err)
	}
}

func TestLocalSkinLoadoutPresetsUseRifleSlot15AndPresetTeam(t *testing.T) {
	cases := []struct {
		id       string
		team     string
		other    string
		expected int
	}{
		{"loadout-t-rifle", "2", "3", 7},
		{"loadout-ct-rifle", "3", "2", 60},
	}
	for _, tc := range cases {
		preset, ok := SkinPresetByID(tc.id)
		if !ok {
			t.Fatalf("preset %q missing", tc.id)
		}
		if preset.Slot != SkinSlotLoadout || preset.Team != tc.team || preset.Key != "15" {
			t.Fatalf("preset %q = %+v", tc.id, preset)
		}
		inventory, err := ApplySkinPreset(NormalizeSkinInventory(SkinInventory{}), preset, "")
		if err != nil {
			t.Fatalf("apply preset %q: %v", tc.id, err)
		}
		def, ok := GetSkinLoadoutDef(inventory, tc.team, "15")
		if !ok || def != tc.expected {
			t.Fatalf("preset %q stored team %s slot 15 = %d, %v", tc.id, tc.team, def, ok)
		}
		if _, ok := GetSkinLoadoutDef(inventory, tc.other, "15"); ok {
			t.Fatalf("preset %q wrote unexpected team %s", tc.id, tc.other)
		}
	}
}
