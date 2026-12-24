package core

import (
	"crypto/sha256"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

type cachedBytesEntry struct {
	stamp fileStamp
	data  []byte
}

type cachedHashEntry struct {
	stamp fileStamp
	sum   [32]byte
}

type cachedDirEntry struct {
	stamp fileStamp
	names map[string]struct{}
}

type cachedCfgEntry struct {
	stamp fileStamp
	cfg   cfgCopy
}

var (
	bytesCacheMu sync.RWMutex
	bytesCache   = map[string]cachedBytesEntry{}
	hashCacheMu  sync.RWMutex
	hashCache    = map[string]cachedHashEntry{}
	dirCacheMu   sync.RWMutex
	dirCache     = map[string]cachedDirEntry{}
	cfgCacheMu   sync.RWMutex
	cfgCache     = map[string]cachedCfgEntry{}
)

func cachedFileBytes(path string) ([]byte, error) {
	data, _, err := cachedFileBytesStamp(path)
	return data, err
}

func cachedFileBytesStamp(path string) ([]byte, fileStamp, error) {
	stamp, err := statStamp(path)
	if err != nil {
		bytesCacheMu.Lock()
		delete(bytesCache, path)
		bytesCacheMu.Unlock()
		return nil, fileStamp{}, err
	}
	bytesCacheMu.RLock()
	entry, hit := bytesCache[path]
	bytesCacheMu.RUnlock()
	if hit && entry.stamp == stamp {
		return entry.data, stamp, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		evictBytes(path)
		return nil, fileStamp{}, err
	}
	bytesCacheMu.Lock()
	bytesCache[path] = cachedBytesEntry{stamp: stamp, data: data}
	bytesCacheMu.Unlock()
	return data, stamp, nil
}

func cachedFileHash(path string) ([32]byte, error) {
	stamp, err := statStamp(path)
	if err != nil {
		evictHash(path)
		return [32]byte{}, err
	}
	return cachedFileHashWithStamp(path, stamp)
}

func cachedFileHashWithStamp(path string, stamp fileStamp) ([32]byte, error) {
	hashCacheMu.RLock()
	entry, hit := hashCache[path]
	hashCacheMu.RUnlock()
	if hit && entry.stamp == stamp {
		return entry.sum, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		evictHash(path)
		return [32]byte{}, err
	}
	sum := sha256.Sum256(data)
	hashCacheMu.Lock()
	hashCache[path] = cachedHashEntry{stamp: stamp, sum: sum}
	hashCacheMu.Unlock()
	return sum, nil
}

func dirNames(path string) (map[string]struct{}, error) {
	stamp, err := statStamp(path)
	if err != nil {
		evictDir(path)
		return nil, err
	}
	dirCacheMu.RLock()
	entry, hit := dirCache[path]
	dirCacheMu.RUnlock()
	if hit && entry.stamp == stamp {
		return entry.names, nil
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		evictDir(path)
		return nil, err
	}
	names := make(map[string]struct{}, len(entries))
	for _, e := range entries {
		name := e.Name()
		if caseInsensitivePaths {
			name = strings.ToLower(name)
		}
		names[name] = struct{}{}
	}
	dirCacheMu.Lock()
	dirCache[path] = cachedDirEntry{stamp: stamp, names: names}
	dirCacheMu.Unlock()
	return names, nil
}

func evictBytes(path string) {
	bytesCacheMu.Lock()
	delete(bytesCache, path)
	bytesCacheMu.Unlock()
}

func evictHash(path string) {
	hashCacheMu.Lock()
	delete(hashCache, path)
	hashCacheMu.Unlock()
}

func evictDir(path string) {
	dirCacheMu.Lock()
	delete(dirCache, path)
	dirCacheMu.Unlock()
}

func evictCfg(path string) {
	cfgCacheMu.Lock()
	delete(cfgCache, path)
	cfgCacheMu.Unlock()
}

func invalidatePath(path string) {
	evictBytes(path)
	evictHash(path)
	evictDir(filepath.Clean(filepath.Dir(path)))
	evictCfg(path)
}
