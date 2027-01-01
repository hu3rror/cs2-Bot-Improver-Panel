package core

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const (
	LocalSkinPluginStateNotInstalled = "not_installed"
	LocalSkinPluginStateStored       = "stored"
	LocalSkinPluginStateDisabled     = "disabled"
	LocalSkinPluginStateEnabled      = "enabled"
	LocalSkinPluginStateBroken       = "broken"
	LocalSkinPluginStateOutdated     = "outdated"
)

type LocalSkinPluginStatus struct {
	Component          string   `json:"component"`
	State              string   `json:"state"`
	Installed          bool     `json:"installed"`
	Enabled            bool     `json:"enabled"`
	LinksPresent       bool     `json:"links_present,omitempty"`
	DefaultDisabled    bool     `json:"default_disabled"`
	LegacyAddonsLayout bool     `json:"legacy_addons_layout,omitempty"`
	Detail             string   `json:"detail,omitempty"`
	BrokenPaths        []string `json:"broken_paths,omitempty"`
}

type LocalSkinsInspection struct {
	Plugin        LocalSkinPluginStatus        `json:"plugin"`
	Legacy        LocalSkinLegacyInspection    `json:"legacy"`
	Payload       LocalSkinPluginPayloadStatus `json:"payload"`
	Compatibility LocalSkinCompatibilityStatus `json:"compatibility"`
	SteamIDs      SteamIDDetection             `json:"steam_ids"`
	CS2Running    bool                         `json:"cs2_running"`
	StorePath     string                       `json:"store_path,omitempty"`
}

func localSkinManifestFileProblems(csgo string, manifest ComponentManifest) []string {
	problems := make([]string, 0)
	files := make([]ManifestFile, 0, len(manifest.OwnedFiles)+len(manifest.GeneratedFiles))
	files = append(files, manifest.OwnedFiles...)
	files = append(files, manifest.GeneratedFiles...)
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	seen := map[string]bool{}
	for _, f := range files {
		key := strings.ToLower(f.Path)
		if seen[key] {
			continue
		}
		seen[key] = true
		target := filepath.Join(csgo, filepath.FromSlash(f.Path))
		info, err := os.Lstat(target)
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s (missing)", f.Path))
			continue
		}
		if !info.Mode().IsRegular() {
			problems = append(problems, fmt.Sprintf("%s (not a regular file)", f.Path))
			continue
		}
		size, sum, err := fileChecksum(target)
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s (unreadable)", f.Path))
			continue
		}
		if (f.Size > 0 && size != f.Size) || (f.SHA256 != "" && !strings.EqualFold(sum, f.SHA256)) {
			problems = append(problems, fmt.Sprintf("%s (modified)", f.Path))
		}
	}
	return problems
}

func localSkinManifestOutdated(manifest ComponentManifest) bool {
	return manifest.Version != LocalSkinPluginVersion ||
		manifest.Tag != LocalSkinPluginVersion ||
		!strings.EqualFold(manifest.PayloadSHA256, LocalSkinPluginArchiveSHA256)
}

func localSkinOutdatedDetail(manifest ComponentManifest) string {
	installed := manifest.Version
	if installed == "" {
		installed = manifest.Tag
	}
	if installed == "" {
		installed = "unknown"
	}
	return fmt.Sprintf("Installed Local skin plugin %s is outdated (bundled %s). Enable or repair the Local skin plugin to update.", installed, LocalSkinPluginVersion)
}

func InspectLocalSkins(csgo, stateDir string) LocalSkinsInspection {
	return InspectLocalSkinsWithRunning(csgo, stateDir, upstreamCS2Running())
}

func InspectLocalSkinsWithRunning(csgo, stateDir string, running bool) LocalSkinsInspection {
	manifest, found, err := LoadComponentManifest(stateDir, LocalSkinPluginComponentID)
	status := LocalSkinPluginStatus{
		Component:       LocalSkinPluginComponentID,
		State:           LocalSkinPluginStateNotInstalled,
		DefaultDisabled: true,
	}
	switch {
	case err != nil:
		status.State = LocalSkinPluginStateBroken
		status.Detail = err.Error()
	case found:
		status.Installed = true
		hiddenStore := localSkinManifestUsesHiddenStore(manifest)
		status.LegacyAddonsLayout = !hiddenStore
		linksActive := hiddenStore && localSkinLinksActive(csgo)
		if hiddenStore {
			status.Enabled = linksActive
			status.LinksPresent = localSkinLinksPresent(csgo, manifest)
		} else {
			status.Enabled = manifest.Enabled
		}
		if problems := localSkinManifestFileProblems(csgo, manifest); len(problems) > 0 {
			if !hiddenStore {
				status.Enabled = false
			}
			status.State = LocalSkinPluginStateBroken
			status.BrokenPaths = problems
			status.Detail = fmt.Sprintf("Installed Local skin plugin files are missing or modified: %s. Repair or reinstall the Local skin plugin.", strings.Join(problems, ", "))
		} else if localSkinManifestOutdated(manifest) {
			if !hiddenStore {
				status.Enabled = false
			}
			status.State = LocalSkinPluginStateOutdated
			status.Detail = localSkinOutdatedDetail(manifest)
		} else if hiddenStore {
			if linksActive {
				status.State = LocalSkinPluginStateEnabled
			} else {
				status.State = LocalSkinPluginStateStored
			}
		} else if manifest.Enabled {
			status.State = LocalSkinPluginStateEnabled
		} else {
			status.State = LocalSkinPluginStateDisabled
		}
	}
	return LocalSkinsInspection{
		Plugin:        status,
		Payload:       BundledLocalSkinPluginPayload(),
		Compatibility: InspectLocalSkinCompatibility(csgo, stateDir),
		SteamIDs:      DetectLocalSteamAccounts(csgo),
		CS2Running:    running,
		StorePath:     SkinStorePath(stateDir),
		Legacy:        inspectLegacyLocalSkinInventories(csgo, stateDir),
	}
}
