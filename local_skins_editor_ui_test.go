package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

func localSkinsCustomValues(slot core.SkinSlotDef) map[string]string {
	values := map[string]string{}
	for _, field := range slot.Fields {
		switch field {
		case "def":
			values[field] = "600"
		case "paint":
			values[field] = "12"
		case "wear":
			values[field] = "0.25"
		case "seed":
			values[field] = "34"
		case "stattrak":
			values[field] = "5"
		case "nametag":
			values[field] = "name-" + slot.ID
		case "souvenir":
			values[field] = "true"
		case "hash":
			values[field] = "hash-" + slot.ID
		case "style":
			values[field] = "2"
		case "tint":
			values[field] = "3"
		case "charges":
			values[field] = "4"
		case "musicId":
			values[field] = "6"
		case "petId":
			values[field] = "6"
		case "uid":
			values[field] = "7"
		case "upgradeLevel":
			values[field] = "8"
		case "stickers":
			values[field] = `[{"def":1,"slot":0}]`
		case "keychains":
			values[field] = `[{"def":2,"slot":0,"seed":0}]`
		}
	}
	return values
}

func setLocalSkinsFields(t *testing.T, a *App, slot core.SkinSlotDef, values map[string]string) {
	t.Helper()
	for _, field := range slot.Fields {
		value, ok := values[field]
		if !ok {
			t.Fatalf("missing test value for slot %q field %q", slot.ID, field)
		}
		sig := a.localSkinsFieldValue(a.localSkinsFieldLabel(field))
		if sig == nil {
			t.Fatalf("slot %q field %q has no editor signal", slot.ID, field)
		}
		sig.Set(value)
	}
}

func TestLocalSkinsPresetSavesEverySupportedSlot(t *testing.T) {
	const id = "76561198000000001"
	csgo, _ := localSkinsFixture(t, singleAccountLogin(id))
	a, tt := localSkinsTestApp(t, csgo)
	openLocalSkins(t, a, tt)
	for _, slot := range core.SupportedSkinSlots {
		preset := core.SkinPresetsForSlot(slot.ID)[0]
		a.localSkinsSlot.Set(slot.ID)
		a.onLocalSkinsSlotChange()
		if slot.Kind == core.SkinSlotKindTeam && preset.Team == "2" {
			a.localSkinsTeam.Set(1)
			a.onLocalSkinsTeamChange()
		}
		a.localSkinsPreset.Set(preset.ID)
		a.loadLocalSkinsPresetForm()
		tt.Frame()
		if err := localSkinsClickSave(t, a, tt); err != nil {
			t.Fatalf("save preset %q: %v", preset.ID, err)
		}
		tt.Frame()
		if !tt.HasText(a.T("skins.saved")) {
			t.Fatalf("saved notice missing for %q: %v", preset.ID, tt.Texts())
		}
		store, err := core.LoadSkinStore(a.stateDir())
		if err != nil {
			t.Fatal(err)
		}
		inventory := store.Records[id]
		if slot.Kind == core.SkinSlotKindLoadout {
			def, ok := core.GetSkinLoadoutDef(inventory, preset.Team, preset.Key)
			if !ok || preset.Item.Def == nil || def != *preset.Item.Def {
				t.Fatalf("slot %q loadout = %d, %v", slot.ID, def, ok)
			}
			continue
		}
		key := ""
		switch slot.Kind {
		case core.SkinSlotKindTeam:
			key = preset.Team
		case core.SkinSlotKindWeapon:
			key = preset.Key
		}
		item, ok := core.GetSkinSlotItem(inventory, slot.ID, key)
		if !ok || item.Def == nil || preset.Item.Def == nil || *item.Def != *preset.Item.Def {
			t.Fatalf("slot %q preset item = %+v, %v", slot.ID, item, ok)
		}
	}
	store, err := core.LoadSkinStore(a.stateDir())
	if err != nil {
		t.Fatal(err)
	}
	projection, err := core.ProjectSkinInventory(store)
	if err != nil {
		t.Fatal(err)
	}
	var document map[string]core.SkinInventory
	if err := json.Unmarshal(projection.JSON, &document); err != nil {
		t.Fatal(err)
	}
	if projection.ActiveSteamID != id || len(document) != 1 {
		t.Fatalf("projection = %q, %d entries", projection.ActiveSteamID, len(document))
	}
	if _, ok := document[id]; !ok {
		t.Fatalf("active entry missing: %s", projection.JSON)
	}
}

func TestLocalSkinsCustomFieldsSaveEveryDeclaredSlot(t *testing.T) {
	const id = "76561198000000001"
	csgo, _ := localSkinsFixture(t, singleAccountLogin(id))
	a, tt := localSkinsTestApp(t, csgo)
	openLocalSkins(t, a, tt)
	for _, slot := range core.SupportedSkinSlots {
		a.localSkinsSlot.Set(slot.ID)
		a.onLocalSkinsSlotChange()
		key := ""
		switch slot.Kind {
		case core.SkinSlotKindWeapon:
			key = "600"
			a.localSkinsKey.Set(key)
		case core.SkinSlotKindLoadout:
			key = "5"
			a.localSkinsKey.Set(key)
		case core.SkinSlotKindTeam:
			key = a.localSkinsTeamKey()
		}
		values := localSkinsCustomValues(slot)
		setLocalSkinsFields(t, a, slot, values)
		if slot.Kind == core.SkinSlotKindLoadout {
			a.localSkinsLoadoutText.Set("3 5 600")
		}
		tt.Frame()
		if slot.Kind == core.SkinSlotKindWeapon {
			if _, ok := tt.AccessByRole(ui.RoleTextField, a.T("skins.key")); ok {
				t.Fatalf("slot %q still renders duplicate Item key input: %v", slot.ID, tt.AccessAll())
			}
		}
		if slot.Kind == core.SkinSlotKindLoadout {
			if _, ok := tt.AccessByRole(ui.RoleTextField, a.T("skins.loadoutBatch")); !ok {
				t.Fatalf("slot %q loadout batch input not rendered: %v", slot.ID, tt.AccessAll())
			}
		} else {
			for _, field := range slot.Fields {
				if _, ok := tt.AccessByRole(ui.RoleTextField, a.localSkinsFieldLabel(field)); !ok {
					t.Fatalf("slot %q field %q input not rendered: %v", slot.ID, field, tt.AccessAll())
				}
			}
		}
		if err := localSkinsClickSave(t, a, tt); err != nil {
			t.Fatalf("save custom %q: %v", slot.ID, err)
		}
		tt.Frame()
		if !tt.HasText(a.T("skins.saved")) {
			t.Fatalf("custom slot %q not saved: %v", slot.ID, tt.Texts())
		}
		store, err := core.LoadSkinStore(a.stateDir())
		if err != nil {
			t.Fatal(err)
		}
		inventory := store.Records[id]
		if slot.Kind == core.SkinSlotKindLoadout {
			def, ok := core.GetSkinLoadoutDef(inventory, a.localSkinsTeamKey(), key)
			if !ok || def != 600 {
				t.Fatalf("custom loadout = %d, %v", def, ok)
			}
			continue
		}
		got, ok := core.GetSkinSlotItem(inventory, slot.ID, key)
		if !ok {
			t.Fatalf("custom slot %q item missing", slot.ID)
		}
		def := 600
		paint := 12
		wear := 0.25
		seed := 34
		stattrak := 5
		souvenir := true
		style := 2
		tint := 3
		charges := 4
		musicID := 6
		petID := 6
		uid := 7
		upgradeLevel := 8
		expected := core.SkinInventoryItem{
			Def:          &def,
			Paint:        &paint,
			Wear:         &wear,
			Seed:         &seed,
			Nametag:      "name-" + slot.ID,
			StatTrak:     &stattrak,
			Souvenir:     &souvenir,
			Hash:         "hash-" + slot.ID,
			Style:        &style,
			Tint:         &tint,
			Charges:      &charges,
			MusicID:      &musicID,
			PetID:        &petID,
			UID:          &uid,
			UpgradeLevel: &upgradeLevel,
			Stickers:     []core.SkinStickerItem{{Def: 1, Slot: 0}},
			Keychains:    []core.SkinKeychainItem{{Def: 2, Slot: 0, Seed: 0}},
		}
		scopeExpected(slot, &expected)
		if !reflect.DeepEqual(got, expected) {
			t.Fatalf("slot %q custom item = %+v, want %+v", slot.ID, got, expected)
		}
	}
}

func scopeExpected(slot core.SkinSlotDef, item *core.SkinInventoryItem) {
	allowed := map[string]bool{}
	for _, field := range slot.Fields {
		allowed[field] = true
	}
	if !allowed["paint"] {
		item.Paint = nil
	}
	if !allowed["wear"] {
		item.Wear = nil
	}
	if !allowed["seed"] {
		item.Seed = nil
	}
	if !allowed["stattrak"] {
		item.StatTrak = nil
	}
	if !allowed["nametag"] {
		item.Nametag = ""
	}
	if !allowed["souvenir"] {
		item.Souvenir = nil
	}
	if !allowed["hash"] {
		item.Hash = ""
	}
	if !allowed["style"] {
		item.Style = nil
	}
	if !allowed["tint"] {
		item.Tint = nil
	}
	if !allowed["charges"] {
		item.Charges = nil
	}
	if !allowed["musicId"] {
		item.MusicID = nil
	}
	if !allowed["petId"] {
		item.PetID = nil
	}
	if !allowed["uid"] {
		item.UID = nil
	}
	if !allowed["upgradeLevel"] {
		item.UpgradeLevel = nil
	}
	if !allowed["stickers"] {
		item.Stickers = nil
	}
	if !allowed["keychains"] {
		item.Keychains = nil
	}
}

func TestLocalSkinsValidationRejectsIncompleteAndMalformedFields(t *testing.T) {
	const id = "76561198000000001"
	csgo, _ := localSkinsFixture(t, singleAccountLogin(id))
	a, tt := localSkinsTestApp(t, csgo)
	openLocalSkins(t, a, tt)
	a.localSkinsSlot.Set(core.SkinSlotCollectible)
	a.onLocalSkinsSlotChange()
	tt.Frame()
	if err := localSkinsClickSave(t, a, tt); err != nil {
		t.Fatalf("save missing def: %v", err)
	}
	tt.Frame()
	if !tt.HasText(a.T("skins.errorDef")) {
		t.Fatalf("missing def error: %v", tt.Texts())
	}
	if _, err := os.Stat(core.SkinStorePath(a.stateDir())); !os.IsNotExist(err) {
		t.Fatalf("invalid save created store: %v", err)
	}
	a.localSkinsDef.Set("874")
	a.localSkinsWear.Set("2")
	tt.Frame()
	if err := localSkinsClickSave(t, a, tt); err != nil {
		t.Fatalf("save invalid wear: %v", err)
	}
	tt.Frame()
	if !tt.HasText(a.T("skins.errorWear")) {
		t.Fatalf("invalid wear error: %v", tt.Texts())
	}
	a.localSkinsSlot.Set(core.SkinSlotKnives)
	a.onLocalSkinsSlotChange()
	a.localSkinsDef.Set("507")
	a.localSkinsStickers.Set("{bad")
	tt.Frame()
	if err := localSkinsClickSave(t, a, tt); err != nil {
		t.Fatalf("save invalid stickers: %v", err)
	}
	tt.Frame()
	if !tt.HasText(a.T("skins.errorStickers")) {
		t.Fatalf("invalid stickers error: %v", tt.Texts())
	}
	a.localSkinsSlot.Set(core.SkinSlotPet)
	a.onLocalSkinsSlotChange()
	a.localSkinsDef.Set("1")
	a.localSkinsPetID.Set("0")
	tt.Frame()
	if err := localSkinsClickSave(t, a, tt); err != nil {
		t.Fatalf("save invalid pet: %v", err)
	}
	tt.Frame()
	if !tt.HasText(a.T("skins.errorPetID")) {
		t.Fatalf("invalid pet error: %v", tt.Texts())
	}
	if _, err := os.Stat(core.SkinStorePath(a.stateDir())); !os.IsNotExist(err) {
		t.Fatalf("invalid saves created store: %v", err)
	}
}

func TestLocalSkinsSelectionSwitchesProjectionAndPersists(t *testing.T) {
	const first = "76561198000000001"
	const second = "76561198000000002"
	login := `"users"
{
	"` + first + `"
	{
		"MostRecent" "1"
	}
	"` + second + `"
	{
		"MostRecent" "0"
	}
}`
	csgo, _ := localSkinsFixture(t, login)
	a, tt := localSkinsTestApp(t, csgo)
	openLocalSkins(t, a, tt)
	a.selectLocalSkinsAccount(first)
	tt.Frame()
	fillLocalSkinsKnife(t, a, "507", "1234", "0.05", "321", "first knife", "12")
	tt.Frame()
	if err := localSkinsClickSave(t, a, tt); err != nil {
		t.Fatalf("save first: %v", err)
	}
	tt.Frame()
	a.selectLocalSkinsAccount(second)
	tt.Frame()
	a.localSkinsSlot.Set(core.SkinSlotCTWeapons)
	a.onLocalSkinsSlotChange()
	a.localSkinsKey.Set("60")
	a.localSkinsDef.Set("60")
	a.localSkinsPaint.Set("653")
	tt.Frame()
	if err := localSkinsClickSave(t, a, tt); err != nil {
		t.Fatalf("save second: %v", err)
	}
	tt.Frame()
	projSecond, err := core.ProjectSkinInventory(a.localSkinsStore.Peek())
	if err != nil {
		t.Fatal(err)
	}
	if projSecond.ActiveSteamID != second || len(projSecond.Entry) != 1 {
		t.Fatalf("second projection = %+v", projSecond)
	}
	var doc map[string]core.SkinInventory
	if err := json.Unmarshal(projSecond.JSON, &doc); err != nil {
		t.Fatal(err)
	}
	if _, ok := doc[first]; ok {
		t.Fatalf("first entry present while second selected: %s", projSecond.JSON)
	}
	if item := doc[second].CTWeapons["60"]; item.Def == nil || *item.Def != 60 || item.Paint == nil || *item.Paint != 653 {
		t.Fatalf("second inventory = %+v", item)
	}
	a.selectLocalSkinsAccount(first)
	tt.Frame()
	projFirst, err := core.ProjectSkinInventory(a.localSkinsStore.Peek())
	if err != nil {
		t.Fatal(err)
	}
	if projFirst.ActiveSteamID != first || bytes.Equal(projFirst.JSON, projSecond.JSON) {
		t.Fatalf("first projection did not switch: %+v", projFirst)
	}
	doc = map[string]core.SkinInventory{}
	if err := json.Unmarshal(projFirst.JSON, &doc); err != nil {
		t.Fatal(err)
	}
	if _, ok := doc[second]; ok {
		t.Fatalf("second entry present while first selected: %s", projFirst.JSON)
	}
	if item := doc[first].Knives["3"]; item.Def == nil || *item.Def != 507 || item.Nametag != "first knife" {
		t.Fatalf("first inventory = %+v", item)
	}
	a2 := newApp(a.cfgPath, a.cfg)
	a2.refresh(true)
	if a2.localSkinsSelection.Peek().Selected != first {
		t.Fatalf("selection after restart = %+v", a2.localSkinsSelection.Peek())
	}
	reloaded, err := core.LoadSkinStore(a2.stateDir())
	if err != nil {
		t.Fatal(err)
	}
	if len(reloaded.Records) != 2 {
		t.Fatalf("records after restart = %d", len(reloaded.Records))
	}
	projReloaded, err := core.ProjectSkinInventory(reloaded)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(projReloaded.JSON, projFirst.JSON) {
		t.Fatalf("projection changed after restart:\n%s\n%s", projReloaded.JSON, projFirst.JSON)
	}
}

func TestLocalSkinsSaveLeavesModeAndGameFilesUntouched(t *testing.T) {
	const id = "76561198000000001"
	csgo, loginPath := localSkinsFixture(t, singleAccountLogin(id))
	pluginFile := filepath.Join(csgo, "addons", "counterstrikesharp", "configs", "plugins", "InventorySimulator", "inventories.json")
	if err := os.MkdirAll(filepath.Dir(pluginFile), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(pluginFile, []byte("plugin sentinel"), 0o644); err != nil {
		t.Fatal(err)
	}
	a, tt := localSkinsTestApp(t, csgo)
	openLocalSkins(t, a, tt)
	for _, enabled := range []bool{false, true} {
		manifest := core.ComponentManifest{
			SchemaVersion: core.ComponentManifestVersion,
			Component:     core.LocalSkinPluginComponentID,
			Platform:      "linux",
			Version:       "3.8.4",
			PayloadSHA256: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
			Enabled:       enabled,
		}
		if err := core.SaveComponentManifest(a.stateDir(), manifest); err != nil {
			t.Fatal(err)
		}
		manifestPath := core.ComponentManifestPath(a.stateDir(), core.LocalSkinPluginComponentID)
		manifestBefore, err := os.ReadFile(manifestPath)
		if err != nil {
			t.Fatal(err)
		}
		for _, current := range []string{"online", "bot"} {
			mode := a.mode.Peek()
			mode.Current = current
			mode.OnlinePresent = current == "online"
			mode.BotsPresent = current == "bot"
			mode.CS2Running = false
			a.mode.Set(mode)
			fillLocalSkinsKnife(t, a, "507", "1234", "0.05", "321", "mode "+current, "12")
			tt.Frame()
			if err := localSkinsClickSave(t, a, tt); err != nil {
				t.Fatalf("save in %s enabled=%v: %v", current, enabled, err)
			}
			tt.Frame()
			if got := a.mode.Peek(); got.Current != current || got.OnlinePresent != (current == "online") || got.BotsPresent != (current == "bot") {
				t.Fatalf("mode changed while saving in %s enabled=%v: %+v", current, enabled, got)
			}
			if got, _ := os.ReadFile(filepath.Join(csgo, "gameinfo.gi")); string(got) != "Game\tcsgo\n" {
				t.Fatalf("gameinfo changed in %s enabled=%v: %q", current, enabled, got)
			}
			if got, _ := os.ReadFile(loginPath); string(got) != singleAccountLogin(id) {
				t.Fatalf("loginusers changed in %s enabled=%v: %q", current, enabled, got)
			}
			if got, _ := os.ReadFile(pluginFile); string(got) != "plugin sentinel" {
				t.Fatalf("plugin inventory changed in %s enabled=%v: %q", current, enabled, got)
			}
			if got, err := os.ReadFile(filepath.Join(csgo, "cfg", "bot_randomizer.cfg")); err == nil && len(got) != 0 {
				t.Fatalf("game cfg changed in %s enabled=%v: %q", current, enabled, got)
			}
		}
		manifestAfter, err := os.ReadFile(manifestPath)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(manifestBefore, manifestAfter) {
			t.Fatalf("manifest changed while saving enabled=%v", enabled)
		}
	}
}

func TestLocalSkinsLoadoutPresetsSelectTheirTeamAndRifleSlot(t *testing.T) {
	const id = "76561198000000001"
	csgo, _ := localSkinsFixture(t, singleAccountLogin(id))
	a, tt := localSkinsTestApp(t, csgo)
	openLocalSkins(t, a, tt)

	a.localSkinsSlot.Set(core.SkinSlotLoadout)
	a.onLocalSkinsSlotChange()
	a.localSkinsTeam.Set(0)
	a.onLocalSkinsTeamChange()
	a.localSkinsPreset.Set("loadout-t-rifle")
	a.loadLocalSkinsPresetForm()
	tt.Frame()
	if a.localSkinsTeam.Peek() != 1 || a.localSkinsKey.Peek() != "15" {
		t.Fatalf("T loadout preset state = team %d key %q", a.localSkinsTeam.Peek(), a.localSkinsKey.Peek())
	}
	if err := localSkinsClickSave(t, a, tt); err != nil {
		t.Fatalf("save T loadout preset: %v", err)
	}
	tt.Frame()
	store, err := core.LoadSkinStore(a.stateDir())
	if err != nil {
		t.Fatal(err)
	}
	if def, ok := core.GetSkinLoadoutDef(store.Records[id], "2", "15"); !ok || def != 7 {
		t.Fatalf("T loadout = %d, %v", def, ok)
	}
	if _, ok := core.GetSkinLoadoutDef(store.Records[id], "3", "15"); ok {
		t.Fatalf("T preset wrote CT loadout: %+v", store.Records[id].Loadout)
	}

	a.localSkinsTeam.Set(1)
	a.onLocalSkinsTeamChange()
	a.localSkinsPreset.Set("custom")
	a.loadLocalSkinsSlotForm()
	a.localSkinsPreset.Set("loadout-ct-rifle")
	a.loadLocalSkinsPresetForm()
	tt.Frame()
	if a.localSkinsTeam.Peek() != 0 || a.localSkinsKey.Peek() != "15" {
		t.Fatalf("CT loadout preset state = team %d key %q", a.localSkinsTeam.Peek(), a.localSkinsKey.Peek())
	}
	if err := localSkinsClickSave(t, a, tt); err != nil {
		t.Fatalf("save CT loadout preset: %v", err)
	}
	tt.Frame()
	store, err = core.LoadSkinStore(a.stateDir())
	if err != nil {
		t.Fatal(err)
	}
	if def, ok := core.GetSkinLoadoutDef(store.Records[id], "3", "15"); !ok || def != 60 {
		t.Fatalf("CT loadout = %d, %v", def, ok)
	}
	if def, ok := core.GetSkinLoadoutDef(store.Records[id], "2", "15"); !ok || def != 7 {
		t.Fatalf("T loadout changed after CT save = %d, %v", def, ok)
	}
}
