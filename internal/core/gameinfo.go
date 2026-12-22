package core

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type ModeInfo struct {
	Current       string `json:"current"`
	OnlinePresent bool   `json:"online_present"`
	BotsPresent   bool   `json:"bots_present"`
	UserCount     int    `json:"user_count"`
	CS2Running    bool   `json:"cs2_running"`
	Pending       bool   `json:"pending"`
}

const (
	botsProfilePath = "csgo/overrides/botprofile.vpk"
	botsMetaModPath = "csgo/addons/metamod"
)

func backupDirForMode(mode string) string {
	if mode == "bots" {
		return "WithBots"
	}
	return "Online"
}

func parseGamePath(line string) string {
	if i := strings.Index(line, "//"); i >= 0 {
		line = line[:i]
	}
	fields := strings.Fields(line)
	if len(fields) < 2 || !strings.EqualFold(fields[0], "Game") {
		return ""
	}
	return fields[1]
}

func isBotPathLine(line string) bool {
	p := parseGamePath(line)
	return strings.EqualFold(p, botsProfilePath) || strings.EqualFold(p, botsMetaModPath)
}

func detectMode(data []byte, csgo string) string {
	count := 0
	lines, _ := splitContentLines(string(data))
	for _, line := range lines {
		if isBotPathLine(line) {
			count++
		}
	}
	switch count {
	case 0:
		return "online"
	case 2:
		return "bots"
	case 1:
		for _, mode := range []string{"online", "bots"} {
			backup, err := os.ReadFile(filepath.Join(csgo, "backup", backupDirForMode(mode), "gameinfo.gi"))
			if err == nil && bytes.Equal(data, backup) {
				return mode
			}
		}
	}
	return ""
}

func ReadMode(csgo, desired string) ModeInfo {
	info := ModeInfo{UserCount: UserCount(csgo), CS2Running: CS2Running()}
	if csgo == "" {
		return info
	}
	root, err := os.ReadFile(filepath.Join(csgo, "gameinfo.gi"))
	if err == nil {
		info.Current = detectMode(root, csgo)
	}
	_, err = os.Stat(filepath.Join(csgo, "backup", backupDirForMode("online"), "gameinfo.gi"))
	info.OnlinePresent = err == nil
	_, err = os.Stat(filepath.Join(csgo, "backup", backupDirForMode("bots"), "gameinfo.gi"))
	info.BotsPresent = err == nil
	info.Pending = info.CS2Running && desired != "" && desired != info.Current
	return info
}

func splitContentLines(data string) ([]string, string) {
	sep := "\n"
	if strings.Contains(data, "\r\n") {
		sep = "\r\n"
	}
	normalized := strings.ReplaceAll(data, "\r\n", "\n")
	return strings.Split(normalized, "\n"), sep
}

func joinContentLines(lines []string, sep string) string {
	return strings.ReplaceAll(strings.Join(lines, "\n"), "\n", sep)
}

func stripBotLines(data string) string {
	lines, sep := splitContentLines(data)
	out := make([]string, 0, len(lines))
	for i := 0; i < len(lines); i++ {
		if isBotPathLine(lines[i]) {
			if i+1 < len(lines) && strings.TrimSpace(lines[i+1]) == "" {
				i++
			}
			continue
		}
		out = append(out, lines[i])
	}
	return joinContentLines(out, sep)
}

func verifyMode(path, mode string) error {
	got, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if detectMode(got, filepath.Dir(path)) != mode {
		return fmt.Errorf("gameinfo.gi did not switch to %s", mode)
	}
	return nil
}

func SetMode(csgo, mode string) error {
	return setModeWith(csgo, mode, true)
}

func setModeWith(csgo, mode string, backup bool) error {
	if mode != "online" && mode != "bots" {
		return fmt.Errorf("unknown mode: %s", mode)
	}
	path := filepath.Join(csgo, "gameinfo.gi")
	b, err := os.ReadFile(path)
	if err != nil {
		backup, berr := os.ReadFile(filepath.Join(csgo, "backup", backupDirForMode(mode), "gameinfo.gi"))
		if berr != nil {
			return fmt.Errorf("mode source missing: %w", berr)
		}
		if werr := WriteFileAtomic(path, backup, 0o644); werr != nil {
			return werr
		}
		return verifyMode(path, mode)
	}

	var updated string
	if mode == "online" {
		updated = stripBotLines(string(b))
	} else {
		stripped := stripBotLines(string(b))
		lines, sep := splitContentLines(stripped)
		lowViolence := -1
		for i, line := range lines {
			fields := strings.Fields(line)
			if len(fields) > 0 && strings.EqualFold(fields[0], "Game_LowViolence") {
				lowViolence = i
				break
			}
		}
		game := -1
		for i := lowViolence + 1; lowViolence >= 0 && i < len(lines); i++ {
			if strings.EqualFold(parseGamePath(lines[i]), "csgo") {
				game = i
				break
			}
		}
		if lowViolence < 0 || game < 0 {
			return fmt.Errorf("gameinfo.gi: Game_LowViolence / Game csgo search paths not found")
		}
		botPaths := []string{
			"            Game\t" + botsProfilePath,
			"",
			"            Game\t" + botsMetaModPath,
			"",
		}
		withBlock := make([]string, 0, len(lines)+len(botPaths))
		withBlock = append(withBlock, lines[:game]...)
		withBlock = append(withBlock, botPaths...)
		withBlock = append(withBlock, lines[game:]...)
		updated = joinContentLines(withBlock, sep)
	}

	if updated != string(b) {
		if backup {
			_ = BackupOnce(path)
		}
		if err := WriteFileAtomic(path, []byte(updated), 0o644); err != nil {
			return err
		}
	}
	return verifyMode(path, mode)
}
