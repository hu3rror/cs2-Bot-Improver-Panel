package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

func errorModalApp(t *testing.T, lang string) (*App, *ui.Tester) {
	t.Helper()
	cfg := core.DefaultConfig()
	cfg.FirstRunDone = true
	cfg.Language = lang
	a := newApp(filepath.Join(t.TempDir(), "config.json"), cfg)
	tt := ui.NewTester(a.view, 980, 700)
	tt.Frame()
	return a, tt
}

func TestErrorModalLocalizesInternalCategoryAndKeepsDetailCopy(t *testing.T) {
	a, tt := errorModalApp(t, "schinese")
	a.fail(errors.New("raw boom detail"))
	tt.Frame()
	if !tt.HasText(a.T("errcat.internal")) {
		t.Fatalf("internal category not localized: %v", tt.Texts())
	}
	if tt.HasText("raw boom detail") {
		t.Fatalf("internal detail shown as main message: %v", tt.Texts())
	}
	if !tt.HasText("E1099") {
		t.Fatalf("internal code missing: %v", tt.Texts())
	}
	if err := tt.Click(a.T("err.copyCode")); err != nil {
		t.Fatalf("copy error code: %v", err)
	}
	if got := tt.Clipboard(); got != "E1099 — raw boom detail" {
		t.Fatalf("copied text = %q", got)
	}
}

func TestErrorModalKeepsKnownCategoryBehavior(t *testing.T) {
	a, tt := errorModalApp(t, "english")
	a.fail(errors.New("steam executable not found"))
	tt.Frame()
	if !tt.HasText("Steam installation was not found.") {
		t.Fatalf("known category message missing: %v", tt.Texts())
	}
}

func TestClassifyErrorInternalAndLaunchOptions(t *testing.T) {
	internal := classifyError(errors.New("raw boom detail"))
	if internal.Code != "E1099" || internal.Category != "internal" {
		t.Fatalf("internal classification = %+v", internal)
	}
	launch := classifyError(errors.New("update launch options: blocked"))
	if launch.Code != "E1014" || launch.Category != "steam" {
		t.Fatalf("launch options classification = %+v", launch)
	}
}

func brokenLaunchOptionsFixture(t *testing.T) (*App, *ui.Tester) {
	t.Helper()
	requireIsolatedSteam(t)
	root := t.TempDir()
	csgo := filepath.Join(root, "steamapps", "common", "Counter-Strike Global Offensive", "game", "csgo")
	if err := os.MkdirAll(filepath.Join(csgo, "cfg"), 0o755); err != nil {
		t.Fatal(err)
	}
	original := "SearchPaths\n{\n\tGame_LowViolence\tcsgo_lv // Perfect World content override\n\n\tGame\tcsgo\n\tGame\tcore\n}\n"
	if err := os.WriteFile(filepath.Join(csgo, "gameinfo.gi"), []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}
	badVdf := filepath.Join(root, "userdata", "111", "config", "localconfig.vdf")
	if err := os.MkdirAll(badVdf, 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := core.DefaultConfig()
	cfg.FirstRunDone = true
	cfg.CSGOPath = csgo
	cfg.Language = "english"
	cfg.SetMode("online")
	a := newApp(filepath.Join(t.TempDir(), "config.json"), cfg)
	a.components = &fakeUpstreamService{inspectFn: func(string, core.Catalog) core.UpstreamPatchInspection {
		return core.UpstreamPatchInspection{Installed: core.InstalledPatch{State: core.InstalledStateInstalled, Tag: "v1.4.10"}}
	}}
	a.refresh(true)
	tt := ui.NewTester(a.view, 980, 700)
	tt.Frame()
	return a, tt
}

func assertLaunchOptionsModal(t *testing.T, a *App, tt *ui.Tester) {
	t.Helper()
	tt.Frame()
	if !tt.HasText("E1014") {
		t.Fatalf("E1014 missing: %v", tt.Texts())
	}
	if !tt.HasText("Could not update Steam launch options:") {
		t.Fatalf("localized launch-options message missing: %v", tt.Texts())
	}
	if err := tt.Click(a.T("err.copyCode")); err != nil {
		t.Fatalf("copy error code: %v", err)
	}
	clip := tt.Clipboard()
	if !strings.HasPrefix(clip, "E1014 — update launch options: ") {
		t.Fatalf("copied E1014 text = %q", clip)
	}
}

func TestLaunchFailureShowsE1014AndLocalizedMessage(t *testing.T) {
	a, tt := brokenLaunchOptionsFixture(t)
	if err := tt.Click("Start CS2"); err != nil {
		t.Fatalf("click launch: %v", err)
	}
	assertLaunchOptionsModal(t, a, tt)
}

func TestModeSwitchLaunchOptionsFailureShowsE1014AndLocalizedMessage(t *testing.T) {
	a, tt := brokenLaunchOptionsFixture(t)
	if err := tt.Click("Play against bots"); err != nil {
		t.Fatalf("click bot mode: %v", err)
	}
	assertLaunchOptionsModal(t, a, tt)
	if err := tt.Click(a.T("err.copyCode")); err != nil {
		t.Fatalf("copy error: %v", err)
	}
	clip := tt.Clipboard()
	if !strings.Contains(clip, "not a regular file") || strings.Contains(clip, "could not be read") {
		t.Fatalf("preflight detail not actionable: %q", clip)
	}
}

func TestDeferredLaunchOptionsFailureShowsE1014AndLocalizedMessage(t *testing.T) {
	a, tt := brokenLaunchOptionsFixture(t)
	a.launchOptionsReapply = true
	a.refresh(false)
	assertLaunchOptionsModal(t, a, tt)
}

func TestLocalizedVisibleLabels(t *testing.T) {
	a, tt := errorModalApp(t, "english")
	a.csgo.Set("/some/csgo")
	a.mode.Set(core.ModeInfo{OnlinePresent: true, BotsPresent: true, UserCount: 2})
	tt.Frame()
	if !hasAccessDescription(tt, "Online mode keeps the normal game mode. Bot mode loads the bot addons and uses -insecure.") {
		t.Fatalf("english mode description missing: %v", tt.Texts())
	}
	if hasAccessDescription(tt, "Online file ready") || hasAccessDescription(tt, "Steam users") {
		t.Fatalf("redundant mode info still shown: %v", tt.AccessAll())
	}
	a.setLanguage("schinese")
	tt.Frame()
	if !hasAccessDescription(tt, "在线模式保留正常游戏设置。电脑玩家模式会加载电脑玩家插件并使用 -insecure。") {
		t.Fatalf("schinese mode description missing: %v", tt.Texts())
	}
	if hasAccessDescription(tt, "在线模式文件就绪") || hasAccessDescription(tt, "个 Steam 账号") {
		t.Fatalf("redundant mode info still shown: %v", tt.AccessAll())
	}
	for _, lang := range Languages {
		if got := translate(lang.Code, "dir.chooseTitle"); got == "" || got == "dir.chooseTitle" {
			t.Errorf("%s: dir.chooseTitle = %q", lang.Code, got)
		}
	}
}

func hasAccessDescription(tt *ui.Tester, want string) bool {
	for _, info := range tt.AccessAll() {
		if strings.Contains(info.Description, want) {
			return true
		}
	}
	return false
}

func TestClassifyLegacyLocalSkinMigrationErrors(t *testing.T) {
	cases := []struct {
		prefix   string
		code     string
		category string
	}{
		{"legacy skin inventory migration requires explicit confirmation", "E1077", "config"},
		{"legacy skin inventory not detected", "E1078", "path"},
		{"legacy skin inventory parse: bad", "E1079", "parse"},
		{"legacy skin inventory invalid: bad", "E1080", "config"},
		{"legacy skin inventory read: bad", "E1081", "io"},
		{"legacy skin inventory backup: bad", "E1082", "io"},
		{"legacy skin inventory remove: bad", "E1083", "io"},
		{"legacy skin inventory path: bad", "E1084", "path"},
	}
	for _, tc := range cases {
		got := classifyError(errors.New(tc.prefix))
		if got.Code != tc.code || got.Category != tc.category {
			t.Errorf("%q classification = %+v", tc.prefix, got)
		}
	}
}

func TestErrorModalLocalizesModeRequiresUpstreamAndSkinLinkErrors(t *testing.T) {
	cases := []struct {
		err      error
		code     string
		category string
		wantKey  string
	}{
		{core.ErrBotsModeRequiresUpstreamPatch, "E1086", "config", "mode.requiresUpstreamPatch"},
		{core.ErrLocalSkinLinkCS2Running, "E1087", "io", "skins.linkCs2Running"},
		{core.ErrLocalSkinLinkConflict, "E1088", "io", "skins.linkConflict"},
		{core.ErrLocalSkinLinkFailed, "E1089", "io", "skins.linkFailed"},
		{core.ErrLocalSkinNotInstalled, "E1091", "config", "skins.errorInstallFailed"},
	}
	for _, tc := range cases {
		a, tt := errorModalApp(t, "schinese")
		got := classifyError(tc.err)
		if got.Code != tc.code || got.Category != tc.category {
			t.Fatalf("%v classification = %+v", tc.err, got)
		}
		a.fail(tc.err)
		tt.Frame()
		want := a.T(tc.wantKey)
		if want == "" || want == tc.wantKey {
			t.Fatalf("localized message missing: %q", want)
		}
		if !tt.HasText(want) {
			t.Fatalf("localized error dialog missing %q: %v", want, tt.Texts())
		}
	}
}
