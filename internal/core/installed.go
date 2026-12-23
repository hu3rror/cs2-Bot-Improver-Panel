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
		report := InspectCompatibility(csgo, e.Probes)
		if report.Supported {
			return e, true
		}
		log.Printf("upstream patch %s incompatible with CS2 build %s: %s", e.Tag, info.BuildID, report.LogText())
	}
	return CatalogEntry{}, false
}

type FailedProbe struct {
	Name   string
	Detail string
}

type InstalledPatchReport struct {
	Installed     InstalledPatch
	BuildID       string
	MetadataMatch bool
	ProbeTotal    int
	ProbePassed   int
	FailedProbes  []FailedProbe
	Verified      bool
}

func InspectInstalledPatch(csgo string, c Catalog) InstalledPatchReport {
	report := InstalledPatchReport{Installed: DetectInstalledPatch(csgo, c)}
	if csgo == "" || !IsCSGO(csgo) {
		return report
	}
	info, infoErr := InspectCS2Info(csgo)
	if infoErr == nil {
		report.BuildID = info.BuildID
	} else {
		log.Printf("installed patch check: %v", infoErr)
	}
	if report.Installed.State != InstalledStateInstalled {
		return report
	}
	var entry CatalogEntry
	found := false
	for _, candidate := range c.Entries {
		if candidate.Tag == report.Installed.Tag {
			entry = candidate
			found = true
			break
		}
	}
	if !found {
		return report
	}
	if infoErr == nil {
		report.MetadataMatch = entryMatchesInfo(entry, info)
	}
	report.ProbeTotal = len(entry.Probes)
	compat := InspectCompatibility(csgo, entry.Probes)
	if len(entry.Probes) > 0 && len(compat.Checks) >= 2 {
		checks := compat.Checks[2:]
		if last := checks[len(checks)-1]; last.Name == "signatures" && last.Supported {
			checks = checks[:len(checks)-1]
		}
		for _, check := range checks {
			report.FailedProbes = append(report.FailedProbes, FailedProbe{Name: check.Name, Detail: check.Detail})
		}
		report.ProbePassed = report.ProbeTotal - len(report.FailedProbes)
	}
	report.Verified = report.MetadataMatch && compat.Supported
	return report
}
