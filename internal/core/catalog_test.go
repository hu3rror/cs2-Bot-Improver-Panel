package core

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func testSHA(seed string) string {
	return strings.Repeat(seed, 32)
}

func testProbe() Probe {
	return Probe{
		Name:    "addons/BotController/gamedata.json:BuyState.signatures.windows",
		Module:  "server.dll",
		Pattern: "48 89 54 24 ? 48 89 4C 24 ? 55 53",
	}
}

func testCatalogEntry(tag string) CatalogEntry {
	file := CatalogFile{Path: "gameinfo.gi", Size: 12, SHA256: testSHA("ab")}
	probe := testProbe()
	return CatalogEntry{
		Tag:         tag,
		ArchiveRoot: "",
		Asset: CatalogAsset{
			Name:   "CS2BotImprover.zip",
			URL:    "https://github.com/ed0ard/CS2-Bot-Improver/releases/download/" + tag + "/CS2BotImprover.zip",
			Size:   100,
			SHA256: testSHA("cd"),
		},
		Files:   []CatalogFile{file},
		Markers: []CatalogFile{file},
		Probes:  []Probe{probe},
		Verification: Verification{
			BuildID:        "27459479",
			ProbeSetSHA256: ProbeSetHash([]Probe{probe}),
		},
	}
}

func testCatalog(tags ...string) Catalog {
	if len(tags) == 0 {
		tags = []string{"v1.4.10"}
	}
	c := Catalog{Version: CatalogVersion}
	for _, tag := range tags {
		c.Entries = append(c.Entries, testCatalogEntry(tag))
	}
	return c
}

func TestSeedCatalogContainsVerifiedV1410(t *testing.T) {
	c, err := SeedCatalog()
	if err != nil {
		t.Fatalf("SeedCatalog: %v", err)
	}
	if len(c.Entries) != 1 {
		t.Fatalf("seed entries = %d, want 1", len(c.Entries))
	}
	e := c.Entries[0]
	if e.Tag != "v1.4.10" || e.Verification.BuildID != "27459479" {
		t.Fatalf("seed entry = %s for build %s", e.Tag, e.Verification.BuildID)
	}
	if e.Verification.PatchVersion != "1.42.0.2" || e.Verification.SourceRevision != "11349698" {
		t.Fatalf("seed verification = %+v", e.Verification)
	}
	if e.ArchiveRoot != "" {
		t.Fatalf("seed archive_root = %q, want empty", e.ArchiveRoot)
	}
	if len(e.Files) != 566 || len(e.Markers) != 17 || len(e.Probes) != 71 {
		t.Fatalf("seed counts files=%d markers=%d probes=%d", len(e.Files), len(e.Markers), len(e.Probes))
	}
	if e.Asset.Name != "CS2BotImprover.zip" || e.Asset.Size != 73819189 ||
		e.Asset.SHA256 != "8f6013be680236e47ff984e85ca9f6d06224e9f6cde2a293df7296639028b515" {
		t.Fatalf("seed asset = %+v", e.Asset)
	}
	for _, p := range e.Probes {
		if p.Module != "server.dll" && p.Module != "engine2.dll" {
			t.Fatalf("seed probe %q module = %q", p.Name, p.Module)
		}
		if strings.Contains(p.Name, "addons/counterstrikesharp/gamedata/") {
			t.Fatalf("seed probe includes excluded shared gamedata: %s", p.Name)
		}
	}
}

func TestCatalogValidationRejectsInvalidEntries(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*Catalog)
	}{
		{
			name: "unsupported version",
			mutate: func(c *Catalog) {
				c.Version = 2
			},
		},
		{
			name: "no entries",
			mutate: func(c *Catalog) {
				c.Entries = nil
			},
		},
		{
			name: "duplicate tag",
			mutate: func(c *Catalog) {
				c.Entries = append(c.Entries, c.Entries[0])
			},
		},
		{
			name: "duplicate tag case insensitive",
			mutate: func(c *Catalog) {
				e := c.Entries[0]
				e.Tag = "V1.4.10"
				c.Entries = append(c.Entries, e)
			},
		},
		{
			name: "empty tag",
			mutate: func(c *Catalog) {
				c.Entries[0].Tag = " "
			},
		},
		{
			name: "bad asset url",
			mutate: func(c *Catalog) {
				c.Entries[0].Asset.URL = "file:///tmp/x.zip"
			},
		},
		{
			name: "bad asset hash",
			mutate: func(c *Catalog) {
				c.Entries[0].Asset.SHA256 = "short"
			},
		},
		{
			name: "bad asset size",
			mutate: func(c *Catalog) {
				c.Entries[0].Asset.Size = 0
			},
		},
		{
			name: "unsafe archive root",
			mutate: func(c *Catalog) {
				c.Entries[0].ArchiveRoot = "../payload"
			},
		},
		{
			name: "no files",
			mutate: func(c *Catalog) {
				c.Entries[0].Files = nil
			},
		},
		{
			name: "traversal file",
			mutate: func(c *Catalog) {
				c.Entries[0].Files[0].Path = "../gameinfo.gi"
			},
		},
		{
			name: "absolute file",
			mutate: func(c *Catalog) {
				c.Entries[0].Files[0].Path = "/gameinfo.gi"
			},
		},
		{
			name: "backslash file",
			mutate: func(c *Catalog) {
				c.Entries[0].Files[0].Path = "cfg\\x.cfg"
			},
		},
		{
			name: "drive file",
			mutate: func(c *Catalog) {
				c.Entries[0].Files[0].Path = "C:/gameinfo.gi"
			},
		},
		{
			name: "unclean file",
			mutate: func(c *Catalog) {
				c.Entries[0].Files[0].Path = "cfg//x.cfg"
			},
		},
		{
			name: "duplicate file case insensitive",
			mutate: func(c *Catalog) {
				f := c.Entries[0].Files[0]
				f.Path = "GAMEINFO.GI"
				c.Entries[0].Files = append(c.Entries[0].Files, f)
			},
		},
		{
			name: "no markers",
			mutate: func(c *Catalog) {
				c.Entries[0].Markers = nil
			},
		},
		{
			name: "marker not in files",
			mutate: func(c *Catalog) {
				c.Entries[0].Markers[0].Path = "other.dll"
			},
		},
		{
			name: "duplicate marker",
			mutate: func(c *Catalog) {
				c.Entries[0].Markers = append(c.Entries[0].Markers, c.Entries[0].Markers[0])
			},
		},
		{
			name: "empty build id",
			mutate: func(c *Catalog) {
				c.Entries[0].Verification.BuildID = ""
			},
		},
		{
			name: "no probes",
			mutate: func(c *Catalog) {
				c.Entries[0].Probes = nil
			},
		},
		{
			name: "unsupported module",
			mutate: func(c *Catalog) {
				c.Entries[0].Probes[0].Module = "client.dll"
				c.Entries[0].Verification.ProbeSetSHA256 = ProbeSetHash(c.Entries[0].Probes)
			},
		},
		{
			name: "malformed pattern",
			mutate: func(c *Catalog) {
				c.Entries[0].Probes[0].Pattern = "ZZ 11"
				c.Entries[0].Verification.ProbeSetSHA256 = ProbeSetHash(c.Entries[0].Probes)
			},
		},
		{
			name: "double wildcard token",
			mutate: func(c *Catalog) {
				c.Entries[0].Probes[0].Pattern = "48 ?? 11"
				c.Entries[0].Verification.ProbeSetSHA256 = ProbeSetHash(c.Entries[0].Probes)
			},
		},
		{
			name: "all wildcard pattern",
			mutate: func(c *Catalog) {
				c.Entries[0].Probes[0].Pattern = "? ? ?"
				c.Entries[0].Verification.ProbeSetSHA256 = ProbeSetHash(c.Entries[0].Probes)
			},
		},
		{
			name: "patch without expected original",
			mutate: func(c *Catalog) {
				c.Entries[0].Probes[0].Patch = "90 90"
				c.Entries[0].Probes[0].Offset = 1
				c.Entries[0].Verification.ProbeSetSHA256 = ProbeSetHash(c.Entries[0].Probes)
			},
		},
		{
			name: "expected original without patch",
			mutate: func(c *Catalog) {
				c.Entries[0].Probes[0].ExpectedOriginal = "48 89"
				c.Entries[0].Verification.ProbeSetSHA256 = ProbeSetHash(c.Entries[0].Probes)
			},
		},
		{
			name: "patch length mismatch",
			mutate: func(c *Catalog) {
				c.Entries[0].Probes[0].ExpectedOriginal = "48 89"
				c.Entries[0].Probes[0].Patch = "90 90 90"
				c.Entries[0].Probes[0].Offset = 1
				c.Entries[0].Verification.ProbeSetSHA256 = ProbeSetHash(c.Entries[0].Probes)
			},
		},
		{
			name: "negative patch offset",
			mutate: func(c *Catalog) {
				c.Entries[0].Probes[0].ExpectedOriginal = "48 89"
				c.Entries[0].Probes[0].Patch = "90 90"
				c.Entries[0].Probes[0].Offset = -1
				c.Entries[0].Verification.ProbeSetSHA256 = ProbeSetHash(c.Entries[0].Probes)
			},
		},
		{
			name: "offset without patch",
			mutate: func(c *Catalog) {
				c.Entries[0].Probes[0].Offset = 4
				c.Entries[0].Verification.ProbeSetSHA256 = ProbeSetHash(c.Entries[0].Probes)
			},
		},
		{
			name: "duplicate probe name",
			mutate: func(c *Catalog) {
				p := c.Entries[0].Probes[0]
				p.Name = strings.ToUpper(p.Name)
				c.Entries[0].Probes = append(c.Entries[0].Probes, p)
				c.Entries[0].Verification.ProbeSetSHA256 = ProbeSetHash(c.Entries[0].Probes)
			},
		},
		{
			name: "probe set hash mismatch",
			mutate: func(c *Catalog) {
				c.Entries[0].Verification.ProbeSetSHA256 = testSHA("00")
			},
		},
		{
			name: "backslash archive root",
			mutate: func(c *Catalog) {
				c.Entries[0].ArchiveRoot = `root\sub`
			},
		},
		{
			name: "all wildcard expected original",
			mutate: func(c *Catalog) {
				p := &c.Entries[0].Probes[0]
				p.ExpectedOriginal = "? ? ? ? ? ? ? ? ? ? ? ?"
				p.Patch = "90 90 90 90 90 90 90 90 90 90 90 90"
				p.Offset = 0
				c.Entries[0].Verification.ProbeSetSHA256 = ProbeSetHash(c.Entries[0].Probes)
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := testCatalog()
			tc.mutate(&c)
			if err := ValidateCatalog(c); err == nil {
				t.Fatal("ValidateCatalog accepted invalid catalog")
			}
		})
	}
}

func TestMergeCatalogsKeepsHistoryAndSortsNewestFirst(t *testing.T) {
	base := testCatalog("v1.4.9", "v1.4.10")
	base.Entries[0], base.Entries[1] = base.Entries[1], base.Entries[0]
	update := testCatalog("v1.4.10", "v1.4.11")
	update.Entries[0].Verification.PatchVersion = "new"

	merged, err := MergeCatalogs(base, update)
	if err != nil {
		t.Fatalf("MergeCatalogs: %v", err)
	}
	got := []string{}
	for _, e := range merged.Entries {
		got = append(got, e.Tag)
	}
	want := []string{"v1.4.11", "v1.4.10", "v1.4.9"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("merged order = %v, want %v", got, want)
	}
	if merged.Entries[1].Verification.PatchVersion != "new" {
		t.Fatalf("replacement entry not used: %+v", merged.Entries[1].Verification)
	}
}

func TestMergeCatalogsAcceptsEmptyBase(t *testing.T) {
	merged, err := MergeCatalogs(Catalog{}, testCatalog("v1.4.10"))
	if err != nil {
		t.Fatalf("MergeCatalogs: %v", err)
	}
	if len(merged.Entries) != 1 || merged.Entries[0].Tag != "v1.4.10" {
		t.Fatalf("merged = %+v", merged)
	}
}

func TestSignAndVerifyCatalog(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	data, err := MarshalCatalog(testCatalog())
	if err != nil {
		t.Fatal(err)
	}
	sig, err := SignCatalog(data, priv)
	if err != nil {
		t.Fatalf("SignCatalog: %v", err)
	}
	got, err := VerifyCatalog(data, sig, pub)
	if err != nil {
		t.Fatalf("VerifyCatalog: %v", err)
	}
	if len(got.Entries) != 1 || got.Entries[0].Tag != "v1.4.10" {
		t.Fatalf("verified catalog = %+v", got)
	}

	tampered := []byte(strings.Replace(string(data), "v1.4.10", "v1.4.11", 1))
	if _, err := VerifyCatalog(tampered, sig, pub); err == nil {
		t.Fatal("VerifyCatalog accepted modified catalog bytes")
	}
	otherPub, _, _ := ed25519.GenerateKey(rand.Reader)
	if _, err := VerifyCatalog(data, sig, otherPub); err == nil {
		t.Fatal("VerifyCatalog accepted signature from another key")
	}
	if _, err := VerifyCatalog(data, []byte("not base64"), pub); err == nil {
		t.Fatal("VerifyCatalog accepted invalid signature encoding")
	}
}

func TestTrustedCatalogSourceVerifiesSignedBytes(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	data, err := MarshalCatalog(testCatalog())
	if err != nil {
		t.Fatal(err)
	}
	sig, err := SignCatalog(data, priv)
	if err != nil {
		t.Fatal(err)
	}
	body := data
	sigBody := sig
	status := http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/verified.json":
			w.WriteHeader(status)
			_, _ = w.Write(body)
		case "/verified.json.sig":
			w.WriteHeader(status)
			_, _ = w.Write(sigBody)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	src := TrustedCatalogSource{
		catalogURL:   srv.URL + "/verified.json",
		signatureURL: srv.URL + "/verified.json.sig",
		publicKey:    pub,
		seed:         testCatalog(),
	}
	ctx := context.Background()
	got, result := src.Load(ctx)
	if result.Err != nil || result.Kind != CatalogFromRemote {
		t.Fatalf("Load: %+v", result)
	}
	if len(got.Entries) != 1 || got.Entries[0].Tag != "v1.4.10" {
		t.Fatalf("loaded catalog = %+v", got)
	}
	assertSeed := func(t *testing.T, name string, ctx context.Context) {
		t.Helper()
		got, result := src.Load(ctx)
		if result.Kind != CatalogFromSeed || result.Err == nil {
			t.Fatalf("%s accepted: %+v", name, result)
		}
		if len(got.Entries) != 1 || got.Entries[0].Tag != "v1.4.10" {
			t.Fatalf("%s did not fall back to seed: %+v", name, got)
		}
	}

	body = []byte(strings.Replace(string(data), "v1.4.10", "v1.4.11", 1))
	assertSeed(t, "modified catalog body", ctx)
	body = data
	sigBody = []byte("bad signature\n")
	assertSeed(t, "invalid signature", ctx)
	sigBody = sig
	body = []byte("{not json")
	sigBody, _ = SignCatalog(body, priv)
	assertSeed(t, "signed invalid catalog JSON", ctx)
	invalid, err := json.Marshal(Catalog{Version: CatalogVersion})
	if err != nil {
		t.Fatal(err)
	}
	body = invalid
	sigBody, _ = SignCatalog(body, priv)
	assertSeed(t, "signed invalid catalog", ctx)
	body = data
	sigBody = sig
	status = http.StatusNotFound
	assertSeed(t, "HTTP 404", ctx)
	status = http.StatusOK
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	assertSeed(t, "canceled context", canceled)
}

func TestTrustedCatalogSourceRejectsOversizedResponses(t *testing.T) {
	pub, _, _ := ed25519.GenerateKey(rand.Reader)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(w, io.LimitReader(strings.NewReader(strings.Repeat("x", (4<<20)+100)), int64((4<<20)+100)))
	}))
	defer srv.Close()
	src := TrustedCatalogSource{
		catalogURL:   srv.URL + "/verified.json",
		signatureURL: srv.URL + "/verified.json.sig",
		publicKey:    pub,
		seed:         testCatalog(),
	}
	got, result := src.Load(context.Background())
	if result.Kind != CatalogFromSeed || result.Err == nil {
		t.Fatal("accepted oversized catalog")
	}
	if len(got.Entries) != 1 || got.Entries[0].Tag != "v1.4.10" {
		t.Fatalf("oversized catalog did not fall back to seed: %+v", got)
	}
}

func TestCatalogPublicKeyIsUsable(t *testing.T) {
	pub, err := CatalogPublicKey()
	if err != nil {
		t.Fatalf("CatalogPublicKey: %v", err)
	}
	if len(pub) != ed25519.PublicKeySize {
		t.Fatalf("public key len = %d", len(pub))
	}
}

func TestCatalogJSONRoundTrip(t *testing.T) {
	data, err := MarshalCatalog(testCatalog())
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	if raw["version"].(float64) != CatalogVersion {
		t.Fatalf("version = %v", raw["version"])
	}
	parsed, err := ParseCatalog(data)
	if err != nil {
		t.Fatalf("ParseCatalog: %v", err)
	}
	if len(parsed.Entries) != 1 || parsed.Entries[0].Tag != "v1.4.10" {
		t.Fatalf("parsed = %+v", parsed)
	}
}

func TestCatalogValidationRejectsMarkerMismatch(t *testing.T) {
	entry := testCatalogEntry("v1.4.10")
	entry.Markers[0].SHA256 = testSHA("ef")
	err := ValidateCatalog(Catalog{Version: CatalogVersion, Entries: []CatalogEntry{entry}})
	if err == nil || !strings.Contains(err.Error(), "marker") {
		t.Fatalf("ValidateCatalog error = %v, want marker mismatch", err)
	}
}

func TestCatalogValidationAllowsTrailingSlashArchiveRoot(t *testing.T) {
	c := testCatalog()
	c.Entries[0].ArchiveRoot = "payload/"
	if err := ValidateCatalog(c); err != nil {
		t.Fatalf("ValidateCatalog: %v", err)
	}
}
