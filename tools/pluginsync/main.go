package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

func main() {
	dir := flag.String("dir", "internal/core/local_skin_plugin", "directory containing the pinned plugin payload and provenance")
	flag.Parse()
	if err := verify(*dir); err != nil {
		fmt.Fprintln(os.Stderr, "pluginsync:", err)
		os.Exit(1)
	}
}

func verify(dir string) error {
	provenance, err := os.ReadFile(filepath.Join(dir, "plugin-provenance.json"))
	if err != nil {
		return fmt.Errorf("read plugin provenance: %w", err)
	}
	archive, err := os.ReadFile(filepath.Join(dir, core.LocalSkinPluginArchiveName))
	if err != nil {
		return fmt.Errorf("read plugin archive: %w", err)
	}
	license, err := os.ReadFile(filepath.Join(dir, core.LocalSkinPluginLicenseFile))
	if err != nil {
		return fmt.Errorf("read plugin license: %w", err)
	}
	return core.ValidateLocalSkinPluginPayload(provenance, archive, license)
}
