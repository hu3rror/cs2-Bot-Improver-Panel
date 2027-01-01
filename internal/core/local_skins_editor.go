package core

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

const (
	SkinSlotAgents      = "agents"
	SkinSlotCollectible = "collectible"
	SkinSlotCTWeapons   = "ctWeapons"
	SkinSlotGloves      = "gloves"
	SkinSlotGraffiti    = "graffiti"
	SkinSlotKnives      = "knives"
	SkinSlotLoadout     = "loadout"
	SkinSlotMusicKit    = "musicKit"
	SkinSlotPet         = "pet"
	SkinSlotTWeapons    = "tWeapons"
)

type SkinSlotKind int

const (
	SkinSlotKindTeam SkinSlotKind = iota
	SkinSlotKindWeapon
	SkinSlotKindSingle
	SkinSlotKindLoadout
)

type SkinSlotDef struct {
	ID     string       `json:"id"`
	Kind   SkinSlotKind `json:"kind"`
	Fields []string     `json:"fields"`
}

var SupportedSkinSlots = []SkinSlotDef{
	{ID: SkinSlotAgents, Kind: SkinSlotKindTeam, Fields: []string{"def", "paint", "wear", "seed", "stattrak", "nametag", "souvenir", "hash", "style", "tint", "stickers", "keychains"}},
	{ID: SkinSlotCollectible, Kind: SkinSlotKindSingle, Fields: []string{"def", "paint", "wear", "seed", "stattrak", "nametag", "souvenir", "hash", "style", "tint"}},
	{ID: SkinSlotCTWeapons, Kind: SkinSlotKindWeapon, Fields: []string{"def", "paint", "wear", "seed", "stattrak", "nametag", "souvenir", "hash", "style", "tint", "uid", "stickers", "keychains"}},
	{ID: SkinSlotGloves, Kind: SkinSlotKindTeam, Fields: []string{"def", "paint", "wear", "seed", "stattrak", "nametag", "souvenir", "hash", "style", "tint"}},
	{ID: SkinSlotGraffiti, Kind: SkinSlotKindSingle, Fields: []string{"def", "tint", "charges", "uid", "hash"}},
	{ID: SkinSlotKnives, Kind: SkinSlotKindTeam, Fields: []string{"def", "paint", "wear", "seed", "stattrak", "nametag", "souvenir", "hash", "style", "tint", "uid", "stickers", "keychains"}},
	{ID: SkinSlotLoadout, Kind: SkinSlotKindLoadout, Fields: []string{"def"}},
	{ID: SkinSlotMusicKit, Kind: SkinSlotKindSingle, Fields: []string{"def", "musicId", "seed", "stattrak", "uid", "hash"}},
	{ID: SkinSlotPet, Kind: SkinSlotKindSingle, Fields: []string{"def", "nametag", "petId", "seed", "style", "uid", "upgradeLevel", "stattrak", "hash"}},
	{ID: SkinSlotTWeapons, Kind: SkinSlotKindWeapon, Fields: []string{"def", "paint", "wear", "seed", "stattrak", "nametag", "souvenir", "hash", "style", "tint", "uid", "stickers", "keychains"}},
}

type SkinPreset struct {
	ID   string            `json:"id"`
	Slot string            `json:"slot"`
	Team string            `json:"team,omitempty"`
	Key  string            `json:"key,omitempty"`
	Name string            `json:"name"`
	Item SkinInventoryItem `json:"item"`
}

var SkinPresets = []SkinPreset{
	{ID: "agents-sas", Slot: SkinSlotAgents, Team: "3", Name: "SAS Agent", Item: SkinInventoryItem{Def: presetInt(5036)}},
	{ID: "agents-phoenix", Slot: SkinSlotAgents, Team: "2", Name: "Phoenix Connexion Agent", Item: SkinInventoryItem{Def: presetInt(5037)}},
	{ID: "collectible-pin", Slot: SkinSlotCollectible, Name: "Genuine Collectible Pin", Item: SkinInventoryItem{Def: presetInt(874), Paint: presetInt(0)}},
	{ID: "ct-m4a1s-printstream", Slot: SkinSlotCTWeapons, Team: "3", Key: "60", Name: "M4A1-S | Printstream", Item: SkinInventoryItem{Def: presetInt(60), Paint: presetInt(653), Wear: presetFloat(0.02), Seed: presetInt(42), StatTrak: presetInt(0)}},
	{ID: "ct-awp-dragon-lore", Slot: SkinSlotCTWeapons, Team: "3", Key: "9", Name: "AWP | Dragon Lore", Item: SkinInventoryItem{Def: presetInt(9), Paint: presetInt(344), Wear: presetFloat(0.05), Seed: presetInt(7), Nametag: "Dragon Lore"}},
	{ID: "gloves-sport-vice", Slot: SkinSlotGloves, Team: "3", Name: "Sport Gloves | Vice", Item: SkinInventoryItem{Def: presetInt(5030), Paint: presetInt(10038), Wear: presetFloat(0.08), Seed: presetInt(321)}},
	{ID: "gloves-moto-cobalt", Slot: SkinSlotGloves, Team: "2", Name: "Moto Gloves | Cobalt", Item: SkinInventoryItem{Def: presetInt(5032), Paint: presetInt(10044), Wear: presetFloat(0.12), Seed: presetInt(77)}},
	{ID: "graffiti-spray", Slot: SkinSlotGraffiti, Name: "Spray | Default", Item: SkinInventoryItem{Def: presetInt(1122), Tint: presetInt(1), Charges: presetInt(5), UID: presetInt(1)}},
	{ID: "knife-karambit-doppler", Slot: SkinSlotKnives, Team: "2", Name: "Karambit | Doppler", Item: SkinInventoryItem{Def: presetInt(507), Paint: presetInt(415), Wear: presetFloat(0.03), Seed: presetInt(42), StatTrak: presetInt(0)}},
	{ID: "knife-butterfly-fade", Slot: SkinSlotKnives, Team: "3", Name: "Butterfly Knife | Fade", Item: SkinInventoryItem{Def: presetInt(515), Paint: presetInt(413), Wear: presetFloat(0.01), Seed: presetInt(777)}},
	{ID: "loadout-t-rifle", Slot: SkinSlotLoadout, Team: "2", Key: "15", Name: "T Rifle Loadout", Item: SkinInventoryItem{Def: presetInt(7)}},
	{ID: "loadout-ct-rifle", Slot: SkinSlotLoadout, Team: "3", Key: "15", Name: "CT Rifle Loadout", Item: SkinInventoryItem{Def: presetInt(60)}},
	{ID: "music-kit", Slot: SkinSlotMusicKit, Name: "Music Kit", Item: SkinInventoryItem{Def: presetInt(1314), MusicID: presetInt(1), Seed: presetInt(0), StatTrak: presetInt(0), UID: presetInt(2)}},
	{ID: "pet-chicken", Slot: SkinSlotPet, Name: "Pet | Chicken", Item: SkinInventoryItem{Def: presetInt(1), PetID: presetInt(1), Seed: presetInt(100), UpgradeLevel: presetInt(1)}},
	{ID: "t-ak47-redline", Slot: SkinSlotTWeapons, Team: "2", Key: "7", Name: "AK-47 | Redline", Item: SkinInventoryItem{Def: presetInt(7), Paint: presetInt(282), Wear: presetFloat(0.15), Seed: presetInt(123), StatTrak: presetInt(0)}},
	{ID: "t-glock-fade", Slot: SkinSlotTWeapons, Team: "2", Key: "4", Name: "Glock-18 | Fade", Item: SkinInventoryItem{Def: presetInt(4), Paint: presetInt(38), Wear: presetFloat(0.01), Seed: presetInt(9)}},
}

func presetInt(v int) *int {
	return &v
}

func presetFloat(v float64) *float64 {
	return &v
}

func SkinSlotByID(id string) (SkinSlotDef, bool) {
	for _, slot := range SupportedSkinSlots {
		if slot.ID == id {
			return slot, true
		}
	}
	return SkinSlotDef{}, false
}

func (slot SkinSlotDef) allowsField(field string) bool {
	for _, allowed := range slot.Fields {
		if allowed == field {
			return true
		}
	}
	return false
}

func SkinPresetByID(id string) (SkinPreset, bool) {
	for _, preset := range SkinPresets {
		if preset.ID == id {
			return preset, true
		}
	}
	return SkinPreset{}, false
}

func SkinPresetsForSlot(slot string) []SkinPreset {
	out := make([]SkinPreset, 0)
	for _, preset := range SkinPresets {
		if preset.Slot == slot {
			out = append(out, preset)
		}
	}
	return out
}

func GetSkinSlotItem(inventory SkinInventory, slot, key string) (SkinInventoryItem, bool) {
	inventory = NormalizeSkinInventory(inventory)
	switch slot {
	case SkinSlotAgents:
		item, ok := inventory.Agents[key]
		return item, ok
	case SkinSlotCTWeapons:
		item, ok := inventory.CTWeapons[key]
		return item, ok
	case SkinSlotGloves:
		item, ok := inventory.Gloves[key]
		return item, ok
	case SkinSlotKnives:
		item, ok := inventory.Knives[key]
		return item, ok
	case SkinSlotTWeapons:
		item, ok := inventory.TWeapons[key]
		return item, ok
	case SkinSlotCollectible:
		if inventory.Collectible == nil {
			return SkinInventoryItem{}, false
		}
		return *inventory.Collectible, true
	case SkinSlotGraffiti:
		if inventory.Graffiti == nil {
			return SkinInventoryItem{}, false
		}
		return *inventory.Graffiti, true
	case SkinSlotMusicKit:
		if inventory.MusicKit == nil {
			return SkinInventoryItem{}, false
		}
		return *inventory.MusicKit, true
	case SkinSlotPet:
		if inventory.Pet == nil {
			return SkinInventoryItem{}, false
		}
		return *inventory.Pet, true
	default:
		return SkinInventoryItem{}, false
	}
}

func SetSkinSlotItem(inventory *SkinInventory, slot, key string, item SkinInventoryItem) error {
	if inventory == nil {
		return fmt.Errorf("%w: nil inventory", ErrInvalidSkinRecord)
	}
	*inventory = NormalizeSkinInventory(*inventory)
	switch slot {
	case SkinSlotAgents:
		if err := validateSkinTeamKey(key); err != nil {
			return err
		}
		inventory.Agents[key] = item
	case SkinSlotCTWeapons:
		if err := validateSkinWeaponKey(key); err != nil {
			return err
		}
		inventory.CTWeapons[key] = item
	case SkinSlotGloves:
		if err := validateSkinTeamKey(key); err != nil {
			return err
		}
		inventory.Gloves[key] = item
	case SkinSlotKnives:
		if err := validateSkinTeamKey(key); err != nil {
			return err
		}
		inventory.Knives[key] = item
	case SkinSlotTWeapons:
		if err := validateSkinWeaponKey(key); err != nil {
			return err
		}
		inventory.TWeapons[key] = item
	case SkinSlotCollectible:
		copy := item
		inventory.Collectible = &copy
	case SkinSlotGraffiti:
		copy := item
		inventory.Graffiti = &copy
	case SkinSlotMusicKit:
		copy := item
		inventory.MusicKit = &copy
	case SkinSlotPet:
		copy := item
		inventory.Pet = &copy
	default:
		return fmt.Errorf("%w: unsupported skin slot %q", ErrInvalidSkinRecord, slot)
	}
	return nil
}

func validateSkinTeamKey(key string) error {
	if key != "2" && key != "3" {
		return fmt.Errorf("%w: team %q", ErrInvalidSkinRecord, key)
	}
	return nil
}

func validateSkinWeaponKey(key string) error {
	if _, err := parsePositiveUintRange(key, 16); err != nil {
		return fmt.Errorf("%w: weapon def %q", ErrInvalidSkinRecord, key)
	}
	return nil
}

func GetSkinLoadoutDef(inventory SkinInventory, team, slot string) (int, bool) {
	slots := inventory.Loadout[team]
	if slots == nil {
		return 0, false
	}
	def := slots[slot]
	if def == nil {
		return 0, false
	}
	return *def, true
}

func SetSkinLoadoutDef(inventory *SkinInventory, team, slot string, def int) error {
	if inventory == nil {
		return fmt.Errorf("%w: nil inventory", ErrInvalidSkinRecord)
	}
	if err := validateSkinTeamKey(team); err != nil {
		return err
	}
	if _, err := parseUintRange(slot, 8, false); err != nil {
		return fmt.Errorf("%w: loadout slot %q", ErrInvalidSkinRecord, slot)
	}
	if _, err := parsePositiveUintRange(strconv.Itoa(def), 16); err != nil {
		return fmt.Errorf("%w: loadout item def %d", ErrInvalidSkinRecord, def)
	}
	if inventory.Loadout == nil {
		inventory.Loadout = map[string]map[string]*int{}
	}
	if inventory.Loadout[team] == nil {
		inventory.Loadout[team] = map[string]*int{}
	}
	value := def
	inventory.Loadout[team][slot] = &value
	return nil
}

type SkinLoadoutLine struct {
	Line int
	Team string
	Slot string
	Def  int
}

type SkinLoadoutParseError struct {
	Line   int
	Field  string
	Reason string
}

func (e *SkinLoadoutParseError) Error() string {
	return fmt.Sprintf("%s: loadout line %d %s: %s", ErrInvalidSkinRecord, e.Line, e.Field, e.Reason)
}

func ParseSkinLoadoutBatch(raw string) ([]SkinLoadoutLine, error) {
	entries := make([]SkinLoadoutLine, 0)
	for i, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		lineNo := i + 1
		fields := strings.Fields(line)
		if len(fields) != 3 {
			return nil, &SkinLoadoutParseError{Line: lineNo, Field: "format", Reason: "expected team slot def"}
		}
		if _, err := parseUintRange(fields[0], 8, false); err != nil || (fields[0] != "2" && fields[0] != "3") {
			return nil, &SkinLoadoutParseError{Line: lineNo, Field: "team", Reason: "team must be 2 or 3"}
		}
		slot, err := strconv.ParseUint(fields[1], 10, 8)
		if err != nil {
			return nil, &SkinLoadoutParseError{Line: lineNo, Field: "slot", Reason: "slot must be 0-255"}
		}
		def, err := strconv.ParseUint(fields[2], 10, 16)
		if err != nil || def == 0 {
			return nil, &SkinLoadoutParseError{Line: lineNo, Field: "def", Reason: "def must be 1-65535"}
		}
		entries = append(entries, SkinLoadoutLine{
			Line: lineNo,
			Team: fields[0],
			Slot: strconv.FormatUint(slot, 10),
			Def:  int(def),
		})
	}
	if len(entries) == 0 {
		return nil, &SkinLoadoutParseError{Line: 0, Field: "format", Reason: "no entries"}
	}
	return entries, nil
}

func ApplySkinLoadoutBatch(inventory *SkinInventory, raw string) error {
	if inventory == nil {
		return fmt.Errorf("%w: nil inventory", ErrInvalidSkinRecord)
	}
	entries, err := ParseSkinLoadoutBatch(raw)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if err := SetSkinLoadoutDef(inventory, entry.Team, entry.Slot, entry.Def); err != nil {
			return err
		}
	}
	return nil
}

func CopySkinTeamItem(inventory *SkinInventory, slot, fromTeam, toTeam string) (bool, error) {
	if inventory == nil {
		return false, fmt.Errorf("%w: nil inventory", ErrInvalidSkinRecord)
	}
	if err := validateSkinTeamKey(fromTeam); err != nil {
		return false, err
	}
	if err := validateSkinTeamKey(toTeam); err != nil {
		return false, err
	}
	if fromTeam == toTeam {
		return false, fmt.Errorf("%w: source and destination team are the same", ErrInvalidSkinRecord)
	}
	switch slot {
	case SkinSlotAgents, SkinSlotGloves, SkinSlotKnives:
	default:
		return false, fmt.Errorf("%w: unsupported team slot %q", ErrInvalidSkinRecord, slot)
	}
	source, ok := GetSkinSlotItem(*inventory, slot, fromTeam)
	if !ok {
		return false, fmt.Errorf("%w: %s team %s record missing", ErrInvalidSkinRecord, slot, fromTeam)
	}
	if err := ValidateSkinItem(slot, source); err != nil {
		return false, err
	}
	_, replaced := GetSkinSlotItem(*inventory, slot, toTeam)
	if err := SetSkinSlotItem(inventory, slot, toTeam, cloneSkinItem(source)); err != nil {
		return false, err
	}
	return replaced, nil
}

func ApplySkinPreset(inventory SkinInventory, preset SkinPreset, team string) (SkinInventory, error) {
	if _, ok := SkinSlotByID(preset.Slot); !ok {
		return inventory, fmt.Errorf("%w: unsupported skin slot %q", ErrInvalidSkinRecord, preset.Slot)
	}
	if preset.Slot == SkinSlotLoadout {
		if team == "" {
			team = preset.Team
		}
		if preset.Item.Def == nil {
			return inventory, fmt.Errorf("%w: preset %q def is required", ErrInvalidSkinRecord, preset.ID)
		}
		if err := SetSkinLoadoutDef(&inventory, team, preset.Key, *preset.Item.Def); err != nil {
			return inventory, err
		}
		return NormalizeSkinInventory(inventory), nil
	}
	slot, _ := SkinSlotByID(preset.Slot)
	key := ""
	switch slot.Kind {
	case SkinSlotKindTeam:
		if team == "" {
			team = preset.Team
		}
		key = team
	case SkinSlotKindWeapon:
		key = preset.Key
	case SkinSlotKindSingle:
		key = ""
	}
	item := cloneSkinItem(preset.Item)
	if slot.Kind == SkinSlotKindWeapon && item.Def == nil {
		if def, err := parsePositiveUintRange(key, 16); err == nil {
			item.Def = presetInt(int(def))
		}
	}
	if err := SetSkinSlotItem(&inventory, preset.Slot, key, item); err != nil {
		return inventory, err
	}
	return NormalizeSkinInventory(inventory), nil
}

type SkinFieldError struct {
	Path   string
	Field  string
	Reason string
}

func (e *SkinFieldError) Error() string {
	return fmt.Sprintf("%s: %s %s", ErrInvalidSkinRecord, e.Path, e.Reason)
}

func (e *SkinFieldError) Unwrap() error {
	return ErrInvalidSkinRecord
}

func cloneSkinItem(item SkinInventoryItem) SkinInventoryItem {
	copy := item
	if item.Def != nil {
		copy.Def = presetInt(*item.Def)
	}
	if item.Paint != nil {
		copy.Paint = presetInt(*item.Paint)
	}
	if item.Wear != nil {
		copy.Wear = presetFloat(*item.Wear)
	}
	if item.Seed != nil {
		copy.Seed = presetInt(*item.Seed)
	}
	if item.StatTrak != nil {
		copy.StatTrak = presetInt(*item.StatTrak)
	}
	if item.Style != nil {
		copy.Style = presetInt(*item.Style)
	}
	if item.Tint != nil {
		copy.Tint = presetInt(*item.Tint)
	}
	if item.Charges != nil {
		copy.Charges = presetInt(*item.Charges)
	}
	if item.MusicID != nil {
		copy.MusicID = presetInt(*item.MusicID)
	}
	if item.PetID != nil {
		copy.PetID = presetInt(*item.PetID)
	}
	if item.UID != nil {
		copy.UID = presetInt(*item.UID)
	}
	if item.UpgradeLevel != nil {
		copy.UpgradeLevel = presetInt(*item.UpgradeLevel)
	}
	if item.Souvenir != nil {
		v := *item.Souvenir
		copy.Souvenir = &v
	}
	copy.extra = cloneRawMessageMap(item.extra)
	if len(item.Stickers) > 0 {
		copy.Stickers = make([]SkinStickerItem, len(item.Stickers))
		for i := range item.Stickers {
			copy.Stickers[i] = item.Stickers[i]
			copy.Stickers[i].extra = cloneRawMessageMap(item.Stickers[i].extra)
		}
	}
	if len(item.Keychains) > 0 {
		copy.Keychains = make([]SkinKeychainItem, len(item.Keychains))
		for i := range item.Keychains {
			copy.Keychains[i] = item.Keychains[i]
			copy.Keychains[i].extra = cloneRawMessageMap(item.Keychains[i].extra)
		}
	}
	return copy
}

var ErrNoActiveSkinRecord = errors.New("no active skin record")

type SkinInventoryProjection struct {
	ActiveSteamID string                   `json:"active_steam_id"`
	Inventory     SkinInventory            `json:"inventory"`
	Entry         map[string]SkinInventory `json:"entry"`
	JSON          []byte                   `json:"-"`
}

func ProjectSkinInventory(store SkinRecordStore) (SkinInventoryProjection, error) {
	store = NormalizeSkinStore(store)
	if store.SchemaVersion == 0 {
		store.SchemaVersion = SkinStoreVersion
	}
	if err := ValidateSkinStore(store); err != nil {
		return SkinInventoryProjection{}, err
	}
	active := store.SelectedSteamID
	if active == "" {
		active = store.ManualSteamID
	}
	if active == "" {
		ids := make([]string, 0, len(store.Records))
		for id := range store.Records {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		if len(ids) == 1 {
			active = ids[0]
		}
	}
	if active == "" {
		return SkinInventoryProjection{}, ErrNoActiveSkinRecord
	}
	inventory, ok := store.Records[active]
	if !ok {
		return SkinInventoryProjection{}, ErrNoActiveSkinRecord
	}
	inventory = NormalizeSkinInventory(inventory)
	if err := ValidateSkinInventory(inventory); err != nil {
		return SkinInventoryProjection{}, err
	}
	inventory = withRuntimeInventoryHashes(inventory)
	entry := map[string]SkinInventory{active: inventory}
	data, err := json.MarshalIndent(entry, "", "  ")
	if err != nil {
		return SkinInventoryProjection{}, fmt.Errorf("skin inventory projection encode: %w", err)
	}
	data = append(data, '\n')
	return SkinInventoryProjection{
		ActiveSteamID: active,
		Inventory:     inventory,
		Entry:         entry,
		JSON:          data,
	}, nil
}

func withRuntimeInventoryHashes(inventory SkinInventory) SkinInventory {
	inventory.Agents = withRuntimeItemMapHashes(inventory.Agents)
	inventory.CTWeapons = withRuntimeItemMapHashes(inventory.CTWeapons)
	inventory.Gloves = withRuntimeItemMapHashes(inventory.Gloves)
	inventory.Knives = withRuntimeItemMapHashes(inventory.Knives)
	inventory.TWeapons = withRuntimeItemMapHashes(inventory.TWeapons)
	inventory.Collectible = withRuntimeItemHash(inventory.Collectible)
	inventory.Graffiti = withRuntimeItemHash(inventory.Graffiti)
	inventory.MusicKit = withRuntimeItemHash(inventory.MusicKit)
	inventory.Pet = withRuntimeItemHash(inventory.Pet)
	return inventory
}

func withRuntimeItemMapHashes(items map[string]SkinInventoryItem) map[string]SkinInventoryItem {
	out := make(map[string]SkinInventoryItem, len(items))
	for key, item := range items {
		out[key] = withRuntimeItemHashValue(item)
	}
	return out
}

func withRuntimeItemHash(item *SkinInventoryItem) *SkinInventoryItem {
	if item == nil {
		return nil
	}
	copy := withRuntimeItemHashValue(*item)
	return &copy
}

func withRuntimeItemHashValue(item SkinInventoryItem) SkinInventoryItem {
	if item.Hash == "" {
		raw, _ := json.Marshal(item)
		sum := sha256.Sum256(raw)
		item.Hash = "local-" + hex.EncodeToString(sum[:])
	}
	return item
}
