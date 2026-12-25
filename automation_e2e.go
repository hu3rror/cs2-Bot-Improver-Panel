//go:build e2e

package main

import (
	"github.com/egoist/mygo/apptest"
	_ "github.com/egoist/mygo/plugins/automation"
)

func init() {
	apptest.Install()
}
