//go:build linux

package core

import (
	"sync"
	"syscall"
	"time"
	"unsafe"
)

var linuxProcRoot = "/proc"

const procCacheTTL = 5 * time.Second

type procEntry struct {
	comm string
	seen uint64
}

type procCacheEntry struct {
	root     string
	procs    map[string]*procEntry
	counts   map[string]int
	verified time.Time
	gen      uint64
}

var (
	procCacheMu sync.Mutex
	procCache   procCacheEntry
)

func readProcComm(path string) (string, bool) {
	fd, err := syscall.Open(path, syscall.O_RDONLY|syscall.O_CLOEXEC, 0)
	if err != nil {
		return "", false
	}
	var buf [64]byte
	var n int
	for {
		n, err = syscall.Read(fd, buf[:])
		if err != syscall.EINTR {
			break
		}
	}
	_ = syscall.Close(fd)
	if n <= 0 {
		return "", false
	}
	return trimASCIIWhitespace(string(buf[:n])), true
}

func trimASCIIWhitespace(s string) string {
	start, end := 0, len(s)
	for start < end && (s[start] == ' ' || s[start] == '\t' || s[start] == '\n' || s[start] == '\r' || s[start] == '\v' || s[start] == '\f') {
		start++
	}
	for end > start && (s[end-1] == ' ' || s[end-1] == '\t' || s[end-1] == '\n' || s[end-1] == '\r' || s[end-1] == '\v' || s[end-1] == '\f') {
		end--
	}
	return s[start:end]
}

func scanProcDir(fd int, visit func([]byte)) {
	var buf [16384]byte
	nameOffset := int(unsafe.Offsetof(syscall.Dirent{}.Name))
	for {
		n, err := syscall.ReadDirent(fd, buf[:])
		if err == syscall.EINTR {
			continue
		}
		if err != nil || n <= 0 {
			return
		}
		off := 0
		for off < n {
			d := (*syscall.Dirent)(unsafe.Pointer(&buf[off]))
			reclen := int(d.Reclen)
			if reclen <= 0 || off+reclen > n || reclen <= nameOffset {
				break
			}
			off += reclen
			maxLen := reclen - nameOffset
			if maxLen > len(d.Name) {
				maxLen = len(d.Name)
			}
			nameLen := 0
			for nameLen < maxLen && d.Name[nameLen] != 0 {
				nameLen++
			}
			if nameLen == 0 {
				continue
			}
			name := unsafe.Slice((*byte)(unsafe.Pointer(&d.Name[0])), nameLen)
			if (nameLen == 1 && name[0] == '.') || (nameLen == 2 && name[0] == '.' && name[1] == '.') {
				continue
			}
			visit(name)
		}
	}
}

func linuxProcessRunning(names ...string) bool {
	procCacheMu.Lock()
	defer procCacheMu.Unlock()
	now := time.Now()
	full := procCache.root != linuxProcRoot || procCache.procs == nil || now.Sub(procCache.verified) > procCacheTTL
	fd, err := syscall.Open(linuxProcRoot, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_CLOEXEC, 0)
	if err != nil {
		return false
	}
	defer syscall.Close(fd)
	if full {
		procs := make(map[string]*procEntry)
		counts := make(map[string]int)
		scanProcDir(fd, func(name []byte) {
			comm, _ := readProcComm(linuxProcRoot + "/" + string(name) + "/comm")
			procs[string(name)] = &procEntry{comm: comm}
			if comm != "" {
				counts[comm]++
			}
		})
		procCache = procCacheEntry{
			root:     linuxProcRoot,
			procs:    procs,
			counts:   counts,
			verified: now,
			gen:      procCache.gen,
		}
	} else {
		procCache.gen++
		gen := procCache.gen
		scanProcDir(fd, func(name []byte) {
			key := unsafe.String(unsafe.SliceData(name), len(name))
			if entry, ok := procCache.procs[key]; ok {
				entry.seen = gen
				return
			}
			comm, _ := readProcComm(linuxProcRoot + "/" + key + "/comm")
			procCache.procs[string(name)] = &procEntry{comm: comm, seen: gen}
			if comm != "" {
				procCache.counts[comm]++
			}
		})
		for pid, entry := range procCache.procs {
			if entry.seen != gen {
				if entry.comm != "" {
					if procCache.counts[entry.comm]--; procCache.counts[entry.comm] <= 0 {
						delete(procCache.counts, entry.comm)
					}
				}
				delete(procCache.procs, pid)
			}
		}
	}
	for _, target := range names {
		if procCache.counts[target] > 0 {
			return true
		}
	}
	return false
}

func CS2Running() bool {
	return linuxProcessRunning("cs2", "cs2linux", "cs2_linux", "cs2.exe")
}

func SteamRunning() bool {
	return linuxProcessRunning("steam", "steamwebhelper")
}
