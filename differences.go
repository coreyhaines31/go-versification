package versification

// Difference is one known numbering difference between a system and its
// parent for one book.
type Difference struct {
	// Book is the OSIS book identifier, such as "Joel".
	Book string `json:"book"`
	// From is the parent system, such as "eng".
	From string `json:"from"`
	// To is the system the difference defines, such as "hebrew".
	To string `json:"to"`
	// Source is the verses in From, such as "Joel 2:28-32"; nil when To adds verses.
	Source *string `json:"source"`
	// Target is the verses in To, such as "Joel 3:1-5"; nil when To lacks them.
	Target *string `json:"target"`
	// Kind is "moved", "partial", "absent" (no To equivalent), "extra" (no
	// From equivalent) or "not_encoded" (the book differs in ways v1 does not
	// encode; see Note).
	Kind      string `json:"kind"`
	Uncertain bool   `json:"uncertain"`
	Note      string `json:"note"`
}

// Differences returns every known numbering difference for book, system by
// system (hebrew, lxx, vulgate, byz), each against its parent system.
func (t *Table) Differences(book Book) []Difference {
	out := []Difference{}
	for _, system := range Systems() {
		parent, ok := system.Parent(book)
		if !ok || !system.Covers(book) {
			continue
		}
		for _, r := range t.rules[system][book] {
			source, target := t.describeRule(r, parent)
			d := Difference{
				Book:      book.OSIS(),
				From:      parent.ID(),
				To:        system.ID(),
				Source:    &source,
				Target:    &target,
				Uncertain: r.Uncertain,
				Note:      r.Note,
			}
			switch r.Kind {
			case Shift:
				d.Kind = "moved"
			case Part:
				d.Kind = "partial"
			case Absent:
				d.Kind = "absent"
				d.Target = nil
			case Extra:
				d.Kind = "extra"
				d.Source = nil
			}
			out = append(out, d)
		}
		if note, ok := system.Gap(book); ok {
			out = append(out, Difference{
				Book:      book.OSIS(),
				From:      parent.ID(),
				To:        system.ID(),
				Kind:      "not_encoded",
				Uncertain: true,
				Note:      note,
			})
		}
	}
	return out
}

// describeRule writes the rule's parent and child spans as references, with open ends filled in.
func (t *Table) describeRule(r Rule, parent System) (source, target string) {
	name := r.Book.ShortName()
	if r.Parent.Chapter != r.Parent.ChapterEnd {
		return name + " " + itoa(r.Parent.Chapter) + "-" + itoa(r.Parent.ChapterEnd),
			name + " " + itoa(r.Child.Chapter) + "-" + itoa(r.Child.ChapterEnd)
	}
	parentLast := r.Parent.Last
	if parentLast == 0 {
		parentLast = t.VerseCount(parent, r.Book, r.Parent.Chapter)
	}
	childLast := r.Child.Last
	if childLast == 0 {
		childLast = r.Child.First + parentLast - r.Parent.First
	}
	source = FormatRange(r.Book, Loc{r.Parent.Chapter, r.Parent.First}, Loc{r.Parent.Chapter, parentLast})
	target = FormatRange(r.Book, Loc{r.Child.Chapter, r.Child.First}, Loc{r.Child.Chapter, childLast})
	return source, target
}
