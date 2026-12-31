//go:build linux

package main

import (
	"testing"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

func TestDeferredModeTransitionToBotLinksLocalSkinsAfterCS2Exits(t *testing.T) {
	a, _, st, cfgPath, _ := newLocalSkinsFeatureSeam(t, "online", true, true, false, false)
	q := queueUpdates(a)
	a.refresh(true)
	drainLocalSkinsFeatureUI(t, a, q, "startup stored install", func() bool {
		return st.installCalls == 1 && st.installed && !st.enabled && !a.localSkinsInstalling.Peek() && q.pending() == 0
	})
	cmd := startDeferredModeCS2Process(t)
	tt, ctx := newDeferredModeTester(a)
	if err := tt.Click("Play against bots"); err != nil {
		t.Fatalf("switch to bots while CS2 runs: %v", err)
	}
	if st.linkCalls != 0 || st.installCalls != 1 || a.mode.Peek().Current != "online" || !a.pendingMode.Peek() || a.pendingModeTarget != "bots" {
		t.Fatalf("pending state linkCalls=%d installCalls=%d mode=%q pending=%v target=%q", st.linkCalls, st.installCalls, a.mode.Peek().Current, a.pendingMode.Peek(), a.pendingModeTarget)
	}
	stopDeferredModeCS2Process(t, cmd)
	refreshDeferredModeInUI(tt, ctx, a)
	drainLocalSkinsFeatureUI(t, a, q, "deferred bot link", func() bool {
		return st.linkCalls == 1 && st.enabled && !a.localSkinsInstalling.Peek() && q.pending() == 0
	})
	if a.mode.Peek().Current != "bots" || !st.installed || !st.enabled || a.pendingMode.Peek() {
		t.Fatalf("after CS2 exit mode=%q installed=%v enabled=%v pending=%v", a.mode.Peek().Current, st.installed, st.enabled, a.pendingMode.Peek())
	}
	saved, err := core.LoadConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if saved.Mode != "bots" || !saved.LocalSkinsFeatureEnabled || !saved.LocalSkinsBotLoad || saved.Pending.ModeTarget != "" {
		t.Fatalf("saved config after deferred switch = %+v", saved)
	}
}
