package core

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestLaunchCS2PassesInsecureArg(t *testing.T) {
	requireIsolatedSteam(t)
	if runtime.GOOS == "windows" {
		t.Skip("fake steam script requires a POSIX shell")
	}
	for _, tc := range []struct {
		name     string
		insecure bool
		options  string
		args     string
	}{
		{"online", false, "", "-applaunch 730"},
		{"bots", true, "-insecure", "-applaunch 730 -insecure"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			csgo := filepath.Join(root, "steamapps", "common", "Counter-Strike Global Offensive", "game", "csgo")
			if err := os.MkdirAll(csgo, 0o755); err != nil {
				t.Fatal(err)
			}
			cfgPath := filepath.Join(root, "userdata", "111", "config", "localconfig.vdf")
			initial := sampleLocalConfig
			if !tc.insecure {
				initial = strings.Replace(sampleLocalConfig, "-novid", "-novid -insecure", 1)
			}
			writeTestFile(t, cfgPath, initial)
			bin := filepath.Join(root, "bin")
			if err := os.MkdirAll(bin, 0o755); err != nil {
				t.Fatal(err)
			}
			argsPath := filepath.Join(root, "args.txt")
			tool := "steam"
			wantArgs := tc.args
			if runtime.GOOS == "darwin" {
				tool = "open"
				wantArgs = "-a Steam --args " + tc.args
			}
			script := filepath.Join(bin, tool)
			if err := os.WriteFile(script, []byte("#!/bin/sh\nprintf '%s' \"$*\" > \"$OUT\"\n"), 0o755); err != nil {
				t.Fatal(err)
			}
			t.Setenv("OUT", argsPath)
			t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

			res, err := LaunchCS2(csgo, tc.insecure)
			if err != nil {
				t.Fatal(err)
			}
			if res.Insecure != tc.insecure || res.Options != tc.options {
				t.Fatalf("result = %+v", res)
			}
			body := readTestFile(t, cfgPath)
			if tc.insecure {
				if !strings.Contains(body, "-novid -insecure") {
					t.Fatalf("bots launch options = %s", body)
				}
			} else if strings.Contains(body, "-insecure") || !strings.Contains(body, "-novid") {
				t.Fatalf("online launch options = %s", body)
			}
			var got []byte
			for i := 0; i < 100; i++ {
				got, err = os.ReadFile(argsPath)
				if err == nil && len(got) > 0 {
					break
				}
				time.Sleep(10 * time.Millisecond)
			}
			if err != nil {
				t.Fatalf("fake steam did not run: %v", err)
			}
			if strings.TrimSpace(string(got)) != wantArgs {
				t.Fatalf("args = %q, want %q", got, wantArgs)
			}
		})
	}
}

func TestLaunchCS2ReportsUpdatedConfigCount(t *testing.T) {
	requireIsolatedSteam(t)
	if runtime.GOOS == "windows" {
		t.Skip("fake steam script requires a POSIX shell")
	}
	root := t.TempDir()
	csgo := filepath.Join(root, "steamapps", "common", "Counter-Strike Global Offensive", "game", "csgo")
	if err := os.MkdirAll(csgo, 0o755); err != nil {
		t.Fatal(err)
	}
	cfgPath := filepath.Join(root, "userdata", "111", "config", "localconfig.vdf")
	writeTestFile(t, cfgPath, sampleLocalConfig)
	bin := filepath.Join(root, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	argsPath := filepath.Join(root, "args.txt")
	tool := "steam"
	wantArgs := "-applaunch 730 -insecure"
	if runtime.GOOS == "darwin" {
		tool = "open"
		wantArgs = "-a Steam --args -applaunch 730 -insecure"
	}
	script := filepath.Join(bin, tool)
	if err := os.WriteFile(script, []byte("#!/bin/sh\nprintf '%s' \"$*\" > \"$OUT\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("OUT", argsPath)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	waitArgs := func() string {
		t.Helper()
		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) {
			got, err := os.ReadFile(argsPath)
			if err == nil && len(got) > 0 {
				return strings.TrimSpace(string(got))
			}
			time.Sleep(10 * time.Millisecond)
		}
		return ""
	}

	res, err := LaunchCS2(csgo, true)
	if err != nil {
		t.Fatal(err)
	}
	if res.Updated != 1 {
		t.Fatalf("first launch updated = %d, want 1", res.Updated)
	}
	if body := readTestFile(t, cfgPath); !strings.Contains(body, "\"LaunchOptions\"\t\t\"-novid -insecure\"") {
		t.Fatalf("launch options not written: %s", body)
	}
	if got := waitArgs(); got != wantArgs {
		t.Fatalf("first args = %q, want %q", got, wantArgs)
	}
	if err := os.Remove(argsPath); err != nil {
		t.Fatal(err)
	}

	res, err = LaunchCS2(csgo, true)
	if err != nil {
		t.Fatal(err)
	}
	if res.Updated != 0 {
		t.Fatalf("second launch updated = %d, want 0", res.Updated)
	}
	if got := waitArgs(); got != wantArgs {
		t.Fatalf("second args = %q, want %q", got, wantArgs)
	}
}

func TestReconcileLaunchOptionsFollowsDesiredState(t *testing.T) {
	requireIsolatedSteam(t)
	root := t.TempDir()
	csgo := filepath.Join(root, "steamapps", "common", "Counter-Strike Global Offensive", "game", "csgo")
	if err := os.MkdirAll(csgo, 0o755); err != nil {
		t.Fatal(err)
	}
	cfgPath := filepath.Join(root, "userdata", "111", "config", "localconfig.vdf")
	writeTestFile(t, cfgPath, sampleLocalConfig)

	if _, err := ReconcileLaunchOptions(csgo, true); err != nil {
		t.Fatal(err)
	}
	body := readTestFile(t, cfgPath)
	if !strings.Contains(body, "\"LaunchOptions\"\t\t\"-novid -insecure\"") {
		t.Fatalf("bot mode not applied: %s", body)
	}
	n, err := ReconcileLaunchOptions(csgo, true)
	if err != nil || n != 0 {
		t.Fatalf("bot mode second reconcile = %d, %v", n, err)
	}
	botBody := readTestFile(t, cfgPath)
	if botBody != body {
		t.Fatalf("idempotent reconcile changed file: %q", botBody)
	}

	if _, err := ReconcileLaunchOptions(csgo, false); err != nil {
		t.Fatal(err)
	}
	body = readTestFile(t, cfgPath)
	if strings.Contains(body, "-insecure") || !strings.Contains(body, "-novid") {
		t.Fatalf("online mode not applied: %s", body)
	}
	n, err = ReconcileLaunchOptions(csgo, false)
	if err != nil || n != 0 {
		t.Fatalf("online mode second reconcile = %d, %v", n, err)
	}
}

func TestReconcileLaunchOptionsPreservesFormattingAndMultipleAccounts(t *testing.T) {
	requireIsolatedSteam(t)
	root := t.TempDir()
	csgo := filepath.Join(root, "steamapps", "common", "Counter-Strike Global Offensive", "game", "csgo")
	if err := os.MkdirAll(csgo, 0o755); err != nil {
		t.Fatal(err)
	}
	crlf := strings.ReplaceAll(strings.Replace(sampleLocalConfig, `"apps"`, `"Apps"`, 1), "\n", "\r\n")
	accounts := map[string]string{
		"111": strings.Replace(crlf, "-novid", "-novid -insecure -insecure", 1),
		"222": sampleLocalConfig,
	}
	for id, content := range accounts {
		writeTestFile(t, filepath.Join(root, "userdata", id, "config", "localconfig.vdf"), content)
	}

	if _, err := ReconcileLaunchOptions(csgo, true); err != nil {
		t.Fatal(err)
	}
	for id := range accounts {
		body := readTestFile(t, filepath.Join(root, "userdata", id, "config", "localconfig.vdf"))
		if !strings.Contains(body, "-novid -insecure") || strings.Count(body, "-insecure") != 1 {
			t.Fatalf("user %s bot options = %s", id, body)
		}
	}
	body := readTestFile(t, filepath.Join(root, "userdata", "111", "config", "localconfig.vdf"))
	if !strings.Contains(body, "\r\n") || strings.Contains(strings.ReplaceAll(body, "\r\n", ""), "\n") {
		t.Fatalf("CRLF not preserved: %q", body)
	}
	if _, err := ReconcileLaunchOptions(csgo, false); err != nil {
		t.Fatal(err)
	}
	body = readTestFile(t, filepath.Join(root, "userdata", "111", "config", "localconfig.vdf"))
	if strings.Contains(body, "-insecure") || body != crlf {
		t.Fatalf("online restore mismatch: %q", body)
	}
}

func TestReconcileLaunchOptionsCreatesEntryAndReportsErrors(t *testing.T) {
	requireIsolatedSteam(t)
	root := t.TempDir()
	csgo := filepath.Join(root, "steamapps", "common", "Counter-Strike Global Offensive", "game", "csgo")
	if err := os.MkdirAll(csgo, 0o755); err != nil {
		t.Fatal(err)
	}
	cfgPath := filepath.Join(root, "userdata", "111", "config", "localconfig.vdf")
	withoutEntry := strings.Replace(sampleLocalConfig, "\t\t\t\t\t\t\"LaunchOptions\"\t\t\"-novid\"\n", "", 1)
	writeTestFile(t, cfgPath, withoutEntry)

	if _, err := ReconcileLaunchOptions(csgo, false); err != nil {
		t.Fatal(err)
	}
	if got := readTestFile(t, cfgPath); got != withoutEntry {
		t.Fatalf("online mode created launch options entry: %s", got)
	}
	if _, err := ReconcileLaunchOptions(csgo, true); err != nil {
		t.Fatal(err)
	}
	if body := readTestFile(t, cfgPath); !strings.Contains(body, "\"LaunchOptions\"\t\t\"-insecure\"") {
		t.Fatalf("bot mode did not create launch options entry: %s", body)
	}

	badRoot := t.TempDir()
	badCSGO := filepath.Join(badRoot, "steamapps", "common", "Counter-Strike Global Offensive", "game", "csgo")
	if err := os.MkdirAll(badCSGO, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(badRoot, "userdata", "111", "config", "localconfig.vdf"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := ReconcileLaunchOptions(badCSGO, true); err == nil {
		t.Fatal("expected error for unreadable localconfig")
	}
}
