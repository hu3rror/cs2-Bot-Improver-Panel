package core

import (
	"bytes"
	"encoding/json"
)

var (
	skinStickerKnownFields   = skinFieldSet("def", "rotation", "schema", "slot", "wear", "x", "y")
	skinKeychainKnownFields  = skinFieldSet("def", "highlight", "seed", "slot", "sticker", "x", "y", "z")
	skinItemKnownFields      = skinFieldSet("charges", "def", "hash", "keychains", "musicId", "nametag", "paint", "petId", "seed", "souvenir", "stattrak", "stickers", "style", "tint", "uid", "upgradeLevel", "wear")
	skinInventoryKnownFields = skinFieldSet("agents", "collectible", "ctWeapons", "gloves", "graffiti", "knives", "loadout", "musicKit", "pet", "tWeapons")
	skinStoreKnownFields     = skinFieldSet("schema_version", "selected_steam_id", "manual_steam_id", "records")
)

func skinFieldSet(names ...string) map[string]struct{} {
	fields := make(map[string]struct{}, len(names))
	for _, name := range names {
		fields[name] = struct{}{}
	}
	return fields
}

func splitSkinFields(data []byte, dst any, known map[string]struct{}) (map[string]json.RawMessage, error) {
	if err := json.Unmarshal(data, dst); err != nil {
		return nil, err
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	var extra map[string]json.RawMessage
	for key, value := range raw {
		if _, ok := known[key]; ok {
			continue
		}
		var compacted bytes.Buffer
		if err := json.Compact(&compacted, value); err != nil {
			return nil, err
		}
		if extra == nil {
			extra = map[string]json.RawMessage{}
		}
		extra[key] = append(json.RawMessage(nil), compacted.Bytes()...)
	}
	return extra, nil
}

func marshalSkinWithExtra(value any, extra map[string]json.RawMessage) ([]byte, error) {
	base, err := json.Marshal(value)
	if err != nil || len(extra) == 0 {
		return base, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(base, &fields); err != nil {
		return nil, err
	}
	for key, value := range extra {
		if _, exists := fields[key]; !exists {
			fields[key] = value
		}
	}
	return json.Marshal(fields)
}

func cloneRawMessageMap(source map[string]json.RawMessage) map[string]json.RawMessage {
	if len(source) == 0 {
		return nil
	}
	clone := make(map[string]json.RawMessage, len(source))
	for key, value := range source {
		clone[key] = append(json.RawMessage(nil), value...)
	}
	return clone
}

func MergeSkinItemUnknownFields(item, existing SkinInventoryItem) SkinInventoryItem {
	if len(existing.extra) == 0 {
		return item
	}
	item.extra = cloneRawMessageMap(existing.extra)
	return item
}

func (s *SkinStickerItem) UnmarshalJSON(data []byte) error {
	type alias SkinStickerItem
	var decoded alias
	extra, err := splitSkinFields(data, &decoded, skinStickerKnownFields)
	if err != nil {
		return err
	}
	*s = SkinStickerItem(decoded)
	s.extra = extra
	return nil
}

func (s SkinStickerItem) MarshalJSON() ([]byte, error) {
	type alias SkinStickerItem
	return marshalSkinWithExtra(alias(s), s.extra)
}

func (s *SkinKeychainItem) UnmarshalJSON(data []byte) error {
	type alias SkinKeychainItem
	var decoded alias
	extra, err := splitSkinFields(data, &decoded, skinKeychainKnownFields)
	if err != nil {
		return err
	}
	*s = SkinKeychainItem(decoded)
	s.extra = extra
	return nil
}

func (s SkinKeychainItem) MarshalJSON() ([]byte, error) {
	type alias SkinKeychainItem
	return marshalSkinWithExtra(alias(s), s.extra)
}

func (s *SkinInventoryItem) UnmarshalJSON(data []byte) error {
	type alias SkinInventoryItem
	var decoded alias
	extra, err := splitSkinFields(data, &decoded, skinItemKnownFields)
	if err != nil {
		return err
	}
	*s = SkinInventoryItem(decoded)
	s.extra = extra
	return nil
}

func (s SkinInventoryItem) MarshalJSON() ([]byte, error) {
	type alias SkinInventoryItem
	return marshalSkinWithExtra(alias(s), s.extra)
}

func (s *SkinInventory) UnmarshalJSON(data []byte) error {
	type alias SkinInventory
	var decoded alias
	extra, err := splitSkinFields(data, &decoded, skinInventoryKnownFields)
	if err != nil {
		return err
	}
	*s = SkinInventory(decoded)
	s.extra = extra
	return nil
}

func (s SkinInventory) MarshalJSON() ([]byte, error) {
	type alias SkinInventory
	return marshalSkinWithExtra(alias(s), s.extra)
}

func (s *SkinRecordStore) UnmarshalJSON(data []byte) error {
	type alias SkinRecordStore
	var decoded alias
	extra, err := splitSkinFields(data, &decoded, skinStoreKnownFields)
	if err != nil {
		return err
	}
	*s = SkinRecordStore(decoded)
	s.extra = extra
	return nil
}

func (s SkinRecordStore) MarshalJSON() ([]byte, error) {
	type alias SkinRecordStore
	return marshalSkinWithExtra(alias(s), s.extra)
}
