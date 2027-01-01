package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

const localSkinsCustomAccountOption = "__custom_steamid64__"

func (a *App) localSkinsPluginStatusText() string {
	plugin := a.localSkins.Get().Plugin
	switch plugin.State {
	case core.LocalSkinPluginStateEnabled:
		return a.T("skins.statusEnabled")
	case core.LocalSkinPluginStateStored:
		return a.T("skins.statusStored")
	case core.LocalSkinPluginStateDisabled:
		if plugin.LegacyAddonsLayout {
			return a.T("skins.statusDisabled")
		}
		return a.T("skins.statusStored")
	case core.LocalSkinPluginStateBroken:
		return a.T("skins.statusBroken")
	case core.LocalSkinPluginStateOutdated:
		return a.T("skins.statusOutdated")
	default:
		return a.T("skins.statusNotInstalled")
	}
}

func (a *App) localSkinsPayloadChecksumText() string {
	switch a.localSkins.Get().Payload.ChecksumStatus {
	case core.LocalSkinPluginChecksumVerified:
		return a.T("skins.checksumVerified")
	case core.LocalSkinPluginChecksumMismatch:
		return a.T("skins.checksumMismatch")
	default:
		return a.T("st.unverified")
	}
}

func (a *App) localSkinsCompatibilityStatusText() string {
	compatibility := a.localSkins.Get().Compatibility
	if compatibility.Compatible {
		return a.T("skins.compatibilityCompatible")
	}
	if compatibility.Descriptor.Platform == "" && len(compatibility.BlockingReasons) == 0 {
		return a.T("st.unverified")
	}
	return a.T("skins.compatibilityBlocked")
}

func (a *App) localSkinsDependencyText(installed bool) string {
	if installed {
		return a.T("skins.dependencyInstalled")
	}
	return a.T("skins.dependencyMissing")
}

func (a *App) localSkinsCompatibilityReasonText(reason core.LocalSkinBlockingReason) string {
	if a.language.Get() == "english" && strings.TrimSpace(reason.Message) != "" {
		return reason.Message
	}
	switch reason.Code {
	case core.LocalSkinCompatibilityReasonMissingUpstreamPatch:
		return a.T("skins.reasonMissingUpstreamPatch")
	case core.LocalSkinCompatibilityReasonMissingRuntime:
		return a.T("skins.reasonMissingRuntime")
	case core.LocalSkinCompatibilityReasonRuntimeIncompatible:
		return a.T("skins.reasonRuntimeIncompatible")
	case core.LocalSkinCompatibilityReasonPlatformMismatch:
		return a.T("skins.reasonPlatformMismatch")
	case core.LocalSkinCompatibilityReasonBuildMismatch:
		return a.T("skins.reasonBuildMismatch")
	case core.LocalSkinCompatibilityReasonProbeFailure:
		return a.T("skins.reasonProbeFailure")
	case core.LocalSkinCompatibilityReasonDescriptorUnavailable:
		return a.T("skins.reasonDescriptorUnavailable")
	case core.LocalSkinCompatibilityReasonPluginStateInvalid:
		return a.T("skins.reasonPluginStateInvalid")
	default:
		return a.T("skins.compatibilityBlocked")
	}
}

func (a *App) modeShortLabel(mode string) string {
	switch mode {
	case "online":
		return a.T("mode.shortOnline")
	case "bots":
		return a.T("mode.shortBots")
	default:
		return mode
	}
}

func (a *App) localSkinsRuntimeAPICompatibilityText() string {
	return a.T("st.unverified")
}

func intFieldString(v *int) string {
	if v == nil {
		return ""
	}
	return strconv.Itoa(*v)
}

func floatFieldString(v *float64) string {
	if v == nil {
		return ""
	}
	return strconv.FormatFloat(*v, 'f', -1, 64)
}

func parseOptionalInt(raw string) (*int, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, true
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return nil, false
	}
	return &v, true
}

func parseOptionalFloat(raw string) (*float64, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, true
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return nil, false
	}
	return &v, true
}

func (a *App) localSkinsTeamKey() string {
	if a.localSkinsTeam.Peek() == 0 {
		return "3"
	}
	return "2"
}

func localSkinsSlotIDs() []string {
	ids := make([]string, 0, len(core.SupportedSkinSlots))
	for _, slot := range core.SupportedSkinSlots {
		ids = append(ids, slot.ID)
	}
	return ids
}

func localSkinsPresetIDs(slot string) []string {
	ids := []string{"custom"}
	for _, preset := range core.SkinPresetsForSlot(slot) {
		ids = append(ids, preset.ID)
	}
	return ids
}

func (a *App) localSkinsSlotDef() core.SkinSlotDef {
	slot, ok := core.SkinSlotByID(a.localSkinsSlot.Peek())
	if !ok {
		slot, _ = core.SkinSlotByID(core.SkinSlotKnives)
	}
	return slot
}

func (a *App) localSkinsTeamLabel(team string) string {
	if team == "2" {
		return a.T("team.t")
	}
	return a.T("team.ct")
}

func localSkinsLoadoutTextFromInventory(inventory core.SkinInventory) string {
	teams := make([]string, 0, len(inventory.Loadout))
	for team := range inventory.Loadout {
		teams = append(teams, team)
	}
	sort.Strings(teams)
	var lines []string
	for _, team := range teams {
		slots := inventory.Loadout[team]
		keys := make([]string, 0, len(slots))
		for slot := range slots {
			keys = append(keys, slot)
		}
		sort.Slice(keys, func(i, j int) bool {
			left, leftErr := strconv.Atoi(keys[i])
			right, rightErr := strconv.Atoi(keys[j])
			if leftErr == nil && rightErr == nil {
				return left < right
			}
			return keys[i] < keys[j]
		})
		for _, slot := range keys {
			if slots[slot] != nil {
				lines = append(lines, team+" "+slot+" "+strconv.Itoa(*slots[slot]))
			}
		}
	}
	return strings.Join(lines, "\n")
}

func localSkinsWeaponKeys(inventory core.SkinInventory, slotID string) []string {
	inventory = core.NormalizeSkinInventory(inventory)
	keys := make([]string, 0)
	switch slotID {
	case core.SkinSlotCTWeapons:
		for key := range inventory.CTWeapons {
			keys = append(keys, key)
		}
	case core.SkinSlotTWeapons:
		for key := range inventory.TWeapons {
			keys = append(keys, key)
		}
	}
	sort.Slice(keys, func(i, j int) bool {
		left, leftErr := strconv.Atoi(keys[i])
		right, rightErr := strconv.Atoi(keys[j])
		if leftErr == nil && rightErr == nil {
			return left < right
		}
		return keys[i] < keys[j]
	})
	return keys
}

func localSkinsWeaponKeyOptions(inventory core.SkinInventory, slotID, selected string) []string {
	keys := localSkinsWeaponKeys(inventory, slotID)
	selected = strings.TrimSpace(selected)
	if selected == "" {
		return keys
	}
	for _, key := range keys {
		if key == selected {
			return keys
		}
	}
	keys = append(keys, selected)
	sort.Slice(keys, func(i, j int) bool {
		left, leftErr := strconv.Atoi(keys[i])
		right, rightErr := strconv.Atoi(keys[j])
		if leftErr == nil && rightErr == nil {
			return left < right
		}
		return keys[i] < keys[j]
	})
	return keys
}

func (a *App) localSkinsFieldSignal(field string) *ui.Signal[string] {
	switch field {
	case "def":
		return a.localSkinsDef
	case "paint":
		return a.localSkinsPaint
	case "wear":
		return a.localSkinsWear
	case "seed":
		return a.localSkinsSeed
	case "nametag":
		return a.localSkinsNametag
	case "stattrak":
		return a.localSkinsStatTrak
	case "style":
		return a.localSkinsStyle
	case "tint":
		return a.localSkinsTint
	case "charges":
		return a.localSkinsCharges
	case "musicId":
		return a.localSkinsMusicID
	case "petId":
		return a.localSkinsPetID
	case "uid":
		return a.localSkinsUID
	case "upgradeLevel":
		return a.localSkinsUpgradeLevel
	case "souvenir":
		return a.localSkinsSouvenir
	case "hash":
		return a.localSkinsHash
	case "stickers":
		return a.localSkinsStickers
	case "keychains":
		return a.localSkinsKeychains
	}
	return nil
}

func (a *App) localSkinsFieldLabel(field string) string {
	switch field {
	case "stattrak":
		return a.T("skins.stattrak")
	case "musicId":
		return a.T("skins.musicId")
	case "petId":
		return a.T("skins.petId")
	case "upgradeLevel":
		return a.T("skins.upgradeLevel")
	}
	return a.T("skins." + field)
}

func (a *App) setLocalSkinsItemForm(item core.SkinInventoryItem) error {
	a.localSkinsDef.Set(intFieldString(item.Def))
	a.localSkinsPaint.Set(intFieldString(item.Paint))
	a.localSkinsWear.Set(floatFieldString(item.Wear))
	a.localSkinsSeed.Set(intFieldString(item.Seed))
	a.localSkinsNametag.Set(item.Nametag)
	a.localSkinsStatTrak.Set(intFieldString(item.StatTrak))
	a.localSkinsStyle.Set(intFieldString(item.Style))
	a.localSkinsTint.Set(intFieldString(item.Tint))
	a.localSkinsCharges.Set(intFieldString(item.Charges))
	a.localSkinsMusicID.Set(intFieldString(item.MusicID))
	a.localSkinsPetID.Set(intFieldString(item.PetID))
	a.localSkinsUID.Set(intFieldString(item.UID))
	a.localSkinsUpgradeLevel.Set(intFieldString(item.UpgradeLevel))
	if item.Souvenir != nil {
		a.localSkinsSouvenir.Set(strconv.FormatBool(*item.Souvenir))
	} else {
		a.localSkinsSouvenir.Set("")
	}
	a.localSkinsHash.Set(item.Hash)
	if len(item.Stickers) > 0 {
		data, err := json.Marshal(item.Stickers)
		if err != nil {
			return fmt.Errorf("encode stickers: %w", err)
		}
		a.localSkinsStickers.Set(string(data))
	} else {
		a.localSkinsStickers.Set("")
	}
	if len(item.Keychains) > 0 {
		data, err := json.Marshal(item.Keychains)
		if err != nil {
			return fmt.Errorf("encode keychains: %w", err)
		}
		a.localSkinsKeychains.Set(string(data))
	} else {
		a.localSkinsKeychains.Set("")
	}
	return nil
}

func (a *App) loadLocalSkinsSlotForm() {
	store := a.localSkinsStore.Peek()
	selection := a.localSkinsSelection.Peek()
	slot := a.localSkinsSlotDef()
	key := ""
	switch slot.Kind {
	case core.SkinSlotKindTeam:
		key = a.localSkinsTeamKey()
	case core.SkinSlotKindWeapon:
		key = strings.TrimSpace(a.localSkinsKey.Peek())
		if selection.Selected != "" {
			inventory := core.NormalizeSkinInventory(store.Records[selection.Selected])
			keys := localSkinsWeaponKeys(inventory, slot.ID)
			found := false
			for _, existing := range keys {
				if existing == key {
					found = true
					break
				}
			}
			if len(keys) > 0 && (!found || key == "") {
				key = keys[0]
				a.localSkinsKey.Set(key)
			} else if len(keys) == 0 && !found {
				key = ""
				a.localSkinsKey.Set("")
			}
		}
	case core.SkinSlotKindLoadout:
		key = strings.TrimSpace(a.localSkinsKey.Peek())
	}
	var item core.SkinInventoryItem
	if slot.ID == core.SkinSlotLoadout {
		text := ""
		if selection.Selected != "" {
			if inventory, ok := store.Records[selection.Selected]; ok {
				text = localSkinsLoadoutTextFromInventory(inventory)
			}
		}
		a.localSkinsLoadoutText.Set(text)
	}
	if selection.Selected != "" {
		if inventory, ok := store.Records[selection.Selected]; ok {
			item, _ = core.GetSkinSlotItem(inventory, slot.ID, key)
		}
	}
	if err := a.setLocalSkinsItemForm(item); err != nil {
		a.localSkinsError.Set(a.T("skins.invalidRecord"))
	}
}

func (a *App) loadLocalSkinsPresetForm() {
	id := a.localSkinsPreset.Peek()
	if id == "custom" || id == "" {
		return
	}
	preset, ok := core.SkinPresetByID(id)
	if !ok {
		return
	}
	if preset.Slot != a.localSkinsSlot.Peek() {
		a.localSkinsSlot.Set(preset.Slot)
	}
	if preset.Slot == core.SkinSlotLoadout {
		switch preset.Team {
		case "2":
			a.localSkinsTeam.Set(1)
		case "3":
			a.localSkinsTeam.Set(0)
		}
	}
	if preset.Key != "" {
		a.localSkinsKey.Set(preset.Key)
	}
	if err := a.setLocalSkinsItemForm(preset.Item); err != nil {
		a.localSkinsError.Set(a.T("skins.invalidRecord"))
		return
	}
	if preset.Slot == core.SkinSlotLoadout && preset.Item.Def != nil {
		a.localSkinsLoadoutText.Set(preset.Team + " " + preset.Key + " " + strconv.Itoa(*preset.Item.Def))
	}
	a.localSkinsError.Set("")
	a.localSkinsCopyFeedback.Set("")
	a.localSkinsSaved.Set(false)
	a.localSkinsRestart.Set(false)
}

func (a *App) onLocalSkinsSlotChange() {
	a.localSkinsPreset.Set("custom")
	a.localSkinsKey.Set("")
	a.loadLocalSkinsSlotForm()
	a.localSkinsError.Set("")
	a.localSkinsCopyFeedback.Set("")
	a.localSkinsSaved.Set(false)
	a.localSkinsRestart.Set(false)
}

func (a *App) onLocalSkinsTeamChange() {
	if a.localSkinsSlotDef().Kind != core.SkinSlotKindLoadout {
		a.loadLocalSkinsSlotForm()
	}
	a.localSkinsError.Set("")
	a.localSkinsCopyFeedback.Set("")
	a.localSkinsSaved.Set(false)
	a.localSkinsRestart.Set(false)
}

func (a *App) onLocalSkinsWeaponSelect() {
	a.localSkinsPreset.Set("custom")
	a.loadLocalSkinsSlotForm()
	a.localSkinsError.Set("")
	a.localSkinsCopyFeedback.Set("")
	a.localSkinsSaved.Set(false)
	a.localSkinsRestart.Set(false)
}

func (a *App) inspectLocalSkins(csgo, stateDir string) core.LocalSkinsInspection {
	if svc, ok := a.components.(interface {
		InspectLocalSkinsWithRunning(string, string, bool) core.LocalSkinsInspection
	}); ok {
		return svc.InspectLocalSkinsWithRunning(csgo, stateDir, a.cs2Running())
	}
	return a.components.InspectLocalSkins(csgo, stateDir)
}

func (a *App) refreshLocalSkins(syncForm bool) {
	if a.components == nil || a.stateDir() == "" {
		return
	}
	inspection := a.inspectLocalSkins(a.csgoPath(), a.stateDir())
	store, err := a.components.ReadLocalSkinsStore(a.stateDir())
	if err != nil {
		a.fail(err)
		store = core.EmptySkinStore()
	}
	store = core.NormalizeSkinStore(store)
	selection := core.ResolveSteamIDSelection(inspection.SteamIDs, store)
	a.localSkins.Set(inspection)
	a.localSkinsStore.Set(store)
	a.localSkinsSelection.Set(selection)
	customEditing := !syncForm && a.localSkinsManualOpen.Peek() && a.localSkinsAccountChoice.Peek() == localSkinsCustomAccountOption
	if !customEditing {
		a.localSkinsAccountChoice.Set(selection.Selected)
		a.localSkinsManualOpen.Set(false)
	}
	a.syncLocalSkinsSignals()
	a.maybePromptLegacyLocalSkinsLayout()
	if syncForm {
		a.localSkinsManual.Set(store.ManualSteamID)
		a.loadLocalSkinsSlotForm()
	}
}

func (a *App) maybePromptLegacyLocalSkinsLayout() {
	if a.localSkinsLegacyLayoutShown || a.firstRun.Peek() {
		return
	}
	if !a.localSkins.Peek().Plugin.LegacyAddonsLayout {
		return
	}
	a.localSkinsLegacyLayoutShown = true
	a.localSkinsLegacyLayoutOpen.Set(true)
}

func (a *App) localSkinsLegacyLayoutDialog() {
	ui.Dialog(a.localSkinsLegacyLayoutOpen, func(panel ui.Element) {
		dialogColumn(panel, 520, currentTheme().Space(3)).Children(func() {
			ui.Text(a.T("skins.legacyLayoutTitle")).Style(titleStyle())
			ui.Text(a.T("skins.legacyLayoutBody"))
			ui.Row().Style(s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Grow(1))
				ui.PrimaryButton(a.T("common.ok")).OnClick(func() { a.localSkinsLegacyLayoutOpen.Set(false) })
			})
		})
	})
}

func (a *App) selectLocalSkinsAccount(id string) {
	store := a.localSkinsStore.Peek()
	store.SelectedSteamID = id
	saved, err := a.components.SaveLocalSkinsStore(a.csgoPath(), a.stateDir(), store)
	if err != nil {
		a.localSkinsAccountChoice.Set(a.localSkinsSelection.Peek().Selected)
		a.localSkinsError.Set(a.T("skins.saveFailed"))
		return
	}
	a.localSkinsStore.Set(saved)
	selection := core.ResolveSteamIDSelection(a.localSkins.Peek().SteamIDs, saved)
	a.localSkinsSelection.Set(selection)
	a.localSkinsAccountChoice.Set(selection.Selected)
	a.localSkinsManualOpen.Set(false)
	a.localSkinsError.Set("")
	a.localSkinsCopyFeedback.Set("")
	a.localSkinsSaved.Set(false)
	a.localSkinsRestart.Set(false)
	a.loadLocalSkinsSlotForm()
}

func (a *App) useLocalSkinsManualSteamID() {
	id, err := core.ValidateSteamID64(a.localSkinsManual.Peek())
	if err != nil {
		a.localSkinsError.Set(a.T("skins.invalidSteamID"))
		return
	}
	store := a.localSkinsStore.Peek()
	store.SelectedSteamID = id
	store.ManualSteamID = id
	saved, err := a.components.SaveLocalSkinsStore(a.csgoPath(), a.stateDir(), store)
	if err != nil {
		a.localSkinsError.Set(a.T("skins.saveFailed"))
		return
	}
	a.localSkinsStore.Set(saved)
	selection := core.ResolveSteamIDSelection(a.localSkins.Peek().SteamIDs, saved)
	a.localSkinsSelection.Set(selection)
	a.localSkinsAccountChoice.Set(selection.Selected)
	a.localSkinsManualOpen.Set(false)
	a.localSkinsManual.Set(id)
	a.localSkinsError.Set("")
	a.localSkinsCopyFeedback.Set("")
	a.localSkinsSaved.Set(false)
	a.localSkinsRestart.Set(false)
	a.loadLocalSkinsSlotForm()
}

func (a *App) localSkinsRecordError(err error) string {
	var fieldErr *core.SkinFieldError
	if errors.As(err, &fieldErr) {
		switch fieldErr.Field {
		case "def":
			return a.T("skins.errorDef")
		case "paint":
			return a.T("skins.errorPaint")
		case "wear":
			return a.T("skins.errorWear")
		case "seed":
			return a.T("skins.errorSeed")
		case "stattrak":
			return a.T("skins.errorStatTrak")
		case "nametag":
			return a.T("skins.errorNametag")
		case "style":
			return a.T("skins.errorStyle")
		case "tint":
			return a.T("skins.errorTint")
		case "charges":
			return a.T("skins.errorCharges")
		case "musicId":
			return a.T("skins.errorMusicID")
		case "petId":
			return a.T("skins.errorPetID")
		case "uid":
			return a.T("skins.errorUID")
		case "upgradeLevel":
			return a.T("skins.errorUpgradeLevel")
		case "sticker", "stickers":
			return a.T("skins.errorStickers")
		case "keychain", "keychains":
			return a.T("skins.errorKeychains")
		}
	}
	return a.T("skins.invalidRecord")
}

func (a *App) localSkinsLoadoutError(err error) string {
	var parseErr *core.SkinLoadoutParseError
	if errors.As(err, &parseErr) {
		if parseErr.Line > 0 {
			return a.Tf("skins.errorLoadoutLine", map[string]string{"line": strconv.Itoa(parseErr.Line)})
		}
		return a.T("skins.errorLoadoutEmpty")
	}
	return a.localSkinsRecordError(err)
}

func (a *App) localSkinsItemFromForm() (core.SkinInventoryItem, string) {
	def, ok := parseOptionalInt(a.localSkinsDef.Peek())
	if !ok || def == nil {
		return core.SkinInventoryItem{}, a.T("skins.errorDef")
	}
	paint, ok := parseOptionalInt(a.localSkinsPaint.Peek())
	if !ok {
		return core.SkinInventoryItem{}, a.T("skins.errorPaint")
	}
	wear, ok := parseOptionalFloat(a.localSkinsWear.Peek())
	if !ok {
		return core.SkinInventoryItem{}, a.T("skins.errorWear")
	}
	seed, ok := parseOptionalInt(a.localSkinsSeed.Peek())
	if !ok {
		return core.SkinInventoryItem{}, a.T("skins.errorSeed")
	}
	statTrak, ok := parseOptionalInt(a.localSkinsStatTrak.Peek())
	if !ok {
		return core.SkinInventoryItem{}, a.T("skins.errorStatTrak")
	}
	style, ok := parseOptionalInt(a.localSkinsStyle.Peek())
	if !ok {
		return core.SkinInventoryItem{}, a.T("skins.errorStyle")
	}
	tint, ok := parseOptionalInt(a.localSkinsTint.Peek())
	if !ok {
		return core.SkinInventoryItem{}, a.T("skins.errorTint")
	}
	charges, ok := parseOptionalInt(a.localSkinsCharges.Peek())
	if !ok {
		return core.SkinInventoryItem{}, a.T("skins.errorCharges")
	}
	musicID, ok := parseOptionalInt(a.localSkinsMusicID.Peek())
	if !ok {
		return core.SkinInventoryItem{}, a.T("skins.errorMusicID")
	}
	petID, ok := parseOptionalInt(a.localSkinsPetID.Peek())
	if !ok {
		return core.SkinInventoryItem{}, a.T("skins.errorPetID")
	}
	uid, ok := parseOptionalInt(a.localSkinsUID.Peek())
	if !ok {
		return core.SkinInventoryItem{}, a.T("skins.errorUID")
	}
	upgradeLevel, ok := parseOptionalInt(a.localSkinsUpgradeLevel.Peek())
	if !ok {
		return core.SkinInventoryItem{}, a.T("skins.errorUpgradeLevel")
	}
	var souvenir *bool
	if raw := strings.TrimSpace(a.localSkinsSouvenir.Peek()); raw != "" {
		value, err := strconv.ParseBool(raw)
		if err != nil {
			return core.SkinInventoryItem{}, a.T("skins.errorSouvenir")
		}
		souvenir = &value
	}
	var stickers []core.SkinStickerItem
	if raw := strings.TrimSpace(a.localSkinsStickers.Peek()); raw != "" {
		if err := json.Unmarshal([]byte(raw), &stickers); err != nil {
			return core.SkinInventoryItem{}, a.T("skins.errorStickers")
		}
	}
	var keychains []core.SkinKeychainItem
	if raw := strings.TrimSpace(a.localSkinsKeychains.Peek()); raw != "" {
		if err := json.Unmarshal([]byte(raw), &keychains); err != nil {
			return core.SkinInventoryItem{}, a.T("skins.errorKeychains")
		}
	}
	return core.SkinInventoryItem{
		Def:          def,
		Paint:        paint,
		Wear:         wear,
		Seed:         seed,
		Nametag:      a.localSkinsNametag.Peek(),
		StatTrak:     statTrak,
		Style:        style,
		Tint:         tint,
		Charges:      charges,
		MusicID:      musicID,
		PetID:        petID,
		UID:          uid,
		UpgradeLevel: upgradeLevel,
		Souvenir:     souvenir,
		Hash:         a.localSkinsHash.Peek(),
		Stickers:     stickers,
		Keychains:    keychains,
	}, ""
}

func (a *App) saveLocalSkinsEquipment() {
	a.localSkinsSaved.Set(false)
	a.localSkinsCopyFeedback.Set("")
	selection := a.localSkinsSelection.Peek()
	if selection.Selected == "" {
		a.localSkinsError.Set(a.T("skins.needAccount"))
		return
	}
	slot := a.localSkinsSlotDef()
	store := a.localSkinsStore.Peek()
	inventory := core.NormalizeSkinInventory(store.Records[selection.Selected])
	key := ""
	switch slot.Kind {
	case core.SkinSlotKindTeam:
		key = a.localSkinsTeamKey()
	case core.SkinSlotKindLoadout:
		if err := core.ApplySkinLoadoutBatch(&inventory, a.localSkinsLoadoutText.Peek()); err != nil {
			a.localSkinsError.Set(a.localSkinsLoadoutError(err))
			return
		}
		key = strings.TrimSpace(a.localSkinsKey.Peek())
	}
	if slot.ID != core.SkinSlotLoadout {
		item, message := a.localSkinsItemFromForm()
		if message != "" {
			a.localSkinsError.Set(message)
			return
		}
		if slot.Kind == core.SkinSlotKindWeapon {
			if item.Def == nil {
				a.localSkinsError.Set(a.T("skins.errorDef"))
				return
			}
			key = strconv.Itoa(*item.Def)
			loadedKey := strings.TrimSpace(a.localSkinsKey.Peek())
			if _, targetExists := core.GetSkinSlotItem(inventory, slot.ID, key); targetExists && loadedKey != key {
				a.localSkinsError.Set(a.Tf("skins.errorKeyExists", map[string]string{"def": key}))
				return
			}
		}
		if preset := a.localSkinsPreset.Peek(); preset == "" || preset == "custom" {
			existing, _ := core.GetSkinSlotItem(inventory, slot.ID, key)
			item = core.MergeSkinItemUnknownFields(item, existing)
		}
		if err := core.ValidateSkinItem(slot.ID, item); err != nil {
			a.localSkinsError.Set(a.localSkinsRecordError(err))
			return
		}
		if err := core.SetSkinSlotItem(&inventory, slot.ID, key, item); err != nil {
			a.localSkinsError.Set(a.localSkinsRecordError(err))
			return
		}
	}
	if err := core.ValidateSkinInventory(inventory); err != nil {
		a.localSkinsError.Set(a.localSkinsRecordError(err))
		return
	}
	store.Records[selection.Selected] = inventory
	store.SelectedSteamID = selection.Selected
	saved, err := a.components.SaveLocalSkinsStore(a.csgoPath(), a.stateDir(), store)
	if err != nil {
		a.localSkinsError.Set(a.T("skins.saveFailed"))
		return
	}
	a.localSkinsStore.Set(saved)
	a.localSkinsSelection.Set(core.ResolveSteamIDSelection(a.localSkins.Peek().SteamIDs, saved))
	a.localSkinsAccountChoice.Set(a.localSkinsSelection.Peek().Selected)
	if slot.Kind == core.SkinSlotKindWeapon {
		a.localSkinsKey.Set(key)
	}
	a.localSkinsError.Set("")
	a.localSkinsSaved.Set(true)
	a.localSkinsRestart.Set(a.mode.Peek().CS2Running || a.localSkins.Peek().CS2Running)
}

func (a *App) copyLocalSkinsTeamRecord() {
	a.localSkinsSaved.Set(false)
	a.localSkinsCopyFeedback.Set("")
	selection := a.localSkinsSelection.Peek()
	if selection.Selected == "" {
		a.localSkinsError.Set(a.T("skins.needAccount"))
		return
	}
	slot := a.localSkinsSlotDef()
	if slot.Kind != core.SkinSlotKindTeam {
		return
	}
	source := a.localSkinsTeamKey()
	dest := "2"
	if source == "2" {
		dest = "3"
	}
	store := a.localSkinsStore.Peek()
	inventory := core.NormalizeSkinInventory(store.Records[selection.Selected])
	if _, ok := core.GetSkinSlotItem(inventory, slot.ID, source); !ok {
		a.localSkinsError.Set(a.Tf("skins.copyMissing", map[string]string{"team": a.localSkinsTeamLabel(source)}))
		return
	}
	replaced, err := core.CopySkinTeamItem(&inventory, slot.ID, source, dest)
	if err != nil {
		a.localSkinsError.Set(a.T("skins.invalidRecord"))
		return
	}
	store.Records[selection.Selected] = inventory
	store.SelectedSteamID = selection.Selected
	saved, err := a.components.SaveLocalSkinsStore(a.csgoPath(), a.stateDir(), store)
	if err != nil {
		a.localSkinsError.Set(a.T("skins.saveFailed"))
		return
	}
	a.localSkinsStore.Set(saved)
	a.localSkinsSelection.Set(core.ResolveSteamIDSelection(a.localSkins.Peek().SteamIDs, saved))
	a.localSkinsAccountChoice.Set(a.localSkinsSelection.Peek().Selected)
	a.localSkinsError.Set("")
	key := "skins.copyDone"
	if replaced {
		key = "skins.copyReplaced"
	}
	a.localSkinsCopyFeedback.Set(a.Tf(key, map[string]string{"from": a.localSkinsTeamLabel(source), "to": a.localSkinsTeamLabel(dest)}))
	a.localSkinsRestart.Set(a.mode.Peek().CS2Running || a.localSkins.Peek().CS2Running)
}

func (a *App) localSkinsFieldValue(label string) *ui.Signal[string] {
	for _, slot := range core.SupportedSkinSlots {
		for _, field := range slot.Fields {
			if a.localSkinsFieldLabel(field) == label {
				return a.localSkinsFieldSignal(field)
			}
		}
	}
	return nil
}

func (a *App) localSkinsPluginDetailText() string {
	plugin := a.localSkins.Get().Plugin
	if plugin.State == core.LocalSkinPluginStateOutdated {
		return a.T("skins.pluginOutdatedDetail")
	}
	if plugin.State != core.LocalSkinPluginStateBroken {
		return plugin.Detail
	}
	if len(plugin.BrokenPaths) > 0 {
		return a.Tf("skins.pluginBrokenDetail", map[string]string{"paths": strings.Join(plugin.BrokenPaths, ", ")})
	}
	return a.T("skins.pluginBroken")
}

func (a *App) localSkinsPage() {
	ui.Column().Style(sectionStyle()).Children(func() {
		ui.Text(a.T("skins.vacNotice")).Style(s.Of(smallStyle(), s.TextColor(s.Palette.TextMuted)))
		a.localSkinsFeatureCard()
		a.localSkinsPluginCard()
		a.localSkinsAccountCard()
		a.localSkinsEquipmentCard()
		a.localSkinsLegacyCard()
	})
}

func (a *App) localSkinsLegacyCard() {
	ui.Show(func() bool { return a.localSkins.Get().Legacy.Detected }, func() {
		ui.Column().Style(cardStyle()).Children(func() {
			ui.Text(a.T("skins.legacyTitle")).Style(headingStyle())
			ui.Dynamic(func() {
				a.localSkinsLegacySummary(a.localSkins.Get().Legacy)
			})
			ui.Row().Style(s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Grow(1))
				ui.PrimaryButton(a.T("skins.legacyAction")).Disabled(func() bool {
					return a.localSkinsMigrating.Get() || a.localSkinsInstalling.Get() || a.localSkinsUninstalling.Get()
				}).OnClick(func() { a.openLocalSkinsLegacyMigration() })
			})
		})
	})
}

func (a *App) localSkinsFeatureCard() {
	ui.Column().Style(cardStyle()).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(currentTheme().Space(1.5))).Children(func() {
			ui.Text(a.T("skins.featureTitle")).Style(headingStyle())
			infoIcon(func() string { return a.T("skins.featureInfo") })
		})
		ui.Row().Style(s.Gap(currentTheme().Space(2.5)), s.Align(s.Center)).Children(func() {
			ui.Checkbox(a.localSkinsFeature, "").Label(a.T("skins.featureEnable")).Disabled(func() bool {
				return a.localSkinsInstalling.Get() || a.localSkinsUninstalling.Get() || a.localSkinsCS2Running()
			}).OnChange(func() { a.localSkinsFeatureChanged() })
			ui.Text(a.T("skins.featureEnable"))
			ui.Box().Style(s.Grow(1))
			ui.Text(func() string {
				if a.localSkinsFeature.Get() {
					return a.T("skins.featureOn")
				}
				return a.T("skins.featureOff")
			}).Style(s.Of(smallStyle(), s.TextColor(s.Palette.TextMuted)))
		})
		ui.Show(func() bool {
			return a.localSkinsCS2Running()
		}, func() {
			ui.Text(a.T("skins.closeCs2Hint")).Style(s.Of(smallStyle(), s.TextColor(s.Palette.Warning)))
		})
	})
}

func (a *App) localSkinsPluginCard() {
	ui.Column().Style(cardStyle()).Children(func() {
		ui.Text(a.T("skins.plugin")).Style(headingStyle())
		ui.Row().Style(s.Gap(currentTheme().Space(2)), s.Align(s.Center)).Children(func() {
			ui.Text(a.T("skins.status")).Style(s.Of(smallStyle(), s.TextColor(s.Palette.TextMuted)))
			ui.Text(a.localSkinsPluginStatusText())
		})
		ui.Show(func() bool { return a.localSkins.Get().Plugin.LegacyAddonsLayout }, func() {
			ui.Text(a.T("skins.legacyLayoutBody")).Style(s.Of(smallStyle(), s.TextColor(s.Palette.Warning)))
		})
		ui.Show(func() bool {
			plugin := a.localSkins.Get().Plugin
			return a.localSkinsFeature.Get() && !plugin.LegacyAddonsLayout && (plugin.State == core.LocalSkinPluginStateOutdated || plugin.State == core.LocalSkinPluginStateBroken)
		}, func() {
			ui.Row().Style(s.Gap(currentTheme().Space(2)), s.Align(s.Center)).Children(func() {
				ui.PrimaryButton(a.T("skins.updatePlugin")).Disabled(func() bool {
					return a.localSkinsCS2Running() || a.localSkinsInstalling.Get() || a.localSkinsUninstalling.Get() || a.modeTransitioning.Get()
				}).OnClick(func() { a.enableLocalSkinPlugin() })
			})
		})
		ui.Show(func() bool {
			return a.currentMode() == "bots" && a.localSkinsFeature.Get() && a.localSkinsEnable.Get() && !a.localSkins.Get().Plugin.Installed
		}, func() {
			ui.Row().Style(s.Gap(currentTheme().Space(2)), s.Align(s.Center)).Children(func() {
				ui.Text(a.T("skins.statusNotInstalled")).Style(s.Of(smallStyle(), s.TextColor(s.Palette.Warning)))
			})
		})
		ui.Show(func() bool { return a.localSkinsInstallFailed.Get() }, func() {
			ui.Row().Style(s.Gap(currentTheme().Space(2)), s.Align(s.Center)).Children(func() {
				ui.Text(func() string { return a.localSkinsError.Get() }).Style(s.Of(smallStyle(), s.TextColor(s.Palette.Danger)))
				ui.Box().Style(s.Grow(1))
				ui.PrimaryButton(a.T("skins.retryInstall")).Disabled(func() bool {
					return a.localSkinsCS2Running() || a.localSkinsInstalling.Get() || a.localSkinsUninstalling.Get() || a.modeTransitioning.Get()
				}).OnClick(func() { a.retryLocalSkinsReconcile() })
			})
		})

		ui.Dynamic(func() {
			compatibility := a.localSkins.Get().Compatibility
			if compatibility.Descriptor.Platform == "" && len(compatibility.BlockingReasons) == 0 {
				return
			}
			ui.Row().Style(s.Gap(currentTheme().Space(2)), s.Align(s.Center)).Children(func() {
				ui.Text(a.T("skins.compatibility")).Style(s.Of(smallStyle(), s.TextColor(s.Palette.TextMuted)))
				ui.Text(a.localSkinsCompatibilityStatusText())
			})
			if compatibility.Descriptor.Platform != "" || compatibility.Dependencies.UpstreamPatchInstalled || compatibility.Dependencies.RuntimeInstalled || len(compatibility.BlockingReasons) > 0 {
				ui.Row().Style(s.Gap(currentTheme().Space(2)), s.Align(s.Center)).Children(func() {
					ui.Text(a.T("skins.upstreamDependency")).Style(s.Of(smallStyle(), s.TextColor(s.Palette.TextMuted)))
					ui.Text(a.localSkinsDependencyText(compatibility.Dependencies.UpstreamPatchInstalled))
				})
				ui.Row().Style(s.Gap(currentTheme().Space(2)), s.Align(s.Center)).Children(func() {
					ui.Text(a.T("skins.runtimeDependency")).Style(s.Of(smallStyle(), s.TextColor(s.Palette.TextMuted)))
					ui.Text(a.localSkinsDependencyText(compatibility.Dependencies.RuntimeInstalled))
				})
				ui.Row().Style(s.Gap(currentTheme().Space(2)), s.Align(s.Center)).Children(func() {
					ui.Text(a.T("skins.runtimeApiCompatibility")).Style(s.Of(smallStyle(), s.TextColor(s.Palette.TextMuted)))
					ui.Text(a.localSkinsRuntimeAPICompatibilityText())
				})
			}
			for _, reason := range compatibility.BlockingReasons {
				ui.Text(func() string { return a.localSkinsCompatibilityReasonText(reason) }).Style(s.Of(tinyStyle(), s.TextColor(s.Palette.Danger)))
			}
		})
		ui.Show(func() bool { return a.localSkins.Get().Payload.Version != "" }, func() {
			ui.Row().Style(s.Gap(currentTheme().Space(2)), s.Align(s.Center)).Children(func() {
				ui.Text(a.T("skins.payloadVersion")).Style(s.Of(smallStyle(), s.TextColor(s.Palette.TextMuted)))
				ui.Text(func() string { return a.localSkins.Get().Payload.Version })
			})
			ui.Row().Style(s.Gap(currentTheme().Space(2)), s.Align(s.Center)).Children(func() {
				ui.Text(a.T("skins.checksumStatus")).Style(s.Of(smallStyle(), s.TextColor(s.Palette.TextMuted)))
				ui.Text(a.localSkinsPayloadChecksumText())
			})
		})
		ui.Show(func() bool { return a.localSkinsInstalling.Get() }, func() {
			ui.Text(a.T("skins.installing"))
			ui.ProgressBar(func() float64 { return a.localSkinsProgress.Get() }).Label(a.T("skins.installing"))
		})
		ui.Show(func() bool { return a.localSkins.Get().Plugin.DefaultDisabled }, func() {
			ui.Text(a.T("skins.defaultDisabled")).Style(s.Of(smallStyle(), s.TextColor(s.Palette.TextMuted)))
		})
		ui.Show(func() bool {
			plugin := a.localSkins.Get().Plugin
			return plugin.Detail != "" || plugin.State == core.LocalSkinPluginStateBroken || plugin.State == core.LocalSkinPluginStateOutdated
		}, func() {
			ui.Text(func() string { return a.localSkinsPluginDetailText() }).Style(s.Of(tinyStyle(), s.TextColor(s.Palette.Danger)))
		})
		ui.Show(func() bool { return a.mode.Get().Current != "" }, func() {
			ui.Row().Style(s.Gap(currentTheme().Space(2)), s.Align(s.Center)).Children(func() {
				ui.Text(a.T("skins.mode")).Style(s.Of(smallStyle(), s.TextColor(s.Palette.TextMuted)))
				ui.Text(func() string { return a.modeShortLabel(a.mode.Get().Current) })
			})
		})
	})
}

func (a *App) localSkinsAccountIDs() []string {
	ids := make([]string, 0)
	for _, account := range a.localSkins.Get().SteamIDs.Accounts {
		ids = append(ids, account.SteamID64)
	}
	selected := a.localSkinsSelection.Get().Selected
	if selected != "" {
		found := false
		for _, id := range ids {
			if id == selected {
				found = true
				break
			}
		}
		if !found {
			ids = append(ids, selected)
		}
	}
	return append(ids, localSkinsCustomAccountOption)
}

func (a *App) localSkinsAccountLabel(id string) string {
	if id == "" {
		return a.T("skins.selectAccount")
	}
	if id == localSkinsCustomAccountOption {
		return a.T("skins.customAccount")
	}
	var account core.SteamAccount
	found := false
	for _, candidate := range a.localSkins.Get().SteamIDs.Accounts {
		if candidate.SteamID64 == id {
			account = candidate
			found = true
			break
		}
	}
	if !found {
		return id + " · " + a.T("skins.accountUnlisted")
	}
	name := account.Username()
	if name == "" {
		name = a.T("skins.noUsername")
	}
	label := name + " · " + id
	if account.MostRecent {
		label = label + " · " + a.T("skins.mostRecent")
	}
	return label
}

func (a *App) localSkinsAccountCard() {
	ui.Column().Style(cardStyle()).Children(func() {
		ui.Text(a.T("skins.account")).Style(headingStyle())
		ui.Dynamic(func() {
			sel := a.localSkinsSelection.Get()
			if sel.Selected == "" {
				ui.Text(a.T("skins.noAccount"))
			} else {
				ui.Text(a.Tf("skins.selectedAccount", map[string]string{"account": a.localSkinsAccountLabel(sel.Selected)}))
			}
		})
		ui.Show(func() bool { return a.localSkinsSelection.Get().RequiresChoice }, func() {
			ui.Text(a.T("skins.chooseAccount")).Style(s.Of(smallStyle(), s.TextColor(s.Palette.Warning)))
		})
		ui.SelectNamed(a.localSkinsAccountChoice, func() []string {
			return a.localSkinsAccountIDs()
		}, func(id string) string {
			return a.localSkinsAccountLabel(id)
		}).Label(a.T("skins.account")).Style(s.Width(440)).OnChange(func() {
			id := a.localSkinsAccountChoice.Peek()
			if id == localSkinsCustomAccountOption {
				a.localSkinsManual.Set(a.localSkinsStore.Peek().ManualSteamID)
				a.localSkinsManualOpen.Set(true)
				return
			}
			a.localSkinsManualOpen.Set(false)
			if id != "" {
				a.selectLocalSkinsAccount(id)
			}
		})
		ui.Show(func() bool { return a.localSkinsManualOpen.Get() }, func() {
			ui.Row().Style(s.Gap(currentTheme().Space(2)), s.Align(s.Center)).Children(func() {
				ui.TextInput(a.localSkinsManual).Label(a.T("skins.manualLabel")).Placeholder(a.T("skins.manualHint")).Style(s.Width(240))
				ui.Button(a.T("skins.useManual")).OnClick(func() { a.useLocalSkinsManualSteamID() })
			})
		})
		ui.Show(func() bool { return a.localSkinsSelection.Get().MostRecentChanged }, func() {
			ui.Text(func() string {
				sel := a.localSkinsSelection.Get()
				return a.Tf("skins.mostRecentChanged", map[string]string{
					"selected": sel.Selected,
					"recent":   a.localSkins.Get().SteamIDs.MostRecentSteamID,
				})
			}).Style(s.Of(smallStyle(), s.TextColor(s.Palette.Warning)))
		})
		ui.Show(func() bool { return a.localSkinsError.Get() != "" && !a.localSkinsInstallFailed.Get() }, func() {
			ui.Text(func() string { return a.localSkinsError.Get() }).Style(s.Of(smallStyle(), s.TextColor(s.Palette.Danger)))
		})
	})
}

func (a *App) localSkinsEquipmentCard() {
	ui.Column().Style(cardStyle()).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(currentTheme().Space(1.5))).Children(func() {
			ui.Text(a.T("skins.equipment")).Style(headingStyle())
			infoIcon(func() string { return a.T("skins.recordSummary") })
		})
		ui.Row().Style(s.Gap(currentTheme().Space(2)), s.Align(s.Center)).Children(func() {
			ui.Box().Style(s.Grow(1))
			ui.Button(func() string {
				if a.localSkinsEditorOpen.Get() {
					return a.T("skins.hideRecord")
				}
				return a.T("skins.editRecord")
			}).OnClick(func() { a.localSkinsEditorOpen.Set(!a.localSkinsEditorOpen.Get()) })
		})
		ui.Show(func() bool { return a.localSkinsEditorOpen.Get() }, func() {
			ui.Column().Style(s.Gap(currentTheme().Space(3))).Children(func() {
				ui.Row().Style(s.Gap(currentTheme().Space(2.5)), s.Wrap(true), s.Align(s.Center)).Children(func() {
					ui.Column().Style(s.Gap(currentTheme().Space(1))).Children(func() {
						ui.Text(a.T("skins.slot")).Style(s.Of(tinyStyle(), s.TextColor(s.Palette.TextMuted)))
						ui.SelectNamed(a.localSkinsSlot, localSkinsSlotIDs(), func(id string) string {
							return a.T("skins.slot." + id)
						}).Label(a.T("skins.slot")).Style(s.Width(220)).OnChange(func() {
							a.onLocalSkinsSlotChange()
						})
					})
					ui.Column().Style(s.Gap(currentTheme().Space(1))).Children(func() {
						ui.Text(a.T("skins.preset")).Style(s.Of(tinyStyle(), s.TextColor(s.Palette.TextMuted)))
						ui.SelectNamed(a.localSkinsPreset, func() []string {
							return localSkinsPresetIDs(a.localSkinsSlot.Get())
						}, func(id string) string {
							if id == "custom" {
								return a.T("skins.presetCustom")
							}
							if preset, ok := core.SkinPresetByID(id); ok {
								return a.T("skins.preset." + preset.ID)
							}
							return id
						}).Label(a.T("skins.preset")).Style(s.Width(260)).OnChange(func() {
							a.loadLocalSkinsPresetForm()
						})
					})
					ui.Column().Style(s.Gap(currentTheme().Space(1))).Children(func() {
						ui.Text(a.T("skins.team")).Style(s.Of(tinyStyle(), s.TextColor(s.Palette.TextMuted)))
						ui.Segmented(a.localSkinsTeam, a.T("team.ct"), a.T("team.t")).Label(a.T("skins.team")).Style(s.Width(160)).OnChange(func() {
							a.onLocalSkinsTeamChange()
						})
					})
					infoIcon(func() string { return a.T("skins.basicHint") })
				})
				ui.Dynamic(func() {
					_ = a.localSkinsSlot.Get()
					slot := a.localSkinsSlotDef()
					ui.Dynamic(func() {
						_ = a.localSkinsSlot.Get()
						if slot.Kind != core.SkinSlotKindWeapon {
							return
						}
						store := a.localSkinsStore.Get()
						selection := a.localSkinsSelection.Get()
						var inventory core.SkinInventory
						if selection.Selected != "" {
							inventory = core.NormalizeSkinInventory(store.Records[selection.Selected])
						}
						options := localSkinsWeaponKeyOptions(inventory, slot.ID, a.localSkinsKey.Get())
						if len(options) == 0 {
							return
						}
						ui.Column().Style(s.Gap(currentTheme().Space(1))).Children(func() {
							ui.Text(a.T("skins.savedItem")).Style(s.Of(tinyStyle(), s.TextColor(s.Palette.TextMuted)))
							ui.SelectNamed(a.localSkinsKey, func() []string {
								return localSkinsWeaponKeyOptions(inventory, slot.ID, a.localSkinsKey.Get())
							}, func(id string) string {
								return id
							}).Label(a.T("skins.savedItem")).Style(s.Width(160)).OnChange(func() {
								a.onLocalSkinsWeaponSelect()
							})
						})
					})
					if slot.Kind == core.SkinSlotKindLoadout {
						ui.Column().Style(s.Gap(currentTheme().Space(1))).Children(func() {
							ui.Text(a.T("skins.loadoutBatch")).Style(s.Of(tinyStyle(), s.TextColor(s.Palette.TextMuted)))
							ui.TextArea(a.localSkinsLoadoutText).Label(a.T("skins.loadoutBatch")).Style(s.Width(360), s.MinHeight(110))
						})
					} else {
						basic := make([]string, 0, len(slot.Fields))
						advanced := make([]string, 0, len(slot.Fields))
						for _, field := range slot.Fields {
							if isAdvancedLocalSkinsField(field) {
								advanced = append(advanced, field)
							} else {
								basic = append(basic, field)
							}
						}
						if len(basic) > 0 {
							ui.Row().Style(s.Gap(currentTheme().Space(2.5)), s.Wrap(true), s.Align(s.Center)).Children(func() {
								for _, field := range basic {
									a.localSkinsFieldInput(field)
								}
							})
						}
						if len(advanced) > 0 {
							ui.Collapsible(a.T("skins.advancedFields"), a.localSkinsAdvancedOpen, func() {
								ui.Row().Style(s.Gap(currentTheme().Space(2.5)), s.Wrap(true), s.Align(s.Center)).Children(func() {
									for _, field := range advanced {
										a.localSkinsFieldInput(field)
									}
								})
							})
						}
					}
					if slot.Kind == core.SkinSlotKindTeam && a.localSkinsSelection.Get().Selected != "" {
						dest := "2"
						if a.localSkinsTeamKey() == "2" {
							dest = "3"
						}
						ui.Row().Style(s.Gap(currentTheme().Space(2)), s.Align(s.Center)).Children(func() {
							ui.Button(a.Tf("skins.copyTo", map[string]string{"team": a.localSkinsTeamLabel(dest)})).OnClick(func() {
								a.copyLocalSkinsTeamRecord()
							})
						})
					}
				})
				ui.Row().Style(s.Gap(currentTheme().Space(2)), s.Align(s.Center)).Children(func() {
					ui.PrimaryButton(a.T("skins.save")).Disabled(func() bool {
						return a.localSkinsSelection.Get().Selected == ""
					}).OnClick(func() { a.saveLocalSkinsEquipment() })
				})
				ui.Show(func() bool { return a.localSkinsCopyFeedback.Get() != "" }, func() {
					ui.Text(func() string { return a.localSkinsCopyFeedback.Get() }).Style(s.Of(smallStyle(), s.TextColor(s.Palette.Success)))
				})
				ui.Show(func() bool { return a.localSkinsSaved.Get() }, func() {
					ui.Text(a.T("skins.saved")).Style(s.Of(smallStyle(), s.TextColor(s.Palette.Success)))
				})
				ui.Show(func() bool { return a.localSkinsRestart.Get() }, func() {
					ui.Text(a.T("skins.restartRequired")).Style(s.Of(smallStyle(), s.TextColor(s.Palette.Warning)))
				})
			})
		})
	})
}

func isAdvancedLocalSkinsField(field string) bool {
	switch field {
	case "seed", "style", "tint", "souvenir", "hash", "stickers", "keychains", "charges", "musicId", "petId", "upgradeLevel", "uid":
		return true
	}
	return false
}

func (a *App) localSkinsVisibleFieldLabel(field string) string {
	switch field {
	case "wear":
		return a.T("skins.wearLabel")
	case "stattrak":
		return a.T("skins.stattrakLabel")
	case "nametag":
		return a.T("skins.nametagLabel")
	}
	return a.localSkinsFieldLabel(field)
}

func (a *App) localSkinsFieldInput(field string) {
	signal := a.localSkinsFieldSignal(field)
	if signal == nil {
		return
	}
	ui.Column().Style(s.Gap(currentTheme().Space(1))).Children(func() {
		ui.Text(a.localSkinsVisibleFieldLabel(field)).Style(s.Of(tinyStyle(), s.TextColor(s.Palette.TextMuted)))
		input := ui.TextInput(signal)
		if field != "nametag" && field != "hash" && field != "stickers" && field != "keychains" {
			input = input.InputMethod(false)
		}
		input.Label(a.localSkinsFieldLabel(field)).Style(s.Width(localSkinsFieldWidth(field)))
	})
}

func localSkinsFieldWidth(field string) int {
	switch field {
	case "nametag":
		return 220
	case "hash":
		return 220
	case "stickers", "keychains":
		return 300
	default:
		return 120
	}
}
