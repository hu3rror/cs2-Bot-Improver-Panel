package core

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestSkinLoadoutBatchParsesAndAppliesEntries(t *testing.T) {
	inventory := NormalizeSkinInventory(SkinInventory{})
	raw := "\n 3 1 60\n2 5 7\n\t3 255 65535 \n"
	if err := ApplySkinLoadoutBatch(&inventory, raw); err != nil {
		t.Fatalf("apply batch: %v", err)
	}
	if def, ok := GetSkinLoadoutDef(inventory, "3", "1"); !ok || def != 60 {
		t.Fatalf("CT slot 1 = %d, %v", def, ok)
	}
	if def, ok := GetSkinLoadoutDef(inventory, "2", "5"); !ok || def != 7 {
		t.Fatalf("T slot 5 = %d, %v", def, ok)
	}
	if def, ok := GetSkinLoadoutDef(inventory, "3", "255"); !ok || def != 65535 {
		t.Fatalf("CT slot 255 = %d, %v", def, ok)
	}
	if _, ok := GetSkinLoadoutDef(inventory, "2", "1"); ok {
		t.Fatalf("unexpected T slot 1: %+v", inventory.Loadout)
	}
}

func TestSkinLoadoutBatchRejectsInvalidLinesWithoutMutation(t *testing.T) {
	cases := []struct {
		name  string
		raw   string
		line  int
		field string
	}{
		{"team", "3 1 60\n4 2 7", 2, "team"},
		{"slot", "3 1 60\n3 256 7", 2, "slot"},
		{"slot-negative", "3 -1 7", 1, "slot"},
		{"def", "3 1 60\n3 2 0", 2, "def"},
		{"def-large", "3 1 65536", 1, "def"},
		{"format", "3 1", 1, "format"},
		{"empty", " \n\t", 0, "format"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			inventory := NormalizeSkinInventory(SkinInventory{})
			if err := SetSkinLoadoutDef(&inventory, "3", "14", 60); err != nil {
				t.Fatal(err)
			}
			err := ApplySkinLoadoutBatch(&inventory, tc.raw)
			var parseErr *SkinLoadoutParseError
			if !errors.As(err, &parseErr) {
				t.Fatalf("error = %#v, want SkinLoadoutParseError", err)
			}
			if parseErr.Line != tc.line || parseErr.Field != tc.field {
				t.Fatalf("parse error = line %d field %q, want line %d field %q", parseErr.Line, parseErr.Field, tc.line, tc.field)
			}
			if def, ok := GetSkinLoadoutDef(inventory, "3", "14"); !ok || def != 60 {
				t.Fatalf("existing loadout changed after invalid batch: %d, %v", def, ok)
			}
			if len(inventory.Loadout["3"]) != 1 || len(inventory.Loadout["2"]) != 0 {
				t.Fatalf("invalid batch mutated loadout: %+v", inventory.Loadout)
			}
		})
	}
}

func TestCopySkinTeamItemPreservesFullDataAndUnknownFields(t *testing.T) {
	raw := `{
  "inventoryFuture": "keep",
  "agents": {
    "3": {
      "def": 5036,
      "paint": 12,
      "nametag": "source agent",
      "futureItem": {"nested": "keep"},
      "stickers": [{"def": 1, "slot": 0, "stickerFuture": {"nested": "keep"}}],
      "keychains": [{"def": 2, "seed": 4, "slot": 0, "keychainFuture": {"nested": "keep"}}]
    }
  },
  "gloves": {
    "2": {"def": 5032, "paint": 10044},
    "3": {"def": 5030, "paint": 10038, "wear": 0.08}
  },
  "knives": {
    "3": {"def": 507, "paint": 415}
  }
}`
	var inventory SkinInventory
	if err := json.Unmarshal([]byte(raw), &inventory); err != nil {
		t.Fatal(err)
	}
	inventory = NormalizeSkinInventory(inventory)
	if err := ValidateSkinInventory(inventory); err != nil {
		t.Fatal(err)
	}

	replaced, err := CopySkinTeamItem(&inventory, SkinSlotAgents, "3", "2")
	if err != nil {
		t.Fatalf("copy agent: %v", err)
	}
	if replaced {
		t.Fatal("copy agent reported replacing a missing record")
	}
	target, ok := GetSkinSlotItem(inventory, SkinSlotAgents, "2")
	if !ok {
		t.Fatal("copied agent missing")
	}
	source, _ := GetSkinSlotItem(inventory, SkinSlotAgents, "3")
	sourceBytes, err := json.Marshal(source)
	if err != nil {
		t.Fatal(err)
	}
	targetBytes, err := json.Marshal(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(sourceBytes) != string(targetBytes) {
		t.Fatalf("copied agent differs from source:\nsource=%s\ntarget=%s", sourceBytes, targetBytes)
	}
	var targetDoc map[string]any
	if err := json.Unmarshal(targetBytes, &targetDoc); err != nil {
		t.Fatal(err)
	}
	if targetDoc["futureItem"].(map[string]any)["nested"] != "keep" {
		t.Fatalf("copied item lost unknown fields: %s", targetBytes)
	}
	if targetDoc["stickers"].([]any)[0].(map[string]any)["stickerFuture"].(map[string]any)["nested"] != "keep" {
		t.Fatalf("copied sticker lost unknown fields: %s", targetBytes)
	}
	if targetDoc["keychains"].([]any)[0].(map[string]any)["keychainFuture"].(map[string]any)["nested"] != "keep" {
		t.Fatalf("copied keychain lost unknown fields: %s", targetBytes)
	}

	// Mutating the source copy must not mutate the copied destination.
	mutatedSource := inventory.Agents["3"]
	mutatedSource.extra["futureItem"] = json.RawMessage(`{"nested":"changed"}`)
	inventory.Agents["3"] = mutatedSource
	afterMutation, _ := GetSkinSlotItem(inventory, SkinSlotAgents, "2")
	afterBytes, err := json.Marshal(afterMutation)
	if err != nil {
		t.Fatal(err)
	}
	var afterDoc map[string]any
	if err := json.Unmarshal(afterBytes, &afterDoc); err != nil {
		t.Fatal(err)
	}
	if afterDoc["futureItem"].(map[string]any)["nested"] != "keep" {
		t.Fatalf("copied item shares unknown fields with source: %s", afterBytes)
	}

	replaced, err = CopySkinTeamItem(&inventory, SkinSlotGloves, "3", "2")
	if err != nil {
		t.Fatalf("copy gloves: %v", err)
	}
	if !replaced {
		t.Fatal("copy gloves did not report replacing existing record")
	}
	if glove, ok := GetSkinSlotItem(inventory, SkinSlotGloves, "2"); !ok || glove.Paint == nil || *glove.Paint != 10038 {
		t.Fatalf("replaced gloves = %+v, %v", glove, ok)
	}
	if glove, ok := GetSkinSlotItem(inventory, SkinSlotGloves, "3"); !ok || glove.Paint == nil || *glove.Paint != 10038 {
		t.Fatalf("source gloves changed: %+v, %v", glove, ok)
	}
	if replaced, err := CopySkinTeamItem(&inventory, SkinSlotKnives, "3", "2"); err != nil || replaced {
		t.Fatalf("copy knives = replaced %v, err %v", replaced, err)
	}
	if knife, ok := GetSkinSlotItem(inventory, SkinSlotKnives, "2"); !ok || knife.Def == nil || *knife.Def != 507 {
		t.Fatalf("copied knife = %+v, %v", knife, ok)
	}

	empty := NormalizeSkinInventory(SkinInventory{})
	if _, err := CopySkinTeamItem(&empty, SkinSlotAgents, "3", "2"); err == nil {
		t.Fatal("copy from missing source succeeded")
	}
	if _, err := CopySkinTeamItem(&inventory, SkinSlotAgents, "3", "3"); err == nil {
		t.Fatal("copy to same team succeeded")
	}
	if _, err := CopySkinTeamItem(&inventory, SkinSlotCTWeapons, "3", "2"); err == nil {
		t.Fatal("copy on non-team slot succeeded")
	}
	if _, err := CopySkinTeamItem(&inventory, SkinSlotGloves, "4", "2"); err == nil {
		t.Fatal("copy from invalid team succeeded")
	}
}
