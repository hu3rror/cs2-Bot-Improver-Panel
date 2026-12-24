package core

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func isolatePreInstallFileBackupConfig(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("USERPROFILE", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("APPDATA", dir)
	t.Setenv("LOCALAPPDATA", dir)
	return dir
}

func readZipFiles(t *testing.T, archivePath string) map[string][]byte {
	t.Helper()
	zr, err := zip.OpenReader(archivePath)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	out := map[string][]byte{}
	for _, zf := range zr.File {
		if zf.Method != zip.Deflate {
			t.Fatalf("entry %q method = %d, want deflate", zf.Name, zf.Method)
		}
		rc, err := zf.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			t.Fatal(err)
		}
		out[zf.Name] = data
	}
	return out
}

func TestInstallPatchArchiveUpdateBacksUpLocallyModifiedFiles(t *testing.T) {
	isolatePreInstallFileBackupConfig(t)
	csgo := writeTestCS2Tree(t)
	writeTestModules(t, csgo)
	tmpRoot := t.TempDir()
	t.Setenv("TMPDIR", tmpRoot)
	t.Setenv("TMP", tmpRoot)
	t.Setenv("TEMP", tmpRoot)

	oldPayload := testInstallPayload()
	oldPayload["addons/mod.exe"] = []byte("old-exe")
	oldPayload["addons/mod.pdb"] = []byte("old-pdb")
	oldPayload["addons/mod.DLL"] = []byte("old-dll")
	oldEntry, oldArchive := installTestArchive(t, csgo, "v1.4.9", oldPayload)
	if res, err := InstallPatchArchive(csgo, oldEntry, nil, oldArchive, nil); err != nil {
		t.Fatalf("install old: %v", err)
	} else if res.BackupCount != 0 || res.BackupDir != "" {
		t.Fatalf("fresh install result = %+v", res)
	}

	modified := map[string][]byte{
		"cfg/bot_buy.cfg":              []byte("local bot_buy\n"),
		"cfg/my_bot_normal_config.cfg": []byte("local normal config\n"),
		"gameinfo.gi":                  []byte(testBotsGameInfo + "// local edit\n"),
	}
	for rel, data := range modified {
		if err := os.WriteFile(filepath.Join(csgo, filepath.FromSlash(rel)), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for rel, data := range map[string][]byte{
		"addons/mod.exe": []byte("local-exe"),
		"addons/mod.pdb": []byte("local-pdb"),
		"addons/mod.DLL": []byte("local-dll"),
	} {
		if err := os.WriteFile(filepath.Join(csgo, filepath.FromSlash(rel)), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	newPayload := testInstallPayload()
	newPayload["addons/mod.exe"] = []byte("new-exe")
	newPayload["addons/mod.pdb"] = []byte("new-pdb")
	newPayload["addons/mod.DLL"] = []byte("new-dll")
	newPayload["cfg/only-new.cfg"] = []byte("new")
	newEntry, newArchive := installTestArchive(t, csgo, "v1.4.10", newPayload)
	res, err := InstallPatchArchive(csgo, newEntry, &oldEntry, newArchive, nil)
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if res.BackupCount != len(modified) {
		t.Fatalf("backup count = %d, want %d", res.BackupCount, len(modified))
	}
	if res.BackupDir == "" {
		t.Fatal("backup dir is empty")
	}
	entries, err := os.ReadDir(res.BackupDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("backup dir entries = %d, want 1", len(entries))
	}
	name := entries[0].Name()
	for _, part := range []string{"v1.4.9", "v1.4.10", ".zip"} {
		if !strings.Contains(name, part) {
			t.Fatalf("backup name %q missing %q", name, part)
		}
	}
	files := readZipFiles(t, filepath.Join(res.BackupDir, name))
	if len(files) != len(modified)+1 {
		t.Fatalf("archive entries = %d, want %d", len(files), len(modified)+1)
	}
	for rel, want := range modified {
		if got := string(files[rel]); got != string(want) {
			t.Fatalf("archive %s = %q, want %q", rel, got, want)
		}
	}
	for _, rel := range []string{"addons/mod.exe", "addons/mod.pdb", "addons/mod.DLL", "cfg/my_bot_ffa_config.cfg", "cfg/only-new.cfg"} {
		if _, ok := files[rel]; ok {
			t.Fatalf("archive unexpectedly contains %s", rel)
		}
	}
	var manifest struct {
		Files []struct {
			Path   string `json:"path"`
			Size   int64  `json:"size"`
			SHA256 string `json:"sha256"`
		} `json:"files"`
	}
	manifestData, ok := files["pre-install-file-backup-manifest.json"]
	if !ok {
		t.Fatalf("manifest missing from archive: %v", files)
	}
	if err := json.Unmarshal(manifestData, &manifest); err != nil {
		t.Fatal(err)
	}
	if len(manifest.Files) != len(modified) {
		t.Fatalf("manifest files = %d, want %d", len(manifest.Files), len(modified))
	}
	for _, f := range manifest.Files {
		want, ok := modified[f.Path]
		if !ok {
			t.Fatalf("unexpected manifest path %q", f.Path)
		}
		sum := sha256.Sum256(want)
		if f.Size != int64(len(want)) || f.SHA256 != hex.EncodeToString(sum[:]) {
			t.Fatalf("manifest entry %q = %+v", f.Path, f)
		}
	}
	for _, rel := range []string{"cfg/bot_buy.cfg", "addons/mod.exe", "addons/mod.pdb", "addons/mod.DLL", "cfg/only-new.cfg"} {
		got, err := os.ReadFile(filepath.Join(csgo, filepath.FromSlash(rel)))
		if err != nil || string(got) != string(newPayload[rel]) {
			t.Fatalf("installed %s = %q, %v", rel, got, err)
		}
	}
	for rel, local := range modified {
		got, err := os.ReadFile(filepath.Join(csgo, filepath.FromSlash(rel)))
		if err != nil || string(got) == string(local) {
			t.Fatalf("installed %s was not overwritten: %q, %v", rel, got, err)
		}
	}
}

func TestInstallPatchArchiveCleanUpdateCreatesNoBackup(t *testing.T) {
	isolatePreInstallFileBackupConfig(t)
	csgo := writeTestCS2Tree(t)
	writeTestModules(t, csgo)
	tmpRoot := t.TempDir()
	t.Setenv("TMPDIR", tmpRoot)
	t.Setenv("TMP", tmpRoot)
	t.Setenv("TEMP", tmpRoot)

	oldEntry, oldArchive := installTestArchive(t, csgo, "v1.4.9", testInstallPayload())
	if _, err := InstallPatchArchive(csgo, oldEntry, nil, oldArchive, nil); err != nil {
		t.Fatal(err)
	}
	newPayload := testInstallPayload()
	newPayload["cfg/bot_buy.cfg"] = []byte("upstream-new-bot-buy\n")
	newEntry, newArchive := installTestArchive(t, csgo, "v1.4.10", newPayload)
	res, err := InstallPatchArchive(csgo, newEntry, &oldEntry, newArchive, nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.BackupCount != 0 || res.BackupDir != "" {
		t.Fatalf("clean update result = %+v", res)
	}
	listing, err := ListPreInstallFileBackups()
	if err != nil {
		t.Fatal(err)
	}
	if listing.Count != 0 {
		t.Fatalf("clean update backups = %+v", listing)
	}
}

func TestInstallPatchArchiveUnknownInstalledTagUsesTargetBaseline(t *testing.T) {
	isolatePreInstallFileBackupConfig(t)
	csgo := writeTestCS2Tree(t)
	writeTestModules(t, csgo)
	tmpRoot := t.TempDir()
	t.Setenv("TMPDIR", tmpRoot)
	t.Setenv("TMP", tmpRoot)
	t.Setenv("TEMP", tmpRoot)

	oldEntry, oldArchive := installTestArchive(t, csgo, "v1.4.9", testInstallPayload())
	if _, err := InstallPatchArchive(csgo, oldEntry, nil, oldArchive, nil); err != nil {
		t.Fatal(err)
	}
	local := []byte("unknown-baseline-local\n")
	if err := os.WriteFile(filepath.Join(csgo, "cfg", "bot_buy.cfg"), local, 0o644); err != nil {
		t.Fatal(err)
	}
	newEntry, newArchive := installTestArchive(t, csgo, "v1.4.10", testInstallPayload())
	res, err := InstallPatchArchive(csgo, newEntry, nil, newArchive, nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.BackupCount != 1 {
		t.Fatalf("backup count = %d, want 1", res.BackupCount)
	}
	entries, err := os.ReadDir(res.BackupDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("backup entries = %d, want 1", len(entries))
	}
	name := entries[0].Name()
	if !strings.Contains(name, "unknown") || !strings.Contains(name, "v1.4.10") {
		t.Fatalf("backup name = %q", name)
	}
	files := readZipFiles(t, filepath.Join(res.BackupDir, name))
	if string(files["cfg/bot_buy.cfg"]) != string(local) {
		t.Fatalf("backup bot_buy = %q", files["cfg/bot_buy.cfg"])
	}
}

func TestInstallPatchArchiveRollbackKeepsBackup(t *testing.T) {
	isolatePreInstallFileBackupConfig(t)
	csgo := writeTestCS2Tree(t)
	writeTestModules(t, csgo)
	tmpRoot := t.TempDir()
	t.Setenv("TMPDIR", tmpRoot)
	t.Setenv("TMP", tmpRoot)
	t.Setenv("TEMP", tmpRoot)

	oldEntry, oldArchive := installTestArchive(t, csgo, "v1.4.9", testInstallPayload())
	if _, err := InstallPatchArchive(csgo, oldEntry, nil, oldArchive, nil); err != nil {
		t.Fatal(err)
	}
	local := []byte("rollback-local\n")
	if err := os.WriteFile(filepath.Join(csgo, "cfg", "bot_buy.cfg"), local, 0o644); err != nil {
		t.Fatal(err)
	}
	newPayload := testInstallPayload()
	newPayload["gameinfo.gi"] = []byte("search\n{\n\tGame\tcsgo\n}\n")
	newPayload["cfg/my_bot_normal_config.cfg"] = []byte("changed\n")
	newEntry, newArchive := installTestArchive(t, csgo, "v1.4.10", newPayload)
	res, err := InstallPatchArchive(csgo, newEntry, &oldEntry, newArchive, nil)
	if err == nil {
		t.Fatal("install succeeded despite settings failure")
	}
	if res.BackupCount != 1 || res.BackupDir == "" {
		t.Fatalf("result after rollback = %+v", res)
	}
	entries, err := os.ReadDir(res.BackupDir)
	if err != nil || len(entries) != 1 {
		t.Fatalf("backup entries = %v, %v", entries, err)
	}
	files := readZipFiles(t, filepath.Join(res.BackupDir, entries[0].Name()))
	if string(files["cfg/bot_buy.cfg"]) != string(local) {
		t.Fatalf("backup bot_buy = %q", files["cfg/bot_buy.cfg"])
	}
	got, err := os.ReadFile(filepath.Join(csgo, "cfg", "bot_buy.cfg"))
	if err != nil || string(got) != string(local) {
		t.Fatalf("bot_buy after rollback = %q, %v", got, err)
	}
}

func TestInstallPatchArchiveBackupFailureAbortsBeforeWrites(t *testing.T) {
	root := isolatePreInstallFileBackupConfig(t)
	csgo := writeTestCS2Tree(t)
	writeTestModules(t, csgo)
	tmpRoot := t.TempDir()
	t.Setenv("TMPDIR", tmpRoot)
	t.Setenv("TMP", tmpRoot)
	t.Setenv("TEMP", tmpRoot)

	oldEntry, oldArchive := installTestArchive(t, csgo, "v1.4.9", testInstallPayload())
	if _, err := InstallPatchArchive(csgo, oldEntry, nil, oldArchive, nil); err != nil {
		t.Fatal(err)
	}
	local := []byte("backup-fail-local\n")
	if err := os.WriteFile(filepath.Join(csgo, "cfg", "bot_buy.cfg"), local, 0o644); err != nil {
		t.Fatal(err)
	}
	parent := filepath.Join(root, "com.cs2botimprover.panel")
	if err := os.MkdirAll(parent, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(parent, "backups"), []byte("block"), 0o644); err != nil {
		t.Fatal(err)
	}
	newPayload := testInstallPayload()
	newPayload["cfg/bot_buy.cfg"] = []byte("new-bot-buy\n")
	newEntry, newArchive := installTestArchive(t, csgo, "v1.4.10", newPayload)
	if _, err := InstallPatchArchive(csgo, newEntry, &oldEntry, newArchive, nil); err == nil {
		t.Fatal("install succeeded despite backup failure")
	}
	got, err := os.ReadFile(filepath.Join(csgo, "cfg", "bot_buy.cfg"))
	if err != nil || string(got) != string(local) {
		t.Fatalf("bot_buy changed on backup failure: %q, %v", got, err)
	}
	if _, err := os.Stat(filepath.Join(csgo, "cfg", "only-new.cfg")); !os.IsNotExist(err) {
		t.Fatalf("new file written on backup failure: %v", err)
	}
}

func TestInstallPatchArchiveRetainsThreeNewestBackups(t *testing.T) {
	isolatePreInstallFileBackupConfig(t)
	csgo := writeTestCS2Tree(t)
	writeTestModules(t, csgo)
	tmpRoot := t.TempDir()
	t.Setenv("TMPDIR", tmpRoot)
	t.Setenv("TMP", tmpRoot)
	t.Setenv("TEMP", tmpRoot)

	oldEntry, oldArchive := installTestArchive(t, csgo, "v1.4.9", testInstallPayload())
	if _, err := InstallPatchArchive(csgo, oldEntry, nil, oldArchive, nil); err != nil {
		t.Fatal(err)
	}
	listing, err := ListPreInstallFileBackups()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(listing.Dir, 0o755); err != nil {
		t.Fatal(err)
	}
	oldNames := []string{
		"pre-install-file-backup-20200101T000000.000000000Z-v1-v2.zip",
		"pre-install-file-backup-20200201T000000.000000000Z-v1-v2.zip",
		"pre-install-file-backup-20200301T000000.000000000Z-v1-v2.zip",
	}
	for _, name := range oldNames {
		if err := os.WriteFile(filepath.Join(listing.Dir, name), []byte("seed"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	keepOther := filepath.Join(listing.Dir, "notes.txt")
	if err := os.WriteFile(keepOther, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	configBackup := filepath.Join(filepath.Dir(listing.Dir), "config-backup.zip")
	if err := os.WriteFile(configBackup, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	local := []byte("retention-local\n")
	if err := os.WriteFile(filepath.Join(csgo, "cfg", "bot_buy.cfg"), local, 0o644); err != nil {
		t.Fatal(err)
	}
	newPayload := testInstallPayload()
	newPayload["cfg/bot_buy.cfg"] = []byte("new-bot-buy\n")
	newEntry, newArchive := installTestArchive(t, csgo, "v1.4.10", newPayload)
	res, err := InstallPatchArchive(csgo, newEntry, &oldEntry, newArchive, nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.BackupCount != 1 {
		t.Fatalf("backup count = %d", res.BackupCount)
	}
	if _, err := os.Stat(filepath.Join(listing.Dir, oldNames[0])); !os.IsNotExist(err) {
		t.Fatalf("oldest backup not removed: %v", err)
	}
	for _, name := range oldNames[1:] {
		if _, err := os.Stat(filepath.Join(listing.Dir, name)); err != nil {
			t.Fatalf("newer backup %s missing: %v", name, err)
		}
	}
	if _, err := os.Stat(keepOther); err != nil {
		t.Fatalf("unrelated upstream file removed: %v", err)
	}
	if _, err := os.Stat(configBackup); err != nil {
		t.Fatalf("config backup removed: %v", err)
	}
	after, err := ListPreInstallFileBackups()
	if err != nil {
		t.Fatal(err)
	}
	if after.Count != 3 || after.Latest == "" || after.Latest == oldNames[1] || after.Latest == oldNames[2] {
		t.Fatalf("listing after retention = %+v", after)
	}
	if after.Dir != listing.Dir {
		t.Fatalf("listing dir = %q, want %q", after.Dir, listing.Dir)
	}
}

func TestInstallPatchArchiveCleanupFailureDoesNotFailInstall(t *testing.T) {
	isolatePreInstallFileBackupConfig(t)
	csgo := writeTestCS2Tree(t)
	writeTestModules(t, csgo)
	tmpRoot := t.TempDir()
	t.Setenv("TMPDIR", tmpRoot)
	t.Setenv("TMP", tmpRoot)
	t.Setenv("TEMP", tmpRoot)

	oldEntry, oldArchive := installTestArchive(t, csgo, "v1.4.9", testInstallPayload())
	if _, err := InstallPatchArchive(csgo, oldEntry, nil, oldArchive, nil); err != nil {
		t.Fatal(err)
	}
	listing, err := ListPreInstallFileBackups()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(listing.Dir, 0o755); err != nil {
		t.Fatal(err)
	}
	stuckDir := filepath.Join(listing.Dir, "pre-install-file-backup-20190101T000000.000000000Z-v1-v2.zip")
	if err := os.MkdirAll(stuckDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stuckDir, "child"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{
		"pre-install-file-backup-20200201T000000.000000000Z-v1-v2.zip",
		"pre-install-file-backup-20200301T000000.000000000Z-v1-v2.zip",
	} {
		if err := os.WriteFile(filepath.Join(listing.Dir, name), []byte("seed"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	local := []byte("cleanup-local\n")
	if err := os.WriteFile(filepath.Join(csgo, "cfg", "bot_buy.cfg"), local, 0o644); err != nil {
		t.Fatal(err)
	}
	newPayload := testInstallPayload()
	newPayload["cfg/bot_buy.cfg"] = []byte("new-bot-buy\n")
	newEntry, newArchive := installTestArchive(t, csgo, "v1.4.10", newPayload)
	res, err := InstallPatchArchive(csgo, newEntry, &oldEntry, newArchive, nil)
	if err != nil {
		t.Fatalf("install failed on cleanup error: %v", err)
	}
	if res.BackupCount != 1 {
		t.Fatalf("backup count = %d", res.BackupCount)
	}
	if _, err := os.Stat(stuckDir); err != nil {
		t.Fatalf("stuck old entry disappeared: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(csgo, "cfg", "bot_buy.cfg"))
	if err != nil || string(got) != "new-bot-buy\n" {
		t.Fatalf("bot_buy after install = %q, %v", got, err)
	}
}
