package versification

// quote wraps s in double quotes without escaping it, as the messages always have.
func quote(s string) string { return `"` + s + `"` }

// ErrorCode is a short, stable identifier for why a book name, reference or
// system name could not be read or mapped. It appears in the CLI's JSON output.
type ErrorCode string

// The error codes.
const (
	// ErrUnknownBook: no book matches the name.
	ErrUnknownBook ErrorCode = "unknown_book"
	// ErrAmbiguousBook: the abbreviation matches more than one book.
	ErrAmbiguousBook ErrorCode = "ambiguous_book"
	// ErrBadReference: the chapter and verse part could not be read, or names
	// a verse the system lacks.
	ErrBadReference ErrorCode = "bad_reference"
	// ErrUnknownSystem: no versification system has this name.
	ErrUnknownSystem ErrorCode = "unknown_system"
	// ErrNotInSystem: the system does not number this book, such as the New
	// Testament in hebrew.
	ErrNotInSystem ErrorCode = "not_in_system"
)

// Error describes why a book name, reference or system name could not be read
// or mapped. Which fields are set depends on Code.
type Error struct {
	Code ErrorCode
	// Input is the text that could not be read (every code but ErrNotInSystem).
	Input string
	// Candidates lists the books an ambiguous name could be (ErrAmbiguousBook).
	Candidates string
	// Reason says what is wrong with the reference (ErrBadReference).
	Reason string
	// Reference and System name the book and system (ErrNotInSystem).
	Reference string
	System    string
}

// Error returns a one-line message for people.
func (e *Error) Error() string {
	switch e.Code {
	case ErrUnknownBook:
		return "unknown book " + quote(e.Input)
	case ErrAmbiguousBook:
		return "ambiguous book " + quote(e.Input) + ": could be " + e.Candidates
	case ErrBadReference:
		return "bad reference " + quote(e.Input) + ": " + e.Reason
	case ErrUnknownSystem:
		return "unknown system " + quote(e.Input) + " (try eng, hebrew, lxx, vulgate or byz)"
	case ErrNotInSystem:
		return e.Reference + " is not numbered in the " + e.System + " system"
	}
	return string(e.Code)
}
