package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSetModeWithoutBackupsPreservesCRLF(t *testing.T) {
	csgo := filepath.Join(t.TempDir(), "game", "csgo")
	if err := os.MkdirAll(csgo, 0o755); err != nil {
		t.Fatal(err)
	}
	original := "SearchPaths\r\n{\r\n\tGame_LowViolence\tcsgo_lv // Perfect World content override\r\n\r\n\tGame\tcsgo\r\n\tGame\tcore\r\n}\r\n"
	path := filepath.Join(csgo, "gameinfo.gi")
	if err := os.WriteFile(path, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := SetMode(csgo, "bots"); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	body := string(got)
	if strings.Contains(strings.ReplaceAll(body, "\r\n", ""), "\n") {
		t.Fatalf("CRLF not preserved: %q", body)
	}
	profile := strings.Index(body, "Game\tcsgo/overrides/botprofile.vpk")
	meta := strings.Index(body, "Game\tcsgo/addons/metamod")
	game := strings.Index(body, "\tGame\tcsgo\r\n")
	if profile < 0 || meta < 0 || game < 0 || !(profile < meta && meta < game) {
		t.Fatalf("bot paths not inserted before Game csgo: %q", body)
	}
	if info := ReadMode(csgo, "bots"); info.Current != "bots" || info.OnlinePresent || info.BotsPresent {
		t.Fatalf("unexpected mode: %+v", info)
	}
	if err := SetMode(csgo, "online"); err != nil {
		t.Fatal(err)
	}
	back, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(back) != original {
		t.Fatalf("online restore mismatch:\n got %q\nwant %q", string(back), original)
	}
	if err := SetMode(csgo, "bogus"); err == nil {
		t.Fatal("unknown mode accepted")
	}
}

func TestSetModeRequiresSearchPathAnchors(t *testing.T) {
	csgo := filepath.Join(t.TempDir(), "game", "csgo")
	if err := os.MkdirAll(csgo, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(csgo, "gameinfo.gi")
	if err := os.WriteFile(path, []byte("Game\tcsgo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := SetMode(csgo, "bots"); err == nil {
		t.Fatal("missing anchor accepted")
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(before) {
		t.Fatalf("file changed on failed switch: %q", after)
	}
	if err := SetMode(csgo, "online"); err != nil {
		t.Fatal(err)
	}
}

func TestSetModeRestoresMissingGameInfoFromBackup(t *testing.T) {
	csgo := filepath.Join(t.TempDir(), "game", "csgo")
	backup := "SearchPaths\n{\n\tGame_LowViolence\tcsgo_lv\n            Game\tcsgo/overrides/botprofile.vpk\n\n            Game\tcsgo/addons/metamod\n\n\tGame\tcsgo\n}\n"
	path := filepath.Join(csgo, "backup", "WithBots", "gameinfo.gi")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(backup), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := SetMode(csgo, "bots"); err != nil {
		t.Fatal(err)
	}
	if info := ReadMode(csgo, "bots"); info.Current != "bots" {
		t.Fatalf("mode not restored: %+v", info)
	}
}
