package core

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func ptrInt(v int) *int           { return &v }
func ptrFloat(v float64) *float64 { return &v }

func TestSkinStoreRoundTripAndUpstreamShape(t *testing.T) {
	stateDir := t.TempDir()
	if _, err := LoadSkinStore(stateDir); err != nil {
		t.Fatalf("empty load: %v", err)
	}
	inventory := SkinInventory{
		Knives: map[string]SkinInventoryItem{
			"2": {
				Def:      ptrInt(507),
				Paint:    ptrInt(1234),
				Wear:     ptrFloat(0.05),
				Seed:     ptrInt(321),
				Nametag:  "test knife",
				StatTrak: ptrInt(12),
			},
		},
	}
	store, err := SaveSkinRecord(stateDir, "76561198000000001", inventory)
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	if store.SchemaVersion != 1 || store.Records["76561198000000001"].Knives["2"].Def == nil {
		t.Fatalf("unexpected saved store: %+v", store)
	}
	raw, err := os.ReadFile(SkinStorePath(stateDir))
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		SchemaVersion int `json:"schema_version"`
		Records       map[string]struct {
			Knives map[string]map[string]any `json:"knives"`
		} `json:"records"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("store JSON invalid: %v\n%s", err, raw)
	}
	knife := doc.Records["76561198000000001"].Knives["2"]
	if doc.SchemaVersion != 1 || knife["def"] != float64(507) || knife["paint"] != float64(1234) || knife["wear"] != 0.05 {
		t.Fatalf("upstream shape mismatch: %s", raw)
	}
	loaded, err := LoadSkinStore(stateDir)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	got := loaded.Records["76561198000000001"].Knives["2"]
	if got.Def == nil || *got.Def != 507 || *got.Paint != 1234 || *got.Wear != 0.05 || got.Nametag != "test knife" {
		t.Fatalf("round-trip mismatch: %+v", got)
	}
}

func TestSkinStoreRejectsInvalidSteamIDAndKnife(t *testing.T) {
	stateDir := t.TempDir()
	if _, err := SaveSkinRecord(stateDir, "123", SkinInventory{}); err == nil {
		t.Fatal("invalid SteamID64 accepted")
	}
	badWear := SkinInventory{Knives: map[string]SkinInventoryItem{"2": {Def: ptrInt(507), Wear: ptrFloat(2)}}}
	if _, err := SaveSkinRecord(stateDir, "76561198000000001", badWear); err == nil {
		t.Fatal("invalid wear accepted")
	}
	badTeam := SkinInventory{Knives: map[string]SkinInventoryItem{"1": {Def: ptrInt(507)}}}
	if _, err := SaveSkinRecord(stateDir, "76561198000000001", badTeam); err == nil {
		t.Fatal("invalid team accepted")
	}
	if _, err := os.Stat(SkinStorePath(stateDir)); !os.IsNotExist(err) {
		t.Fatalf("rejected save created store: %v", err)
	}
}

func TestSkinStoreRejectsUnsupportedVersion(t *testing.T) {
	stateDir := t.TempDir()
	data := []byte(`{"schema_version":99,"records":{}}`)
	if err := os.WriteFile(SkinStorePath(stateDir), data, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadSkinStore(stateDir); err == nil {
		t.Fatal("unsupported version accepted")
	}
}

func TestSkinStorePathInStateDir(t *testing.T) {
	dir := t.TempDir()
	if got := SkinStorePath(dir); got != filepath.Join(dir, "skins.json") {
		t.Fatalf("path = %q", got)
	}
}

func writeLoginUsers(t *testing.T, root string, body string) {
	t.Helper()
	dir := filepath.Join(root, "config")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "loginusers.vdf"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestReadSteamAccountsParsesIDsUsernamesAndMostRecent(t *testing.T) {
	root := t.TempDir()
	writeLoginUsers(t, root, `"users"
{
	"76561198000000002"
	{
		"AccountName" "private"
		"PersonaName" "Private"
		"MostRecent" "0"
	}
	"76561198000000001"
	{
		"AccountName" "main"
		"PersonaName" "Main"
		"MostRecent" "1"
	}
	"not-a-steamid"
	{
		"MostRecent" "1"
	}
}`)
	accounts, err := ReadSteamAccounts(root)
	if err != nil {
		t.Fatalf("read accounts: %v", err)
	}
	if len(accounts) != 2 {
		t.Fatalf("accounts = %+v", accounts)
	}
	if accounts[0].SteamID64 != "76561198000000001" || !accounts[0].MostRecent || accounts[0].PersonaName != "Main" || accounts[0].AccountName != "main" || accounts[0].Username() != "Main" {
		t.Fatalf("first account = %+v", accounts[0])
	}
	if accounts[1].SteamID64 != "76561198000000002" || accounts[1].MostRecent || accounts[1].PersonaName != "Private" || accounts[1].AccountName != "private" || accounts[1].Username() != "Private" {
		t.Fatalf("second account = %+v", accounts[1])
	}
	if _, err := os.Stat(filepath.Join(root, "config", "loginusers.vdf")); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(filepath.Join(root, "config", "loginusers.vdf"))
	if _, err := ReadSteamAccounts(root); err != nil {
		t.Fatal(err)
	}
	after, _ := os.ReadFile(filepath.Join(root, "config", "loginusers.vdf"))
	if string(before) != string(after) {
		t.Fatal("reading login data modified the file")
	}
}

func TestReadSteamAccountsMissingFileReturnsEmpty(t *testing.T) {
	accounts, err := ReadSteamAccounts(t.TempDir())
	if err != nil || len(accounts) != 0 {
		t.Fatalf("accounts=%+v err=%v", accounts, err)
	}
}

func TestReadSteamAccountsKeepsDuplicateNamesAndUsernameFallbacks(t *testing.T) {
	root := t.TempDir()
	writeLoginUsers(t, root, `"users"
{
	"76561198000000011"
	{
		"AccountName" "shared_login_one"
		"PersonaName" "Shared"
		"MostRecent" "1"
	}
	"76561198000000012"
	{
		"AccountName" "shared_login_two"
		"PersonaName" "Shared"
		"MostRecent" "0"
	}
	"76561198000000013"
	{
		"AccountName" "login_only"
		"MostRecent" "0"
	}
	"76561198000000014"
	{
		"MostRecent" "0"
	}
}`)
	accounts, err := ReadSteamAccounts(root)
	if err != nil {
		t.Fatalf("read accounts: %v", err)
	}
	if len(accounts) != 4 {
		t.Fatalf("accounts = %+v", accounts)
	}
	if accounts[0].Username() != "Shared" || accounts[1].Username() != "Shared" {
		t.Fatalf("duplicate usernames lost: %+v", accounts[:2])
	}
	if accounts[0].SteamID64 == accounts[1].SteamID64 {
		t.Fatalf("duplicate accounts share ID: %+v", accounts[:2])
	}
	if accounts[2].PersonaName != "" || accounts[2].AccountName != "login_only" || accounts[2].Username() != "login_only" {
		t.Fatalf("account name fallback = %+v", accounts[2])
	}
	if accounts[3].Username() != "" {
		t.Fatalf("missing username should be empty: %+v", accounts[3])
	}
}

func TestDetectLocalSteamAccountsUsesCSGOSteamRoot(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	root := filepath.Join(home, "Steam")
	if err := os.MkdirAll(filepath.Join(root, "steamapps", "common", "Counter-Strike Global Offensive", "game", "csgo"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeLoginUsers(t, root, `"users"
{
	"76561198000000001"
	{
		"MostRecent" "1"
	}
}`)
	csgo := filepath.Join(root, "steamapps", "common", "Counter-Strike Global Offensive", "game", "csgo")
	got := DetectLocalSteamAccounts(csgo)
	if len(got.Accounts) != 1 || got.Accounts[0].SteamID64 != "76561198000000001" || got.MostRecentSteamID != "76561198000000001" {
		t.Fatalf("detection = %+v", got)
	}
}

func TestResolveSteamIDSelection(t *testing.T) {
	one := SteamIDDetection{Accounts: []SteamAccount{{SteamID64: "76561198000000001", MostRecent: true}}, MostRecentSteamID: "76561198000000001"}
	if got := ResolveSteamIDSelection(one, EmptySkinStore()); got.Selected != "76561198000000001" || got.RequiresChoice || got.MostRecentChanged {
		t.Fatalf("single account selection = %+v", got)
	}
	two := SteamIDDetection{
		Accounts:          []SteamAccount{{SteamID64: "76561198000000001", MostRecent: true}, {SteamID64: "76561198000000002"}},
		MostRecentSteamID: "76561198000000001",
	}
	if got := ResolveSteamIDSelection(two, EmptySkinStore()); got.Selected != "" || !got.RequiresChoice {
		t.Fatalf("multiple accounts selection = %+v", got)
	}
	store := EmptySkinStore()
	store.SelectedSteamID = "76561198000000002"
	got := ResolveSteamIDSelection(two, store)
	if got.Selected != "76561198000000002" || got.RequiresChoice || !got.MostRecentChanged {
		t.Fatalf("persisted selection = %+v", got)
	}
	manual := EmptySkinStore()
	manual.ManualSteamID = "76561198000000003"
	if got := ResolveSteamIDSelection(SteamIDDetection{}, manual); got.Selected != "76561198000000003" || got.RequiresChoice {
		t.Fatalf("remembered manual selection = %+v", got)
	}
	if got := ResolveSteamIDSelection(SteamIDDetection{}, EmptySkinStore()); !got.RequiresChoice {
		t.Fatalf("missing accounts should require choice: %+v", got)
	}
}

func TestInspectLocalSkinsReportsOutdatedForVersionTagAndPayloadHash(t *testing.T) {
	base := ComponentManifest{
		SchemaVersion:      ComponentManifestVersion,
		Component:          LocalSkinPluginComponentID,
		Platform:           PlatformLinux,
		Version:            LocalSkinPluginVersion,
		Tag:                LocalSkinPluginVersion,
		PayloadSHA256:      LocalSkinPluginArchiveSHA256,
		OwnedFiles:         []ManifestFile{},
		GeneratedFiles:     []ManifestFile{},
		CreatedDirectories: []string{},
		Backups:            []ManifestBackup{},
		Dependencies:       []string{UpstreamPatchComponentID},
		Enabled:            true,
	}
	cases := []struct {
		name string
		edit func(*ComponentManifest)
	}{
		{"version", func(m *ComponentManifest) { m.Version = "3.8.3" }},
		{"tag", func(m *ComponentManifest) { m.Tag = "v3.8.3" }},
		{"payload hash", func(m *ComponentManifest) { m.PayloadSHA256 = strings.Repeat("c", 64) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stateDir := t.TempDir()
			manifest := base
			tc.edit(&manifest)
			if err := SaveComponentManifest(stateDir, manifest); err != nil {
				t.Fatal(err)
			}
			got := InspectLocalSkins("", stateDir)
			if got.Plugin.State != LocalSkinPluginStateOutdated || !got.Plugin.Installed || got.Plugin.Enabled {
				t.Fatalf("outdated plugin status = %+v", got.Plugin)
			}
			if !strings.Contains(got.Plugin.Detail, "outdated") || !strings.Contains(got.Plugin.Detail, "Enable or repair") {
				t.Fatalf("outdated detail = %q", got.Plugin.Detail)
			}
		})
	}
}

func TestInspectLocalSkinsDefaultDisabledAndServiceStatus(t *testing.T) {
	stateDir := t.TempDir()
	oldRunning := upstreamCS2Running
	upstreamCS2Running = func() bool { return true }
	t.Cleanup(func() { upstreamCS2Running = oldRunning })
	got := InspectLocalSkins("", stateDir)
	if got.Plugin.Installed || got.Plugin.Enabled || !got.Plugin.DefaultDisabled || got.Plugin.State != LocalSkinPluginStateNotInstalled {
		t.Fatalf("default plugin status = %+v", got.Plugin)
	}
	if !got.CS2Running || got.StorePath != SkinStorePath(stateDir) {
		t.Fatalf("inspection = %+v", got)
	}
	manifest := ComponentManifest{
		SchemaVersion:      ComponentManifestVersion,
		Component:          LocalSkinPluginComponentID,
		Platform:           "linux",
		Version:            "3.8.4",
		Tag:                LocalSkinPluginVersion,
		PayloadSHA256:      LocalSkinPluginArchiveSHA256,
		OwnedFiles:         []ManifestFile{},
		GeneratedFiles:     []ManifestFile{},
		CreatedDirectories: []string{},
		Backups:            []ManifestBackup{},
		Dependencies:       []string{},
		Enabled:            false,
	}
	if err := SaveComponentManifest(stateDir, manifest); err != nil {
		t.Fatalf("save manifest: %v", err)
	}
	got = InspectLocalSkins("", stateDir)
	if !got.Plugin.Installed || got.Plugin.Enabled || got.Plugin.State != LocalSkinPluginStateDisabled {
		t.Fatalf("disabled plugin status = %+v", got.Plugin)
	}
	manifest.Enabled = true
	if err := SaveComponentManifest(stateDir, manifest); err != nil {
		t.Fatalf("save enabled manifest: %v", err)
	}
	got = InspectLocalSkins("", stateDir)
	if !got.Plugin.Installed || !got.Plugin.Enabled || got.Plugin.State != LocalSkinPluginStateEnabled {
		t.Fatalf("enabled plugin status = %+v", got.Plugin)
	}
}
