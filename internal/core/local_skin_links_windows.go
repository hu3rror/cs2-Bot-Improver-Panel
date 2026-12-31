//go:build windows

package core

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"

	"golang.org/x/sys/windows"
)

func createLocalSkinDirLink(linkPath, targetPath string) error {
	cmd := exec.Command("cmd.exe", "/c", "mklink", "/J", linkPath, targetPath)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd.Run()
}

func createLocalSkinFileLink(linkPath, targetPath string) error {
	return os.Link(targetPath, linkPath)
}

func localSkinPathIsLinkObject(path string) bool {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return false
	}
	attrs, err := windows.GetFileAttributes(p)
	if err != nil {
		return false
	}
	return attrs&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0
}

func hideLocalSkinStorePath(csgo string) error {
	store := filepath.Join(csgo, LocalSkinPluginStoreRelPath)
	p, err := windows.UTF16PtrFromString(store)
	if err != nil {
		return err
	}
	attrs, err := windows.GetFileAttributes(p)
	if err != nil {
		return err
	}
	return windows.SetFileAttributes(p, attrs|windows.FILE_ATTRIBUTE_HIDDEN)
}
