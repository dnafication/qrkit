// qrkit scans QR codes on the macOS screen and encodes text into QR codes.
package main

import (
	"fmt"
	"os"
	"runtime/debug"
)

// version is set at build time with -ldflags "-X main.version=v1.2.3".
var version = ""

const usage = `qrkit: scan and create QR codes from the macOS terminal.

Usage:
  qrkit [scan] [-r] [-c] [-o] [-f image]   scan the screen (default) or an image
  qrkit encode [flags] [text...]           encode text (or stdin) as a QR code
  qrkit version

Run "qrkit scan -h" or "qrkit encode -h" for flags.
`

func main() {
	args := os.Args[1:]
	cmd := "scan"
	if len(args) > 0 && len(args[0]) > 0 && args[0][0] != '-' {
		cmd, args = args[0], args[1:]
	}

	var err error
	switch cmd {
	case "scan":
		err = runScan(args)
	case "encode", "enc":
		err = runEncode(args)
	case "version":
		fmt.Println(buildVersion())
	case "help":
		fmt.Print(usage)
	default:
		fmt.Fprintf(os.Stderr, "qrkit: unknown command %q\n\n%s", cmd, usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "qrkit:", err)
		os.Exit(1)
	}
}

func buildVersion() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}
