package core

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	LocalSkinPluginComponentID = "local-skin-plugin"
	SkinStoreVersion           = 1
	SkinStoreFilename          = "skins.json"
)

var (
	ErrInvalidSteamID64            = errors.New("invalid SteamID64")
	ErrUnsupportedSkinStoreVersion = errors.New("unsupported skin record store version")
	ErrInvalidSkinStore            = errors.New("invalid skin record store")
	ErrInvalidSkinRecord           = errors.New("invalid skin record")
)

type SkinStickerItem struct {
	extra map[string]json.RawMessage `json:"-"`

	Def      int      `json:"def"`
	Rotation *float64 `json:"rotation,omitempty"`
	Schema   *int     `json:"schema,omitempty"`
	Slot     int      `json:"slot"`
	Wear     *float64 `json:"wear,omitempty"`
	X        *float64 `json:"x,omitempty"`
	Y        *float64 `json:"y,omitempty"`
}

type SkinKeychainItem struct {
	extra map[string]json.RawMessage `json:"-"`

	Def       int      `json:"def"`
	Highlight *int     `json:"highlight,omitempty"`
	Seed      int      `json:"seed"`
	Slot      int      `json:"slot"`
	Sticker   *int     `json:"sticker,omitempty"`
	X         *float64 `json:"x,omitempty"`
	Y         *float64 `json:"y,omitempty"`
	Z         *float64 `json:"z,omitempty"`
}

type SkinInventoryItem struct {
	extra map[string]json.RawMessage `json:"-"`

	Charges      *int               `json:"charges,omitempty"`
	Def          *int               `json:"def,omitempty"`
	Hash         string             `json:"hash,omitempty"`
	Keychains    []SkinKeychainItem `json:"keychains,omitempty"`
	MusicID      *int               `json:"musicId,omitempty"`
	Nametag      string             `json:"nametag,omitempty"`
	Paint        *int               `json:"paint,omitempty"`
	PetID        *int               `json:"petId,omitempty"`
	Seed         *int               `json:"seed,omitempty"`
	Souvenir     *bool              `json:"souvenir,omitempty"`
	StatTrak     *int               `json:"stattrak,omitempty"`
	Stickers     []SkinStickerItem  `json:"stickers,omitempty"`
	Style        *int               `json:"style,omitempty"`
	Tint         *int               `json:"tint,omitempty"`
	UID          *int               `json:"uid,omitempty"`
	UpgradeLevel *int               `json:"upgradeLevel,omitempty"`
	Wear         *float64           `json:"wear,omitempty"`
}

type SkinInventory struct {
	extra map[string]json.RawMessage `json:"-"`

	Agents      map[string]SkinInventoryItem `json:"agents"`
	Collectible *SkinInventoryItem           `json:"collectible,omitempty"`
	CTWeapons   map[string]SkinInventoryItem `json:"ctWeapons"`
	Gloves      map[string]SkinInventoryItem `json:"gloves"`
	Graffiti    *SkinInventoryItem           `json:"graffiti,omitempty"`
	Knives      map[string]SkinInventoryItem `json:"knives"`
	Loadout     map[string]map[string]*int   `json:"loadout,omitempty"`
	MusicKit    *SkinInventoryItem           `json:"musicKit,omitempty"`
	Pet         *SkinInventoryItem           `json:"pet,omitempty"`
	TWeapons    map[string]SkinInventoryItem `json:"tWeapons"`
}

type SkinRecordStore struct {
	extra map[string]json.RawMessage `json:"-"`

	SchemaVersion   int                      `json:"schema_version"`
	SelectedSteamID string                   `json:"selected_steam_id,omitempty"`
	ManualSteamID   string                   `json:"manual_steam_id,omitempty"`
	Records         map[string]SkinInventory `json:"records"`
}

func SkinStorePath(stateDir string) string {
	return filepath.Join(stateDir, SkinStoreFilename)
}

func EmptySkinStore() SkinRecordStore {
	return NormalizeSkinStore(SkinRecordStore{
		SchemaVersion: SkinStoreVersion,
		Records:       map[string]SkinInventory{},
	})
}

func NormalizeSkinInventory(inventory SkinInventory) SkinInventory {
	if inventory.Agents == nil {
		inventory.Agents = map[string]SkinInventoryItem{}
	}
	if inventory.CTWeapons == nil {
		inventory.CTWeapons = map[string]SkinInventoryItem{}
	}
	if inventory.Gloves == nil {
		inventory.Gloves = map[string]SkinInventoryItem{}
	}
	if inventory.Knives == nil {
		inventory.Knives = map[string]SkinInventoryItem{}
	}
	if inventory.TWeapons == nil {
		inventory.TWeapons = map[string]SkinInventoryItem{}
	}
	return inventory
}

func NormalizeSkinStore(store SkinRecordStore) SkinRecordStore {
	if store.Records == nil {
		store.Records = map[string]SkinInventory{}
	}
	for id, inventory := range store.Records {
		store.Records[id] = NormalizeSkinInventory(inventory)
	}
	return store
}

func LoadSkinStore(stateDir string) (SkinRecordStore, error) {
	if stateDir == "" {
		return SkinRecordStore{}, errors.New("state directory not set")
	}
	data, err := os.ReadFile(SkinStorePath(stateDir))
	if errors.Is(err, os.ErrNotExist) {
		return EmptySkinStore(), nil
	}
	if err != nil {
		return SkinRecordStore{}, fmt.Errorf("skin record store read: %w", err)
	}
	var store SkinRecordStore
	if err := json.Unmarshal(data, &store); err != nil {
		return SkinRecordStore{}, fmt.Errorf("skin record store parse: %w", err)
	}
	if store.SchemaVersion == 0 {
		store.SchemaVersion = SkinStoreVersion
	}
	if err := ValidateSkinStore(store); err != nil {
		return SkinRecordStore{}, err
	}
	return NormalizeSkinStore(store), nil
}

func SaveSkinStore(stateDir string, store SkinRecordStore) (SkinRecordStore, error) {
	if stateDir == "" {
		return SkinRecordStore{}, errors.New("state directory not set")
	}
	store = NormalizeSkinStore(store)
	if store.SchemaVersion == 0 {
		store.SchemaVersion = SkinStoreVersion
	}
	if err := ValidateSkinStore(store); err != nil {
		return SkinRecordStore{}, err
	}
	data, err := json.MarshalIndent(store, "", "  ")
	if err != nil {
		return SkinRecordStore{}, fmt.Errorf("skin record store encode: %w", err)
	}
	data = append(data, '\n')
	if err := WriteFileAtomic(SkinStorePath(stateDir), data, 0o644); err != nil {
		return SkinRecordStore{}, fmt.Errorf("skin record store write: %w", err)
	}
	return store, nil
}

func SaveSkinStoreForGame(csgo, stateDir string, store SkinRecordStore) (SkinRecordStore, error) {
	store, err := SaveSkinStore(stateDir, store)
	if err != nil {
		return SkinRecordStore{}, err
	}
	if err := syncLocalSkinPluginInventory(csgo, stateDir, store); err != nil {
		return SkinRecordStore{}, fmt.Errorf("local skin plugin inventory write: %w", err)
	}
	return store, nil
}

func mergeSkinRecordImport(store SkinRecordStore, data []byte) (SkinRecordStore, []string, error) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return store, nil, fmt.Errorf("%w: %w", ErrLegacyLocalSkinParse, err)
	}
	if raw == nil {
		return store, nil, fmt.Errorf("%w: expected JSON object", ErrLegacyLocalSkinParse)
	}
	store = NormalizeSkinStore(store)
	if store.SchemaVersion == 0 {
		store.SchemaVersion = SkinStoreVersion
	}
	if store.Records == nil {
		store.Records = map[string]SkinInventory{}
	}
	keys := make([]string, 0, len(raw))
	for key := range raw {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	imported := make([]string, 0, len(keys))
	for _, key := range keys {
		id, err := ValidateSteamID64(key)
		if err != nil {
			return store, nil, fmt.Errorf("%w: SteamID64 %q: %w", ErrLegacyLocalSkinInvalid, key, err)
		}
		if strings.TrimSpace(string(raw[key])) == "null" {
			continue
		}
		var inventory SkinInventory
		if err := json.Unmarshal(raw[key], &inventory); err != nil {
			return store, nil, fmt.Errorf("%w: SteamID64 %s: %w", ErrLegacyLocalSkinInvalid, id, err)
		}
		inventory = NormalizeSkinInventory(inventory)
		if err := ValidateSkinInventory(inventory); err != nil {
			return store, nil, fmt.Errorf("%w: SteamID64 %s: %w", ErrLegacyLocalSkinInvalid, id, err)
		}
		store.Records[id] = inventory
		imported = append(imported, id)
	}
	return store, imported, nil
}

func SaveSkinRecord(stateDir, steamID string, inventory SkinInventory) (SkinRecordStore, error) {
	steamID, err := ValidateSteamID64(steamID)
	if err != nil {
		return SkinRecordStore{}, err
	}
	inventory = NormalizeSkinInventory(inventory)
	if err := ValidateSkinInventory(inventory); err != nil {
		return SkinRecordStore{}, err
	}
	store, err := LoadSkinStore(stateDir)
	if err != nil {
		return SkinRecordStore{}, err
	}
	store.Records[steamID] = inventory
	return SaveSkinStore(stateDir, store)
}

func ValidateSteamID64(raw string) (string, error) {
	id := strings.TrimSpace(raw)
	if len(id) != 17 {
		return "", fmt.Errorf("%w: %q", ErrInvalidSteamID64, raw)
	}
	for i := 0; i < len(id); i++ {
		if id[i] < '0' || id[i] > '9' {
			return "", fmt.Errorf("%w: %q", ErrInvalidSteamID64, raw)
		}
	}
	n, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		return "", fmt.Errorf("%w: %q", ErrInvalidSteamID64, raw)
	}
	const minSteamID64 = uint64(76561197960265728)
	const maxSteamID64 = uint64(76561197960265728 + 0xffffffff)
	if n < minSteamID64 || n > maxSteamID64 {
		return "", fmt.Errorf("%w: %q", ErrInvalidSteamID64, raw)
	}
	return id, nil
}

func ValidateSkinStore(store SkinRecordStore) error {
	if store.SchemaVersion != SkinStoreVersion {
		return fmt.Errorf("%w: %d", ErrUnsupportedSkinStoreVersion, store.SchemaVersion)
	}
	if store.SelectedSteamID != "" {
		if _, err := ValidateSteamID64(store.SelectedSteamID); err != nil {
			return fmt.Errorf("%w: selected SteamID64: %v", ErrInvalidSkinStore, err)
		}
	}
	if store.ManualSteamID != "" {
		if _, err := ValidateSteamID64(store.ManualSteamID); err != nil {
			return fmt.Errorf("%w: manual SteamID64: %v", ErrInvalidSkinStore, err)
		}
	}
	ids := make([]string, 0, len(store.Records))
	for id := range store.Records {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		if _, err := ValidateSteamID64(id); err != nil {
			return fmt.Errorf("%w: record key: %v", ErrInvalidSkinStore, err)
		}
		if err := ValidateSkinInventory(store.Records[id]); err != nil {
			return fmt.Errorf("%w: SteamID64 %s: %v", ErrInvalidSkinStore, id, err)
		}
	}
	return nil
}

func ValidateSkinInventory(inventory SkinInventory) error {
	if err := validateTeamItems("agents", inventory.Agents); err != nil {
		return err
	}
	if err := validateTeamItems("gloves", inventory.Gloves); err != nil {
		return err
	}
	if err := validateTeamItems("knives", inventory.Knives); err != nil {
		return err
	}
	if err := validateWeaponItems("ctWeapons", inventory.CTWeapons); err != nil {
		return err
	}
	if err := validateWeaponItems("tWeapons", inventory.TWeapons); err != nil {
		return err
	}
	for _, optional := range []struct {
		name  string
		value *SkinInventoryItem
	}{
		{"collectible", inventory.Collectible},
		{"graffiti", inventory.Graffiti},
		{"musicKit", inventory.MusicKit},
		{"pet", inventory.Pet},
	} {
		if optional.value != nil {
			if err := validateInventoryItemForSlot(optional.name, *optional.value, optional.name); err != nil {
				return err
			}
		}
	}
	teams := make([]string, 0, len(inventory.Loadout))
	for team := range inventory.Loadout {
		teams = append(teams, team)
	}
	sort.Strings(teams)
	for _, team := range teams {
		if team != "2" && team != "3" {
			return fmt.Errorf("%w: loadout team %q", ErrInvalidSkinRecord, team)
		}
		slots := inventory.Loadout[team]
		keys := make([]string, 0, len(slots))
		for slot := range slots {
			keys = append(keys, slot)
		}
		sort.Strings(keys)
		for _, slot := range keys {
			if _, err := parseUintRange(slot, 8, false); err != nil {
				return fmt.Errorf("%w: loadout slot %q", ErrInvalidSkinRecord, slot)
			}
			def := slots[slot]
			if def != nil {
				if _, err := parsePositiveUintRange(strconv.Itoa(*def), 16); err != nil {
					return fmt.Errorf("%w: loadout item def %d", ErrInvalidSkinRecord, *def)
				}
			}
		}
	}
	return nil
}

func validateTeamItems(name string, items map[string]SkinInventoryItem) error {
	keys := make([]string, 0, len(items))
	for team := range items {
		keys = append(keys, team)
	}
	sort.Strings(keys)
	for _, team := range keys {
		if team != "2" && team != "3" {
			return fmt.Errorf("%w: %s team %q", ErrInvalidSkinRecord, name, team)
		}
		if err := validateInventoryItemForSlot(name+"."+team, items[team], name); err != nil {
			return err
		}
	}
	return nil
}

func validateWeaponItems(name string, items map[string]SkinInventoryItem) error {
	keys := make([]string, 0, len(items))
	for key := range items {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		if _, err := parsePositiveUintRange(key, 16); err != nil {
			return fmt.Errorf("%w: %s item %q", ErrInvalidSkinRecord, name, key)
		}
		if err := validateInventoryItemForSlot(name+"."+key, items[key], name); err != nil {
			return err
		}
	}
	return nil
}

func parsePositiveUintRange(raw string, bits int) (uint64, error) {
	v, err := parseUintRange(raw, bits, true)
	if err != nil {
		return 0, err
	}
	return v, nil
}

func parseUintRange(raw string, bits int, positive bool) (uint64, error) {
	v, err := strconv.ParseUint(strings.TrimSpace(raw), 10, bits)
	if err != nil || (positive && v == 0) {
		return 0, fmt.Errorf("out of range")
	}
	return v, nil
}

func ValidateSkinItem(slot string, item SkinInventoryItem) error {
	def, ok := SkinSlotByID(slot)
	if !ok {
		return &SkinFieldError{Path: slot, Field: "slot", Reason: "unsupported skin slot"}
	}
	if err := validateInventoryItemForSlot(slot, item, slot); err != nil {
		return err
	}
	present := []struct {
		name    string
		present bool
	}{
		{"def", item.Def != nil},
		{"paint", item.Paint != nil},
		{"wear", item.Wear != nil},
		{"seed", item.Seed != nil},
		{"stattrak", item.StatTrak != nil},
		{"nametag", item.Nametag != ""},
		{"souvenir", item.Souvenir != nil},
		{"hash", item.Hash != ""},
		{"style", item.Style != nil},
		{"tint", item.Tint != nil},
		{"charges", item.Charges != nil},
		{"musicId", item.MusicID != nil},
		{"petId", item.PetID != nil},
		{"uid", item.UID != nil},
		{"upgradeLevel", item.UpgradeLevel != nil},
		{"stickers", len(item.Stickers) > 0},
		{"keychains", len(item.Keychains) > 0},
	}
	for _, field := range present {
		if field.present && !def.allowsField(field.name) {
			return &SkinFieldError{Path: slot, Field: field.name, Reason: "not supported for slot"}
		}
	}
	return nil
}

func validateInventoryItemForSlot(path string, item SkinInventoryItem, slot string) error {
	fail := func(field, reason string) error {
		return &SkinFieldError{Path: path, Field: field, Reason: reason}
	}
	if item.Def == nil {
		if slot != SkinSlotMusicKit || item.MusicID == nil {
			return fail("def", "def is required")
		}
	} else if *item.Def <= 0 || *item.Def > 65535 {
		return fail("def", fmt.Sprintf("def %d", *item.Def))
	}
	if item.Paint != nil && (*item.Paint < 0 || *item.Paint > 1000000) {
		return fail("paint", fmt.Sprintf("paint %d", *item.Paint))
	}
	if item.Wear != nil && (math.IsNaN(*item.Wear) || math.IsInf(*item.Wear, 0) || *item.Wear < 0 || *item.Wear > 1) {
		return fail("wear", fmt.Sprintf("wear %v", *item.Wear))
	}
	seedLimit := 1000
	if slot == SkinSlotPet {
		seedLimit = 100000
	}
	if item.Seed != nil && (*item.Seed < 0 || *item.Seed > seedLimit) {
		return fail("seed", fmt.Sprintf("seed %d", *item.Seed))
	}
	if item.StatTrak != nil && (*item.StatTrak < -1 || *item.StatTrak > math.MaxInt32) {
		return fail("stattrak", fmt.Sprintf("stattrak %d", *item.StatTrak))
	}
	if item.Charges != nil && *item.Charges < 0 {
		return fail("charges", fmt.Sprintf("charges %d", *item.Charges))
	}
	for _, value := range []struct {
		name  string
		value *int
		min   int
	}{
		{"musicId", item.MusicID, 0},
		{"petId", item.PetID, 1},
		{"style", item.Style, 0},
		{"tint", item.Tint, 0},
		{"uid", item.UID, 0},
		{"upgradeLevel", item.UpgradeLevel, 0},
	} {
		if value.value != nil && *value.value < value.min {
			return fail(value.name, fmt.Sprintf("%s %d", value.name, *value.value))
		}
	}
	if !utf8.ValidString(item.Nametag) || utf8.RuneCountInString(item.Nametag) > 64 {
		return fail("nametag", "nametag")
	}
	if len(item.Stickers) > 5 {
		return fail("stickers", "stickers")
	}
	for _, sticker := range item.Stickers {
		if sticker.Def < 0 || sticker.Slot < 0 || sticker.Slot > 4 || !validOptionalRange(sticker.Wear, 0, 1) ||
			!validFinite(sticker.Rotation) || !validFinite(sticker.X) || !validFinite(sticker.Y) ||
			(sticker.Schema != nil && *sticker.Schema < 0) {
			return fail("sticker", "sticker")
		}
	}
	if len(item.Keychains) > 1 {
		return fail("keychains", "keychains")
	}
	for _, keychain := range item.Keychains {
		if keychain.Def < 0 || keychain.Slot < 0 || keychain.Slot > 4 || keychain.Seed < 0 || keychain.Seed > 100000 ||
			!validFinite(keychain.X) || !validFinite(keychain.Y) || !validFinite(keychain.Z) ||
			(keychain.Highlight != nil && *keychain.Highlight < 0) ||
			(keychain.Sticker != nil && *keychain.Sticker < 0) {
			return fail("keychain", "keychain")
		}
	}
	return nil
}

func validFinite(v *float64) bool {
	return v == nil || (!math.IsNaN(*v) && !math.IsInf(*v, 0))
}

func validOptionalRange(v *float64, min, max float64) bool {
	return v == nil || (*v >= min && *v <= max)
}
