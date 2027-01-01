//go:build linux

package main

import (
	"os"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

func TestAsyncModeTransitionPendingTargetWhileCS2Running(t *testing.T) {
	a, _, _, gameinfo, _ := newModeTransitionApp(t, "online")
	a.modeAsync = true
	q := queueUpdates(a)
	cmd := startDeferredModeCS2Process(t)
	tt := ui.NewTester(a.view, 980, 700)
	tt.Frame()
	if err := tt.Click("Play against bots"); err != nil {
		t.Fatalf("click Bot mode while CS2 running: %v", err)
	}
	q.drain()
	if !a.pendingMode.Peek() || a.pendingModeTarget != "bots" || a.modeIdx.Peek() != 1 {
		t.Fatalf("pending=%v target=%q idx=%d", a.pendingMode.Peek(), a.pendingModeTarget, a.modeIdx.Peek())
	}
	if info, _ := os.ReadFile(gameinfo); strings.Contains(string(info), "botprofile.vpk") {
		t.Fatalf("gameinfo changed while CS2 running: %s", info)
	}
	if saved, err := core.LoadConfig(a.cfgPath); err != nil || !saved.Pending.Mode || saved.Pending.ModeTarget != "bots" || saved.Mode != "online" {
		t.Fatalf("saved pending config = %+v err=%v", saved, err)
	}
	stopDeferredModeCS2Process(t, cmd)
	a.refresh(false)
	drainFlow(t, a, q, "pending transition after CS2 exit", func() bool {
		return !a.pendingMode.Peek() && !a.modeTransitioning.Peek() && a.currentMode() == "bots" && a.cfg.Mode == "bots"
	})
	if info, _ := os.ReadFile(gameinfo); !strings.Contains(string(info), "botprofile.vpk") {
		t.Fatalf("gameinfo not switched after pending: %s", info)
	}
	if saved, err := core.LoadConfig(a.cfgPath); err != nil || saved.Mode != "bots" || saved.Pending.Mode {
		t.Fatalf("saved config = %+v err=%v", saved, err)
	}
}

func TestAsyncModeTransitionDefersWhenCS2StartsDuringPrecondition(t *testing.T) {
	a, svc, _, gameinfo, _ := newModeTransitionApp(t, "online")
	a.modeAsync = true
	q := queueUpdates(a)
	entered := make(chan struct{})
	release := make(chan struct{})
	prevInspect := svc.inspectFn
	svc.inspectFn = func(csgo string, catalog core.Catalog) core.UpstreamPatchInspection {
		close(entered)
		<-release
		return prevInspect(csgo, catalog)
	}
	t.Cleanup(func() { svc.inspectFn = prevInspect })
	tt := ui.NewTester(a.view, 980, 700)
	tt.Frame()
	if err := tt.Click("Play against bots"); err != nil {
		t.Fatalf("click Bot mode: %v", err)
	}
	waitFor(t, "worker in upstream precondition", func() bool {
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
	cmd := startDeferredModeCS2Process(t)
	close(release)
	drainFlow(t, a, q, "CS2 start defers pending target", func() bool {
		return !a.modeTransitioning.Peek() && a.pendingMode.Peek()
	})
	if info, _ := os.ReadFile(gameinfo); strings.Contains(string(info), "botprofile.vpk") {
		t.Fatalf("gameinfo changed although CS2 started: %s", info)
	}
	if a.pendingModeTarget != "bots" || a.cfg.Mode != "online" {
		t.Fatalf("pending target=%q cfg=%q", a.pendingModeTarget, a.cfg.Mode)
	}
	if saved, err := core.LoadConfig(a.cfgPath); err != nil || !saved.Pending.Mode || saved.Pending.ModeTarget != "bots" {
		t.Fatalf("saved pending = %+v err=%v", saved, err)
	}
	svc.inspectFn = prevInspect
	stopDeferredModeCS2Process(t, cmd)
	a.refresh(false)
	drainFlow(t, a, q, "deferred target applies after CS2 exit", func() bool {
		return !a.pendingMode.Peek() && !a.modeTransitioning.Peek() && a.currentMode() == "bots"
	})
}
