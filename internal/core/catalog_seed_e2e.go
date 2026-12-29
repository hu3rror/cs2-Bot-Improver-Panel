//go:build e2e

package core

import (
	_ "embed"
	"fmt"
	"os"
)

//go:embed catalog_seed.json
var defaultSeedCatalogJSON []byte

var seedCatalogJSON = defaultSeedCatalogJSON

func seedCatalogData() ([]byte, error) {
	path := os.Getenv("CS2BI_E2E_CATALOG")
	if path == "" {
		return defaultSeedCatalogJSON, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read e2e catalog %q: %w", path, err)
	}
	return data, nil
}
