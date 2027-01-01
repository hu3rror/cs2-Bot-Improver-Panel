package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

func localSkinsSelectSlot(t *testing.T, a *App, tt *ui.Tester, slotID string) {
	t.Helper()
	button, ok := tt.AccessByRole(ui.RolePopUpButton, a.T("skins.slot"))
	if !ok {
		t.Fatalf("slot dropdown missing: %v", tt.AccessAll())
	}
	tt.ClickAt(button.Bounds.Center())
	tt.Frame()
	label := a.T("skins.slot." + slotID)
	item, ok := tt.AccessByRole(ui.RoleListItem, label)
	if !ok {
		t.Fatalf("slot option %q missing: %v", label, tt.AccessAll())
	}
	tt.ClickAt(item.Bounds.Center())
	tt.Frame()
}

func localSkinsSelectSavedItem(t *testing.T, a *App, tt *ui.Tester, key string) {
	t.Helper()
	button, ok := tt.AccessByRole(ui.RolePopUpButton, a.T("skins.savedItem"))
	if !ok {
		t.Fatalf("saved item dropdown missing: %v", tt.AccessAll())
	}
	tt.ClickAt(button.Bounds.Center())
	tt.Frame()
	item, ok := tt.AccessByRole(ui.RoleListItem, key)
	if !ok {
		t.Fatalf("saved item option %q missing: %v", key, tt.AccessAll())
	}
	tt.ClickAt(item.Bounds.Center())
	tt.Frame()
}

func writeLocalSkinsRawStore(t *testing.T, a *App, raw string) string {
	t.Helper()
	path := core.SkinStorePath(a.stateDir())
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(raw), 0o644); err != nil {
		t.Fatal(err)
	}
	a.refresh(true)
	return path
}

func clickLocalSkinsEditorButton(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	bounds := tt.Image().Bounds()
	tt.Scroll(ui.Point{X: float32(bounds.Dx()) / 2, Y: float32(bounds.Dy()) / 2}, 0, 10000)
	tt.Frame()
	clickAccessButton(t, tt, label)
}

func TestLocalSkinsLoadoutBatchUISavesEntriesAndRejectsInvalidLines(t *testing.T) {
	const id = "76561198000000001"
	csgo, _ := localSkinsFixture(t, singleAccountLogin(id))
	a, tt := localSkinsTestApp(t, csgo)
	openLocalSkins(t, a, tt)
	localSkinsSelectSlot(t, a, tt, core.SkinSlotLoadout)
	if _, ok := tt.AccessByRole(ui.RoleTextField, a.T("skins.loadoutBatch")); !ok {
		t.Fatalf("loadout batch field missing: %v", tt.AccessAll())
	}
	batch := "3 1 60\n3 2 61\n3 3 62\n3 4 63\n3 5 64\n2 1 7\n2 2 8\n2 3 9\n2 4 10\n2 5 11"
	a.localSkinsLoadoutText.Set(batch)
	tt.Frame()
	if err := localSkinsClickSave(t, a, tt); err != nil {
		t.Fatalf("save batch loadout: %v", err)
	}
	tt.Frame()
	if !tt.HasText(a.T("skins.saved")) {
		t.Fatalf("batch save notice missing: %v", tt.Texts())
	}
	store, err := core.LoadSkinStore(a.stateDir())
	if err != nil {
		t.Fatal(err)
	}
	inventory := store.Records[id]
	for slot, def := range map[string]int{"1": 60, "2": 61, "3": 62, "4": 63, "5": 64} {
		got, ok := core.GetSkinLoadoutDef(inventory, "3", slot)
		if !ok || got != def {
			t.Fatalf("CT loadout slot %s = %d, %v", slot, got, ok)
		}
	}
	for slot, def := range map[string]int{"1": 7, "2": 8, "3": 9, "4": 10, "5": 11} {
		got, ok := core.GetSkinLoadoutDef(inventory, "2", slot)
		if !ok || got != def {
			t.Fatalf("T loadout slot %s = %d, %v", slot, got, ok)
		}
	}

	a.localSkinsLoadoutText.Set("4 1 60")
	tt.Frame()
	if err := localSkinsClickSave(t, a, tt); err != nil {
		t.Fatalf("save invalid batch: %v", err)
	}
	tt.Frame()
	if !tt.HasText(a.Tf("skins.errorLoadoutLine", map[string]string{"line": "1"})) {
		t.Fatalf("invalid batch error missing: %v", tt.Texts())
	}
	resaved, err := core.LoadSkinStore(a.stateDir())
	if err != nil {
		t.Fatal(err)
	}
	if def, ok := core.GetSkinLoadoutDef(resaved.Records[id], "3", "1"); !ok || def != 60 {
		t.Fatalf("invalid batch changed stored loadout: %d, %v", def, ok)
	}
	if def, ok := core.GetSkinLoadoutDef(resaved.Records[id], "2", "1"); !ok || def != 7 {
		t.Fatalf("invalid batch changed stored T loadout: %d, %v", def, ok)
	}
}

func TestLocalSkinsLoadoutBatchPreservesUnknownFields(t *testing.T) {
	const id = "76561198000000001"
	csgo, _ := localSkinsFixture(t, singleAccountLogin(id))
	a, tt := localSkinsTestApp(t, csgo)
	raw := fmt.Sprintf(`{
  "schema_version": 1,
  "selected_steam_id": %q,
  "storeFuture": {"keep": true},
  "records": {
    %q: {
      "recordFuture": "keep",
      "loadout": {"3": {"1": 60}}
    }
  }
}`, id, id)
	storePath := writeLocalSkinsRawStore(t, a, raw)
	openLocalSkins(t, a, tt)
	localSkinsSelectSlot(t, a, tt, core.SkinSlotLoadout)
	a.localSkinsLoadoutText.Set("3 1 60\n2 2 8")
	tt.Frame()
	if err := localSkinsClickSave(t, a, tt); err != nil {
		t.Fatalf("save loadout over unknown fields: %v", err)
	}
	tt.Frame()
	saved, err := os.ReadFile(storePath)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(saved, &doc); err != nil {
		t.Fatalf("saved JSON invalid: %v\n%s", err, saved)
	}
	if doc["storeFuture"].(map[string]any)["keep"] != true {
		t.Fatalf("store unknown field lost: %s", saved)
	}
	record := doc["records"].(map[string]any)[id].(map[string]any)
	if record["recordFuture"] != "keep" {
		t.Fatalf("record unknown field lost: %s", saved)
	}
	loadout := record["loadout"].(map[string]any)
	if loadout["2"].(map[string]any)["2"] != float64(8) || loadout["3"].(map[string]any)["1"] != float64(60) {
		t.Fatalf("loadout not saved: %s", saved)
	}
}

func TestLocalSkinsCopyTeamRecordPreservesFullDataAndFeedback(t *testing.T) {
	const id = "76561198000000001"
	csgo, _ := localSkinsFixture(t, singleAccountLogin(id))
	a, tt := localSkinsTestApp(t, csgo)
	raw := fmt.Sprintf(`{
  "schema_version": 1,
  "selected_steam_id": %q,
  "storeFuture": {"keep": true},
  "records": {
    %q: {
      "recordFuture": "keep",
      "knives": {
        "3": {
          "def": 507,
          "paint": 415,
          "wear": 0.08,
          "seed": 321,
          "futureItem": {"nested": "keep"},
          "stickers": [{"def": 1, "slot": 0, "stickerFuture": "keep"}],
          "keychains": [{"def": 2, "seed": 4, "slot": 0, "keychainFuture": "keep"}]
        }
      }
    }
  }
}`, id, id)
	storePath := writeLocalSkinsRawStore(t, a, raw)
	openLocalSkins(t, a, tt)
	localSkinsSelectSlot(t, a, tt, core.SkinSlotKnives)
	copyToT := a.Tf("skins.copyTo", map[string]string{"team": a.localSkinsTeamLabel("2")})
	clickLocalSkinsEditorButton(t, tt, copyToT)
	if !tt.HasText(a.Tf("skins.copyDone", map[string]string{"from": a.localSkinsTeamLabel("3"), "to": a.localSkinsTeamLabel("2")})) {
		t.Fatalf("copy success feedback missing: %v", tt.Texts())
	}
	saved, err := os.ReadFile(storePath)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(saved, &doc); err != nil {
		t.Fatalf("saved JSON invalid: %v\n%s", err, saved)
	}
	if doc["storeFuture"].(map[string]any)["keep"] != true {
		t.Fatalf("store unknown field lost after copy: %s", saved)
	}
	record := doc["records"].(map[string]any)[id].(map[string]any)
	if record["recordFuture"] != "keep" {
		t.Fatalf("record unknown field lost after copy: %s", saved)
	}
	knives := record["knives"].(map[string]any)
	source := knives["3"].(map[string]any)
	target := knives["2"].(map[string]any)
	if target["def"] != float64(507) || target["paint"] != float64(415) || target["wear"] != 0.08 || target["seed"] != float64(321) {
		t.Fatalf("copied gloves known fields = %#v", target)
	}
	if target["futureItem"].(map[string]any)["nested"] != "keep" {
		t.Fatalf("copied item lost unknown fields: %s", saved)
	}
	if target["stickers"].([]any)[0].(map[string]any)["stickerFuture"] != "keep" {
		t.Fatalf("copied sticker lost unknown fields: %s", saved)
	}
	if target["keychains"].([]any)[0].(map[string]any)["keychainFuture"] != "keep" {
		t.Fatalf("copied keychain lost unknown fields: %s", saved)
	}
	if fmt.Sprint(source) != fmt.Sprint(target) {
		t.Fatalf("copied item differs from source:\nsource=%#v\ntarget=%#v", source, target)
	}

	a.localSkinsPaint.Set("416")
	tt.Frame()
	if err := localSkinsClickSave(t, a, tt); err != nil {
		t.Fatalf("save changed source gloves: %v", err)
	}
	tt.Frame()
	clickLocalSkinsEditorButton(t, tt, copyToT)
	if !tt.HasText(a.Tf("skins.copyReplaced", map[string]string{"from": a.localSkinsTeamLabel("3"), "to": a.localSkinsTeamLabel("2")})) {
		t.Fatalf("copy replacement feedback missing: %v", tt.Texts())
	}
	store, err := core.LoadSkinStore(a.stateDir())
	if err != nil {
		t.Fatal(err)
	}
	if item, ok := core.GetSkinSlotItem(store.Records[id], core.SkinSlotKnives, "2"); !ok || item.Paint == nil || *item.Paint != 416 {
		t.Fatalf("replaced gloves = %+v, %v", item, ok)
	}
	if item, ok := core.GetSkinSlotItem(store.Records[id], core.SkinSlotKnives, "3"); !ok || item.Paint == nil || *item.Paint != 416 {
		t.Fatalf("source gloves changed on copy = %+v, %v", item, ok)
	}

	localSkinsSelectSlot(t, a, tt, core.SkinSlotAgents)
	clickLocalSkinsEditorButton(t, tt, copyToT)
	if !tt.HasText(a.Tf("skins.copyMissing", map[string]string{"team": a.localSkinsTeamLabel("3")})) {
		t.Fatalf("missing source feedback missing: %v", tt.Texts())
	}
}

func TestLocalSkinsWeaponMultipleRecordsLoadAndSaveByDefinition(t *testing.T) {
	const id = "76561198000000001"
	csgo, _ := localSkinsFixture(t, singleAccountLogin(id))
	a, tt := localSkinsTestApp(t, csgo)
	raw := fmt.Sprintf(`{
  "schema_version": 1,
  "selected_steam_id": %q,
  "records": {
    %q: {
      "ctWeapons": {
        "60": {"def": 60, "paint": 653, "futureItem": "keep"},
        "9": {"def": 9, "paint": 344}
      }
    }
  }
}`, id, id)
	writeLocalSkinsRawStore(t, a, raw)
	openLocalSkins(t, a, tt)
	localSkinsSelectSlot(t, a, tt, core.SkinSlotCTWeapons)
	if _, ok := tt.AccessByRole(ui.RoleTextField, a.T("skins.key")); ok {
		t.Fatalf("duplicate Item key input still rendered: %v", tt.AccessAll())
	}
	if a.localSkinsDef.Peek() != "9" || a.localSkinsPaint.Peek() != "344" {
		t.Fatalf("first saved weapon form = def %q paint %q", a.localSkinsDef.Peek(), a.localSkinsPaint.Peek())
	}
	localSkinsSelectSavedItem(t, a, tt, "60")
	if a.localSkinsDef.Peek() != "60" || a.localSkinsPaint.Peek() != "653" {
		t.Fatalf("selected saved weapon form = def %q paint %q", a.localSkinsDef.Peek(), a.localSkinsPaint.Peek())
	}
	a.localSkinsPaint.Set("700")
	a.localSkinsWear.Set("0.05")
	tt.Frame()
	if err := localSkinsClickSave(t, a, tt); err != nil {
		t.Fatalf("save edited weapon 60: %v", err)
	}
	tt.Frame()
	store, err := core.LoadSkinStore(a.stateDir())
	if err != nil {
		t.Fatal(err)
	}
	item60, ok := core.GetSkinSlotItem(store.Records[id], core.SkinSlotCTWeapons, "60")
	if !ok || item60.Def == nil || *item60.Def != 60 || item60.Paint == nil || *item60.Paint != 700 || item60.Wear == nil || *item60.Wear != 0.05 {
		t.Fatalf("saved weapon 60 = %+v, %v", item60, ok)
	}
	item9, ok := core.GetSkinSlotItem(store.Records[id], core.SkinSlotCTWeapons, "9")
	if !ok || item9.Def == nil || *item9.Def != 9 || item9.Paint == nil || *item9.Paint != 344 {
		t.Fatalf("weapon 9 changed while editing 60 = %+v, %v", item9, ok)
	}
	item60Bytes, err := json.Marshal(item60)
	if err != nil {
		t.Fatal(err)
	}
	var item60Doc map[string]any
	if err := json.Unmarshal(item60Bytes, &item60Doc); err != nil {
		t.Fatal(err)
	}
	if item60Doc["futureItem"] != "keep" {
		t.Fatalf("saved weapon 60 lost unknown field: %s", item60Bytes)
	}

	localSkinsSelectSavedItem(t, a, tt, "9")
	if a.localSkinsDef.Peek() != "9" || a.localSkinsPaint.Peek() != "344" {
		t.Fatalf("second saved weapon form = def %q paint %q", a.localSkinsDef.Peek(), a.localSkinsPaint.Peek())
	}
	a.localSkinsDef.Set("60")
	tt.Frame()
	if err := localSkinsClickSave(t, a, tt); err != nil {
		t.Fatalf("save conflicting weapon: %v", err)
	}
	tt.Frame()
	if !tt.HasText(a.Tf("skins.errorKeyExists", map[string]string{"def": "60"})) {
		t.Fatalf("conflicting def error missing: %v", tt.Texts())
	}
	store, err = core.LoadSkinStore(a.stateDir())
	if err != nil {
		t.Fatal(err)
	}
	item9, ok = core.GetSkinSlotItem(store.Records[id], core.SkinSlotCTWeapons, "9")
	if !ok || item9.Def == nil || *item9.Def != 9 || item9.Paint == nil || *item9.Paint != 344 {
		t.Fatalf("conflicting save changed weapon 9 = %+v, %v", item9, ok)
	}
	item60, ok = core.GetSkinSlotItem(store.Records[id], core.SkinSlotCTWeapons, "60")
	if !ok || item60.Paint == nil || *item60.Paint != 700 {
		t.Fatalf("conflicting save changed weapon 60 = %+v, %v", item60, ok)
	}
}

func TestLocalSkinsAdvancedFieldsCollapseKeepsGeneratedFieldsAccessible(t *testing.T) {
	const id = "76561198000000001"
	csgo, _ := localSkinsFixture(t, singleAccountLogin(id))
	a, tt := localSkinsTestApp(t, csgo)
	openLocalSkins(t, a, tt)
	localSkinsSelectSlot(t, a, tt, core.SkinSlotPet)
	for _, label := range []string{a.T("skins.nametag"), a.T("skins.style"), a.T("skins.uid"), a.T("skins.hash")} {
		if _, ok := tt.AccessByRole(ui.RoleTextField, label); !ok {
			t.Fatalf("pet field %q missing before collapse: %v", label, tt.AccessAll())
		}
	}
	clickAccessRole(t, tt, ui.RoleDisclosure, a.T("skins.advancedFields"))
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTextField, a.T("skins.style")); ok {
		t.Fatalf("advanced pet field visible after collapse: %v", tt.AccessAll())
	}
	if _, ok := tt.AccessByRole(ui.RoleTextField, a.T("skins.nametag")); !ok {
		t.Fatalf("basic pet nametag hidden after collapse: %v", tt.AccessAll())
	}
	clickAccessRole(t, tt, ui.RoleDisclosure, a.T("skins.advancedFields"))
	tt.Frame()
	for _, label := range []string{a.T("skins.style"), a.T("skins.uid"), a.T("skins.hash")} {
		if _, ok := tt.AccessByRole(ui.RoleTextField, label); !ok {
			t.Fatalf("pet field %q missing after expand: %v", label, tt.AccessAll())
		}
	}
}
