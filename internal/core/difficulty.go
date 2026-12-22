package core

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type DifficultyInfo struct {
	Current       string   `json:"current"`
	Available     []string `json:"available"`
	ActivePresent bool     `json:"active_present"`
	CS2Running    bool     `json:"cs2_running"`
}

var DifficultyLevels = []string{"Low", "Medium", "High"}

func fileHash(path string) ([32]byte, error) {
	var sum [32]byte
	b, err := os.ReadFile(path)
	if err != nil {
		return sum, err
	}
	return sha256.Sum256(b), nil
}

func ReadDifficulty(csgo string) DifficultyInfo {
	info := DifficultyInfo{CS2Running: CS2Running()}
	if csgo == "" {
		return info
	}
	for _, level := range DifficultyLevels {
		if _, err := os.Stat(filepath.Join(csgo, "overrides", level, "botprofile.vpk")); err == nil {
			info.Available = append(info.Available, level)
		}
	}
	active := filepath.Join(csgo, "overrides", "botprofile.vpk")
	if _, err := os.Stat(active); err == nil {
		info.ActivePresent = true
	}
	activeHash, err := fileHash(active)
	if err != nil {
		return info
	}
	for _, level := range DifficultyLevels {
		src := filepath.Join(csgo, "overrides", level, "botprofile.vpk")
		if _, err := os.Stat(src); err != nil {
			continue
		}
		h, err := fileHash(src)
		if err == nil && h == activeHash {
			info.Current = level
			break
		}
	}
	return info
}

func SetDifficulty(csgo, level string) error {
	return setDifficultyWith(csgo, level, true)
}

func setDifficultyWith(csgo, level string, backup bool) error {
	valid := false
	for _, l := range DifficultyLevels {
		if l == level {
			valid = true
		}
	}
	if !valid {
		return fmt.Errorf("unknown difficulty level %q", level)
	}
	src := filepath.Join(csgo, "overrides", level, "botprofile.vpk")
	if _, err := os.Stat(src); err != nil {
		return fmt.Errorf("difficulty source missing: %w", err)
	}
	dst := filepath.Join(csgo, "overrides", "botprofile.vpk")
	if backup {
		_ = BackupOnce(dst)
	}
	if err := CopyFileAtomic(src, dst); err != nil {
		return err
	}
	h1, err := fileHash(src)
	if err != nil {
		return err
	}
	h2, err := fileHash(dst)
	if err != nil {
		return err
	}
	if h1 != h2 {
		return errors.New("difficulty copy verification failed")
	}
	return nil
}
