package core

import (
	"context"
	"errors"
	"os"
	"strings"
)

var (
	ErrLocalSkinUninstallCS2Running  = errors.New("close Counter-Strike 2 before uninstalling the local skin plugin")
	ErrLocalSkinUninstallIncomplete  = errors.New("local skin plugin uninstall incomplete")
	ErrLocalSkinPluginBlocksUpstream = errors.New("remove the local skin plugin before updating the upstream patch")
)

type LocalSkinPluginUninstallRequest struct {
	CSGO     string
	StateDir string
}

func gateLocalSkinUninstall(_ string, _ string) error {
	if upstreamCS2Running() {
		return ErrLocalSkinUninstallCS2Running
	}
	return nil
}

func UninstallLocalSkinPluginWithProgress(ctx context.Context, csgo, stateDir string, progress func(int64, int64)) (LocalSkinPluginUninstallResult, error) {
	return uninstallComponentWithProgress(ctx, csgo, stateDir, componentUninstallOptions{
		componentID:   LocalSkinPluginComponentID,
		gate:          gateLocalSkinUninstall,
		incompleteErr: ErrLocalSkinUninstallIncomplete,
		extraRemoved: func(stateDir string) []string {
			runtimePath := LocalSkinRuntimeInventoryPath(stateDir)
			if _, err := os.Stat(runtimePath); err == nil {
				return []string{runtimePath}
			}
			return nil
		},
	}, progress)
}

func UninstallLocalSkinPlugin(ctx context.Context, request LocalSkinPluginUninstallRequest, progress func(int64, int64)) (LocalSkinPluginUninstallResult, error) {
	return UninstallLocalSkinPluginWithProgress(ctx, request.CSGO, request.StateDir, progress)
}

func localSkinManifestBlocksUpstream(m ComponentManifest) bool {
	if m.Enabled {
		return true
	}
	for _, dep := range m.Dependencies {
		if dep == UpstreamPatchComponentID {
			return true
		}
	}
	for _, f := range m.GeneratedFiles {
		if strings.EqualFold(f.Path, LocalSkinPluginConfigRelPath) {
			return true
		}
	}
	for _, f := range m.OwnedFiles {
		if strings.HasPrefix(strings.ToLower(f.Path), "addons/counterstrikesharp/plugins/inventorysimulator/") {
			return true
		}
	}
	return false
}

func gateUpstreamPatchUpdate(stateDir string) error {
	if strings.TrimSpace(stateDir) == "" {
		return nil
	}
	m, ok, err := LoadComponentManifest(stateDir, LocalSkinPluginComponentID)
	if err != nil {
		return err
	}
	if ok && localSkinManifestBlocksUpstream(m) {
		return ErrLocalSkinPluginBlocksUpstream
	}
	return nil
}

func (s componentLifecycleService) UninstallLocalSkinPlugin(ctx context.Context, request LocalSkinPluginUninstallRequest, progress func(int64, int64)) (LocalSkinPluginUninstallResult, error) {
	return UninstallLocalSkinPlugin(ctx, request, progress)
}
