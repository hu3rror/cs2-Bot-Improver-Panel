package core

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	maxCatalogSize     = 4 << 20
	maxCatalogSigSize  = 4 << 10
	catalogHTTPTimeout = 6 * time.Second
)

func CatalogPublicKey() (ed25519.PublicKey, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(catalogPublicKeyBase64))
	if err != nil {
		return nil, fmt.Errorf("decode embedded catalog public key: %w", err)
	}
	if len(raw) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("embedded catalog public key has length %d", len(raw))
	}
	return ed25519.PublicKey(raw), nil
}

func fetchCatalog(ctx context.Context, catalogURL, signatureURL string, pub ed25519.PublicKey) (Catalog, error) {
	data, err := fetchCatalogBytes(ctx, catalogURL, maxCatalogSize)
	if err != nil {
		return Catalog{}, fmt.Errorf("fetch catalog: %w", err)
	}
	sig, err := fetchCatalogBytes(ctx, signatureURL, maxCatalogSigSize)
	if err != nil {
		return Catalog{}, fmt.Errorf("fetch catalog signature: %w", err)
	}
	return VerifyCatalog(data, sig, pub)
}

func fetchCatalogBytes(ctx context.Context, url string, limit int64) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, catalogHTTPTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "cs2-bot-improver-panel")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("response exceeds %d bytes", limit)
	}
	return data, nil
}
