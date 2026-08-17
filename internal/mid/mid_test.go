package mid_test

import (
	"testing"
	"example.com/chafter/internal/mid"
)

func TestWindowIndependent(t *testing.T) {
	src := []byte("abcdef")
	w := mid.Window(src, 1, 4)
	w[0] = 'Z'
	if src[1] == 'Z' {
		t.Fatal("window aliased source")
	}
	if string(w) != "Zbc" && string(w) != "Zcd" {
		// w was "bcd", first byte flipped -> "Zcd"
		if string(w) != "Zcd" {
			t.Fatalf("got %q", w)
		}
	}
}
