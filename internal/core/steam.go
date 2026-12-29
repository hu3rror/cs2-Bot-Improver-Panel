package core

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

type LaunchResult struct {
	Options  string `json:"options"`
	Insecure bool   `json:"insecure"`
	Updated  int    `json:"updated"`
}

func steamUserConfigs(root string) []string {
	matches, _ := filepath.Glob(filepath.Join(root, "userdata", "*", "config", "localconfig.vdf"))
	sort.Strings(matches)
	return matches
}

func vdfKeyValue(line string) (key, value string, hasValue bool) {
	t := strings.TrimSpace(line)
	if !strings.HasPrefix(t, "\"") {
		return "", "", false
	}
	end := 1
	var kb strings.Builder
	for end < len(t) {
		if t[end] == '\\' && end+1 < len(t) {
			kb.WriteByte(t[end+1])
			end += 2
			continue
		}
		if t[end] == '"' {
			break
		}
		kb.WriteByte(t[end])
		end++
	}
	if end >= len(t) {
		return "", "", false
	}
	rest := strings.TrimSpace(t[end+1:])
	if strings.HasPrefix(rest, "{") {
		return kb.String(), "", false
	}
	if !strings.HasPrefix(rest, "\"") {
		return kb.String(), "", false
	}
	rest = rest[1:]
	var val strings.Builder
	for i := 0; i < len(rest); i++ {
		if rest[i] == '\\' && i+1 < len(rest) {
			val.WriteByte(rest[i+1])
			i++
			continue
		}
		if rest[i] == '"' {
			break
		}
		val.WriteByte(rest[i])
	}
	return kb.String(), val.String(), true
}

func inApp730(stack []string) bool {
	n := len(stack)
	return n >= 2 && strings.EqualFold(stack[n-2], "apps") && stack[n-1] == "730"
}

func inSteamApps(stack []string) bool {
	n := len(stack)
	return n >= 4 && strings.EqualFold(stack[n-1], "apps") && strings.EqualFold(stack[n-2], "Steam") && strings.EqualFold(stack[n-3], "Valve") && strings.EqualFold(stack[n-4], "Software")
}

func launchOptionsValue(existing string, insecure bool) string {
	fields := strings.Fields(existing)
	out := fields[:0]
	for _, f := range fields {
		if !strings.EqualFold(f, "-insecure") {
			out = append(out, f)
		}
	}
	if insecure {
		out = append(out, "-insecure")
	}
	return strings.Join(out, " ")
}

func editLaunchOptions(data string, insecure bool) (string, bool, bool) {
	crlf := strings.Contains(data, "\r\n")
	lines := strings.Split(strings.ReplaceAll(data, "\r\n", "\n"), "\n")
	var stack []string
	pending := ""
	found := false
	changed := false
	for i := 0; i < len(lines); i++ {
		t := strings.TrimSpace(lines[i])
		if t == "" || strings.HasPrefix(t, "//") {
			continue
		}
		if t == "{" {
			stack = append(stack, pending)
			pending = ""
			continue
		}
		if t == "}" {
			if insecure && !found && inApp730(stack) {
				indent := lines[i][:len(lines[i])-len(strings.TrimLeft(lines[i], " \t"))] + "\t"
				insert := indent + "\"LaunchOptions\"\t\t\"" + launchOptionsValue("", insecure) + "\""
				lines = append(lines[:i], append([]string{insert}, lines[i:]...)...)
				found, changed = true, true
			} else if insecure && !found && inSteamApps(stack) {
				indent := lines[i][:len(lines[i])-len(strings.TrimLeft(lines[i], " \t"))] + "\t"
				block := []string{
					indent + "\"730\"",
					indent + "{",
					indent + "\t\"LaunchOptions\"\t\t\"" + launchOptionsValue("", insecure) + "\"",
					indent + "}",
				}
				lines = append(lines[:i], append(block, lines[i:]...)...)
				found, changed = true, true
				i += len(block)
			}
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
			continue
		}
		key, value, hasValue := vdfKeyValue(lines[i])
		if key == "" {
			continue
		}
		if !hasValue {
			if strings.Contains(t, "{") {
				stack = append(stack, key)
				pending = ""
			} else {
				pending = key
			}
			continue
		}
		if key == "LaunchOptions" && inApp730(stack) {
			found = true
			next := launchOptionsValue(value, insecure)
			if next != value {
				indent := lines[i][:len(lines[i])-len(strings.TrimLeft(lines[i], " \t"))]
				lines[i] = indent + "\"LaunchOptions\"\t\t\"" + next + "\""
				changed = true
			}
		}
	}
	out := strings.Join(lines, "\n")
	if crlf {
		out = strings.ReplaceAll(out, "\n", "\r\n")
	}
	return out, changed, found
}

func writeLaunchOptions(path string, insecure bool) (bool, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	out, changed, found := editLaunchOptions(string(b), insecure)
	if !found {
		return false, nil
	}
	if !changed {
		return false, nil
	}
	if err := BackupOnce(path); err != nil {
		return false, err
	}
	if err := WriteFileAtomic(path, []byte(out), 0o644); err != nil {
		return false, err
	}
	return true, nil
}

func launchRoots(csgo string) []string {
	var roots []string
	seen := map[string]bool{}
	add := func(root string) {
		if root == "" {
			return
		}
		key := strings.ToLower(filepath.Clean(root))
		if seen[key] {
			return
		}
		seen[key] = true
		roots = append(roots, root)
	}
	add(SteamRootFromCSGO(csgo))
	for _, root := range steamRoots() {
		add(root)
	}
	return roots
}

func launchOptionPaths(csgo string) []string {
	var paths []string
	for _, root := range launchRoots(csgo) {
		paths = append(paths, steamUserConfigs(root)...)
	}
	return paths
}

func PreflightLaunchOptions(csgo string) error {
	for _, path := range launchOptionPaths(csgo) {
		info, err := os.Stat(path)
		if err != nil {
			return errors.New("steam launch options target unavailable")
		}
		if !info.Mode().IsRegular() {
			return errors.New("steam launch options target is not a regular file")
		}
		readProbe, err := os.Open(path)
		if err != nil {
			return errors.New("steam launch options file is not readable")
		}
		if err := readProbe.Close(); err != nil {
			return errors.New("steam launch options preflight failed")
		}
		writeProbe, err := os.OpenFile(path, os.O_WRONLY, 0)
		if err != nil {
			return errors.New("steam launch options file is not writable")
		}
		if err := writeProbe.Close(); err != nil {
			return errors.New("steam launch options preflight failed")
		}
		tmp, err := os.CreateTemp(filepath.Dir(path), ".preflight-*")
		if err != nil {
			return errors.New("steam launch options directory is not writable")
		}
		tmpName := tmp.Name()
		if err := tmp.Close(); err != nil {
			_ = os.Remove(tmpName)
			return errors.New("steam launch options preflight failed")
		}
		if err := os.Remove(tmpName); err != nil {
			return errors.New("steam launch options preflight failed")
		}
	}
	return nil
}

type launchOptionsFileSnapshot struct {
	path string
	data []byte
	mode os.FileMode
}

type LaunchOptionsSnapshot struct {
	files []launchOptionsFileSnapshot
}

func SnapshotLaunchOptions(csgo string) (LaunchOptionsSnapshot, error) {
	var snapshot LaunchOptionsSnapshot
	for _, path := range launchOptionPaths(csgo) {
		info, err := os.Stat(path)
		if err != nil {
			return LaunchOptionsSnapshot{}, err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return LaunchOptionsSnapshot{}, err
		}
		snapshot.files = append(snapshot.files, launchOptionsFileSnapshot{path: path, data: data, mode: info.Mode().Perm()})
	}
	return snapshot, nil
}

func RestoreLaunchOptions(snapshot LaunchOptionsSnapshot) error {
	var firstErr error
	for _, file := range snapshot.files {
		if err := WriteFileAtomic(file.path, file.data, file.mode); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

func SyncLaunchOptions(csgo string, insecure bool) (int, error) {
	updated := 0
	for _, root := range launchRoots(csgo) {
		for _, path := range steamUserConfigs(root) {
			ok, err := writeLaunchOptions(path, insecure)
			if err != nil {
				return updated, err
			}
			if ok {
				updated++
			}
		}
	}
	return updated, nil
}

func ReconcileLaunchOptions(csgo string, insecure bool) (int, error) {
	return SyncLaunchOptions(csgo, insecure)
}

const LaunchOptionsErrorPrefix = "update launch options: "

func LaunchCS2(csgo string, insecure bool) (LaunchResult, error) {
	updated, err := ReconcileLaunchOptions(csgo, insecure)
	if err != nil {
		return LaunchResult{}, fmt.Errorf("%s%w", LaunchOptionsErrorPrefix, err)
	}
	args := []string{"-applaunch", "730"}
	if insecure {
		args = append(args, "-insecure")
	}
	result := LaunchResult{Options: launchOptionsValue("", insecure), Insecure: insecure, Updated: updated}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		exe := findSteamExecutable(csgo)
		if exe == "" {
			return LaunchResult{}, errors.New("steam executable not found")
		}
		if err := startWindowsSteam(exe, args); err != nil {
			if isElevationRequired(err) {
				if err := elevateWindowsSteam(exe, args); err != nil {
					return LaunchResult{}, errors.New("elevation for Steam was cancelled or failed")
				}
				return result, nil
			}
			return LaunchResult{}, fmt.Errorf("launch steam: %w", err)
		}
		return result, nil
	case "darwin":
		cmd = exec.Command("open", append([]string{"-a", "Steam", "--args"}, args...)...)
	default:
		if steam, err := exec.LookPath("steam"); err == nil {
			cmd = exec.Command(steam, args...)
			break
		}
		flatpak, err := exec.LookPath("flatpak")
		if err != nil {
			return LaunchResult{}, fmt.Errorf("steam executable not found: %w", err)
		}
		cmd = exec.Command(flatpak, append([]string{"run", "com.valvesoftware.Steam"}, args...)...)
	}
	if err := cmd.Start(); err != nil {
		return LaunchResult{}, fmt.Errorf("launch steam: %w", err)
	}
	go cmd.Wait()
	return result, nil
}
