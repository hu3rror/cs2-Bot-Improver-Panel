package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

func TestViewSmoke(t *testing.T) {
	requireIsolatedSteam(t)
	csgo := filepath.Join(t.TempDir(), "game", "csgo")
	if err := os.MkdirAll(filepath.Join(csgo, "cfg"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(csgo, "gameinfo.gi"), []byte("Game\tcsgo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := core.DefaultConfig()
	cfg.FirstRunDone = true
	a := newApp(filepath.Join(t.TempDir(), "config.json"), cfg)
	a.csgo.Set(csgo)
	a.refresh(true)
	tt := ui.NewTester(a.view, 980, 700)
	tt.Frame()
	for _, label := range []string{"Customize", "Commands", "Settings", "Start"} {
		if err := tt.Click(label); err != nil {
			t.Fatalf("click %s: %v", label, err)
		}
		tt.Frame()
	}
}

func TestCommandParser(t *testing.T) {
	sections := parseCommandSections("GAME MODE\nscouts_on\n\nADD TEAMS\n\n1.Test Team\n\nbot_add_ct \"a\"\nbot_add_t \"a\"\n\nCOORDINATED BUY\nscouts_on\n")
	if len(sections) != 2 {
		t.Fatalf("sections = %d, want 2", len(sections))
	}
	if sections[0].Lines[0] != "scouts_on" {
		t.Fatalf("game mode line = %q", sections[0].Lines[0])
	}
	if sections[1].Title != "COORDINATED BUY" || len(sections[1].Lines) != 1 || sections[1].Lines[0] != "scouts_on" {
		t.Fatalf("coordinated buy = %+v", sections[1])
	}
	teams := parseTeams("ADD TEAMS\n\n1.Test Team\n\nbot_add_ct \"a\"\nbot_add_t \"a\"\n\nCOORDINATED BUY\n")
	if len(teams) != 1 || teams[0].Name != "Test Team" || teams[0].CT == "" || teams[0].T == "" {
		t.Fatalf("teams = %+v", teams)
	}
	if len(parseTeams(embeddedCommands)) < 20 {
		t.Fatalf("embedded teams = %d", len(parseTeams(embeddedCommands)))
	}
}

func skinsTestGame(t *testing.T, coreContent string) (string, string) {
	t.Helper()
	requireIsolatedSteam(t)
	csgo := filepath.Join(t.TempDir(), "game", "csgo")
	if err := os.MkdirAll(filepath.Join(csgo, "cfg"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(csgo, "gameinfo.gi"), []byte("Game\tcsgo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfgText := "bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer weapons 1\n"
	for _, name := range core.BotConfigs {
		if err := os.WriteFile(filepath.Join(csgo, "cfg", name), []byte(cfgText), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	corePath := filepath.Join(csgo, "addons", "counterstrikesharp", "configs", "core.json")
	if coreContent != "" {
		writeSkinsCore(t, corePath, coreContent)
	}
	return csgo, corePath
}

func writeSkinsCore(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readSkinsCore(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func skinsBox(t *testing.T, tt *ui.Tester) ui.AccessInfo {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleCheckBox, "Weapon skins")
	if !ok {
		t.Fatalf("Skins checkbox missing: %v", tt.Texts())
	}
	return info
}

func skinsTip(tt *ui.Tester) string {
	for _, info := range tt.AccessAll() {
		if strings.Contains(info.Description, "FollowCS2ServerGuidelines") {
			return info.Description
		}
	}
	return ""
}

func clickGameplayTab(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleRadio, label)
	if !ok {
		t.Fatalf("customize tab %q missing: %v", label, tt.AccessAll())
	}
	tt.ClickAt(info.Bounds.Center())
	tt.Frame()
}

func openSkinsPage(t *testing.T, tt *ui.Tester) {
	t.Helper()
	tt.Frame()
	if err := tt.Click("Customize"); err != nil {
		t.Fatalf("click Customize: %v", err)
	}
	tt.Frame()
	clickGameplayTab(t, tt, "Bot items")
}

func skinsTestApp(t *testing.T, csgo string, skins bool) (string, *App) {
	t.Helper()
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	cfg := core.DefaultConfig()
	cfg.FirstRunDone = true
	cfg.CSGOPath = csgo
	cfg.BotItems.Skins = skins
	return cfgPath, newApp(cfgPath, cfg)
}

func hasPixel(tt *ui.Tester, rgb [3]uint8) bool {
	img := tt.Image()
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := img.RGBAAt(x, y)
			if c.R == rgb[0] && c.G == rgb[1] && c.B == rgb[2] && c.A != 0 {
				return true
			}
		}
	}
	return false
}

func hasColorInRect(tt *ui.Tester, r ui.Rect, rgb [3]uint8) bool {
	img := tt.Image()
	b := img.Bounds()
	x0, y0 := max(b.Min.X, int(r.X)), max(b.Min.Y, int(r.Y))
	x1, y1 := min(b.Max.X, int(r.X+r.W)), min(b.Max.Y, int(r.Y+r.H))
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			c := img.RGBAAt(x, y)
			if c.R == rgb[0] && c.G == rgb[1] && c.B == rgb[2] && c.A != 0 {
				return true
			}
		}
	}
	return false
}

func colorColumnRuns(tt *ui.Tester, r ui.Rect, rgb [3]uint8) int {
	img := tt.Image()
	b := img.Bounds()
	x0, y0 := max(b.Min.X, int(r.X)), max(b.Min.Y, int(r.Y))
	x1, y1 := min(b.Max.X, int(r.X+r.W)), min(b.Max.Y, int(r.Y+r.H))
	runs := 0
	inRun := false
	for x := x0; x < x1; x++ {
		found := false
		for y := y0; y < y1; y++ {
			c := img.RGBAAt(x, y)
			if c.R == rgb[0] && c.G == rgb[1] && c.B == rgb[2] && c.A != 0 {
				found = true
				break
			}
		}
		if found && !inRun {
			runs++
		}
		inRun = found
	}
	return runs
}

func dominantColor(tt *ui.Tester, r ui.Rect) ([3]uint8, bool) {
	img := tt.Image()
	b := img.Bounds()
	x0, y0 := max(b.Min.X, int(r.X)), max(b.Min.Y, int(r.Y))
	x1, y1 := min(b.Max.X, int(r.X+r.W)), min(b.Max.Y, int(r.Y+r.H))
	counts := map[[3]uint8]int{}
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			c := img.RGBAAt(x, y)
			if c.A == 0 {
				continue
			}
			counts[[3]uint8{c.R, c.G, c.B}]++
		}
	}
	var best [3]uint8
	most := 0
	for c, n := range counts {
		if n > most {
			best, most = c, n
		}
	}
	return best, most > 0
}

func hasDanger(tt *ui.Tester) bool {
	return hasPixel(tt, [3]uint8{220, 38, 38}) || hasPixel(tt, [3]uint8{239, 68, 68})
}

func hasWarning(tt *ui.Tester) bool {
	return hasPixel(tt, [3]uint8{217, 119, 6}) || hasPixel(tt, [3]uint8{245, 158, 11})
}

func TestSkinsStartupUsesCoreJSONAndSyncsConfig(t *testing.T) {
	cases := []struct {
		name           string
		core           string
		configSkins    bool
		wantSkins      bool
		wantGuidelines bool
	}{
		{"guidelines true wins over enabled config", `{"FollowCS2ServerGuidelines": true, "Other": 1}`, true, false, true},
		{"guidelines false wins over disabled config", `{"FollowCS2ServerGuidelines": false, "Other": 1}`, false, true, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			csgo, corePath := skinsTestGame(t, tc.core)
			cfgPath, a := skinsTestApp(t, csgo, tc.configSkins)
			a.refresh(true)
			if got := readSkinsCore(t, corePath); got != tc.core {
				t.Fatalf("startup rewrote core.json: %q", got)
			}
			saved, err := core.LoadConfig(cfgPath)
			if err != nil {
				t.Fatal(err)
			}
			if saved.BotItems.Skins != tc.wantSkins {
				t.Fatalf("saved config skins = %v, want %v", saved.BotItems.Skins, tc.wantSkins)
			}
			tt := ui.NewTester(a.view, 980, 700)
			openSkinsPage(t, tt)
			box := skinsBox(t, tt)
			if box.Checked != tc.wantSkins {
				t.Fatalf("checkbox checked = %v, want %v", box.Checked, tc.wantSkins)
			}
			if box.Disabled {
				t.Fatal("Skins checkbox should be enabled")
			}
			if tc.wantSkins != tt.HasText(a.T("bi.guidelinesOff")) {
				t.Fatalf("guideline warning visible = %v, want %v", tt.HasText(a.T("bi.guidelinesOff")), tc.wantSkins)
			}
		})
	}
}

func TestSkinsRefreshTracksExternalCoreJSONEdits(t *testing.T) {
	csgo, corePath := skinsTestGame(t, `{"FollowCS2ServerGuidelines": true}`)
	cfgPath, a := skinsTestApp(t, csgo, true)
	a.refresh(true)
	tt := ui.NewTester(a.view, 980, 700)
	openSkinsPage(t, tt)
	if skinsBox(t, tt).Checked {
		t.Fatal("Skins should start unchecked from core.json")
	}

	external := `{"FollowCS2ServerGuidelines": false, "Other": "x"}`
	writeSkinsCore(t, corePath, external)
	a.refresh(false)
	tt.Frame()
	if !skinsBox(t, tt).Checked {
		t.Fatal("external edit did not check Skins")
	}
	if !tt.HasText(a.T("bi.guidelinesOff")) {
		t.Fatalf("guideline warning after edit missing: %v", tt.Texts())
	}
	saved, err := core.LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if !saved.BotItems.Skins {
		t.Fatalf("saved config not synced after external edit: %+v", saved.BotItems)
	}
	if got := readSkinsCore(t, corePath); got != external {
		t.Fatalf("refresh rewrote core.json: %q", got)
	}

	writeSkinsCore(t, corePath, `{"FollowCS2ServerGuidelines": true}`)
	a.refresh(false)
	tt.Frame()
	if skinsBox(t, tt).Checked {
		t.Fatal("external edit did not uncheck Skins")
	}
	saved, err = core.LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if saved.BotItems.Skins {
		t.Fatalf("saved config not synced after external edit: %+v", saved.BotItems)
	}
}

func TestSkinsUnavailableCoreJSONDisablesAndPreservesPreference(t *testing.T) {
	cases := []struct {
		name    string
		content string
		write   bool
	}{
		{"missing", "", false},
		{"invalid", "{oops", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			csgo, corePath := skinsTestGame(t, "")
			if tc.write {
				writeSkinsCore(t, corePath, tc.content)
			}
			cfgPath := filepath.Join(t.TempDir(), "config.json")
			cfg := core.DefaultConfig()
			cfg.FirstRunDone = true
			cfg.CSGOPath = csgo
			cfg.BotItems.Skins = false
			cfg.SetMode("online")
			if err := core.SaveConfig(cfgPath, cfg); err != nil {
				t.Fatal(err)
			}
			before, err := os.ReadFile(cfgPath)
			if err != nil {
				t.Fatal(err)
			}
			a := newApp(cfgPath, cfg)
			a.refresh(true)
			after, err := os.ReadFile(cfgPath)
			if err != nil {
				t.Fatal(err)
			}
			if string(after) != string(before) {
				t.Fatalf("unavailable core.json changed saved config:\n%s", after)
			}
			tt := ui.NewTester(a.view, 980, 700)
			openSkinsPage(t, tt)
			if !hasDanger(tt) {
				t.Fatal("Skins status dot should be red")
			}
			box := skinsBox(t, tt)
			if !box.Disabled {
				t.Fatal("Skins checkbox should be disabled while core.json is unavailable")
			}
			if box.Checked {
				t.Fatal("saved Skins preference was not preserved")
			}
			if tt.HasText(a.T("bi.guidelinesOff")) {
				t.Fatalf("guideline warning wrong while unavailable: %v", tt.Texts())
			}

			writeSkinsCore(t, corePath, `{"FollowCS2ServerGuidelines": false}`)
			a.refresh(false)
			tt.Frame()
			box = skinsBox(t, tt)
			if box.Disabled {
				t.Fatal("Skins checkbox stayed disabled after core.json recovered")
			}
			if !box.Checked {
				t.Fatal("Skins did not recover from core.json")
			}
			saved, err := core.LoadConfig(cfgPath)
			if err != nil {
				t.Fatal(err)
			}
			if !saved.BotItems.Skins {
				t.Fatalf("saved config not synced on recovery: %+v", saved.BotItems)
			}
			if !tt.HasText(a.T("bi.guidelinesOff")) {
				t.Fatalf("guideline warning missing after recovery: %v", tt.Texts())
			}
		})
	}
}

func TestSkinsToggleUpdatesCoreJSONAndConfig(t *testing.T) {
	csgo, corePath := skinsTestGame(t, `{"FollowCS2ServerGuidelines": true}`)
	cfgPath, a := skinsTestApp(t, csgo, true)
	a.refresh(true)
	tt := ui.NewTester(a.view, 980, 700)
	openSkinsPage(t, tt)
	if skinsBox(t, tt).Checked {
		t.Fatal("Skins should start unchecked")
	}
	if err := tt.Click("Weapon skins"); err != nil {
		t.Fatalf("click Skins: %v", err)
	}
	tt.Frame()
	clickAccessButton(t, tt, a.T("bi.skinsConfirmAction"))
	if !skinsBox(t, tt).Checked {
		t.Fatal("Skins not checked after toggle")
	}
	if got := readSkinsCore(t, corePath); !strings.Contains(got, `"FollowCS2ServerGuidelines": false`) {
		t.Fatalf("core.json not updated: %s", got)
	}
	saved, err := core.LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if !saved.BotItems.Skins {
		t.Fatalf("skins not saved on: %+v", saved.BotItems)
	}
	if !tt.HasText(a.T("bi.guidelinesOff")) {
		t.Fatalf("guideline warning missing after toggle: %v", tt.Texts())
	}

	if err := tt.Click("Weapon skins"); err != nil {
		t.Fatalf("click Skins off: %v", err)
	}
	tt.Frame()
	if skinsBox(t, tt).Checked {
		t.Fatal("Skins still checked after second toggle")
	}
	if got := readSkinsCore(t, corePath); !strings.Contains(got, `"FollowCS2ServerGuidelines": true`) {
		t.Fatalf("core.json not restored: %s", got)
	}
	saved, err = core.LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if saved.BotItems.Skins {
		t.Fatalf("skins not saved off: %+v", saved.BotItems)
	}
}

func TestSkinsFailedToggleRestoresCheckboxAndKeepsConfig(t *testing.T) {
	csgo, corePath := skinsTestGame(t, `{"FollowCS2ServerGuidelines": true}`)
	cfgPath, a := skinsTestApp(t, csgo, true)
	a.refresh(true)
	before, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(a.view, 980, 700)
	openSkinsPage(t, tt)
	if skinsBox(t, tt).Checked {
		t.Fatal("Skins should start unchecked")
	}
	if err := os.Remove(corePath); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Weapon skins"); err != nil {
		t.Fatalf("click Skins: %v", err)
	}
	tt.Frame()
	clickAccessButton(t, tt, a.T("bi.skinsConfirmAction"))
	if !tt.HasText("E1032") {
		t.Fatalf("toggle failure not reported: %v", tt.Texts())
	}
	if err := tt.Click("Got it"); err != nil {
		t.Fatalf("close error modal: %v", err)
	}
	tt.Frame()
	box := skinsBox(t, tt)
	if box.Checked {
		t.Fatal("failed toggle left checkbox checked")
	}
	if !box.Disabled {
		t.Fatal("missing core.json should disable Skins")
	}
	after, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(before) {
		t.Fatalf("failed toggle changed saved config:\n%s", after)
	}
	if _, err := os.Stat(corePath); !os.IsNotExist(err) {
		t.Fatalf("failed toggle created core.json: %v", err)
	}
}

func TestSkinsToggleWhileCS2RunningMarksPendingRestart(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("fake cs2 process requires Linux /proc")
	}
	if core.CS2Running() {
		t.Skip("a real CS2 process is running")
	}
	sleepPath, err := exec.LookPath("sleep")
	if err != nil {
		t.Skip("sleep executable not found")
	}
	sleepBytes, err := os.ReadFile(sleepPath)
	if err != nil {
		t.Fatal(err)
	}
	fakeCS2 := filepath.Join(t.TempDir(), "cs2")
	if err := os.WriteFile(fakeCS2, sleepBytes, 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(fakeCS2, "60")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}()
	deadline := time.Now().Add(2 * time.Second)
	for !core.CS2Running() {
		if time.Now().After(deadline) {
			t.Fatal("fake cs2 process was not detected")
		}
		time.Sleep(10 * time.Millisecond)
	}
	csgo, corePath := skinsTestGame(t, `{"FollowCS2ServerGuidelines": true}`)
	cfgPath, a := skinsTestApp(t, csgo, true)
	a.refresh(true)
	tt := ui.NewTester(a.view, 980, 700)
	openSkinsPage(t, tt)
	if err := tt.Click("Weapon skins"); err != nil {
		t.Fatalf("click Skins: %v", err)
	}
	tt.Frame()
	clickAccessButton(t, tt, a.T("bi.skinsConfirmAction"))
	if got := readSkinsCore(t, corePath); !strings.Contains(got, `"FollowCS2ServerGuidelines": false`) {
		t.Fatalf("core.json not updated: %s", got)
	}
	if !hasWarning(tt) {
		t.Fatal("pending restart status dot should be yellow")
	}
	if !tt.HasText(a.T("common.restart")) {
		t.Fatal("pending restart marker missing from card")
	}
	if got := a.notice.Peek(); got != "" {
		t.Fatalf("global notice after pending restart = %q, want empty", got)
	}
	saved, err := core.LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if !saved.BotItems.Skins || !saved.Pending.Items || !saved.Pending.BotItems["skins"] {
		t.Fatalf("pending restart not saved: %+v %+v", saved.BotItems, saved.Pending)
	}
}

func TestDisabledKnifeHotkeyRepairsOldBindOnRefresh(t *testing.T) {
	a, _, csgo := issue8App(t)
	for _, name := range core.BotConfigs {
		path := filepath.Join(csgo, "cfg", name)
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		next := strings.Replace(string(body), "mp_drop_knife_enable 1", "mp_drop_knife_enable 0", 1)
		if err := os.WriteFile(path, []byte(next), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	a.refresh(false)
	if a.knives.Peek().Enabled {
		t.Fatalf("knives state enabled after repair: %+v", a.knives.Peek())
	}
	if got := strings.Join(a.knives.Peek().Selected, ","); got != "500,503" {
		t.Fatalf("knives state lost selection after repair: %+v", a.knives.Peek())
	}
	body, err := os.ReadFile(filepath.Join(csgo, "cfg", core.BotConfigs[0]))
	if err != nil {
		t.Fatal(err)
	}
	bindAt := strings.Index(string(body), `bind \ "subclass_create 500;subclass_create 503"`)
	unbindAt := strings.Index(string(body), `unbind \`)
	if bindAt < 0 || unbindAt <= bindAt {
		t.Fatalf("old disabled bind was not unbound: %q", body)
	}
}

func TestDropKnivesPendingRestartMarker(t *testing.T) {
	a, tt, _ := issue8App(t)
	a.pendingKnives.Set(true)
	if err := tt.Click(a.T("nav.gameplay")); err != nil {
		t.Fatalf("click Gameplay: %v", err)
	}
	tt.Frame()
	if err := tt.Click(a.T("gameplay.knives")); err != nil {
		t.Fatalf("click Drop knives: %v", err)
	}
	tt.Frame()
	if !tt.HasText(a.T("common.restart")) {
		t.Fatalf("pending restart marker missing from Drop Knives card: %v", tt.Texts())
	}
}

func TestPendingRestartPersistsAndClears(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	cfg := core.DefaultConfig()
	cfg.FirstRunDone = true
	a := newApp(cfgPath, cfg)
	for _, sig := range []*ui.Signal[bool]{a.pendingMode, a.pendingDiff, a.pendingAim, a.pendingNades, a.pendingItems, a.pendingRules, a.pendingKnives} {
		sig.Set(true)
	}
	a.pendingBot["skins"].Set(true)
	a.pendingBot["profiles"].Set(true)
	a.saveConfig()

	saved, err := core.LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if !saved.Pending.Mode || !saved.Pending.Difficulty || !saved.Pending.Aim || !saved.Pending.Nades ||
		!saved.Pending.Items || !saved.Pending.Rules || !saved.Pending.Knives ||
		!saved.Pending.BotItems["skins"] || !saved.Pending.BotItems["profiles"] {
		t.Fatalf("pending flags not saved: %+v", saved.Pending)
	}

	b := newApp(cfgPath, saved)
	if !b.pendingMode.Get() || !b.pendingAim.Get() || !b.pendingBot["skins"].Get() || !b.pendingRules.Get() {
		t.Fatal("pending flags did not survive reopening the panel")
	}
	b.refresh(false)
	if b.pendingMode.Get() || b.pendingDiff.Get() || b.pendingAim.Get() || b.pendingNades.Get() ||
		b.pendingItems.Get() || b.pendingRules.Get() || b.pendingKnives.Get() ||
		b.pendingBot["skins"].Get() || b.pendingBot["profiles"].Get() {
		t.Fatal("pending flags did not clear when CS2 is not running")
	}
	cleared, err := core.LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if cleared.Pending.Mode || cleared.Pending.Aim || cleared.Pending.BotItems["skins"] {
		t.Fatalf("cleared flags still on disk: %+v", cleared.Pending)
	}
}

func TestModeStatusUsesCorePending(t *testing.T) {
	cfg := core.DefaultConfig()
	a := newApp(filepath.Join(t.TempDir(), "config.json"), cfg)
	a.csgo.Set("/some/csgo")
	a.mode.Set(core.ModeInfo{Current: "online", OnlinePresent: true, BotsPresent: true, CS2Running: true, Pending: true})
	if got := a.modeStatus(); got != "yellow" {
		t.Fatalf("modeStatus = %q, want yellow", got)
	}
	a.mode.Set(core.ModeInfo{Current: "online", OnlinePresent: true, BotsPresent: true, CS2Running: true})
	if got := a.modeStatus(); got != "green" {
		t.Fatalf("modeStatus = %q, want green", got)
	}
}

func commandCardsTester(t *testing.T) (*App, *ui.Tester) {
	t.Helper()
	a, tt, _ := issue8App(t)
	tt.Resize(980, 1500)
	if err := tt.Click(a.T("nav.commands")); err != nil {
		t.Fatalf("click Commands: %v", err)
	}
	tt.Frame()
	return a, tt
}

func clickAccessButton(t *testing.T, tt *ui.Tester, name string) {
	clickAccessRole(t, tt, ui.RoleButton, name)
}

func clickAccessRole(t *testing.T, tt *ui.Tester, role ui.AccessRole, name string) {
	t.Helper()
	info, ok := tt.AccessByRole(role, name)
	if !ok {
		t.Fatalf("%v %q missing: %v", role, name, tt.Texts())
	}
	tt.ClickAt(info.Bounds.Center())
	tt.Frame()
}

func accessTextFields(tt *ui.Tester, label string) []ui.AccessInfo {
	var out []ui.AccessInfo
	for _, info := range tt.AccessAll() {
		if info.Role == ui.RoleTextField && info.Name == label {
			out = append(out, info)
		}
	}
	return out
}

func fillTextInput(t *testing.T, tt *ui.Tester, info ui.AccessInfo, value string) {
	t.Helper()
	tt.ClickAt(info.Bounds.Center())
	tt.Type(value)
	tt.Frame()
}

func TestCommandsPageCardsCopyFixedCommands(t *testing.T) {
	a, tt := commandCardsTester(t)
	titles := []string{"MATCH MODE", "SERVER LINK", "BOT CONTROL", "ADD ROSTERS", "TEAM BUY", "BOT AIM TARGET", "GRENADE PRESET"}
	texts := tt.Texts()
	next := 0
	for _, title := range titles {
		found := false
		for next < len(texts) {
			if texts[next] == title {
				found = true
				next++
				break
			}
			next++
		}
		if !found {
			t.Fatalf("card or row title %q missing or out of order: %v", title, texts)
		}
	}
	if tt.HasText("Search commands") || tt.HasText("Previous match") || tt.HasText("Next match") {
		t.Fatalf("removed command browser controls still shown: %v", tt.Texts())
	}
	cases := []struct {
		button string
		want   string
	}{
		{"scouts_on", "scouts_on"},
		{"scouts_off", "scouts_off"},
		{"status", "status"},
		{"mp_restartgame 1", "mp_restartgame 1"},
		{"bot_aim head", "bot_aim head"},
		{"bot_aim body", "bot_aim body"},
		{"bot_aim mixed", "bot_aim mixed"},
		{"bot_nades normal", "bot_nades normal"},
		{"bot_nades more", "bot_nades more"},
		{"bot_nades max", "bot_nades max"},
		{"bot_nades off", "bot_nades off"},
	}
	for _, tc := range cases {
		clickAccessButton(t, tt, a.Tf("cmd.copyButton", map[string]string{"cmd": tc.button}))
		if got := tt.Clipboard(); got != tc.want {
			t.Fatalf("clipboard after %q = %q, want %q", tc.button, got, tc.want)
		}
		if !tt.HasText(a.T("cmd.copied")) {
			t.Fatalf("copy toast missing after %q: %v", tc.button, tt.Texts())
		}
	}
}

func TestCommandsPageRestartCommandBelowConnection(t *testing.T) {
	a, tt := commandCardsTester(t)
	connection, ok := tt.AccessByRole(ui.RoleText, "SERVER LINK")
	if !ok {
		t.Fatalf("CONNECTION label missing: %v", tt.Texts())
	}
	botManagement, ok := tt.AccessByRole(ui.RoleText, "BOT CONTROL")
	if !ok {
		t.Fatalf("BOT MANAGEMENT label missing: %v", tt.Texts())
	}
	statusLabel := a.Tf("cmd.copyButton", map[string]string{"cmd": "status"})
	status, ok := tt.AccessByRole(ui.RoleButton, statusLabel)
	if !ok {
		t.Fatalf("status button missing: %v", tt.AccessAll())
	}
	restartLabel, ok := tt.AccessByRole(ui.RoleText, a.T("cmd.h.restart"))
	if !ok {
		t.Fatalf("restart label missing: %v", tt.Texts())
	}
	restartButtonLabel := a.Tf("cmd.copyButton", map[string]string{"cmd": "mp_restartgame 1"})
	restart, ok := tt.AccessByRole(ui.RoleButton, restartButtonLabel)
	if !ok {
		t.Fatalf("mp_restartgame 1 button missing: %v", tt.AccessAll())
	}
	if d := status.Bounds.Center().Y - connection.Bounds.Center().Y; d < -1 || d > 1 {
		t.Fatalf("status is not in the CONNECTION row: button %+v, row %+v", status.Bounds, connection.Bounds)
	}
	if d := restartLabel.Bounds.Center().Y - restart.Bounds.Center().Y; d < -1 || d > 1 {
		t.Fatalf("restart label is not on the restart row: label %+v, button %+v", restartLabel.Bounds, restart.Bounds)
	}
	if restartLabel.Bounds.X >= restart.Bounds.X {
		t.Fatalf("restart label is not left of the restart button: label %+v, button %+v", restartLabel.Bounds, restart.Bounds)
	}
	if restart.Bounds.Y < status.Bounds.Y+status.Bounds.H {
		t.Fatalf("mp_restartgame 1 is not below the CONNECTION row: restart %+v, status %+v", restart.Bounds, status.Bounds)
	}
	if restart.Bounds.Y >= botManagement.Bounds.Y {
		t.Fatalf("mp_restartgame 1 is still in BOT MANAGEMENT: restart %+v, title %+v", restart.Bounds, botManagement.Bounds)
	}
	restartCount := 0
	for _, info := range tt.AccessAll() {
		if info.Role == ui.RoleButton && info.Name == restartButtonLabel {
			restartCount++
			if info.Bounds.Y >= botManagement.Bounds.Y {
				t.Fatalf("mp_restartgame 1 found in BOT MANAGEMENT: %+v", info.Bounds)
			}
		}
	}
	if restartCount != 1 {
		t.Fatalf("mp_restartgame 1 buttons = %d, want 1", restartCount)
	}
	clickAccessButton(t, tt, restartButtonLabel)
	if got := tt.Clipboard(); got != "mp_restartgame 1" {
		t.Fatalf("restart clipboard = %q", got)
	}
	if !tt.HasText(a.T("cmd.copied")) {
		t.Fatalf("copy toast missing after restart: %v", tt.Texts())
	}
}

func TestCommandsPageParameterizedCommands(t *testing.T) {
	a, tt := commandCardsTester(t)
	for _, button := range []string{"bot_kick", "bot_add", "bot_quota"} {
		info, ok := tt.AccessByRole(ui.RoleButton, a.Tf("cmd.copyButton", map[string]string{"cmd": button}))
		if !ok {
			t.Fatalf("button %q missing: %v", button, tt.Texts())
		}
		if !info.Disabled {
			t.Fatalf("%s should be disabled while its input is empty", button)
		}
	}

	nameFields := accessTextFields(tt, "Bot name")
	if len(nameFields) != 2 {
		t.Fatalf("bot name fields = %d, want 2", len(nameFields))
	}
	fillTextInput(t, tt, nameFields[0], "  Alpha  ")
	if info, _ := tt.AccessByRole(ui.RoleButton, a.Tf("cmd.copyButton", map[string]string{"cmd": "bot_kick"})); info.Disabled {
		t.Fatal("bot_kick stayed disabled after input")
	}
	if info, _ := tt.AccessByRole(ui.RoleButton, a.Tf("cmd.copyButton", map[string]string{"cmd": "bot_add"})); !info.Disabled {
		t.Fatal("bot_add should still be disabled before its own input")
	}
	clickAccessButton(t, tt, a.Tf("cmd.copyButton", map[string]string{"cmd": "bot_kick"}))
	if got := tt.Clipboard(); got != "bot_kick Alpha" {
		t.Fatalf("bot_kick clipboard = %q", got)
	}
	if !tt.HasText(a.T("cmd.copied")) {
		t.Fatalf("copy toast missing after bot_kick: %v", tt.Texts())
	}

	nameFields = accessTextFields(tt, "Bot name")
	fillTextInput(t, tt, nameFields[1], "Bravo")
	clickAccessButton(t, tt, a.Tf("cmd.copyButton", map[string]string{"cmd": "bot_add"}))
	if got := tt.Clipboard(); got != "bot_add Bravo" {
		t.Fatalf("bot_add clipboard = %q", got)
	}
	if !tt.HasText(a.T("cmd.copied")) {
		t.Fatalf("copy toast missing after bot_add: %v", tt.Texts())
	}

	numberFields := accessTextFields(tt, "Amount")
	if len(numberFields) != 1 {
		t.Fatalf("number fields = %d, want 1", len(numberFields))
	}
	fillTextInput(t, tt, numberFields[0], "abc")
	if info, _ := tt.AccessByRole(ui.RoleButton, a.Tf("cmd.copyButton", map[string]string{"cmd": "bot_quota"})); !info.Disabled {
		t.Fatal("bot_quota accepted letters instead of staying disabled")
	}
	numberFields = accessTextFields(tt, "Amount")
	fillTextInput(t, tt, numberFields[0], "5abc")
	clickAccessButton(t, tt, a.Tf("cmd.copyButton", map[string]string{"cmd": "bot_quota"}))
	if got := tt.Clipboard(); got != "bot_quota 5" {
		t.Fatalf("bot_quota clipboard = %q", got)
	}
	if !tt.HasText(a.T("cmd.copied")) {
		t.Fatalf("copy toast missing after bot_quota: %v", tt.Texts())
	}
}

func TestCommandsPageSplitButtonMenus(t *testing.T) {
	a, tt := commandCardsTester(t)
	for _, name := range []string{"bot_kick t", "bot_kick ct", "bot_add_t", "bot_add_ct"} {
		if _, ok := tt.AccessByRole(ui.RoleButton, name); ok {
			t.Fatalf("team-specific command %q still a direct button", name)
		}
	}

	menus := []struct {
		trigger  string
		variants []string
	}{
		{"bot_kick t / bot_kick ct", []string{"bot_kick t", "bot_kick ct"}},
		{"bot_add_t / bot_add_ct", []string{"bot_add_t", "bot_add_ct"}},
	}
	for _, menu := range menus {
		info, ok := tt.AccessByRole(ui.RoleMenuButton, menu.trigger)
		if !ok {
			t.Fatalf("menu trigger %q missing: %v", menu.trigger, tt.AccessAll())
		}
		if !info.Focusable {
			t.Fatalf("menu trigger %q is not focusable", menu.trigger)
		}
	}

	if err := tt.Focus("bot_add_t / bot_add_ct"); err != nil {
		t.Fatalf("focus add menu trigger: %v", err)
	}
	tt.Key(0, ui.KeyDown)
	if _, ok := tt.AccessByRole(ui.RoleMenuItem, "bot_add_t"); !ok {
		t.Fatal("keyboard did not open the add menu")
	}
	tt.Key(0, ui.KeyEnter)
	if got := tt.Clipboard(); got != "bot_add_t" {
		t.Fatalf("clipboard after keyboard selection = %q", got)
	}
	if _, ok := tt.AccessByRole(ui.RoleMenuItem, "bot_add_ct"); ok {
		t.Fatal("add menu stayed open after keyboard selection")
	}

	selections := []struct {
		trigger string
		item    string
	}{
		{"bot_kick t / bot_kick ct", "bot_kick t"},
		{"bot_kick t / bot_kick ct", "bot_kick ct"},
		{"bot_add_t / bot_add_ct", "bot_add_ct"},
	}
	for _, selection := range selections {
		clickAccessRole(t, tt, ui.RoleMenuButton, selection.trigger)
		items := strings.Split(selection.trigger, " / ")
		for _, item := range items {
			if _, ok := tt.AccessByRole(ui.RoleMenuItem, item); !ok {
				t.Fatalf("menu item %q missing from %q", item, selection.trigger)
			}
		}
		clickAccessRole(t, tt, ui.RoleMenuItem, selection.item)
		if got := tt.Clipboard(); got != selection.item {
			t.Fatalf("clipboard after %q menu item = %q", selection.item, got)
		}
		if !tt.HasText(a.T("cmd.copied")) {
			t.Fatalf("copy toast missing after %q menu item: %v", selection.item, tt.Texts())
		}
		for _, other := range items {
			if _, ok := tt.AccessByRole(ui.RoleMenuItem, other); ok {
				t.Fatalf("menu %q stayed open after selecting %q", selection.trigger, selection.item)
			}
		}
	}
}

func TestCommandsPageCoordinatedBuyCopiesSelectedWeapon(t *testing.T) {
	a, tt := commandCardsTester(t)
	if _, ok := tt.AccessByRole(ui.RoleButton, "elite"); ok {
		t.Fatalf("selected weapon should not have its own copy button: %v", tt.AccessAll())
	}
	clickAccessButton(t, tt, a.Tf("cmd.copyButton", map[string]string{"cmd": "bot_buy"}))
	if got := tt.Clipboard(); got != "bot_buy elite" {
		t.Fatalf("default bot_buy clipboard = %q, want %q", got, "bot_buy elite")
	}

	combo, ok := tt.AccessByRole(ui.RolePopUpButton, "TEAM BUY")
	if !ok {
		t.Fatalf("weapon dropdown missing: %v", tt.Texts())
	}
	tt.ClickAt(combo.Bounds.Center())
	tt.Frame()
	if err := tt.Click("ak47"); err != nil {
		t.Fatalf("choose ak47: %v", err)
	}
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "ak47"); ok {
		t.Fatalf("selected weapon should not have its own copy button: %v", tt.AccessAll())
	}
	clickAccessButton(t, tt, a.Tf("cmd.copyButton", map[string]string{"cmd": "bot_buy"}))
	if got := tt.Clipboard(); got != "bot_buy ak47" {
		t.Fatalf("selected bot_buy clipboard = %q, want %q", got, "bot_buy ak47")
	}
}

func TestCommandsPageTeamsCopy(t *testing.T) {
	_, tt := commandCardsTester(t)
	tt.Resize(780, 1500)
	tt.Frame()
	title, ok := tt.AccessByRole(ui.RoleText, "ADD ROSTERS")
	if !ok {
		t.Fatalf("ADD TEAMS title missing: %v", tt.Texts())
	}
	copyBlock, ok := tt.AccessByRole(ui.RoleButton, "Copy block")
	if !ok {
		t.Fatalf("Copy block button missing: %v", tt.AccessAll())
	}
	if copyBlock.Bounds.W <= 0 || copyBlock.Bounds.H <= 0 {
		t.Fatalf("Copy block button is not visible at minimum width: %+v", copyBlock.Bounds)
	}
	img := tt.Image()
	scanY := int(title.Bounds.Center().Y)
	cardRight := 0
	for x := img.Bounds().Max.X - 1; x >= img.Bounds().Min.X && cardRight == 0; x-- {
		c := img.RGBAAt(x, scanY)
		if c.A == 0 {
			continue
		}
		rgb := [3]uint8{c.R, c.G, c.B}
		for _, cardColor := range [][3]uint8{{255, 255, 255}, {44, 44, 46}} {
			if rgb == cardColor {
				cardRight = x + 1
				break
			}
		}
	}
	if cardRight == 0 {
		t.Fatal("ADD TEAMS card background not found")
	}
	if copyBlock.Bounds.X+copyBlock.Bounds.W > float32(cardRight) {
		t.Fatalf("Copy block overflows its card at minimum width: button %+v, card right %d", copyBlock.Bounds, cardRight)
	}
	teamSelect, ok := tt.AccessByRole(ui.RolePopUpButton, "Roster")
	if !ok {
		t.Fatalf("team selector missing: %v", tt.AccessAll())
	}
	if teamSelect.Bounds.W <= 0 || teamSelect.Bounds.H <= 0 {
		t.Fatalf("team selector is not visible at minimum width: %+v", teamSelect.Bounds)
	}
	if teamSelect.Bounds.X+teamSelect.Bounds.W > float32(cardRight) {
		t.Fatalf("team selector overflows its card at minimum width: selector %+v, card right %d", teamSelect.Bounds, cardRight)
	}
	clickAccessButton(t, tt, "Copy block")
	if got := tt.Clipboard(); got != teams[0].CT {
		t.Fatalf("team CT clipboard = %q, want %q", got, teams[0].CT)
	}
	if err := tt.Click("T"); err != nil {
		t.Fatalf("choose T side: %v", err)
	}
	tt.Frame()
	clickAccessButton(t, tt, "Copy block")
	if got := tt.Clipboard(); got != teams[0].T {
		t.Fatalf("team T clipboard = %q, want %q", got, teams[0].T)
	}
}

func TestErrorModalShowsCategoryMessageAndCode(t *testing.T) {
	cfg := core.DefaultConfig()
	cfg.FirstRunDone = true
	a := newApp(filepath.Join(t.TempDir(), "config.json"), cfg)
	tt := ui.NewTester(a.view, 980, 700)
	tt.Frame()
	a.fail(errors.New("steam executable not found"))
	tt.Frame()
	if !tt.HasText("Panel error") || !tt.HasText("Steam installation was not found.") {
		t.Fatalf("category modal missing: %v", tt.Texts())
	}
	if !tt.HasText("E1011") {
		t.Fatalf("error code missing: %v", tt.Texts())
	}
	if err := tt.Click("Got it"); err != nil {
		t.Fatalf("click OK: %v", err)
	}
	tt.Frame()
	if tt.HasText("E1011") {
		t.Fatal("modal did not close")
	}
	a.fail(errors.New("raw boom detail"))
	tt.Frame()
	if !tt.HasText("The panel hit an unknown error.") || !tt.HasText("E1099") {
		t.Fatalf("internal error not localized: %v", tt.Texts())
	}
	if tt.HasText("raw boom detail") {
		t.Fatalf("internal detail leaked into main message: %v", tt.Texts())
	}
	if err := tt.Click("Copy diagnostics code"); err != nil {
		t.Fatalf("copy error code: %v", err)
	}
	if got := tt.Clipboard(); got != "E1099 — raw boom detail" {
		t.Fatalf("copied text = %q", got)
	}
	a.errValue.Set(appError{Code: "E9999", Category: "custom", Detail: "raw unknown detail"})
	a.errOpen.Set(true)
	tt.Frame()
	if !tt.HasText("raw unknown detail") || !tt.HasText("E9999") {
		t.Fatalf("unknown category not shown raw: %v", tt.Texts())
	}
}

func TestStatusBarAndMissingDialog(t *testing.T) {
	requireIsolatedSteam(t)
	csgo := filepath.Join(t.TempDir(), "game", "csgo")
	if err := os.MkdirAll(filepath.Join(csgo, "cfg"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(csgo, "gameinfo.gi"), []byte("Game\tcsgo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, name := range core.BotConfigs {
		if err := os.WriteFile(filepath.Join(csgo, "cfg", name), []byte(""), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	parent := filepath.Dir(csgo)
	rel := core.ExpectedFiles[0]
	if err := os.MkdirAll(filepath.Dir(filepath.Join(parent, filepath.FromSlash(rel))), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(parent, filepath.FromSlash(rel)), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := core.DefaultConfig()
	cfg.FirstRunDone = true
	a := newApp(filepath.Join(t.TempDir(), "config.json"), cfg)
	a.csgo.Set(csgo)
	a.refresh(true)
	a.dir.Set(core.Directory{Selected: csgo, Valid: true, SteamFound: true})
	report := a.files.Get()
	if report.OK || len(report.Missing) == 0 || len(report.Misplaced) == 0 {
		t.Fatalf("unexpected report: %+v", report)
	}
	tt := ui.NewTester(a.view, 1280, 700)
	tt.Frame()
	if tt.HasText("Directory") || tt.HasText(csgo) {
		t.Fatalf("removed directory detail still shown in status bar: %v", tt.Texts())
	}
	if !tt.HasText("Wrong folder") {
		t.Fatalf("files hint missing: %v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Show missing files"); !ok {
		t.Fatalf("files dot should be a button in the red state: %v", tt.Texts())
	}
	if err := tt.Click("Settings"); err != nil {
		t.Fatalf("click Settings: %v", err)
	}
	tt.Frame()
	if tt.HasText(rel) || tt.HasText(report.Missing[0]) {
		t.Fatalf("Settings still lists missing or misplaced files: %v", tt.Texts())
	}
	if err := tt.Click("Start"); err != nil {
		t.Fatalf("click Overview: %v", err)
	}
	tt.Frame()
	if err := tt.Click("Show missing files"); err != nil {
		t.Fatalf("click files light: %v", err)
	}
	tt.Frame()
	wantTitle := "Files not found (" + strconv.Itoa(len(report.Missing)) + ")"
	if !tt.HasText(wantTitle) {
		t.Fatalf("missing dialog title %q absent: %v", wantTitle, tt.Texts())
	}
	if !tt.HasText(rel) || !tt.HasText(report.Missing[0]) {
		t.Fatalf("missing/misplaced paths not listed: %v", tt.Texts())
	}
	if err := tt.Click("Got it"); err != nil {
		t.Fatalf("click OK: %v", err)
	}
	tt.Frame()
	if tt.HasText(wantTitle) {
		t.Fatal("missing dialog did not close")
	}
	a.files.Set(core.FilesReport{OK: true, Total: 1, Present: 1})
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, "Show missing files"); ok {
		t.Fatal("files dot must not be a button outside the red state")
	}
}

func TestCS2RunningStatusMovesToStatusBar(t *testing.T) {
	requireIsolatedSteam(t)
	cfg := core.DefaultConfig()
	cfg.FirstRunDone = true
	a := newApp(filepath.Join(t.TempDir(), "config.json"), cfg)
	a.refresh(true)
	tt := ui.NewTester(a.view, 980, 700)
	tt.Frame()
	findText := func(text string) (ui.AccessInfo, int) {
		var found ui.AccessInfo
		count := 0
		for _, info := range tt.AccessAll() {
			if info.Role == ui.RoleText && info.Name == text {
				found = info
				count++
			}
		}
		return found, count
	}
	dotRect := func(label, value ui.Rect) ui.Rect {
		return ui.Rect{X: label.X - 14, Y: label.Center().Y - 4, W: 8, H: 8}
	}
	hasDotColor := func(label, value ui.Rect, colors ...[3]uint8) bool {
		r := dotRect(label, value)
		for _, c := range colors {
			if hasColorInRect(tt, r, c) {
				return true
			}
		}
		return false
	}
	checkStatusRow := func(name string) (ui.AccessInfo, ui.AccessInfo) {
		t.Helper()
		files, count := findText(a.T("st.files"))
		if count != 1 {
			t.Fatalf("Files status label count=%d texts=%v", count, tt.Texts())
		}
		label, count := findText(a.T("st.cs2"))
		if count != 1 {
			t.Fatalf("CS2 label count=%d texts=%v", count, tt.Texts())
		}
		value, count := findText(name)
		if count != 1 {
			t.Fatalf("%s count=%d texts=%v", name, count, tt.Texts())
		}
		if label.Bounds.X >= files.Bounds.X || value.Bounds.X >= files.Bounds.X {
			t.Fatalf("CS2 status is not left of Files: %+v %+v vs %+v", label.Bounds, value.Bounds, files.Bounds)
		}
		if d := label.Bounds.Center().Y - files.Bounds.Center().Y; d < -8 || d > 8 {
			t.Fatalf("CS2 label is not aligned with Files label: dy=%+.1f", d)
		}
		if d := value.Bounds.Center().Y - label.Bounds.Center().Y; d < -2 || d > 2 {
			t.Fatalf("%s is not on the CS2 label line: %+v vs %+v", name, value.Bounds, label.Bounds)
		}
		return label, value
	}
	label, closed := checkStatusRow(a.T("app.closed"))
	if tt.HasText(a.T("app.running")) {
		t.Fatalf("running CS2 status shown while closed: %v", tt.Texts())
	}
	if !hasDotColor(label.Bounds, closed.Bounds, [3]uint8{113, 113, 122}, [3]uint8{161, 161, 170}) {
		t.Fatalf("closed CS2 status dot should be muted: %+v", dotRect(label.Bounds, closed.Bounds))
	}
	a.mode.Set(core.ModeInfo{CS2Running: true})
	tt.Frame()
	label, running := checkStatusRow(a.T("app.running"))
	if tt.HasText(a.T("app.closed")) {
		t.Fatalf("closed CS2 status shown while running: %v", tt.Texts())
	}
	if !hasDotColor(label.Bounds, running.Bounds, [3]uint8{22, 163, 74}, [3]uint8{34, 197, 94}) {
		t.Fatalf("running CS2 status dot should be green: %+v", dotRect(label.Bounds, running.Bounds))
	}
}

func TestEmptyDirectoryPromptExemptsCommands(t *testing.T) {
	isolateSteamEnv(t)
	cfg := core.DefaultConfig()
	cfg.FirstRunDone = true
	a := newApp(filepath.Join(t.TempDir(), "config.json"), cfg)
	a.refresh(true)
	tt := ui.NewTester(a.view, 980, 800)
	tt.Frame()
	for _, label := range []string{"Start", "Customize"} {
		if err := tt.Click(label); err != nil {
			t.Fatalf("click %s: %v", label, err)
		}
		tt.Frame()
		if !tt.HasText(a.T("notice.chooseDirFirst")) {
			t.Fatalf("%s did not show the directory prompt: %v", label, tt.Texts())
		}
		settingsEntries := 0
		for _, info := range tt.AccessAll() {
			if info.Role == ui.RoleTreeItem && info.Name == a.T("nav.settings") {
				settingsEntries++
			}
		}
		if settingsEntries != 1 {
			t.Fatalf("%s Settings entries = %d, want only sidebar: %v", label, settingsEntries, tt.Texts())
		}
	}
	clickGameplayTab(t, tt, a.T("bi.title"))
	if !tt.HasText(a.T("notice.chooseDirFirst")) {
		t.Fatalf("Bot items tab did not show the directory prompt: %v", tt.Texts())
	}
	clickGameplayTab(t, tt, a.T("skins.title"))
	if tt.HasText(a.T("notice.chooseDirFirst")) {
		t.Fatalf("Local skins tab showed the directory prompt: %v", tt.Texts())
	}
	if !tt.HasText(a.T("skins.vacNotice")) {
		t.Fatalf("Local skins tab not shown without a directory: %v", tt.Texts())
	}
	if err := tt.Click("Commands"); err != nil {
		t.Fatalf("click Commands: %v", err)
	}
	tt.Frame()
	if tt.HasText(a.T("notice.chooseDirFirst")) {
		t.Fatalf("Commands showed the directory prompt: %v", tt.Texts())
	}
	if !tt.HasText(a.T("cmd.h.gameMode")) {
		t.Fatalf("Commands page not shown without a directory: %v", tt.Texts())
	}
	if err := tt.Click(a.T("nav.settings")); err != nil {
		t.Fatalf("click Settings: %v", err)
	}
	tt.Frame()
	if a.page.Get() != "settings" {
		t.Fatalf("page after clicking Settings = %q, want settings", a.page.Get())
	}
	if !tt.HasText(a.T("settings.install")) {
		t.Fatalf("Settings page not shown: %v", tt.Texts())
	}
}

func TestAppearanceSettingAppliesAndPersists(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	cfg := core.DefaultConfig()
	cfg.FirstRunDone = true
	a := newApp(cfgPath, cfg)
	var applied []mygo.ThemeSource
	a.applyTheme = func(source mygo.ThemeSource) { applied = append(applied, source) }
	tt := ui.NewTester(a.view, 980, 900)
	tt.Frame()
	if err := tt.Click(a.T("nav.settings")); err != nil {
		t.Fatalf("click Settings: %v", err)
	}
	tt.Frame()
	if !tt.HasText(a.T("settings.appearance")) {
		t.Fatalf("Appearance setting missing: %v", tt.Texts())
	}
	if err := tt.Click(a.T("appearance.light")); err != nil {
		t.Fatalf("click Light: %v", err)
	}
	tt.Frame()
	if len(applied) != 1 || applied[0] != mygo.ThemeLight {
		t.Fatalf("applied themes after Light = %v, want [%s]", applied, mygo.ThemeLight)
	}
	if got := a.appearance.Peek(); got != 1 {
		t.Fatalf("appearance index after Light = %d, want 1", got)
	}
	saved, err := core.LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Appearance != core.AppearanceLight {
		t.Fatalf("saved appearance = %q, want %q", saved.Appearance, core.AppearanceLight)
	}
	if err := tt.Click(a.T("appearance.dark")); err != nil {
		t.Fatalf("click Dark: %v", err)
	}
	tt.Frame()
	if len(applied) != 2 || applied[1] != mygo.ThemeDark {
		t.Fatalf("applied themes after Dark = %v", applied)
	}
	saved, err = core.LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Appearance != core.AppearanceDark {
		t.Fatalf("saved appearance = %q, want %q", saved.Appearance, core.AppearanceDark)
	}
	if err := tt.Click(a.T("appearance.system")); err != nil {
		t.Fatalf("click System: %v", err)
	}
	tt.Frame()
	if len(applied) != 3 || applied[2] != mygo.ThemeSystem {
		t.Fatalf("applied themes after System = %v", applied)
	}
	if got := a.appearance.Peek(); got != 0 {
		t.Fatalf("appearance index after System = %d, want 0", got)
	}
	saved, err = core.LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Appearance != core.AppearanceSystem {
		t.Fatalf("saved appearance = %q, want %q", saved.Appearance, core.AppearanceSystem)
	}
}

func TestAppearanceStartupAppliesSavedTheme(t *testing.T) {
	cfg := core.DefaultConfig()
	cfg.FirstRunDone = true
	cfg.Appearance = core.AppearanceDark
	a := newApp(filepath.Join(t.TempDir(), "config.json"), cfg)
	var applied mygo.ThemeSource
	a.applyTheme = func(source mygo.ThemeSource) { applied = source }
	a.applyAppearance()
	if applied != mygo.ThemeDark {
		t.Fatalf("startup applied theme = %q, want %q", applied, mygo.ThemeDark)
	}
}

func TestOverviewConsolidatesFrequentControls(t *testing.T) {
	a, tt, csgo := issue8App(t)
	tt.Resize(980, 1200)
	tt.Frame()
	if !tt.HasText(a.T("pre.aim")) || !tt.HasText(a.T("pre.nades")) {
		t.Fatalf("Aim or Nades card missing from Overview: %v", tt.Texts())
	}
	for _, absent := range []string{"Quick state", "Open presets", "CS2 folder", "⚙"} {
		if tt.HasText(absent) {
			t.Fatalf("removed Overview or title-bar content %q still shown: %v", absent, tt.Texts())
		}
	}
	body, ok := tt.AccessByRole(ui.RoleRadio, "Body")
	if !ok {
		t.Fatalf("Aim body control missing: %v", tt.Texts())
	}
	tt.ClickAt(body.Bounds.Center())
	tt.Frame()
	if got := core.ReadPresets(csgo).Aim; got != "body" {
		t.Fatalf("aim after Overview click = %q, want body", got)
	}
	off, ok := tt.AccessByRole(ui.RoleRadio, "Off")
	if !ok {
		t.Fatalf("Nades off control missing: %v", tt.Texts())
	}
	tt.ClickAt(off.Bounds.Center())
	tt.Frame()
	if got := core.ReadPresets(csgo).Nades; got != "off" {
		t.Fatalf("nades after Overview click = %q, want off", got)
	}
}

func dropKnivesViewFixture(t *testing.T, bindLine string) (string, string, *App) {
	t.Helper()
	requireIsolatedSteam(t)
	csgo := filepath.Join(t.TempDir(), "game", "csgo")
	if err := os.MkdirAll(filepath.Join(csgo, "cfg"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(csgo, "gameinfo.gi"), []byte("Game\tcsgo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfgText := "mp_drop_knife_enable 1\n" + bindLine + "\n"
	for _, name := range core.BotConfigs {
		if err := os.WriteFile(filepath.Join(csgo, "cfg", name), []byte(cfgText), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	cfg := core.DefaultConfig()
	cfg.FirstRunDone = true
	cfg.CSGOPath = csgo
	if err := core.SaveConfig(cfgPath, cfg); err != nil {
		t.Fatal(err)
	}
	a := newApp(cfgPath, cfg)
	a.refresh(true)
	return csgo, cfgPath, a
}

func openDropKnivesPage(t *testing.T, a *App) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(a.view, 980, 1800)
	tt.Frame()
	if err := tt.Click(a.T("nav.gameplay")); err != nil {
		t.Fatalf("click Gameplay: %v", err)
	}
	tt.Frame()
	if err := tt.Click(a.T("gameplay.knives")); err != nil {
		t.Fatalf("click Drop knives: %v", err)
	}
	tt.Frame()
	return tt
}

func TestDropKnivesKeyCaptureEscapeAndFocusLoss(t *testing.T) {
	csgo, _, a := dropKnivesViewFixture(t, `bind kp_1 "subclass_create 500"`)
	before, err := os.ReadFile(filepath.Join(csgo, "cfg", core.BotConfigs[0]))
	if err != nil {
		t.Fatal(err)
	}
	tt := openDropKnivesPage(t, a)
	clickAccessButton(t, tt, a.T("knives.triggerKey"))
	if !tt.HasText("Press any key…") {
		t.Fatalf("capture state not shown: %v", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if tt.HasText("Press any key…") {
		t.Fatal("Escape did not cancel capture")
	}
	if got := core.ReadDropKnives(csgo).BindKey; got != "kp_1" {
		t.Fatalf("Escape changed bind key to %q", got)
	}
	after, err := os.ReadFile(filepath.Join(csgo, "cfg", core.BotConfigs[0]))
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(before) {
		t.Fatalf("Escape changed config: %q", after)
	}

	clickAccessButton(t, tt, a.T("knives.triggerKey"))
	tt.Frame()
	if !tt.HasText("Press any key…") {
		t.Fatalf("capture state not shown again: %v", tt.Texts())
	}
	if err := tt.Focus("Bayonet (500)"); err != nil {
		t.Fatalf("move focus: %v", err)
	}
	tt.Frame()
	if tt.HasText("Press any key…") {
		t.Fatal("focus loss did not cancel capture")
	}
	if got := core.ReadDropKnives(csgo).BindKey; got != "kp_1" {
		t.Fatalf("focus loss changed bind key to %q", got)
	}
	after, err = os.ReadFile(filepath.Join(csgo, "cfg", core.BotConfigs[0]))
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(before) {
		t.Fatalf("focus loss changed config: %q", after)
	}
}

func TestDropKnivesCaptureAndClearAll(t *testing.T) {
	csgo, cfgPath, a := dropKnivesViewFixture(t, `bind kp_1 "subclass_create 500;subclass_create 503"`)
	tt := openDropKnivesPage(t, a)
	clickAccessButton(t, tt, a.T("knives.triggerKey"))
	if !tt.HasText("Press any key…") {
		t.Fatalf("capture state not shown: %v", tt.Texts())
	}
	tt.Key(0, ui.KeyP)
	tt.Frame()
	if tt.HasText("Press any key…") {
		t.Fatal("capture did not finish after valid key")
	}
	if !tt.HasText("p") {
		t.Fatalf("new bind key not shown: %v", tt.Texts())
	}
	if d := core.ReadDropKnives(csgo); d.BindKey != "p" || strings.Join(d.Selected, ",") != "500,503" {
		t.Fatalf("captured key not persisted: %+v", d)
	}
	saved, err := core.LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if saved.DropKnifeBind != "p" {
		t.Fatalf("saved bind key = %q, want p", saved.DropKnifeBind)
	}

	for _, label := range []string{"Bayonet (500)", "Classic Knife (503)"} {
		if err := tt.Click(label); err != nil {
			t.Fatalf("click %s: %v", label, err)
		}
		tt.Frame()
	}
	if !tt.HasText("No knives selected") {
		t.Fatalf("cleared selection state not shown: %v", tt.Texts())
	}
	if !tt.HasText("p") {
		t.Fatalf("bind key not retained on page: %v", tt.Texts())
	}
	d := core.ReadDropKnives(csgo)
	if d.BindKey != "p" || len(d.Selected) != 0 {
		t.Fatalf("clear lost remembered key: %+v", d)
	}
	body, err := os.ReadFile(filepath.Join(csgo, "cfg", core.BotConfigs[0]))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(body), "unbind ") != 1 || !strings.Contains(string(body), "unbind p") {
		t.Fatalf("clear did not write one unbind line: %q", body)
	}
	saved, err = core.LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if saved.DropKnifeBind != "p" || len(saved.DropKnifeSubclasses) != 0 {
		t.Fatalf("saved state after clear = %+v %+v", saved.DropKnifeBind, saved.DropKnifeSubclasses)
	}

	restarted := newApp(cfgPath, saved)
	restarted.refresh(true)
	rt := openDropKnivesPage(t, restarted)
	if !rt.HasText("p") || !rt.HasText("No knives selected") {
		t.Fatalf("restart lost remembered state: %v", rt.Texts())
	}
}

func issue8App(t *testing.T) (*App, *ui.Tester, string) {
	t.Helper()
	requireIsolatedSteam(t)
	csgo := filepath.Join(t.TempDir(), "game", "csgo")
	if err := os.MkdirAll(filepath.Join(csgo, "cfg"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(csgo, "gameinfo.gi"), []byte("Game\tcsgo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	body := "sv_cheats 1\n" +
		"bot_aim head\n" +
		"bot_nades more\n" +
		"bh_identity_mode player\n" +
		"bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer weapons 1\n" +
		"mp_overtime_enable 1\n" +
		"mp_friendlyfire 0\n" +
		"mp_solid_enemies 0\n" +
		"sv_enablebunnyhopping 0\n" +
		"sv_autobunnyhopping 0\n" +
		"mp_c4timer 40\n" +
		"inferno_damage 20\n" +
		"inferno_damage_ct 20\n" +
		"mp_drop_knife_enable 1\n" +
		"bind \\ \"subclass_create 500;subclass_create 503\"\n"
	for _, name := range core.BotConfigs {
		if err := os.WriteFile(filepath.Join(csgo, "cfg", name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cfg := core.DefaultConfig()
	cfg.FirstRunDone = true
	cfg.CSGOPath = csgo
	cfg.Language = "english"
	cfg.CustomPaths = []string{csgo}
	a := newApp(filepath.Join(t.TempDir(), "config.json"), cfg)
	a.refresh(true)
	tt := ui.NewTester(a.view, 980, 700)
	tt.Frame()
	return a, tt, csgo
}

func submitRuleInput(t *testing.T, tt *ui.Tester, label, value string) {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleTextField, label)
	if !ok {
		t.Fatalf("text field %s not found", label)
	}
	tt.ClickAt(info.Bounds.Center())
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type(value)
	tt.Key(0, ui.KeyEnter)
}

func fillRuleInput(t *testing.T, tt *ui.Tester, label, value string) {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleTextField, label)
	if !ok {
		t.Fatalf("text field %s not found", label)
	}
	tt.ClickAt(info.Bounds.Center())
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type(value)
}

func blurRuleInput(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	info, ok := tt.AccessByRole(ui.RoleTextField, label)
	if !ok {
		t.Fatalf("text field %s not found", label)
	}
	tt.ClickAt(info.Bounds.Center())
	tt.Frame()
}

func assertBotConfigsContain(t *testing.T, csgo string, snippets ...string) {
	t.Helper()
	for _, name := range core.BotConfigs {
		body, err := os.ReadFile(filepath.Join(csgo, "cfg", name))
		if err != nil {
			t.Fatal(err)
		}
		for _, snippet := range snippets {
			if !strings.Contains(string(body), snippet) {
				t.Fatalf("%s missing %q:\n%s", name, snippet, body)
			}
		}
	}
}

func TestRuleNumericFieldsSaveOnFocusLoss(t *testing.T) {
	a, tt, csgo := issue8App(t)
	if err := tt.Click(a.T("nav.gameplay")); err != nil {
		t.Fatalf("click Gameplay: %v", err)
	}
	if err := tt.Click(a.T("gameplay.rules")); err != nil {
		t.Fatalf("click rules: %v", err)
	}
	fillRuleInput(t, tt, a.T("rules.c4"), "55")
	if got := core.ReadRules(csgo); got.C4Timer != 40 {
		t.Fatalf("typing alone changed C4 timer to %d", got.C4Timer)
	}
	blurRuleInput(t, tt, a.T("rules.molotov"))
	if got := core.ReadRules(csgo); got.C4Timer != 55 {
		t.Fatalf("C4 timer after blur = %d, want 55", got.C4Timer)
	}
	assertBotConfigsContain(t, csgo, "mp_c4timer 55\n")
	if !tt.HasText(a.T("toast.rulesChanged")) {
		t.Fatalf("C4 change toast missing: %v", tt.Texts())
	}

	fillRuleInput(t, tt, a.T("rules.molotov"), "0.75")
	if got := core.ReadRules(csgo); got.MolotovMultiplier != 0.5 {
		t.Fatalf("typing alone changed molotov multiplier to %v", got.MolotovMultiplier)
	}
	blurRuleInput(t, tt, a.T("rules.c4"))
	if got := core.ReadRules(csgo); got.MolotovMultiplier != 0.75 {
		t.Fatalf("molotov multiplier after blur = %v, want 0.75", got.MolotovMultiplier)
	}
	assertBotConfigsContain(t, csgo, "inferno_damage 30\n", "inferno_damage_ct 30\n")
}

func TestRuleNumericUnchangedValueSkipsSaveFeedback(t *testing.T) {
	a, tt, csgo := issue8App(t)
	if err := tt.Click(a.T("nav.gameplay")); err != nil {
		t.Fatalf("click Gameplay: %v", err)
	}
	if err := tt.Click(a.T("gameplay.rules")); err != nil {
		t.Fatalf("click rules: %v", err)
	}
	fillRuleInput(t, tt, a.T("rules.c4"), "40")
	blurRuleInput(t, tt, a.T("rules.molotov"))
	if tt.HasText(a.T("toast.rulesChanged")) {
		t.Fatalf("unchanged C4 value showed toast: %v", tt.Texts())
	}
	if a.notice.Get() != "" {
		t.Fatalf("unchanged C4 value showed notice: %q", a.notice.Get())
	}
	fillRuleInput(t, tt, a.T("rules.molotov"), "0.5")
	blurRuleInput(t, tt, a.T("rules.c4"))
	if tt.HasText(a.T("toast.rulesChanged")) {
		t.Fatalf("unchanged molotov value showed toast: %v", tt.Texts())
	}
	if a.notice.Get() != "" {
		t.Fatalf("unchanged molotov value showed notice: %q", a.notice.Get())
	}
	if got := core.ReadRules(csgo); got.C4Timer != 40 || got.MolotovMultiplier != 0.5 {
		t.Fatalf("rules changed after unchanged input: %+v", got)
	}
}

func TestRulesPageHasNoApplyButtons(t *testing.T) {
	a, tt, _ := issue8App(t)
	if err := tt.Click(a.T("nav.gameplay")); err != nil {
		t.Fatalf("click Gameplay: %v", err)
	}
	if err := tt.Click(a.T("gameplay.rules")); err != nil {
		t.Fatalf("click rules: %v", err)
	}
	if info, ok := tt.AccessByRole(ui.RoleButton, "Apply"); ok {
		t.Fatalf("Apply button still shown: %+v", info)
	}
}

func TestRuleNumericInvalidInputRestoredOnFocusLoss(t *testing.T) {
	cases := []struct {
		name, field, other, value, wantText, noticeKey string
		c4                                             int
		molotov                                        float64
	}{
		{"c4 parse", "rules.c4", "rules.molotov", "bad", "40", "notice.c4Invalid", 40, 0.5},
		{"c4 low", "rules.c4", "rules.molotov", "5", "40", "notice.c4Invalid", 40, 0.5},
		{"c4 high", "rules.c4", "rules.molotov", "1000", "40", "notice.c4Invalid", 40, 0.5},
		{"molotov parse", "rules.molotov", "rules.c4", "bad", "0.5", "notice.molotovInvalid", 40, 0.5},
		{"molotov negative", "rules.molotov", "rules.c4", "-1", "0.5", "notice.molotovInvalid", 40, 0.5},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a, tt, csgo := issue8App(t)
			if err := tt.Click(a.T("nav.gameplay")); err != nil {
				t.Fatalf("click Gameplay: %v", err)
			}
			if err := tt.Click(a.T("gameplay.rules")); err != nil {
				t.Fatalf("click rules: %v", err)
			}
			fillRuleInput(t, tt, a.T(tc.field), tc.value)
			blurRuleInput(t, tt, a.T(tc.other))
			if tc.field == "rules.c4" && a.c4Text.Get() != tc.wantText {
				t.Fatalf("C4 input restored to %q, want %q", a.c4Text.Get(), tc.wantText)
			}
			if tc.field == "rules.molotov" && a.molotovText.Get() != tc.wantText {
				t.Fatalf("molotov input restored to %q, want %q", a.molotovText.Get(), tc.wantText)
			}
			if !tt.HasText(a.T(tc.noticeKey)) {
				t.Fatalf("validation notice missing: %v", tt.Texts())
			}
			if got := core.ReadRules(csgo); got.C4Timer != tc.c4 || got.MolotovMultiplier != tc.molotov {
				t.Fatalf("invalid input changed rules: %+v", got)
			}
			assertBotConfigsContain(t, csgo, "mp_c4timer 40\n", "inferno_damage 20\n")
		})
	}
}

func TestRuleNumericEnterThenFocusLossDoesNotRepeatFeedback(t *testing.T) {
	a, tt, csgo := issue8App(t)
	if err := tt.Click(a.T("nav.gameplay")); err != nil {
		t.Fatalf("click Gameplay: %v", err)
	}
	if err := tt.Click(a.T("gameplay.rules")); err != nil {
		t.Fatalf("click rules: %v", err)
	}
	submitRuleInput(t, tt, a.T("rules.c4"), "55")
	if !tt.HasText(a.T("toast.rulesChanged")) {
		t.Fatalf("rule changed toast missing: %v", tt.Texts())
	}
	tt.Advance(10 * time.Second)
	if tt.HasText(a.T("toast.rulesChanged")) {
		t.Fatalf("toast did not expire before focus loss: %v", tt.Texts())
	}
	blurRuleInput(t, tt, a.T("rules.molotov"))
	if tt.HasText(a.T("toast.rulesChanged")) {
		t.Fatalf("focus loss after Enter repeated toast: %v", tt.Texts())
	}
	if a.notice.Get() != "" {
		t.Fatalf("focus loss after Enter showed notice: %q", a.notice.Get())
	}
	if got := core.ReadRules(csgo); got.C4Timer != 55 {
		t.Fatalf("C4 timer = %d, want 55", got.C4Timer)
	}
}

func TestRuleAndDropKnivesFeedbackRestoresInvalidInput(t *testing.T) {
	a, tt, csgo := issue8App(t)
	if err := tt.Click(a.T("nav.gameplay")); err != nil {
		t.Fatalf("click Gameplay: %v", err)
	}
	if err := tt.Click(a.T("gameplay.rules")); err != nil {
		t.Fatalf("click rules: %v", err)
	}
	tt.Resize(980, 1000)
	tt.Frame()
	submitRuleInput(t, tt, a.T("rules.c4"), "bad")
	if a.c4Text.Get() != "40" {
		t.Fatalf("invalid C4 input was not restored: %q", a.c4Text.Get())
	}
	if !tt.HasText(a.T("notice.c4Invalid")) {
		t.Fatalf("C4 validation notice missing: %v", tt.Texts())
	}
	submitRuleInput(t, tt, a.T("rules.c4"), "55")
	if got := core.ReadRules(csgo); got.C4Timer != 55 {
		t.Fatalf("C4 timer = %d, want 55", got.C4Timer)
	}
	if !tt.HasText(a.T("toast.rulesChanged")) {
		t.Fatalf("rule changed toast missing: %v", tt.Texts())
	}

	submitRuleInput(t, tt, a.T("rules.molotov"), "bad")
	if a.molotovText.Get() != "0.5" {
		t.Fatalf("invalid molotov input was not restored: %q", a.molotovText.Get())
	}
	if !tt.HasText(a.T("notice.molotovInvalid")) {
		t.Fatalf("molotov validation notice missing: %v", tt.Texts())
	}

	if err := tt.Click(a.T("gameplay.knives")); err != nil {
		t.Fatalf("click drop knives: %v", err)
	}
	if err := tt.Click(a.T("pre.enabled")); err != nil {
		t.Fatalf("click drop knives toggle: %v", err)
	}
	if !tt.HasText(a.T("toast.dropKnivesChanged")) {
		t.Fatalf("drop knives toast missing: %v", tt.Texts())
	}
}

func TestInconsistentConfigWarningAndNormalization(t *testing.T) {
	a, tt, csgo := issue8App(t)
	other := filepath.Join(csgo, "cfg", core.BotConfigs[1])
	raw, err := os.ReadFile(other)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(other, []byte(strings.Replace(string(raw), "mp_c4timer 40", "mp_c4timer 99", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	a.refresh(true)
	tt.Frame()
	warning := a.Tf("notice.cfgInconsistent", map[string]string{"fields": a.T("rules.c4")})
	if !tt.HasText(warning) {
		t.Fatalf("inconsistency warning missing: %v", tt.Texts())
	}
	if err := tt.Click(a.T("nav.gameplay")); err != nil {
		t.Fatalf("click Gameplay: %v", err)
	}
	if err := tt.Click(a.T("gameplay.rules")); err != nil {
		t.Fatalf("click rules: %v", err)
	}
	submitRuleInput(t, tt, a.T("rules.c4"), "55")
	if len(a.inconsistent.Get()) != 0 {
		t.Fatalf("inconsistency remained after write: %v", a.inconsistent.Get())
	}
	if tt.HasText(warning) {
		t.Fatalf("inconsistency warning stayed after normalization: %v", tt.Texts())
	}
}

func TestLaunchOptionsFailureSuppressesModeSuccessToast(t *testing.T) {
	a, tt := brokenLaunchOptionsFixture(t)
	if err := tt.Click("Play against bots"); err != nil {
		t.Fatalf("click Bot Mode: %v", err)
	}
	tt.Frame()
	if tt.HasExactText(a.T("toast.modeChanged")) {
		t.Fatalf("mode success toast shown after launch failure: %v", tt.Texts())
	}
	if !tt.HasText("Could not update Steam launch options:") {
		t.Fatalf("launch failure notice missing: %v", tt.Texts())
	}
}

func TestPeriodicRefreshDoesNotRemakeUnchangedSignals(t *testing.T) {
	a, tt, _ := issue8App(t)
	n := len(tt.Remakes())
	a.refresh(false)
	tt.Frame()
	for _, remake := range tt.Remakes()[n:] {
		if remake.Remade() {
			t.Fatalf("unchanged refresh remade %d nodes at %s (%s)", remake.Made, remake.At, remake.Cause)
		}
	}
}
