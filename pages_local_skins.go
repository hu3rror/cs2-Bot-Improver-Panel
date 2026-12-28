package main

import (
	"math"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

func (a *App) localSkinsPluginStatusText() string {
	plugin := a.localSkins.Get().Plugin
	switch plugin.State {
	case core.LocalSkinPluginStateEnabled:
		return a.T("skins.statusEnabled")
	case core.LocalSkinPluginStateDisabled:
		return a.T("skins.statusDisabled")
	case core.LocalSkinPluginStateBroken:
		return a.T("skins.statusBroken")
	default:
		return a.T("skins.statusNotInstalled")
	}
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
	return strconv.Itoa(a.localSkinsTeam.Peek() + 2)
}

func (a *App) loadLocalSkinsKnifeForm() {
	store := a.localSkinsStore.Peek()
	selection := a.localSkinsSelection.Peek()
	var item core.SkinInventoryItem
	if selection.Selected != "" {
		if inventory, ok := store.Records[selection.Selected]; ok {
			item = inventory.Knives[a.localSkinsTeamKey()]
		}
	}
	a.localSkinsDef.Set(intFieldString(item.Def))
	a.localSkinsPaint.Set(intFieldString(item.Paint))
	a.localSkinsWear.Set(floatFieldString(item.Wear))
	a.localSkinsSeed.Set(intFieldString(item.Seed))
	a.localSkinsNametag.Set(item.Nametag)
	a.localSkinsStatTrak.Set(intFieldString(item.StatTrak))
}

func (a *App) refreshLocalSkins(syncForm bool) {
	if a.components == nil || a.stateDir() == "" {
		return
	}
	inspection := a.components.InspectLocalSkins(a.csgoPath(), a.stateDir())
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
	if syncForm {
		a.localSkinsManual.Set(store.ManualSteamID)
		a.loadLocalSkinsKnifeForm()
	}
}

func (a *App) selectLocalSkinsAccount(id string) {
	store := a.localSkinsStore.Peek()
	store.SelectedSteamID = id
	saved, err := a.components.SaveLocalSkinsStore(a.stateDir(), store)
	if err != nil {
		a.localSkinsError.Set(a.T("skins.saveFailed"))
		return
	}
	a.localSkinsStore.Set(saved)
	a.localSkinsSelection.Set(core.ResolveSteamIDSelection(a.localSkins.Peek().SteamIDs, saved))
	a.localSkinsError.Set("")
	a.localSkinsSaved.Set(false)
	a.localSkinsRestart.Set(false)
	a.loadLocalSkinsKnifeForm()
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
	saved, err := a.components.SaveLocalSkinsStore(a.stateDir(), store)
	if err != nil {
		a.localSkinsError.Set(a.T("skins.saveFailed"))
		return
	}
	a.localSkinsStore.Set(saved)
	a.localSkinsSelection.Set(core.ResolveSteamIDSelection(a.localSkins.Peek().SteamIDs, saved))
	a.localSkinsManual.Set(id)
	a.localSkinsError.Set("")
	a.localSkinsSaved.Set(false)
	a.localSkinsRestart.Set(false)
	a.loadLocalSkinsKnifeForm()
}

func (a *App) saveLocalSkinsKnife() {
	selection := a.localSkinsSelection.Peek()
	if selection.Selected == "" {
		a.localSkinsError.Set(a.T("skins.needAccount"))
		return
	}
	def, ok := parseOptionalInt(a.localSkinsDef.Peek())
	if !ok || def == nil || *def < 1 || *def > 65535 {
		a.localSkinsError.Set(a.T("skins.errorDef"))
		return
	}
	paint, ok := parseOptionalInt(a.localSkinsPaint.Peek())
	if !ok || (paint != nil && (*paint < 0 || *paint > 1000000)) {
		a.localSkinsError.Set(a.T("skins.errorPaint"))
		return
	}
	wear, ok := parseOptionalFloat(a.localSkinsWear.Peek())
	if !ok || (wear != nil && (*wear < 0 || *wear > 1)) {
		a.localSkinsError.Set(a.T("skins.errorWear"))
		return
	}
	seed, ok := parseOptionalInt(a.localSkinsSeed.Peek())
	if !ok || (seed != nil && (*seed < 0 || *seed > 1000)) {
		a.localSkinsError.Set(a.T("skins.errorSeed"))
		return
	}
	statTrak, ok := parseOptionalInt(a.localSkinsStatTrak.Peek())
	if !ok || (statTrak != nil && (*statTrak < -1 || *statTrak > math.MaxInt32)) {
		a.localSkinsError.Set(a.T("skins.errorStatTrak"))
		return
	}
	item := core.SkinInventoryItem{
		Def:      def,
		Paint:    paint,
		Wear:     wear,
		Seed:     seed,
		Nametag:  a.localSkinsNametag.Peek(),
		StatTrak: statTrak,
	}
	store := a.localSkinsStore.Peek()
	inventory := core.NormalizeSkinInventory(store.Records[selection.Selected])
	inventory.Knives[a.localSkinsTeamKey()] = item
	if err := core.ValidateSkinInventory(inventory); err != nil {
		a.localSkinsError.Set(a.T("skins.invalidRecord"))
		return
	}
	store.Records[selection.Selected] = inventory
	store.SelectedSteamID = selection.Selected
	saved, err := a.components.SaveLocalSkinsStore(a.stateDir(), store)
	if err != nil {
		a.localSkinsError.Set(a.T("skins.saveFailed"))
		return
	}
	a.localSkinsStore.Set(saved)
	a.localSkinsSelection.Set(core.ResolveSteamIDSelection(a.localSkins.Peek().SteamIDs, saved))
	a.localSkinsError.Set("")
	a.localSkinsSaved.Set(true)
	a.localSkinsRestart.Set(a.mode.Peek().CS2Running || a.localSkins.Peek().CS2Running)
}

func (a *App) localSkinsFieldValue(label string) *ui.Signal[string] {
	switch label {
	case a.T("skins.def"):
		return a.localSkinsDef
	case a.T("skins.paint"):
		return a.localSkinsPaint
	case a.T("skins.wear"):
		return a.localSkinsWear
	case a.T("skins.seed"):
		return a.localSkinsSeed
	case a.T("skins.nametag"):
		return a.localSkinsNametag
	case a.T("skins.stattrak"):
		return a.localSkinsStatTrak
	}
	return nil
}

func (a *App) localSkinsPage() {
	ui.Column().Style(sectionStyle()).Children(func() {
		a.localSkinsPluginCard()
		a.localSkinsAccountCard()
		a.localSkinsKnifeCard()
	})
}

func (a *App) localSkinsPluginCard() {
	ui.Column().Style(cardStyle()).Children(func() {
		ui.Text(a.T("skins.plugin")).Style(headingStyle())
		ui.Row().Style(s.Gap(currentTheme().Space(2)), s.Align(s.Center)).Children(func() {
			ui.Text(a.T("skins.status")).Style(s.Of(smallStyle(), s.TextColor(s.Palette.TextMuted)))
			ui.Text(a.localSkinsPluginStatusText())
		})
		ui.Show(func() bool { return a.localSkins.Get().Plugin.DefaultDisabled }, func() {
			ui.Text(a.T("skins.defaultDisabled")).Style(s.Of(smallStyle(), s.TextColor(s.Palette.TextMuted)))
		})
		ui.Show(func() bool { return a.localSkins.Get().Plugin.Detail != "" }, func() {
			ui.Text(func() string { return a.localSkins.Get().Plugin.Detail }).Style(s.Of(tinyStyle(), s.TextColor(s.Palette.Danger)))
		})
		ui.Show(func() bool { return a.mode.Get().Current != "" }, func() {
			ui.Row().Style(s.Gap(currentTheme().Space(2)), s.Align(s.Center)).Children(func() {
				ui.Text(a.T("skins.mode")).Style(s.Of(smallStyle(), s.TextColor(s.Palette.TextMuted)))
				ui.Text(func() string { return a.mode.Get().Current })
			})
		})
	})
}

func (a *App) localSkinsAccountCard() {
	ui.Column().Style(cardStyle()).Children(func() {
		ui.Text(a.T("skins.account")).Style(headingStyle())
		ui.Dynamic(func() {
			sel := a.localSkinsSelection.Get()
			if sel.Selected == "" {
				ui.Text(a.T("skins.noAccount"))
			} else {
				ui.Text(a.Tf("skins.selectedAccount", map[string]string{"id": sel.Selected}))
			}
		})
		ui.Show(func() bool { return a.localSkinsSelection.Get().RequiresChoice }, func() {
			ui.Text(a.T("skins.chooseAccount")).Style(s.Of(smallStyle(), s.TextColor(s.Palette.Warning)))
		})
		ui.Dynamic(func() {
			for _, account := range a.localSkins.Get().SteamIDs.Accounts {
				account := account
				ui.Row().Style(s.Gap(currentTheme().Space(2.5)), s.Align(s.Center)).Children(func() {
					ui.Text(account.SteamID64)
					ui.Show(func() bool { return account.MostRecent }, func() {
						ui.Text(a.T("skins.mostRecent")).Style(s.Of(tinyStyle(), s.TextColor(s.Palette.TextMuted)))
					})
					ui.Button(a.T("skins.select")).OnClick(func() { a.selectLocalSkinsAccount(account.SteamID64) })
				})
			}
		})
		ui.Row().Style(s.Gap(currentTheme().Space(2)), s.Align(s.Center)).Children(func() {
			ui.TextInput(a.localSkinsManual).Label(a.T("skins.manualLabel")).Placeholder(a.T("skins.manualHint")).Style(s.Width(240))
			ui.Button(a.T("skins.useManual")).OnClick(func() { a.useLocalSkinsManualSteamID() })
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
		ui.Show(func() bool { return a.localSkinsError.Get() != "" }, func() {
			ui.Text(func() string { return a.localSkinsError.Get() }).Style(s.Of(smallStyle(), s.TextColor(s.Palette.Danger)))
		})
	})
}

func (a *App) localSkinsKnifeCard() {
	ui.Column().Style(cardStyle()).Children(func() {
		ui.Text(a.T("skins.knife")).Style(headingStyle())
		ui.Segmented(a.localSkinsTeam, a.T("skins.ct"), a.T("skins.t")).Label(a.T("skins.knife")).Style(s.Width(160)).OnChange(func() {
			a.loadLocalSkinsKnifeForm()
			a.localSkinsError.Set("")
			a.localSkinsSaved.Set(false)
			a.localSkinsRestart.Set(false)
		})
		ui.Row().Style(s.Gap(currentTheme().Space(2.5)), s.Wrap(true), s.Align(s.Center)).Children(func() {
			ui.TextInput(a.localSkinsDef).InputMethod(false).Label(a.T("skins.def")).Style(s.Width(120))
			ui.TextInput(a.localSkinsPaint).InputMethod(false).Label(a.T("skins.paint")).Style(s.Width(120))
			ui.TextInput(a.localSkinsWear).Label(a.T("skins.wear")).Style(s.Width(120))
			ui.TextInput(a.localSkinsSeed).InputMethod(false).Label(a.T("skins.seed")).Style(s.Width(120))
			ui.TextInput(a.localSkinsStatTrak).InputMethod(false).Label(a.T("skins.stattrak")).Style(s.Width(120))
			ui.TextInput(a.localSkinsNametag).Label(a.T("skins.nametag")).Style(s.Width(220))
		})
		ui.Row().Style(s.Gap(currentTheme().Space(2)), s.Align(s.Center)).Children(func() {
			ui.PrimaryButton(a.T("skins.save")).Disabled(func() bool {
				return a.localSkinsSelection.Get().Selected == ""
			}).OnClick(func() { a.saveLocalSkinsKnife() })
		})
		ui.Show(func() bool { return a.localSkinsSaved.Get() }, func() {
			ui.Text(a.T("skins.saved")).Style(s.Of(smallStyle(), s.TextColor(s.Palette.Success)))
		})
		ui.Show(func() bool { return a.localSkinsRestart.Get() }, func() {
			ui.Text(a.T("skins.restartRequired")).Style(s.Of(smallStyle(), s.TextColor(s.Palette.Warning)))
		})
	})
}
