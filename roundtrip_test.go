package versification_test

import (
	"fmt"
	"strings"
	"testing"

	v "github.com/coreyhaines31/go-versification"
)

// roundTripProblems maps every verse of a to b and back. It returns the first
// few problems: a target verse that b does not have, or a verse that does not
// come back to itself.
func roundTripProblems(a, b v.System) []string {
	t := v.NewTable()
	var problems []string
	for _, book := range v.Books() {
		if !a.Covers(book) || !b.Covers(book) {
			continue
		}
		for c := 1; c <= t.ChapterCount(a, book); c++ {
			for vs := 1; vs <= t.VerseCount(a, book, c); vs++ {
				at := v.Loc{Chapter: c, Verse: vs}
				for _, h := range t.MapVerse(book, at, a, b) {
					if h.At == nil {
						continue
					}
					d := *h.At
					if !t.Exists(b, book, d) {
						problems = append(problems, fmt.Sprintf("%s %s %d:%d -> %s %d:%d, which %s lacks", a, book, c, vs, b, d.Chapter, d.Verse, b))
					}
					back := false
					for _, g := range t.MapVerse(book, d, b, a) {
						if g.At != nil && *g.At == at {
							back = true
						}
					}
					if !back {
						problems = append(problems, fmt.Sprintf("%s %s %d:%d -> %s %d:%d does not map back", a, book, c, vs, b, d.Chapter, d.Verse))
					}
				}
				if len(problems) >= 5 {
					return problems
				}
			}
		}
	}
	return problems
}

func TestRoundTrips(t *testing.T) {
	pairs := [][2]v.System{
		{v.Eng, v.Hebrew}, {v.Hebrew, v.Eng},
		{v.Lxx, v.Eng}, {v.Eng, v.Lxx}, {v.Lxx, v.Hebrew},
		{v.Vulgate, v.Eng}, {v.Eng, v.Vulgate}, {v.Vulgate, v.Lxx}, {v.Hebrew, v.Vulgate},
		{v.Byz, v.Eng}, {v.Eng, v.Byz},
	}
	for _, p := range pairs {
		t.Run(p[0].ID()+"-"+p[1].ID(), func(t *testing.T) {
			t.Parallel()
			if problems := roundTripProblems(p[0], p[1]); len(problems) > 0 {
				t.Error(strings.Join(problems, "\n"))
			}
		})
	}
}

func TestEnglishTotalsMatchKJV(t *testing.T) {
	tab := v.NewTable()
	chapters, verses := 0, 0
	for _, b := range v.Books() {
		n := tab.ChapterCount(v.Eng, b)
		chapters += n
		for c := 1; c <= n; c++ {
			verses += tab.VerseCount(v.Eng, b, c)
		}
	}
	if chapters != 1189 || verses != 31102 {
		t.Errorf("English has %d chapters and %d verses, want 1189 and 31102", chapters, verses)
	}
}
