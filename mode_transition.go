package main

import "github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"

func (a *App) applyPendingModeTransition(csgo string) {
	target := a.pendingModeTarget
	if !a.pendingMode.Peek() || target == "" || csgo == "" || core.CS2Running() {
		return
	}
	a.resetPendingMode()
	from := a.currentMode()
	if target == from {
		a.saveConfig()
		return
	}
	a.runModeTransition(from, target, csgo)
}
