package core

import (
	"os"
	"path/filepath"
)

func NormalizePlatformValue(platform string) string {
	normalized, err := NormalizePlatform(platform)
	if err != nil {
		return platform
	}
	return normalized
}

func DetectCS2Platform(csgo string) string {
	linuxPaths := []string{
		filepath.Join(csgo, "bin", "linuxsteamrt64", "libserver.so"),
		filepath.Join(csgo, "..", "bin", "linuxsteamrt64", "libengine2.so"),
	}
	for _, p := range linuxPaths {
		if _, err := os.Stat(p); err == nil {
			return PlatformLinux
		}
	}
	return PlatformWindows
}

func DetectPlatform(csgo string) string {
	return DetectCS2Platform(csgo)
}

func selectPlatformEntry(c Catalog, tag, platform string) (CatalogEntry, bool) {
	normalized, err := NormalizePlatform(platform)
	if err != nil {
		return CatalogEntry{}, false
	}
	for _, e := range c.Entries {
		ep, err := NormalizePlatform(e.Platform)
		if err != nil || ep != normalized {
			continue
		}
		if tag == "" || e.Tag == tag {
			return e, true
		}
	}
	return CatalogEntry{}, false
}

func FindEntryForPlatform(c Catalog, tag, platform string) (CatalogEntry, bool) {
	return selectPlatformEntry(c, tag, platform)
}

func SelectCatalogEntry(c Catalog, tag, platform string) (CatalogEntry, bool) {
	return selectPlatformEntry(c, tag, platform)
}

func FindCompatibleEntryForPlatform(c Catalog, info CS2Info, platform string) (CatalogEntry, bool) {
	normalized, err := NormalizePlatform(platform)
	if err != nil {
		return CatalogEntry{}, false
	}
	for _, e := range c.Entries {
		ep, err := NormalizePlatform(e.Platform)
		if err != nil || ep != normalized {
			continue
		}
		if entryMatchesInfo(e, info) {
			return e, true
		}
	}
	return CatalogEntry{}, false
}

func ValidateFilesForPlatform(csgo string, c Catalog) FilesReport {
	platform := DetectCS2Platform(csgo)
	if entry, ok := selectPlatformEntry(c, InstalledPatchTag(csgo, c), platform); ok {
		return ValidateFilesForEntry(csgo, entry)
	}
	if info, err := InspectCS2Info(csgo); err == nil {
		if entry, ok := FindCompatibleEntryForPlatform(c, info, platform); ok {
			return ValidateFilesForEntry(csgo, entry)
		}
	}
	if entry, ok := selectPlatformEntry(c, "", platform); ok {
		return ValidateFilesForEntry(csgo, entry)
	}
	return ValidateFiles(csgo)
}
