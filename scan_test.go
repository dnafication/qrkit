package main

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/makiuchi-d/gozxing"
	qrenc "github.com/makiuchi-d/gozxing/qrcode"
)

func TestDecodeFileFindsMultipleCodes(t *testing.T) {
	canvas := image.NewGray(image.Rect(0, 0, 900, 400))
	draw.Draw(canvas, canvas.Bounds(), &image.Uniform{color.White}, image.Point{}, draw.Src)

	want := []string{"https://example.com/one", "hello qrkit"}
	for i, text := range want {
		bm, err := qrenc.NewQRCodeWriter().Encode(text, gozxing.BarcodeFormat_QR_CODE, 300, 300, nil)
		if err != nil {
			t.Fatal(err)
		}
		off := image.Pt(50+i*450, 50)
		draw.Draw(canvas, bm.Bounds().Add(off), bm, image.Point{}, draw.Src)
	}

	path := filepath.Join(t.TempDir(), "codes.png")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, canvas); err != nil {
		t.Fatal(err)
	}
	f.Close()

	got, err := decodeFile(path)
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]bool{}
	for _, g := range got {
		found[g] = true
	}
	for _, w := range want {
		if !found[w] {
			t.Errorf("missing %q, got %v", w, got)
		}
	}
}

func TestDecodeFileFindsInvertedCode(t *testing.T) {
	const text = "https://example.com/dark-mode"
	bm, err := qrenc.NewQRCodeWriter().Encode(text, gozxing.BarcodeFormat_QR_CODE, 300, 300, nil)
	if err != nil {
		t.Fatal(err)
	}
	// Light modules on a dark background, as dark-mode pages often render them.
	canvas := image.NewGray(bm.Bounds())
	for y := 0; y < canvas.Bounds().Dy(); y++ {
		for x := 0; x < canvas.Bounds().Dx(); x++ {
			if bm.Get(x, y) {
				canvas.SetGray(x, y, color.Gray{Y: 0xff})
			}
		}
	}

	path := filepath.Join(t.TempDir(), "inverted.png")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, canvas); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	got, err := decodeFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != text {
		t.Errorf("got %v, want [%q]", got, text)
	}
}

func TestIsWebURL(t *testing.T) {
	for in, want := range map[string]bool{
		"https://example.com":  true,
		"http://example.com":   true,
		"HTTPS://EXAMPLE.COM":  true,
		"Http://example.com":   true,
		"ftp://example.com":    false,
		"hello https://x.test": false,
		"https:/broken":        false,
	} {
		if got := isWebURL(in); got != want {
			t.Errorf("isWebURL(%q) = %v, want %v", in, got, want)
		}
	}
}
