package core

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func manifestTestState(t *testing.T) (string, string) {
	t.Helper()
	isolatePreInstallFileBackupConfig(t)
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	t.Setenv("TMP", tmp)
	t.Setenv("TEMP", tmp)
	return t.TempDir(), tmp
}

func manifestFileByPath(t *testing.T, files []ManifestFile, rel string) ManifestFile {
	t.Helper()
	for _, f := range files {
		if f.Path == rel {
			return f
		}
	}
	t.Fatalf("manifest file %q not found in %+v", rel, files)
	return ManifestFile{}
}

func TestInstallWritesVersionedManifestOwnershipAndBackups(t *testing.T) {
	csgo := writeTestCS2Tree(t)
	writeTestModules(t, csgo)
	stateDir, tmpRoot := manifestTestState(t)
	originalGameInfo := []byte("original gameinfo")
	originalDLL := []byte{0x01, 0x02, 0x03, 0x04}
	if err := os.WriteFile(filepath.Join(csgo, "gameinfo.gi"), originalGameInfo, 0o644); err != nil {
		t.Fatal(err)
	}
	dllPath := filepath.Join(csgo, "addons", "metamod", "bin", "win64", "metamod.2.cs2.dll")
	if err := os.MkdirAll(filepath.Dir(dllPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dllPath, originalDLL, 0o644); err != nil {
		t.Fatal(err)
	}
	payload := testInstallPayload()
	entry, archivePath := installTestArchive(t, csgo, "v1.4.10", payload)
	if _, err := InstallPatchArchiveWithCustom(csgo, entry, nil, archivePath, nil, stateDir, ""); err != nil {
		t.Fatalf("InstallPatchArchiveWithCustom: %v", err)
	}
	manifest, ok, err := LoadComponentManifest(stateDir, UpstreamPatchComponentID)
	if err != nil || !ok {
		t.Fatalf("LoadComponentManifest: ok=%v err=%v", ok, err)
	}
	if manifest.SchemaVersion != ComponentManifestVersion || manifest.Component != UpstreamPatchComponentID {
		t.Fatalf("manifest identity = %d/%q", manifest.SchemaVersion, manifest.Component)
	}
	if manifest.Platform != PlatformWindows || manifest.Version != "v1.4.10" || manifest.Tag != "v1.4.10" {
		t.Fatalf("manifest version = %q/%q/%q", manifest.Platform, manifest.Version, manifest.Tag)
	}
	if manifest.PayloadSHA256 != entry.Asset.SHA256 || !manifest.Enabled || manifest.LegacyAdopted {
		t.Fatalf("manifest flags = %+v", manifest)
	}
	if len(manifest.OwnedFiles) != len(entry.Files) {
		t.Fatalf("owned files = %d, want %d", len(manifest.OwnedFiles), len(entry.Files))
	}
	binFile := manifestFileByPath(t, manifest.OwnedFiles, "addons/metamod/bin/win64/metamod.2.cs2.dll")
	if binFile.Size != int64(len(payload["addons/metamod/bin/win64/metamod.2.cs2.dll"])) || len(binFile.SHA256) != 64 {
		t.Fatalf("binary owned file = %+v", binFile)
	}
	generated := manifestFileByPath(t, manifest.GeneratedFiles, "addons/counterstrikesharp/configs/core.json")
	if generated.Size == 0 || len(generated.SHA256) != 64 {
		t.Fatalf("generated file = %+v", generated)
	}
	if !containsString(manifest.CreatedDirectories, "cfg") || !containsString(manifest.CreatedDirectories, "addons/counterstrikesharp") {
		t.Fatalf("created directories = %+v", manifest.CreatedDirectories)
	}
	var dllBackup *ManifestBackup
	var gameInfoBackup *ManifestBackup
	for i := range manifest.Backups {
		b := &manifest.Backups[i]
		switch b.Path {
		case "addons/metamod/bin/win64/metamod.2.cs2.dll":
			dllBackup = b
		case "gameinfo.gi":
			gameInfoBackup = b
		}
	}
	if dllBackup == nil || gameInfoBackup == nil {
		t.Fatalf("backups missing original files: %+v", manifest.Backups)
	}
	backupData, err := os.ReadFile(filepath.Join(ComponentDir(stateDir, UpstreamPatchComponentID), filepath.FromSlash(dllBackup.Backup)))
	if err != nil {
		t.Fatalf("read component backup: %v", err)
	}
	if string(backupData) != string(originalDLL) || dllBackup.Size != int64(len(originalDLL)) || dllBackup.SHA256 == "" {
		t.Fatalf("component backup = %x metadata=%+v", backupData, dllBackup)
	}
	gameInfoBackupData, err := os.ReadFile(filepath.Join(ComponentDir(stateDir, UpstreamPatchComponentID), filepath.FromSlash(gameInfoBackup.Backup)))
	if err != nil || string(gameInfoBackupData) != string(originalGameInfo) {
		t.Fatalf("gameinfo backup = %q err=%v", gameInfoBackupData, err)
	}
	if entries, err := os.ReadDir(ComponentDir(stateDir, UpstreamPatchComponentID)); err != nil {
		t.Fatal(err)
	} else {
		for _, e := range entries {
			if strings.HasPrefix(e.Name(), ".txn-") {
				t.Fatalf("transaction directory left behind: %s", e.Name())
			}
		}
	}
	if _, err := os.Stat(filepath.Join(stateDir, "components", "lock")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("component lock left behind: %v", err)
	}
	assertNoInstallTempDirs(t, tmpRoot)
	manifest.LegacyAdopted = true
	if err := SaveComponentManifest(stateDir, manifest); err != nil {
		t.Fatalf("SaveComponentManifest legacy flag: %v", err)
	}

	updatePayload := testInstallPayload()
	updatePayload["cfg/bot_buy.cfg"] = []byte("bot_buy updated\n")
	updateEntry, updateArchive := installTestArchive(t, csgo, "v1.4.11", updatePayload)
	if _, err := InstallPatchArchiveWithCustom(csgo, updateEntry, &entry, updateArchive, nil, stateDir, ""); err != nil {
		t.Fatalf("update InstallPatchArchiveWithCustom: %v", err)
	}
	updated, ok, err := LoadComponentManifest(stateDir, UpstreamPatchComponentID)
	if err != nil || !ok {
		t.Fatalf("load updated manifest: ok=%v err=%v", ok, err)
	}
	if updated.Tag != "v1.4.11" || updated.Version != "v1.4.11" || updated.PayloadSHA256 != updateEntry.Asset.SHA256 {
		t.Fatalf("updated manifest version = %+v", updated)
	}
	if !updated.LegacyAdopted {
		t.Fatalf("update dropped legacy adoption flag: %+v", updated)
	}
	botBuy := manifestFileByPath(t, updated.OwnedFiles, "cfg/bot_buy.cfg")
	if botBuy.SHA256 != entryFileHash(updatePayload["cfg/bot_buy.cfg"]) {
		t.Fatalf("updated owned file hash = %q", botBuy.SHA256)
	}
	if !containsString(updated.CreatedDirectories, "cfg") || !containsString(updated.CreatedDirectories, "addons/counterstrikesharp") {
		t.Fatalf("update dropped created directories: %+v", updated.CreatedDirectories)
	}
	backupCount := 0
	for _, b := range updated.Backups {
		if b.Path == "addons/metamod/bin/win64/metamod.2.cs2.dll" {
			backupCount++
			data, err := os.ReadFile(filepath.Join(ComponentDir(stateDir, UpstreamPatchComponentID), filepath.FromSlash(b.Backup)))
			if err != nil || string(data) != string(originalDLL) {
				t.Fatalf("update replaced original binary backup: %q err=%v", data, err)
			}
		}
		if b.Path == "gameinfo.gi" {
			data, err := os.ReadFile(filepath.Join(ComponentDir(stateDir, UpstreamPatchComponentID), filepath.FromSlash(b.Backup)))
			if err != nil || string(data) != string(originalGameInfo) {
				t.Fatalf("update replaced original gameinfo backup: %q err=%v", data, err)
			}
		}
	}
	if backupCount != 1 {
		t.Fatalf("binary backup entries = %d, want 1", backupCount)
	}
}

func TestInstallVerificationFailureRestoresStateAndRemovesBackups(t *testing.T) {
	csgo := writeTestCS2Tree(t)
	writeTestModules(t, csgo)
	stateDir, _ := manifestTestState(t)
	originalGameInfo := []byte("original gameinfo")
	if err := os.WriteFile(filepath.Join(csgo, "gameinfo.gi"), originalGameInfo, 0o644); err != nil {
		t.Fatal(err)
	}
	originalDLL := []byte("original dll bytes")
	dllPath := filepath.Join(csgo, "addons", "metamod", "bin", "win64", "metamod.2.cs2.dll")
	if err := os.MkdirAll(filepath.Dir(dllPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dllPath, originalDLL, 0o644); err != nil {
		t.Fatal(err)
	}
	payload := testInstallPayload()
	entry, archivePath := installTestArchive(t, csgo, "v1.4.10", payload)
	calls := 0
	injected := false
	_, err := InstallPatchArchiveWithCustom(csgo, entry, nil, archivePath, func(done, total int64) {
		calls++
		if calls == 2*len(entry.Files) && !injected {
			injected = true
			_ = os.WriteFile(filepath.Join(csgo, "cfg", "bot_buy.cfg"), []byte("corrupted after copy"), 0o644)
		}
	}, stateDir, "")
	if err == nil || !strings.Contains(err.Error(), "installed file verification failed") {
		t.Fatalf("verification failure error = %v (injected=%v calls=%d)", err, injected, calls)
	}
	gotGameInfo, err := os.ReadFile(filepath.Join(csgo, "gameinfo.gi"))
	if err != nil || string(gotGameInfo) != string(originalGameInfo) {
		t.Fatalf("gameinfo after rollback = %q err=%v", gotGameInfo, err)
	}
	gotDLL, err := os.ReadFile(dllPath)
	if err != nil || string(gotDLL) != string(originalDLL) {
		t.Fatalf("binary after rollback = %q err=%v", gotDLL, err)
	}
	if _, err := os.Stat(filepath.Join(csgo, "cfg", "bot_buy.cfg")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("new payload file left after rollback: %v", err)
	}
	if _, ok, err := LoadComponentManifest(stateDir, UpstreamPatchComponentID); err != nil || ok {
		t.Fatalf("manifest after rollback: ok=%v err=%v", ok, err)
	}
	compDir := ComponentDir(stateDir, UpstreamPatchComponentID)
	if _, err := os.Stat(compDir); err == nil {
		entries, _ := os.ReadDir(compDir)
		if len(entries) != 0 {
			t.Fatalf("component state left after rollback: %+v", entries)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("stat component dir: %v", err)
	}
}

func TestComponentOwnershipConflictRejectsInstall(t *testing.T) {
	csgo := writeTestCS2Tree(t)
	writeTestModules(t, csgo)
	stateDir, _ := manifestTestState(t)
	other := ComponentManifest{
		SchemaVersion: ComponentManifestVersion,
		Component:     "local-skin-plugin",
		Platform:      PlatformWindows,
		Version:       "1.0.0",
		PayloadSHA256: strings.Repeat("a", 64),
		OwnedFiles: []ManifestFile{{
			Path:   "CFG/Bot_Buy.cfg",
			Size:   1,
			SHA256: entryFileHash([]byte("x")),
		}},
		GeneratedFiles:     []ManifestFile{},
		CreatedDirectories: []string{},
		Backups:            []ManifestBackup{},
		Dependencies:       []string{},
	}
	if err := SaveComponentManifest(stateDir, other); err != nil {
		t.Fatalf("SaveComponentManifest other: %v", err)
	}
	payload := testInstallPayload()
	entry, archivePath := installTestArchive(t, csgo, "v1.4.10", payload)
	_, err := InstallPatchArchiveWithCustom(csgo, entry, nil, archivePath, nil, stateDir, "")
	if !errors.Is(err, ErrComponentOwnershipConflict) {
		t.Fatalf("ownership conflict error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(csgo, "cfg", "bot_buy.cfg")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("conflicting install wrote target: %v", err)
	}
	if _, ok, err := LoadComponentManifest(stateDir, UpstreamPatchComponentID); err != nil || ok {
		t.Fatalf("upstream manifest after conflict: ok=%v err=%v", ok, err)
	}
	if _, ok, err := LoadComponentManifest(stateDir, "local-skin-plugin"); err != nil || !ok {
		t.Fatalf("other manifest after conflict: ok=%v err=%v", ok, err)
	}
	lock, err := acquireComponentLock(stateDir)
	if err != nil {
		t.Fatalf("lock not released after conflict: %v", err)
	}
	if err := lock.release(); err != nil {
		t.Fatal(err)
	}
	overlap := other
	overlap.Component = "another-component"
	overlap.OwnedFiles = []ManifestFile{{
		Path:   "cfg/bot_buy.cfg",
		Size:   1,
		SHA256: entryFileHash([]byte("y")),
	}}
	if err := CheckComponentOwnership(stateDir, overlap); !errors.Is(err, ErrComponentOwnershipConflict) {
		t.Fatalf("CheckComponentOwnership = %v", err)
	}
}

func TestComponentManifestRejectsUnsafeAndOverlappingPaths(t *testing.T) {
	valid := ComponentManifest{
		SchemaVersion: ComponentManifestVersion,
		Component:     UpstreamPatchComponentID,
		Platform:      PlatformWindows,
		Version:       "v1.4.10",
		PayloadSHA256: strings.Repeat("a", 64),
		OwnedFiles: []ManifestFile{{
			Path:   "cfg/bot_buy.cfg",
			Size:   1,
			SHA256: strings.Repeat("b", 64),
		}},
		GeneratedFiles:     []ManifestFile{},
		CreatedDirectories: []string{"cfg"},
		Backups: []ManifestBackup{{
			Path:   "gameinfo.gi",
			Backup: "backups/gameinfo.gi",
			Size:   1,
			SHA256: strings.Repeat("c", 64),
		}},
		Dependencies: []string{},
		Enabled:      true,
	}
	if err := ValidateComponentManifest(valid); err != nil {
		t.Fatalf("valid manifest rejected: %v", err)
	}
	withModifiedBackup := valid
	withModifiedBackup.Backups = append(withModifiedBackup.Backups, ManifestBackup{
		Path:   "GAMEINFO.GI",
		Backup: "backups/gameinfo.gi.modified",
		Size:   1,
		SHA256: strings.Repeat("d", 64),
		Kind:   ManifestBackupKindModifiedOwned,
	})
	if err := ValidateComponentManifest(withModifiedBackup); err != nil {
		t.Fatalf("valid original plus modified-owned backup rejected: %v", err)
	}
	cases := map[string]func(*ComponentManifest){
		"schema":           func(m *ComponentManifest) { m.SchemaVersion = 0 },
		"component":        func(m *ComponentManifest) { m.Component = "a/b" },
		"platform empty":   func(m *ComponentManifest) { m.Platform = "" },
		"platform raw":     func(m *ComponentManifest) { m.Platform = "Windows" },
		"version":          func(m *ComponentManifest) { m.Version = " " },
		"payload checksum": func(m *ComponentManifest) { m.PayloadSHA256 = "xyz" },
		"owned traversal":  func(m *ComponentManifest) { m.OwnedFiles[0].Path = "../escape" },
		"owned absolute":   func(m *ComponentManifest) { m.OwnedFiles[0].Path = "/etc/passwd" },
		"owned backslash":  func(m *ComponentManifest) { m.OwnedFiles[0].Path = `cfg\bot_buy.cfg` },
		"owned duplicate": func(m *ComponentManifest) {
			m.OwnedFiles = append(m.OwnedFiles, ManifestFile{Path: "CFG/BOT_BUY.CFG", SHA256: strings.Repeat("b", 64)})
		},
		"owned checksum": func(m *ComponentManifest) { m.OwnedFiles[0].SHA256 = "" },
		"owned size":     func(m *ComponentManifest) { m.OwnedFiles[0].Size = -1 },
		"generated traversal": func(m *ComponentManifest) {
			m.GeneratedFiles = []ManifestFile{{Path: "cfg/../../x", SHA256: strings.Repeat("b", 64)}}
		},
		"dir traversal": func(m *ComponentManifest) { m.CreatedDirectories = []string{"cfg/../x"} },
		"backup target": func(m *ComponentManifest) { m.Backups[0].Path = "../gameinfo.gi" },
		"backup path":   func(m *ComponentManifest) { m.Backups[0].Backup = "backups/../escape" },
		"backup duplicate": func(m *ComponentManifest) {
			m.Backups = append(m.Backups, ManifestBackup{Path: "GAMEINFO.GI", Backup: "backups/other"})
		},
		"backup kind":       func(m *ComponentManifest) { m.Backups[0].Kind = "foreign" },
		"dependency self":   func(m *ComponentManifest) { m.Dependencies = []string{UpstreamPatchComponentID} },
		"dependency unsafe": func(m *ComponentManifest) { m.Dependencies = []string{"../other"} },
		"dependency dup":    func(m *ComponentManifest) { m.Dependencies = []string{"a", "a"} },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			m := valid
			mutate(&m)
			if err := ValidateComponentManifest(m); !errors.Is(err, ErrInvalidComponentManifest) {
				t.Fatalf("ValidateComponentManifest = %v", err)
			}
		})
	}
	stateDir := t.TempDir()
	bad := valid
	bad.OwnedFiles = []ManifestFile{{Path: "../escape", Size: 1, SHA256: strings.Repeat("b", 64)}}
	if err := SaveComponentManifest(stateDir, bad); !errors.Is(err, ErrInvalidComponentManifest) {
		t.Fatalf("SaveComponentManifest unsafe = %v", err)
	}
	if _, err := os.Stat(ComponentManifestPath(stateDir, bad.Component)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unsafe manifest written: %v", err)
	}
	entry := CatalogEntry{Files: []CatalogFile{{Path: "CFG/My_Bot_Normal_Config.cfg"}}}
	if err := validatePatchTargets(entry); err == nil || !strings.Contains(err.Error(), "duplicate patch target") {
		t.Fatalf("case-variant setting target error = %v", err)
	}
}

func TestComponentLockRejectsConcurrentInstallAndReleases(t *testing.T) {
	csgo := writeTestCS2Tree(t)
	writeTestModules(t, csgo)
	stateDir, _ := manifestTestState(t)
	payload := testInstallPayload()
	entry, archivePath := installTestArchive(t, csgo, "v1.4.10", payload)
	lock, err := acquireComponentLock(stateDir)
	if err != nil {
		t.Fatal(err)
	}
	_, err = InstallPatchArchiveWithCustom(csgo, entry, nil, archivePath, nil, stateDir, "")
	if !errors.Is(err, ErrComponentLocked) {
		t.Fatalf("locked install error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(csgo, "cfg", "bot_buy.cfg")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("locked install wrote target: %v", err)
	}
	if _, ok, err := LoadComponentManifest(stateDir, UpstreamPatchComponentID); err != nil || ok {
		t.Fatalf("manifest after locked install: ok=%v err=%v", ok, err)
	}
	if err := lock.release(); err != nil {
		t.Fatal(err)
	}
	if _, err := InstallPatchArchiveWithCustom(csgo, entry, nil, archivePath, nil, stateDir, ""); err != nil {
		t.Fatalf("install after unlock: %v", err)
	}
	lock, err = acquireComponentLock(stateDir)
	if err != nil {
		t.Fatalf("lock not released after successful install: %v", err)
	}
	if err := lock.release(); err != nil {
		t.Fatal(err)
	}
}

func TestPreflightRejectsPlatformMismatch(t *testing.T) {
	csgo := writeTestCS2Tree(t)
	writeTestModules(t, csgo)
	original := []byte("untouched gameinfo")
	if err := os.WriteFile(filepath.Join(csgo, "gameinfo.gi"), original, 0o644); err != nil {
		t.Fatal(err)
	}
	payload := testInstallPayload()
	entry, archivePath := installTestArchive(t, csgo, "v1.4.10", payload)
	entry.Platform = PlatformLinux
	_, err := InstallPatchArchive(csgo, entry, nil, archivePath, nil)
	if !errors.Is(err, ErrPatchNotCompatible) || !strings.Contains(err.Error(), "platform") {
		t.Fatalf("platform mismatch error = %v", err)
	}
	got, err := os.ReadFile(filepath.Join(csgo, "gameinfo.gi"))
	if err != nil || string(got) != string(original) {
		t.Fatalf("gameinfo after platform rejection = %q err=%v", got, err)
	}
	if _, err := os.Stat(filepath.Join(csgo, "cfg", "bot_buy.cfg")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("platform mismatch wrote target: %v", err)
	}
}

func entryFileHash(data []byte) string {
	f := entryFileForTestBytes(data)
	return f.SHA256
}

func entryFileForTestBytes(data []byte) CatalogFile {
	f := CatalogFile{Path: "test", Size: int64(len(data))}
	f.SHA256 = sha256Hex(data)
	return f
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
