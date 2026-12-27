package versification

import (
	"slices"
	"strings"
)

// Segment is a run of consecutive source verses that map the same way.
type Segment struct {
	// Source is the source verses, such as "2:28-32".
	Source string `json:"source"`
	// Target is the target verses, such as "3:1-5", or nil when they have no equivalent.
	Target      *string `json:"target"`
	SourceStart Loc     `json:"source_start"`
	SourceEnd   Loc     `json:"source_end"`
	TargetStart *Loc    `json:"target_start"`
	TargetEnd   *Loc    `json:"target_end"`
	// Kind is "same" (number unchanged), "moved" (verse for verse, new
	// number), "partial" (a split or joined verse) or "none" (no equivalent in
	// the target system).
	Kind      string `json:"kind"`
	Uncertain bool   `json:"uncertain"`
	Note      string `json:"note"`
}

// Mapping is the result of mapping one reference from one system to another.
type Mapping struct {
	From string `json:"from"`
	To   string `json:"to"`
	// Book is the OSIS book identifier, such as "Ps".
	Book string `json:"book"`
	// Source is the source reference in canonical form, such as "Ps 51:1".
	Source string `json:"source"`
	// Target is the target verses, such as "Ps 51:3" or "Joel 2:20-27; 3"; empty when none.
	Target string `json:"target"`
	// Exact is true when every verse maps verse for verse with no doubt.
	Exact bool `json:"exact"`
	// OneToMany is true when some source verse lands in more than one target verse.
	OneToMany bool `json:"one_to_many"`
	// ManyToOne is true when some target verse holds more than one source verse.
	ManyToOne bool `json:"many_to_one"`
	// Uncertain is true when some part of the mapping is uncertain; see the segment notes.
	Uncertain bool `json:"uncertain"`
	// Unmapped is true when some source verse has no equivalent in the target system.
	Unmapped bool      `json:"unmapped"`
	Segments []Segment `json:"segments"`
}

// pair is one source verse and one place it lands.
type pair struct {
	src       Loc
	dst       *Loc
	partial   bool
	uncertain bool
	note      string
}

func (p pair) kind() string {
	switch {
	case p.dst == nil:
		return "none"
	case p.partial:
		return "partial"
	case *p.dst == p.src:
		return "same"
	}
	return "moved"
}

// Resolve fills in an open end of r and checks that both ends exist in system.
func (t *Table) Resolve(r Reference, system System) (start, end Loc, err error) {
	shown := r.Book.ShortName()
	if !system.Covers(r.Book) {
		return Loc{}, Loc{}, &Error{Code: ErrNotInSystem, Reference: shown, System: system.ID()}
	}
	chapters := t.ChapterCount(system, r.Book)
	for _, c := range []int{r.Start.Chapter, r.End.Chapter} {
		if c > chapters {
			return Loc{}, Loc{}, &Error{Code: ErrBadReference, Input: shown + " " + itoa(c),
				Reason: r.Book.Name() + " has " + itoa(chapters) + " chapters in " + system.ID()}
		}
	}
	end = r.End
	if end.Verse == 0 {
		end.Verse = t.VerseCount(system, r.Book, end.Chapter)
	}
	for _, at := range []Loc{r.Start, end} {
		if !t.Exists(system, r.Book, at) {
			n := t.VerseCount(system, r.Book, at.Chapter)
			return Loc{}, Loc{}, &Error{Code: ErrBadReference, Input: shown + " " + itoa(at.Chapter) + ":" + itoa(at.Verse),
				Reason: r.Book.Name() + " " + itoa(at.Chapter) + " has " + itoa(n) + " verses in " + system.ID()}
		}
	}
	return r.Start, end, nil
}

// Map maps a reference from one system to another.
func (t *Table) Map(r Reference, from, to System) (Mapping, error) {
	start, end, err := t.Resolve(r, from)
	if err != nil {
		return Mapping{}, err
	}
	if !to.Covers(r.Book) {
		return Mapping{}, &Error{Code: ErrNotInSystem, Reference: r.Book.ShortName(), System: to.ID()}
	}
	var pairs []pair
	for c := start.Chapter; c <= end.Chapter; c++ {
		first, last := 1, t.VerseCount(from, r.Book, c)
		if c == start.Chapter {
			first = start.Verse
		}
		if c == end.Chapter {
			last = end.Verse
		}
		for v := first; v <= last; v++ {
			at := Loc{c, v}
			if !t.Exists(from, r.Book, at) {
				continue
			}
			for _, h := range t.MapVerse(r.Book, at, from, to) {
				pairs = append(pairs, pair{src: at, dst: h.At, partial: h.Partial, uncertain: h.Uncertain, note: strings.Join(h.Notes, "; ")})
			}
		}
	}
	m := Mapping{
		From:  from.ID(),
		To:    to.ID(),
		Book:  r.Book.OSIS(),
		Exact: true,
	}
	for i, p := range pairs {
		m.Uncertain = m.Uncertain || p.uncertain
		if p.partial || p.uncertain {
			m.Exact = false
		}
		if p.dst == nil {
			m.Unmapped = true
			m.Exact = false
			continue
		}
		for j, q := range pairs {
			if j == i {
				continue
			}
			if q.src == p.src && q.dst != nil {
				m.OneToMany = true
			}
			if q.dst != nil && *q.dst == *p.dst && q.src != p.src {
				m.ManyToOne = true
			}
		}
	}
	// Keep the reader's form: verses stay verses, and only a chapter reference reads as one.
	if r.End.Verse == 0 {
		m.Source = t.describe(r.Book, from, []Loc{start}, []Loc{end})
	} else {
		m.Source = FormatRange(r.Book, start, end)
	}
	m.Target = t.summarize(r.Book, to, pairs)
	m.Segments = group(pairs)
	return m, nil
}

// MapReference parses input and maps it from one system to another.
func MapReference(input string, from, to System) (Mapping, error) {
	r, err := ParseReference(input)
	if err != nil {
		return Mapping{}, err
	}
	return shared().Map(r, from, to)
}

// How a run of pairs advances while grouping.
const (
	stepNone   = iota
	stepBoth   // both sides advance
	stepSource // only the source advances
	stepTarget // only the target advances
)

// group joins consecutive pairs that map the same way into segments.
func group(pairs []pair) []Segment {
	out := []Segment{}
	for i := 0; i < len(pairs); {
		p := pairs[i]
		kind := p.kind()
		last := p
		mode := stepNone
		j := i + 1
		for ; j < len(pairs); j++ {
			q := pairs[j]
			if q.kind() != kind || q.uncertain != p.uncertain || q.note != p.note || q.src.Chapter != p.src.Chapter {
				break
			}
			ds := q.src.Verse == last.src.Verse+1
			ss := q.src.Verse == last.src.Verse
			step := stepNone
			switch a, b := last.dst, q.dst; {
			case a == nil && b == nil:
				if ds {
					step = stepSource
				}
			case a != nil && b != nil && a.Chapter == b.Chapter:
				switch {
				case ds && b.Verse == a.Verse+1:
					step = stepBoth
				case kind == "partial" && ds && b.Verse == a.Verse:
					step = stepSource
				case kind == "partial" && ss && b.Verse == a.Verse+1:
					step = stepTarget
				}
			}
			if step == stepNone || (mode != stepNone && step != mode) {
				break
			}
			mode = step
			last = q
		}
		seg := Segment{
			Source:      FormatVerses(p.src.Chapter, p.src.Verse, last.src.Verse),
			SourceStart: p.src,
			SourceEnd:   last.src,
			TargetStart: p.dst,
			TargetEnd:   last.dst,
			Kind:        kind,
			Uncertain:   p.uncertain,
			Note:        p.note,
		}
		if p.dst != nil && last.dst != nil {
			target := FormatVerses(p.dst.Chapter, p.dst.Verse, last.dst.Verse)
			seg.Target = &target
		}
		out = append(out, seg)
		i = j
	}
	return out
}

// summarize lists the distinct target verses in order as ranges:
// "Joel 2:20-27; 3:1-5", or "Joel 4" for a whole chapter. Empty when no verse
// has an equivalent.
func (t *Table) summarize(book Book, system System, pairs []pair) string {
	var seen []Loc
	for _, p := range pairs {
		if p.dst != nil && !slices.Contains(seen, *p.dst) {
			seen = append(seen, *p.dst)
		}
	}
	if len(seen) == 0 {
		return ""
	}
	var starts, ends []Loc
	for _, d := range seen {
		n := len(ends)
		if n > 0 && ends[n-1].Chapter == d.Chapter && ends[n-1].Verse+1 == d.Verse {
			ends[n-1] = d
		} else {
			starts = append(starts, d)
			ends = append(ends, d)
		}
	}
	return t.describe(book, system, starts, ends)
}

// describe writes ranges starts[i]..ends[i] (each within one chapter, or one
// resolved range) with the book name once, writing whole chapters as chapter
// numbers: "Gen 1-2", "Joel 3:1-5".
func (t *Table) describe(book Book, system System, starts, ends []Loc) string {
	var parts []string
	wholeChapter := func(s, e Loc) bool {
		return s.Verse == 1 && e.Verse == t.VerseCount(system, book, e.Chapter)
	}
	for i := 0; i < len(starts); {
		s, e := starts[i], ends[i]
		if !wholeChapter(s, e) {
			if s.Chapter == e.Chapter {
				parts = append(parts, FormatVerses(s.Chapter, s.Verse, e.Verse))
			} else {
				parts = append(parts, itoa(s.Chapter)+":"+itoa(s.Verse)+"-"+itoa(e.Chapter)+":"+itoa(e.Verse))
			}
			i++
			continue
		}
		// Consecutive whole chapters collapse to A-B.
		last := e.Chapter
		j := i + 1
		for j < len(starts) && starts[j].Chapter == last+1 && ends[j].Chapter == last+1 && wholeChapter(starts[j], ends[j]) {
			last++
			j++
		}
		if last == s.Chapter {
			parts = append(parts, itoa(s.Chapter))
		} else {
			parts = append(parts, itoa(s.Chapter)+"-"+itoa(last))
		}
		i = j
	}
	return book.ShortName() + " " + strings.Join(parts, "; ")
}
