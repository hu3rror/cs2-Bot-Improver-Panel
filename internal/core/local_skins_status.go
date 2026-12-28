package core

const (
	LocalSkinPluginStateNotInstalled = "not_installed"
	LocalSkinPluginStateDisabled     = "disabled"
	LocalSkinPluginStateEnabled      = "enabled"
	LocalSkinPluginStateBroken       = "broken"
)

type LocalSkinPluginStatus struct {
	Component       string `json:"component"`
	State           string `json:"state"`
	Installed       bool   `json:"installed"`
	Enabled         bool   `json:"enabled"`
	DefaultDisabled bool   `json:"default_disabled"`
	Detail          string `json:"detail,omitempty"`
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

func InspectLocalSkins(csgo, stateDir string) LocalSkinsInspection {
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
		status.Enabled = manifest.Enabled
		if manifest.Enabled {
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
		CS2Running:    upstreamCS2Running(),
		StorePath:     SkinStorePath(stateDir),
		Legacy:        inspectLegacyLocalSkinInventories(csgo),
	}
}
