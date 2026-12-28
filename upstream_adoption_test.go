package main

import (
	"context"
	"errors"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

func adoptionInspectionForTest() core.LegacyAdoptionInspection {
	return core.LegacyAdoptionInspection{
		LegacyDetected: true,
		Tag:            "v1.4.10",
		Online:         true,
		Eligible:       true,
		Files: []core.LegacyAdoptionFile{
			{Path: "cfg/bot_buy.cfg", State: core.LegacyAdoptionFileMatching},
			{Path: "cfg/my_bot_rush_config.cfg", State: core.LegacyAdoptionFileModified},
			{Path: "addons/BotHider/gamedata/gamedata.json", State: core.LegacyAdoptionFileMissing},
		},
		MissingOriginalBackups: []string{"cfg/my_bot_rush_config.cfg"},
	}
}

func TestUpstreamAdoptionSettingsButtonOnlyForLegacy(t *testing.T) {
	csgo := writeUpstreamTestCS2Tree(t, "27459479")
	entry := upstreamTestEntry(t, "v1.4.10", "27459479", "marker-v1")
	svc := &fakeUpstreamService{
		catalog: upstreamTestCatalog(t, entry),
		inspectAdoptionFn: func(string, string, core.Catalog) core.LegacyAdoptionInspection {
			return adoptionInspectionForTest()
		},
	}
	a, tt := upstreamTestApp(t, &fakeUpdateService{}, svc, csgo)
	showSettingsPage(t, a, tt)
	if _, ok := tt.AccessByRole(ui.RoleButton, a.T("upstream.adopt")); !ok {
		t.Fatalf("adopt button missing for legacy install: %v", tt.AccessAll())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, a.T("upstream.uninstall")); ok {
		t.Fatalf("manifest uninstall shown for legacy install: %v", tt.AccessAll())
	}
	svc.inspectAdoptionFn = func(string, string, core.Catalog) core.LegacyAdoptionInspection {
		return core.LegacyAdoptionInspection{}
	}
	a.refreshUpstreamStatus(csgo, true)
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, a.T("upstream.adopt")); ok {
		t.Fatalf("adopt button shown without legacy install: %v", tt.AccessAll())
	}
}

func TestUpstreamAdoptionConfirmationShowsDetailsAndCancels(t *testing.T) {
	csgo := writeUpstreamTestCS2Tree(t, "27459479")
	entry := upstreamTestEntry(t, "v1.4.10", "27459479", "marker-v1")
	svc := &fakeUpstreamService{catalog: upstreamTestCatalog(t, entry)}
	svc.inspectAdoptionFn = func(string, string, core.Catalog) core.LegacyAdoptionInspection {
		return adoptionInspectionForTest()
	}
	a, tt := upstreamTestApp(t, &fakeUpdateService{}, svc, csgo)
	showSettingsPage(t, a, tt)
	if err := tt.Click(a.T("upstream.adopt")); err != nil {
		t.Fatalf("click adopt: %v", err)
	}
	tt.Frame()
	for _, want := range []string{
		a.Tf("upstream.adoptConfirm", map[string]string{"tag": "v1.4.10"}),
		a.Tf("upstream.adoptFileLine", map[string]string{"state": a.T("upstream.adoptFileMatching"), "path": "cfg/bot_buy.cfg"}),
		a.Tf("upstream.adoptFileLine", map[string]string{"state": a.T("upstream.adoptFileModified"), "path": "cfg/my_bot_rush_config.cfg"}),
		a.Tf("upstream.adoptFileLine", map[string]string{"state": a.T("upstream.adoptFileMissing"), "path": "addons/BotHider/gamedata/gamedata.json"}),
		a.Tf("upstream.adoptMissingOriginals", map[string]string{"count": "1"}),
		"cfg/my_bot_rush_config.cfg",
	} {
		if !tt.HasText(want) {
			t.Fatalf("dialog missing text %q: %v", want, tt.Texts())
		}
	}
	if err := tt.Click(a.T("updates.cancel")); err != nil {
		t.Fatalf("cancel adoption: %v", err)
	}
	tt.Frame()
	if svc.adoptCalls.Load() != 0 {
		t.Fatalf("adoption called after cancel: %d", svc.adoptCalls.Load())
	}
	if tt.HasText(a.Tf("upstream.adoptConfirm", map[string]string{"tag": "v1.4.10"})) {
		t.Fatalf("adoption dialog stayed open after cancel: %v", tt.Texts())
	}
}

func TestUpstreamAdoptionConfirmCallsServiceAndShowsResult(t *testing.T) {
	csgo := writeUpstreamTestCS2Tree(t, "27459479")
	entry := upstreamTestEntry(t, "v1.4.10", "27459479", "marker-v1")
	svc := &fakeUpstreamService{catalog: upstreamTestCatalog(t, entry)}
	svc.inspectAdoptionFn = func(string, string, core.Catalog) core.LegacyAdoptionInspection {
		return adoptionInspectionForTest()
	}
	svc.adoptFn = func(_ context.Context, request core.LegacyUpstreamPatchAdoptionRequest, progress func(int64, int64)) (core.LegacyUpstreamPatchAdoptionResult, error) {
		progress(1, 2)
		progress(2, 2)
		return core.LegacyUpstreamPatchAdoptionResult{
			Tag:             request.Catalog.Entries[0].Tag,
			SnapshotArchive: "/backups/uninstall-file-backup-test.zip",
			ManifestPath:    "/state/components/upstream-patch/manifest.json",
			Uninstall: core.UpstreamPatchUninstallResult{
				Tag:      "v1.4.10",
				Removed:  []string{"cfg/my_bot_rush_config.cfg"},
				Restored: []string{"cfg/bot_buy.cfg"},
			},
		}, nil
	}
	a, tt := upstreamTestApp(t, &fakeUpdateService{}, svc, csgo)
	q := queueUpdates(a)
	showSettingsPage(t, a, tt)
	if err := tt.Click(a.T("upstream.adopt")); err != nil {
		t.Fatalf("click adopt: %v", err)
	}
	tt.Frame()
	if err := tt.Click(a.T("upstream.adoptAction")); err != nil {
		t.Fatalf("click adopt action: %v", err)
	}
	waitFor(t, "adoption completion UI", func() bool { return q.pending() > 0 })
	q.drain()
	tt.Frame()
	if svc.adoptCalls.Load() != 1 {
		t.Fatalf("adopt calls = %d", svc.adoptCalls.Load())
	}
	if !svc.adoptionRequest.Confirm || svc.adoptionRequest.CSGO != csgo || svc.adoptionRequest.StateDir != a.stateDir() {
		t.Fatalf("adoption request = %+v", svc.adoptionRequest)
	}
	for _, want := range []string{
		a.Tf("upstream.adoptSuccess", map[string]string{"tag": "v1.4.10"}),
		a.Tf("upstream.adoptSnapshotArchive", map[string]string{"path": "/backups/uninstall-file-backup-test.zip"}),
		"cfg/my_bot_rush_config.cfg",
		"cfg/bot_buy.cfg",
	} {
		if !tt.HasText(want) {
			t.Fatalf("result missing text %q: %v", want, tt.Texts())
		}
	}
}

func TestUpstreamAdoptionNotEligibleShowsGateAndNoAction(t *testing.T) {
	csgo := writeUpstreamTestCS2Tree(t, "27459479")
	entry := upstreamTestEntry(t, "v1.4.10", "27459479", "marker-v1")
	svc := &fakeUpstreamService{catalog: upstreamTestCatalog(t, entry)}
	svc.inspectAdoptionFn = func(string, string, core.Catalog) core.LegacyAdoptionInspection {
		inspection := adoptionInspectionForTest()
		inspection.Eligible = false
		inspection.Online = false
		return inspection
	}
	svc.adoptFn = func(context.Context, core.LegacyUpstreamPatchAdoptionRequest, func(int64, int64)) (core.LegacyUpstreamPatchAdoptionResult, error) {
		return core.LegacyUpstreamPatchAdoptionResult{}, errors.New("should not run")
	}
	a, tt := upstreamTestApp(t, &fakeUpdateService{}, svc, csgo)
	showSettingsPage(t, a, tt)
	if err := tt.Click(a.T("upstream.adopt")); err != nil {
		t.Fatalf("click adopt: %v", err)
	}
	tt.Frame()
	if !tt.HasText(a.T("upstream.uninstallRequiresOnline")) {
		t.Fatalf("online gate missing: %v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, a.T("upstream.adoptAction")); ok {
		t.Fatalf("adopt action shown while not Online: %v", tt.AccessAll())
	}
	if svc.adoptCalls.Load() != 0 {
		t.Fatalf("adoption called while not eligible: %d", svc.adoptCalls.Load())
	}
}

func TestUpstreamAdoptionBackupCurrentFilesBeforeContinuing(t *testing.T) {
	csgo := writeUpstreamTestCS2Tree(t, "27459479")
	entry := upstreamTestEntry(t, "v1.4.10", "27459479", "marker-v1")
	svc := &fakeUpstreamService{catalog: upstreamTestCatalog(t, entry)}
	svc.inspectAdoptionFn = func(string, string, core.Catalog) core.LegacyAdoptionInspection {
		return adoptionInspectionForTest()
	}
	svc.adoptFn = func(_ context.Context, request core.LegacyUpstreamPatchAdoptionRequest, progress func(int64, int64)) (core.LegacyUpstreamPatchAdoptionResult, error) {
		progress(1, 1)
		return core.LegacyUpstreamPatchAdoptionResult{SnapshotArchive: "/backups/uninstall-file-backup-current.zip"}, nil
	}
	a, tt := upstreamTestApp(t, &fakeUpdateService{}, svc, csgo)
	q := queueUpdates(a)
	showSettingsPage(t, a, tt)
	if err := tt.Click(a.T("upstream.adopt")); err != nil {
		t.Fatalf("click adopt: %v", err)
	}
	tt.Frame()
	if err := tt.Click(a.T("upstream.adoptBackup")); err != nil {
		t.Fatalf("click backup: %v", err)
	}
	waitFor(t, "backup completion UI", func() bool { return q.pending() > 0 })
	q.drain()
	tt.Frame()
	if svc.adoptCalls.Load() != 1 || !svc.adoptionRequest.BackupOnly || svc.adoptionRequest.Confirm {
		t.Fatalf("backup request calls=%d request=%+v", svc.adoptCalls.Load(), svc.adoptionRequest)
	}
	if !tt.HasText(a.Tf("upstream.adoptSnapshotArchive", map[string]string{"path": "/backups/uninstall-file-backup-current.zip"})) {
		t.Fatalf("snapshot path missing: %v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, a.T("upstream.adoptAction")); !ok {
		t.Fatalf("adopt action missing after backup: %v", tt.AccessAll())
	}
	if err := tt.Click(a.T("updates.cancel")); err != nil {
		t.Fatalf("cancel after backup: %v", err)
	}
	tt.Frame()
	if svc.adoptCalls.Load() != 1 {
		t.Fatalf("adoption proceeded after cancel: %d", svc.adoptCalls.Load())
	}
}
