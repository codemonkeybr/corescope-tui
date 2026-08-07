package ui

import "testing"

// TestSafeNameStripsWidthAmbiguousRunes guards against a real rendering bug:
// mesh node/observer names are arbitrary UTF-8 chosen by anyone on the
// network, and terminals disagree on the display width of many emoji and
// symbols. A name containing one can throw off fixed-width column alignment
// for every row rendered after it, causing garbled/concatenated output that
// only appeared on some terminals — reported after sorting brought an
// emoji-named node into view. safeName should keep plain single-width text
// untouched and drop anything whose width isn't unambiguously 1.
func TestSafeNameStripsWidthAmbiguousRunes(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"Alpha Repeater", "Alpha Repeater"},
		{"Tom 🐈", "Tom "},
		{"📡GTN Observer", "GTN Observer"},
		{"Via⏿", "Via⏿"}, // narrow per go-runewidth; not everything non-ASCII gets stripped
		{"🛩️Q400 T-Deck", "Q400 T-Deck"},           // VS16-modified emoji go-runewidth reports as width 1
		{"Bickford Bot 🅱️", "Bickford Bot "},        // emoji outside go-runewidth's wide ranges
		{"👁️ VA7WT - Observer", " VA7WT - Observer"}, // emoji + VS16 at the start
		{"", ""},
	}
	for _, c := range cases {
		if got := safeName(c.in); got != c.want {
			t.Errorf("safeName(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
