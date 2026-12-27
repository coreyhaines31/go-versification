package versification

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"
	"sync"
)

// engCountsSource is data/eng_counts.blood, the English chapter and verse
// counts derived from the public-domain KJV. It is the Blood repository's
// data file, byte for byte; see data/NOTICE.md.
//
//go:embed data/eng_counts.blood
var engCountsSource string

// engCounts holds the parsed English counts.
type engCounts struct {
	chapters []int // chapters in each book, Genesis first
	first    []int // index in verses of each book's first chapter
	verses   []int // verses in each of the 1,189 chapters, in order
}

var (
	engOnce sync.Once
	engData engCounts
)

// eng returns the English counts, reading the embedded file the first time.
func eng() *engCounts {
	engOnce.Do(func() {
		var err error
		engData, err = parseEngCounts(engCountsSource)
		if err != nil {
			panic("versification: embedded data/eng_counts.blood: " + err.Error())
		}
	})
	return &engData
}

// parseEngCounts reads the three constant arrays of eng_counts.blood.
func parseEngCounts(src string) (engCounts, error) {
	var c engCounts
	var err error
	if c.chapters, err = constArray(src, "ENG_CHAPTERS", 66); err != nil {
		return c, err
	}
	if c.first, err = constArray(src, "ENG_FIRST", 66); err != nil {
		return c, err
	}
	if c.verses, err = constArray(src, "ENG_VERSES", 1189); err != nil {
		return c, err
	}
	return c, nil
}

// constArray reads `pub const NAME: [T; n] = [ a, b, ... ]` from src.
func constArray(src, name string, n int) ([]int, error) {
	head := "pub const " + name + ":"
	at := strings.Index(src, head)
	if at < 0 {
		return nil, fmt.Errorf("%s not found", name)
	}
	rest := src[at+len(head):]
	open := strings.Index(rest, "= [")
	if open < 0 {
		return nil, fmt.Errorf("%s has no values", name)
	}
	rest = rest[open+len("= ["):]
	end := strings.IndexByte(rest, ']')
	if end < 0 {
		return nil, fmt.Errorf("%s is not closed", name)
	}
	var out []int
	for _, field := range strings.Split(rest[:end], ",") {
		field = strings.TrimSpace(field)
		if field == "" {
			continue
		}
		v, err := strconv.Atoi(field)
		if err != nil {
			return nil, fmt.Errorf("%s: %v", name, err)
		}
		out = append(out, v)
	}
	if len(out) != n {
		return nil, fmt.Errorf("%s has %d values, want %d", name, len(out), n)
	}
	return out, nil
}

func engChapters(b Book) int { return eng().chapters[b-1] }

func engVerses(b Book, chapter int) int {
	if chapter < 1 || chapter > engChapters(b) {
		return 0
	}
	e := eng()
	return e.verses[e.first[b-1]+chapter-1]
}
