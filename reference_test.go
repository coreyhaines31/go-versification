package versification_test

import (
	"fmt"
	"testing"

	v "github.com/coreyhaines31/go-versification"
)

// parsed writes a parsed reference as "OSIS c:v-c:v", or "error CODE".
func parsed(input string) string {
	r, err := v.ParseReference(input)
	if err != nil {
		return "error " + codeOf(err)
	}
	return fmt.Sprintf("%s %d:%d-%d:%d", r.Book.OSIS(), r.Start.Chapter, r.Start.Verse, r.End.Chapter, r.End.Verse)
}

func TestParseReference(t *testing.T) {
	cases := []struct{ in, want string }{
		// Verse, range and cross-chapter forms.
		{"Ps 51:1", "Ps 51:1-51:1"},
		{"Psalm 51:1-3", "Ps 51:1-51:3"},
		{"Joel 2:28-32", "Joel 2:28-2:32"},
		{"Joel 2:28-3:2", "Joel 2:28-3:2"},
		{"1 Sam 23:29", "1Sam 23:29-23:29"},
		{"Mal 4:1", "Mal 4:1-4:1"},
		{"Ps 51.1", "Ps 51:1-51:1"},
		{"ps51:1", "Ps 51:1-51:1"},
		{"  Ps 51 : 1 - 3 ", "Ps 51:1-51:3"},
		{"Ps 51:1–3", "Ps 51:1-51:3"},
		// Whole chapters leave the end open.
		{"Joel 3", "Joel 3:1-3:0"},
		{"Gen 1-2", "Gen 1:1-2:0"},
		// One-chapter books read a lone number as a verse.
		{"Jude 3", "Jude 1:3-1:3"},
		{"3 John 14", "3John 1:14-1:14"},
		{"Obad 1-4", "Obad 1:1-1:4"},
		{"Phlm 1:6", "Phlm 1:6-1:6"},
		// Malformed references.
		{"Ps", "error bad_reference"},
		{"51:1", "error bad_reference"},
		{"", "error bad_reference"},
		{"Ps 51:3-1", "error bad_reference"},
		{"Ps 3-2", "error bad_reference"},
		{"Ps 0:1", "error bad_reference"},
		{"Ps 51:0", "error bad_reference"},
		{"Ps 51:1a", "error bad_reference"},
		{"Ps 51::1", "error bad_reference"},
		{"Ps 51:1-", "error bad_reference"},
		{"Ps 51:1,3", "error bad_reference"},
		{"Ps 99999999999999999999:1", "error bad_reference"},
		{"Ps 1000:1", "error bad_reference"},
		// Unknown books are refused before the numbers.
		{"Hezekiah 1:1", "error unknown_book"},
		{"Jo 1:1", "error ambiguous_book"},
	}
	for _, c := range cases {
		if got := parsed(c.in); got != c.want {
			t.Errorf("ParseReference(%q) = %s, want %s", c.in, got, c.want)
		}
	}
}

func TestParseReferenceReasons(t *testing.T) {
	cases := []struct{ in, want string }{
		{"Ps 1000:1", `bad reference "Ps 1000:1": chapter and verse numbers start at 1 and stay under 1000`},
		{"Ps 10000:1", `bad reference "Ps 10000:1": a number is too large`},
		{"Ps", `bad reference "Ps": it has no chapter number`},
		{"51:1", `bad reference "51:1": it does not start with a book name`},
		{"Ps 51:1a", `bad reference "Ps 51:1a": unexpected character after the book name`},
		{"Ps 51:1-", `bad reference "Ps 51:1-": expected C, C:V, C:V-W, C:V-D:W or C-D after the book name`},
		{"Ps 51:3-1", `bad reference "Ps 51:3-1": the range ends before it starts`},
	}
	for _, c := range cases {
		_, err := v.ParseReference(c.in)
		if err == nil || err.Error() != c.want {
			t.Errorf("ParseReference(%q) error = %v, want %s", c.in, err, c.want)
		}
	}
}

func TestFormat(t *testing.T) {
	ps, _ := v.BookFromOSIS("Ps")
	joel, _ := v.BookFromOSIS("Joel")
	cases := []struct{ got, want string }{
		{v.FormatRange(ps, v.Loc{Chapter: 51, Verse: 1}, v.Loc{Chapter: 51, Verse: 1}), "Ps 51:1"},
		{v.FormatRange(ps, v.Loc{Chapter: 51, Verse: 1}, v.Loc{Chapter: 51, Verse: 3}), "Ps 51:1-3"},
		{v.FormatRange(joel, v.Loc{Chapter: 2, Verse: 28}, v.Loc{Chapter: 3, Verse: 5}), "Joel 2:28-3:5"},
		{v.FormatVerses(51, 3, 3), "51:3"},
		{v.FormatVerses(51, 3, 5), "51:3-5"},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("got %q, want %q", c.got, c.want)
		}
	}
}
