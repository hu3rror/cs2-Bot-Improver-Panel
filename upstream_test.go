package main

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

type fakeUpstreamService struct {
	catalog               core.Catalog
	catalogErr            error
	fetchFn               func(context.Context) (core.Catalog, error)
	installFn             func(context.Context, string, core.CatalogEntry, *core.CatalogEntry, func(int64, int64)) (core.PatchInstallResult, error)
	catalogCalls          atomic.Int32
	installCalls          atomic.Int32
	installCSGO           string
	installEntry          core.CatalogEntry
	installInstalledEntry *core.CatalogEntry
}

func (f *fakeUpstreamService) Seed() core.Catalog {
	seed, err := core.SeedCatalog()
	if err != nil {
		panic(err)
	}
	return seed
}

func (f *fakeUpstreamService) Load(ctx context.Context) (core.Catalog, core.CatalogLoadResult) {
	f.catalogCalls.Add(1)
	seed := f.Seed()
	var catalog core.Catalog
	var err error
	if f.fetchFn != nil {
		catalog, err = f.fetchFn(ctx)
	} else {
		catalog, err = f.catalog, f.catalogErr
	}
	if err == nil {
		err = core.ValidateCatalog(catalog)
	}
	if err != nil {
		return seed, core.CatalogLoadResult{Kind: core.CatalogFromSeed, Err: err}
	}
	return catalog, core.CatalogLoadResult{Kind: core.CatalogFromRemote}
}

func (f *fakeUpstreamService) InstallUpstreamPatch(ctx context.Context, csgo string, entry core.CatalogEntry, installedEntry *core.CatalogEntry, progress func(int64, int64)) (core.PatchInstallResult, error) {
	f.installCalls.Add(1)
	f.installCSGO = csgo
	f.installEntry = entry
	f.installInstalledEntry = installedEntry
	if f.installFn != nil {
		return f.installFn(ctx, csgo, entry, installedEntry, progress)
	}
	return core.PatchInstallResult{}, nil
}

func upstreamTestPE64(t *testing.T, code []byte) []byte {
	t.Helper()
	const (
		peOff      = 0x80
		rawOffset  = 0x200
		optSize    = 0xF0
		sectionOff = peOff + 4 + 20 + optSize
	)
	data := make([]byte, rawOffset+len(code))
	copy(data[rawOffset:], code)
	data[0], data[1] = 'M', 'Z'
	binary.LittleEndian.PutUint32(data[0x3c:0x40], peOff)
	copy(data[peOff:peOff+4], []byte{'P', 'E', 0, 0})
	coff := peOff + 4
	binary.LittleEndian.PutUint16(data[coff:coff+2], 0x8664)
	binary.LittleEndian.PutUint16(data[coff+2:coff+4], 1)
	binary.LittleEndian.PutUint16(data[coff+16:coff+18], optSize)
	opt := coff + 20
	binary.LittleEndian.PutUint16(data[opt:opt+2], 0x20b)
	sec := sectionOff
	binary.LittleEndian.PutUint32(data[sec+8:sec+12], uint32(len(code)))
	binary.LittleEndian.PutUint32(data[sec+16:sec+20], uint32(len(code)))
	binary.LittleEndian.PutUint32(data[sec+20:sec+24], rawOffset)
	binary.LittleEndian.PutUint32(data[sec+36:sec+40], 0x20000000)
	return data
}

func writeUpstreamTestCS2Tree(t *testing.T, buildID string) string {
	t.Helper()
	root := t.TempDir()
	game := filepath.Join(root, "steamapps", "common", "Counter-Strike Global Offensive", "game")
	csgo := filepath.Join(game, "csgo")
	if err := os.MkdirAll(filepath.Join(csgo, "bin", "win64"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(game, "bin", "win64"), 0o755); err != nil {
		t.Fatal(err)
	}
	manifest := "\"AppState\"\n{\n\t\"appid\"\t\t\"730\"\n\t\"buildid\"\t\t\"" + buildID + "\"\n}\n"
	if err := os.WriteFile(filepath.Join(root, "steamapps", "appmanifest_730.acf"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(csgo, "pak01_dir.vpk"), []byte("vpk"), 0o644); err != nil {
		t.Fatal(err)
	}
	steamInf := "\xef\xbb\xbfClientVersion=2000955\r\nServerVersion=2000955\r\nPatchVersion=1.42.0.2\r\nSourceRevision=11349698\r\n"
	if err := os.WriteFile(filepath.Join(csgo, "steam.inf"), []byte(steamInf), 0o644); err != nil {
		t.Fatal(err)
	}
	code := []byte{0x48, 0x89, 0x54, 0x24, 0x08, 0x90, 0x90}
	if err := os.WriteFile(filepath.Join(csgo, "bin", "win64", "server.dll"), upstreamTestPE64(t, code), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(game, "bin", "win64", "engine2.dll"), upstreamTestPE64(t, []byte{0xAA, 0xBB}), 0o644); err != nil {
		t.Fatal(err)
	}
	return csgo
}

func upstreamTestSHA(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func upstreamTestEntry(t *testing.T, tag, buildID, markerContent string) core.CatalogEntry {
	t.Helper()
	probes := []core.Probe{{
		Name:    "addons/Bot/gamedata/gamedata.json:Sig",
		Module:  "server.dll",
		Pattern: "48 89 54 24 ?",
	}}
	return core.CatalogEntry{
		Tag: tag,
		Asset: core.CatalogAsset{
			Name:   tag + ".zip",
			URL:    "https://example.com/" + tag + ".zip",
			Size:   1,
			SHA256: upstreamTestSHA("archive"),
		},
		Files: []core.CatalogFile{{
			Path:   "addons/marker.dll",
			Size:   int64(len(markerContent)),
			SHA256: upstreamTestSHA(markerContent),
		}},
		Markers: []core.CatalogFile{{
			Path:   "addons/marker.dll",
			Size:   int64(len(markerContent)),
			SHA256: upstreamTestSHA(markerContent),
		}},
		Probes: probes,
		Verification: core.Verification{
			BuildID:        buildID,
			ProbeSetSHA256: core.ProbeSetHash(probes),
		},
	}
}

func upstreamTestCatalog(t *testing.T, entries ...core.CatalogEntry) core.Catalog {
	t.Helper()
	c := core.Catalog{Version: core.CatalogVersion, Entries: entries}
	if err := core.ValidateCatalog(c); err != nil {
		t.Fatalf("invalid test catalog: %v", err)
	}
	return c
}

func writeMarker(t *testing.T, csgo, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(csgo, "addons"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(csgo, "addons", "marker.dll"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func upstreamTestApp(t *testing.T, updates *fakeUpdateService, svc *fakeUpstreamService, csgo string) (*App, *ui.Tester) {
	t.Helper()
	cfg := core.DefaultConfig()
	cfg.FirstRunDone = true
	cfg.Language = "english"
	cfg.CSGOPath = csgo
	a := newApp(filepath.Join(t.TempDir(), "config.json"), cfg)
	a.updates = updates
	a.catalogSource = svc
	a.upstreams = svc
	a.refresh(true)
	tt := ui.NewTester(a.view, 980, 1200)
	tt.Frame()
	return a, tt
}

func loadUpstreamCatalog(t *testing.T, a *App, q *uiQueue, svc *fakeUpstreamService) {
	t.Helper()
	a.checkUpdatesOnce()
	waitFor(t, "upstream catalog UI update", func() bool {
		return svc.catalogCalls.Load() == 1 && q.pending() >= 1
	})
	q.drain()
}

func TestUpstreamInstallActionUsesExplicitUpstreamService(t *testing.T) {
	csgo := writeUpstreamTestCS2Tree(t, "27459479")
	entry := upstreamTestEntry(t, "v1.4.10", "27459479", "marker-v1")
	updater := &fakeUpdateService{upstreamTag: "v1.4.10"}
	installer := &fakeUpstreamService{
		catalog: upstreamTestCatalog(t, entry),
	}
	a, tt := upstreamTestApp(t, updater, installer, csgo)

	q := queueUpdates(a)
	loadUpstreamCatalog(t, a, q, installer)
	showSettingsPage(t, a, tt)
	if _, ok := tt.AccessByRole(ui.RoleButton, a.Tf("upstream.install", map[string]string{"tag": "v1.4.10"})); !ok {
		t.Fatalf("install action missing with explicit upstream service: %v", tt.AccessAll())
	}
	catalogOnly := &fakeUpstreamService{catalog: upstreamTestCatalog(t, entry)}
	without, tt2 := upstreamTestApp(t, &fakeUpdateService{upstreamTag: "v1.4.10"}, catalogOnly, csgo)
	without.upstreams = nil
	without.refresh(true)
	loadUpstreamCatalog(t, without, queueUpdates(without), catalogOnly)
	showSettingsPage(t, without, tt2)
	if _, ok := tt2.AccessByRole(ui.RoleButton, without.Tf("upstream.install", map[string]string{"tag": "v1.4.10"})); ok {
		t.Fatalf("install action shown without upstream service: %v", tt2.AccessAll())
	}
}

func TestUpstreamInstallUsesExplicitUpstreamService(t *testing.T) {
	csgo := writeUpstreamTestCS2Tree(t, "27459479")
	entry := upstreamTestEntry(t, "v1.4.10", "27459479", "marker-v1")
	started := make(chan struct{})
	installer := &fakeUpstreamService{
		catalog: upstreamTestCatalog(t, entry),
	}
	installer.installFn = func(context.Context, string, core.CatalogEntry, *core.CatalogEntry, func(int64, int64)) (core.PatchInstallResult, error) {
		close(started)
		return core.PatchInstallResult{}, nil
	}
	a, tt := upstreamTestApp(t, &fakeUpdateService{upstreamTag: "v1.4.10"}, installer, csgo)

	q := queueUpdates(a)
	loadUpstreamCatalog(t, a, q, installer)
	showSettingsPage(t, a, tt)
	if err := tt.Click(a.Tf("upstream.install", map[string]string{"tag": "v1.4.10"})); err != nil {
		t.Fatalf("click install: %v", err)
	}
	tt.Frame()
	if err := tt.Click(a.T("upstream.confirmButton")); err != nil {
		t.Fatalf("click confirm: %v", err)
	}
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("install did not reach explicit upstream service")
	}
	waitFor(t, "install completion UI", func() bool { return q.pending() > 0 })
	q.drain()
	tt.Frame()
	if !tt.HasText(a.Tf("upstream.success", map[string]string{"tag": "v1.4.10"})) {
		t.Fatalf("success notice missing: %v", tt.Texts())
	}
}

func TestUpstreamCatalogFailureKeepsSeedAndRejectsInvalidRemote(t *testing.T) {
	csgo := writeUpstreamTestCS2Tree(t, "27459479")
	entry := upstreamTestEntry(t, "v9.9.9", "27459479", "marker-v999")
	invalid := core.Catalog{Version: core.CatalogVersion, Entries: []core.CatalogEntry{entry, entry}}
	updates := &fakeUpdateService{upstreamTag: "v9.9.9"}
	svc := &fakeUpstreamService{fetchFn: func(context.Context) (core.Catalog, error) {
		return invalid, nil
	}}
	a, tt := upstreamTestApp(t, updates, svc, csgo)
	q := queueUpdates(a)
	loadUpstreamCatalog(t, a, q, svc)
	showSettingsPage(t, a, tt)
	if tt.HasText(a.Tf("upstream.verified", map[string]string{"tag": "v9.9.9"})) || tt.HasText(a.Tf("upstream.install", map[string]string{"tag": "v9.9.9"})) {
		t.Fatalf("invalid remote catalog enabled install: %v", tt.Texts())
	}
	if !tt.HasText(a.T("upstream.noVerified")) {
		t.Fatalf("missing no-verified state: %v", tt.Texts())
	}

	failSvc := &fakeUpstreamService{fetchFn: func(context.Context) (core.Catalog, error) {
		return core.Catalog{}, errors.New("offline")
	}}
	a2, tt2 := upstreamTestApp(t, &fakeUpdateService{}, failSvc, csgo)
	q2 := queueUpdates(a2)
	loadUpstreamCatalog(t, a2, q2, failSvc)
	showSettingsPage(t, a2, tt2)
	if !tt2.HasText(a2.T("upstream.notInstalled")) {
		t.Fatalf("fallback seed state missing after fetch failure: %v", tt2.Texts())
	}
}

func TestUpstreamPatchStatesAndActionVisibility(t *testing.T) {
	t.Run("not installed install action", func(t *testing.T) {
		csgo := writeUpstreamTestCS2Tree(t, "27459479")
		entry := upstreamTestEntry(t, "v1.4.10", "27459479", "marker-v1")
		updates := &fakeUpdateService{upstreamTag: "v1.4.10"}
		svc := &fakeUpstreamService{catalog: upstreamTestCatalog(t, entry)}
		a, tt := upstreamTestApp(t, updates, svc, csgo)
		q := queueUpdates(a)
		loadUpstreamCatalog(t, a, q, svc)
		showSettingsPage(t, a, tt)
		if !tt.HasText(a.T("upstream.notInstalled")) {
			t.Fatalf("not-installed state missing: %v", tt.Texts())
		}
		if !tt.HasText(a.Tf("upstream.verified", map[string]string{"tag": "v1.4.10"})) {
			t.Fatalf("verified state missing: %v", tt.Texts())
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, a.Tf("upstream.install", map[string]string{"tag": "v1.4.10"})); !ok {
			t.Fatalf("install action missing: %v", tt.AccessAll())
		}
	})

	t.Run("installed same tag hides action", func(t *testing.T) {
		csgo := writeUpstreamTestCS2Tree(t, "27459479")
		entry := upstreamTestEntry(t, "v1.4.10", "27459479", "marker-v1")
		writeMarker(t, csgo, "marker-v1")
		updates := &fakeUpdateService{upstreamTag: "v1.4.10"}
		svc := &fakeUpstreamService{catalog: upstreamTestCatalog(t, entry)}
		a, tt := upstreamTestApp(t, updates, svc, csgo)
		q := queueUpdates(a)
		loadUpstreamCatalog(t, a, q, svc)
		showSettingsPage(t, a, tt)
		if !tt.HasText(a.Tf("upstream.installed", map[string]string{"tag": "v1.4.10"})) {
			t.Fatalf("installed state missing: %v", tt.Texts())
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, a.Tf("upstream.install", map[string]string{"tag": "v1.4.10"})); ok {
			t.Fatalf("install action shown for installed tag: %v", tt.AccessAll())
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, a.Tf("upstream.update", map[string]string{"tag": "v1.4.10"})); ok {
			t.Fatalf("update action shown for installed tag: %v", tt.AccessAll())
		}
	})

	t.Run("unknown installed state", func(t *testing.T) {
		csgo := writeUpstreamTestCS2Tree(t, "27459479")
		entry := upstreamTestEntry(t, "v1.4.10", "27459479", "marker-v1")
		writeMarker(t, csgo, "different")
		updates := &fakeUpdateService{upstreamTag: "v1.4.10"}
		svc := &fakeUpstreamService{catalog: upstreamTestCatalog(t, entry)}
		a, tt := upstreamTestApp(t, updates, svc, csgo)
		q := queueUpdates(a)
		loadUpstreamCatalog(t, a, q, svc)
		showSettingsPage(t, a, tt)
		if !tt.HasText(a.T("upstream.unknownInstalled")) {
			t.Fatalf("unknown installed state missing: %v", tt.Texts())
		}
	})

	t.Run("newer verified entry shows update", func(t *testing.T) {
		csgo := writeUpstreamTestCS2Tree(t, "27459479")
		oldEntry := upstreamTestEntry(t, "v1.4.10", "27459479", "marker-v1")
		newEntry := upstreamTestEntry(t, "v1.4.11", "27459479", "marker-v2")
		writeMarker(t, csgo, "marker-v1")
		updates := &fakeUpdateService{upstreamTag: "v1.4.11"}
		svc := &fakeUpstreamService{catalog: upstreamTestCatalog(t, newEntry, oldEntry)}
		a, tt := upstreamTestApp(t, updates, svc, csgo)
		q := queueUpdates(a)
		loadUpstreamCatalog(t, a, q, svc)
		showSettingsPage(t, a, tt)
		if !tt.HasText(a.Tf("upstream.installed", map[string]string{"tag": "v1.4.10"})) {
			t.Fatalf("installed old tag missing: %v", tt.Texts())
		}
		if !tt.HasText(a.Tf("upstream.verified", map[string]string{"tag": "v1.4.11"})) {
			t.Fatalf("verified newest tag missing: %v", tt.Texts())
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, a.Tf("upstream.update", map[string]string{"tag": "v1.4.11"})); !ok {
			t.Fatalf("update action missing: %v", tt.AccessAll())
		}
	})

	t.Run("unverified newer release keeps link without install", func(t *testing.T) {
		csgo := writeUpstreamTestCS2Tree(t, "27459479")
		entry := upstreamTestEntry(t, "v1.4.10", "999", "marker-v1")
		updates := &fakeUpdateService{upstreamTag: "v1.4.99"}
		svc := &fakeUpstreamService{catalog: upstreamTestCatalog(t, entry)}
		a, tt := upstreamTestApp(t, updates, svc, csgo)
		q := queueUpdates(a)
		loadUpstreamCatalog(t, a, q, svc)
		showSettingsPage(t, a, tt)
		if !tt.HasText(a.T("upstream.noVerified")) {
			t.Fatalf("no-verified state missing: %v", tt.Texts())
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, a.T("updates.open")); !ok {
			t.Fatalf("release link missing for unverified newer release: %v", tt.AccessAll())
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, a.Tf("upstream.install", map[string]string{"tag": "v1.4.99"})); ok {
			t.Fatalf("install action shown for unverified release: %v", tt.AccessAll())
		}
	})

	t.Run("verified key requires build metadata match", func(t *testing.T) {
		csgo := writeUpstreamTestCS2Tree(t, "27459479")
		entry := upstreamTestEntry(t, "v1.4.10", "12345", "marker-v1")
		updates := &fakeUpdateService{upstreamTag: "v1.4.10"}
		svc := &fakeUpstreamService{catalog: upstreamTestCatalog(t, entry)}
		a, tt := upstreamTestApp(t, updates, svc, csgo)
		q := queueUpdates(a)
		loadUpstreamCatalog(t, a, q, svc)
		showSettingsPage(t, a, tt)
		if !tt.HasText(a.T("upstream.noVerified")) {
			t.Fatalf("build mismatch should show no verified state: %v", tt.Texts())
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, a.Tf("upstream.install", map[string]string{"tag": "v1.4.10"})); ok {
			t.Fatalf("install action shown for build mismatch: %v", tt.AccessAll())
		}
	})
}

func TestUpstreamPatchInstallConfirmationProgressSuccessAndRefresh(t *testing.T) {
	csgo := writeUpstreamTestCS2Tree(t, "27459479")
	entry := upstreamTestEntry(t, "v1.4.10", "27459479", "marker-v1")
	started := make(chan struct{})
	release := make(chan struct{})
	updates := &fakeUpdateService{update: &panelUpdate{Version: "0.3.1", Notes: "Panel notes"}, upstreamTag: "v1.4.10"}
	svc := &fakeUpstreamService{catalog: upstreamTestCatalog(t, entry)}
	svc.installFn = func(_ context.Context, csgo string, got core.CatalogEntry, _ *core.CatalogEntry, progress func(int64, int64)) (core.PatchInstallResult, error) {
		if got.Tag != "v1.4.10" {
			t.Fatalf("installed tag = %q", got.Tag)
		}
		progress(50, 100)
		writeMarker(t, csgo, "marker-v1")
		close(started)
		<-release
		return core.PatchInstallResult{}, nil
	}
	a, tt := upstreamTestApp(t, updates, svc, csgo)
	q := queueUpdates(a)
	loadUpstreamCatalog(t, a, q, svc)
	showSettingsPage(t, a, tt)
	installLabel := a.Tf("upstream.install", map[string]string{"tag": "v1.4.10"})
	if err := tt.Click(installLabel); err != nil {
		t.Fatalf("click install: %v", err)
	}
	tt.Frame()
	if !tt.HasText(a.Tf("upstream.confirmInstall", map[string]string{"tag": "v1.4.10"})) {
		t.Fatalf("confirmation title missing: %v", tt.Texts())
	}
	if !tt.HasText(a.T("upstream.confirmRequirement")) {
		t.Fatalf("confirmation requirement missing: %v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, a.T("upstream.confirmButton")); !ok {
		t.Fatalf("confirm button missing: %v", tt.AccessAll())
	}
	if svc.installCalls.Load() != 0 {
		t.Fatal("install started before confirmation")
	}
	if err := tt.Click(a.T("upstream.confirmButton")); err != nil {
		t.Fatalf("click confirm: %v", err)
	}
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("install did not start")
	}
	q.drain()
	tt.Frame()
	if !tt.HasText(a.T("upstream.progress")) {
		t.Fatalf("progress text missing: %v", tt.Texts())
	}
	info, ok := tt.AccessByRole(ui.RoleProgress, a.T("upstream.progress"))
	if !ok {
		t.Fatalf("progress bar missing: %v", tt.AccessAll())
	}
	if math.Abs(info.Now-0.5) > 0.001 {
		t.Fatalf("progress = %v, want 0.5", info.Now)
	}
	close(release)
	waitFor(t, "upstream install finish", func() bool {
		return q.pending() > 0
	})
	q.drain()
	tt.Frame()
	if svc.installCalls.Load() != 1 || svc.installCSGO != csgo || svc.installEntry.Tag != "v1.4.10" {
		t.Fatalf("install call = %d csgo=%q entry=%q", svc.installCalls.Load(), svc.installCSGO, svc.installEntry.Tag)
	}
	if !tt.HasText(a.Tf("upstream.success", map[string]string{"tag": "v1.4.10"})) {
		t.Fatalf("success notice missing: %v", tt.Texts())
	}
	if !tt.HasText(a.Tf("upstream.installed", map[string]string{"tag": "v1.4.10"})) {
		t.Fatalf("installed state not refreshed: %v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, installLabel); ok {
		t.Fatalf("install action stayed after success: %v", tt.AccessAll())
	}
	if tt.HasText(a.T("upstream.confirmRequirement")) {
		t.Fatalf("confirmation dialog stayed open: %v", tt.Texts())
	}
	if !tt.HasText("Update v0.3.1") || updates.checkCalls.Load() != 1 {
		t.Fatalf("panel update behavior changed: %v calls=%d", tt.Texts(), updates.checkCalls.Load())
	}
}

func TestUpstreamPatchInstallFailureShowsLocalizedNoticeWithoutDetail(t *testing.T) {
	csgo := writeUpstreamTestCS2Tree(t, "27459479")
	entry := upstreamTestEntry(t, "v1.4.11", "27459479", "marker-v2")
	writeMarker(t, csgo, "marker-v1")
	oldEntry := upstreamTestEntry(t, "v1.4.10", "27459479", "marker-v1")
	updates := &fakeUpdateService{upstreamTag: "v1.4.11"}
	svc := &fakeUpstreamService{
		catalog: upstreamTestCatalog(t, entry, oldEntry),
		installFn: func(context.Context, string, core.CatalogEntry, *core.CatalogEntry, func(int64, int64)) (core.PatchInstallResult, error) {
			return core.PatchInstallResult{}, errors.New("secret /internal/path")
		},
	}
	a, tt := upstreamTestApp(t, updates, svc, csgo)
	q := queueUpdates(a)
	loadUpstreamCatalog(t, a, q, svc)
	showSettingsPage(t, a, tt)
	updateLabel := a.Tf("upstream.update", map[string]string{"tag": "v1.4.11"})
	if err := tt.Click(updateLabel); err != nil {
		t.Fatalf("click update: %v", err)
	}
	tt.Frame()
	if !tt.HasText(a.Tf("upstream.confirmUpdate", map[string]string{"tag": "v1.4.11"})) {
		t.Fatalf("update confirmation title missing: %v", tt.Texts())
	}
	if err := tt.Click(a.T("upstream.confirmButton")); err != nil {
		t.Fatalf("click confirm: %v", err)
	}
	waitFor(t, "upstream install failure UI", func() bool {
		return q.pending() > 0
	})
	q.drain()
	tt.Frame()
	if !tt.HasText(a.T("upstream.failed")) {
		t.Fatalf("localized failure notice missing: %v", tt.Texts())
	}
	if tt.HasText("secret /internal/path") {
		t.Fatalf("raw error leaked to UI: %v", tt.Texts())
	}
	if tt.HasText(a.T("upstream.confirmRequirement")) {
		t.Fatalf("confirmation dialog stayed open after failure: %v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, updateLabel); !ok {
		t.Fatalf("update action missing after failure: %v", tt.AccessAll())
	}
}

func TestUpstreamPatchButtonsLocalized(t *testing.T) {
	csgo := writeUpstreamTestCS2Tree(t, "27459479")
	entry := upstreamTestEntry(t, "v1.4.10", "27459479", "marker-v1")
	updates := &fakeUpdateService{upstreamTag: "v1.4.10"}
	svc := &fakeUpstreamService{catalog: upstreamTestCatalog(t, entry)}
	cfg := core.DefaultConfig()
	cfg.FirstRunDone = true
	cfg.Language = "schinese"
	cfg.CSGOPath = csgo
	a := newApp(filepath.Join(t.TempDir(), "config.json"), cfg)
	a.updates = updates
	a.catalogSource = svc
	a.upstreams = svc
	a.refresh(true)
	q := queueUpdates(a)
	tt := ui.NewTester(a.view, 980, 1200)
	tt.Frame()
	a.checkUpdatesOnce()
	waitFor(t, "chinese catalog update", func() bool {
		return svc.catalogCalls.Load() == 1 && q.pending() > 0
	})
	q.drain()
	showSettingsPage(t, a, tt)
	installLabel := a.Tf("upstream.install", map[string]string{"tag": "v1.4.10"})
	if strings.TrimSpace(installLabel) == "" {
		t.Fatal("empty localized install label")
	}
	if !tt.HasText(installLabel) {
		t.Fatalf("localized install label %q missing: %v", installLabel, tt.Texts())
	}
}

func isolateUpstreamBackupDir(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	t.Setenv("HOME", root)
	t.Setenv("USERPROFILE", root)
	t.Setenv("XDG_CONFIG_HOME", root)
	t.Setenv("APPDATA", root)
	t.Setenv("LOCALAPPDATA", root)
	listing, err := core.ListPreInstallFileBackups()
	if err != nil {
		t.Fatal(err)
	}
	return listing.Dir
}

func TestUpstreamPatchInstallPassesInstalledEntryAndBackupNotice(t *testing.T) {
	backupDir := isolateUpstreamBackupDir(t)
	csgo := writeUpstreamTestCS2Tree(t, "27459479")
	oldEntry := upstreamTestEntry(t, "v1.4.10", "27459479", "marker-v1")
	newEntry := upstreamTestEntry(t, "v1.4.11", "27459479", "marker-v2")
	writeMarker(t, csgo, "marker-v1")
	archiveName := "pre-install-file-backup-20250101T000000.000000000Z-v1.4.10-v1.4.11.zip"
	updates := &fakeUpdateService{upstreamTag: "v1.4.11"}
	svc := &fakeUpstreamService{catalog: upstreamTestCatalog(t, newEntry, oldEntry)}
	svc.installFn = func(_ context.Context, csgo string, got core.CatalogEntry, installed *core.CatalogEntry, _ func(int64, int64)) (core.PatchInstallResult, error) {
		if got.Tag != "v1.4.11" {
			t.Fatalf("installed tag = %q", got.Tag)
		}
		if installed == nil || installed.Tag != "v1.4.10" {
			t.Fatalf("installed entry = %+v", installed)
		}
		if err := os.MkdirAll(backupDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(backupDir, archiveName), []byte("archive"), 0o644); err != nil {
			t.Fatal(err)
		}
		writeMarker(t, csgo, "marker-v2")
		return core.PatchInstallResult{BackupCount: 2, BackupDir: backupDir}, nil
	}
	a, tt := upstreamTestApp(t, updates, svc, csgo)
	q := queueUpdates(a)
	loadUpstreamCatalog(t, a, q, svc)
	showSettingsPage(t, a, tt)
	if !tt.HasText(a.T("settings.preInstallFileBackupsEmpty")) {
		t.Fatalf("empty backup state missing: %v", tt.Texts())
	}
	if info, ok := tt.AccessByRole(ui.RoleButton, a.T("settings.preInstallFileBackupsOpen")); !ok || !info.Disabled {
		t.Fatalf("open backup button not disabled when empty: ok=%v info=%+v", ok, info)
	}
	updateLabel := a.Tf("upstream.update", map[string]string{"tag": "v1.4.11"})
	if err := tt.Click(updateLabel); err != nil {
		t.Fatalf("click update: %v", err)
	}
	tt.Frame()
	if err := tt.Click(a.T("upstream.confirmButton")); err != nil {
		t.Fatalf("click confirm: %v", err)
	}
	waitFor(t, "upstream backup install finish", func() bool { return q.pending() > 0 })
	q.drain()
	if svc.installInstalledEntry == nil || svc.installInstalledEntry.Tag != "v1.4.10" {
		t.Fatalf("service installed entry = %+v", svc.installInstalledEntry)
	}
	notice := a.Tf("upstream.successPreInstallFileBackup", map[string]string{
		"tag":   "v1.4.11",
		"count": "2",
		"dir":   backupDir,
	})
	tt.Frame()
	if !tt.HasText(notice) {
		t.Fatalf("backup success notice missing: %v", tt.Texts())
	}
	if listing := a.preInstallFileBackups.Peek(); listing.Count != 1 || listing.Latest != archiveName || listing.Dir != backupDir {
		t.Fatalf("refreshed backups = %+v", listing)
	}
	if !tt.HasText(a.Tf("settings.preInstallFileBackupsCount", map[string]string{"count": "1"})) ||
		!tt.HasText(a.Tf("settings.preInstallFileBackupsLatest", map[string]string{"name": archiveName})) {
		t.Fatalf("backup settings missing: %v", tt.Texts())
	}
	if info, ok := tt.AccessByRole(ui.RoleButton, a.T("settings.preInstallFileBackupsOpen")); !ok || info.Disabled {
		t.Fatalf("open backup button not enabled after backup: ok=%v info=%+v", ok, info)
	}
}

func TestUpstreamPatchInstallPassesNilInstalledEntryWithoutBackup(t *testing.T) {
	for _, tc := range []struct {
		name     string
		marker   string
		action   string
		oldEntry bool
	}{
		{name: "not installed install", action: "install"},
		{name: "unknown installed install", marker: "different", action: "install"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			isolateUpstreamBackupDir(t)
			csgo := writeUpstreamTestCS2Tree(t, "27459479")
			entry := upstreamTestEntry(t, "v1.4.10", "27459479", "marker-v1")
			if tc.marker != "" {
				writeMarker(t, csgo, tc.marker)
			}
			updates := &fakeUpdateService{upstreamTag: "v1.4.10"}
			svc := &fakeUpstreamService{catalog: upstreamTestCatalog(t, entry)}
			svc.installFn = func(_ context.Context, csgo string, got core.CatalogEntry, installed *core.CatalogEntry, _ func(int64, int64)) (core.PatchInstallResult, error) {
				if installed != nil {
					t.Fatalf("installed entry = %+v, want nil", installed)
				}
				writeMarker(t, csgo, "marker-v1")
				return core.PatchInstallResult{}, nil
			}
			a, tt := upstreamTestApp(t, updates, svc, csgo)
			q := queueUpdates(a)
			loadUpstreamCatalog(t, a, q, svc)
			showSettingsPage(t, a, tt)
			label := a.Tf("upstream.install", map[string]string{"tag": "v1.4.10"})
			if err := tt.Click(label); err != nil {
				t.Fatalf("click install: %v", err)
			}
			tt.Frame()
			if err := tt.Click(a.T("upstream.confirmButton")); err != nil {
				t.Fatalf("click confirm: %v", err)
			}
			waitFor(t, "upstream install without backup finish", func() bool { return q.pending() > 0 })
			q.drain()
			tt.Frame()
			if !tt.HasText(a.Tf("upstream.success", map[string]string{"tag": "v1.4.10"})) {
				t.Fatalf("plain success notice missing: %v", tt.Texts())
			}
			if !tt.HasText(a.T("settings.preInstallFileBackupsEmpty")) || !tt.HasText(a.Tf("settings.preInstallFileBackupsCount", map[string]string{"count": "0"})) {
				t.Fatalf("empty backup state missing: %v", tt.Texts())
			}
			if info, ok := tt.AccessByRole(ui.RoleButton, a.T("settings.preInstallFileBackupsOpen")); !ok || !info.Disabled {
				t.Fatalf("open backup button not disabled: ok=%v info=%+v", ok, info)
			}
		})
	}
}

func TestSettingsRefreshesPreInstallFileBackupsOnRender(t *testing.T) {
	backupDir := isolateUpstreamBackupDir(t)
	csgo := writeUpstreamTestCS2Tree(t, "27459479")
	entry := upstreamTestEntry(t, "v1.4.10", "27459479", "marker-v1")
	svc := &fakeUpstreamService{catalog: upstreamTestCatalog(t, entry)}
	a, tt := upstreamTestApp(t, &fakeUpdateService{upstreamTag: "v1.4.10"}, svc, csgo)
	showSettingsPage(t, a, tt)
	if !tt.HasText(a.T("settings.preInstallFileBackupsEmpty")) {
		t.Fatalf("empty backup state missing: %v", tt.Texts())
	}
	archiveName := "pre-install-file-backup-20250202T000000.000000000Z-unknown-v1.4.10.zip"
	if err := os.MkdirAll(backupDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(backupDir, archiveName), []byte("archive"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click(a.T("nav.overview")); err != nil {
		t.Fatalf("click Overview: %v", err)
	}
	showSettingsPage(t, a, tt)
	if !tt.HasText(a.Tf("settings.preInstallFileBackupsCount", map[string]string{"count": "1"})) ||
		!tt.HasText(a.Tf("settings.preInstallFileBackupsLatest", map[string]string{"name": archiveName})) {
		t.Fatalf("rendered backups missing: %v", tt.Texts())
	}
	if info, ok := tt.AccessByRole(ui.RoleButton, a.T("settings.preInstallFileBackupsOpen")); !ok || info.Disabled {
		t.Fatalf("open backup button not enabled: ok=%v info=%+v", ok, info)
	}
}
