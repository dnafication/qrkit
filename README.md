# qrkit

Scan and create QR codes from the macOS terminal.

- **Scan** any QR code visible on screen, across all displays, or in an image file.
- **Encode** text or URLs as a QR code, drawn in the terminal or saved as a PNG.

Pure Go, built on [gozxing](https://github.com/makiuchi-d/gozxing). Scanning
uses the built-in `screencapture`, so there's no cgo and nothing to install
from Homebrew.

## Install

```sh
go install github.com/dnafication/qrkit@latest
```

Or from a clone: `go build -o qrkit .`

Screen scanning needs **Screen Recording** permission for your terminal app
(System Settings > Privacy & Security > Screen Recording). Restart the
terminal after granting it.

## Scan

```sh
qrkit              # capture all displays, print every QR code found
qrkit -r           # drag to select a region (press space to pick a window)
qrkit -c           # also copy the result to the clipboard
qrkit -o           # also open any http(s) URLs
qrkit -f img.png   # decode an existing image (PNG, JPEG or GIF)
```

`scan` is the default command, so `qrkit -r` and `qrkit scan -r` are the same.
It exits with status 1 if no code is found. If a small code isn't found in
full-screen mode, use `-r` and select tightly around it. Light-on-dark codes
are supported.

## Encode

```sh
qrkit encode https://example.com          # draw in the terminal
echo "some text" | qrkit encode           # read from stdin
qrkit encode -o qr.png "hello"            # save a 512x512 PNG
qrkit encode -o qr.png -s 1024 -l H "hi"  # larger, highest error correction
qrkit encode -o - "hi" > qr.png           # PNG to stdout
qrkit encode -c "hello"                   # copy the image to the clipboard
```

Error correction levels are `L`, `M` (default), `Q` and `H`. Text outside
Latin-1 (emoji, CJK and so on) is encoded as UTF-8.

## Troubleshooting

**"Press ⌘ for Visual Intelligence" appears while selecting a region.** This
is the macOS screenshot UI, not qrkit, and there's no `screencapture` flag to
turn it off. macOS stores the setting under an undocumented key. You can turn
it off for all screenshots with:

```sh
defaults write com.apple.screencapture visual-intelligence-active -bool false
```

To turn it back on, run `defaults delete com.apple.screencapture visual-intelligence-active`.
This key isn't documented by Apple and may change between macOS releases.

**`screencapture failed` or "no screenshot captured".** Your terminal doesn't
have Screen Recording permission yet. See [Install](#install).

## Licence

[MIT](LICENSE)
