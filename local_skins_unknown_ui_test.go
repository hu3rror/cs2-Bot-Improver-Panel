package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

func TestLocalSkinsEditingPreservesUnknownFields(t *testing.T) {
	const id = "76561198000000001"
	csgo, _ := localSkinsFixture(t, singleAccountLogin(id))
	a, tt := localSkinsTestApp(t, csgo)
	storePath := core.SkinStorePath(a.stateDir())
	if err := os.MkdirAll(filepath.Dir(storePath), 0o755); err != nil {
		t.Fatal(err)
	}
	rawStore := fmt.Sprintf(`{
  "schema_version": 1,
  "selected_steam_id": %q,
  "storeFuture": {"keep": true},
  "records": {
    %q: {
      "recordFuture": "keep",
      "ctWeapons": {
        "60": {
          "def": 60,
          "paint": 653,
          "futureItem": {"nested": "keep"},
          "stickers": [
            {"def": 1, "slot": 0, "schema": 0, "stickerFuture": {"nested": "keep"}}
          ],
          "keychains": [
            {"def": 2, "seed": 4, "slot": 0, "keychainFuture": {"nested": "keep"}}
          ]
        }
      }
    }
  }
}`, id, id)
	if err := os.WriteFile(storePath, []byte(rawStore), 0o644); err != nil {
		t.Fatal(err)
	}
	a.refresh(true)
	openLocalSkins(t, a, tt)
	if a.localSkinsSelection.Peek().Selected != id {
		a.selectLocalSkinsAccount(id)
		tt.Frame()
	}
	a.localSkinsSlot.Set(core.SkinSlotCTWeapons)
	a.onLocalSkinsSlotChange()
	a.localSkinsKey.Set("60")
	a.loadLocalSkinsSlotForm()
	a.localSkinsPaint.Set("700")
	a.localSkinsNametag.Set("Edited")
	tt.Frame()
	if err := localSkinsClickSave(t, a, tt); err != nil {
		t.Fatalf("save edited weapon: %v", err)
	}
	tt.Frame()
	saved, err := os.ReadFile(storePath)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(saved, &doc); err != nil {
		t.Fatalf("saved store JSON invalid: %v\n%s", err, saved)
	}
	if doc["storeFuture"].(map[string]any)["keep"] != true {
		t.Fatalf("store unknown field lost: %s", saved)
	}
	record := doc["records"].(map[string]any)[id].(map[string]any)
	if record["recordFuture"] != "keep" {
		t.Fatalf("record unknown field lost: %s", saved)
	}
	weapon := record["ctWeapons"].(map[string]any)["60"].(map[string]any)
	if weapon["paint"] != float64(700) || weapon["nametag"] != "Edited" {
		t.Fatalf("known fields not saved: %s", saved)
	}
	if weapon["futureItem"].(map[string]any)["nested"] != "keep" {
		t.Fatalf("item unknown field lost: %s", saved)
	}
	sticker := weapon["stickers"].([]any)[0].(map[string]any)
	if sticker["stickerFuture"].(map[string]any)["nested"] != "keep" {
		t.Fatalf("nested sticker unknown field lost: %s", saved)
	}
	keychain := weapon["keychains"].([]any)[0].(map[string]any)
	if keychain["keychainFuture"].(map[string]any)["nested"] != "keep" {
		t.Fatalf("nested keychain unknown field lost: %s", saved)
	}

	a.localSkinsPreset.Set("ct-m4a1s-printstream")
	a.loadLocalSkinsPresetForm()
	tt.Frame()
	if err := localSkinsClickSave(t, a, tt); err != nil {
		t.Fatalf("save preset over item: %v", err)
	}
	tt.Frame()
	saved, err = os.ReadFile(storePath)
	if err != nil {
		t.Fatal(err)
	}
	doc = map[string]any{}
	if err := json.Unmarshal(saved, &doc); err != nil {
		t.Fatalf("saved store JSON invalid: %v\n%s", err, saved)
	}
	if doc["storeFuture"].(map[string]any)["keep"] != true {
		t.Fatalf("store unknown field lost after preset: %s", saved)
	}
	record = doc["records"].(map[string]any)[id].(map[string]any)
	if record["recordFuture"] != "keep" {
		t.Fatalf("record unknown field lost after preset: %s", saved)
	}
	weapon = record["ctWeapons"].(map[string]any)["60"].(map[string]any)
	if _, ok := weapon["futureItem"]; ok {
		t.Fatalf("explicit preset kept replaced item unknown field: %s", saved)
	}
}
