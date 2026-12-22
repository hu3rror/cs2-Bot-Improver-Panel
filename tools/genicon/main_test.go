package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestRenderPNGDimensions(t *testing.T) {
	for _, size := range []int{32, 1024} {
		data, err := renderPNG(size)
		if err != nil {
			t.Fatalf("render %d: %v", size, err)
		}
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatalf("decode %d: %v", size, err)
		}
		if b := img.Bounds(); b.Dx() != size || b.Dy() != size {
			t.Fatalf("render %d = %dx%d, want %dx%d", size, b.Dx(), b.Dy(), size, size)
		}
	}
}

func TestRenderedAssetsMatchRepository(t *testing.T) {
	cases := []struct {
		size int
		path string
	}{
		{32, filepath.Join("..", "..", "data", "tray.png")},
		{1024, filepath.Join("..", "..", "resources", "icon.png")},
	}
	for _, tc := range cases {
		want, err := os.ReadFile(tc.path)
		if err != nil {
			t.Fatalf("read %s: %v", tc.path, err)
		}
		got, err := renderPNG(tc.size)
		if err != nil {
			t.Fatalf("render %d: %v", tc.size, err)
		}
		if !samePixels(t, got, want) {
			t.Fatalf("render %d does not match %s", tc.size, tc.path)
		}
	}
}

func samePixels(t *testing.T, a, b []byte) bool {
	t.Helper()
	ia, err := png.Decode(bytes.NewReader(a))
	if err != nil {
		t.Fatalf("decode rendered PNG: %v", err)
	}
	ib, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatalf("decode committed PNG: %v", err)
	}
	if ia.Bounds() != ib.Bounds() {
		return false
	}
	return bytes.Equal(nrgba(ia), nrgba(ib))
}

func nrgba(img image.Image) []byte {
	b := img.Bounds()
	out := make([]byte, 0, b.Dx()*b.Dy()*4)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			out = append(out, c.R, c.G, c.B, c.A)
		}
	}
	return out
}
