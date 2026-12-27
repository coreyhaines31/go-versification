package versification

import (
	"slices"
	"sync"
)

// Hit is where one verse lands in another system. At is nil when the verse
// has no equivalent there.
type Hit struct {
	At *Loc
	// Partial is true when the two verses overlap only in part (a verse was split or joined).
	Partial bool
	// Uncertain is true when editions disagree, or this book's numbering is not fully encoded.
	Uncertain bool
	Notes     []string
}

// Table holds the versification rules, ready to answer questions. Build one
// with NewTable and reuse it; a Table is safe for concurrent use.
type Table struct {
	rules [systemCount][67][]Rule // by system, then book id
}

// NewTable loads every built-in rule.
func NewTable() *Table {
	t := &Table{}
	for _, r := range AllRules() {
		t.rules[r.System][r.Book] = append(t.rules[r.System][r.Book], r)
	}
	return t
}

var (
	defaultOnce  sync.Once
	defaultTable *Table
)

// shared returns a Table built once for the package-level helpers.
func shared() *Table {
	defaultOnce.Do(func() { defaultTable = NewTable() })
	return defaultTable
}

// RulesFor returns the rules that define system against its parent for book.
func (t *Table) RulesFor(system System, book Book) []Rule {
	return slices.Clone(t.rules[system][book])
}

// inParentSpan reports whether parent verse c:v (known to exist in the parent) lies in s.
func inParentSpan(s Span, c, v int) bool {
	if c < s.Chapter || c > s.ChapterEnd {
		return false
	}
	if s.Chapter != s.ChapterEnd {
		return true
	}
	return v >= s.First && (s.Last == 0 || v <= s.Last)
}

// inClosedSpan reports whether c:v lies in an explicit span (one chapter, Last set).
func inClosedSpan(s Span, c, v int) bool {
	return c >= s.Chapter && c <= s.ChapterEnd && v >= s.First && v <= s.Last
}

// shiftDown returns the child verse a Shift rule gives parent verse c:v, if the rule covers it.
func shiftDown(r Rule, c, v int) (Loc, bool) {
	if !inParentSpan(r.Parent, c, v) {
		return Loc{}, false
	}
	if r.Parent.Chapter != r.Parent.ChapterEnd {
		return Loc{r.Child.Chapter + c - r.Parent.Chapter, v}, true
	}
	return Loc{r.Child.Chapter, r.Child.First + v - r.Parent.First}, true
}

// shiftUp returns the parent verse a Shift rule gives child verse c:v, if the rule covers it.
func (t *Table) shiftUp(r Rule, parent System, c, v int) (Loc, bool) {
	if c < r.Child.Chapter || c > r.Child.ChapterEnd || v == 0 {
		return Loc{}, false
	}
	var at Loc
	if r.Child.Chapter != r.Child.ChapterEnd {
		at = Loc{r.Parent.Chapter + c - r.Child.Chapter, v}
	} else {
		if v < r.Child.First || (r.Child.Last != 0 && v > r.Child.Last) {
			return Loc{}, false
		}
		at = Loc{r.Parent.Chapter, r.Parent.First + v - r.Child.First}
	}
	if r.Child.Last == 0 && !t.Exists(parent, r.Book, at) {
		return Loc{}, false
	}
	return at, true
}

// Exists reports whether system has verse at in book.
func (t *Table) Exists(system System, book Book, at Loc) bool {
	if at.Chapter < 1 || at.Verse < 1 || !system.Covers(book) {
		return false
	}
	parent, ok := system.Parent(book)
	if !ok {
		return at.Verse <= engVerses(book, at.Chapter)
	}
	movedAway := false
	for _, r := range t.rules[system][book] {
		switch r.Kind {
		case Shift:
			if _, ok := t.shiftUp(r, parent, at.Chapter, at.Verse); ok {
				return true
			}
		case Part, Extra:
			if inClosedSpan(r.Child, at.Chapter, at.Verse) {
				return true
			}
		}
		if r.Kind != Extra && inParentSpan(r.Parent, at.Chapter, at.Verse) {
			movedAway = true
		}
	}
	return !movedAway && t.Exists(parent, book, at)
}

// VerseCount returns how many verses chapter has in book in system (0 if it has no such chapter).
func (t *Table) VerseCount(system System, book Book, chapter int) int {
	if !system.Covers(book) {
		return 0
	}
	parent, ok := system.Parent(book)
	if !ok {
		return engVerses(book, chapter)
	}
	// The highest verse any rule or the parent could put in this chapter; then
	// step down to the last one that exists.
	bound := t.VerseCount(parent, book, chapter)
	for _, r := range t.rules[system][book] {
		if r.Kind == Absent || chapter < r.Child.Chapter || chapter > r.Child.ChapterEnd {
			continue
		}
		switch {
		case r.Child.Last != 0:
			bound = max(bound, r.Child.Last)
		case r.Child.Chapter != r.Child.ChapterEnd:
			bound = max(bound, t.VerseCount(parent, book, r.Parent.Chapter+chapter-r.Child.Chapter))
		default:
			if n := t.VerseCount(parent, book, r.Parent.Chapter); n >= r.Parent.First {
				bound = max(bound, r.Child.First+n-r.Parent.First)
			}
		}
	}
	v := bound
	for v > 0 && !t.Exists(system, book, Loc{chapter, v}) {
		v--
	}
	return v
}

// ChapterCount returns how many chapters book has in system (0 if the system does not number it).
func (t *Table) ChapterCount(system System, book Book) int {
	if !system.Covers(book) {
		return 0
	}
	parent, ok := system.Parent(book)
	if !ok {
		return engChapters(book)
	}
	bound := t.ChapterCount(parent, book)
	for _, r := range t.rules[system][book] {
		if r.Kind != Absent {
			bound = max(bound, r.Child.ChapterEnd)
		}
	}
	c := bound
	for c > 0 && t.VerseCount(system, book, c) == 0 {
		c--
	}
	return c
}

func newHit(at *Loc, partial, uncertain bool, note string) Hit {
	h := Hit{At: at, Partial: partial, Uncertain: uncertain}
	if note != "" {
		h.Notes = []string{note}
	}
	return h
}

func locPtr(l Loc) *Loc { return &l }

// up returns where system verse at lands in its parent system: one step up the lineage.
func (t *Table) up(system, parent System, book Book, at Loc) []Hit {
	var out []Hit
	for _, r := range t.rules[system][book] {
		switch r.Kind {
		case Shift:
			if p, ok := t.shiftUp(r, parent, at.Chapter, at.Verse); ok {
				out = append(out, newHit(locPtr(p), false, r.Uncertain, r.Note))
			}
		case Part:
			if inClosedSpan(r.Child, at.Chapter, at.Verse) {
				for v := r.Parent.First; v <= r.Parent.Last; v++ {
					out = append(out, newHit(&Loc{r.Parent.Chapter, v}, true, r.Uncertain, r.Note))
				}
			}
		case Extra:
			if inClosedSpan(r.Child, at.Chapter, at.Verse) {
				out = append(out, newHit(nil, false, r.Uncertain, r.Note))
			}
		}
	}
	if len(out) == 0 {
		out = append(out, same(system, book, at))
	}
	return out
}

// down returns where parent verse at lands in system: one step down the lineage.
func (t *Table) down(system System, book Book, at Loc) []Hit {
	var out []Hit
	for _, r := range t.rules[system][book] {
		switch r.Kind {
		case Shift:
			if c, ok := shiftDown(r, at.Chapter, at.Verse); ok {
				out = append(out, newHit(locPtr(c), false, r.Uncertain, r.Note))
			}
		case Part:
			if inClosedSpan(r.Parent, at.Chapter, at.Verse) {
				for v := r.Child.First; v <= r.Child.Last; v++ {
					out = append(out, newHit(&Loc{r.Child.Chapter, v}, true, r.Uncertain, r.Note))
				}
			}
		case Absent:
			if inClosedSpan(r.Parent, at.Chapter, at.Verse) {
				out = append(out, newHit(nil, false, r.Uncertain, r.Note))
			}
		}
	}
	if len(out) == 0 {
		out = append(out, same(system, book, at))
	}
	return out
}

// same is the hit for a verse no rule moves: it keeps its number, and is
// uncertain where the book is not fully encoded.
func same(system System, book Book, at Loc) Hit {
	if note, ok := system.Gap(book); ok {
		return newHit(locPtr(at), false, true, note)
	}
	return newHit(locPtr(at), false, false, "")
}

// step applies one step to every hit, combining flags and notes, and drops repeated verses.
func (t *Table) step(hits []Hit, system, parent System, book Book, goingUp bool) []Hit {
	var out []Hit
	for _, h := range hits {
		if h.At == nil {
			out = append(out, h)
			continue
		}
		var next []Hit
		if goingUp {
			next = t.up(system, parent, book, *h.At)
		} else {
			next = t.down(system, book, *h.At)
		}
		for _, n := range next {
			notes := slices.Clone(h.Notes)
			for _, note := range n.Notes {
				if !slices.Contains(notes, note) {
					notes = append(notes, note)
				}
			}
			merged := Hit{At: n.At, Partial: h.Partial || n.Partial, Uncertain: h.Uncertain || n.Uncertain, Notes: notes}
			dup := merged.At != nil && slices.ContainsFunc(out, func(o Hit) bool {
				return o.At != nil && *o.At == *merged.At
			})
			if !dup {
				out = append(out, merged)
			}
		}
	}
	return out
}

// MapVerse returns where verse at of from lands in to. The verse must exist
// in from and both systems must cover the book. Most verses give one hit; a
// split verse gives several, and a verse with no equivalent gives one hit
// whose At is nil.
func (t *Table) MapVerse(book Book, at Loc, from, to System) []Hit {
	upLine := from.Lineage(book)
	downLine := to.Lineage(book)
	hits := []Hit{newHit(locPtr(at), false, false, "")}
	// Climb from `from` to the closest system both lineages share, then descend to `to`.
	meet := 0
	for !slices.Contains(downLine, upLine[meet]) {
		hits = t.step(hits, upLine[meet], upLine[meet+1], book, true)
		meet++
	}
	shared := slices.Index(downLine, upLine[meet])
	for j := shared; j > 0; j-- {
		hits = t.step(hits, downLine[j-1], downLine[j], book, false)
	}
	return hits
}
