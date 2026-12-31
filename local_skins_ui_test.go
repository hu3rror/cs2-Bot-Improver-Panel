package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

func localSkinsTestApp(t *testing.T, csgo string) (*App, *ui.Tester) {
	t.Helper()
	cfg := core.DefaultConfig()
	cfg.FirstRunDone = true
	cfg.Language = "english"
	cfg.CSGOPath = csgo
	a := newApp(filepath.Join(t.TempDir(), "config.json"), cfg)
	a.refresh(true)
	tt := ui.NewTester(a.view, 1000, 1200)
	tt.Frame()
	return a, tt
}

func localSkinsFixture(t *testing.T, login string) (string, string) {
	t.Helper()
	requireIsolatedSteam(t)
	root := t.TempDir()
	t.Setenv("HOME", root)
	steamRoot := filepath.Join(root, "Steam")
	csgo := filepath.Join(steamRoot, "steamapps", "common", "Counter-Strike Global Offensive", "game", "csgo")
	if err := os.MkdirAll(filepath.Join(csgo, "cfg"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(csgo, "gameinfo.gi"), []byte("Game\tcsgo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	loginPath := filepath.Join(steamRoot, "config", "loginusers.vdf")
	if err := os.MkdirAll(filepath.Dir(loginPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(loginPath, []byte(login), 0o644); err != nil {
		t.Fatal(err)
	}
	return csgo, loginPath
}

func singleAccountLogin(id string) string {
	return `"users"
{
	"` + id + `"
	{
		"MostRecent" "1"
	}
}`
}

func openLocalSkins(t *testing.T, a *App, tt *ui.Tester) {
	t.Helper()
	if err := tt.Click(a.T("nav.gameplay")); err != nil {
		t.Fatalf("click Customize: %v", err)
	}
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleRadio, a.T("skins.title"))
	if !ok {
		t.Fatalf("Local skins tab missing: %v", tt.AccessAll())
	}
	tt.ClickAt(info.Bounds.Center())
	tt.Frame()
	if a.page.Peek() != pageGameplay || a.gameplayTab.Peek() != gameplayTabLocalSkins {
		t.Fatalf("page = %q tab = %d", a.page.Peek(), a.gameplayTab.Peek())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, a.T("skins.editRecord")); ok {
		if err := tt.Click(a.T("skins.editRecord")); err != nil {
			t.Fatalf("open skin record editor: %v", err)
		}
		tt.Frame()
	}
}

func localSkinsClickSave(t *testing.T, a *App, tt *ui.Tester) error {
	t.Helper()
	bounds := tt.Image().Bounds()
	point := ui.Point{X: float32(bounds.Dx()) / 2, Y: float32(bounds.Dy()) / 2}
	tt.Scroll(point, 0, 10000)
	if _, ok := tt.AccessByRole(ui.RoleButton, a.T("skins.editRecord")); ok {
		if err := tt.Click(a.T("skins.editRecord")); err != nil {
			t.Fatalf("open skin record editor: %v", err)
		}
		tt.Frame()
		tt.Scroll(point, 0, 10000)
	}
	return tt.Click(a.T("skins.save"))
}

func fillLocalSkinsKnife(t *testing.T, a *App, def, paint, wear, seed, nametag, stattrak string) {
	t.Helper()
	values := map[string]string{
		a.T("skins.def"):      def,
		a.T("skins.paint"):    paint,
		a.T("skins.wear"):     wear,
		a.T("skins.seed"):     seed,
		a.T("skins.nametag"):  nametag,
		a.T("skins.stattrak"): stattrak,
	}
	for label, value := range values {
		sig := a.localSkinsFieldValue(label)
		if sig == nil {
			t.Fatalf("field %q missing", label)
		}
		sig.Set(value)
	}
}

func TestLocalSkinsPageSidebar(t *testing.T) {
	a, tt := localSkinsTestApp(t, "")
	openLocalSkins(t, a, tt)
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, a.T("skins.title")); ok {
		t.Fatalf("Local skins sidebar item still present: %v", tt.AccessAll())
	}
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, a.T("nav.gameplay")); !ok {
		t.Fatalf("Customize sidebar item missing: %v", tt.AccessAll())
	}
	tab, ok := tt.AccessByRole(ui.RoleRadio, a.T("skins.title"))
	if !ok || !tab.Checked {
		t.Fatalf("Local skins tab missing or not selected: %+v ok=%v", tab, ok)
	}
}

func TestLocalSkinsPageSavesKnifeAndRestartNotice(t *testing.T) {
	const id = "76561198000000001"
	csgo, login := localSkinsFixture(t, singleAccountLogin(id))
	a, tt := localSkinsTestApp(t, csgo)
	openLocalSkins(t, a, tt)
	for _, want := range []string{id, a.T("skins.defaultDisabled")} {
		if !tt.HasText(want) {
			t.Fatalf("missing %q: %v", want, tt.Texts())
		}
	}
	mode := a.mode.Peek()
	mode.CS2Running = true
	a.mode.Set(mode)
	fillLocalSkinsKnife(t, a, "507", "1234", "0.05", "321", "test knife", "12")
	tt.Frame()
	if err := localSkinsClickSave(t, a, tt); err != nil {
		t.Fatalf("save: %v", err)
	}
	tt.Frame()
	store, err := core.LoadSkinStore(a.stateDir())
	if err != nil {
		t.Fatal(err)
	}
	item := store.Records[id].Knives["3"]
	if item.Def == nil || *item.Def != 507 || item.Paint == nil || *item.Paint != 1234 ||
		item.Wear == nil || *item.Wear != 0.05 || item.Seed == nil || *item.Seed != 321 ||
		item.Nametag != "test knife" || item.StatTrak == nil || *item.StatTrak != 12 {
		t.Fatalf("saved knife = %+v", item)
	}
	if !tt.HasText(a.T("skins.restartRequired")) {
		t.Fatalf("restart notice missing: %v", tt.Texts())
	}
	if got, _ := os.ReadFile(filepath.Join(csgo, "gameinfo.gi")); string(got) != "Game\tcsgo\n" {
		t.Fatalf("gameinfo changed: %q", got)
	}
	if got, _ := os.ReadFile(login); string(got) != singleAccountLogin(id) {
		t.Fatalf("loginusers changed: %q", got)
	}
	a.cfg.BotItems.Skins = false
	b, _ := os.ReadFile(filepath.Join(csgo, "cfg", "bot_randomizer.cfg"))
	if len(b) != 0 {
		t.Fatalf("game cfg changed: %q", b)
	}
	a2 := newApp(a.cfgPath, a.cfg)
	a2.refresh(true)
	loaded := a2.localSkinsStore.Peek()
	got := loaded.Records[id].Knives["3"]
	if got.Def == nil || *got.Def != 507 || got.Nametag != "test knife" || got.StatTrak == nil || *got.StatTrak != 12 {
		t.Fatalf("restart reload = %+v", got)
	}
	if a2.localSkinsSelection.Peek().Selected != id {
		t.Fatalf("selection after restart = %+v", a2.localSkinsSelection.Peek())
	}
}

func TestLocalSkinsValidationPreventsSave(t *testing.T) {
	const id = "76561198000000001"
	csgo, _ := localSkinsFixture(t, singleAccountLogin(id))
	a, tt := localSkinsTestApp(t, csgo)
	openLocalSkins(t, a, tt)
	fillLocalSkinsKnife(t, a, "507", "0", "2", "", "", "")
	tt.Frame()
	if err := localSkinsClickSave(t, a, tt); err != nil {
		t.Fatalf("save: %v", err)
	}
	tt.Frame()
	if !tt.HasText(a.T("skins.errorWear")) {
		t.Fatalf("validation error missing: %v", tt.Texts())
	}
	if _, err := os.Stat(core.SkinStorePath(a.stateDir())); !os.IsNotExist(err) {
		t.Fatalf("invalid save created store: %v", err)
	}
}

func TestLocalSkinsMultipleAccountsManualAndMostRecentNotice(t *testing.T) {
	const first = "76561198000000001"
	const second = "76561198000000002"
	const manual = "76561198000000003"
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
	csgo, loginPath := localSkinsFixture(t, login)
	a, tt := localSkinsTestApp(t, csgo)
	openLocalSkins(t, a, tt)
	if !a.localSkinsSelection.Peek().RequiresChoice {
		t.Fatalf("multiple accounts did not require choice: %+v", a.localSkinsSelection.Peek())
	}
	if !tt.HasText(a.T("skins.chooseAccount")) {
		t.Fatalf("choice prompt missing: %v", tt.Texts())
	}
	if err := tt.Click(a.T("skins.select")); err != nil {
		t.Fatalf("select account: %v", err)
	}
	tt.Frame()
	if a.localSkinsSelection.Peek().Selected != first {
		t.Fatalf("selected = %+v, want %s", a.localSkinsSelection.Peek(), first)
	}
	updated := `"users"
{
	"` + first + `"
	{
		"MostRecent" "0"
	}
	"` + second + `"
	{
		"MostRecent" "1"
	}
}`
	if err := os.WriteFile(loginPath, []byte(updated), 0o644); err != nil {
		t.Fatal(err)
	}
	a.refresh(true)
	tt.Frame()
	sel := a.localSkinsSelection.Peek()
	if sel.Selected != first || !sel.MostRecentChanged {
		t.Fatalf("selection changed on most-recent update: %+v", sel)
	}
	wantNotice := a.Tf("skins.mostRecentChanged", map[string]string{"selected": first, "recent": second})
	if !tt.HasText(wantNotice) {
		t.Fatalf("most-recent notice missing: %v", tt.Texts())
	}
	a.localSkinsManual.Set("123")
	tt.Frame()
	if err := tt.Click(a.T("skins.useManual")); err != nil {
		t.Fatalf("use invalid manual: %v", err)
	}
	tt.Frame()
	if !tt.HasText(a.T("skins.invalidSteamID")) {
		t.Fatalf("invalid manual error missing: %v", tt.Texts())
	}
	if a.localSkinsSelection.Peek().Selected != first {
		t.Fatalf("invalid manual changed selection")
	}
	a.localSkinsManual.Set(manual)
	tt.Frame()
	if err := tt.Click(a.T("skins.useManual")); err != nil {
		t.Fatalf("use manual: %v", err)
	}
	tt.Frame()
	store := a.localSkinsStore.Peek()
	if store.SelectedSteamID != manual || store.ManualSteamID != manual || a.localSkinsSelection.Peek().Selected != manual {
		t.Fatalf("manual selection not remembered: %+v", store)
	}
	a2 := newApp(a.cfgPath, a.cfg)
	a2.refresh(true)
	if a2.localSkinsSelection.Peek().Selected != manual || a2.localSkinsStore.Peek().ManualSteamID != manual {
		t.Fatalf("manual selection lost after restart: %+v", a2.localSkinsSelection.Peek())
	}
}

func TestLocalSkinsPluginStatusComesFromService(t *testing.T) {
	csgo, _ := localSkinsFixture(t, singleAccountLogin("76561198000000001"))
	cfg := core.DefaultConfig()
	cfg.FirstRunDone = true
	cfg.Language = "english"
	cfg.CSGOPath = csgo
	cfg.LocalSkinsFeatureEnabled = true
	cfg.LocalSkinsBotLoad = false
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	a := newApp(cfgPath, cfg)
	svc := &fakeUpstreamService{}
	called := false
	checksum := core.LocalSkinPluginChecksumVerified
	svc.inspectLocalSkinsFn = func(gotCSGO, gotState string) core.LocalSkinsInspection {
		called = true
		if gotCSGO != csgo || gotState != filepath.Dir(cfgPath) {
			t.Fatalf("inspect args = %q, %q", gotCSGO, gotState)
		}
		return core.LocalSkinsInspection{
			Plugin: core.LocalSkinPluginStatus{
				Component:       core.LocalSkinPluginComponentID,
				State:           core.LocalSkinPluginStateDisabled,
				Installed:       true,
				DefaultDisabled: true,
			},
			Payload: core.LocalSkinPluginPayloadStatus{
				Version:        core.LocalSkinPluginVersion,
				ChecksumStatus: checksum,
			},
			SteamIDs: core.SteamIDDetection{Accounts: []core.SteamAccount{{SteamID64: "76561198000000001", MostRecent: true}}},
		}
	}
	a.components = svc
	a.refresh(true)
	tt := ui.NewTester(a.view, 1000, 1200)
	tt.Frame()
	openLocalSkins(t, a, tt)
	if !called {
		t.Fatal("component lifecycle service was not asked for plugin status")
	}
	if !tt.HasText(a.T("skins.statusStored")) || !tt.HasText(a.T("skins.defaultDisabled")) {
		t.Fatalf("service plugin status not shown: %v", tt.Texts())
	}
	if !tt.HasText(core.LocalSkinPluginVersion) || !tt.HasText(a.T("skins.checksumVerified")) {
		t.Fatalf("payload version or checksum status not shown: %v", tt.Texts())
	}
	for _, tc := range []struct {
		status string
		key    string
	}{
		{core.LocalSkinPluginChecksumMismatch, "skins.checksumMismatch"},
		{"", "st.unverified"},
	} {
		checksum = tc.status
		a.refresh(true)
		tt.Frame()
		if !tt.HasText(a.T(tc.key)) {
			t.Fatalf("checksum status %q not shown: %v", tc.status, tt.Texts())
		}
	}
}

func TestLocalSkinsCompatibilityStatusComesFromService(t *testing.T) {
	csgo, _ := localSkinsFixture(t, singleAccountLogin("76561198000000001"))
	cfg := core.DefaultConfig()
	cfg.FirstRunDone = true
	cfg.Language = "english"
	cfg.CSGOPath = csgo
	cfg.LocalSkinsFeatureEnabled = true
	cfg.LocalSkinsBotLoad = false
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	a := newApp(cfgPath, cfg)
	svc := &fakeUpstreamService{}
	compatibility := core.LocalSkinCompatibilityStatus{
		Compatible: false,
		Platform:   core.PlatformWindows,
		Descriptor: core.LocalSkinCompatibilityDescriptor{
			Platform: core.PlatformWindows,
			RuntimeDependency: core.LocalSkinRuntimeDependency{
				Name:             core.LocalSkinRequiredRuntimeName,
				Version:          core.LocalSkinRequiredRuntimeVersion,
				PluginAPI:        core.LocalSkinPluginAPIVersion,
				APICompatibility: core.LocalSkinRuntimeAPIUnverified,
			},
		},
		Dependencies: core.LocalSkinDependencyStatus{
			UpstreamPatchInstalled: false,
			RuntimeInstalled:       true,
		},
		BlockingReasons: []core.LocalSkinBlockingReason{{
			Code:    core.LocalSkinCompatibilityReasonMissingUpstreamPatch,
			Message: "service message",
		}},
	}
	svc.inspectLocalSkinsFn = func(gotCSGO, gotState string) core.LocalSkinsInspection {
		return core.LocalSkinsInspection{
			Plugin: core.LocalSkinPluginStatus{
				Component:       core.LocalSkinPluginComponentID,
				State:           core.LocalSkinPluginStateDisabled,
				Installed:       true,
				DefaultDisabled: true,
			},
			Payload:       core.LocalSkinPluginPayloadStatus{Version: core.LocalSkinPluginVersion, ChecksumStatus: core.LocalSkinPluginChecksumVerified},
			Compatibility: compatibility,
			SteamIDs:      core.SteamIDDetection{Accounts: []core.SteamAccount{{SteamID64: "76561198000000001", MostRecent: true}}},
		}
	}
	a.components = svc
	a.refresh(true)
	tt := ui.NewTester(a.view, 1000, 1200)
	tt.Frame()
	openLocalSkins(t, a, tt)
	for _, key := range []string{
		"skins.compatibility",
		"skins.compatibilityBlocked",
		"skins.upstreamDependency",
		"skins.runtimeDependency",
		"skins.dependencyMissing",
		"skins.dependencyInstalled",
		"skins.runtimeApiCompatibility",
		"st.unverified",
	} {
		if !tt.HasText(a.T(key)) {
			t.Fatalf("missing %q (%s): %v", key, a.T(key), tt.Texts())
		}
	}
	if !tt.HasText("service message") {
		t.Fatalf("service reason message not shown: %v", tt.Texts())
	}
	compatibility.Compatible = true
	compatibility.BlockingReasons = nil
	compatibility.Dependencies.UpstreamPatchInstalled = true
	a.refresh(true)
	tt.Frame()
	if !tt.HasText(a.T("skins.compatibilityCompatible")) {
		t.Fatalf("compatible status not shown: %v", tt.Texts())
	}
	if tt.HasText(a.T("skins.compatibilityBlocked")) || tt.HasText("service message") {
		t.Fatalf("blocked status survived service refresh: %v", tt.Texts())
	}
}
