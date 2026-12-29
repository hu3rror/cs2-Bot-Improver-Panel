package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestProductionUsesOnlyComponentLifecycleService(t *testing.T) {
	forbidden := regexp.MustCompile(`core\.(InstallUpstreamPatch|InstallPatchArchive|InstallLocalSkinPlugin|EnableLocalSkinPlugin|UninstallLocalSkinPlugin)\(`)
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if name == ".git" || name == "internal" && path == "internal" {
				return filepath.SkipDir
			}
			if strings.HasPrefix(name, ".") && path != "." {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") || strings.HasPrefix(path, "internal"+string(filepath.Separator)) {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if match := forbidden.FindString(string(data)); match != "" {
			t.Errorf("%s calls legacy wrapper %s", path, match)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
