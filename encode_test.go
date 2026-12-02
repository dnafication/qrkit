package main

import (
	"strings"
	"testing"
)

func TestEncodeRoundTrip(t *testing.T) {
	for _, text := range []string{
		"https://github.com/dnafication/qrkit",
		"plain text with spaces",
		"unicode: café, 日本語, emoji 🎉",
	} {
		for _, level := range []string{"L", "m", "Q", "H"} {
			m, err := encodeMatrix(text, level, 400, 4)
			if err != nil {
				t.Fatalf("encode %q/%s: %v", text, level, err)
			}
			got, err := decodeImage(toImage(m))
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != 1 || got[0] != text {
				t.Errorf("level %s: got %q, want %q", level, got, text)
			}
		}
	}
}

func TestEncodeRejectsBadLevel(t *testing.T) {
	if _, err := encodeMatrix("x", "Z", 0, 2); err == nil {
		t.Error("expected error for level Z")
	}
}

func TestRenderTerminalShape(t *testing.T) {
	m, err := encodeMatrix("hi", "L", 0, 2)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSuffix(renderTerminal(m), "\n"), "\n")
	if want := (m.GetHeight() + 1) / 2; len(lines) != want {
		t.Errorf("got %d lines, want %d", len(lines), want)
	}
}
