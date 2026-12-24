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

type inspectionRange struct {
	offset int64
	data   []byte
}

type inspectionModule struct {
	stamp  fileStamp
	ranges []inspectionRange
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
		delete(cache.modules, fileKey)
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	if m, ok := cache.modules[fileKey]; ok && m.stamp == stamp {
		return m, nil
	}
	delete(cache.modules, fileKey)
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	defer f.Close()
	var ranges []peRange
	if filepath.Ext(path) == ".so" {
		ranges, err = elfExecutableRangesAt(f, stamp.size)
	} else {
		ranges, err = executableRangesAt(f, stamp.size)
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	loaded := make([]inspectionRange, len(ranges))
	for i, r := range ranges {
		data := make([]byte, r.size)
		if err := readRangeAt(f, r.offset, data); err != nil {
			return nil, fmt.Errorf("read %s: %w", path, err)
		}
		loaded[i] = inspectionRange{offset: r.offset, data: data}
	}
	m := &inspectionModule{stamp: stamp, ranges: loaded}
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

func readRangeAt(r io.ReaderAt, off int64, dst []byte) error {
	n, err := r.ReadAt(dst, off)
	if n == len(dst) {
		return nil
	}
	if err == nil || err == io.EOF {
		return io.ErrUnexpectedEOF
	}
	return err
}

func (m *inspectionModule) readAt(off int64, dst []byte) error {
	for _, r := range m.ranges {
		if off < r.offset || off+int64(len(dst)) > r.offset+int64(len(r.data)) {
			continue
		}
		start := off - r.offset
		copy(dst, r.data[start:start+int64(len(dst))])
		return nil
	}
	return fmt.Errorf("read executable range at offset %d: %w", off, io.ErrUnexpectedEOF)
}
