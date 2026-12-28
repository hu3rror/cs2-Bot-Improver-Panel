package main

import (
	"context"
	"errors"
	"math"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

type fakeUpdateService struct {
	update       *panelUpdate
	checkErr     error
	install      func(context.Context, func(int64, int64)) error
	installCalls int
	relaunch     func()
	checkFn      func(context.Context) (*panelUpdate, error)
	checkCalls   atomic.Int32
}

func (f *fakeUpdateService) CheckPanelUpdate(ctx context.Context) (*panelUpdate, error) {
	f.checkCalls.Add(1)
	if f.checkFn != nil {
		return f.checkFn(ctx)
	}
	return f.update, f.checkErr
}

func (f *fakeUpdateService) InstallPanelUpdate(ctx context.Context, _ *panelUpdate, progress func(int64, int64)) error {
	f.installCalls++
	if f.install != nil {
		return f.install(ctx, progress)
	}
	return nil
}

func (f *fakeUpdateService) Relaunch() {
	if f.relaunch != nil {
		f.relaunch()
	}
}

type uiQueue struct {
	mu  sync.Mutex
	fns []func()
}

func (q *uiQueue) post(fn func()) {
	q.mu.Lock()
	q.fns = append(q.fns, fn)
	q.mu.Unlock()
}

func (q *uiQueue) pending() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.fns)
}

func (q *uiQueue) drain() {
	q.mu.Lock()
	fns := q.fns
	q.fns = nil
	q.mu.Unlock()
	for _, fn := range fns {
		fn()
	}
}

func (q *uiQueue) waitPending(t *testing.T) {
	t.Helper()
	deadline := time.After(2 * time.Second)
	for q.pending() == 0 {
		select {
		case <-deadline:
			t.Fatal("no queued UI update")
		case <-time.After(time.Millisecond):
		}
	}
}

func queueUpdates(a *App) *uiQueue {
	q := &uiQueue{}
	a.postUI = q.post
	return q
}

func updatesTestApp(t *testing.T, svc *fakeUpdateService) (*App, *ui.Tester) {
	t.Helper()
	return updatesTestAppWithComponents(t, svc, &fakeUpstreamService{})
}

func updatesTestAppWithComponents(t *testing.T, svc *fakeUpdateService, components *fakeUpstreamService) (*App, *ui.Tester) {
	t.Helper()
	cfg := core.DefaultConfig()
	cfg.FirstRunDone = true
	cfg.Language = "english"
	a := newApp(filepath.Join(t.TempDir(), "config.json"), cfg)
	a.updates = svc
	if len(components.catalog.Entries) == 0 && components.fetchFn == nil && components.catalogErr == nil {
		components.catalog = components.SeedCatalog()
	}
	a.components = components
	tt := ui.NewTester(a.view, 980, 700)
	tt.Frame()
	return a, tt
}

func showSettingsPage(t *testing.T, a *App, tt *ui.Tester) {
	t.Helper()
	tt.Resize(980, 1200)
	tt.Frame()
	if err := tt.Click(a.T("set.title")); err != nil {
		t.Fatalf("click Settings: %v", err)
	}
	tt.Frame()
}

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(time.Millisecond)
	}
}

func TestPanelUpdateButtonOpensDialogWithNotesAndCancel(t *testing.T) {
	svc := &fakeUpdateService{update: &panelUpdate{Version: "0.2.0", Notes: "Fixed things"}}
	a, tt := updatesTestApp(t, svc)
	a.checkUpdatesOnce()
	tt.Frame()
	if !tt.HasText("Update v0.2.0") {
		t.Fatalf("panel update button missing: %v", tt.Texts())
	}
	if err := tt.Click("Update v0.2.0"); err != nil {
		t.Fatalf("click update: %v", err)
	}
	tt.Frame()
	if !tt.HasText(a.T("updates.confirmTitle")) || !tt.HasText("Fixed things") {
		t.Fatalf("confirmation dialog missing: %v", tt.Texts())
	}
	if err := tt.Click(a.T("updates.cancel")); err != nil {
		t.Fatalf("click cancel: %v", err)
	}
	tt.Frame()
	if tt.HasText("Fixed things") {
		t.Fatalf("dialog should close after cancel: %v", tt.Texts())
	}
	if svc.installCalls != 0 {
		t.Fatalf("install calls = %d, want 0", svc.installCalls)
	}
}

func TestPanelUpdateInstallShowsProgressAndRelaunches(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	relaunched := make(chan struct{})
	svc := &fakeUpdateService{update: &panelUpdate{Version: "0.2.0", Notes: "Fixed things"}}
	svc.install = func(_ context.Context, progress func(int64, int64)) error {
		progress(50, 100)
		close(started)
		<-release
		return nil
	}
	svc.relaunch = func() { close(relaunched) }
	a, tt := updatesTestApp(t, svc)
	q := queueUpdates(a)
	a.checkUpdatesOnce()
	q.drain()
	tt.Frame()
	if err := tt.Click("Update v0.2.0"); err != nil {
		t.Fatalf("click update: %v", err)
	}
	tt.Frame()
	if err := tt.Click(a.T("updates.install")); err != nil {
		t.Fatalf("click install: %v", err)
	}
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("install did not start")
	}
	q.drain()
	tt.Frame()
	if !tt.HasText(a.T("updates.progress")) {
		t.Fatalf("progress text missing: %v", tt.Texts())
	}
	info, ok := tt.AccessByRole(ui.RoleProgress, a.T("updates.progress"))
	if !ok {
		t.Fatalf("progress bar missing: %v", tt.AccessAll())
	}
	if math.Abs(info.Now-0.5) > 0.001 {
		t.Fatalf("progress = %v, want 0.5", info.Now)
	}
	close(release)
	select {
	case <-relaunched:
	case <-time.After(2 * time.Second):
		t.Fatal("relaunch was not called")
	}
	q.drain()
	tt.Frame()
	if tt.HasText(a.T("updates.progress")) {
		t.Fatalf("dialog should close after install: %v", tt.Texts())
	}
}

func TestPanelUpdateInstallFailureShowsNoticeWithoutInternals(t *testing.T) {
	svc := &fakeUpdateService{update: &panelUpdate{Version: "0.2.0", Notes: "Fixed things"}}
	svc.install = func(context.Context, func(int64, int64)) error {
		return errors.New("secret /internal/path")
	}
	a, tt := updatesTestApp(t, svc)
	q := queueUpdates(a)
	a.checkUpdatesOnce()
	q.drain()
	tt.Frame()
	if err := tt.Click("Update v0.2.0"); err != nil {
		t.Fatalf("click update: %v", err)
	}
	tt.Frame()
	if err := tt.Click(a.T("updates.install")); err != nil {
		t.Fatalf("click install: %v", err)
	}
	q.waitPending(t)
	q.drain()
	tt.Frame()
	if !tt.HasText(a.T("updates.installFailed")) {
		t.Fatalf("install failure notice missing: %v", tt.Texts())
	}
	if tt.HasText("secret /internal/path") {
		t.Fatalf("internal error detail leaked: %v", tt.Texts())
	}
	if tt.HasText(a.T("updates.install")) {
		t.Fatalf("update dialog should close after failure: %v", tt.Texts())
	}
	if !tt.HasText("Update v0.2.0") {
		t.Fatalf("update button should remain after failure: %v", tt.Texts())
	}
}

func TestPanelUpdateInstallFailureNoticeUsesCurrentLanguage(t *testing.T) {
	svc := &fakeUpdateService{update: &panelUpdate{Version: "0.2.0", Notes: "Fixed things"}}
	svc.install = func(context.Context, func(int64, int64)) error {
		return errors.New("secret /internal/path")
	}
	cfg := core.DefaultConfig()
	cfg.FirstRunDone = true
	cfg.Language = "schinese"
	a := newApp(filepath.Join(t.TempDir(), "config.json"), cfg)
	a.updates = svc
	a.components = nil
	tt := ui.NewTester(a.view, 980, 700)
	tt.Frame()
	q := queueUpdates(a)
	a.checkUpdatesOnce()
	q.drain()
	tt.Frame()
	if err := tt.Click(a.updateButtonLabel()); err != nil {
		t.Fatalf("click update: %v", err)
	}
	tt.Frame()
	if err := tt.Click(a.T("updates.install")); err != nil {
		t.Fatalf("click install: %v", err)
	}
	q.waitPending(t)
	q.drain()
	tt.Frame()
	localized := a.T("updates.installFailed")
	if localized == translate("english", "updates.installFailed") {
		t.Fatalf("schinese failure notice is not localized: %q", localized)
	}
	if !tt.HasText(localized) {
		t.Fatalf("localized install failure notice %q missing: %v", localized, tt.Texts())
	}
}

func TestSettingsShowsSeparatePanelAndUpstreamUpdates(t *testing.T) {
	svc := &fakeUpdateService{}
	upstream := &fakeUpstreamService{latestTag: "v1.4.10"}
	a, tt := updatesTestAppWithComponents(t, svc, upstream)
	a.checkUpdatesOnce()
	tt.Frame()
	if err := tt.Click("Panel settings"); err != nil {
		t.Fatalf("click settings: %v", err)
	}
	tt.Frame()
	for _, want := range []string{
		a.T("settings.about"),
		a.T("updates.upToDate"),
		a.Tf("settings.version", map[string]string{"v": "0.8.0"}),
		upstreamRepoSlug,
		a.Tf("settings.version", map[string]string{"v": "v1.4.10"}),
	} {
		if !tt.HasText(want) {
			t.Fatalf("missing %q: %v", want, tt.Texts())
		}
	}
	version := a.Tf("settings.version", map[string]string{"v": "0.8.0"})
	versionCount := 0
	for _, text := range tt.Texts() {
		if text == version {
			versionCount++
		}
	}
	if versionCount != 1 {
		t.Fatalf("version shown %d times on Settings, want only About: %v", versionCount, tt.Texts())
	}
	if tt.HasText("Update v1.4.10") {
		t.Fatalf("upstream tag must not be shown as a panel update: %v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, a.T("updates.open")); !ok {
		t.Fatalf("upstream release button missing: %v", tt.AccessAll())
	}
	if got, want := upstreamReleaseURL("v1.4.10"), projectURL+"/releases/tag/v1.4.10"; got != want {
		t.Fatalf("upstream release URL = %q, want %q", got, want)
	}
}

func TestOpenUpstreamReleaseOnlyAfterNewUpstreamUpdate(t *testing.T) {
	var tag atomic.Value
	tag.Store("v1.4.10")
	svc := &fakeUpdateService{}
	upstream := &fakeUpstreamService{latestFn: func(context.Context) (string, error) {
		return tag.Load().(string), nil
	}}
	a, tt := updatesTestAppWithComponents(t, svc, upstream)
	q := queueUpdates(a)
	showSettingsPage(t, a, tt)
	if _, ok := tt.AccessByRole(ui.RoleButton, a.T("updates.open")); ok {
		t.Fatalf("release button shown before any check: %v", tt.AccessAll())
	}
	if err := tt.Click(a.T("updates.check")); err != nil {
		t.Fatalf("click check for updates: %v", err)
	}
	waitFor(t, "first upstream check", func() bool {
		return svc.checkCalls.Load() == 1 && upstream.latestCalls.Load() == 1 && q.pending() >= 2
	})
	q.drain()
	tt.Frame()
	latest := a.Tf("settings.version", map[string]string{"v": "v1.4.10"})
	if !tt.HasText(latest) {
		t.Fatalf("upstream tag version missing: %v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, a.T("updates.open")); !ok {
		t.Fatalf("release button missing after new upstream tag: %v", tt.AccessAll())
	}
	if err := tt.Click(a.T("updates.check")); err != nil {
		t.Fatalf("click second check for updates: %v", err)
	}
	waitFor(t, "second upstream check", func() bool {
		return svc.checkCalls.Load() == 2 && upstream.latestCalls.Load() == 2 && q.pending() >= 2
	})
	q.drain()
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleButton, a.T("updates.open")); ok {
		t.Fatalf("release button stayed without a new upstream tag: %v", tt.AccessAll())
	}
	tag.Store("v1.4.11")
	if err := tt.Click(a.T("updates.check")); err != nil {
		t.Fatalf("click third check for updates: %v", err)
	}
	waitFor(t, "third upstream check", func() bool {
		return svc.checkCalls.Load() == 3 && upstream.latestCalls.Load() == 3 && q.pending() >= 2
	})
	q.drain()
	tt.Frame()
	if !tt.HasText(a.Tf("settings.version", map[string]string{"v": "v1.4.11"})) {
		t.Fatalf("new upstream tag version missing: %v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, a.T("updates.open")); !ok {
		t.Fatalf("release button missing after changed upstream tag: %v", tt.AccessAll())
	}
}

func TestSettingsCheckButtonRefreshesBothRows(t *testing.T) {
	svc := &fakeUpdateService{}
	upstream := &fakeUpstreamService{latestTag: "v1.4.10"}
	a, tt := updatesTestAppWithComponents(t, svc, upstream)
	q := queueUpdates(a)
	showSettingsPage(t, a, tt)
	if err := tt.Click(a.T("updates.check")); err != nil {
		t.Fatalf("click check for updates: %v", err)
	}
	waitFor(t, "panel and upstream checks", func() bool {
		return svc.checkCalls.Load() == 1 && upstream.latestCalls.Load() == 1 && q.pending() >= 2
	})
	q.drain()
	tt.Frame()
	if !tt.HasText(a.T("updates.upToDate")) {
		t.Fatalf("up to date state missing: %v", tt.Texts())
	}
	if !tt.HasText(a.Tf("settings.version", map[string]string{"v": "v1.4.10"})) {
		t.Fatalf("upstream tag missing: %v", tt.Texts())
	}
	if info, ok := tt.AccessByRole(ui.RoleButton, a.T("updates.check")); !ok || info.Disabled {
		t.Fatalf("check button after success = %+v, %v; want enabled", info, ok)
	}
}

func TestSettingsCheckShowsCheckingAndBlocksDuplicate(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	svc := &fakeUpdateService{}
	upstream := &fakeUpstreamService{latestTag: "v1.4.10"}
	svc.checkFn = func(context.Context) (*panelUpdate, error) {
		close(started)
		<-release
		return nil, nil
	}
	a, tt := updatesTestAppWithComponents(t, svc, upstream)
	q := queueUpdates(a)
	showSettingsPage(t, a, tt)
	if err := tt.Click(a.T("updates.check")); err != nil {
		t.Fatalf("click check for updates: %v", err)
	}
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("check did not start")
	}
	tt.Frame()
	info, ok := tt.AccessByRole(ui.RoleButton, a.T("updates.checking"))
	if !ok || !info.Disabled {
		t.Fatalf("checking button = %+v, %v; want disabled", info, ok)
	}
	a.startUpdateCheck()
	time.Sleep(20 * time.Millisecond)
	if got := svc.checkCalls.Load(); got != 1 {
		t.Fatalf("check calls while in flight = %d, want 1", got)
	}
	close(release)
	waitFor(t, "check result", func() bool {
		return upstream.latestCalls.Load() == 1 && q.pending() >= 2
	})
	q.drain()
	tt.Frame()
	if tt.HasText(a.T("updates.checking")) {
		t.Fatalf("checking label stayed after completion: %v", tt.Texts())
	}
	if info, ok := tt.AccessByRole(ui.RoleButton, a.T("updates.check")); !ok || info.Disabled {
		t.Fatalf("check button after completion = %+v, %v; want enabled", info, ok)
	}
}

func TestSettingsStartupCheckUsesInCardState(t *testing.T) {
	svc := &fakeUpdateService{}
	upstream := &fakeUpstreamService{latestTag: "v1.4.10"}
	a, tt := updatesTestAppWithComponents(t, svc, upstream)
	q := queueUpdates(a)
	a.startUpdateCheck()
	waitFor(t, "startup check", func() bool {
		return svc.checkCalls.Load() == 1 && upstream.latestCalls.Load() == 1 && q.pending() >= 2
	})
	q.drain()
	showSettingsPage(t, a, tt)
	if !tt.HasText(a.T("updates.upToDate")) {
		t.Fatalf("startup check state missing: %v", tt.Texts())
	}
	if !tt.HasText(a.Tf("settings.version", map[string]string{"v": "v1.4.10"})) {
		t.Fatalf("startup upstream tag missing: %v", tt.Texts())
	}
	if info, ok := tt.AccessByRole(ui.RoleButton, a.T("updates.check")); !ok || info.Disabled {
		t.Fatalf("check button after startup = %+v, %v; want enabled", info, ok)
	}
}

func TestPanelUpdateCheckFailureShowsInCardAndCanRetry(t *testing.T) {
	var fail atomic.Bool
	fail.Store(true)
	svc := &fakeUpdateService{}
	upstream := &fakeUpstreamService{latestTag: "v1.4.10"}
	svc.checkFn = func(context.Context) (*panelUpdate, error) {
		if fail.Load() {
			return nil, errors.New("network secret")
		}
		return nil, nil
	}
	a, tt := updatesTestAppWithComponents(t, svc, upstream)
	q := queueUpdates(a)
	showSettingsPage(t, a, tt)
	if err := tt.Click(a.T("updates.check")); err != nil {
		t.Fatalf("click check for updates: %v", err)
	}
	waitFor(t, "failed check", func() bool {
		return svc.checkCalls.Load() == 1 && upstream.latestCalls.Load() == 1 && q.pending() >= 2
	})
	q.drain()
	tt.Frame()
	if !tt.HasText(a.T("updates.checkFailed")) {
		t.Fatalf("in-card failure message missing: %v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, a.T("common.dismiss")); ok {
		t.Fatalf("page-level notice shown after failed check: %v", tt.AccessAll())
	}
	if tt.HasText("network secret") {
		t.Fatalf("internal error detail leaked: %v", tt.Texts())
	}
	if !tt.HasText(a.Tf("settings.version", map[string]string{"v": "v1.4.10"})) {
		t.Fatalf("upstream tag missing after panel check failure: %v", tt.Texts())
	}
	if info, ok := tt.AccessByRole(ui.RoleButton, a.T("updates.check")); !ok || info.Disabled {
		t.Fatalf("check button after failure = %+v, %v; want enabled", info, ok)
	}
	fail.Store(false)
	if err := tt.Click(a.T("updates.check")); err != nil {
		t.Fatalf("click retry check: %v", err)
	}
	waitFor(t, "retry check", func() bool {
		return svc.checkCalls.Load() == 2 && upstream.latestCalls.Load() == 2 && q.pending() >= 2
	})
	q.drain()
	tt.Frame()
	if !tt.HasText(a.T("updates.upToDate")) {
		t.Fatalf("up to date state missing after retry: %v", tt.Texts())
	}
	if tt.HasText(a.T("updates.checkFailed")) {
		t.Fatalf("failure message stayed after retry: %v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, a.T("common.dismiss")); ok {
		t.Fatalf("page-level notice shown after retry: %v", tt.AccessAll())
	}
}

func TestSettingsAboutCardShowsPanelAndRepositoryLinks(t *testing.T) {
	a, tt := updatesTestApp(t, &fakeUpdateService{})
	showSettingsPage(t, a, tt)
	for _, want := range []string{
		a.Tf("settings.version", map[string]string{"v": a.version()}),
		a.T("settings.devs"),
		"ed0ard/CS2-Bot-Improver",
		strings.Join(devs, " · "),
	} {
		if !tt.HasText(want) {
			t.Fatalf("missing %q in About card: %v", want, tt.Texts())
		}
	}
	if tt.HasText(a.T("settings.aboutText")) {
		t.Fatalf("description should sit in an info tooltip: %v", tt.Texts())
	}
	descriptions := map[string]bool{}
	for _, info := range tt.AccessAll() {
		if info.Description != "" {
			descriptions[info.Description] = true
		}
	}
	if !descriptions[a.T("settings.aboutText")] {
		t.Fatalf("description tooltip missing: %v", tt.AccessAll())
	}
	panelNameCount := 0
	for _, info := range tt.AccessAll() {
		if info.Role == ui.RoleText && info.Name == appName {
			panelNameCount++
		}
	}
	if panelNameCount < 2 {
		t.Fatalf("panel name shown %d times, want title bar and About card: %v", panelNameCount, tt.Texts())
	}
	for _, tc := range []struct {
		name string
		url  string
	}{
		{a.T("settings.panelRepo"), panelRepoURL},
		{a.T("settings.upstreamRepo"), projectURL},
	} {
		info, ok := tt.AccessByRole(ui.RoleLink, tc.name)
		if !ok {
			t.Fatalf("repository link %q missing: %v", tc.name, tt.AccessAll())
		}
		if !info.Focusable {
			t.Fatalf("repository link %q is not focusable: %+v", tc.name, info)
		}
		if info.Description != "" {
			t.Fatalf("repository link %q description = %q, want empty for duplicate tooltip", tc.name, info.Description)
		}
		if err := tt.Click(tc.name); err != nil {
			t.Fatalf("click repository link %q: %v", tc.name, err)
		}
		tt.Frame()
		if got := tt.OpenedURLs(); len(got) == 0 || got[len(got)-1] != tc.url {
			t.Fatalf("opened URLs = %v, want last %q", got, tc.url)
		}
	}
	if tt.HasText("Open project page") {
		t.Fatalf("old project page label still shown: %v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Open project page"); ok {
		t.Fatalf("old project page button still present: %v", tt.AccessAll())
	}
}

func TestSettingsUpdatesAndAboutActionsStayInRows(t *testing.T) {
	svc := &fakeUpdateService{update: &panelUpdate{Version: "0.2.0"}}
	upstream := &fakeUpstreamService{latestTag: "v1.4.10"}
	a, tt := updatesTestAppWithComponents(t, svc, upstream)
	a.checkUpdatesOnce()
	showSettingsPage(t, a, tt)
	if check, ok := tt.AccessByRole(ui.RoleButton, a.T("updates.check")); !ok || !check.Focusable {
		t.Fatalf("check action missing or not focusable: %+v, %v", check, ok)
	}
	if release, ok := tt.AccessByRole(ui.RoleButton, a.T("updates.open")); !ok || !release.Focusable {
		t.Fatalf("upstream action missing or not focusable: %+v, %v", release, ok)
	}
	updateActions := 0
	for _, info := range tt.AccessAll() {
		if info.Role == ui.RoleButton && info.Name == "Update v0.2.0" {
			if !info.Focusable {
				t.Fatalf("panel update action not focusable: %+v", info)
			}
			updateActions++
		}
	}
	if updateActions < 2 {
		t.Fatalf("panel update actions = %d, want title bar and Updates card: %v", updateActions, tt.AccessAll())
	}
	if !tt.HasText(a.T("settings.about")) {
		t.Fatalf("merged About and Updates card heading missing: %v", tt.Texts())
	}
	if !tt.HasText(upstreamRepoSlug) {
		t.Fatalf("upstream row label missing: %v", tt.Texts())
	}
	for _, name := range []string{a.T("settings.panelRepo"), a.T("settings.upstreamRepo")} {
		link, ok := tt.AccessByRole(ui.RoleLink, name)
		if !ok || !link.Focusable {
			t.Fatalf("repository link %q missing or not focusable: %+v, %v", name, link, ok)
		}
	}
}

func TestUpstreamLookupFailureHidesTagAndLinkWithoutNotice(t *testing.T) {
	svc := &fakeUpdateService{}
	upstream := &fakeUpstreamService{latestErr: errors.New("offline")}
	a, tt := updatesTestAppWithComponents(t, svc, upstream)
	a.checkUpdatesOnce()
	tt.Frame()
	if err := tt.Click("Panel settings"); err != nil {
		t.Fatalf("click settings: %v", err)
	}
	tt.Frame()
	if !tt.HasText(upstreamRepoSlug) {
		t.Fatalf("upstream row missing: %v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, a.T("updates.open")); ok {
		t.Fatalf("upstream link shown without tag: %v", tt.AccessAll())
	}
	if tt.HasText(a.T("updates.checkFailed")) || tt.HasText("offline") {
		t.Fatalf("upstream failure should not show a failure state: %v", tt.Texts())
	}
	if !tt.HasText(a.T("updates.upToDate")) {
		t.Fatalf("panel update state missing after upstream failure: %v", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, a.T("common.dismiss")); ok {
		t.Fatalf("upstream failure should not show a notice: %v", tt.AccessAll())
	}
}

func TestDisabledPanelUpdatesShowNoUpdateAction(t *testing.T) {
	svc := &fakeUpdateService{}
	_, tt := updatesTestApp(t, svc)
	for _, info := range tt.AccessAll() {
		if info.Role == ui.RoleButton && len(info.Name) >= 8 && info.Name[:8] == "Update v" {
			t.Fatalf("panel update action shown with updates disabled: %v", info.Name)
		}
	}
}

func TestMygoUpdateServiceTreatsDisabledUpdatesAsUpToDate(t *testing.T) {
	up, err := mygoUpdateService{}.CheckPanelUpdate(context.Background())
	if err != nil {
		t.Fatalf("CheckPanelUpdate: %v", err)
	}
	if up != nil {
		t.Fatalf("update = %+v, want nil", up)
	}
}
