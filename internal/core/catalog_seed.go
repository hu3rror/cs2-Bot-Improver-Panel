//go:build !e2e

package core

import _ "embed"

//go:embed catalog_seed.json
var seedCatalogJSON []byte

func seedCatalogData() ([]byte, error) {
	return seedCatalogJSON, nil
}
