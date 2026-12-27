package versification

import (
	"strconv"
	"strings"
)

// Loc is a chapter and verse.
type Loc struct {
	Chapter int `json:"chapter"`
	Verse   int `json:"verse"`
}

// Reference is one verse or an inclusive range of verses in one book, as
// written. An End.Verse of 0 means "through the end of chapter End.Chapter",
// as in "Joel 3" or "Gen 1-2"; it is filled in when the reference is resolved
// in a system.
type Reference struct {
	Book  Book
	Start Loc
	End   Loc
}

// maxNumber is the largest chapter or verse number the parser accepts.
const maxNumber = 999

func isASCIIAlpha(c byte) bool { return ('a' <= c && c <= 'z') || ('A' <= c && c <= 'Z') }
func isDigit(c byte) bool      { return '0' <= c && c <= '9' }

// ParseReference reads a reference: a book name or abbreviation, then C, C:V,
// C:V-W, C:V-D:W or C-D. A period also separates chapter and verse
// ("Ps 51.1"), and an en dash works as a hyphen. In one-chapter books
// (Obadiah, Philemon, 2 and 3 John, Jude) a lone number is a verse: "Jude 3"
// is Jude 1:3.
func ParseReference(input string) (Reference, error) {
	bad := func(reason string) (Reference, error) {
		return Reference{}, &Error{Code: ErrBadReference, Input: input, Reason: reason}
	}
	text := strings.TrimSpace(strings.ReplaceAll(input, "–", "-"))
	// The book name runs to the first digit that follows a letter.
	split := len(text)
	seenLetter := false
	for i := 0; i < len(text); i++ {
		c := text[i]
		if isASCIIAlpha(c) {
			seenLetter = true
		} else if seenLetter && isDigit(c) {
			split = i
			break
		}
	}
	if !seenLetter {
		return bad("it does not start with a book name")
	}
	book, err := ParseBook(strings.TrimSpace(text[:split]))
	if err != nil {
		return Reference{}, err
	}
	if split == len(text) {
		return bad("it has no chapter number")
	}
	spec := text[split:]
	// The shape has one token per part: n for a number, : for a chapter-verse
	// separator and - for a range.
	var shape strings.Builder
	var nums []int
	for i := 0; i < len(spec); {
		c := spec[i]
		switch {
		case isDigit(c):
			n := 0
			for i < len(spec) && isDigit(spec[i]) {
				if n > maxNumber {
					return bad("a number is too large")
				}
				n = n*10 + int(spec[i]-'0')
				i++
			}
			if n == 0 || n > maxNumber {
				return bad("chapter and verse numbers start at 1 and stay under 1000")
			}
			nums = append(nums, n)
			shape.WriteByte('n')
		case c == ':' || c == '.':
			shape.WriteByte(':')
			i++
		case c == '-':
			shape.WriteByte('-')
			i++
		case c == ' ':
			i++
		default:
			return bad("unexpected character after the book name")
		}
	}
	var start, end Loc
	switch shape.String() {
	case "n":
		if book.oneChapter() {
			start = Loc{1, nums[0]}
			end = start
		} else {
			start = Loc{nums[0], 1}
			end = Loc{nums[0], 0}
		}
	case "n-n":
		if book.oneChapter() {
			start = Loc{1, nums[0]}
			end = Loc{1, nums[1]}
		} else {
			start = Loc{nums[0], 1}
			end = Loc{nums[1], 0}
		}
	case "n:n":
		start = Loc{nums[0], nums[1]}
		end = start
	case "n:n-n":
		start = Loc{nums[0], nums[1]}
		end = Loc{nums[0], nums[2]}
	case "n:n-n:n":
		start = Loc{nums[0], nums[1]}
		end = Loc{nums[2], nums[3]}
	default:
		return bad("expected C, C:V, C:V-W, C:V-D:W or C-D after the book name")
	}
	if end.Chapter < start.Chapter || (end.Chapter == start.Chapter && end.Verse != 0 && end.Verse < start.Verse) {
		return bad("the range ends before it starts")
	}
	return Reference{Book: book, Start: start, End: end}, nil
}

// FormatRange writes a resolved range (no open end): "Ps 51:1", "Ps 51:1-3",
// "Joel 2:28-3:5".
func FormatRange(book Book, start, end Loc) string {
	name := book.ShortName()
	switch {
	case start == end:
		return name + " " + itoa(start.Chapter) + ":" + itoa(start.Verse)
	case start.Chapter == end.Chapter:
		return name + " " + itoa(start.Chapter) + ":" + itoa(start.Verse) + "-" + itoa(end.Verse)
	}
	return name + " " + itoa(start.Chapter) + ":" + itoa(start.Verse) + "-" + itoa(end.Chapter) + ":" + itoa(end.Verse)
}

// FormatVerses writes a verse span within one chapter, without the book:
// "51:3" or "51:3-5".
func FormatVerses(chapter, first, last int) string {
	if first == last {
		return itoa(chapter) + ":" + itoa(first)
	}
	return itoa(chapter) + ":" + itoa(first) + "-" + itoa(last)
}

func itoa(n int) string { return strconv.Itoa(n) }
