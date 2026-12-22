//go:build windows

package core

import (
	"strings"

	"golang.org/x/sys/windows/registry"
)

func steamRegistryRoots() []string {
	type lookup struct {
		key   registry.Key
		path  string
		value string
	}
	lookups := []lookup{
		{registry.CURRENT_USER, `Software\Valve\Steam`, "SteamPath"},
		{registry.CURRENT_USER, `Software\Valve\Steam`, "InstallPath"},
		{registry.CURRENT_USER, `Software\Perfect World\Steam`, "SteamPath"},
		{registry.CURRENT_USER, `Software\PerfectWorld\Steam`, "SteamPath"},
		{registry.LOCAL_MACHINE, `SOFTWARE\WOW6432Node\Valve\Steam`, "InstallPath"},
		{registry.LOCAL_MACHINE, `SOFTWARE\Valve\Steam`, "InstallPath"},
		{registry.LOCAL_MACHINE, `SOFTWARE\WOW6432Node\Valve\SteamChina`, "InstallPath"},
		{registry.LOCAL_MACHINE, `SOFTWARE\Valve\SteamChina`, "InstallPath"},
		{registry.LOCAL_MACHINE, `SOFTWARE\WOW6432Node\Perfect World\Steam`, "InstallPath"},
		{registry.LOCAL_MACHINE, `SOFTWARE\Perfect World\Steam`, "InstallPath"},
		{registry.LOCAL_MACHINE, `SOFTWARE\WOW6432Node\PerfectWorld\Steam`, "InstallPath"},
		{registry.LOCAL_MACHINE, `SOFTWARE\PerfectWorld\Steam`, "InstallPath"},
	}
	seen := map[string]bool{}
	var out []string
	for _, l := range lookups {
		k, err := registry.OpenKey(l.key, l.path, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		value, _, err := k.GetStringValue(l.value)
		_ = k.Close()
		if err != nil {
			continue
		}
		value = strings.ReplaceAll(strings.TrimSpace(value), "/", `\`)
		if value == "" || seen[strings.ToLower(value)] {
			continue
		}
		seen[strings.ToLower(value)] = true
		out = append(out, value)
	}
	return out
}
