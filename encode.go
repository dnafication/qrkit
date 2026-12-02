package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"
)

func runEncode(args []string) error {
	fs := flag.NewFlagSet("encode", flag.ExitOnError)
	out := fs.String("o", "", "write a PNG to this file (\"-\" for stdout) instead of drawing in the terminal")
	size := fs.Int("s", 512, "PNG width and height in pixels")
	level := fs.String("l", "M", "error correction level: L, M, Q or H")
	copyImg := fs.Bool("c", false, "copy the QR code image to the clipboard")
	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: qrkit encode [-o file.png] [-s size] [-l L|M|Q|H] [-c] [text...]\n\nWith no text arguments, the text is read from stdin.\n\n")
		fs.PrintDefaults()
	}
	fs.Parse(args)

	text := strings.Join(fs.Args(), " ")
	if fs.NArg() == 0 {
		b, err := io.ReadAll(bufio.NewReader(os.Stdin))
		if err != nil {
			return err
		}
		text = strings.TrimSuffix(strings.TrimSuffix(string(b), "\n"), "\r")
	}
	if text == "" {
		return errors.New("nothing to encode")
	}
	if *size <= 0 {
		return errors.New("-s must be positive")
	}

	if *out == "" {
		m, err := encodeMatrix(text, *level, 0, 2)
		if err != nil {
			return err
		}
		fmt.Print(renderTerminal(m))
	}

	if *out != "" || *copyImg {
		m, err := encodeMatrix(text, *level, *size, 4)
		if err != nil {
			return err
		}
		img := toImage(m)
		if *out == "-" {
			if err := png.Encode(os.Stdout, img); err != nil {
				return err
			}
		} else if *out != "" {
			if err := writePNG(*out, img); err != nil {
				return err
			}
		}
		if *copyImg {
			if err := copyImageToClipboard(img); err != nil {
				return fmt.Errorf("copy to clipboard: %w", err)
			}
		}
	}
	return nil
}

// encodeMatrix builds a QR code for text. size 0 gives one pixel per module;
// margin is the quiet zone in modules.
func encodeMatrix(text, level string, size, margin int) (*gozxing.BitMatrix, error) {
	level = strings.ToUpper(level)
	switch level {
	case "L", "M", "Q", "H":
	default:
		return nil, fmt.Errorf("invalid error correction level %q (want L, M, Q or H)", level)
	}
	hints := map[gozxing.EncodeHintType]interface{}{
		gozxing.EncodeHintType_ERROR_CORRECTION: level,
		gozxing.EncodeHintType_MARGIN:           margin,
	}
	if !isLatin1(text) {
		hints[gozxing.EncodeHintType_CHARACTER_SET] = "UTF-8"
	}
	m, err := qrcode.NewQRCodeWriter().Encode(text, gozxing.BarcodeFormat_QR_CODE, size, size, hints)
	if err != nil {
		return nil, fmt.Errorf("encode: %w", err)
	}
	return m, nil
}

// isLatin1 reports whether every rune fits ISO-8859-1, the QR default charset.
func isLatin1(s string) bool {
	for _, r := range s {
		if r > 0xff || r == utf8.RuneError {
			return false
		}
	}
	return true
}

// renderTerminal draws the matrix with Unicode half blocks, two rows per line.
// Colours are forced to black on white so it scans in dark terminals too.
func renderTerminal(m *gozxing.BitMatrix) string {
	var b strings.Builder
	w, h := m.GetWidth(), m.GetHeight()
	for y := 0; y < h; y += 2 {
		b.WriteString("\x1b[30;107m")
		for x := 0; x < w; x++ {
			top := m.Get(x, y)
			bottom := y+1 < h && m.Get(x, y+1)
			switch {
			case top && bottom:
				b.WriteString("█")
			case top:
				b.WriteString("▀")
			case bottom:
				b.WriteString("▄")
			default:
				b.WriteString(" ")
			}
		}
		b.WriteString("\x1b[0m\n")
	}
	return b.String()
}

func toImage(m *gozxing.BitMatrix) image.Image {
	img := image.NewPaletted(image.Rect(0, 0, m.GetWidth(), m.GetHeight()),
		color.Palette{color.White, color.Black})
	for y := 0; y < m.GetHeight(); y++ {
		for x := 0; x < m.GetWidth(); x++ {
			if m.Get(x, y) {
				img.SetColorIndex(x, y, 1)
			}
		}
	}
	return img
}

func writePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func copyImageToClipboard(img image.Image) error {
	dir, err := os.MkdirTemp("", "qrkit-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "qr.png")
	if err := writePNG(path, img); err != nil {
		return err
	}
	script := `on run argv
set the clipboard to (read (POSIX file (item 1 of argv)) as «class PNGf»)
end run`
	if out, err := exec.Command("osascript", "-e", script, path).CombinedOutput(); err != nil {
		return fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}
