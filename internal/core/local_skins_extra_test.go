package core

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"testing"
)

func mustJSONMap(t *testing.T, data []byte) map[string]any {
	t.Helper()
	var value map[string]any
	if err := json.Unmarshal(data, &value); err != nil {
		t.Fatalf("invalid JSON object: %v\n%s", err, data)
	}
	return value
}

func TestLocalSkinUnknownFieldsPreserveAllLevels(t *testing.T) {
	rawStore := fmt.Sprintf(`{
  "schema_version": 1,
  "selected_steam_id": %q,
  "storeFuture": {"flag": true},
  "records": {
    %q: {
      "inventoryFuture": [1, 2, 3],
      "ctWeapons": {
        "60": {
          "def": 60,
          "paint": 653,
          "itemFuture": {"nested": "keep"},
          "stickers": [{"def": 1, "slot": 0, "schema": 0, "stickerFuture": 42}],
          "keychains": [{"def": 2, "seed": 4, "slot": 0, "keychainFuture": "charm"}]
        }
      }
    }
  }
}`, goldenSkinSteamID, goldenSkinSteamID)
	stateDir := t.TempDir()
	if err := os.WriteFile(SkinStorePath(stateDir), []byte(rawStore), 0o644); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadSkinStore(stateDir)
	if err != nil {
		t.Fatalf("load store with unknown fields: %v", err)
	}
	if err := ValidateSkinStore(loaded); err != nil {
		t.Fatalf("validate store with unknown fields: %v", err)
	}
	if _, err := SaveSkinStore(stateDir, loaded); err != nil {
		t.Fatalf("save store with unknown fields: %v", err)
	}
	savedBytes, err := os.ReadFile(SkinStorePath(stateDir))
	if err != nil {
		t.Fatal(err)
	}
	savedDoc := mustJSONMap(t, savedBytes)
	if savedDoc["storeFuture"].(map[string]any)["flag"] != true {
		t.Fatalf("store unknown field lost: %s", savedBytes)
	}
	savedRecord := savedDoc["records"].(map[string]any)[goldenSkinSteamID].(map[string]any)
	future := savedRecord["inventoryFuture"].([]any)
	if len(future) != 3 || future[0] != float64(1) || future[2] != float64(3) {
		t.Fatalf("inventory unknown field lost: %s", savedBytes)
	}
	savedWeapon := savedRecord["ctWeapons"].(map[string]any)["60"].(map[string]any)
	if savedWeapon["itemFuture"].(map[string]any)["nested"] != "keep" {
		t.Fatalf("item unknown field lost: %s", savedBytes)
	}
	if savedWeapon["stickers"].([]any)[0].(map[string]any)["stickerFuture"] != float64(42) {
		t.Fatalf("sticker unknown field lost: %s", savedBytes)
	}
	if savedWeapon["keychains"].([]any)[0].(map[string]any)["keychainFuture"] != "charm" {
		t.Fatalf("keychain unknown field lost: %s", savedBytes)
	}

	reloaded, err := LoadSkinStore(stateDir)
	if err != nil {
		t.Fatalf("reload store with unknown fields: %v", err)
	}
	projection, err := ProjectSkinInventory(reloaded)
	if err != nil {
		t.Fatalf("project store with unknown fields: %v", err)
	}
	projectedDoc := mustJSONMap(t, projection.JSON)
	projected := projectedDoc[goldenSkinSteamID].(map[string]any)
	if projected["inventoryFuture"] == nil {
		t.Fatalf("projection lost inventory unknown field: %s", projection.JSON)
	}
	weapon := projected["ctWeapons"].(map[string]any)["60"].(map[string]any)
	if weapon["itemFuture"].(map[string]any)["nested"] != "keep" {
		t.Fatalf("projection lost item unknown field: %s", projection.JSON)
	}
	if weapon["stickers"].([]any)[0].(map[string]any)["stickerFuture"] != float64(42) {
		t.Fatalf("projection lost sticker unknown field: %s", projection.JSON)
	}
	if weapon["keychains"].([]any)[0].(map[string]any)["keychainFuture"] != "charm" {
		t.Fatalf("projection lost keychain unknown field: %s", projection.JSON)
	}
	var readBackDoc map[string]SkinInventory
	if err := json.Unmarshal(projection.JSON, &readBackDoc); err != nil {
		t.Fatal(err)
	}
	if err := ValidateSkinInventory(readBackDoc[goldenSkinSteamID]); err != nil {
		t.Fatalf("readback with unknown fields rejected: %v", err)
	}
}

func TestLocalSkinUnknownFieldsLegacyImportPreserved(t *testing.T) {
	raw := fmt.Sprintf(`{
  %q: {
    "recordFuture": "keep",
    "ctWeapons": {
      "60": {
        "def": 60,
        "legacyItemFuture": true,
        "stickers": [{"def": 1, "slot": 0, "legacyStickerFuture": 1}],
        "keychains": [{"def": 2, "seed": 4, "slot": 0, "legacyKeychainFuture": 1}]
      }
    }
  }
}`, goldenSkinSteamID)
	store, imported, err := mergeSkinRecordImport(EmptySkinStore(), []byte(raw))
	if err != nil {
		t.Fatalf("legacy import: %v", err)
	}
	if len(imported) != 1 || imported[0] != goldenSkinSteamID {
		t.Fatalf("imported = %v", imported)
	}
	data, err := json.Marshal(store.Records[goldenSkinSteamID])
	if err != nil {
		t.Fatal(err)
	}
	record := mustJSONMap(t, data)
	if record["recordFuture"] != "keep" {
		t.Fatalf("legacy record unknown field lost: %s", data)
	}
	weapon := record["ctWeapons"].(map[string]any)["60"].(map[string]any)
	if weapon["legacyItemFuture"] != true {
		t.Fatalf("legacy item unknown field lost: %s", data)
	}
	if weapon["stickers"].([]any)[0].(map[string]any)["legacyStickerFuture"] != float64(1) {
		t.Fatalf("legacy sticker unknown field lost: %s", data)
	}
	if weapon["keychains"].([]any)[0].(map[string]any)["legacyKeychainFuture"] != float64(1) {
		t.Fatalf("legacy keychain unknown field lost: %s", data)
	}
}

func projectedUnknownWeaponHash(t *testing.T, raw string) string {
	t.Helper()
	var inventory SkinInventory
	if err := json.Unmarshal([]byte(raw), &inventory); err != nil {
		t.Fatalf("decode inventory: %v", err)
	}
	inventory = NormalizeSkinInventory(inventory)
	if err := ValidateSkinInventory(inventory); err != nil {
		t.Fatalf("validate inventory: %v", err)
	}
	store := EmptySkinStore()
	store.SelectedSteamID = goldenSkinSteamID
	store.Records[goldenSkinSteamID] = inventory
	projection, err := ProjectSkinInventory(store)
	if err != nil {
		t.Fatalf("project inventory: %v", err)
	}
	hash := projection.Inventory.CTWeapons["60"].Hash
	if hash == "" {
		t.Fatal("projected weapon hash is empty")
	}
	return hash
}

func TestLocalSkinUnknownFieldsAffectRuntimeHashDeterministically(t *testing.T) {
	first := projectedUnknownWeaponHash(t, `{"ctWeapons":{"60":{"def":60,"itemFuture":{"a":1}}}}`)
	same := projectedUnknownWeaponHash(t, `{
  "ctWeapons": {
    "60": {
      "def": 60,
      "itemFuture": { "a": 1 }
    }
  }
}`)
	changed := projectedUnknownWeaponHash(t, `{"ctWeapons":{"60":{"def":60,"itemFuture":{"a":2}}}}`)
	if first != same {
		t.Fatalf("equivalent unknown JSON changed hash: %q vs %q", first, same)
	}
	if first == changed {
		t.Fatalf("changed unknown field kept hash %q", first)
	}
}

func TestLocalSkinUnknownFieldsCloneAndMergeAreIndependent(t *testing.T) {
	var existing SkinInventoryItem
	if err := json.Unmarshal([]byte(`{
  "def": 60,
  "itemFuture": {"a": 1},
  "stickers": [{"def": 1, "slot": 0, "stickerFuture": {"a": 1}}],
  "keychains": [{"def": 2, "seed": 4, "slot": 0, "keychainFuture": {"a": 1}}]
}`), &existing); err != nil {
		t.Fatal(err)
	}
	merged := MergeSkinItemUnknownFields(SkinInventoryItem{Def: presetInt(60), Paint: presetInt(653)}, existing)
	existing.extra["itemFuture"] = json.RawMessage(`{"a":2}`)
	mergedBytes, err := json.Marshal(merged)
	if err != nil {
		t.Fatal(err)
	}
	if got := mustJSONMap(t, mergedBytes)["itemFuture"].(map[string]any)["a"]; got != float64(1) {
		t.Fatalf("merged extra changed after source mutation: %s", mergedBytes)
	}

	clone := cloneSkinItem(existing)
	existing.extra["itemFuture"] = json.RawMessage(`{"a":3}`)
	existing.Stickers[0].extra["stickerFuture"] = json.RawMessage(`{"a":3}`)
	existing.Keychains[0].extra["keychainFuture"] = json.RawMessage(`{"a":3}`)
	cloneBytes, err := json.Marshal(clone)
	if err != nil {
		t.Fatal(err)
	}
	cloned := mustJSONMap(t, cloneBytes)
	if cloned["itemFuture"].(map[string]any)["a"] != float64(2) {
		t.Fatalf("clone item extra changed: %s", cloneBytes)
	}
	if cloned["stickers"].([]any)[0].(map[string]any)["stickerFuture"].(map[string]any)["a"] != float64(1) {
		t.Fatalf("clone sticker extra changed: %s", cloneBytes)
	}
	if cloned["keychains"].([]any)[0].(map[string]any)["keychainFuture"].(map[string]any)["a"] != float64(1) {
		t.Fatalf("clone keychain extra changed: %s", cloneBytes)
	}
}

func TestLocalSkinUnknownFieldsDoNotBypassKnownValidation(t *testing.T) {
	var inventory SkinInventory
	if err := json.Unmarshal([]byte(`{
  "ctWeapons": {
    "60": {
      "def": 60,
      "paint": -1,
      "itemFuture": "keep",
      "stickers": [{"def": 1, "slot": 0, "schema": -1, "stickerFuture": "keep"}]
    }
  }
}`), &inventory); err != nil {
		t.Fatal(err)
	}
	inventory = NormalizeSkinInventory(inventory)
	err := ValidateSkinInventory(inventory)
	var fieldErr *SkinFieldError
	if !errors.As(err, &fieldErr) || fieldErr.Field != "paint" {
		t.Fatalf("invalid known paint with unknown fields error = %#v", err)
	}
	weapon := inventory.CTWeapons["60"]
	weapon.Paint = nil
	inventory.CTWeapons["60"] = weapon
	err = ValidateSkinInventory(inventory)
	fieldErr = nil
	if !errors.As(err, &fieldErr) || fieldErr.Field != "sticker" {
		t.Fatalf("invalid sticker schema with unknown fields error = %#v", err)
	}
	if err := ValidateSkinItem(SkinSlotCTWeapons, weapon); !errors.As(err, &fieldErr) || fieldErr.Field != "sticker" {
		t.Fatalf("slot validation with unknown fields error = %#v", err)
	}
}
