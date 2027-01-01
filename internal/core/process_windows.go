//go:build windows

package core

import (
	"strings"

	"golang.org/x/sys/windows"
)

func processRunning(names ...string) bool {
	pids := make([]uint32, 1024)
	var bytesReturned uint32
	for {
		if err := windows.EnumProcesses(pids, &bytesReturned); err != nil {
			return false
		}
		if int(bytesReturned) < len(pids)*4 {
			pids = pids[:bytesReturned/4]
			break
		}
		pids = make([]uint32, len(pids)*2)
	}
	var image [260]uint16
	for _, pid := range pids {
		if pid == 0 {
			continue
		}
		h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
		if err != nil {
			continue
		}
		size := uint32(len(image))
		err = windows.QueryFullProcessImageName(h, 0, &image[0], &size)
		windows.CloseHandle(h)
		if err != nil || size == 0 {
			continue
		}
		path := windows.UTF16ToString(image[:size])
		if i := strings.LastIndexAny(path, `\/`); i >= 0 {
			path = path[i+1:]
		}
		for _, target := range names {
			if strings.EqualFold(path, target) {
				return true
			}
		}
	}
	return false
}

func CS2Running() bool {
	return processRunning("cs2.exe")
}

func SteamRunning() bool {
	return processRunning("steam.exe", "steamchina.exe", "perfectworldsteam.exe")
}
