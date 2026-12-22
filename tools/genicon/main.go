package main

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"log"
	"math"
	"os"
	"path/filepath"
)

const supersample = 4

type rgb struct {
	r, g, b float64
}

var (
	blue  = rgb{37.0 / 255.0, 99.0 / 255.0, 235.0 / 255.0}
	white = rgb{1, 1, 1}
	dark  = rgb{30.0 / 255.0, 58.0 / 255.0, 138.0 / 255.0}
)

func renderPNG(size int) ([]byte, error) {
	if size <= 0 {
		return nil, fmt.Errorf("invalid icon size %d", size)
	}
	scale := 32.0 / float64(size)
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	total := float64(supersample * supersample)
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			var sumR, sumG, sumB, sumA float64
			for sy := 0; sy < supersample; sy++ {
				dy := (float64(y*supersample+sy) + 0.5) / supersample * scale
				for sx := 0; sx < supersample; sx++ {
					dx := (float64(x*supersample+sx) + 0.5) / supersample * scale
					c, a := colorAt(dx, dy)
					sumR += c.r * a
					sumG += c.g * a
					sumB += c.b * a
					sumA += a
				}
			}
			a := sumA / total
			offset := img.PixOffset(x, y)
			if a == 0 {
				continue
			}
			img.Pix[offset] = toByte(sumR / total / a)
			img.Pix[offset+1] = toByte(sumG / total / a)
			img.Pix[offset+2] = toByte(sumB / total / a)
			img.Pix[offset+3] = toByte(a)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, fmt.Errorf("encode %dx%d icon: %w", size, size, err)
	}
	return buf.Bytes(), nil
}

func toByte(v float64) uint8 {
	return uint8(math.RoundToEven(v * 255))
}

func colorAt(x, y float64) (rgb, float64) {
	var c rgb
	a := 0.0
	if insideRoundRect(x, y, 1, 1, 31, 31, 7) {
		c, a = blue, 1
	}
	if x >= 15.2 && x <= 16.8 && y >= 4.5 && y <= 10 {
		c, a = white, 1
	}
	if (x-16)*(x-16)+(y-4.5)*(y-4.5) <= 2.3*2.3 {
		c, a = white, 1
	}
	if insideRoundRect(x, y, 7, 10, 25, 25, 5) {
		c, a = white, 1
	}
	if insideRoundRect(x, y, 9.5, 14, 22.5, 21, 2.5) {
		c, a = dark, 1
	}
	for _, ex := range []float64{13, 19} {
		if (x-ex)*(x-ex)+(y-17.5)*(y-17.5) <= 1.9*1.9 {
			c, a = white, 1
		}
	}
	return c, a
}

func insideRoundRect(x, y, x0, y0, x1, y1, r float64) bool {
	if x < x0 || x > x1 || y < y0 || y > y1 {
		return false
	}
	cx := math.Min(math.Max(x, x0+r), x1-r)
	cy := math.Min(math.Max(y, y0+r), y1-r)
	dx, dy := x-cx, y-cy
	return dx*dx+dy*dy <= r*r
}

func writeIcon(path string, size int) error {
	data, err := renderPNG(size)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create %s: %w", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

func main() {
	if err := writeIcon(filepath.Join("resources", "icon.png"), 1024); err != nil {
		log.Fatal(err)
	}
	if err := writeIcon(filepath.Join("data", "tray.png"), 32); err != nil {
		log.Fatal(err)
	}
}
