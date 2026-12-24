package core

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const inspectionChunkSize = 1 << 20

type cachedInspectionFile struct {
	stamp fileStamp
	data  []byte
}

type inspectionModule struct {
	file   *os.File
	stamp  fileStamp
	ranges []peRange
	buf    []byte
}

type inspectionFileCache struct {
	dir     string
	files   map[string]cachedInspectionFile
	modules map[string]*inspectionModule
}

func newInspectionFileCache() *inspectionFileCache {
	return &inspectionFileCache{
		files:   map[string]cachedInspectionFile{},
		modules: map[string]*inspectionModule{},
	}
}

func (c *inspectionFileCache) close() {
	for _, m := range c.modules {
		_ = m.file.Close()
	}
	c.modules = map[string]*inspectionModule{}
}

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

func readInspectionFile(cache *inspectionFileCache, csgo, path string) ([]byte, error) {
	dirKey, fileKey, err := inspectionKeys(csgo, path)
	if err != nil {
		return nil, err
	}
	cache.ensureDir(dirKey)
	stamp, err := statStamp(path)
	if err != nil {
		delete(cache.files, fileKey)
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	if entry, ok := cache.files[fileKey]; ok && entry.stamp == stamp {
		return entry.data, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		delete(cache.files, fileKey)
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	cache.files[fileKey] = cachedInspectionFile{stamp: stamp, data: data}
	return data, nil
}

func readInspectionModule(cache *inspectionFileCache, csgo, path string) (*inspectionModule, error) {
	dirKey, fileKey, err := inspectionKeys(csgo, path)
	if err != nil {
		return nil, err
	}
	cache.ensureDir(dirKey)
	stamp, err := statStamp(path)
	if err != nil {
		cache.deleteModule(fileKey)
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	if m, ok := cache.modules[fileKey]; ok && m.stamp == stamp {
		return m, nil
	}
	cache.deleteModule(fileKey)
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	var ranges []peRange
	if filepath.Ext(path) == ".so" {
		ranges, err = elfExecutableRangesAt(f, stamp.size)
	} else {
		ranges, err = executableRangesAt(f, stamp.size)
	}
	if err != nil {
		_ = f.Close()
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	m := &inspectionModule{file: f, stamp: stamp, ranges: ranges}
	cache.modules[fileKey] = m
	return m, nil
}

func (c *inspectionFileCache) ensureDir(dirKey string) {
	if c.dir == dirKey {
		return
	}
	c.close()
	c.dir = dirKey
	c.files = map[string]cachedInspectionFile{}
}

func (c *inspectionFileCache) deleteModule(fileKey string) {
	if m, ok := c.modules[fileKey]; ok {
		_ = m.file.Close()
		delete(c.modules, fileKey)
	}
}

func (m *inspectionModule) readAt(off int64, dst []byte) error {
	n, err := m.file.ReadAt(dst, off)
	if n == len(dst) {
		return nil
	}
	if err == nil || err == io.EOF {
		return io.ErrUnexpectedEOF
	}
	return err
}

func (m *inspectionModule) scratch(size int) []byte {
	if cap(m.buf) < size {
		m.buf = make([]byte, size)
	}
	return m.buf[:size]
}
