package main

import (
	"image/png"
	"os"
	"testing"
)

func TestAppIconPNG(t *testing.T) {
	f, err := os.Open("resources/icon.png")
	if err != nil {
		t.Fatalf("open app icon: %v", err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatalf("decode app icon: %v", err)
	}
	if b := img.Bounds(); b.Dx() != 1024 || b.Dy() != 1024 {
		t.Fatalf("app icon = %dx%d, want 1024x1024", b.Dx(), b.Dy())
	}
}
