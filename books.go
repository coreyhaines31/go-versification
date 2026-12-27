package versification

import "strings"

// osisIDs are the OSIS book identifiers, Genesis first.
var osisIDs = [66]string{
	"Gen", "Exod", "Lev", "Num", "Deut", "Josh", "Judg", "Ruth", "1Sam", "2Sam", "1Kgs",
	"2Kgs", "1Chr", "2Chr", "Ezra", "Neh", "Esth", "Job", "Ps", "Prov", "Eccl", "Song",
	"Isa", "Jer", "Lam", "Ezek", "Dan", "Hos", "Joel", "Amos", "Obad", "Jonah", "Mic",
	"Nah", "Hab", "Zeph", "Hag", "Zech", "Mal", "Matt", "Mark", "Luke", "John", "Acts",
	"Rom", "1Cor", "2Cor", "Gal", "Eph", "Phil", "Col", "1Thess", "2Thess", "1Tim", "2Tim",
	"Titus", "Phlm", "Heb", "Jas", "1Pet", "2Pet", "1John", "2John", "3John", "Jude", "Rev",
}

// shortNames are the display names used when printing references.
var shortNames = [66]string{
	"Gen", "Exod", "Lev", "Num", "Deut", "Josh", "Judg", "Ruth", "1 Sam", "2 Sam", "1 Kgs",
	"2 Kgs", "1 Chr", "2 Chr", "Ezra", "Neh", "Esth", "Job", "Ps", "Prov", "Eccl", "Song",
	"Isa", "Jer", "Lam", "Ezek", "Dan", "Hos", "Joel", "Amos", "Obad", "Jonah", "Mic",
	"Nah", "Hab", "Zeph", "Hag", "Zech", "Mal", "Matt", "Mark", "Luke", "John", "Acts",
	"Rom", "1 Cor", "2 Cor", "Gal", "Eph", "Phil", "Col", "1 Thess", "2 Thess", "1 Tim", "2 Tim",
	"Titus", "Phlm", "Heb", "Jas", "1 Pet", "2 Pet", "1 John", "2 John", "3 John", "Jude", "Rev",
}

// fullNames are the full English names.
var fullNames = [66]string{
	"Genesis", "Exodus", "Leviticus", "Numbers", "Deuteronomy", "Joshua", "Judges", "Ruth",
	"1 Samuel", "2 Samuel", "1 Kings", "2 Kings", "1 Chronicles", "2 Chronicles", "Ezra",
	"Nehemiah", "Esther", "Job", "Psalms", "Proverbs", "Ecclesiastes", "Song of Songs",
	"Isaiah", "Jeremiah", "Lamentations", "Ezekiel", "Daniel", "Hosea", "Joel", "Amos",
	"Obadiah", "Jonah", "Micah", "Nahum", "Habakkuk", "Zephaniah", "Haggai", "Zechariah",
	"Malachi", "Matthew", "Mark", "Luke", "John", "Acts", "Romans", "1 Corinthians",
	"2 Corinthians", "Galatians", "Ephesians", "Philippians", "Colossians",
	"1 Thessalonians", "2 Thessalonians", "1 Timothy", "2 Timothy", "Titus", "Philemon",
	"Hebrews", "James", "1 Peter", "2 Peter", "1 John", "2 John", "3 John", "Jude",
	"Revelation",
}

// bookAliases are the accepted spellings after normalizing (lowercase, no
// spaces or periods, a leading "I", "First" or "1st" written as "1"). The full
// name comes first.
var bookAliases = [66][]string{
	{"genesis", "gen", "ge", "gn"},
	{"exodus", "exod", "exo", "ex", "exd"},
	{"leviticus", "lev", "le", "lv"},
	{"numbers", "num", "nu", "nm", "nb"},
	{"deuteronomy", "deut", "deu", "dt", "de"},
	{"joshua", "josh", "jos", "jsh"},
	{"judges", "judg", "jdg", "jg", "jdgs"},
	{"ruth", "rut", "ru", "rth"},
	{"1samuel", "1sam", "1sa", "1sm", "1s"},
	{"2samuel", "2sam", "2sa", "2sm", "2s"},
	{"1kings", "1kgs", "1ki", "1kg", "1kin", "1k"},
	{"2kings", "2kgs", "2ki", "2kg", "2kin", "2k"},
	{"1chronicles", "1chr", "1ch", "1chron"},
	{"2chronicles", "2chr", "2ch", "2chron"},
	{"ezra", "ezr"},
	{"nehemiah", "neh", "ne"},
	{"esther", "esth", "est", "es"},
	{"job", "jb"},
	{"psalms", "psalm", "ps", "psa", "pss", "psm", "pslm"},
	{"proverbs", "prov", "pro", "prv", "pr"},
	{"ecclesiastes", "eccl", "ecc", "eccles", "ec", "qoheleth", "qoh"},
	{"songofsongs", "songofsolomon", "song", "sos", "sg", "canticles", "canticleofcanticles", "cant"},
	{"isaiah", "isa", "is"},
	{"jeremiah", "jer", "je", "jr"},
	{"lamentations", "lam", "la"},
	{"ezekiel", "ezek", "eze", "ezk"},
	{"daniel", "dan", "da", "dn"},
	{"hosea", "hos", "ho"},
	{"joel", "jl", "joe"},
	{"amos", "am"},
	{"obadiah", "obad", "ob", "oba"},
	{"jonah", "jon", "jnh"},
	{"micah", "mic", "mc"},
	{"nahum", "nah", "na"},
	{"habakkuk", "hab", "hb"},
	{"zephaniah", "zeph", "zep", "zp"},
	{"haggai", "hag", "hg"},
	{"zechariah", "zech", "zec", "zc"},
	{"malachi", "mal", "ml"},
	{"matthew", "matt", "mat", "mt"},
	{"mark", "mrk", "mk", "mr"},
	{"luke", "luk", "lk"},
	{"john", "jhn", "jn", "joh"},
	{"acts", "act", "ac"},
	{"romans", "rom", "ro", "rm"},
	{"1corinthians", "1cor", "1co"},
	{"2corinthians", "2cor", "2co"},
	{"galatians", "gal", "ga"},
	{"ephesians", "eph", "ephes"},
	{"philippians", "phil", "php", "pp"},
	{"colossians", "col"},
	{"1thessalonians", "1thess", "1thes", "1th"},
	{"2thessalonians", "2thess", "2thes", "2th"},
	{"1timothy", "1tim", "1ti", "1tm"},
	{"2timothy", "2tim", "2ti", "2tm"},
	{"titus", "tit"},
	{"philemon", "phlm", "phm", "philem"},
	{"hebrews", "heb"},
	{"james", "jas", "jm"},
	{"1peter", "1pet", "1pe", "1pt", "1p"},
	{"2peter", "2pet", "2pe", "2pt", "2p"},
	{"1john", "1jn", "1jo", "1joh", "1jhn"},
	{"2john", "2jn", "2jo", "2joh", "2jhn"},
	{"3john", "3jn", "3jo", "3joh", "3jhn"},
	{"jude", "jd"},
	{"revelation", "revelations", "rev", "re", "rv", "apocalypse", "apoc"},
}

// Book is one of the 66 books of the Protestant canon: 1 is Genesis, 39
// Malachi, 66 Revelation. The zero value is not a book.
type Book int

// BookFromID returns the book numbered id (1 to 66), if there is one.
func BookFromID(id int) (Book, bool) {
	if id >= 1 && id <= 66 {
		return Book(id), true
	}
	return 0, false
}

// BookFromOSIS returns the book with this OSIS identifier, such as "Ps" or "1Sam".
func BookFromOSIS(osis string) (Book, bool) {
	for i, o := range osisIDs {
		if o == osis {
			return Book(i + 1), true
		}
	}
	return 0, false
}

// Books returns every book, Genesis first.
func Books() []Book {
	out := make([]Book, 66)
	for i := range out {
		out[i] = Book(i + 1)
	}
	return out
}

// ID returns the book's number, 1 to 66.
func (b Book) ID() int { return int(b) }

// OSIS returns the OSIS identifier, such as "1Sam".
func (b Book) OSIS() string { return osisIDs[b-1] }

// ShortName returns the short display name, such as "1 Sam".
func (b Book) ShortName() string { return shortNames[b-1] }

// Name returns the full English name, such as "1 Samuel".
func (b Book) Name() string { return fullNames[b-1] }

// String returns the OSIS identifier.
func (b Book) String() string { return b.OSIS() }

// IsOldTestament reports whether the book is Genesis through Malachi.
func (b Book) IsOldTestament() bool { return b <= 39 }

// oneChapter reports whether the book has a single chapter, so that a lone
// number in a reference is a verse.
func (b Book) oneChapter() bool {
	switch b.OSIS() {
	case "Obad", "Phlm", "2John", "3John", "Jude":
		return true
	}
	return false
}

// NormalizeBookName lowercases ASCII letters, drops spaces and periods, and
// writes a leading ordinal word ("I", "II", "III", "First", "1st", ...) as its
// digit: "I Sam." becomes "1sam". A non-ASCII byte becomes "?", so the name
// matches no book.
func NormalizeBookName(input string) string {
	var spaced strings.Builder
	for i := 0; i < len(input); i++ {
		c := input[i]
		switch {
		case c == '.' || c == '_' || c == '\t':
			spaced.WriteByte(' ')
		case c < 128:
			if 'A' <= c && c <= 'Z' {
				c += 'a' - 'A'
			}
			spaced.WriteByte(c)
		default:
			// Book names are ASCII; keep the key unmatched instead of guessing.
			spaced.WriteByte('?')
		}
	}
	var words []string
	for _, w := range strings.Split(spaced.String(), " ") {
		if w != "" {
			words = append(words, w)
		}
	}
	if len(words) > 1 {
		words[0] = ordinalDigit(words[0])
	}
	return strings.Join(words, "")
}

// ordinalDigit writes "i", "first" and "1st" as "1" (and so on up to 3).
func ordinalDigit(w string) string {
	switch w {
	case "i", "first", "1st":
		return "1"
	case "ii", "second", "2nd":
		return "2"
	case "iii", "third", "3rd":
		return "3"
	}
	return w
}

// ParseBook reads a book name or abbreviation: "Ps", "Psalm", "1 Sam",
// "I Samuel", "Song of Solomon". An unambiguous start of a name of at least two
// letters also works ("Deuter").
func ParseBook(input string) (Book, error) {
	key := NormalizeBookName(input)
	if key == "" {
		return 0, &Error{Code: ErrUnknownBook, Input: input}
	}
	for i, aliases := range bookAliases {
		for _, alias := range aliases {
			if alias == key {
				return Book(i + 1), nil
			}
		}
	}
	letters := len(key)
	if key[0] >= '1' && key[0] <= '3' {
		letters--
	}
	var found []Book
	if letters >= 2 {
		for i, aliases := range bookAliases {
			for _, alias := range aliases {
				if strings.HasPrefix(alias, key) {
					found = append(found, Book(i+1))
					break
				}
			}
		}
	}
	switch len(found) {
	case 0:
		return 0, &Error{Code: ErrUnknownBook, Input: input}
	case 1:
		return found[0], nil
	}
	names := make([]string, len(found))
	for i, b := range found {
		names[i] = b.Name()
	}
	return 0, &Error{Code: ErrAmbiguousBook, Input: input, Candidates: strings.Join(names, ", ")}
}
