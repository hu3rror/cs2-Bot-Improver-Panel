package core

import (
	"os"
	"path/filepath"
)

const (
	InstalledStateInstalled    = "installed"
	InstalledStateNotInstalled = "not_installed"
	InstalledStateUnknown      = "unknown"
)

type InstalledPatch struct {
	Tag   string `json:"tag,omitempty"`
	State string `json:"state"`
}

func DetectInstalledPatch(csgo string, c Catalog) InstalledPatch {
	if csgo == "" || !IsCSGO(csgo) {
		return InstalledPatch{State: InstalledStateNotInstalled}
	}
	anyMarker := false
	for _, e := range c.Entries {
		if entryInstalled(csgo, e) {
			return InstalledPatch{Tag: e.Tag, State: InstalledStateInstalled}
		}
		for _, m := range e.Markers {
			if info, err := os.Stat(filepath.Join(csgo, filepath.FromSlash(m.Path))); err == nil && info.Mode().IsRegular() {
				anyMarker = true
			}
		}
	}
	if anyMarker {
		return InstalledPatch{State: InstalledStateUnknown}
	}
	return InstalledPatch{State: InstalledStateNotInstalled}
}

func FindVerifiedEntry(csgo string, c Catalog) (CatalogEntry, bool) {
	info, err := InspectCS2Info(csgo)
	if err != nil {
		return CatalogEntry{}, false
	}
	for _, e := range c.Entries {
		if !entryMatchesInfo(e, info) {
			continue
		}
		if InspectCompatibility(csgo, e.Probes).Supported {
			return e, true
		}
	}
	return CatalogEntry{}, false
}
