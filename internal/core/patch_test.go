package core

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testBotsGameInfo = `search
{
	Game_LowViolence	csgo/overrides/botprofile.vpk
	Game			csgo/overrides/botprofile.vpk
	Game			csgo/addons/metamod
	Game			csgo
	Game			csgo_imported
	Game			csgo_core
	Game			core
}
`

func writeTestModules(t *testing.T, csgo string) {
	t.Helper()
	writeModule(t, csgo, "server.dll", []byte{0x48, 0x89, 0x54, 0x24, 0x08, 0x48, 0x89, 0x4C, 0x24, 0x10, 0x55, 0x53})
	writeModule(t, csgo, "engine2.dll", []byte{0xAA, 0xBB, 0xCC, 0xDD, 0xEE})
}

func testInstallPayload() map[string][]byte {
	p := testUpstreamPayload()
	p["gameinfo.gi"] = []byte(testBotsGameInfo)
	p["backup/Online/gameinfo.gi"] = []byte(testBotsGameInfo)
	p["backup/WithBots/gameinfo.gi"] = []byte(testBotsGameInfo)
	p["overrides/Low/botprofile.vpk"] = []byte("low")
	p["overrides/Medium/botprofile.vpk"] = []byte("medium")
	p["overrides/High/botprofile.vpk"] = []byte("high")
	p["overrides/botprofile.vpk"] = []byte("medium")
	p["addons/counterstrikesharp/configs/core.json"] = []byte(`{"FollowCS2ServerGuidelines":true}`)
	return p
}

func buildTestEntry(t *testing.T, tag, archivePath, buildID string) CatalogEntry {
	t.Helper()
	inspection, err := InspectArchive(archivePath)
	if err != nil {
		t.Fatalf("InspectArchive: %v", err)
	}
	info, err := os.Stat(archivePath)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(archivePath)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(data)
	return CatalogEntry{
		Tag:          tag,
		ArchiveRoot:  inspection.ArchiveRoot,
		Asset:        CatalogAsset{Name: filepath.Base(archivePath), URL: "https://example.com/" + tag + ".zip", Size: info.Size(), SHA256: hex.EncodeToString(sum[:])},
		Files:        inspection.Files,
		Markers:      inspection.Markers,
		Probes:       inspection.Probes,
		Verification: Verification{BuildID: buildID, PatchVersion: "1.42.0.2", SourceRevision: "11349698", ProbeSetSHA256: ProbeSetHash(inspection.Probes)},
	}
}

func installTestArchive(t *testing.T, csgo, tag string, payload map[string][]byte) (CatalogEntry, string) {
	t.Helper()
	archivePath := writeTestZip(t, entriesForPayload("", payload))
	entry := buildTestEntry(t, tag, archivePath, "27459479")
	if err := ValidateCatalog(Catalog{Version: CatalogVersion, Entries: []CatalogEntry{entry}}); err != nil {
		t.Fatalf("fixture catalog entry invalid: %v", err)
	}
	return entry, archivePath
}

func assertNoInstallTempDirs(t *testing.T, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "cs2-bot-improver-") {
			t.Fatalf("temporary install artifact left behind: %s", e.Name())
		}
	}
}

func TestInstallPatchArchiveFreshInstall(t *testing.T) {
	csgo := writeTestCS2Tree(t)
	writeTestModules(t, csgo)
	tmpRoot := t.TempDir()
	t.Setenv("TMPDIR", tmpRoot)
	t.Setenv("TMP", tmpRoot)
	t.Setenv("TEMP", tmpRoot)
	if err := os.MkdirAll(filepath.Join(csgo, "cfg"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(csgo, "cfg", "autoexec.cfg"), []byte("user content"), 0o644); err != nil {
		t.Fatal(err)
	}
	payload := testInstallPayload()
	payload["gameinfo.gi"] = []byte("fresh default gameinfo\n")
	entry, archivePath := installTestArchive(t, csgo, "v1.4.10", payload)
	var lastDone, lastTotal int64
	progressCalls := 0
	_, err := InstallPatchArchive(csgo, entry, nil, archivePath, func(done, total int64) {
		progressCalls++
		lastDone, lastTotal = done, total
	})
	if err != nil {
		t.Fatalf("InstallPatchArchive: %v", err)
	}
	if progressCalls == 0 || lastDone != lastTotal || lastTotal <= 0 {
		t.Fatalf("progress calls=%d last=%d/%d", progressCalls, lastDone, lastTotal)
	}
	for rel, want := range payload {
		got, err := os.ReadFile(filepath.Join(csgo, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatalf("read installed %s: %v", rel, err)
		}
		if string(got) != string(want) {
			t.Fatalf("installed %s = %q, want %q", rel, got, want)
		}
	}
	if got, err := os.ReadFile(filepath.Join(csgo, "cfg", "autoexec.cfg")); err != nil || string(got) != "user content" {
		t.Fatalf("autoexec = %q, %v", got, err)
	}
	c := Catalog{Version: CatalogVersion, Entries: []CatalogEntry{entry}}
	installed := DetectInstalledPatch(csgo, c)
	if installed.State != InstalledStateInstalled || installed.Tag != "v1.4.10" {
		t.Fatalf("installed after fresh install = %+v", installed)
	}
	if got := ReadPresets(csgo); got.Aim != "mixed" {
		t.Fatalf("fresh install changed aim defaults: %+v", got)
	}
	assertNoInstallTempDirs(t, tmpRoot)
}

func TestInstallPatchArchiveUpdatePreservesPanelSettings(t *testing.T) {
	csgo := writeTestCS2Tree(t)
	writeTestModules(t, csgo)
	tmpRoot := t.TempDir()
	t.Setenv("TMPDIR", tmpRoot)
	t.Setenv("TMP", tmpRoot)
	t.Setenv("TEMP", tmpRoot)

	oldPayload := testInstallPayload()
	oldEntry, oldArchive := installTestArchive(t, csgo, "v1.4.9", oldPayload)
	if _, err := InstallPatchArchive(csgo, oldEntry, nil, oldArchive, nil); err != nil {
		t.Fatalf("install old: %v", err)
	}
	if err := os.WriteFile(filepath.Join(csgo, "cfg", "autoexec.cfg"), []byte("my autoexec"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, err := range []error{
		SetAim(csgo, "head"),
		SetNades(csgo, "max"),
		SetBotItem(csgo, "profiles", false),
		SetBotItem(csgo, "weapons", false),
		SetBotItem(csgo, "skins", false),
		SetRule(csgo, "overtime", false),
		SetRule(csgo, "friendly_fire", true),
		SetRule(csgo, "boosting", true),
		SetC4Timer(csgo, 35),
		SetMolotovMultiplier(csgo, 1.25),
		SetDropKnives(csgo, "f", []string{"500"}, false),
		SetDifficulty(csgo, "High"),
		SetMode(csgo, "online"),
	} {
		if err != nil {
			t.Fatalf("setup settings: %v", err)
		}
	}
	wantPresets := ReadPresets(csgo)
	wantItems := ReadBotItems(csgo)
	wantRules := ReadRules(csgo)
	wantKnives := ReadDropKnives(csgo)
	wantDifficulty := ReadDifficulty(csgo)
	wantMode := ReadMode(csgo, "")
	if wantPresets.Aim != "head" || wantPresets.Nades != "max" {
		t.Fatalf("setup presets = %+v", wantPresets)
	}
	if wantItems.Weapons || wantItems.Skins || wantItems.Profiles {
		t.Fatalf("setup items = %+v", wantItems)
	}
	if wantRules.Overtime || !wantRules.FriendlyFire || !wantRules.Boosting || wantRules.C4Timer != 35 || wantRules.MolotovMultiplier != 1.25 {
		t.Fatalf("setup rules = %+v", wantRules)
	}
	if wantKnives.BindKey != "f" || wantKnives.Enabled || len(wantKnives.Selected) != 1 || wantKnives.Selected[0] != "500" {
		t.Fatalf("setup knives = %+v", wantKnives)
	}
	if wantDifficulty.Current != "High" || wantMode.Current != "online" {
		t.Fatalf("setup difficulty=%+v mode=%+v", wantDifficulty, wantMode)
	}

	newPayload := testInstallPayload()
	newPayload["gameinfo.gi"] = []byte(testBotsGameInfo)
	newPayload["overrides/High/botprofile.vpk"] = []byte("new-high")
	newPayload["overrides/botprofile.vpk"] = []byte("new-medium")
	newPayload["addons/counterstrikesharp/configs/core.json"] = []byte(`{"FollowCS2ServerGuidelines":true}`)
	newPayload["addons/BotController/bin/win64/BotController.dll"] = []byte("controller-v2")
	newPayload["addons/BotHider/bin/win64/BotHider.dll"] = []byte("hider-v2")
	newPayload["addons/metamod/bin/win64/metamod.2.cs2.dll"] = []byte("metamod-v2")
	newPayload["cfg/my_bot_normal_config.cfg"] = []byte("bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer weapons 1\n")
	newPayload["cfg/my_bot_ffa_config.cfg"] = []byte("bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer weapons 1\n")
	newPayload["cfg/my_bot_rush_config.cfg"] = []byte("bot_randomizer github.com/ed0ard/CS2-Bot-Randomizer weapons 1\n")
	newPayload["cfg/added-in-v2.cfg"] = []byte("new")
	newEntry, newArchive := installTestArchive(t, csgo, "v1.4.10", newPayload)
	if _, err := InstallPatchArchive(csgo, newEntry, nil, newArchive, nil); err != nil {
		t.Fatalf("update: %v", err)
	}

	if got := ReadPresets(csgo); got.Aim != wantPresets.Aim || got.Nades != wantPresets.Nades {
		t.Fatalf("presets = %+v, want %+v", got, wantPresets)
	}
	gotItems := ReadBotItems(csgo)
	if gotItems.Weapons != wantItems.Weapons || gotItems.Profiles != wantItems.Profiles || gotItems.Skins != wantItems.Skins {
		t.Fatalf("items = %+v, want %+v", gotItems, wantItems)
	}
	gotRules := ReadRules(csgo)
	if gotRules.Overtime != wantRules.Overtime || gotRules.FriendlyFire != wantRules.FriendlyFire ||
		gotRules.Boosting != wantRules.Boosting || gotRules.Bhop != wantRules.Bhop ||
		gotRules.C4Timer != wantRules.C4Timer || gotRules.MolotovMultiplier != wantRules.MolotovMultiplier {
		t.Fatalf("rules = %+v, want %+v", gotRules, wantRules)
	}
	gotKnives := ReadDropKnives(csgo)
	if gotKnives.BindKey != wantKnives.BindKey || gotKnives.Enabled != wantKnives.Enabled ||
		strings.Join(gotKnives.Selected, ",") != strings.Join(wantKnives.Selected, ",") {
		t.Fatalf("knives = %+v, want %+v", gotKnives, wantKnives)
	}
	if got := ReadDifficulty(csgo); got.Current != "High" {
		t.Fatalf("difficulty = %+v, want High", got)
	}
	if got, err := os.ReadFile(filepath.Join(csgo, "overrides", "botprofile.vpk")); err != nil || string(got) != "new-high" {
		t.Fatalf("active botprofile = %q, %v", got, err)
	}
	if got := ReadMode(csgo, ""); got.Current != "online" {
		t.Fatalf("mode = %+v, want online", got)
	}
	if got, err := os.ReadFile(filepath.Join(csgo, "cfg", "autoexec.cfg")); err != nil || string(got) != "my autoexec" {
		t.Fatalf("autoexec = %q, %v", got, err)
	}
	if got, err := os.ReadFile(filepath.Join(csgo, "cfg", "added-in-v2.cfg")); err != nil || string(got) != "new" {
		t.Fatalf("added file = %q, %v", got, err)
	}
	c := Catalog{Version: CatalogVersion, Entries: []CatalogEntry{newEntry}}
	if got := DetectInstalledPatch(csgo, c); got.State != InstalledStateInstalled || got.Tag != "v1.4.10" {
		t.Fatalf("installed tag = %+v", got)
	}
	assertNoInstallTempDirs(t, tmpRoot)
}

func TestInstallPatchArchivePreservesCustomDifficulty(t *testing.T) {
	csgo := writeTestCS2Tree(t)
	writeTestModules(t, csgo)
	oldPayload := testInstallPayload()
	oldPayload["overrides/botprofile.vpk"] = []byte("custom-profile")
	oldEntry, oldArchive := installTestArchive(t, csgo, "v1.4.9", oldPayload)
	if _, err := InstallPatchArchive(csgo, oldEntry, nil, oldArchive, nil); err != nil {
		t.Fatal(err)
	}
	newPayload := testInstallPayload()
	newPayload["overrides/botprofile.vpk"] = []byte("new-medium")
	newEntry, newArchive := installTestArchive(t, csgo, "v1.4.10", newPayload)
	if _, err := InstallPatchArchive(csgo, newEntry, nil, newArchive, nil); err != nil {
		t.Fatalf("update: %v", err)
	}
	if got, err := os.ReadFile(filepath.Join(csgo, "overrides", "botprofile.vpk")); err != nil || string(got) != "custom-profile" {
		t.Fatalf("custom botprofile = %q, %v", got, err)
	}
	if got := ReadDifficulty(csgo); !got.ActivePresent || got.Current != "" {
		t.Fatalf("difficulty = %+v", got)
	}
}

func TestInstallPatchArchiveRollsBackOnSettingsFailure(t *testing.T) {
	csgo := writeTestCS2Tree(t)
	writeTestModules(t, csgo)
	tmpRoot := t.TempDir()
	t.Setenv("TMPDIR", tmpRoot)
	t.Setenv("TMP", tmpRoot)
	t.Setenv("TEMP", tmpRoot)

	oldPayload := testInstallPayload()
	oldEntry, oldArchive := installTestArchive(t, csgo, "v1.4.9", oldPayload)
	if _, err := InstallPatchArchive(csgo, oldEntry, nil, oldArchive, nil); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(csgo, "cfg", "autoexec.cfg"), []byte("user file"), 0o644); err != nil {
		t.Fatal(err)
	}
	oldGameinfo := testBotsGameInfo
	if got, err := os.ReadFile(filepath.Join(csgo, "gameinfo.gi")); err != nil || string(got) != oldGameinfo {
		t.Fatalf("old gameinfo = %q, %v", got, err)
	}
	oldMarker, err := os.ReadFile(filepath.Join(csgo, "addons", "BotController", "bin", "win64", "BotController.dll"))
	if err != nil {
		t.Fatal(err)
	}
	oldNormal, err := os.ReadFile(filepath.Join(csgo, "cfg", "my_bot_normal_config.cfg"))
	if err != nil {
		t.Fatal(err)
	}

	newPayload := testInstallPayload()
	newPayload["gameinfo.gi"] = []byte("search\n{\n\tGame\tcsgo\n}\n")
	newPayload["addons/BotController/bin/win64/BotController.dll"] = []byte("controller-v2")
	newPayload["cfg/my_bot_normal_config.cfg"] = []byte("changed\n")
	newPayload["cfg/new-file.cfg"] = []byte("new")
	newEntry, newArchive := installTestArchive(t, csgo, "v1.4.10", newPayload)
	_, err = InstallPatchArchive(csgo, newEntry, nil, newArchive, nil)
	if err == nil {
		t.Fatal("InstallPatchArchive succeeded despite setting failure")
	}
	if got, readErr := os.ReadFile(filepath.Join(csgo, "gameinfo.gi")); readErr != nil || string(got) != oldGameinfo {
		t.Fatalf("gameinfo after rollback = %q, %v", got, readErr)
	}
	if got, readErr := os.ReadFile(filepath.Join(csgo, "addons", "BotController", "bin", "win64", "BotController.dll")); readErr != nil || string(got) != string(oldMarker) {
		t.Fatalf("marker after rollback = %q, %v", got, readErr)
	}
	if got, readErr := os.ReadFile(filepath.Join(csgo, "cfg", "my_bot_normal_config.cfg")); readErr != nil || string(got) != string(oldNormal) {
		t.Fatalf("cfg after rollback = %q, %v", got, readErr)
	}
	if _, statErr := os.Stat(filepath.Join(csgo, "cfg", "new-file.cfg")); !os.IsNotExist(statErr) {
		t.Fatalf("new file left after rollback: %v", statErr)
	}
	if got, readErr := os.ReadFile(filepath.Join(csgo, "cfg", "autoexec.cfg")); readErr != nil || string(got) != "user file" {
		t.Fatalf("autoexec after rollback = %q, %v", got, readErr)
	}
	assertNoInstallTempDirs(t, tmpRoot)
}

func TestInstallPatchArchivePreflightAndArchiveErrorsDoNotWrite(t *testing.T) {
	newCS2 := func(t *testing.T) string {
		csgo := writeTestCS2Tree(t)
		writeTestModules(t, csgo)
		return csgo
	}

	t.Run("build mismatch", func(t *testing.T) {
		csgo := newCS2(t)
		payload := testInstallPayload()
		archivePath := writeTestZip(t, entriesForPayload("", payload))
		entry := buildTestEntry(t, "v1.4.10", archivePath, "999")
		_, err := InstallPatchArchive(csgo, entry, nil, archivePath, nil)
		if err == nil || !strings.Contains(err.Error(), "not verified for this CS2 build") {
			t.Fatalf("error = %v", err)
		}
		if _, err := os.Stat(filepath.Join(csgo, "gameinfo.gi")); !os.IsNotExist(err) {
			t.Fatalf("gameinfo written on preflight failure: %v", err)
		}
	})

	t.Run("probe mismatch", func(t *testing.T) {
		csgo := newCS2(t)
		payload := testInstallPayload()
		archivePath := writeTestZip(t, entriesForPayload("", payload))
		entry := buildTestEntry(t, "v1.4.10", archivePath, "27459479")
		entry.Probes[0].Pattern = "DE AD BE EF"
		entry.Verification.ProbeSetSHA256 = ProbeSetHash(entry.Probes)
		_, err := InstallPatchArchive(csgo, entry, nil, archivePath, nil)
		if err == nil || !strings.Contains(err.Error(), "not verified for this CS2 build") {
			t.Fatalf("error = %v", err)
		}
		if _, err := os.Stat(filepath.Join(csgo, "gameinfo.gi")); !os.IsNotExist(err) {
			t.Fatalf("gameinfo written on probe failure: %v", err)
		}
	})

	t.Run("archive hash mismatch", func(t *testing.T) {
		csgo := newCS2(t)
		payload := testInstallPayload()
		entry, archivePath := installTestArchive(t, csgo, "v1.4.10", payload)
		entry.Asset.SHA256 = testSHA("00")
		_, err := InstallPatchArchive(csgo, entry, nil, archivePath, nil)
		if err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
			t.Fatalf("error = %v", err)
		}
		if _, err := os.Stat(filepath.Join(csgo, "gameinfo.gi")); !os.IsNotExist(err) {
			t.Fatalf("gameinfo written on hash failure: %v", err)
		}
	})

	t.Run("uncataloged archive file", func(t *testing.T) {
		csgo := newCS2(t)
		payload := testInstallPayload()
		payload["cfg/unexpected.cfg"] = []byte("extra")
		archivePath := writeTestZip(t, entriesForPayload("", payload))
		entry := buildTestEntry(t, "v1.4.10", archivePath, "27459479")
		filtered := entry.Files[:0]
		for _, f := range entry.Files {
			if f.Path != "cfg/unexpected.cfg" {
				filtered = append(filtered, f)
			}
		}
		entry.Files = filtered
		_, err := InstallPatchArchive(csgo, entry, nil, archivePath, nil)
		if err == nil || !strings.Contains(err.Error(), "uncataloged") {
			t.Fatalf("error = %v", err)
		}
		if _, err := os.Stat(filepath.Join(csgo, "gameinfo.gi")); !os.IsNotExist(err) {
			t.Fatalf("gameinfo written on uncataloged failure: %v", err)
		}
	})

	t.Run("missing cataloged archive file", func(t *testing.T) {
		csgo := newCS2(t)
		payload := testInstallPayload()
		archivePath := writeTestZip(t, entriesForPayload("", payload))
		entry := buildTestEntry(t, "v1.4.10", archivePath, "27459479")
		entry.Files = append(entry.Files, CatalogFile{Path: "cfg/phantom.cfg", Size: 1, SHA256: testSHA("ab")})
		_, err := InstallPatchArchive(csgo, entry, nil, archivePath, nil)
		if err == nil || !strings.Contains(err.Error(), "missing cataloged files") {
			t.Fatalf("error = %v", err)
		}
		if _, err := os.Stat(filepath.Join(csgo, "gameinfo.gi")); !os.IsNotExist(err) {
			t.Fatalf("gameinfo written on missing file failure: %v", err)
		}
	})

	t.Run("target symlink", func(t *testing.T) {
		csgo := newCS2(t)
		if err := os.MkdirAll(filepath.Join(csgo, "cfg"), 0o755); err != nil {
			t.Fatal(err)
		}
		outside := filepath.Join(t.TempDir(), "outside.cfg")
		if err := os.WriteFile(outside, []byte("outside"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outside, filepath.Join(csgo, "cfg", "bot_buy.cfg")); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
		payload := testInstallPayload()
		entry, archivePath := installTestArchive(t, csgo, "v1.4.10", payload)
		_, err := InstallPatchArchive(csgo, entry, nil, archivePath, nil)
		if err == nil || !strings.Contains(err.Error(), "symlink") {
			t.Fatalf("error = %v", err)
		}
		if got, readErr := os.ReadFile(outside); readErr != nil || string(got) != "outside" {
			t.Fatalf("outside file = %q, %v", got, readErr)
		}
	})
}

func TestDownloadPatchArchiveValidatesHTTPResponse(t *testing.T) {
	csgo := writeTestCS2Tree(t)
	writeTestModules(t, csgo)
	tmpRoot := t.TempDir()
	t.Setenv("TMPDIR", tmpRoot)
	t.Setenv("TMP", tmpRoot)
	t.Setenv("TEMP", tmpRoot)

	payload := testInstallPayload()
	archivePath := writeTestZip(t, entriesForPayload("", payload))
	archiveData, err := os.ReadFile(archivePath)
	if err != nil {
		t.Fatal(err)
	}
	entry := buildTestEntry(t, "v1.4.10", archivePath, "27459479")
	status := http.StatusOK
	serve := archiveData
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write(serve)
	}))
	defer srv.Close()
	entry.Asset.URL = srv.URL + "/patch.zip"

	var lastDone, lastTotal int64
	downloaded, err := DownloadPatchArchive(context.Background(), entry, func(done, total int64) {
		lastDone, lastTotal = done, total
	})
	if err != nil {
		t.Fatalf("DownloadPatchArchive: %v", err)
	}
	if lastDone != entry.Asset.Size || lastTotal != entry.Asset.Size {
		t.Fatalf("progress = %d/%d, want %d", lastDone, lastTotal, entry.Asset.Size)
	}
	got, err := os.ReadFile(downloaded)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(archiveData) {
		t.Fatal("downloaded archive differs")
	}
	os.Remove(downloaded)

	status = http.StatusInternalServerError
	if _, err := DownloadPatchArchive(context.Background(), entry, nil); err == nil {
		t.Fatal("DownloadPatchArchive accepted HTTP 500")
	}
	status = http.StatusOK
	entry.Asset.Size = int64(len(archiveData)) - 1
	if _, err := DownloadPatchArchive(context.Background(), entry, nil); err == nil {
		t.Fatal("DownloadPatchArchive accepted size mismatch")
	}
	entry.Asset.Size = int64(len(archiveData))
	entry.Asset.SHA256 = testSHA("00")
	if _, err := DownloadPatchArchive(context.Background(), entry, nil); err == nil {
		t.Fatal("DownloadPatchArchive accepted checksum mismatch")
	}
	assertNoInstallTempDirs(t, tmpRoot)
}

func TestInstallUpstreamPatchDownloadsAndInstalls(t *testing.T) {
	csgo := writeTestCS2Tree(t)
	writeTestModules(t, csgo)
	tmpRoot := t.TempDir()
	t.Setenv("TMPDIR", tmpRoot)
	t.Setenv("TMP", tmpRoot)
	t.Setenv("TEMP", tmpRoot)

	payload := testInstallPayload()
	archivePath := writeTestZip(t, entriesForPayload("", payload))
	archiveData, err := os.ReadFile(archivePath)
	if err != nil {
		t.Fatal(err)
	}
	entry := buildTestEntry(t, "v1.4.10", archivePath, "27459479")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(archiveData)
	}))
	defer srv.Close()
	entry.Asset.URL = srv.URL + "/patch.zip"

	var lastDone, lastTotal int64
	_, err = InstallUpstreamPatch(context.Background(), csgo, entry, nil, func(done, total int64) {
		lastDone, lastTotal = done, total
	})
	if err != nil {
		t.Fatalf("InstallUpstreamPatch: %v", err)
	}
	if lastDone != lastTotal || lastTotal != entry.Asset.Size+2*sumCatalogSizes(entry.Files) {
		t.Fatalf("progress = %d/%d, archive=%d files=%d", lastDone, lastTotal, entry.Asset.Size, sumCatalogSizes(entry.Files))
	}
	if got := DetectInstalledPatch(csgo, Catalog{Version: CatalogVersion, Entries: []CatalogEntry{entry}}); got.Tag != "v1.4.10" {
		t.Fatalf("installed = %+v", got)
	}
	assertNoInstallTempDirs(t, tmpRoot)

	csgo2 := writeTestCS2Tree(t)
	writeTestModules(t, csgo2)
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "down", http.StatusBadGateway)
	}))
	defer bad.Close()
	entry.Asset.URL = bad.URL + "/patch.zip"
	if _, err := InstallUpstreamPatch(context.Background(), csgo2, entry, nil, nil); err == nil {
		t.Fatal("InstallUpstreamPatch accepted download failure")
	}
	if _, err := os.Stat(filepath.Join(csgo2, "gameinfo.gi")); !os.IsNotExist(err) {
		t.Fatalf("gameinfo written after download failure: %v", err)
	}
	assertNoInstallTempDirs(t, tmpRoot)
}

func TestInstallPatchArchiveRechecksCS2RunningBeforeWrites(t *testing.T) {
	csgo := writeTestCS2Tree(t)
	writeTestModules(t, csgo)
	tmpRoot := t.TempDir()
	t.Setenv("TMPDIR", tmpRoot)
	t.Setenv("TMP", tmpRoot)
	t.Setenv("TEMP", tmpRoot)
	payload := testInstallPayload()
	entry, archivePath := installTestArchive(t, csgo, "v1.4.10", payload)

	old := upstreamCS2Running
	t.Cleanup(func() { upstreamCS2Running = old })
	calls := 0
	upstreamCS2Running = func() bool {
		calls++
		return calls > 1
	}

	_, err := InstallPatchArchive(csgo, entry, nil, archivePath, nil)
	if !errors.Is(err, ErrCS2Running) {
		t.Fatalf("error = %v, want ErrCS2Running", err)
	}
	if calls < 2 {
		t.Fatalf("CS2Running calls = %d, want recheck", calls)
	}
	if _, err := os.Stat(filepath.Join(csgo, "gameinfo.gi")); !os.IsNotExist(err) {
		t.Fatalf("gameinfo written after CS2 started: %v", err)
	}
	assertNoInstallTempDirs(t, tmpRoot)
}

func TestInstallPatchArchiveRollsBackWhenCS2StartsBeforeSettings(t *testing.T) {
	csgo := writeTestCS2Tree(t)
	writeTestModules(t, csgo)
	tmpRoot := t.TempDir()
	t.Setenv("TMPDIR", tmpRoot)
	t.Setenv("TMP", tmpRoot)
	t.Setenv("TEMP", tmpRoot)

	oldPayload := testInstallPayload()
	oldEntry, oldArchive := installTestArchive(t, csgo, "v1.4.9", oldPayload)
	if _, err := InstallPatchArchive(csgo, oldEntry, nil, oldArchive, nil); err != nil {
		t.Fatalf("install old: %v", err)
	}
	oldGameinfo, err := os.ReadFile(filepath.Join(csgo, "gameinfo.gi"))
	if err != nil {
		t.Fatal(err)
	}

	newPayload := testInstallPayload()
	newPayload["gameinfo.gi"] = []byte("search\n{\n\tGame\tcsgo\n}\n")
	newPayload["cfg/added-before-stop.cfg"] = []byte("new")
	newEntry, newArchive := installTestArchive(t, csgo, "v1.4.10", newPayload)

	old := upstreamCS2Running
	t.Cleanup(func() { upstreamCS2Running = old })
	calls := 0
	upstreamCS2Running = func() bool {
		calls++
		return calls >= 4
	}

	_, err = InstallPatchArchive(csgo, newEntry, nil, newArchive, nil)
	if !errors.Is(err, ErrCS2Running) {
		t.Fatalf("error = %v, want ErrCS2Running", err)
	}
	got, readErr := os.ReadFile(filepath.Join(csgo, "gameinfo.gi"))
	if readErr != nil || string(got) != string(oldGameinfo) {
		t.Fatalf("gameinfo after rollback = %q, %v", got, readErr)
	}
	if _, statErr := os.Stat(filepath.Join(csgo, "cfg", "added-before-stop.cfg")); !os.IsNotExist(statErr) {
		t.Fatalf("new file left after rollback: %v", statErr)
	}
	assertNoInstallTempDirs(t, tmpRoot)
}

func TestInstallPatchArchiveRejectsCaseVariantCatalogPath(t *testing.T) {
	csgo := writeTestCS2Tree(t)
	writeTestModules(t, csgo)
	tmpRoot := t.TempDir()
	t.Setenv("TMPDIR", tmpRoot)
	t.Setenv("TMP", tmpRoot)
	t.Setenv("TEMP", tmpRoot)

	payload := testInstallPayload()
	cleanArchive := writeTestZip(t, entriesForPayload("", payload))
	entry := buildTestEntry(t, "v1.4.10", cleanArchive, "27459479")
	variant := make(map[string][]byte, len(payload))
	for p, data := range payload {
		if p == "cfg/bot_buy.cfg" {
			p = "cfg/BOT_BUY.CFG"
		}
		variant[p] = data
	}
	badArchive := writeTestZip(t, entriesForPayload("", variant))
	data, err := os.ReadFile(badArchive)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(data)
	entry.Asset.Size = int64(len(data))
	entry.Asset.SHA256 = hex.EncodeToString(sum[:])

	_, err = InstallPatchArchive(csgo, entry, nil, badArchive, nil)
	if err == nil || !strings.Contains(err.Error(), "does not match") {
		t.Fatalf("error = %v, want path mismatch", err)
	}
	if _, err := os.Stat(filepath.Join(csgo, "gameinfo.gi")); !os.IsNotExist(err) {
		t.Fatalf("gameinfo written after path mismatch: %v", err)
	}
	assertNoInstallTempDirs(t, tmpRoot)
}

func TestInstallPatchArchiveRejectsUnsafeDirectoryEntry(t *testing.T) {
	csgo := writeTestCS2Tree(t)
	writeTestModules(t, csgo)
	tmpRoot := t.TempDir()
	t.Setenv("TMPDIR", tmpRoot)
	t.Setenv("TMP", tmpRoot)
	t.Setenv("TEMP", tmpRoot)

	payload := testInstallPayload()
	cleanArchive := writeTestZip(t, entriesForPayload("", payload))
	entry := buildTestEntry(t, "v1.4.10", cleanArchive, "27459479")
	badEntries := append(entriesForPayload("", payload), testZipEntry{name: "../evil/"})
	badArchive := writeTestZip(t, badEntries)
	data, err := os.ReadFile(badArchive)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(data)
	entry.Asset.Size = int64(len(data))
	entry.Asset.SHA256 = hex.EncodeToString(sum[:])

	_, err = InstallPatchArchive(csgo, entry, nil, badArchive, nil)
	if err == nil {
		t.Fatal("InstallPatchArchive accepted unsafe directory entry")
	}
	if _, err := os.Stat(filepath.Join(csgo, "gameinfo.gi")); !os.IsNotExist(err) {
		t.Fatalf("gameinfo written after unsafe directory entry: %v", err)
	}
	assertNoInstallTempDirs(t, tmpRoot)
}

func TestInstallPatchArchiveRejectsMalformedPriorCoreJSON(t *testing.T) {
	csgo := writeTestCS2Tree(t)
	writeTestModules(t, csgo)
	tmpRoot := t.TempDir()
	t.Setenv("TMPDIR", tmpRoot)
	t.Setenv("TMP", tmpRoot)
	t.Setenv("TEMP", tmpRoot)

	oldPayload := testInstallPayload()
	oldEntry, oldArchive := installTestArchive(t, csgo, "v1.4.9", oldPayload)
	if _, err := InstallPatchArchive(csgo, oldEntry, nil, oldArchive, nil); err != nil {
		t.Fatalf("install old: %v", err)
	}
	markerPath := filepath.Join(csgo, "addons", "BotController", "bin", "win64", "BotController.dll")
	oldMarker, err := os.ReadFile(markerPath)
	if err != nil {
		t.Fatal(err)
	}
	corePath := filepath.Join(csgo, "addons", "counterstrikesharp", "configs", "core.json")
	if err := os.WriteFile(corePath, []byte("{broken"), 0o644); err != nil {
		t.Fatal(err)
	}

	newEntry, newArchive := installTestArchive(t, csgo, "v1.4.10", testInstallPayload())
	_, err = InstallPatchArchive(csgo, newEntry, nil, newArchive, nil)
	if err == nil {
		t.Fatal("InstallPatchArchive accepted malformed prior core.json")
	}
	gotCore, readErr := os.ReadFile(corePath)
	if readErr != nil || string(gotCore) != "{broken" {
		t.Fatalf("core.json changed after failure = %q, %v", gotCore, readErr)
	}
	gotMarker, readErr := os.ReadFile(markerPath)
	if readErr != nil || string(gotMarker) != string(oldMarker) {
		t.Fatalf("marker changed after failure = %q, %v", gotMarker, readErr)
	}
	assertNoInstallTempDirs(t, tmpRoot)
}
