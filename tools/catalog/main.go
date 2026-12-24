package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/hu3rror/cs2-Bot-Improver-Panel/internal/core"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "prepare":
		err = runPrepare(os.Args[2:])
	case "merge":
		err = runMerge(os.Args[2:])
	case "sign":
		err = runSign(os.Args[2:])
	case "verify":
		err = runVerify(os.Args[2:])
	case "keygen":
		err = runKeygen(os.Args[2:])
	default:
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: catalog <prepare|merge|sign|verify|keygen> [flags]")
}

func runPrepare(args []string) error {
	fs := flag.NewFlagSet("prepare", flag.ContinueOnError)
	archive := fs.String("archive", "", "path to the upstream patch zip archive")
	tag := fs.String("tag", "", "upstream release tag, for example v1.4.10")
	assetURL := fs.String("asset-url", "", "download URL for the archive")
	buildID := fs.String("build-id", "", "verified CS2 build id")
	patchVersion := fs.String("patch-version", "", "CS2 steam.inf PatchVersion")
	sourceRevision := fs.String("source-revision", "", "CS2 steam.inf SourceRevision")
	csgo := fs.String("csgo", "", "CS2 directory used read-only to fill build metadata")
	platform := fs.String("platform", "windows", "upstream patch platform: windows or linux")
	out := fs.String("out", "", "output catalog JSON path")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *archive == "" || *tag == "" || *out == "" {
		return errors.New("prepare requires -archive, -tag and -out")
	}
	if !strings.HasPrefix(*tag, "v") {
		*tag = "v" + *tag
	}
	assetName := filepath.Base(*archive)
	if *assetURL == "" {
		*assetURL = fmt.Sprintf("https://github.com/ed0ard/CS2-Bot-Improver/releases/download/%s/%s", *tag, assetName)
	}
	if *csgo != "" {
		info, err := core.InspectCS2Info(*csgo)
		if err != nil {
			return err
		}
		if *buildID == "" {
			*buildID = info.BuildID
		}
		if *patchVersion == "" {
			*patchVersion = info.PatchVersion
		}
		if *sourceRevision == "" {
			*sourceRevision = info.SourceRevision
		}
	}
	if *buildID == "" {
		return errors.New("prepare requires -build-id or -csgo")
	}
	st, err := os.Stat(*archive)
	if err != nil {
		return err
	}
	f, err := os.Open(*archive)
	if err != nil {
		return err
	}
	h := sha256.New()
	_, copyErr := io.Copy(h, f)
	closeErr := f.Close()
	if copyErr != nil {
		return copyErr
	}
	if closeErr != nil {
		return closeErr
	}
	normalizedPlatform, err := core.NormalizePlatform(*platform)
	if err != nil {
		return err
	}
	inspection, err := core.InspectArchiveForPlatform(*archive, normalizedPlatform)
	if err != nil {
		return err
	}
	entry := core.CatalogEntry{
		Tag:          *tag,
		Platform:     normalizedPlatform,
		IgnoredFiles: inspection.IgnoredFiles,
		Asset:        core.CatalogAsset{Name: assetName, URL: *assetURL, Size: st.Size(), SHA256: hex.EncodeToString(h.Sum(nil))},
		ArchiveRoot:  inspection.ArchiveRoot,
		Files:        inspection.Files,
		Markers:      inspection.Markers,
		Probes:       inspection.Probes,
		Verification: core.Verification{
			BuildID:        *buildID,
			PatchVersion:   *patchVersion,
			SourceRevision: *sourceRevision,
			ProbeSetSHA256: core.ProbeSetHash(inspection.Probes),
		},
	}
	catalog := core.Catalog{Version: core.CatalogVersion, Entries: []core.CatalogEntry{entry}}
	data, err := core.MarshalCatalog(catalog)
	if err != nil {
		return err
	}
	if err := os.WriteFile(*out, data, 0o644); err != nil {
		return err
	}
	fmt.Printf("prepared %s (%s): %d files (%d markers), %d probes, archive_root=%q\n", *tag, normalizedPlatform, len(inspection.Files), len(inspection.Markers), len(inspection.Probes), inspection.ArchiveRoot)
	return nil
}

func runMerge(args []string) error {
	fs := flag.NewFlagSet("merge", flag.ContinueOnError)
	basePath := fs.String("base", "", "existing catalog JSON path (optional)")
	updatePath := fs.String("update", "", "catalog JSON with new entries")
	out := fs.String("out", "", "output catalog JSON path")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *updatePath == "" || *out == "" {
		return errors.New("merge requires -update and -out")
	}
	var base core.Catalog
	if *basePath != "" {
		data, err := os.ReadFile(*basePath)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		if err == nil && len(strings.TrimSpace(string(data))) > 0 {
			base, err = core.ParseCatalog(data)
			if err != nil {
				return fmt.Errorf("base: %w", err)
			}
		}
	}
	updateData, err := os.ReadFile(*updatePath)
	if err != nil {
		return err
	}
	update, err := core.ParseCatalog(updateData)
	if err != nil {
		return err
	}
	merged, err := core.MergeCatalogs(base, update)
	if err != nil {
		return err
	}
	data, err := core.MarshalCatalog(merged)
	if err != nil {
		return err
	}
	return os.WriteFile(*out, data, 0o644)
}

func runSign(args []string) error {
	fs := flag.NewFlagSet("sign", flag.ContinueOnError)
	catalogPath := fs.String("catalog", "", "catalog JSON path")
	out := fs.String("out", "", "signature output path")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *catalogPath == "" || *out == "" {
		return errors.New("sign requires -catalog and -out")
	}
	raw := os.Getenv("UPSTREAM_CATALOG_PRIVATE_KEY")
	if raw == "" {
		return errors.New("UPSTREAM_CATALOG_PRIVATE_KEY is not set")
	}
	key, err := decodePrivateKey(raw)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(*catalogPath)
	if err != nil {
		return err
	}
	sig, err := core.SignCatalog(data, key)
	if err != nil {
		return err
	}
	return os.WriteFile(*out, sig, 0o644)
}

func decodePrivateKey(raw string) (ed25519.PrivateKey, error) {
	b, err := base64.StdEncoding.DecodeString(strings.TrimSpace(raw))
	if err != nil {
		return nil, fmt.Errorf("decode private key: %w", err)
	}
	switch len(b) {
	case ed25519.SeedSize:
		return ed25519.NewKeyFromSeed(b), nil
	case ed25519.PrivateKeySize:
		return ed25519.PrivateKey(b), nil
	default:
		return nil, fmt.Errorf("private key must be %d-byte seed or %d-byte key", ed25519.SeedSize, ed25519.PrivateKeySize)
	}
}

func runVerify(args []string) error {
	fs := flag.NewFlagSet("verify", flag.ContinueOnError)
	catalogPath := fs.String("catalog", "", "catalog JSON path")
	sigPath := fs.String("signature", "", "signature path")
	pubKey := fs.String("public-key", "", "base64 Ed25519 public key; defaults to the embedded catalog key")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *catalogPath == "" || *sigPath == "" {
		return errors.New("verify requires -catalog and -signature")
	}
	var pub ed25519.PublicKey
	if *pubKey == "" {
		embedded, err := core.CatalogPublicKey()
		if err != nil {
			return err
		}
		pub = embedded
	} else {
		decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(*pubKey))
		if err != nil || len(decoded) != ed25519.PublicKeySize {
			return errors.New("invalid public key")
		}
		pub = ed25519.PublicKey(decoded)
	}
	data, err := os.ReadFile(*catalogPath)
	if err != nil {
		return err
	}
	sig, err := os.ReadFile(*sigPath)
	if err != nil {
		return err
	}
	cat, err := core.VerifyCatalog(data, sig, pub)
	if err != nil {
		return err
	}
	fmt.Printf("verified catalog: %d entries, latest %s\n", len(cat.Entries), cat.Entries[0].Tag)
	return nil
}

func runKeygen(args []string) error {
	fs := flag.NewFlagSet("keygen", flag.ContinueOnError)
	privateOut := fs.String("private-out", "", "write private key base64 to file")
	publicOut := fs.String("public-out", "", "write public key base64 to file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	privB64 := base64.StdEncoding.EncodeToString(priv)
	pubB64 := base64.StdEncoding.EncodeToString(pub)
	if *privateOut != "" {
		if err := os.WriteFile(*privateOut, []byte(privB64+"\n"), 0o600); err != nil {
			return err
		}
		if *publicOut != "" {
			return os.WriteFile(*publicOut, []byte(pubB64+"\n"), 0o644)
		}
		fmt.Println(pubB64)
		return nil
	}
	out := map[string]string{"private_key": privB64, "public_key": pubB64}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}
