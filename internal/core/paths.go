package core

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
)

type Directory struct {
	Candidates  []string `json:"candidates"`
	Selected    string   `json:"selected"`
	Valid       bool     `json:"valid"`
	SteamFound  bool     `json:"steam_found"`
	NeedsChoice bool     `json:"needs_choice"`
}

var vdfPath = regexp.MustCompile(`"path"\s+"([^"]+)"`)

func NormalizeCSGO(p string) string {
	p = filepath.Clean(strings.TrimSpace(p))
	if p == "" || p == "." {
		return ""
	}
	if IsCSGO(p) {
		return p
	}
	if strings.EqualFold(filepath.Base(p), "game") {
		q := filepath.Join(p, "csgo")
		if IsCSGO(q) {
			return q
		}
	}
	q := filepath.Join(p, "game", "csgo")
	if IsCSGO(q) {
		return q
	}
	return p
}

func IsCSGO(p string) bool {
	if p == "" {
		return false
	}
	if _, err := os.Stat(filepath.Join(p, "pak01_dir.vpk")); err == nil {
		return true
	}
	if _, err := os.Stat(filepath.Join(p, "gameinfo.gi")); err == nil {
		return true
	}
	return false
}

var caseInsensitivePaths = runtime.GOOS == "windows" || runtime.GOOS == "darwin"

func pathKey(p string, foldCase bool) string {
	p = filepath.Clean(p)
	if foldCase {
		return strings.ToLower(p)
	}
	return p
}

func SamePath(a, b string) bool {
	return pathKey(a, caseInsensitivePaths) == pathKey(b, caseInsensitivePaths)
}

func Detect(custom []string) Directory {
	seen := map[string]bool{}
	var candidates []string
	add := func(p string) {
		p = NormalizeCSGO(p)
		if p == "" {
			return
		}
		key := pathKey(p, caseInsensitivePaths)
		if seen[key] {
			return
		}
		seen[key] = true
		if IsCSGO(p) {
			candidates = append(candidates, p)
		}
	}
	for _, p := range custom {
		add(p)
	}
	steamFound := false
	for _, root := range steamRoots() {
		if _, err := os.Stat(root); err != nil {
			continue
		}
		steamFound = true
		for _, lib := range libraryRoots(root) {
			add(filepath.Join(lib, "steamapps", "common", "Counter-Strike Global Offensive"))
		}
	}
	sort.Strings(candidates)
	d := Directory{Candidates: candidates, SteamFound: steamFound}
	switch len(candidates) {
	case 0:
	case 1:
		d.Selected, d.Valid = candidates[0], true
	default:
		d.NeedsChoice = true
	}
	return d
}

func steamRoots() []string {
	home, _ := os.UserHomeDir()
	var roots []string
	switch runtime.GOOS {
	case "windows":
		for _, env := range []string{"ProgramFiles(x86)", "ProgramFiles"} {
			if base := os.Getenv(env); base != "" {
				roots = append(roots,
					filepath.Join(base, "Steam"),
					filepath.Join(base, "Perfect World", "Steam"),
					filepath.Join(base, "SteamChina"),
				)
			}
		}
		roots = append(roots, steamRegistryRoots()...)
	case "darwin":
		roots = append(roots, filepath.Join(home, "Library", "Application Support", "Steam"))
	default:
		roots = append(roots,
			filepath.Join(home, ".steam", "steam"),
			filepath.Join(home, ".steam", "root"),
			filepath.Join(home, ".local", "share", "Steam"),
			filepath.Join(home, ".var", "app", "com.valvesoftware.Steam", ".local", "share", "Steam"),
		)
	}
	return roots
}

func libraryRoots(root string) []string {
	roots := []string{root}
	for _, rel := range []string{"steamapps/libraryfolders.vdf", "config/libraryfolders.vdf"} {
		b, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			continue
		}
		for _, m := range vdfPath.FindAllStringSubmatch(string(b), -1) {
			value := m[1]
			if unquoted, err := strconv.Unquote(`"` + value + `"`); err == nil {
				value = unquoted
			}
			roots = append(roots, filepath.Clean(value))
		}
	}
	return roots
}

func SteamRootFromCSGO(csgo string) string {
	root := filepath.Clean(filepath.Join(csgo, "..", "..", "..", "..", ".."))
	if _, err := os.Stat(filepath.Join(root, "steamapps")); err == nil {
		return root
	}
	return ""
}

func UserCount(csgo string) int {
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
