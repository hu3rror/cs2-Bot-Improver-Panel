package core

import (
	"archive/zip"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testOnlineGameInfo = "search\n{\n\tGame\tcsgo\n}\n"

func installForUninstall(t *testing.T, csgo, stateDir string) (CatalogEntry, string) {
	t.Helper()
	entry, archivePath := installTestArchive(t, csgo, "v1.4.10", testInstallPayload())
	if _, err := InstallPatchArchiveWithCustom(csgo, entry, nil, archivePath, nil, stateDir, ""); err != nil {
		t.Fatalf("InstallPatchArchiveWithCustom: %v", err)
	}
	return entry, archivePath
}

func zipEntryData(t *testing.T, archivePath, name string) (string, bool) {
	t.Helper()
	zr, err := zip.OpenReader(archivePath)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	for _, f := range zr.File {
		if f.Name != name {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		defer rc.Close()
		buf, err := io.ReadAll(rc)
		if err != nil {
			t.Fatal(err)
		}
		return string(buf), true
	}
	return "", false
}

func TestUninstallRestoresBacksUpModifiedAndPreservesPanelData(t *testing.T) {
	csgo := writeTestCS2Tree(t)
	writeTestModules(t, csgo)
	stateDir, _ := manifestTestState(t)
	if err := os.WriteFile(filepath.Join(csgo, "gameinfo.gi"), []byte(testBotsGameInfo), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(csgo, "cfg"), 0o755); err != nil {
		t.Fatal(err)
	}
	originalBotBuy := []byte("original bot buy\n")
	if err := os.WriteFile(filepath.Join(csgo, "cfg", "bot_buy.cfg"), originalBotBuy, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(csgo, "cfg", "autoexec.cfg"), []byte("my autoexec"), 0o644); err != nil {
		t.Fatal(err)
	}
	dllPath := filepath.Join(csgo, "addons", "metamod", "bin", "win64", "metamod.2.cs2.dll")
	if err := os.MkdirAll(filepath.Dir(dllPath), 0o755); err != nil {
		t.Fatal(err)
	}
	originalDLL := []byte("original metamod")
	if err := os.WriteFile(dllPath, originalDLL, 0o644); err != nil {
		t.Fatal(err)
	}

	installForUninstall(t, csgo, stateDir)
	if err := SetMode(csgo, "online"); err != nil {
		t.Fatalf("SetMode online: %v", err)
	}
	if err := os.WriteFile(filepath.Join(csgo, "cfg", "bot_buy.cfg"), []byte("local bot buy edit\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(csgo, "cfg", "my_bot_rush_config.cfg"), []byte("local rush edit\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	panelConfig := filepath.Join(stateDir, "config.json")
	if err := os.WriteFile(panelConfig, []byte(`{"language":"english"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	skins := filepath.Join(stateDir, "skins.json")
	if err := os.WriteFile(skins, []byte(`{"records":{}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	backupDir := filepath.Join(stateDir, "panel-backups")
	if err := os.MkdirAll(backupDir, 0o755); err != nil {
		t.Fatal(err)
	}
	existingArchive := filepath.Join(backupDir, "pre-install-file-backup-20250101T000000.000000000Z-v1.4.9-v1.4.10.zip")
	if err := os.WriteFile(existingArchive, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}

	svc := NewComponentLifecycleService()
	inspection := svc.InspectUpstreamUninstall(csgo, stateDir)
	if !inspection.ManifestOwned || inspection.CS2Running || !inspection.Online || len(inspection.Dependents) != 0 || !inspection.Eligible || inspection.Tag != "v1.4.10" {
		t.Fatalf("inspection = %+v", inspection)
	}
	progressCalls := 0
	var lastDone, lastTotal int64
	result, err := svc.UninstallUpstreamPatch(context.Background(), UpstreamPatchUninstallRequest{CSGO: csgo, StateDir: stateDir}, func(done, total int64) {
		progressCalls++
		lastDone, lastTotal = done, total
	})
	if err != nil {
		t.Fatalf("UninstallUpstreamPatch: %v", err)
	}
	if progressCalls == 0 || lastDone != lastTotal || lastTotal <= 0 {
		t.Fatalf("progress calls=%d last=%d/%d", progressCalls, lastDone, lastTotal)
	}
	if result.Incomplete || len(result.Residuals) != 0 {
		t.Fatalf("unexpected residual result = %+v", result)
	}
	if !containsString(result.Removed, "cfg/my_bot_rush_config.cfg") || !containsString(result.Removed, "addons/BotController/bin/win64/BotController.dll") {
		t.Fatalf("removed paths = %+v", result.Removed)
	}
	if !containsString(result.Restored, "gameinfo.gi") || !containsString(result.Restored, "cfg/bot_buy.cfg") || !containsString(result.Restored, "addons/metamod/bin/win64/metamod.2.cs2.dll") {
		t.Fatalf("restored paths = %+v", result.Restored)
	}
	if !containsString(result.BackedUp, "cfg/bot_buy.cfg") || !containsString(result.BackedUp, "cfg/my_bot_rush_config.cfg") {
		t.Fatalf("backed up paths = %+v", result.BackedUp)
	}
	if !containsString(result.SkippedUnowned, "cfg/autoexec.cfg") {
		t.Fatalf("skipped unowned paths = %+v", result.SkippedUnowned)
	}
	wantGameInfo := "search\n{\n\tGame_LowViolence\tcsgo/overrides/botprofile.vpk\n\tGame\t\t\tcsgo\n\tGame\t\t\tcsgo_imported\n\tGame\t\t\tcsgo_core\n\tGame\t\t\tcore\n}\n"
	if got, err := os.ReadFile(filepath.Join(csgo, "gameinfo.gi")); err != nil || string(got) != wantGameInfo {
		t.Fatalf("gameinfo = %q err=%v", got, err)
	}
	if got, err := os.ReadFile(filepath.Join(csgo, "cfg", "bot_buy.cfg")); err != nil || string(got) != string(originalBotBuy) {
		t.Fatalf("bot_buy = %q err=%v", got, err)
	}
	if got, err := os.ReadFile(dllPath); err != nil || string(got) != string(originalDLL) {
		t.Fatalf("metamod = %q err=%v", got, err)
	}
	if _, err := os.Stat(filepath.Join(csgo, "cfg", "my_bot_rush_config.cfg")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("modified owned file not removed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(csgo, "addons", "BotController")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("created directory not removed: %v", err)
	}
	if got, err := os.ReadFile(filepath.Join(csgo, "cfg", "autoexec.cfg")); err != nil || string(got) != "my autoexec" {
		t.Fatalf("unowned autoexec = %q err=%v", got, err)
	}
	if got, err := os.ReadFile(panelConfig); err != nil || string(got) != `{"language":"english"}` {
		t.Fatalf("panel config = %q err=%v", got, err)
	}
	if got, err := os.ReadFile(skins); err != nil || string(got) != `{"records":{}}` {
		t.Fatalf("skin records = %q err=%v", got, err)
	}
	if got, err := os.ReadFile(existingArchive); err != nil || string(got) != "keep" {
		t.Fatalf("existing panel backup = %q err=%v", got, err)
	}
	if result.BackupArchive == "" {
		t.Fatal("modified files backup archive path missing")
	}
	if !strings.HasPrefix(filepath.Base(result.BackupArchive), "uninstall-file-backup-") {
		t.Fatalf("backup archive name = %q", result.BackupArchive)
	}
	if data, ok := zipEntryData(t, result.BackupArchive, "cfg/bot_buy.cfg"); !ok || data != "local bot buy edit\n" {
		t.Fatalf("backup archive bot_buy = %q ok=%v", data, ok)
	}
	if data, ok := zipEntryData(t, result.BackupArchive, "cfg/my_bot_rush_config.cfg"); !ok || data != "local rush edit\n" {
		t.Fatalf("backup archive rush = %q ok=%v", data, ok)
	}
	if _, ok, err := LoadComponentManifest(stateDir, UpstreamPatchComponentID); err != nil || ok {
		t.Fatalf("manifest after uninstall: ok=%v err=%v", ok, err)
	}
	second, err := svc.UninstallUpstreamPatch(context.Background(), UpstreamPatchUninstallRequest{CSGO: csgo, StateDir: stateDir}, nil)
	if err != nil || second.Incomplete || len(second.Removed) != 0 || len(second.Restored) != 0 {
		t.Fatalf("second uninstall = %+v err=%v", second, err)
	}
}

func TestUninstallGatesOnlineRunningAndDependents(t *testing.T) {
	csgo := writeTestCS2Tree(t)
	writeTestModules(t, csgo)
	stateDir, _ := manifestTestState(t)
	installForUninstall(t, csgo, stateDir)
	svc := NewComponentLifecycleService()
	request := UpstreamPatchUninstallRequest{CSGO: csgo, StateDir: stateDir}

	original := []byte(testBotsGameInfo)
	if err := os.WriteFile(filepath.Join(csgo, "gameinfo.gi"), original, 0o644); err != nil {
		t.Fatal(err)
	}
	inspection := svc.InspectUpstreamUninstall(csgo, stateDir)
	if inspection.Online || inspection.Eligible {
		t.Fatalf("online inspection = %+v", inspection)
	}
	if _, err := svc.UninstallUpstreamPatch(context.Background(), request, nil); !errors.Is(err, ErrUninstallRequiresOnline) {
		t.Fatalf("not-online uninstall error = %v", err)
	}
	if got, _ := os.ReadFile(filepath.Join(csgo, "gameinfo.gi")); string(got) != string(original) {
		t.Fatalf("mode changed: %q", got)
	}
	if _, ok, _ := LoadComponentManifest(stateDir, UpstreamPatchComponentID); !ok {
		t.Fatal("manifest removed after online gate failure")
	}

	if err := SetMode(csgo, "online"); err != nil {
		t.Fatal(err)
	}
	old := upstreamCS2Running
	upstreamCS2Running = func() bool { return true }
	t.Cleanup(func() { upstreamCS2Running = old })
	inspection = svc.InspectUpstreamUninstall(csgo, stateDir)
	if !inspection.CS2Running || inspection.Eligible {
		t.Fatalf("running inspection = %+v", inspection)
	}
	if _, err := svc.UninstallUpstreamPatch(context.Background(), request, nil); !errors.Is(err, ErrUninstallCS2Running) {
		t.Fatalf("running uninstall error = %v", err)
	}
	upstreamCS2Running = old

	dependent := ComponentManifest{
		SchemaVersion: ComponentManifestVersion,
		Component:     "local-skin-plugin",
		Platform:      PlatformWindows,
		Version:       "1.0.0",
		PayloadSHA256: strings.Repeat("a", 64),
		OwnedFiles: []ManifestFile{{
			Path:   "addons/counterstrikesharp/plugins/LocalSkins.dll",
			Size:   1,
			SHA256: entryFileHash([]byte("x")),
		}},
		GeneratedFiles:     []ManifestFile{},
		CreatedDirectories: []string{},
		Backups:            []ManifestBackup{},
		Dependencies:       []string{UpstreamPatchComponentID},
		Enabled:            true,
	}
	if err := SaveComponentManifest(stateDir, dependent); err != nil {
		t.Fatal(err)
	}
	inspection = svc.InspectUpstreamUninstall(csgo, stateDir)
	if len(inspection.Dependents) != 1 || inspection.Dependents[0] != "local-skin-plugin" || inspection.Eligible {
		t.Fatalf("dependent inspection = %+v", inspection)
	}
	if _, err := svc.UninstallUpstreamPatch(context.Background(), request, nil); !errors.Is(err, ErrComponentHasDependents) {
		t.Fatalf("dependent uninstall error = %v", err)
	}
	if _, err := os.Stat(ComponentManifestPath(stateDir, UpstreamPatchComponentID)); err != nil {
		t.Fatalf("manifest removed while dependent exists: %v", err)
	}
	if err := os.Remove(ComponentManifestPath(stateDir, dependent.Component)); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.UninstallUpstreamPatch(context.Background(), request, nil); err != nil {
		t.Fatalf("uninstall after dependent removed: %v", err)
	}
}

func TestUninstallResidualFailsClosedAndRetryConverges(t *testing.T) {
	csgo := writeTestCS2Tree(t)
	writeTestModules(t, csgo)
	stateDir, _ := manifestTestState(t)
	installForUninstall(t, csgo, stateDir)
	if err := SetMode(csgo, "online"); err != nil {
		t.Fatal(err)
	}
	unowned := filepath.Join(csgo, "addons", "BotController", "keep-me.txt")
	if err := os.WriteFile(unowned, []byte("unowned"), 0o644); err != nil {
		t.Fatal(err)
	}
	svc := NewComponentLifecycleService()
	request := UpstreamPatchUninstallRequest{CSGO: csgo, StateDir: stateDir}
	result, err := svc.UninstallUpstreamPatch(context.Background(), request, nil)
	if !errors.Is(err, ErrUninstallIncomplete) || !result.Incomplete {
		t.Fatalf("residual uninstall = %+v err=%v", result, err)
	}
	if !containsString(result.Residuals, "addons/BotController/keep-me.txt") || !containsString(result.SkippedUnowned, "addons/BotController/keep-me.txt") {
		t.Fatalf("residual report = %+v", result)
	}
	if got, _ := os.ReadFile(unowned); string(got) != "unowned" {
		t.Fatalf("unowned file = %q", got)
	}
	if _, ok, _ := LoadComponentManifest(stateDir, UpstreamPatchComponentID); !ok {
		t.Fatal("manifest removed on residual failure")
	}
	if err := os.Remove(unowned); err != nil {
		t.Fatal(err)
	}
	result, err = svc.UninstallUpstreamPatch(context.Background(), request, nil)
	if err != nil || result.Incomplete || len(result.Residuals) != 0 {
		t.Fatalf("retry uninstall = %+v err=%v", result, err)
	}
	if _, err := os.Stat(filepath.Join(csgo, "addons", "BotController")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("residual directory after retry: %v", err)
	}
	if _, ok, _ := LoadComponentManifest(stateDir, UpstreamPatchComponentID); ok {
		t.Fatal("manifest still present after retry")
	}
}

func TestUninstallInjectedFailureRestoresPreviousState(t *testing.T) {
	csgo := writeTestCS2Tree(t)
	writeTestModules(t, csgo)
	stateDir, _ := manifestTestState(t)
	if err := os.WriteFile(filepath.Join(csgo, "gameinfo.gi"), []byte(testBotsGameInfo), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(csgo, "cfg"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(csgo, "cfg", "bot_buy.cfg"), []byte("original\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	installForUninstall(t, csgo, stateDir)
	if err := SetMode(csgo, "online"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(csgo, "cfg", "bot_buy.cfg"), []byte("edited\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	before := map[string]string{}
	for _, rel := range []string{
		"cfg/bot_buy.cfg",
		"cfg/my_bot_rush_config.cfg",
		"addons/metamod/bin/win64/metamod.2.cs2.dll",
		"gameinfo.gi",
	} {
		data, err := os.ReadFile(filepath.Join(csgo, filepath.FromSlash(rel)))
		if err != nil {
			t.Fatal(err)
		}
		before[rel] = string(data)
	}
	manifestBefore, err := os.ReadFile(ComponentManifestPath(stateDir, UpstreamPatchComponentID))
	if err != nil {
		t.Fatal(err)
	}
	oldHook := componentUninstallStepHook
	componentUninstallStepHook = func(stage, rel string) error {
		if stage == "restored" && rel == "cfg/bot_buy.cfg" {
			return errors.New("injected uninstall failure")
		}
		return nil
	}
	t.Cleanup(func() { componentUninstallStepHook = oldHook })
	backupsBefore, err := ListPreInstallFileBackups()
	if err != nil {
		t.Fatal(err)
	}

	svc := NewComponentLifecycleService()
	result, err := svc.UninstallUpstreamPatch(context.Background(), UpstreamPatchUninstallRequest{CSGO: csgo, StateDir: stateDir}, nil)
	if err == nil || !strings.Contains(err.Error(), "injected uninstall failure") {
		t.Fatalf("injected uninstall = %+v err=%v", result, err)
	}
	for rel, want := range before {
		got, err := os.ReadFile(filepath.Join(csgo, filepath.FromSlash(rel)))
		if err != nil || string(got) != want {
			t.Fatalf("restored %s = %q want %q err=%v", rel, got, want, err)
		}
	}
	manifestAfter, err := os.ReadFile(ComponentManifestPath(stateDir, UpstreamPatchComponentID))
	if err != nil || string(manifestAfter) != string(manifestBefore) {
		t.Fatalf("manifest after rollback = %q err=%v", manifestAfter, err)
	}
	backupsAfter, err := ListPreInstallFileBackups()
	if err != nil {
		t.Fatal(err)
	}
	if backupsAfter.Count != backupsBefore.Count || backupsAfter.Latest != backupsBefore.Latest {
		t.Fatalf("panel backup archives changed: before=%+v after=%+v", backupsBefore, backupsAfter)
	}
}

func TestUninstallLinuxPaths(t *testing.T) {
	csgo := t.TempDir()
	if err := os.WriteFile(filepath.Join(csgo, "pak01_dir.vpk"), []byte("vpk"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(csgo, "bin", "linuxsteamrt64"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(csgo, "bin", "linuxsteamrt64", "libserver.so"), []byte("server"), 0o644); err != nil {
		t.Fatal(err)
	}
	game := filepath.Dir(csgo)
	if err := os.MkdirAll(filepath.Join(game, "bin", "linuxsteamrt64"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(game, "bin", "linuxsteamrt64", "libengine2.so"), []byte("engine"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(csgo, "gameinfo.gi"), []byte(testOnlineGameInfo), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(csgo, "cfg"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(csgo, "cfg", "keep.cfg"), []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	stateDir, _ := manifestTestState(t)
	ownedContent := []byte("linux addon")
	ownedPath := filepath.Join(csgo, "addons", "linux", "libplugin.so")
	if err := os.MkdirAll(filepath.Dir(ownedPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ownedPath, []byte("old-linux-addon"), 0o644); err != nil {
		t.Fatal(err)
	}
	backupData := []byte("old-linux-addon")
	backupRel := "backups/addons/linux/libplugin.so"
	backupAbs := filepath.Join(ComponentDir(stateDir, UpstreamPatchComponentID), filepath.FromSlash(backupRel))
	if err := os.MkdirAll(filepath.Dir(backupAbs), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(backupAbs, backupData, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ownedPath, ownedContent, 0o644); err != nil {
		t.Fatal(err)
	}
	createdPath := filepath.Join(csgo, "addons", "linux-created", "extra.so")
	if err := os.MkdirAll(filepath.Dir(createdPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(createdPath, []byte("extra"), 0o644); err != nil {
		t.Fatal(err)
	}
	manifest := ComponentManifest{
		SchemaVersion: ComponentManifestVersion,
		Component:     UpstreamPatchComponentID,
		Platform:      PlatformLinux,
		Version:       "v1.4.10",
		Tag:           "v1.4.10",
		PayloadSHA256: strings.Repeat("a", 64),
		OwnedFiles: []ManifestFile{{
			Path:   "addons/linux/libplugin.so",
			Size:   int64(len(ownedContent)),
			SHA256: entryFileHash(ownedContent),
		}, {
			Path:   "addons/linux-created/extra.so",
			Size:   int64(len("extra")),
			SHA256: entryFileHash([]byte("extra")),
		}},
		GeneratedFiles: []ManifestFile{{
			Path:   "cfg/keep.cfg",
			Size:   int64(len("keep")),
			SHA256: entryFileHash([]byte("keep")),
		}},
		CreatedDirectories: []string{"addons/linux-created"},
		Backups: []ManifestBackup{{
			Path:   "addons/linux/libplugin.so",
			Backup: backupRel,
			Size:   int64(len(backupData)),
			SHA256: entryFileHash(backupData),
		}},
		Dependencies: []string{},
		Enabled:      true,
	}
	if err := SaveComponentManifest(stateDir, manifest); err != nil {
		t.Fatal(err)
	}
	svc := NewComponentLifecycleService()
	result, err := svc.UninstallUpstreamPatch(context.Background(), UpstreamPatchUninstallRequest{CSGO: csgo, StateDir: stateDir}, nil)
	if err != nil {
		t.Fatalf("linux uninstall: %v result=%+v", err, result)
	}
	if got, err := os.ReadFile(ownedPath); err != nil || string(got) != string(backupData) {
		t.Fatalf("restored linux addon = %q err=%v", got, err)
	}
	if _, err := os.Stat(filepath.Join(csgo, "cfg", "keep.cfg")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("generated linux file not removed: %v", err)
	}
	if _, err := os.Stat(createdPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("created linux file not removed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(csgo, "addons", "linux-created")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("created linux dir not removed: %v", err)
	}
	if !containsString(result.Restored, "addons/linux/libplugin.so") {
		t.Fatalf("linux restored report = %+v", result)
	}
}

func TestUninstallRequiresOnlineWithoutSwitchingMode(t *testing.T) {
	csgo := writeTestCS2Tree(t)
	writeTestModules(t, csgo)
	stateDir, _ := manifestTestState(t)
	installForUninstall(t, csgo, stateDir)
	if err := SetMode(csgo, "bots"); err != nil {
		t.Fatalf("SetMode bots: %v", err)
	}
	gameinfoPath := filepath.Join(csgo, "gameinfo.gi")
	before, err := os.ReadFile(gameinfoPath)
	if err != nil {
		t.Fatal(err)
	}
	svc := NewComponentLifecycleService()
	_, err = svc.UninstallUpstreamPatch(context.Background(), UpstreamPatchUninstallRequest{CSGO: csgo, StateDir: stateDir}, nil)
	if !errors.Is(err, ErrUninstallRequiresOnline) {
		t.Fatalf("uninstall error = %v", err)
	}
	after, err := os.ReadFile(gameinfoPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(before) || detectMode(after, csgo) != "bots" {
		t.Fatalf("gameinfo changed by uninstall gate: %q", after)
	}
	if _, ok, err := LoadComponentManifest(stateDir, UpstreamPatchComponentID); err != nil || !ok {
		t.Fatalf("manifest after refused uninstall: ok=%v err=%v", ok, err)
	}
}

func TestUninstallNonRegularOwnedTargetFailsClosedAndRetryConverges(t *testing.T) {
	csgo := writeTestCS2Tree(t)
	writeTestModules(t, csgo)
	stateDir, _ := manifestTestState(t)
	installForUninstall(t, csgo, stateDir)
	if err := SetMode(csgo, "online"); err != nil {
		t.Fatalf("SetMode online: %v", err)
	}
	target := filepath.Join(csgo, "addons", "BotController", "bin", "win64", "BotController.dll")
	if err := os.Remove(target); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(target, "keep.txt"), []byte("blocker"), 0o644); err != nil {
		t.Fatal(err)
	}
	svc := NewComponentLifecycleService()
	request := UpstreamPatchUninstallRequest{CSGO: csgo, StateDir: stateDir}
	result, err := svc.UninstallUpstreamPatch(context.Background(), request, nil)
	if !errors.Is(err, ErrUninstallIncomplete) || !result.Incomplete || !containsString(result.Residuals, "addons/BotController/bin/win64/BotController.dll") {
		t.Fatalf("residual result=%+v err=%v", result, err)
	}
	if _, ok, err := LoadComponentManifest(stateDir, UpstreamPatchComponentID); err != nil || !ok {
		t.Fatalf("manifest removed while incomplete: ok=%v err=%v", ok, err)
	}
	if err := os.RemoveAll(target); err != nil {
		t.Fatal(err)
	}
	result, err = svc.UninstallUpstreamPatch(context.Background(), request, nil)
	if err != nil || result.Incomplete || len(result.Residuals) != 0 {
		t.Fatalf("retry result=%+v err=%v", result, err)
	}
	if _, ok, err := LoadComponentManifest(stateDir, UpstreamPatchComponentID); err != nil || ok {
		t.Fatalf("manifest after retry: ok=%v err=%v", ok, err)
	}
}
func TestRemoveCreatedDirectoriesIgnoresRestoredTargetFiles(t *testing.T) {
	csgo := t.TempDir()
	targetRel := "addons/example/config.json"
	unownedRel := "addons/example/keep.txt"
	for _, rel := range []string{targetRel, unownedRel} {
		abs := filepath.Join(csgo, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(abs, []byte(rel), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	residuals, skipped, err := removeCreatedDirectories(csgo, []string{"addons/example"}, map[string]bool{strings.ToLower(targetRel): true})
	if err != nil {
		t.Fatalf("removeCreatedDirectories: %v", err)
	}
	if len(residuals) != 1 || residuals[0] != unownedRel {
		t.Fatalf("residuals = %+v, want only %s", residuals, unownedRel)
	}
	if len(skipped) != 1 || skipped[0] != unownedRel {
		t.Fatalf("skipped = %+v, want only %s", skipped, unownedRel)
	}
}
