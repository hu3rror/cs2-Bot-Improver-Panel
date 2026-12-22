package core

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestLibraryRootsUnescapesVDF(t *testing.T) {
	root := t.TempDir()
	vdf := `"libraryfolders"
{
	"0"
	{
		"path"		"C:\\Program Files (x86)\\Steam"
	}
	"1"
	{
		"path"		"D:\\SteamLibrary"
	}
}
`
	if err := os.MkdirAll(filepath.Join(root, "steamapps"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "steamapps", "libraryfolders.vdf"), []byte(vdf), 0o644); err != nil {
		t.Fatal(err)
	}
	roots := libraryRoots(root)
	want := map[string]bool{root: true, `C:\Program Files (x86)\Steam`: true, `D:\SteamLibrary`: true}
	for _, r := range roots {
		delete(want, r)
	}
	if len(want) != 0 {
		t.Fatalf("missing roots %v in %v", want, roots)
	}
}

func TestPathKeyFoldsCaseWhenRequested(t *testing.T) {
	upper := filepath.Join("F:", "Steam", "steamapps", "common", "csgo", "game", "csgo")
	lower := filepath.Join("f:", "steam", "steamapps", "common", "csgo", "game", "csgo")
	if pathKey(upper, true) != pathKey(lower, true) {
		t.Fatalf("folded keys differ: %q vs %q", pathKey(upper, true), pathKey(lower, true))
	}
	if pathKey(upper, false) == pathKey(lower, false) {
		t.Fatal("unfolded keys must keep letter case")
	}
	if pathKey(upper, true) != pathKey(upper+string(filepath.Separator)+".", true) {
		t.Fatal("folded keys must ignore trailing separators and dot elements")
	}
}

func TestDetectDedupesEquivalentPaths(t *testing.T) {
	dir := t.TempDir()
	csgo := filepath.Join(dir, "game", "csgo")
	if err := os.MkdirAll(csgo, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(csgo, "gameinfo.gi"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	d := Detect([]string{dir, dir + string(filepath.Separator), filepath.Join(dir, "."), csgo})
	n := 0
	for _, c := range d.Candidates {
		if c == csgo {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("want one candidate for %s, got %d in %v", csgo, n, d.Candidates)
	}
}

func isolateCoreSteamEnv(t *testing.T) string {
	t.Helper()
	requireIsolatedSteam(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("ProgramFiles", filepath.Join(home, "program-files"))
	t.Setenv("ProgramFiles(x86)", filepath.Join(home, "program-files-x86"))
	return home
}

func coreFakeSteamRoot(t *testing.T, home string) string {
	t.Helper()
	switch runtime.GOOS {
	case "windows":
		return filepath.Join(home, "program-files-x86", "Steam")
	case "darwin":
		return filepath.Join(home, "Library", "Application Support", "Steam")
	default:
		return filepath.Join(home, ".steam", "steam")
	}
}

func writeTestCSGO(t *testing.T, csgo string) {
	t.Helper()
	if err := os.MkdirAll(csgo, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(csgo, "gameinfo.gi"), []byte("Game\tcsgo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestDetectIncludesCustomPathsAndDeduplicatesWithoutSteam(t *testing.T) {
	isolateCoreSteamEnv(t)
	base := t.TempDir()
	csgo := filepath.Join(base, "game", "csgo")
	writeTestCSGO(t, csgo)
	d := Detect([]string{base, base + string(filepath.Separator), filepath.Join(base, "."), csgo})
	if d.SteamFound {
		t.Fatalf("SteamFound = true without a Steam root")
	}
	if len(d.Candidates) != 1 || d.Candidates[0] != csgo {
		t.Fatalf("Candidates = %v, want [%s]", d.Candidates, csgo)
	}
	if !d.Valid || d.Selected != csgo || d.NeedsChoice {
		t.Fatalf("directory = %+v, want valid selected %q", d, csgo)
	}
}

func TestDetectSteamFoundWithoutCSGO(t *testing.T) {
	home := isolateCoreSteamEnv(t)
	if err := os.MkdirAll(coreFakeSteamRoot(t, home), 0o755); err != nil {
		t.Fatal(err)
	}
	d := Detect(nil)
	if !d.SteamFound {
		t.Fatal("SteamFound = false with a Steam root present")
	}
	if len(d.Candidates) != 0 || d.Valid || d.Selected != "" || d.NeedsChoice {
		t.Fatalf("directory = %+v, want Steam found with no candidates", d)
	}
}

func TestDetectSteamAndCustomCandidateDeduplicate(t *testing.T) {
	home := isolateCoreSteamEnv(t)
	root := coreFakeSteamRoot(t, home)
	csgo := filepath.Join(root, "steamapps", "common", "Counter-Strike Global Offensive", "game", "csgo")
	writeTestCSGO(t, csgo)
	d := Detect([]string{csgo})
	if !d.SteamFound {
		t.Fatal("SteamFound = false with a Steam root present")
	}
	if len(d.Candidates) != 1 || d.Candidates[0] != csgo {
		t.Fatalf("Candidates = %v, want [%s]", d.Candidates, csgo)
	}
	if !d.Valid || d.Selected != csgo {
		t.Fatalf("directory = %+v, want valid selected %q", d, csgo)
	}
}
