package mid_test

import (
	"testing"

	"example.com/chafter/internal/mid"
)

// TestWindowCopyIndependence is a regression test ensuring the window returned
// by Window is a real copy: writes to it must never propagate back to the
// source slice, and writes to the source must never propagate to an existing
// window (i.e. the two have disjoint backing arrays).
func TestWindowCopyIndependence(t *testing.T) {
	src := []byte("abcdef")
	w := mid.Window(src, 1, 4)

	if got, want := string(w), "bcd"; got != want {
		t.Fatalf("window content: got %q, want %q", got, want)
	}

	// Mutating the window must not touch the source.
	w[1] = 'Z'
	if src[2] == 'Z' {
		t.Fatalf("window write leaked into source: src=%q", src)
	}

	// Mutating the source must not touch a window already taken.
	src[1] = 'Y'
	if w[0] == 'Y' {
		t.Fatalf("source write leaked into window: w=%q", w)
	}

	// The window must not share capacity with the source either: growing it
	// via append must never overwrite source elements.
	srcBefore := append([]byte(nil), src...)
	w2 := mid.Window(src, 0, 3)
	_ = append(w2, 'X', 'X', 'X', 'X')
	if string(src) != string(srcBefore) {
		t.Fatalf("append on window overwrote source: got %q, want %q", src, srcBefore)
	}
}
