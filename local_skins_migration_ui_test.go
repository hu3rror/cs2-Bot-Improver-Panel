package main

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

func localSkinsMigrationFixture(t *testing.T) (*App, *ui.Tester, *fakeUpstreamService, *int, *core.LocalSkinLegacyMigrationRequest, *error) {
	t.Helper()
	a, tt, svc, _, _ := localSkinsPluginTestFixture(t, "bots")
	base := svc.inspectLocalSkinsFn
	detected := true
	svc.inspectLocalSkinsFn = func(csgo, stateDir string) core.LocalSkinsInspection {
		inspection := base(csgo, stateDir)
		if detected {
			inspection.Legacy = core.LocalSkinLegacyInspection{
				Detected: true,
				Files:    []string{"addons/counterstrikesharp/configs/plugins/InventorySimulator/inventories.json", "inventories.json"},
			}
		} else {
			inspection.Legacy = core.LocalSkinLegacyInspection{}
		}
		return inspection
	}
	calls := 0
	var lastRequest core.LocalSkinLegacyMigrationRequest
	var lastError error
	svc.migrateLegacyLocalSkinsFn = func(ctx context.Context, request core.LocalSkinLegacyMigrationRequest, progress func(int64, int64)) (core.LocalSkinLegacyMigrationResult, error) {
		calls++
		lastRequest = request
		if progress != nil {
			progress(1, 3)
		}
		if lastError != nil {
			return core.LocalSkinLegacyMigrationResult{}, lastError
		}
		detected = false
		return core.LocalSkinLegacyMigrationResult{
			BackedUp:  []string{"/backup/plugin/inventories.json", "/backup/root/inventories.json"},
			Imported:  []string{"76561198000000001"},
			Removed:   requestLegacyFiles(),
			StorePath: core.SkinStorePath(request.StateDir),
		}, nil
	}
	tt.Resize(1000, 1800)
	a.refreshLocalSkins(false)
	tt.Frame()
	return a, tt, svc, &calls, &lastRequest, &lastError
}

func requestLegacyFiles() []string {
	return []string{
		"addons/counterstrikesharp/configs/plugins/InventorySimulator/inventories.json",
		"inventories.json",
	}
}

func TestLocalSkinsLegacyMigrationDetectionAndCancel(t *testing.T) {
	a, tt, _, calls, _, _ := localSkinsMigrationFixture(t)
	if !tt.HasText(a.T("skins.legacyTitle")) || !tt.HasText(a.T("skins.legacyAction")) {
		t.Fatalf("legacy detection card missing: %v", tt.Texts())
	}
	if !tt.HasText("inventories.json") {
		t.Fatalf("detected legacy path missing: %v", tt.Texts())
	}
	if err := tt.Click(a.T("skins.legacyAction")); err != nil {
		t.Fatalf("open migration: %v", err)
	}
	tt.Frame()
	if !a.localSkinsLegacyOpen.Peek() {
		t.Fatal("legacy migration dialog did not open")
	}
	if !tt.HasText(a.T("skins.legacyDialogTitle")) || !tt.HasText(a.T("skins.legacyConfirm")) {
		t.Fatalf("migration dialog text missing: %v", tt.Texts())
	}
	if err := tt.Click(a.T("updates.cancel")); err != nil {
		t.Fatalf("cancel migration: %v", err)
	}
	tt.Frame()
	if a.localSkinsLegacyOpen.Peek() {
		t.Fatal("migration dialog stayed open after cancel")
	}
	if *calls != 0 {
		t.Fatalf("service called %d times on cancel", *calls)
	}
	if !tt.HasText(a.T("skins.legacyTitle")) {
		t.Fatalf("legacy card disappeared after cancel: %v", tt.Texts())
	}
}

func TestLocalSkinsLegacyMigrationConfirmCallsServiceAndShowsResult(t *testing.T) {
	a, tt, _, calls, request, _ := localSkinsMigrationFixture(t)
	q := queueUpdates(a)
	if err := tt.Click(a.T("skins.legacyAction")); err != nil {
		t.Fatalf("open migration: %v", err)
	}
	tt.Frame()
	if err := tt.Click(a.T("skins.legacyConfirmAction")); err != nil {
		t.Fatalf("confirm migration: %v", err)
	}
	waitFor(t, "legacy migration UI", func() bool { return q.pending() >= 2 })
	q.drain()
	tt.Frame()
	if *calls != 1 {
		t.Fatalf("calls = %d", *calls)
	}
	if !request.Confirm || request.CSGO != a.csgoPath() || request.StateDir != filepath.Dir(a.cfgPath) {
		t.Fatalf("request = %+v", *request)
	}
	if a.localSkinsMigrating.Peek() || a.localSkinsLegacyOpen.Peek() == false {
		t.Fatalf("migrating=%v open=%v", a.localSkinsMigrating.Peek(), a.localSkinsLegacyOpen.Peek())
	}
	if !tt.HasText(a.T("skins.legacySuccess")) {
		t.Fatalf("success text missing: %v", tt.Texts())
	}
	if !tt.HasText("76561198000000001") || !tt.HasText("/backup/plugin/inventories.json") {
		t.Fatalf("result details missing: %v", tt.Texts())
	}
	if err := tt.Click(a.T("common.ok")); err != nil {
		t.Fatalf("close result: %v", err)
	}
	tt.Frame()
	if a.localSkinsLegacyOpen.Peek() {
		t.Fatal("result dialog stayed open")
	}
	if tt.HasText(a.T("skins.legacyAction")) {
		t.Fatalf("legacy action still shown after refresh: %v", tt.Texts())
	}
}

func TestLocalSkinsLegacyMigrationErrorsAreLocalized(t *testing.T) {
	cases := []struct {
		name string
		err  error
		key  string
	}{
		{"parse", fmt.Errorf("%w: invalid JSON", core.ErrLegacyLocalSkinParse), "skins.legacyErrorParse"},
		{"invalid", fmt.Errorf("%w: record", core.ErrLegacyLocalSkinInvalid), "skins.legacyErrorInvalid"},
		{"read", fmt.Errorf("%w: permission denied", core.ErrLegacyLocalSkinRead), "skins.legacyErrorRead"},
		{"backup", fmt.Errorf("%w: disk full", core.ErrLegacyLocalSkinBackup), "skins.legacyErrorBackup"},
		{"remove", fmt.Errorf("%w: permission denied", core.ErrLegacyLocalSkinRemove), "skins.legacyErrorRemove"},
		{"locked", core.ErrComponentLocked, "skins.errorLocked"},
		{"generic", errors.New("boom"), "skins.legacyErrorFailed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a, tt, _, calls, _, lastError := localSkinsMigrationFixture(t)
			*lastError = tc.err
			q := queueUpdates(a)
			if err := tt.Click(a.T("skins.legacyAction")); err != nil {
				t.Fatalf("open migration: %v", err)
			}
			tt.Frame()
			if err := tt.Click(a.T("skins.legacyConfirmAction")); err != nil {
				t.Fatalf("confirm migration: %v", err)
			}
			waitFor(t, "legacy migration error UI", func() bool { return q.pending() >= 2 })
			q.drain()
			tt.Frame()
			if *calls != 1 {
				t.Fatalf("calls = %d", *calls)
			}
			want := a.T(tc.key)
			if a.localSkinsLegacyError.Peek() != want {
				t.Fatalf("error = %q, want %q", a.localSkinsLegacyError.Peek(), want)
			}
			if !tt.HasText(want) {
				t.Fatalf("localized error %q missing: %v", want, tt.Texts())
			}
			if a.localSkinsMigrating.Peek() {
				t.Fatal("migrating flag stuck")
			}
			if !a.localSkinsLegacyOpen.Peek() {
				t.Fatal("dialog closed on migration error")
			}
		})
	}
}
