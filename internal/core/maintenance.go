package core

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
)

type cachedCoreFlagsEntry struct {
	stamp         fileStamp
	available     bool
	guidelines    bool
	hasGuidelines bool
}

var (
	coreFlagsMu    sync.Mutex
	coreFlagsCache = map[string]cachedCoreFlagsEntry{}
)

func readCoreFlags(csgo string) (bool, bool, bool) {
	path := coreJSONPath(csgo)
	b, stamp, err := cachedFileBytesStamp(path)
	if err != nil {
		coreFlagsMu.Lock()
		delete(coreFlagsCache, path)
		coreFlagsMu.Unlock()
		return false, false, false
	}
	coreFlagsMu.Lock()
	entry, hit := coreFlagsCache[path]
	coreFlagsMu.Unlock()
	if hit && entry.stamp == stamp {
		return entry.available, entry.guidelines, entry.hasGuidelines
	}
	var value any
	available, guidelines, hasGuidelines := false, false, false
	if json.Unmarshal(b, &value) == nil {
		if data, ok := value.(map[string]any); ok {
			available = true
			if v, ok := data["FollowCS2ServerGuidelines"].(bool); ok {
				guidelines = v
				hasGuidelines = true
			}
		}
	}
	coreFlagsMu.Lock()
	coreFlagsCache[path] = cachedCoreFlagsEntry{stamp: stamp, available: available, guidelines: guidelines, hasGuidelines: hasGuidelines}
	coreFlagsMu.Unlock()
	return available, guidelines, hasGuidelines
}

func CleanupBackups(csgo string) (int, error) {
	paths := []string{
		filepath.Join(csgo, "cfg", "my_bot_normal_config.cfg.bak"),
		filepath.Join(csgo, "cfg", "my_bot_ffa_config.cfg.bak"),
		filepath.Join(csgo, "gameinfo.gi.bak"),
		filepath.Join(csgo, "overrides", "botprofile.vpk.bak"),
		filepath.Join(csgo, "addons", "counterstrikesharp", "configs", "core.json.bak"),
	}
	for _, root := range launchRoots(csgo) {
		for _, path := range steamUserConfigs(root) {
			paths = append(paths, path+".bak")
		}
	}
	seen := map[string]bool{}
	n := 0
	for _, path := range paths {
		key := pathKey(path, caseInsensitivePaths)
		if seen[key] {
			continue
		}
		seen[key] = true
		if err := os.Remove(path); err == nil {
			n++
		} else if !os.IsNotExist(err) {
			return n, err
		}
	}
	return n, nil
}

func coreJSONPath(csgo string) string {
	return filepath.Join(csgo, "addons", "counterstrikesharp", "configs", "core.json")
}

func readCoreJSON(csgo string) (map[string]any, error) {
	b, err := cachedFileBytes(coreJSONPath(csgo))
	if err != nil {
		return nil, err
	}
	var value any
	if err := json.Unmarshal(b, &value); err != nil {
		return nil, err
	}
	data, ok := value.(map[string]any)
	if !ok {
		return nil, errors.New("core.json is not a JSON object")
	}
	return data, nil
}

func ReconcileCoreJSON(csgo string, skins bool) error {
	return reconcileCoreJSON(csgo, skins, true)
}

func reconcileCoreJSON(csgo string, skins bool, backup bool) error {
	path := coreJSONPath(csgo)
	data, err := readCoreJSON(csgo)
	if err != nil {
		return err
	}
	desired := !skins
	if v, ok := data["FollowCS2ServerGuidelines"].(bool); ok && v == desired {
		return nil
	}
	data["FollowCS2ServerGuidelines"] = desired
	if backup {
		if err := BackupOnce(path); err != nil {
			return err
		}
	}
	out, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	out = append(out, '\n')
	return WriteFileAtomic(path, out, 0o644)
}
