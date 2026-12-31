//go:build !windows

package core

import (
	"os"
	"path/filepath"
)

func createLocalSkinDirLink(linkPath, targetPath string) error {
	rel, err := filepath.Rel(filepath.Dir(linkPath), targetPath)
	if err != nil {
		return err
	}
	return os.Symlink(rel, linkPath)
}

func createLocalSkinFileLink(linkPath, targetPath string) error {
	rel, err := filepath.Rel(filepath.Dir(linkPath), targetPath)
	if err != nil {
		return err
	}
	return os.Symlink(rel, linkPath)
}

func localSkinPathIsLinkObject(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.Mode()&os.ModeSymlink != 0
}

func hideLocalSkinStorePath(string) error {
	return nil
}
