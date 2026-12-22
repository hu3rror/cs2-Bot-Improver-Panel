//go:build windows

package core

import (
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

func processRunning(names ...string) bool {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return false
	}
	defer windows.CloseHandle(snap)
	var pe windows.ProcessEntry32
	pe.Size = uint32(unsafe.Sizeof(pe))
	if err := windows.Process32First(snap, &pe); err != nil {
		return false
	}
	for {
		name := windows.UTF16ToString(pe.ExeFile[:])
		for _, target := range names {
			if strings.EqualFold(name, target) {
				return true
			}
		}
		if err := windows.Process32Next(snap, &pe); err != nil {
			return false
		}
	}
}

func CS2Running() bool {
	return processRunning("cs2.exe")
}

func SteamRunning() bool {
	return processRunning("steam.exe", "steamchina.exe", "perfectworldsteam.exe")
}
