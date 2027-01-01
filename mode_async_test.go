package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

func TestAsyncModeTransitionRepeatedClicksKeepLatestTargetAndBlockStart(t *testing.T) {
	a, _, csgo, gameinfo, _ := newModeTransitionApp(t, "online")
	a.modeAsync = true
	q := queueUpdates(a)
	tt := ui.NewTester(a.view, 980, 700)
	tt.Frame()

	prevSync := modeSyncLaunchOptions
	entered := make(chan struct{})
	release := make(chan struct{})
	blocked := true
	modeSyncLaunchOptions = func(csgo string, insecure bool) (int, error) {
		if blocked {
			blocked = false
			close(entered)
			<-release
		}
		return core.SyncLaunchOptions(csgo, insecure)
	}
	t.Cleanup(func() { modeSyncLaunchOptions = prevSync })

	if err := tt.Click("Play against bots"); err != nil {
		t.Fatalf("click Bot mode: %v", err)
	}
	waitFor(t, "async worker enters mode file switch", func() bool {
		if q.pending() > 0 {
			q.drain()
		}
		select {
		case <-entered:
			return true
		default:
			return false
		}
	})
	if a.modeReadiness().canStart {
		t.Fatal("Start CS2 remains enabled during mode transition")
	}
	noticeBefore := a.notice.Peek()
	a.launch()
	if a.notice.Peek() != noticeBefore {
		t.Fatalf("launch attempted during mode transition: notice=%q", a.notice.Peek())
	}
	if err := tt.Click("Online mode"); err != nil {
		t.Fatalf("click Online mode during transition: %v", err)
	}
	if a.modeIdx.Peek() != 0 {
		t.Fatalf("optimistic display after repeated click = %d, want 0", a.modeIdx.Peek())
	}
	close(release)
	drainFlow(t, a, q, "latest target wins", func() bool {
		return !a.modeTransitioning.Peek() && a.currentMode() == "online" && a.modeIdx.Peek() == 0
	})
	info, err := os.ReadFile(gameinfo)
	if err != nil || strings.Contains(string(info), "botprofile.vpk") {
		t.Fatalf("gameinfo after repeated clicks = %q err=%v", info, err)
	}
	if saved, err := core.LoadConfig(a.cfgPath); err != nil || saved.Mode != "online" {
		t.Fatalf("saved mode = %+v err=%v", saved, err)
	}
	if a.modeReadiness().canStart != true {
		t.Fatal("Start CS2 not re-enabled after transition")
	}
	if _, err := os.Stat(filepath.Join(csgo, "gameinfo.gi")); err != nil {
		t.Fatal(err)
	}
}

func TestAsyncModeTransitionCancelsBeforeFileWrite(t *testing.T) {
	a, _, _, gameinfo, _ := newModeTransitionApp(t, "online")
	a.modeAsync = true
	q := queueUpdates(a)
	tt := ui.NewTester(a.view, 980, 700)
	tt.Frame()
	if err := tt.Click("Play against bots"); err != nil {
		t.Fatalf("click Bot mode: %v", err)
	}
	if err := tt.Click("Online mode"); err != nil {
		t.Fatalf("click Online mode before worker commits: %v", err)
	}
	drainFlow(t, a, q, "cancelled target skipped", func() bool {
		return !a.modeTransitioning.Peek() && a.currentMode() == "online" && a.modeIdx.Peek() == 0
	})
	info, err := os.ReadFile(gameinfo)
	if err != nil || strings.Contains(string(info), "botprofile.vpk") {
		t.Fatalf("gameinfo = %q err=%v", info, err)
	}
	if saved, err := core.LoadConfig(a.cfgPath); err != nil || saved.Mode != "online" {
		t.Fatalf("config = %+v err=%v", saved, err)
	}
}

func TestAsyncModeTransitionSetModeFailureRollsBackAndRevertsDisplay(t *testing.T) {
	a, _, _, gameinfo, localConfig := newModeTransitionApp(t, "bots")
	a.modeAsync = true
	q := queueUpdates(a)
	beforeInfo, _ := os.ReadFile(gameinfo)
	beforeLocal, _ := os.ReadFile(localConfig)
	prev := setGameMode
	t.Cleanup(func() { setGameMode = prev })
	setGameMode = func(string, string) error { return errors.New("set mode failed") }
	tt := ui.NewTester(a.view, 980, 700)
	tt.Frame()
	if err := tt.Click("Online mode"); err != nil {
		t.Fatalf("click Online mode: %v", err)
	}
	if a.modeIdx.Peek() != 0 {
		t.Fatalf("optimistic modeIdx = %d, want 0", a.modeIdx.Peek())
	}
	drainFlow(t, a, q, "failed transition rolled back", func() bool {
		return !a.modeTransitioning.Peek() && a.errOpen.Peek()
	})
	if a.cfg.Mode != "bots" || a.modeIdx.Peek() != 1 || a.currentMode() != "bots" {
		t.Fatalf("state after failure cfg=%q idx=%d mode=%q", a.cfg.Mode, a.modeIdx.Peek(), a.currentMode())
	}
	afterInfo, _ := os.ReadFile(gameinfo)
	afterLocal, _ := os.ReadFile(localConfig)
	if string(afterInfo) != string(beforeInfo) || string(afterLocal) != string(beforeLocal) {
		t.Fatal("mode files changed on failed switch")
	}
	if saved, err := core.LoadConfig(a.cfgPath); err != nil || saved.Mode != "bots" {
		t.Fatalf("saved config = %+v err=%v", saved, err)
	}
}

func TestAsyncModeTransitionLaunchOptionsFailureRestoresPartialWrite(t *testing.T) {
	a, _, _, gameinfo, localConfig := newModeTransitionApp(t, "bots")
	a.modeAsync = true
	q := queueUpdates(a)
	beforeInfo, _ := os.ReadFile(gameinfo)
	beforeLocal, _ := os.ReadFile(localConfig)
	prev := modeSyncLaunchOptions
	t.Cleanup(func() { modeSyncLaunchOptions = prev })
	modeSyncLaunchOptions = func(csgo string, insecure bool) (int, error) {
		updated, err := core.SyncLaunchOptions(csgo, insecure)
		if err != nil {
			return updated, err
		}
		return updated, errors.New("launch options failed after write")
	}
	tt := ui.NewTester(a.view, 980, 700)
	tt.Frame()
	if err := tt.Click("Online mode"); err != nil {
		t.Fatalf("click Online mode: %v", err)
	}
	drainFlow(t, a, q, "launch failure rolled back", func() bool {
		return !a.modeTransitioning.Peek() && a.errOpen.Peek()
	})
	if a.cfg.Mode != "bots" || a.modeIdx.Peek() != 1 {
		t.Fatalf("state after launch failure cfg=%q idx=%d", a.cfg.Mode, a.modeIdx.Peek())
	}
	afterInfo, _ := os.ReadFile(gameinfo)
	afterLocal, _ := os.ReadFile(localConfig)
	if string(afterInfo) != string(beforeInfo) || string(afterLocal) != string(beforeLocal) {
		t.Fatal("files not restored after launch options failure")
	}
	if saved, err := core.LoadConfig(a.cfgPath); err != nil || saved.Mode != "bots" {
		t.Fatalf("saved config = %+v err=%v", saved, err)
	}
}

func TestAsyncModeTransitionNoOverlapOnRapidClicks(t *testing.T) {
	a, _, _, gameinfo, _ := newModeTransitionApp(t, "online")
	a.modeAsync = true
	q := queueUpdates(a)
	var active, maxActive int
	prevSync := modeSyncLaunchOptions
	modeSyncLaunchOptions = func(csgo string, insecure bool) (int, error) {
		active++
		if active > maxActive {
			maxActive = active
		}
		time.Sleep(5 * time.Millisecond)
		active--
		return prevSync(csgo, insecure)
	}
	t.Cleanup(func() { modeSyncLaunchOptions = prevSync })
	tt := ui.NewTester(a.view, 980, 700)
	tt.Frame()
	for i := 0; i < 10; i++ {
		label := "Play against bots"
		if i%2 == 1 {
			label = "Online mode"
		}
		if err := tt.Click(label); err != nil {
			t.Fatalf("click %s: %v", label, err)
		}
		if q.pending() > 0 {
			q.drain()
		}
	}
	drainFlow(t, a, q, "rapid clicks converge", func() bool {
		return !a.modeTransitioning.Peek() && !a.pendingMode.Peek() && a.cfg.Mode == a.currentMode()
	})
	if maxActive > 1 {
		t.Fatalf("overlapping mode writes: maxActive=%d", maxActive)
	}
	saved, err := core.LoadConfig(a.cfgPath)
	if err != nil || saved.Mode != a.currentMode() {
		t.Fatalf("config/file mismatch saved=%+v fileMode=%q err=%v", saved, a.currentMode(), err)
	}
	info, _ := os.ReadFile(gameinfo)
	expectBots := a.currentMode() == "bots"
	if strings.Contains(string(info), "botprofile.vpk") != expectBots {
		t.Fatalf("gameinfo mode mismatch current=%q info=%s", a.currentMode(), info)
	}
}
