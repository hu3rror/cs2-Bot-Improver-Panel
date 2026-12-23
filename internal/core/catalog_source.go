package core

import (
	"context"
	"crypto/ed25519"
)

const (
	verifiedCatalogURL          = "https://raw.githubusercontent.com/hu3rror/cs2-Bot-Improver-Panel/upstream-catalog/verified.json"
	verifiedCatalogSignatureURL = verifiedCatalogURL + ".sig"
)

type CatalogSourceKind int

const (
	CatalogFromRemote CatalogSourceKind = iota
	CatalogFromSeed
)

type CatalogLoadResult struct {
	Kind CatalogSourceKind
	Err  error
}

type TrustedCatalogSource struct {
	catalogURL   string
	signatureURL string
	publicKey    ed25519.PublicKey
	seed         Catalog
}

func NewTrustedCatalogSource() (TrustedCatalogSource, error) {
	pub, err := CatalogPublicKey()
	if err != nil {
		return TrustedCatalogSource{}, err
	}
	seed, err := SeedCatalog()
	if err != nil {
		return TrustedCatalogSource{}, err
	}
	return TrustedCatalogSource{
		catalogURL:   verifiedCatalogURL,
		signatureURL: verifiedCatalogSignatureURL,
		publicKey:    pub,
		seed:         seed,
	}, nil
}

func (s TrustedCatalogSource) Seed() Catalog {
	return s.seed
}

func (s TrustedCatalogSource) Load(ctx context.Context) (Catalog, CatalogLoadResult) {
	catalog, err := fetchCatalog(ctx, s.catalogURL, s.signatureURL, s.publicKey)
	if err != nil {
		return s.seed, CatalogLoadResult{Kind: CatalogFromSeed, Err: err}
	}
	return catalog, CatalogLoadResult{Kind: CatalogFromRemote}
}
