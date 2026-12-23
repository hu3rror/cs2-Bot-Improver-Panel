package core

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

type cachedInspectionFile struct {
	size      int64
	modTime   int64
	data      []byte
	ranges    []peRange
	hasRanges bool
}

type inspectionFileCache struct {
	mu    sync.Mutex
	dir   string
	files map[string]cachedInspectionFile
}

var inspectionFiles = inspectionFileCache{files: map[string]cachedInspectionFile{}}

func inspectionKeys(csgo, path string) (string, string, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return "", "", fmt.Errorf("read %s: %w", path, err)
	}
	absDir, err := filepath.Abs(csgo)
	if err != nil {
		absDir = csgo
	}
	return pathKey(filepath.Clean(absDir), caseInsensitivePaths), pathKey(filepath.Clean(absPath), caseInsensitivePaths), nil
}

func readInspectionFile(csgo, path string) ([]byte, error) {
	data, _, err := readInspectionFileData(csgo, path, false)
	return data, err
}

func readInspectionModule(csgo, path string) ([]byte, []peRange, error) {
	return readInspectionFileData(csgo, path, true)
}

func readInspectionFileData(csgo, path string, wantRanges bool) ([]byte, []peRange, error) {
	dirKey, fileKey, err := inspectionKeys(csgo, path)
	if err != nil {
		return nil, nil, err
	}
	info, err := os.Stat(path)
	if err != nil {
		inspectionFiles.deleteIfDir(dirKey, fileKey)
		return nil, nil, fmt.Errorf("read %s: %w", path, err)
	}
	size := info.Size()
	modTime := info.ModTime().UnixNano()

	entry, ok := inspectionFiles.lookup(dirKey, fileKey, size, modTime)
	if ok {
		if !wantRanges || entry.hasRanges {
			return entry.data, entry.ranges, nil
		}
		ranges, err := executableRanges(entry.data)
		if err != nil {
			inspectionFiles.deleteMatching(dirKey, fileKey, size, modTime)
			return nil, nil, fmt.Errorf("%s: %w", path, err)
		}
		entry.ranges = ranges
		entry.hasRanges = true
		inspectionFiles.store(dirKey, fileKey, entry)
		return entry.data, entry.ranges, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		inspectionFiles.deleteMatching(dirKey, fileKey, size, modTime)
		return nil, nil, fmt.Errorf("read %s: %w", path, err)
	}
	entry = cachedInspectionFile{size: size, modTime: modTime, data: data}
	if wantRanges {
		ranges, err := executableRanges(data)
		if err != nil {
			inspectionFiles.deleteMatching(dirKey, fileKey, size, modTime)
			return nil, nil, fmt.Errorf("%s: %w", path, err)
		}
		entry.ranges = ranges
		entry.hasRanges = true
	}
	inspectionFiles.store(dirKey, fileKey, entry)
	return entry.data, entry.ranges, nil
}

func (c *inspectionFileCache) lookup(dirKey, fileKey string, size, modTime int64) (cachedInspectionFile, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.dir != dirKey {
		c.dir = dirKey
		c.files = map[string]cachedInspectionFile{}
		return cachedInspectionFile{}, false
	}
	entry, ok := c.files[fileKey]
	if !ok || entry.size != size || entry.modTime != modTime {
		return cachedInspectionFile{}, false
	}
	return entry, true
}

func (c *inspectionFileCache) store(dirKey, fileKey string, entry cachedInspectionFile) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.dir != dirKey {
		return
	}
	if existing, ok := c.files[fileKey]; ok && existing.size == entry.size && existing.modTime == entry.modTime && existing.hasRanges && !entry.hasRanges {
		entry.ranges = existing.ranges
		entry.hasRanges = true
	}
	c.files[fileKey] = entry
}

func (c *inspectionFileCache) deleteIfDir(dirKey, fileKey string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.dir == dirKey {
		delete(c.files, fileKey)
	}
}

func (c *inspectionFileCache) deleteMatching(dirKey, fileKey string, size, modTime int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.dir != dirKey {
		return
	}
	if entry, ok := c.files[fileKey]; ok && entry.size == size && entry.modTime == modTime {
		delete(c.files, fileKey)
	}
}
