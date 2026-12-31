package core

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

const (
	LocalSkinPluginStoreRelPath = ".cs2-panel-skins"
	LocalSkinPluginPluginsRel   = "addons/counterstrikesharp/plugins/InventorySimulator"
	LocalSkinPluginGamedataRel  = "addons/counterstrikesharp/gamedata/inventory-simulator.json"
)

var (
	ErrLocalSkinLinkCS2Running = errors.New("close Counter-Strike 2 before changing local skin plugin links")
	ErrLocalSkinLinkConflict   = errors.New("local skin plugin link path is occupied")
	ErrLocalSkinLinkFailed     = errors.New("local skin plugin link failed")
	ErrLocalSkinLegacyLayout   = errors.New("local skin plugin uses legacy addons layout")
	ErrLocalSkinNotInstalled   = errors.New("local skin plugin is not installed")
)

type localSkinLinkSpec struct {
	LinkRel   string
	TargetRel string
	Dir       bool
}

func localSkinLinkSpecs() []localSkinLinkSpec {
	configDir := path.Dir(LocalSkinPluginInventoryRelPath)
	return []localSkinLinkSpec{
		{LinkRel: LocalSkinPluginPluginsRel, TargetRel: localSkinStoreRel(LocalSkinPluginPluginsRel), Dir: true},
		{LinkRel: configDir, TargetRel: localSkinStoreRel(configDir), Dir: true},
		{LinkRel: LocalSkinPluginGamedataRel, TargetRel: localSkinStoreRel(LocalSkinPluginGamedataRel), Dir: false},
	}
}

func localSkinStoreRel(rel string) string {
	return path.Join(LocalSkinPluginStoreRelPath, rel)
}

func LocalSkinPluginInventoryPath(csgo string) string {
	return filepath.Join(csgo, filepath.FromSlash(localSkinStoreRel(LocalSkinPluginInventoryRelPath)))
}

func localSkinManifestUsesHiddenStore(m ComponentManifest) bool {
	prefix := strings.ToLower(LocalSkinPluginStoreRelPath) + "/"
	for _, files := range [][]ManifestFile{m.OwnedFiles, m.GeneratedFiles} {
		for _, f := range files {
			if strings.HasPrefix(strings.ToLower(filepath.ToSlash(f.Path)), prefix) {
				return true
			}
		}
	}
	return false
}

func localSkinPathLinked(linkPath, targetPath string) bool {
	linkInfo, err := os.Stat(linkPath)
	if err != nil {
		return false
	}
	targetInfo, err := os.Stat(targetPath)
	if err != nil {
		return false
	}
	return os.SameFile(linkInfo, targetInfo)
}

func localSkinLinksActive(csgo string) bool {
	for _, spec := range localSkinLinkSpecs() {
		linkPath := filepath.Join(csgo, filepath.FromSlash(spec.LinkRel))
		targetPath := filepath.Join(csgo, filepath.FromSlash(spec.TargetRel))
		if !localSkinPathLinked(linkPath, targetPath) {
			return false
		}
	}
	return true
}

func localSkinLinksPresent(csgo string, manifest ComponentManifest) bool {
	for _, spec := range localSkinLinkSpecs() {
		linkPath := filepath.Join(csgo, filepath.FromSlash(spec.LinkRel))
		targetPath := filepath.Join(csgo, filepath.FromSlash(spec.TargetRel))
		if localSkinPathLinked(linkPath, targetPath) || localSkinPathIsLinkObject(linkPath) || localSkinLinkMatchesManifest(csgo, manifest, spec) {
			return true
		}
	}
	return false
}

func localSkinLinkMatchesManifest(csgo string, manifest ComponentManifest, spec localSkinLinkSpec) bool {
	linkPath := filepath.Join(csgo, filepath.FromSlash(spec.LinkRel))
	targetPath := filepath.Join(csgo, filepath.FromSlash(spec.TargetRel))
	if localSkinPathLinked(linkPath, targetPath) {
		return true
	}
	if spec.Dir {
		return false
	}
	for _, files := range [][]ManifestFile{manifest.OwnedFiles, manifest.GeneratedFiles} {
		for _, f := range files {
			if !strings.EqualFold(filepath.ToSlash(f.Path), spec.TargetRel) {
				continue
			}
			info, err := os.Lstat(linkPath)
			if err != nil || !info.Mode().IsRegular() {
				return false
			}
			size, sum, err := fileChecksum(linkPath)
			return err == nil && size == f.Size && strings.EqualFold(sum, f.SHA256)
		}
	}
	return false
}

func LinkLocalSkinPlugin(csgo, stateDir string) error {
	if strings.TrimSpace(csgo) == "" {
		return errors.New("CS2 directory not set")
	}
	if strings.TrimSpace(stateDir) == "" {
		return errors.New("state directory not set")
	}
	if upstreamCS2Running() {
		return ErrLocalSkinLinkCS2Running
	}
	manifest, found, err := LoadComponentManifest(stateDir, LocalSkinPluginComponentID)
	if err != nil {
		return err
	}
	if !found {
		return ErrLocalSkinNotInstalled
	}
	if !localSkinManifestUsesHiddenStore(manifest) {
		return ErrLocalSkinLegacyLayout
	}
	lock, err := acquireComponentLock(stateDir)
	if err != nil {
		return err
	}
	defer lock.release()
	manifest, found, err = LoadComponentManifest(stateDir, LocalSkinPluginComponentID)
	if err != nil {
		return err
	}
	if !found {
		return ErrLocalSkinNotInstalled
	}
	if !localSkinManifestUsesHiddenStore(manifest) {
		return ErrLocalSkinLegacyLayout
	}
	if problems := localSkinManifestFileProblems(csgo, manifest); len(problems) > 0 {
		return fmt.Errorf("%w: %s", ErrLocalSkinLinkFailed, strings.Join(problems, ", "))
	}
	createdLinks := make([]string, 0, len(localSkinLinkSpecs()))
	createdDirs := map[string]bool{}
	cleanup := func() error {
		var errs []error
		for i := len(createdLinks) - 1; i >= 0; i-- {
			if err := os.Remove(createdLinks[i]); err != nil && !errors.Is(err, os.ErrNotExist) {
				errs = append(errs, fmt.Errorf("remove created link %s: %w", createdLinks[i], err))
			}
		}
		if err := removeTrackedDirs(createdDirs); err != nil {
			errs = append(errs, fmt.Errorf("remove created directories: %w", err))
		}
		return errors.Join(errs...)
	}
	fail := func(cause error) error {
		return errors.Join(cause, cleanup())
	}
	for _, spec := range localSkinLinkSpecs() {
		linkPath := filepath.Join(csgo, filepath.FromSlash(spec.LinkRel))
		targetPath := filepath.Join(csgo, filepath.FromSlash(spec.TargetRel))
		if _, err := os.Lstat(linkPath); err == nil {
			if localSkinPathLinked(linkPath, targetPath) {
				continue
			}
			if localSkinPathIsLinkObject(linkPath) {
				if err := os.Remove(linkPath); err != nil {
					return fail(fmt.Errorf("%w: %s: %v", ErrLocalSkinLinkFailed, spec.LinkRel, err))
				}
			} else {
				return fail(fmt.Errorf("%w: %s", ErrLocalSkinLinkConflict, spec.LinkRel))
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			return fail(fmt.Errorf("%w: %s: %v", ErrLocalSkinLinkFailed, spec.LinkRel, err))
		}
		if err := mkdirAllTracked(csgo, path.Dir(spec.LinkRel), createdDirs); err != nil {
			return fail(fmt.Errorf("%w: %s: %v", ErrLocalSkinLinkFailed, spec.LinkRel, err))
		}
		var linkErr error
		if spec.Dir {
			linkErr = createLocalSkinDirLink(linkPath, targetPath)
		} else {
			linkErr = createLocalSkinFileLink(linkPath, targetPath)
		}
		if linkErr != nil {
			return fail(fmt.Errorf("%w: %s: %v", ErrLocalSkinLinkFailed, spec.LinkRel, linkErr))
		}
		createdLinks = append(createdLinks, linkPath)
	}
	if err := hideLocalSkinStorePath(csgo); err != nil {
		return fail(fmt.Errorf("%w: %v", ErrLocalSkinLinkFailed, err))
	}
	if !manifest.Enabled {
		manifest.Enabled = true
		if err := SaveComponentManifest(stateDir, manifest); err != nil {
			return fail(fmt.Errorf("%w: %v", ErrLocalSkinLinkFailed, err))
		}
	}
	return nil
}

func UnlinkLocalSkinPlugin(csgo, stateDir string) error {
	if strings.TrimSpace(csgo) == "" {
		return errors.New("CS2 directory not set")
	}
	if strings.TrimSpace(stateDir) == "" {
		return errors.New("state directory not set")
	}
	if upstreamCS2Running() {
		return ErrLocalSkinLinkCS2Running
	}
	manifest, found, err := LoadComponentManifest(stateDir, LocalSkinPluginComponentID)
	if err != nil {
		return err
	}
	if !found || !localSkinManifestUsesHiddenStore(manifest) {
		return nil
	}
	lock, err := acquireComponentLock(stateDir)
	if err != nil {
		return err
	}
	defer lock.release()
	manifest, found, err = LoadComponentManifest(stateDir, LocalSkinPluginComponentID)
	if err != nil {
		return err
	}
	if !found || !localSkinManifestUsesHiddenStore(manifest) {
		return nil
	}
	specs := localSkinLinkSpecs()
	sort.Slice(specs, func(i, j int) bool { return specs[i].LinkRel < specs[j].LinkRel })
	for _, spec := range specs {
		linkPath := filepath.Join(csgo, filepath.FromSlash(spec.LinkRel))
		if _, err := os.Lstat(linkPath); errors.Is(err, os.ErrNotExist) {
			continue
		} else if err != nil {
			return fmt.Errorf("%w: %s: %v", ErrLocalSkinLinkFailed, spec.LinkRel, err)
		}
		if !localSkinLinkMatchesManifest(csgo, manifest, spec) && !localSkinPathIsLinkObject(linkPath) {
			return fmt.Errorf("%w: %s", ErrLocalSkinLinkConflict, spec.LinkRel)
		}
		if err := os.Remove(linkPath); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("%w: %s: %v", ErrLocalSkinLinkFailed, spec.LinkRel, err)
		}
	}
	if manifest.Enabled {
		manifest.Enabled = false
		if err := SaveComponentManifest(stateDir, manifest); err != nil {
			return fmt.Errorf("%w: %v", ErrLocalSkinLinkFailed, err)
		}
	}
	return nil
}

func (s componentLifecycleService) LinkLocalSkinPlugin(csgo, stateDir string) error {
	return LinkLocalSkinPlugin(csgo, stateDir)
}

func (s componentLifecycleService) UnlinkLocalSkinPlugin(csgo, stateDir string) error {
	return UnlinkLocalSkinPlugin(csgo, stateDir)
}
