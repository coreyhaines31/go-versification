package versification

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"strings"
	"testing"
)

// bloodEngCountsSHA256 is the SHA-256 of src/data/eng_counts.blood in
// blood-versification at commit 6c2cf94be326977e6b47c49191aa49dfe67d147b.
const bloodEngCountsSHA256 = "edad2214d1b7ffdf72f51aeee0047fec6eec758f26fff67c6559fc6ae3937b62"

func TestEmbeddedCountsMatchDataFile(t *testing.T) {
	file, err := os.ReadFile("data/eng_counts.blood")
	if err != nil {
		t.Fatal(err)
	}
	if string(file) != engCountsSource {
		t.Error("the embedded counts differ from data/eng_counts.blood")
	}
	sum := sha256.Sum256(file)
	if got := hex.EncodeToString(sum[:]); got != bloodEngCountsSHA256 {
		t.Errorf("data/eng_counts.blood has SHA-256 %s, want the Blood file's %s", got, bloodEngCountsSHA256)
	}
}

func TestParseEngCounts(t *testing.T) {
	c, err := parseEngCounts(engCountsSource)
	if err != nil {
		t.Fatal(err)
	}
	total := 0
	for i, n := range c.chapters {
		if c.first[i] != total {
			t.Errorf("book %d starts at %d, want %d", i+1, c.first[i], total)
		}
		total += n
	}
	if total != len(c.verses) {
		t.Errorf("chapters add up to %d, want %d", total, len(c.verses))
	}
	// Spot checks against the KJV: Genesis 1 has 31 verses, Psalm 119 has 176,
	// Revelation 22 has 21.
	for _, s := range []struct{ book, chapter, want int }{{1, 1, 31}, {19, 119, 176}, {66, 22, 21}} {
		if got := c.verses[c.first[s.book-1]+s.chapter-1]; got != s.want {
			t.Errorf("book %d chapter %d has %d verses, want %d", s.book, s.chapter, got, s.want)
		}
	}
	// A truncated file is refused.
	if _, err := parseEngCounts(strings.Replace(engCountsSource, " 21,\n]", "\n]", 1)); err == nil {
		t.Error("a file missing a verse count was accepted")
	}
}
