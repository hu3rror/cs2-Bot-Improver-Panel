//go:build darwin

package core

import (
	"os"
	"syscall"
)

type fileStamp struct {
	size    int64
	modTime int64
	ctime   int64
	dev     uint64
	ino     uint64
	mode    os.FileMode
}

func statModeToFileMode(m uint32) os.FileMode {
	mode := os.FileMode(m & 0o777)
	switch m & syscall.S_IFMT {
	case syscall.S_IFDIR:
		mode |= os.ModeDir
	case syscall.S_IFLNK:
		mode |= os.ModeSymlink
	case syscall.S_IFIFO:
		mode |= os.ModeNamedPipe
	case syscall.S_IFSOCK:
		mode |= os.ModeSocket
	case syscall.S_IFCHR:
		mode |= os.ModeDevice | os.ModeCharDevice
	case syscall.S_IFBLK:
		mode |= os.ModeDevice
	}
	return mode
}

func statStamp(path string) (fileStamp, error) {
	var st syscall.Stat_t
	for {
		err := syscall.Stat(path, &st)
		if err == syscall.EINTR {
			continue
		}
		if err != nil {
			return fileStamp{}, err
		}
		break
	}
	return fileStamp{
		size:    st.Size,
		modTime: st.Mtimespec.Nano(),
		ctime:   st.Ctimespec.Nano(),
		dev:     uint64(st.Dev),
		ino:     st.Ino,
		mode:    statModeToFileMode(uint32(st.Mode)),
	}, nil
}
