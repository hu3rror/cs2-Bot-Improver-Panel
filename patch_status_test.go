package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

var (
	statusMuted   = [][3]uint8{{113, 113, 122}, {161, 161, 170}}
	statusGreen   = [][3]uint8{{22, 163, 74}, {34, 197, 94}}
	statusDanger  = [][3]uint8{{220, 38, 38}, {239, 68, 68}}
	statusWarning = [][3]uint8{{217, 119, 6}, {245, 158, 11}}
)

func patchStatusLabel(a *App, state string) string {
	return a.Tf("st.patchLabel", map[string]string{"state": state})
}

func patchButtonInfo(t *testing.T, tt *ui.Tester, a *App, state string) ui.AccessInfo {
	t.Helper()
	label := patchStatusLabel(a, state)
	info, ok := tt.AccessByRole(ui.RoleButton, label)
	if !ok {
		for _, candidate := range tt.AccessAll() {
			if candidate.Role == ui.RoleButton && candidate.Name == label {
				return candidate
			}
		}
		t.Fatalf("patch button %q missing: %v", label, tt.AccessAll())
	}
	return info
}

func statusLabelBounds(t *testing.T, tt *ui.Tester, name string) ui.Rect {
	t.Helper()
	var found ui.Rect
	count := 0
	for _, info := range tt.AccessAll() {
		if info.Role == ui.RoleText && info.Name == name {
			found = info.Bounds
			count++
		}
	}
	if count != 1 {
		t.Fatalf("%q label count = %d texts=%v", name, count, tt.Texts())
	}
	return found
}

func patchDotRect(label ui.Rect) ui.Rect {
	return ui.Rect{X: label.X + 1, Y: label.Center().Y - 6, W: 18, H: 12}
}

func hasAnyColorInRect(tt *ui.Tester, r ui.Rect, colors [][3]uint8) bool {
	for _, color := range colors {
		if hasColorInRect(tt, r, color) {
			return true
		}
	}
	return false
}

func requirePatchDotColor(t *testing.T, tt *ui.Tester, label ui.Rect, want [][3]uint8, name string) {
	t.Helper()
	r := patchDotRect(label)
	if !hasAnyColorInRect(tt, r, want) {
		t.Fatalf("%s patch dot color missing in %+v", name, r)
	}
	if hasAnyColorInRect(tt, r, statusWarning) {
		t.Fatalf("%s patch dot must not be yellow in %+v", name, r)
	}
}

func loadPatchCatalogApp(t *testing.T, csgo string, entries ...core.CatalogEntry) (*App, *ui.Tester, *uiQueue, *fakeUpstreamService) {
	t.Helper()
	updates := &fakeUpdateService{}
	svc := &fakeUpstreamService{catalog: upstreamTestCatalog(t, entries...), latestTag: entries[0].Tag}
	a, tt := upstreamTestApp(t, updates, svc, csgo)
	q := queueUpdates(a)
	loadUpstreamCatalog(t, a, q, svc)
	tt.Resize(1280, 700)
	tt.Frame()
	return a, tt, q, svc
}

func openPatchDetails(t *testing.T, tt *ui.Tester, a *App, state string) ui.AccessInfo {
	t.Helper()
	info := patchButtonInfo(t, tt, a, state)
	if info.Description != "" || !strings.Contains(info.Name, "check details") {
		t.Fatalf("patch button description = %q, name = %q", info.Description, info.Name)
	}
	if err := tt.Click(info.Name); err != nil {
		t.Fatalf("click patch status %q: %v", state, err)
	}
	tt.Frame()
	if !tt.HasText(a.T("patch.title")) {
		t.Fatalf("patch details dialog missing: %v", tt.Texts())
	}
	return info
}

func closePatchDetails(t *testing.T, tt *ui.Tester, a *App) {
	t.Helper()
	if err := tt.Click(a.T("common.ok")); err != nil {
		t.Fatalf("close patch details: %v", err)
	}
	tt.Frame()
	if tt.HasText(a.T("patch.title")) {
		t.Fatalf("patch details dialog stayed open: %v", tt.Texts())
	}
}

func TestStatusBarPatchItemCompositionAndFilesCount(t *testing.T) {
	requireIsolatedSteam(t)
	csgo := writeUpstreamTestCS2Tree(t, "27459479")
	entry := upstreamTestEntry(t, "v1.4.10", "27459479", "marker-v1")
	a, tt, _, _ := loadPatchCatalogApp(t, csgo, entry)

	a.files.Set(core.FilesReport{OK: true, Total: 1, Present: 1})
	tt.Frame()
	cs2 := statusLabelBounds(t, tt, a.T("st.cs2"))
	files := statusLabelBounds(t, tt, a.T("st.files"))
	patch := patchButtonInfo(t, tt, a, "Not installed").Bounds
	if !(cs2.X < files.X && files.X < patch.X) {
		t.Fatalf("status order is not CS2, Files, Patch: cs2=%+v files=%+v patch=%+v", cs2, files, patch)
	}

	a.files.Set(core.FilesReport{OK: true, Total: 43, Present: 43})
	tt.Frame()
	if !tt.HasText("43/43 present") {
		t.Fatalf("all-present count missing: %v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, a.T("st.viewMissing")); ok {
		t.Fatalf("files item must not be a button when all present: %v", tt.AccessAll())
	}

	a.files.Set(core.FilesReport{Total: 5, Present: 2, Missing: []string{"a", "b", "c"}})
	tt.Frame()
	if !tt.HasText("3 not found") {
		t.Fatalf("missing count missing: %v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, a.T("st.viewMissing")); !ok {
		t.Fatalf("missing files item is not a button: %v", tt.AccessAll())
	}
}

func TestPatchStatusNotInstalledAndDetails(t *testing.T) {
	requireIsolatedSteam(t)
	csgo := writeUpstreamTestCS2Tree(t, "27459479")
	entry := upstreamTestEntry(t, "v1.4.10", "27459479", "marker-v1")
	a, tt, _, svc := loadPatchCatalogApp(t, csgo, entry)
	if svc.catalogCalls.Load() != 1 || svc.latestCalls.Load() != 1 {
		t.Fatalf("service calls catalog=%d latest=%d", svc.catalogCalls.Load(), svc.latestCalls.Load())
	}

	label := patchButtonInfo(t, tt, a, "Not installed").Bounds
	requirePatchDotColor(t, tt, label, statusMuted, "not installed")
	if !tt.HasText("Not installed") {
		t.Fatalf("not installed value missing: %v", tt.Texts())
	}
	openPatchDetails(t, tt, a, "Not installed")
	if !tt.HasText("Installed Upstream patch: Not installed") {
		t.Fatalf("not installed detail missing: %v", tt.Texts())
	}
	if !tt.HasText("CS2 build ID: 27459479") {
		t.Fatalf("build ID detail missing: %v", tt.Texts())
	}
	if !tt.HasText("Build metadata match: Not matched") {
		t.Fatalf("metadata mismatch detail missing: %v", tt.Texts())
	}
	if !tt.HasText("Probes: 0/0 passed") {
		t.Fatalf("probe count missing: %v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Install v1.4.10"); !ok {
		t.Fatalf("install action missing for verified available patch: %v", tt.AccessAll())
	}
	closePatchDetails(t, tt, a)
	if svc.inspectCalls.Load() == 0 || svc.inspectCSGO != csgo || len(svc.inspectCatalog.Entries) != 1 || svc.inspectCatalog.Entries[0].Tag != "v1.4.10" {
		t.Fatalf("inspect calls=%d csgo=%q catalog=%+v", svc.inspectCalls.Load(), svc.inspectCSGO, svc.inspectCatalog)
	}
}

func TestPatchStatusVerifiedAndUpdateAction(t *testing.T) {
	requireIsolatedSteam(t)
	csgo := writeUpstreamTestCS2Tree(t, "27459479")
	oldEntry := upstreamTestEntry(t, "v1.4.10", "27459479", "marker-old")
	newEntry := upstreamTestEntry(t, "v1.4.11", "27459479", "marker-new")
	oldEntry.Probes = []core.Probe{
		{Name: "addons/test:FirstSig", Module: "server.dll", Pattern: "48 89 54 24 ?"},
		{Name: "addons/test:SecondSig", Module: "server.dll", Pattern: "48 89 54 24 ?"},
	}
	oldEntry.Verification.ProbeSetSHA256 = core.ProbeSetHash(oldEntry.Probes)
	writeMarker(t, csgo, "marker-old")
	a, tt, _, _ := loadPatchCatalogApp(t, csgo, newEntry, oldEntry)

	label := patchButtonInfo(t, tt, a, "Verified").Bounds
	requirePatchDotColor(t, tt, label, statusGreen, "verified")
	if !tt.HasText("Verified") {
		t.Fatalf("verified value missing: %v", tt.Texts())
	}
	openPatchDetails(t, tt, a, "Verified")
	if !tt.HasText("Installed Upstream patch: v1.4.10") {
		t.Fatalf("installed tag detail missing: %v", tt.Texts())
	}
	if !tt.HasText("CS2 build ID: 27459479") {
		t.Fatalf("build ID detail missing: %v", tt.Texts())
	}
	if !tt.HasText("Build metadata match: Matched") {
		t.Fatalf("metadata match detail missing: %v", tt.Texts())
	}
	if !tt.HasText("Probes: 2/2 passed") {
		t.Fatalf("probe count missing: %v", tt.Texts())
	}
	if !tt.HasText("No failed checks.") || tt.HasText("Failed checks") {
		t.Fatalf("no-failure detail wrong: %v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Update to v1.4.11"); !ok {
		t.Fatalf("update action missing: %v", tt.AccessAll())
	}
	closePatchDetails(t, tt, a)
}

func TestPatchStatusUnverifiedStates(t *testing.T) {
	t.Run("unknown installed tag", func(t *testing.T) {
		requireIsolatedSteam(t)
		csgo := writeUpstreamTestCS2Tree(t, "27459479")
		entry := upstreamTestEntry(t, "v1.4.10", "27459479", "marker-v1")
		writeMarker(t, csgo, "different")
		a, tt, _, _ := loadPatchCatalogApp(t, csgo, entry)
		label := patchButtonInfo(t, tt, a, "Unverified").Bounds
		requirePatchDotColor(t, tt, label, statusDanger, "unknown tag")
		if !tt.HasText("Unverified") {
			t.Fatalf("unverified value missing: %v", tt.Texts())
		}
		openPatchDetails(t, tt, a, "Unverified")
		if !tt.HasText("Installed Upstream patch: Unknown") {
			t.Fatalf("unknown tag detail missing: %v", tt.Texts())
		}
		if !tt.HasText("CS2 build ID: 27459479") {
			t.Fatalf("build ID detail missing: %v", tt.Texts())
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "Install v1.4.10"); !ok {
			t.Fatalf("install action missing for unknown installed patch: %v", tt.AccessAll())
		}
		closePatchDetails(t, tt, a)
	})

	t.Run("build metadata mismatch", func(t *testing.T) {
		requireIsolatedSteam(t)
		csgo := writeUpstreamTestCS2Tree(t, "27459479")
		entry := upstreamTestEntry(t, "v1.4.10", "999", "marker-v1")
		writeMarker(t, csgo, "marker-v1")
		a, tt, _, _ := loadPatchCatalogApp(t, csgo, entry)
		label := patchButtonInfo(t, tt, a, "Unverified").Bounds
		requirePatchDotColor(t, tt, label, statusDanger, "build mismatch")
		openPatchDetails(t, tt, a, "Unverified")
		if !tt.HasText("Installed Upstream patch: v1.4.10") || !tt.HasText("CS2 build ID: 27459479") {
			t.Fatalf("installed/build details missing: %v", tt.Texts())
		}
		if !tt.HasText("Build metadata match: Not matched") {
			t.Fatalf("metadata mismatch detail missing: %v", tt.Texts())
		}
		if !tt.HasText("Probes: 1/1 passed") {
			t.Fatalf("probe count missing: %v", tt.Texts())
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "Install v1.4.10"); ok {
			t.Fatalf("install action shown for build mismatch: %v", tt.AccessAll())
		}
		closePatchDetails(t, tt, a)
	})

	t.Run("failed probe", func(t *testing.T) {
		requireIsolatedSteam(t)
		csgo := writeUpstreamTestCS2Tree(t, "27459479")
		entry := upstreamTestEntry(t, "v1.4.10", "27459479", "marker-v1")
		entry.Probes = []core.Probe{{Name: "addons/test:MissingSig", Module: "server.dll", Pattern: "DE AD BE EF"}}
		entry.Verification.ProbeSetSHA256 = core.ProbeSetHash(entry.Probes)
		writeMarker(t, csgo, "marker-v1")
		a, tt, _, _ := loadPatchCatalogApp(t, csgo, entry)
		label := patchButtonInfo(t, tt, a, "Unverified").Bounds
		requirePatchDotColor(t, tt, label, statusDanger, "failed probe")
		openPatchDetails(t, tt, a, "Unverified")
		if !tt.HasText("Build metadata match: Matched") {
			t.Fatalf("metadata match detail missing: %v", tt.Texts())
		}
		if !tt.HasText("Probes: 0/1 passed") {
			t.Fatalf("probe count missing: %v", tt.Texts())
		}
		if !tt.HasText("Failed checks") || !tt.HasText("addons/test:MissingSig") || !tt.HasText("MISSING") {
			t.Fatalf("failed probe details missing: %v", tt.Texts())
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "Install v1.4.10"); ok {
			t.Fatalf("install action shown for failed probe entry: %v", tt.AccessAll())
		}
		closePatchDetails(t, tt, a)
	})

	t.Run("module failure", func(t *testing.T) {
		requireIsolatedSteam(t)
		csgo := writeUpstreamTestCS2Tree(t, "27459479")
		entry := upstreamTestEntry(t, "v1.4.10", "27459479", "marker-v1")
		entry.Probes = []core.Probe{{Name: "addons/test:FirstSig", Module: "server.dll", Pattern: "48 89 54 24 ?"}}
		entry.Verification.ProbeSetSHA256 = core.ProbeSetHash(entry.Probes)
		writeMarker(t, csgo, "marker-v1")
		if err := os.WriteFile(filepath.Join(csgo, "bin", "win64", "server.dll"), []byte("not a pe"), 0o644); err != nil {
			t.Fatal(err)
		}
		a, tt, _, _ := loadPatchCatalogApp(t, csgo, entry)
		label := patchButtonInfo(t, tt, a, "Unverified").Bounds
		requirePatchDotColor(t, tt, label, statusDanger, "module failure")
		openPatchDetails(t, tt, a, "Unverified")
		if !tt.HasText("Probes: 0/1 passed") {
			t.Fatalf("probe count missing: %v", tt.Texts())
		}
		if !tt.HasText("Failed checks") || !tt.HasText("server.dll") || tt.HasText("No failed checks.") {
			t.Fatalf("failed module details missing: %v", tt.Texts())
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "Install v1.4.10"); ok {
			t.Fatalf("install action shown for failed module: %v", tt.AccessAll())
		}
		closePatchDetails(t, tt, a)
	})

	t.Run("partial probes", func(t *testing.T) {
		requireIsolatedSteam(t)
		csgo := writeUpstreamTestCS2Tree(t, "27459479")
		entry := upstreamTestEntry(t, "v1.4.10", "27459479", "marker-v1")
		entry.Probes = []core.Probe{
			{Name: "addons/test:GoodSig", Module: "server.dll", Pattern: "48 89 54 24 ?"},
			{Name: "addons/test:BadSig", Module: "server.dll", Pattern: "DE AD BE EF"},
		}
		entry.Verification.ProbeSetSHA256 = core.ProbeSetHash(entry.Probes)
		writeMarker(t, csgo, "marker-v1")
		a, tt, _, _ := loadPatchCatalogApp(t, csgo, entry)
		label := patchButtonInfo(t, tt, a, "Unverified").Bounds
		requirePatchDotColor(t, tt, label, statusDanger, "partial probes")
		openPatchDetails(t, tt, a, "Unverified")
		if !tt.HasText("Probes: 1/2 passed") {
			t.Fatalf("partial probe count missing: %v", tt.Texts())
		}
		if !tt.HasText("addons/test:BadSig") || !tt.HasText("MISSING") || tt.HasText("addons/test:GoodSig") {
			t.Fatalf("partial failed probe details wrong: %v", tt.Texts())
		}
		closePatchDetails(t, tt, a)
	})

	t.Run("read failure", func(t *testing.T) {
		requireIsolatedSteam(t)
		csgo := writeUpstreamTestCS2Tree(t, "27459479")
		entry := upstreamTestEntry(t, "v1.4.10", "27459479", "marker-v1")
		writeMarker(t, csgo, "marker-v1")
		if err := os.Remove(filepath.Join(csgo, "steam.inf")); err != nil {
			t.Fatal(err)
		}
		a, tt, _, _ := loadPatchCatalogApp(t, csgo, entry)
		label := patchButtonInfo(t, tt, a, "Unverified").Bounds
		requirePatchDotColor(t, tt, label, statusDanger, "read failure")
		if !tt.HasText("Unverified") {
			t.Fatalf("unverified value missing: %v", tt.Texts())
		}
		openPatchDetails(t, tt, a, "Unverified")
		if !tt.HasText("Installed Upstream patch: v1.4.10") || !tt.HasText("CS2 build ID: Unknown") {
			t.Fatalf("read failure details missing: %v", tt.Texts())
		}
		if !tt.HasText("Build metadata match: Not matched") || !tt.HasText("Probes: 1/1 passed") {
			t.Fatalf("read failure probe details missing: %v", tt.Texts())
		}
		if _, ok := tt.AccessByRole(ui.RoleButton, "Install v1.4.10"); ok {
			t.Fatalf("install action shown for read failure: %v", tt.AccessAll())
		}
		closePatchDetails(t, tt, a)
	})
}

func TestPatchStatusDirectoryUnset(t *testing.T) {
	requireIsolatedSteam(t)
	cfg := core.DefaultConfig()
	cfg.FirstRunDone = true
	cfg.Language = "english"
	a := newApp(filepath.Join(t.TempDir(), "config.json"), cfg)
	a.refresh(true)
	tt := ui.NewTester(a.view, 1280, 700)
	tt.Frame()
	info := patchButtonInfo(t, tt, a, "—")
	requirePatchDotColor(t, tt, info.Bounds, statusMuted, "directory unset")
	if info.Description != "" || !strings.Contains(info.Name, "check details") {
		t.Fatalf("unset patch description = %q, name = %q", info.Description, info.Name)
	}
	openPatchDetails(t, tt, a, "—")
	if !tt.HasText("Installed Upstream patch: Not installed") || !tt.HasText("CS2 build ID: Unknown") {
		t.Fatalf("unset details missing: %v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Install v1.4.10"); ok {
		t.Fatalf("install action shown with no catalog: %v", tt.AccessAll())
	}
	closePatchDetails(t, tt, a)
}

func TestPatchDetailsInstallFlowClosesDialogAndRefreshesStatus(t *testing.T) {
	requireIsolatedSteam(t)
	csgo := writeUpstreamTestCS2Tree(t, "27459479")
	entry := upstreamTestEntry(t, "v1.4.10", "27459479", "marker-v1")
	started := make(chan struct{})
	release := make(chan struct{})
	updates := &fakeUpdateService{}
	svc := &fakeUpstreamService{catalog: upstreamTestCatalog(t, entry), latestTag: "v1.4.10"}
	svc.installFn = func(_ context.Context, request core.UpstreamPatchInstallRequest, progress func(int64, int64)) (core.PatchInstallResult, error) {
		csgo := request.CSGO
		got := request.Entry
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
	tt.Resize(1280, 700)
	tt.Frame()

	openPatchDetails(t, tt, a, "Not installed")
	if err := tt.Click("Install v1.4.10"); err != nil {
		t.Fatalf("click details install: %v", err)
	}
	tt.Frame()
	if tt.HasText(a.T("patch.title")) {
		t.Fatalf("details dialog stayed open after install click: %v", tt.Texts())
	}
	if !tt.HasText("Install Upstream patch v1.4.10?") {
		t.Fatalf("confirmation dialog missing: %v", tt.Texts())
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
		t.Fatalf("progress missing: %v", tt.Texts())
	}
	close(release)
	waitFor(t, "patch install finish", func() bool { return q.pending() > 0 })
	q.drain()
	tt.Frame()
	if tt.HasText(a.T("patch.title")) {
		t.Fatalf("details dialog reopened after success: %v", tt.Texts())
	}
	if !tt.HasText("Upstream patch v1.4.10 installed.") {
		t.Fatalf("success notice missing: %v", tt.Texts())
	}
	label := patchButtonInfo(t, tt, a, "Verified").Bounds
	requirePatchDotColor(t, tt, label, statusGreen, "post-install verified")
	if !tt.HasText("Verified") {
		t.Fatalf("verified state not refreshed: %v", tt.Texts())
	}
	openPatchDetails(t, tt, a, "Verified")
	if _, ok := tt.AccessByRole(ui.RoleButton, "Update to v1.4.10"); ok {
		t.Fatalf("update action shown for installed available tag: %v", tt.AccessAll())
	}
	closePatchDetails(t, tt, a)
}

func TestPatchDetailsInstallFailureKeepsActionAndLocalizedNotice(t *testing.T) {
	requireIsolatedSteam(t)
	csgo := writeUpstreamTestCS2Tree(t, "27459479")
	oldEntry := upstreamTestEntry(t, "v1.4.10", "27459479", "marker-old")
	newEntry := upstreamTestEntry(t, "v1.4.11", "27459479", "marker-new")
	writeMarker(t, csgo, "marker-old")
	updates := &fakeUpdateService{}
	svc := &fakeUpstreamService{
		catalog:   upstreamTestCatalog(t, newEntry, oldEntry),
		latestTag: "v1.4.11",
		installFn: func(context.Context, core.UpstreamPatchInstallRequest, func(int64, int64)) (core.PatchInstallResult, error) {
			return core.PatchInstallResult{}, errors.New("secret /internal/path")
		},
	}
	a, tt := upstreamTestApp(t, updates, svc, csgo)
	q := queueUpdates(a)
	loadUpstreamCatalog(t, a, q, svc)
	tt.Resize(1280, 700)
	tt.Frame()

	openPatchDetails(t, tt, a, "Verified")
	if err := tt.Click("Update to v1.4.11"); err != nil {
		t.Fatalf("click details update: %v", err)
	}
	tt.Frame()
	if tt.HasText(a.T("patch.title")) || !tt.HasText("Update Upstream patch to v1.4.11?") {
		t.Fatalf("details/confirmation transition wrong: %v", tt.Texts())
	}
	if err := tt.Click(a.T("upstream.confirmButton")); err != nil {
		t.Fatalf("click confirm: %v", err)
	}
	waitFor(t, "patch install failure UI", func() bool { return q.pending() > 0 })
	q.drain()
	tt.Frame()
	if !tt.HasText(a.T("upstream.failed")) {
		t.Fatalf("localized failure notice missing: %v", tt.Texts())
	}
	if tt.HasText("secret /internal/path") {
		t.Fatalf("raw error leaked: %v", tt.Texts())
	}
	if tt.HasText(a.T("upstream.confirmRequirement")) || tt.HasText(a.T("patch.title")) {
		t.Fatalf("dialog stayed open after failure: %v", tt.Texts())
	}
	openPatchDetails(t, tt, a, "Verified")
	if _, ok := tt.AccessByRole(ui.RoleButton, "Update to v1.4.11"); !ok {
		t.Fatalf("update action missing after failure: %v", tt.AccessAll())
	}
	closePatchDetails(t, tt, a)
}

func TestPatchStatusUsesInjectedServiceInspection(t *testing.T) {
	csgo := writeUpstreamTestCS2Tree(t, "27459479")
	writeMarker(t, csgo, "different")
	entry := upstreamTestEntry(t, "v1.4.10", "27459479", "marker-v1")
	svc := &fakeUpstreamService{
		catalog:   upstreamTestCatalog(t, entry),
		latestTag: "v1.4.10",
		inspectFn: func(string, core.Catalog) core.UpstreamPatchInspection {
			return core.UpstreamPatchInspection{
				Installed:     core.InstalledPatch{State: core.InstalledStateInstalled, Tag: "v1.4.10"},
				Platform:      "windows",
				BuildID:       "27459479",
				MetadataMatch: true,
				Verified:      true,
				VerifiedEntry: &entry,
			}
		},
		backupsFn: func() (core.PreInstallFileBackupListing, error) {
			return core.PreInstallFileBackupListing{Count: 0, Dir: "/fake/backups"}, nil
		},
	}
	a, tt := upstreamTestApp(t, &fakeUpdateService{}, svc, csgo)
	q := queueUpdates(a)
	loadUpstreamCatalog(t, a, q, svc)
	showSettingsPage(t, a, tt)
	if !tt.HasText(a.Tf("upstream.installed", map[string]string{"tag": "v1.4.10"})) || !tt.HasText(a.Tf("upstream.verified", map[string]string{"tag": "v1.4.10"})) {
		t.Fatalf("injected inspection state missing: %v", tt.Texts())
	}
	if svc.inspectCalls.Load() == 0 || svc.inspectCSGO != csgo || len(svc.inspectCatalog.Entries) != 1 || svc.inspectCatalog.Entries[0].Tag != "v1.4.10" {
		t.Fatalf("inspect calls=%d csgo=%q catalog=%+v", svc.inspectCalls.Load(), svc.inspectCSGO, svc.inspectCatalog)
	}
	if svc.backupCalls.Load() != 1 {
		t.Fatalf("backup calls = %d, want 1", svc.backupCalls.Load())
	}
}
