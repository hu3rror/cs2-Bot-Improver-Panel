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

func localSkinsChooseAccount(t *testing.T, a *App, tt *ui.Tester, id string) {
	t.Helper()
	button, ok := tt.AccessByRole(ui.RolePopUpButton, a.T("skins.account"))
	if !ok {
		t.Fatalf("account dropdown missing: %v", tt.AccessAll())
	}
	tt.ClickAt(button.Bounds.Center())
	tt.Frame()
	label := a.localSkinsAccountLabel(id)
	if err := tt.Click(label); err != nil {
		t.Fatalf("choose account %q: %v", label, err)
	}
	tt.Frame()
}

func localSkinsOpenCustomAccount(t *testing.T, a *App, tt *ui.Tester) {
	t.Helper()
	button, ok := tt.AccessByRole(ui.RolePopUpButton, a.T("skins.account"))
	if !ok {
		t.Fatalf("account dropdown missing: %v", tt.AccessAll())
	}
	tt.ClickAt(button.Bounds.Center())
	tt.Frame()
	if err := tt.Click(a.T("skins.customAccount")); err != nil {
		t.Fatalf("choose custom account option: %v", err)
	}
	tt.Frame()
}

func localSkinsFillManualField(t *testing.T, a *App, tt *ui.Tester, value string) {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleTextField, a.T("skins.manualLabel"))
	if !ok {
		t.Fatalf("manual SteamID64 field missing: %v", tt.AccessAll())
	}
	tt.ClickAt(info.Bounds.Center())
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type(value)
	tt.Frame()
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
	if _, ok := tt.AccessByRole(ui.RoleTextField, a.T("skins.manualLabel")); ok {
		t.Fatalf("manual SteamID64 field visible by default: %v", tt.Texts())
	}
	if !a.localSkinsSelection.Peek().RequiresChoice {
		t.Fatalf("multiple accounts did not require choice: %+v", a.localSkinsSelection.Peek())
	}
	if !tt.HasText(a.T("skins.chooseAccount")) {
		t.Fatalf("choice prompt missing: %v", tt.Texts())
	}
	localSkinsChooseAccount(t, a, tt, first)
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
	localSkinsOpenCustomAccount(t, a, tt)
	localSkinsFillManualField(t, a, tt, "123")
	if err := tt.Click(a.T("skins.useManual")); err != nil {
		t.Fatalf("use invalid manual: %v", err)
	}
	tt.Frame()
	if !tt.HasText(a.T("skins.invalidSteamID")) {
		t.Fatalf("invalid manual error missing: %v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleTextField, a.T("skins.manualLabel")); !ok {
		t.Fatalf("manual field hid after invalid input")
	}
	if a.localSkinsSelection.Peek().Selected != first {
		t.Fatalf("invalid manual changed selection")
	}
	localSkinsFillManualField(t, a, tt, manual)
	if err := tt.Click(a.T("skins.useManual")); err != nil {
		t.Fatalf("use manual: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTextField, a.T("skins.manualLabel")); ok {
		t.Fatalf("manual field stayed visible after successful apply")
	}
	store := a.localSkinsStore.Peek()
	if store.SelectedSteamID != manual || store.ManualSteamID != manual || a.localSkinsSelection.Peek().Selected != manual {
		t.Fatalf("manual selection not remembered: %+v", store)
	}
	manualLabel := a.localSkinsAccountLabel(manual)
	if !tt.HasText(manualLabel) {
		t.Fatalf("manual account label missing: %q", manualLabel)
	}
	button, ok := tt.AccessByRole(ui.RolePopUpButton, a.T("skins.account"))
	if !ok {
		t.Fatalf("account dropdown missing after manual selection: %v", tt.AccessAll())
	}
	tt.ClickAt(button.Bounds.Center())
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleListItem, manualLabel); !ok {
		t.Fatalf("manual account missing from dropdown options: %v", tt.AccessAll())
	}
	a2 := newApp(a.cfgPath, a.cfg)
	a2.refresh(true)
	if a2.localSkinsSelection.Peek().Selected != manual || a2.localSkinsStore.Peek().ManualSteamID != manual {
		t.Fatalf("manual selection lost after restart: %+v", a2.localSkinsSelection.Peek())
	}
	if err := tt.Click(a.localSkinsAccountLabel(first)); err != nil {
		t.Fatalf("return to detected account: %v", err)
	}
	tt.Frame()
	if a.localSkinsSelection.Peek().Selected != first {
		t.Fatalf("dropdown did not switch back from manual selection")
	}
	a3 := newApp(a.cfgPath, a.cfg)
	a3.refresh(true)
	if a3.localSkinsSelection.Peek().Selected != first {
		t.Fatalf("detected selection lost after restart: %+v", a3.localSkinsSelection.Peek())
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

func TestLocalSkinsAccountDropdownShowsUsernamesFallbackAndDuplicates(t *testing.T) {
	const first = "76561198000000001"
	const second = "76561198000000002"
	const third = "76561198000000003"
	const fourth = "76561198000000004"
	login := `"users"
{
	"` + first + `"
	{
		"AccountName" "shared_login_one"
		"PersonaName" "Shared"
		"MostRecent" "1"
	}
	"` + second + `"
	{
		"AccountName" "shared_login_two"
		"PersonaName" "Shared"
		"MostRecent" "0"
	}
	"` + third + `"
	{
		"AccountName" "login_only"
		"MostRecent" "0"
	}
	"` + fourth + `"
	{
		"MostRecent" "0"
	}
}`
	csgo, _ := localSkinsFixture(t, login)
	a, tt := localSkinsTestApp(t, csgo)
	openLocalSkins(t, a, tt)
	button, ok := tt.AccessByRole(ui.RolePopUpButton, a.T("skins.account"))
	if !ok {
		t.Fatalf("account dropdown missing: %v", tt.AccessAll())
	}
	if button.Value != a.T("skins.selectAccount") {
		t.Fatalf("empty dropdown value = %q", button.Value)
	}
	tt.ClickAt(button.Bounds.Center())
	tt.Frame()
	for id, want := range map[string]string{
		first:  "Shared · " + first + " · " + a.T("skins.mostRecent"),
		second: "Shared · " + second,
		third:  "login_only · " + third,
		fourth: a.T("skins.noUsername") + " · " + fourth,
	} {
		got := a.localSkinsAccountLabel(id)
		if got != want {
			t.Fatalf("label %s = %q, want %q", id, got, want)
		}
		if _, ok := tt.AccessByRole(ui.RoleListItem, got); !ok {
			t.Fatalf("dropdown option %q missing: %v", got, tt.AccessAll())
		}
	}
	if err := tt.Click(a.localSkinsAccountLabel(second)); err != nil {
		t.Fatalf("choose duplicate-named account: %v", err)
	}
	tt.Frame()
	if got := a.localSkinsSelection.Peek().Selected; got != second {
		t.Fatalf("selected = %q, want %q", got, second)
	}
	if got := a.localSkinsStore.Peek().SelectedSteamID; got != second {
		t.Fatalf("store selection = %q, want %q", got, second)
	}
	if !tt.HasText(a.localSkinsAccountLabel(second)) {
		t.Fatalf("selected account label missing: %v", tt.Texts())
	}
	a2 := newApp(a.cfgPath, a.cfg)
	a2.refresh(true)
	if got := a2.localSkinsSelection.Peek().Selected; got != second {
		t.Fatalf("selection after restart = %q, want %q", got, second)
	}
	if got := a2.localSkinsAccountLabel(second); got != a.localSkinsAccountLabel(second) {
		t.Fatalf("label after restart = %q", got)
	}
}

func TestLocalSkinsCustomAccountOptionRevealsAndHidesManualInput(t *testing.T) {
	const first = "76561198000000001"
	const second = "76561198000000002"
	const manual = "76561198000000009"
	login := `"users"
{
	"` + first + `"
	{
		"PersonaName" "FirstPlayer"
		"MostRecent" "1"
	}
	"` + second + `"
	{
		"PersonaName" "SecondPlayer"
		"MostRecent" "0"
	}
}`
	csgo, _ := localSkinsFixture(t, login)
	a, tt := localSkinsTestApp(t, csgo)
	openLocalSkins(t, a, tt)
	localSkinsChooseAccount(t, a, tt, first)
	if _, ok := tt.AccessByRole(ui.RoleTextField, a.T("skins.manualLabel")); ok {
		t.Fatalf("manual field visible before choosing custom account")
	}
	button, ok := tt.AccessByRole(ui.RolePopUpButton, a.T("skins.account"))
	if !ok {
		t.Fatalf("account dropdown missing: %v", tt.AccessAll())
	}
	tt.ClickAt(button.Bounds.Center())
	tt.Frame()
	options := make([]string, 0)
	for _, info := range tt.AccessAll() {
		if info.Role == ui.RoleListItem {
			options = append(options, info.Name)
		}
	}
	if len(options) != 3 || options[0] != a.localSkinsAccountLabel(first) || options[1] != a.localSkinsAccountLabel(second) || options[2] != a.T("skins.customAccount") {
		t.Fatalf("dropdown options = %v", options)
	}
	if err := tt.Click(a.T("skins.customAccount")); err != nil {
		t.Fatalf("choose custom account option: %v", err)
	}
	tt.Frame()
	field, ok := tt.AccessByRole(ui.RoleTextField, a.T("skins.manualLabel"))
	if !ok || field.Value != "" {
		t.Fatalf("manual field = %+v ok=%v, want visible empty", field, ok)
	}
	if got := a.localSkinsSelection.Peek().Selected; got != first {
		t.Fatalf("custom option changed selection to %q, want %q", got, first)
	}
	if button, ok := tt.AccessByRole(ui.RolePopUpButton, a.T("skins.account")); !ok || button.Value != a.T("skins.customAccount") {
		t.Fatalf("trigger after custom option = %+v ok=%v", button, ok)
	}
	if !tt.HasText(a.Tf("skins.selectedAccount", map[string]string{"account": a.localSkinsAccountLabel(first)})) {
		t.Fatalf("selected account summary changed on custom option: %v", tt.Texts())
	}
	localSkinsFillManualField(t, a, tt, manual)
	if err := tt.Click(a.T("skins.useManual")); err != nil {
		t.Fatalf("use manual account: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTextField, a.T("skins.manualLabel")); ok {
		t.Fatalf("manual field visible after apply")
	}
	manualLabel := a.localSkinsAccountLabel(manual)
	if got := a.localSkinsSelection.Peek().Selected; got != manual {
		t.Fatalf("selected = %q, want %q", got, manual)
	}
	if button, ok := tt.AccessByRole(ui.RolePopUpButton, a.T("skins.account")); !ok || button.Value != manualLabel {
		t.Fatalf("trigger after apply = %+v ok=%v, want %q", button, ok, manualLabel)
	}
	a2 := newApp(a.cfgPath, a.cfg)
	a2.refresh(true)
	tt2 := ui.NewTester(a2.view, 1000, 1200)
	tt2.Frame()
	openLocalSkins(t, a2, tt2)
	if _, ok := tt2.AccessByRole(ui.RoleTextField, a2.T("skins.manualLabel")); ok {
		t.Fatalf("manual field visible after restart")
	}
	if button, ok := tt2.AccessByRole(ui.RolePopUpButton, a2.T("skins.account")); !ok || button.Value != manualLabel {
		t.Fatalf("trigger after restart = %+v ok=%v, want %q", button, ok, manualLabel)
	}
	localSkinsOpenCustomAccount(t, a2, tt2)
	field, ok = tt2.AccessByRole(ui.RoleTextField, a2.T("skins.manualLabel"))
	if !ok || field.Value != manual {
		t.Fatalf("manual field after reopen = %+v ok=%v, want %q", field, ok, manual)
	}
	button, ok = tt2.AccessByRole(ui.RolePopUpButton, a2.T("skins.account"))
	if !ok {
		t.Fatalf("account dropdown missing while editing custom")
	}
	tt2.ClickAt(button.Bounds.Center())
	tt2.Frame()
	if err := tt2.Click(a2.localSkinsAccountLabel(first)); err != nil {
		t.Fatalf("choose detected account while custom is open: %v", err)
	}
	tt2.Frame()
	if _, ok := tt2.AccessByRole(ui.RoleTextField, a2.T("skins.manualLabel")); ok {
		t.Fatalf("manual field stayed visible after choosing detected account")
	}
	if got := a2.localSkinsSelection.Peek().Selected; got != first {
		t.Fatalf("selected after choosing detected account = %q, want %q", got, first)
	}
}

func TestLocalSkinsCustomInputSurvivesRefreshWhenManualMatchesDetected(t *testing.T) {
	const first = "76561198000000001"
	login := `"users"
{
	"` + first + `"
	{
		"PersonaName" "FirstPlayer"
		"MostRecent" "1"
	}
}`
	csgo, _ := localSkinsFixture(t, login)
	a, tt := localSkinsTestApp(t, csgo)
	openLocalSkins(t, a, tt)
	localSkinsOpenCustomAccount(t, a, tt)
	localSkinsFillManualField(t, a, tt, first)
	if err := tt.Click(a.T("skins.useManual")); err != nil {
		t.Fatalf("use manual account: %v", err)
	}
	tt.Frame()
	localSkinsOpenCustomAccount(t, a, tt)
	a.refreshLocalSkins(false)
	a.refreshLocalSkins(false)
	tt.Frame()
	field, ok := tt.AccessByRole(ui.RoleTextField, a.T("skins.manualLabel"))
	if !ok || field.Value != first {
		t.Fatalf("manual field after refresh = %+v ok=%v, want value %q", field, ok, first)
	}
	if button, ok := tt.AccessByRole(ui.RolePopUpButton, a.T("skins.account")); !ok || button.Value != a.T("skins.customAccount") {
		t.Fatalf("trigger after refresh = %+v ok=%v, want custom option", button, ok)
	}
	if got := a.localSkinsSelection.Peek().Selected; got != first {
		t.Fatalf("selection after refresh = %q, want %q", got, first)
	}
}
