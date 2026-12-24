package core

import (
	"path/filepath"
	"strings"
)

func splitEntryRel(rel string) (dir, base string) {
	if i := strings.LastIndexByte(rel, '/'); i >= 0 {
		return rel[:i], rel[i+1:]
	}
	return ".", rel
}

func entryPathPresent(csgo, rel string, cache map[string]map[string]struct{}) bool {
	dir, base := splitEntryRel(rel)
	if caseInsensitivePaths {
		base = strings.ToLower(base)
	}
	names, loaded := cache[dir]
	if !loaded {
		names, _ = dirNames(filepath.Join(csgo, filepath.FromSlash(dir)))
		cache[dir] = names
	}
	if names == nil {
		return false
	}
	_, ok := names[base]
	return ok
}

func ValidateFilesForEntry(csgo string, entry CatalogEntry) FilesReport {
	r := FilesReport{Total: len(entry.Files)}
	if !IsCSGO(csgo) {
		for _, f := range entry.Files {
			r.Missing = append(r.Missing, f.Path)
		}
		return r
	}
	current := map[string]map[string]struct{}{}
	parent := map[string]map[string]struct{}{}
	parentRoot := filepath.Join(csgo, "..")
	for _, f := range entry.Files {
		if entryPathPresent(csgo, f.Path, current) {
			r.Present++
			continue
		}
		if entryPathPresent(parentRoot, f.Path, parent) {
			r.Misplaced = append(r.Misplaced, f.Path)
			continue
		}
		r.Missing = append(r.Missing, f.Path)
	}
	r.OK = len(r.Missing) == 0 && len(r.Misplaced) == 0
	return r
}
