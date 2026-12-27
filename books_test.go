package versification_test

import (
	"errors"
	"testing"

	v "github.com/coreyhaines31/go-versification"
)

// codeOf returns the error's code, or "ok" when err is nil.
func codeOf(err error) string {
	if err == nil {
		return "ok"
	}
	var e *v.Error
	if !errors.As(err, &e) {
		return "not a *versification.Error: " + err.Error()
	}
	return string(e.Code)
}

func TestParseBook(t *testing.T) {
	cases := []struct{ in, want string }{
		// Common names and abbreviations.
		{"Ps", "Ps"},
		{"Psalm", "Ps"},
		{"psalms", "Ps"},
		{"Ps.", "Ps"},
		{"Mal", "Mal"},
		{"Joel", "Joel"},
		{"Song of Solomon", "Song"},
		{"Song of Songs", "Song"},
		{"Qoh", "Eccl"},
		{"Rev", "Rev"},
		// Numbered books in several spellings.
		{"1 Sam", "1Sam"},
		{"1Sam", "1Sam"},
		{"I Samuel", "1Sam"},
		{"First Samuel", "1Sam"},
		{"1st Sam.", "1Sam"},
		{"II Kings", "2Kgs"},
		{"2 Kgs", "2Kgs"},
		{"III John", "3John"},
		{"1 Chron", "1Chr"},
		// Unambiguous prefixes.
		{"Deuter", "Deut"},
		{"Zephan", "Zeph"},
	}
	for _, c := range cases {
		b, err := v.ParseBook(c.in)
		if err != nil {
			t.Errorf("ParseBook(%q): %v", c.in, err)
			continue
		}
		if b.OSIS() != c.want {
			t.Errorf("ParseBook(%q) = %s, want %s", c.in, b.OSIS(), c.want)
		}
	}
}

func TestParseBookRefuses(t *testing.T) {
	cases := []struct{ in, code string }{
		{"Jo", "ambiguous_book"},
		{"Phi", "ambiguous_book"},
		{"Jud", "ambiguous_book"},
		{"Hezekiah", "unknown_book"},
		{"Tobit", "unknown_book"},
		{"", "unknown_book"},
		{"4 Kings", "unknown_book"},
		{"Psälm", "unknown_book"},
	}
	for _, c := range cases {
		_, err := v.ParseBook(c.in)
		if got := codeOf(err); got != c.code {
			t.Errorf("ParseBook(%q) error code = %s, want %s", c.in, got, c.code)
		}
	}
	_, err := v.ParseBook("Jo")
	if want := `ambiguous book "Jo": could be Joshua, Job, Joel, Jonah, John`; err == nil || err.Error() != want {
		t.Errorf("ParseBook(Jo) error = %v, want %s", err, want)
	}
}

func TestBookMetadata(t *testing.T) {
	ps, ok := v.BookFromOSIS("Ps")
	if !ok || ps.ID() != 19 || ps.Name() != "Psalms" || ps.ShortName() != "Ps" || !ps.IsOldTestament() {
		t.Errorf("Psalms metadata: %v %d %q %q %v", ok, ps.ID(), ps.Name(), ps.ShortName(), ps.IsOldTestament())
	}
	rev, ok := v.BookFromID(66)
	if !ok || rev.OSIS() != "Rev" || rev.IsOldTestament() {
		t.Errorf("Revelation metadata: %v %s %v", ok, rev.OSIS(), rev.IsOldTestament())
	}
	if _, ok := v.BookFromID(67); ok {
		t.Error("BookFromID(67) found a book")
	}
	if _, ok := v.BookFromID(0); ok {
		t.Error("BookFromID(0) found a book")
	}
	if n := len(v.Books()); n != 66 {
		t.Errorf("len(Books()) = %d, want 66", n)
	}
}
