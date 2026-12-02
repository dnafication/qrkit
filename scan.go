package main

import (
	"errors"
	"flag"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/multi/qrcode"
)

// maxDisplays caps how many per-display files screencapture is asked to write;
// it only writes as many as there are displays.
const maxDisplays = 16

func runScan(args []string) error {
	fs := flag.NewFlagSet("scan", flag.ExitOnError)
	region := fs.Bool("r", false, "select a region (or window, press space) interactively instead of capturing all displays")
	copyOut := fs.Bool("c", false, "copy decoded text to the clipboard")
	openURL := fs.Bool("o", false, "open decoded URLs in the default browser")
	file := fs.String("f", "", "decode an existing image file instead of capturing the screen")
	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: qrkit [scan] [-r] [-c] [-o] [-f image]\n\n")
		fs.PrintDefaults()
	}
	fs.Parse(args)
	if fs.NArg() > 0 {
		return fmt.Errorf("unexpected argument %q (use -f to scan a file)", fs.Arg(0))
	}
	if *region && *file != "" {
		return errors.New("-r and -f cannot be used together")
	}

	var paths []string
	if *file != "" {
		paths = []string{*file}
	} else {
		tmp, err := os.MkdirTemp("", "qrkit-")
		if err != nil {
			return err
		}
		defer os.RemoveAll(tmp)
		if paths, err = capture(tmp, *region); err != nil {
			return err
		}
	}

	var results []string
	var decodeErrs []error
	seen := map[string]bool{}
	for _, p := range paths {
		texts, err := decodeFile(p)
		if err != nil {
			// Keep going: codes on other displays are still worth reporting.
			decodeErrs = append(decodeErrs, err)
			continue
		}
		for _, t := range texts {
			if !seen[t] {
				seen[t] = true
				results = append(results, t)
			}
		}
	}

	if len(results) == 0 {
		if len(decodeErrs) > 0 {
			return errors.Join(decodeErrs...)
		}
		return errors.New("no QR code found")
	}
	for _, err := range decodeErrs {
		fmt.Fprintln(os.Stderr, "qrkit: warning:", err)
	}

	for _, r := range results {
		fmt.Println(r)
	}
	if *copyOut {
		cmd := exec.Command("pbcopy")
		cmd.Stdin = strings.NewReader(strings.Join(results, "\n"))
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("copy to clipboard: %w", err)
		}
	}
	if *openURL {
		for _, r := range results {
			if isWebURL(r) {
				if out, err := exec.Command("open", r).CombinedOutput(); err != nil {
					fmt.Fprintf(os.Stderr, "qrkit: open %s: %v: %s\n", r, err, strings.TrimSpace(string(out)))
				}
			}
		}
	}
	return nil
}

// isWebURL reports whether s is an http(s) URL. The scheme is matched
// case-insensitively because QR alphanumeric mode encodes URLs in upper case.
func isWebURL(s string) bool {
	u, err := url.Parse(s)
	if err != nil || u.Host == "" {
		return false
	}
	scheme := strings.ToLower(u.Scheme)
	return scheme == "http" || scheme == "https"
}

// capture runs macOS screencapture and returns the image files it wrote.
// Full-screen mode writes one file per display; region mode writes one.
func capture(dir string, region bool) ([]string, error) {
	args := []string{"-x"} // no shutter sound
	var names []string
	if region {
		args = append(args, "-i")
		names = []string{filepath.Join(dir, "region.png")}
	} else {
		for i := 0; i < maxDisplays; i++ {
			names = append(names, filepath.Join(dir, fmt.Sprintf("display%d.png", i)))
		}
	}
	out, err := exec.Command("screencapture", append(args, names...)...).CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("screencapture failed: %v: %s\nhint: grant Screen Recording permission to your terminal in System Settings > Privacy & Security, then restart it",
			err, strings.TrimSpace(string(out)))
	}

	var written []string
	for _, n := range names {
		if _, err := os.Stat(n); err == nil {
			written = append(written, n)
		}
	}
	if len(written) == 0 {
		if region {
			return nil, errors.New("capture cancelled")
		}
		return nil, errors.New("no screenshot captured; grant Screen Recording permission to your terminal in System Settings > Privacy & Security")
	}
	return written, nil
}

func decodeFile(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("decode %s: %w", path, err)
	}
	return decodeImage(img)
}

func decodeImage(img image.Image) ([]string, error) {
	// Decode the image as-is and inverted: gozxing ignores the ALSO_INVERTED
	// hint, so light-on-dark codes (common in dark mode) need a second pass.
	src := gozxing.NewLuminanceSourceFromImage(img)
	var texts []string
	for _, s := range []gozxing.LuminanceSource{src, gozxing.NewInvertedLuminanceSource(src)} {
		bmp, err := gozxing.NewBinaryBitmap(gozxing.NewHybridBinarizer(s))
		if err != nil {
			return nil, err
		}
		hints := map[gozxing.DecodeHintType]interface{}{gozxing.DecodeHintType_TRY_HARDER: true}
		res, err := qrcode.NewQRCodeMultiReader().DecodeMultiple(bmp, hints)
		if err != nil {
			// Not-found, checksum and format errors all mean "nothing readable here".
			continue
		}
		for _, r := range res {
			texts = append(texts, r.GetText())
		}
	}
	return texts, nil
}
