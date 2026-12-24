package core

import (
	"log"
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
	platform := DetectCS2Platform(csgo)
	anyMarker := false
	for _, e := range c.Entries {
		ep, err := NormalizePlatform(e.Platform)
		if err != nil || ep != platform {
			continue
		}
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

type UpstreamPatchInspection struct {
	Installed     InstalledPatch
	Platform      string
	BuildID       string
	MetadataMatch bool
	Compatibility CompatibilityReport
	Verified      bool
	VerifiedEntry *CatalogEntry
}

func InspectUpstreamPatch(csgo string, c Catalog) UpstreamPatchInspection {
	inspection := UpstreamPatchInspection{Installed: DetectInstalledPatch(csgo, c)}
	if csgo == "" || !IsCSGO(csgo) {
		return inspection
	}
	platform := DetectCS2Platform(csgo)
	inspection.Platform = platform
	cache := newInspectionFileCache()
	defer cache.close()
	info, infoErr := inspectCS2Info(cache, csgo)
	if infoErr == nil {
		inspection.BuildID = info.BuildID
	} else {
		log.Printf("installed patch check: %v", infoErr)
	}
	installedIndex := -1
	if inspection.Installed.State == InstalledStateInstalled {
		for i, candidate := range c.Entries {
			cp, err := NormalizePlatform(candidate.Platform)
			if err == nil && cp == platform && candidate.Tag == inspection.Installed.Tag {
				installedIndex = i
				break
			}
		}
	}
	if installedIndex >= 0 {
		entry := c.Entries[installedIndex]
		if infoErr == nil {
			inspection.MetadataMatch = entryMatchesInfo(entry, info)
		}
		inspection.Compatibility = inspectCompatibility(cache, csgo, entry.Probes)
		inspection.Verified = inspection.MetadataMatch && inspection.Compatibility.Supported
	}
	if infoErr != nil {
		return inspection
	}
	for i, e := range c.Entries {
		ep, err := NormalizePlatform(e.Platform)
		if err != nil || ep != platform {
			continue
		}
		if !entryMatchesInfo(e, info) {
			continue
		}
		var report CompatibilityReport
		if i == installedIndex {
			report = inspection.Compatibility
		} else {
			report = inspectCompatibility(cache, csgo, e.Probes)
		}
		if report.Supported {
			selected := e
			inspection.VerifiedEntry = &selected
			break
		}
		log.Printf("upstream patch %s incompatible with CS2 build %s: %s", e.Tag, info.BuildID, report.LogText())
	}
	return inspection
}
