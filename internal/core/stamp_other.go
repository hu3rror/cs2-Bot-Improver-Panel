//go:build !linux && !windows && !darwin

package core

import "os"

type fileStamp struct {
	size    int64
	modTime int64
	ctime   int64
	dev     uint64
	ino     uint64
	mode    os.FileMode
}

func stampOf(info os.FileInfo) fileStamp {
	return fileStamp{
		size:    info.Size(),
		modTime: info.ModTime().UnixNano(),
		mode:    info.Mode(),
	}
}

func statStamp(path string) (fileStamp, error) {
	info, err := os.Stat(path)
	if err != nil {
		return fileStamp{}, err
	}
	return stampOf(info), nil
}
