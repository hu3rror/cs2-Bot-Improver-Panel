package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sampleLocalConfig = `"UserLocalConfigStore"
{
	"Software"
	{
		"Valve"
		{
			"Steam"
			{
				"apps"
				{
					"730"
					{
						"LaunchOptions"		"-novid"
					}
					"440"
					{
						"LaunchOptions"		"-dx9"
					}
				}
			}
		}
	}
}
`

func TestEditLaunchOptions(t *testing.T) {
	out, changed, found := editLaunchOptions(sampleLocalConfig, true)
	if !found || !changed {
		t.Fatalf("found=%v changed=%v", found, changed)
	}
	if !strings.Contains(out, `"LaunchOptions"		"-novid -insecure"`) {
		t.Fatalf("insecure not added: %s", out)
	}
	if !strings.Contains(out, `"LaunchOptions"		"-dx9"`) {
		t.Fatalf("app 440 changed: %s", out)
	}
	out2, changed2, _ := editLaunchOptions(out, false)
	if !changed2 || strings.Contains(out2, "-insecure") {
		t.Fatalf("insecure not removed: changed=%v %s", changed2, out2)
	}
	if out2 != sampleLocalConfig {
		t.Fatalf("after removal: %s", out2)
	}
	out3, changed3, _ := editLaunchOptions(sampleLocalConfig, false)
	if changed3 || out3 != sampleLocalConfig {
		t.Fatalf("no-op edit changed text")
	}
}

func TestEditLaunchOptionsInserts(t *testing.T) {
	input := strings.Replace(sampleLocalConfig, "\t\t\t\t\t\t\"LaunchOptions\"\t\t\"-novid\"\n", "", 1)
	out, changed, found := editLaunchOptions(input, true)
	if !found || !changed {
		t.Fatalf("found=%v changed=%v", found, changed)
	}
	if !strings.Contains(out, `"LaunchOptions"		"-insecure"`) {
		t.Fatalf("line not inserted: %s", out)
	}
}

func TestSyncLaunchOptions(t *testing.T) {
	requireIsolatedSteam(t)
	root := t.TempDir()
	csgo := filepath.Join(root, "steamapps", "common", "Counter-Strike Global Offensive", "game", "csgo")
	writeTestFile(t, filepath.Join(csgo, "gameinfo.gi"), "Game csgo\n")
	writeTestFile(t, filepath.Join(root, "userdata", "111", "config", "localconfig.vdf"), sampleLocalConfig)
	writeTestFile(t, filepath.Join(root, "userdata", "222", "config", "localconfig.vdf"), sampleLocalConfig)
	n, err := SyncLaunchOptions(csgo, true)
	if err != nil || n != 2 {
		t.Fatalf("sync = %d, %v", n, err)
	}
	for _, id := range []string{"111", "222"} {
		body := readTestFile(t, filepath.Join(root, "userdata", id, "config", "localconfig.vdf"))
		if !strings.Contains(body, "-novid -insecure") {
			t.Fatalf("user %s not updated: %s", id, body)
		}
		bak, err := backupPath(filepath.Join(root, "userdata", id, "config", "localconfig.vdf"))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(bak); err != nil {
			t.Fatalf("user %s backup missing", id)
		}
	}
	n, err = SyncLaunchOptions(csgo, false)
	if err != nil || n != 2 {
		t.Fatalf("sync off = %d, %v", n, err)
	}
}

func TestEditLaunchOptionsCreatesAppNode(t *testing.T) {
	input := `"UserLocalConfigStore"
{
	"Software"
	{
		"Valve"
		{
			"Steam"
			{
				"apps"
				{
				}
			}
		}
	}
}
`
	out, changed, found := editLaunchOptions(input, true)
	if !found || !changed {
		t.Fatalf("found=%v changed=%v", found, changed)
	}
	if !strings.Contains(out, `"730"`) || !strings.Contains(out, `"LaunchOptions"		"-insecure"`) {
		t.Fatalf("app node not created: %s", out)
	}
}

func TestEditLaunchOptionsRealSteamCasing(t *testing.T) {
	const input = `"UserLocalConfigStore"
{
	"Software"
	{
		"Valve"
		{
			"Steam"
			{
				"Apps"
				{
					"730"
					{
						"LaunchOptions"		"-insecure -console"
					}
				}
			}
		}
	}
}
`
	out, changed, found := editLaunchOptions(input, false)
	if !found || !changed {
		t.Fatalf("remove: found=%v changed=%v", found, changed)
	}
	if !strings.Contains(out, "\"LaunchOptions\"\t\t\"-console\"") || strings.Contains(out, "-insecure") {
		t.Fatalf("insecure not removed under Apps: %s", out)
	}
	bare := strings.Replace(input, "\t\t\t\t\t\t\"LaunchOptions\"\t\t\"-insecure -console\"\n", "", 1)
	out, changed, found = editLaunchOptions(bare, true)
	if !found || !changed {
		t.Fatalf("insert: found=%v changed=%v", found, changed)
	}
	if !strings.Contains(out, "\"LaunchOptions\"\t\t\"-insecure\"") {
		t.Fatalf("line not inserted under Apps: %s", out)
	}
	out, changed, found = editLaunchOptions(bare, false)
	if found || changed || out != bare {
		t.Fatalf("false edit changed missing LaunchOptions: found=%v changed=%v", found, changed)
	}
}

func TestSyncLaunchOptionsIdempotent(t *testing.T) {
	requireIsolatedSteam(t)
	root := t.TempDir()
	csgo := filepath.Join(root, "steamapps", "common", "Counter-Strike Global Offensive", "game", "csgo")
	if err := os.MkdirAll(csgo, 0o755); err != nil {
		t.Fatal(err)
	}
	cfgPath := filepath.Join(root, "userdata", "111", "config", "localconfig.vdf")
	writeTestFile(t, cfgPath, sampleLocalConfig)
	n, err := SyncLaunchOptions(csgo, true)
	if err != nil || n != 1 {
		t.Fatalf("first sync = %d, %v", n, err)
	}
	first := readTestFile(t, cfgPath)
	n, err = SyncLaunchOptions(csgo, true)
	if err != nil || n != 0 {
		t.Fatalf("second sync = %d, %v", n, err)
	}
	if got := readTestFile(t, cfgPath); got != first {
		t.Fatalf("idempotent edit changed file: %q", got)
	}
}

func TestPreflightLaunchOptionsChecksWritability(t *testing.T) {
	requireIsolatedSteam(t)
	root := t.TempDir()
	csgo := filepath.Join(root, "steamapps", "common", "Counter-Strike Global Offensive", "game", "csgo")
	if err := os.MkdirAll(csgo, 0o755); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "userdata", "111", "config")
	path := filepath.Join(dir, "localconfig.vdf")
	writeTestFile(t, path, sampleLocalConfig)
	if err := PreflightLaunchOptions(csgo); err != nil {
		t.Fatalf("writable preflight: %v", err)
	}
	if err := os.Chmod(path, 0o444); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(path, 0o644) })
	if err := PreflightLaunchOptions(csgo); err == nil {
		t.Fatal("read-only launch options file passed preflight")
	}
}
