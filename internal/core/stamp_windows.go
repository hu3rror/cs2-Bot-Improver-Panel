//go:build windows

package core

import (
	"encoding/binary"
	"os"
	"sync/atomic"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

type fileStamp struct {
	size    int64
	modTime int64
	ctime   int64
	dev     uint64
	ino     uint64
	inoHigh uint64
	mode    os.FileMode
	nonce   uint64
}

type fileBasicInfo struct {
	creationTime   int64
	lastAccessTime int64
	lastWriteTime  int64
	changeTime     int64
	attributes     uint32
	reserved       uint32
}

type fileStandardInfo struct {
	allocationSize int64
	endOfFile      int64
	numberOfLinks  uint32
	deletePending  byte
	directory      byte
	_              [2]byte
}

type fileIDInfo struct {
	volumeSerialNumber uint64
	fileID             [16]byte
}

const stampSettleWindow = int64(time.Second)

var stampNonce atomic.Uint64

func recentFileTime(ft int64) bool {
	var now windows.Filetime
	windows.GetSystemTimePreciseAsFileTime(&now)
	age := now.Nanoseconds() - (ft-116444736000000000)*100
	return age >= 0 && age < stampSettleWindow
}

func statStamp(path string) (fileStamp, error) {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return fileStamp{}, &os.PathError{Op: "stat", Path: path, Err: err}
	}
	h, err := windows.CreateFile(p, windows.FILE_READ_ATTRIBUTES, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if err != nil {
		return fileStamp{}, &os.PathError{Op: "stat", Path: path, Err: err}
	}
	defer windows.CloseHandle(h)

	var basic fileBasicInfo
	if err := windows.GetFileInformationByHandleEx(h, windows.FileBasicInfo, (*byte)(unsafe.Pointer(&basic)), uint32(unsafe.Sizeof(basic))); err != nil {
		return fileStamp{}, &os.PathError{Op: "stat", Path: path, Err: err}
	}
	var standard fileStandardInfo
	if err := windows.GetFileInformationByHandleEx(h, windows.FileStandardInfo, (*byte)(unsafe.Pointer(&standard)), uint32(unsafe.Sizeof(standard))); err != nil {
		return fileStamp{}, &os.PathError{Op: "stat", Path: path, Err: err}
	}
	var id fileIDInfo
	if err := windows.GetFileInformationByHandleEx(h, windows.FileIdInfo, (*byte)(unsafe.Pointer(&id)), uint32(unsafe.Sizeof(id))); err != nil {
		return fileStamp{}, &os.PathError{Op: "stat", Path: path, Err: err}
	}

	mode := os.FileMode(0o666)
	if basic.attributes&windows.FILE_ATTRIBUTE_READONLY != 0 {
		mode = 0o444
	}
	if basic.attributes&windows.FILE_ATTRIBUTE_DIRECTORY != 0 {
		mode |= os.ModeDir | 0o111
	}
	stamp := fileStamp{
		size:    standard.endOfFile,
		modTime: basic.lastWriteTime,
		ctime:   basic.changeTime,
		dev:     id.volumeSerialNumber,
		ino:     binary.LittleEndian.Uint64(id.fileID[:8]),
		inoHigh: binary.LittleEndian.Uint64(id.fileID[8:]),
		mode:    mode,
	}
	// Windows can stamp rapid writes in the same clock tick, and callers may
	// restore LastWriteTime, so recently changed entries must not hit caches.
	if recentFileTime(basic.changeTime) || recentFileTime(basic.lastWriteTime) {
		stamp.nonce = stampNonce.Add(1)
	}
	return stamp, nil
}
