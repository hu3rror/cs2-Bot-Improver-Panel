package core

import (
	"os"
	"path/filepath"
)

func ValidateFilesForEntry(csgo string, entry CatalogEntry) FilesReport {
	r := FilesReport{Total: len(entry.Files)}
	if !IsCSGO(csgo) {
		for _, f := range entry.Files {
			r.Missing = append(r.Missing, f.Path)
		}
		return r
	}
	for _, f := range entry.Files {
		if _, err := os.Stat(filepath.Join(csgo, filepath.FromSlash(f.Path))); err == nil {
			r.Present++
			continue
		}
		if _, err := os.Stat(filepath.Join(csgo, "..", filepath.FromSlash(f.Path))); err == nil {
			r.Misplaced = append(r.Misplaced, f.Path)
			continue
		}
		r.Missing = append(r.Missing, f.Path)
	}
	r.OK = len(r.Missing) == 0 && len(r.Misplaced) == 0
	return r
}
