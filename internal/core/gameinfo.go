package core

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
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

func asciiSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\v' || c == '\f' || c == '\r'
}

func equalFoldASCII(b []byte, s string) bool {
	if len(b) != len(s) {
		return false
	}
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		d := s[i]
		if d >= 'A' && d <= 'Z' {
			d += 'a' - 'A'
		}
		if c != d {
			return false
		}
	}
	return true
}

func gamePathLineIsBot(line []byte) bool {
	if idx := bytes.Index(line, []byte("//")); idx >= 0 {
		line = line[:idx]
	}
	i := 0
	for i < len(line) && asciiSpace(line[i]) {
		i++
	}
	if i >= len(line) {
		return false
	}
	first := i
	for i < len(line) && !asciiSpace(line[i]) {
		i++
	}
	if !equalFoldASCII(line[first:i], "Game") {
		return false
	}
	for i < len(line) && asciiSpace(line[i]) {
		i++
	}
	if i >= len(line) {
		return false
	}
	second := i
	for i < len(line) && !asciiSpace(line[i]) {
		i++
	}
	path := line[second:i]
	return equalFoldASCII(path, botsProfilePath) || equalFoldASCII(path, botsMetaModPath)
}

func detectMode(data []byte, csgo string) string {
	count := 0
	for pos := 0; pos < len(data); {
		end := bytes.IndexByte(data[pos:], '\n')
		var line []byte
		if end < 0 {
			line = data[pos:]
			pos = len(data)
		} else {
			line = data[pos : pos+end]
			pos += end + 1
		}
		if len(line) > 0 && line[len(line)-1] == '\r' {
			line = line[:len(line)-1]
		}
		if gamePathLineIsBot(line) {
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
			backup, err := cachedFileBytes(filepath.Join(csgo, "backup", backupDirForMode(mode), "gameinfo.gi"))
			if err == nil && bytes.Equal(data, backup) {
				return mode
			}
		}
	}
	return ""
}

func ReadMode(csgo, desired string) ModeInfo {
	return ReadModeWithRunning(csgo, desired, CS2Running())
}

func ReadModeWithRunning(csgo, desired string, running bool) ModeInfo {
	return readMode(csgo, desired, running)
}

type cachedModeFile struct {
	stamp fileStamp
	ok    bool
}

type cachedModeEntry struct {
	game      cachedModeFile
	online    cachedModeFile
	bots      cachedModeFile
	userdata  cachedModeFile
	userCount int
	current   string
}

var (
	modeCacheMu sync.Mutex
	modeCache   = map[string]cachedModeEntry{}
)

func modeFileAt(path string) cachedModeFile {
	stamp, err := statStamp(path)
	if err != nil {
		evictBytes(path)
		return cachedModeFile{}
	}
	return cachedModeFile{stamp: stamp, ok: true}
}

func countUserDirs(csgo string) int {
	root := SteamRootFromCSGO(csgo)
	if root == "" {
		return 0
	}
	entries, err := os.ReadDir(filepath.Join(root, "userdata"))
	if err != nil {
		return 0
	}
	n := 0
	for _, e := range entries {
		if e.IsDir() {
			n++
		}
	}
	return n
}

func readMode(csgo, desired string, running bool) ModeInfo {
	info := ModeInfo{CS2Running: running}
	if csgo == "" {
		info.Pending = running && desired != "" && desired != info.Current
		return info
	}
	root, gameStamp, gameErr := cachedFileBytesStamp(filepath.Join(csgo, "gameinfo.gi"))
	gameFile := cachedModeFile{}
	if gameErr == nil {
		gameFile = cachedModeFile{stamp: gameStamp, ok: true}
	}
	onlineFile := modeFileAt(filepath.Join(csgo, "backup", backupDirForMode("online"), "gameinfo.gi"))
	botsFile := modeFileAt(filepath.Join(csgo, "backup", backupDirForMode("bots"), "gameinfo.gi"))
	var userdataFile cachedModeFile
	if steamRoot := SteamRootFromCSGO(csgo); steamRoot != "" {
		userdataFile = modeFileAt(filepath.Join(steamRoot, "userdata"))
	}
	modeCacheMu.Lock()
	entry, hit := modeCache[csgo]
	if hit && entry.game == gameFile && entry.online == onlineFile && entry.bots == botsFile && entry.userdata == userdataFile {
		modeCacheMu.Unlock()
		info.Current = entry.current
		info.UserCount = entry.userCount
		info.OnlinePresent = onlineFile.ok
		info.BotsPresent = botsFile.ok
		info.Pending = info.CS2Running && desired != "" && desired != info.Current
		return info
	}
	current := ""
	if gameErr == nil {
		current = detectMode(root, csgo)
	}
	userCount := 0
	if hit && entry.userdata == userdataFile {
		userCount = entry.userCount
	} else if userdataFile.ok {
		userCount = countUserDirs(csgo)
	}
	modeCache[csgo] = cachedModeEntry{
		game:      gameFile,
		online:    onlineFile,
		bots:      botsFile,
		userdata:  userdataFile,
		userCount: userCount,
		current:   current,
	}
	modeCacheMu.Unlock()
	info.Current = current
	info.UserCount = userCount
	info.OnlinePresent = onlineFile.ok
	info.BotsPresent = botsFile.ok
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
