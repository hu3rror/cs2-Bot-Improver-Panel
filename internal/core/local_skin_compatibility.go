package core

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

const (
	LocalSkinSupportedCS2BuildID                      = "27459479"
	LocalSkinSupportedCS2PatchVersion                 = "1.42.0.2"
	LocalSkinSupportedCS2SourceRevision               = "11349698"
	LocalSkinRequiredRuntimeName                      = "CounterStrikeSharp"
	LocalSkinRequiredRuntimeVersion                   = "1.0.381"
	LocalSkinPluginAPIVersion                         = "1.0.380"
	LocalSkinRuntimeAPIUnverified                     = "unverified"
	LocalSkinCompatibilityReasonMissingUpstreamPatch  = "missing_upstream_patch"
	LocalSkinCompatibilityReasonMissingRuntime        = "missing_runtime"
	LocalSkinCompatibilityReasonRuntimeIncompatible   = "runtime_incompatible"
	LocalSkinCompatibilityReasonPlatformMismatch      = "platform_mismatch"
	LocalSkinCompatibilityReasonBuildMismatch         = "build_mismatch"
	LocalSkinCompatibilityReasonProbeFailure          = "probe_failure"
	LocalSkinCompatibilityReasonDescriptorUnavailable = "descriptor_unavailable"
	LocalSkinCompatibilityReasonPluginStateInvalid    = "plugin_state_invalid"
)

type LocalSkinCS2BuildMetadata struct {
	BuildID        string `json:"build_id"`
	PatchVersion   string `json:"patch_version"`
	SourceRevision string `json:"source_revision"`
}

type LocalSkinRuntimeDependency struct {
	Name             string `json:"name"`
	Version          string `json:"version"`
	PluginAPI        string `json:"plugin_api"`
	APICompatibility string `json:"api_compatibility"`
	Path             string `json:"path"`
}

type LocalSkinCompatibilityDescriptor struct {
	Component                string                     `json:"component"`
	PluginVersion            string                     `json:"plugin_version"`
	Platform                 string                     `json:"platform"`
	CS2Build                 LocalSkinCS2BuildMetadata  `json:"cs2_build"`
	RuntimeDependency        LocalSkinRuntimeDependency `json:"runtime_dependency"`
	Dependencies             []string                   `json:"dependencies"`
	Probes                   []Probe                    `json:"probes"`
	NumericOffsetCount       int                        `json:"numeric_offset_count"`
	NumericOffsetsVerifiable bool                       `json:"numeric_offsets_verifiable"`
}

type LocalSkinBlockingReason struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type LocalSkinDependencyStatus struct {
	UpstreamPatchInstalled bool `json:"upstream_patch_installed"`
	RuntimeInstalled       bool `json:"runtime_installed"`
}

type LocalSkinCompatibilityStatus struct {
	Compatible      bool                             `json:"compatible"`
	Platform        string                           `json:"platform"`
	PlatformMatch   bool                             `json:"platform_match"`
	BuildMatch      bool                             `json:"build_match"`
	ProbesPassed    bool                             `json:"probes_passed"`
	Descriptor      LocalSkinCompatibilityDescriptor `json:"descriptor"`
	Dependencies    LocalSkinDependencyStatus        `json:"dependencies"`
	BlockingReasons []LocalSkinBlockingReason        `json:"blocking_reasons"`
}

var (
	localSkinCompatibilityOnce  sync.Once
	localSkinCompatibilityCache []LocalSkinCompatibilityDescriptor
	localSkinCompatibilityErr   error
)

func localSkinRuntimePath(platform string) string {
	if platform == PlatformLinux {
		return "addons/counterstrikesharp/bin/linuxsteamrt64/counterstrikesharp.so"
	}
	return "addons/counterstrikesharp/bin/win64/counterstrikesharp.dll"
}

func countNumericOffsetGroups(value any) int {
	switch v := value.(type) {
	case map[string]any:
		count := 0
		if _, ok := v["offsets"]; ok {
			count++
		}
		for _, child := range v {
			count += countNumericOffsetGroups(child)
		}
		return count
	case []any:
		count := 0
		for _, child := range v {
			count += countNumericOffsetGroups(child)
		}
		return count
	default:
		return 0
	}
}

func buildLocalSkinCompatibilityDescriptors() ([]LocalSkinCompatibilityDescriptor, error) {
	zr, err := zip.NewReader(bytes.NewReader(localSkinPluginArchive), int64(len(localSkinPluginArchive)))
	if err != nil {
		return nil, fmt.Errorf("open bundled local skin plugin archive: %w", err)
	}
	var rel string
	var value any
	offsetCount := 0
	for _, zf := range zr.File {
		name := strings.ReplaceAll(zf.Name, "\\", "/")
		if zf.FileInfo().IsDir() || !isGamedataFile(name) {
			continue
		}
		rc, err := zf.Open()
		if err != nil {
			return nil, fmt.Errorf("open %s: %w", name, err)
		}
		data, err := io.ReadAll(io.LimitReader(rc, 4<<20))
		closeErr := rc.Close()
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", name, err)
		}
		if closeErr != nil {
			return nil, fmt.Errorf("close %s: %w", name, closeErr)
		}
		data = bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf})
		if err := json.Unmarshal(data, &value); err != nil {
			return nil, fmt.Errorf("parse %s: %w", name, err)
		}
		rel = name
		offsetCount = countNumericOffsetGroups(value)
		break
	}
	if rel == "" {
		return nil, fmt.Errorf("bundled local skin plugin has no gamedata")
	}
	descriptors := make([]LocalSkinCompatibilityDescriptor, 0, 2)
	for _, platform := range []string{PlatformWindows, PlatformLinux} {
		var probes []Probe
		if err := collectProbesForPlatform(rel, value, nil, "", &probes, platform); err != nil {
			return nil, err
		}
		sort.Slice(probes, func(i, j int) bool { return probes[i].Name < probes[j].Name })
		if len(probes) == 0 {
			return nil, fmt.Errorf("bundled local skin plugin has no %s probes", platform)
		}
		descriptors = append(descriptors, LocalSkinCompatibilityDescriptor{
			Component:     LocalSkinPluginComponentID,
			PluginVersion: LocalSkinPluginVersion,
			Platform:      platform,
			CS2Build: LocalSkinCS2BuildMetadata{
				BuildID:        LocalSkinSupportedCS2BuildID,
				PatchVersion:   LocalSkinSupportedCS2PatchVersion,
				SourceRevision: LocalSkinSupportedCS2SourceRevision,
			},
			RuntimeDependency: LocalSkinRuntimeDependency{
				Name:             LocalSkinRequiredRuntimeName,
				Version:          LocalSkinRequiredRuntimeVersion,
				PluginAPI:        LocalSkinPluginAPIVersion,
				APICompatibility: LocalSkinRuntimeAPIUnverified,
				Path:             localSkinRuntimePath(platform),
			},
			Dependencies:             []string{UpstreamPatchComponentID},
			Probes:                   probes,
			NumericOffsetCount:       offsetCount,
			NumericOffsetsVerifiable: false,
		})
	}
	return descriptors, nil
}

func cloneLocalSkinCompatibilityDescriptor(descriptor LocalSkinCompatibilityDescriptor) LocalSkinCompatibilityDescriptor {
	descriptor.Dependencies = append([]string(nil), descriptor.Dependencies...)
	descriptor.Probes = append([]Probe(nil), descriptor.Probes...)
	return descriptor
}

func localSkinCompatibilityDescriptors() ([]LocalSkinCompatibilityDescriptor, error) {
	localSkinCompatibilityOnce.Do(func() {
		localSkinCompatibilityCache, localSkinCompatibilityErr = buildLocalSkinCompatibilityDescriptors()
	})
	return localSkinCompatibilityCache, localSkinCompatibilityErr
}

func LocalSkinCompatibilityDescriptors() ([]LocalSkinCompatibilityDescriptor, error) {
	descriptors, err := localSkinCompatibilityDescriptors()
	if err != nil {
		return nil, err
	}
	out := make([]LocalSkinCompatibilityDescriptor, 0, len(descriptors))
	for _, descriptor := range descriptors {
		out = append(out, cloneLocalSkinCompatibilityDescriptor(descriptor))
	}
	return out, nil
}

func LocalSkinCompatibilityDescriptorForPlatform(platform string) (LocalSkinCompatibilityDescriptor, bool, error) {
	normalized, err := NormalizePlatform(platform)
	if err != nil {
		return LocalSkinCompatibilityDescriptor{}, false, nil
	}
	descriptors, buildErr := localSkinCompatibilityDescriptors()
	if buildErr != nil {
		return LocalSkinCompatibilityDescriptor{}, false, buildErr
	}
	for _, descriptor := range descriptors {
		if descriptor.Platform == normalized {
			return cloneLocalSkinCompatibilityDescriptor(descriptor), true, nil
		}
	}
	return LocalSkinCompatibilityDescriptor{}, false, nil
}

func localSkinRuntimeCheck(csgo, runtimePath, version string) (bool, string) {
	if csgo == "" {
		return false, "missing"
	}
	fullPath := filepath.Join(csgo, filepath.FromSlash(runtimePath))
	info, err := os.Stat(fullPath)
	if os.IsNotExist(err) {
		return false, "missing"
	}
	if err != nil {
		return false, "incompatible"
	}
	if !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > 64<<20 {
		return false, "incompatible"
	}
	data, err := os.ReadFile(fullPath)
	if err != nil || !localSkinRuntimeHasVersion(data, version) {
		return false, "incompatible"
	}
	return true, ""
}

func localSkinRuntimeVersionBoundary(data, needle []byte, unit, at int) bool {
	if unit == 2 && at%2 != 0 {
		return false
	}
	if at >= unit {
		prev := data[at-unit]
		if (prev >= '0' && prev <= '9') || prev == '.' {
			return false
		}
	}
	next := at + len(needle)
	if next < len(data) {
		after := data[next]
		if (after >= '0' && after <= '9') || after == '.' {
			return false
		}
	}
	return true
}

func localSkinRuntimeHasVersion(data []byte, version string) bool {
	for _, unit := range []int{1, 2} {
		needle := make([]byte, 0, len(version)*unit)
		for i := 0; i < len(version); i++ {
			needle = append(needle, version[i])
			for pad := 1; pad < unit; pad++ {
				needle = append(needle, 0)
			}
		}
		for start := 0; start+len(needle) <= len(data); {
			offset := bytes.Index(data[start:], needle)
			if offset < 0 {
				break
			}
			at := start + offset
			if localSkinRuntimeVersionBoundary(data, needle, unit, at) {
				return true
			}
			start = at + 1
		}
	}
	return false
}

func localSkinManifestPlatformMatches(manifest ComponentManifest, platform string) bool {
	manifestPlatform, err := NormalizePlatform(manifest.Platform)
	return err == nil && manifestPlatform == platform
}

func localSkinProbeFailureMessage(report CompatibilityReport) string {
	passed, total := 0, len(report.Probes)
	var failed []string
	for _, probe := range report.Probes {
		if probe.Supported {
			passed++
			continue
		}
		if len(failed) < 3 {
			failed = append(failed, probe.Name)
		}
	}
	message := fmt.Sprintf("Plugin signature probes failed: %d of %d passed.", passed, total)
	if len(failed) > 0 {
		message += " Failed probes: " + strings.Join(failed, ", ") + "."
	}
	return message + " Reinstall the verified Upstream patch or update the plugin."
}

func InspectLocalSkinCompatibility(csgo, stateDir string) LocalSkinCompatibilityStatus {
	platform := DetectCS2Platform(csgo)
	result := LocalSkinCompatibilityStatus{Platform: platform}
	addReason := func(code, message string) {
		result.BlockingReasons = append(result.BlockingReasons, LocalSkinBlockingReason{Code: code, Message: message})
	}
	descriptor, ok, descriptorErr := LocalSkinCompatibilityDescriptorForPlatform(platform)
	if descriptorErr != nil {
		addReason(LocalSkinCompatibilityReasonDescriptorUnavailable, "The bundled Local skins compatibility descriptor could not be loaded. Reinstall the Panel.")
		return result
	}
	if !ok {
		addReason(LocalSkinCompatibilityReasonPlatformMismatch, fmt.Sprintf("Platform %q is not supported by the bundled Local skins plugin.", platform))
		return result
	}
	result.Descriptor = descriptor
	result.PlatformMatch = true

	upstreamManifest, upstreamFound, upstreamErr := LoadComponentManifest(stateDir, UpstreamPatchComponentID)
	if upstreamErr != nil {
		addReason(LocalSkinCompatibilityReasonMissingUpstreamPatch, "The Upstream patch state could not be verified. Reinstall the Upstream patch.")
	} else if !upstreamFound || !upstreamManifest.Enabled {
		addReason(LocalSkinCompatibilityReasonMissingUpstreamPatch, "Install the verified Upstream patch before enabling Local skins.")
	} else {
		result.Dependencies.UpstreamPatchInstalled = true
	}

	runtimeInstalled, runtimeIssue := localSkinRuntimeCheck(csgo, descriptor.RuntimeDependency.Path, descriptor.RuntimeDependency.Version)
	result.Dependencies.RuntimeInstalled = runtimeInstalled
	switch runtimeIssue {
	case "missing":
		addReason(LocalSkinCompatibilityReasonMissingRuntime, fmt.Sprintf("The Upstream CounterStrikeSharp runtime is missing (%s). Reinstall or repair the Upstream patch.", descriptor.RuntimeDependency.Path))
	case "incompatible":
		addReason(LocalSkinCompatibilityReasonRuntimeIncompatible, fmt.Sprintf("The Upstream CounterStrikeSharp runtime (%s) is missing the verified version %s marker and is blocked. Install CounterStrikeSharp %s via the verified Upstream patch before enabling Local skins.", descriptor.RuntimeDependency.Path, descriptor.RuntimeDependency.Version, descriptor.RuntimeDependency.Version))
	}

	pluginManifest, pluginFound, pluginErr := LoadComponentManifest(stateDir, LocalSkinPluginComponentID)
	pluginValid := pluginErr == nil
	if pluginErr != nil {
		addReason(LocalSkinCompatibilityReasonPluginStateInvalid, "The installed Local skin plugin state could not be read. Reinstall the plugin.")
	} else if pluginFound {
		if problems := localSkinManifestFileProblems(csgo, pluginManifest); len(problems) > 0 {
			pluginValid = false
			addReason(LocalSkinCompatibilityReasonPluginStateInvalid, fmt.Sprintf("The installed Local skin plugin files are missing or modified: %s. Repair or reinstall the plugin.", strings.Join(problems, ", ")))
		}
	}
	if upstreamErr == nil && upstreamFound && upstreamManifest.Enabled && !localSkinManifestPlatformMatches(upstreamManifest, platform) {
		result.PlatformMatch = false
		addReason(LocalSkinCompatibilityReasonPlatformMismatch, fmt.Sprintf("The installed Upstream patch targets %q but CS2 is running on %q. Reinstall the Upstream patch for %s.", upstreamManifest.Platform, platform, platform))
	}
	if pluginErr == nil && pluginFound && !localSkinManifestPlatformMatches(pluginManifest, platform) {
		result.PlatformMatch = false
		addReason(LocalSkinCompatibilityReasonPlatformMismatch, fmt.Sprintf("The installed Local skin plugin targets %q but CS2 is running on %q. Reinstall the plugin for %s.", pluginManifest.Platform, platform, platform))
	}

	info, infoErr := InspectCS2Info(csgo)
	if infoErr == nil &&
		info.BuildID == descriptor.CS2Build.BuildID &&
		info.PatchVersion == descriptor.CS2Build.PatchVersion &&
		info.SourceRevision == descriptor.CS2Build.SourceRevision {
		result.BuildMatch = true
	} else if infoErr != nil {
		addReason(LocalSkinCompatibilityReasonBuildMismatch, fmt.Sprintf("CS2 build metadata could not be read; the supported build is %s (patch %s, source revision %s). Use the supported CS2 build or update the plugin.", descriptor.CS2Build.BuildID, descriptor.CS2Build.PatchVersion, descriptor.CS2Build.SourceRevision))
	} else {
		addReason(LocalSkinCompatibilityReasonBuildMismatch, fmt.Sprintf("CS2 build %s (patch %s, source revision %s) does not match supported build %s (patch %s, source revision %s). Use the supported CS2 build or update the plugin.", info.BuildID, info.PatchVersion, info.SourceRevision, descriptor.CS2Build.BuildID, descriptor.CS2Build.PatchVersion, descriptor.CS2Build.SourceRevision))
	}

	cache := newInspectionFileCache()
	report := inspectCompatibility(cache, csgo, descriptor.Probes)
	cache.close()
	result.ProbesPassed = report.Supported
	if !report.Supported {
		addReason(LocalSkinCompatibilityReasonProbeFailure, localSkinProbeFailureMessage(report))
	}

	result.Compatible = pluginValid &&
		result.PlatformMatch &&
		result.BuildMatch &&
		result.ProbesPassed &&
		result.Dependencies.UpstreamPatchInstalled &&
		result.Dependencies.RuntimeInstalled
	return result
}
