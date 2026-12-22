//go:build windows

package core

import (
	"os"
	"strings"
	"testing"
)

func requireIsolatedSteam(t *testing.T) {
	t.Helper()
	var real []string
	for _, root := range steamRegistryRoots() {
		if _, err := os.Stat(root); err == nil {
			real = append(real, root)
		}
	}
	if len(real) > 0 {
		t.Skipf("real Steam installation discovered through Windows registry roots (%s); cannot isolate Steam configuration", strings.Join(real, ", "))
	}
}
