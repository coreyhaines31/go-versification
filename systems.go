package versification

import "strings"

// System is a way of numbering chapters and verses.
//
// Each system other than Eng is defined by its differences from a parent
// system, book by book: Hebrew from Eng, Lxx from Hebrew, Vulgate from Lxx in
// Psalms and from Eng elsewhere, and Byz from Eng. Where no rule applies, a
// verse keeps its number.
type System int

// The systems.
const (
	// Eng is the common Protestant English numbering (KJV and most modern English Bibles).
	Eng System = iota
	// Hebrew is the Hebrew Masoretic Text as numbered in BHS (also called org).
	Hebrew
	// Lxx is the Greek Septuagint as numbered in Rahlfs-Hanhart. Old Testament only.
	Lxx
	// Vulgate is the Latin Vulgate (Clementine and Stuttgart numbering).
	Vulgate
	// Byz is the Byzantine (Majority) Greek New Testament (Robinson-Pierpont). New Testament only.
	Byz
)

const systemCount = 5

// Systems returns every system, Eng first.
func Systems() []System {
	return []System{Eng, Hebrew, Lxx, Vulgate, Byz}
}

// ID returns the system's identifier: eng, hebrew, lxx, vulgate or byz.
func (s System) ID() string {
	return s.Aliases()[0]
}

// String returns the system's identifier.
func (s System) String() string { return s.ID() }

// Aliases returns the names the system accepts, its identifier first.
func (s System) Aliases() []string {
	switch s {
	case Eng:
		return []string{"eng", "english", "kjv", "en"}
	case Hebrew:
		return []string{"hebrew", "org", "heb", "masoretic", "mt", "bhs"}
	case Lxx:
		return []string{"lxx", "septuagint", "greek", "rahlfs", "gr"}
	case Vulgate:
		return []string{"vulgate", "vul", "vulg", "latin", "la"}
	case Byz:
		return []string{"byz", "byzantine", "majority", "rp"}
	}
	panic("versification: unknown System")
}

// Title returns a one-line description.
func (s System) Title() string {
	switch s {
	case Eng:
		return "English: the common Protestant English numbering (KJV and most modern English Bibles)"
	case Hebrew:
		return "Hebrew: the Masoretic Text as numbered in BHS"
	case Lxx:
		return "Greek Septuagint as numbered in Rahlfs-Hanhart (Old Testament only)"
	case Vulgate:
		return "Latin Vulgate (Clementine and Stuttgart numbering)"
	case Byz:
		return "Byzantine Greek New Testament, Robinson-Pierpont (New Testament only)"
	}
	panic("versification: unknown System")
}

// ParseSystem reads a system name or alias, ignoring ASCII case and
// surrounding space: "eng", "org", "Hebrew", "LXX".
func ParseSystem(input string) (System, error) {
	key := asciiLower(strings.TrimSpace(input))
	for _, s := range Systems() {
		for _, alias := range s.Aliases() {
			if alias == key {
				return s, nil
			}
		}
	}
	return 0, &Error{Code: ErrUnknownSystem, Input: input}
}

func asciiLower(s string) string {
	b := []byte(s)
	for i, c := range b {
		if 'A' <= c && c <= 'Z' {
			b[i] = c + 'a' - 'A'
		}
	}
	return string(b)
}

// Covers reports whether the system numbers this book at all.
func (s System) Covers(b Book) bool {
	switch s {
	case Hebrew, Lxx:
		return b.IsOldTestament()
	case Byz:
		return !b.IsOldTestament()
	}
	return true
}

// Parent returns the system whose numbering this one is described against,
// for one book. Eng has none.
func (s System) Parent(b Book) (System, bool) {
	switch s {
	case Hebrew, Byz:
		return Eng, true
	case Lxx:
		return Hebrew, true
	case Vulgate:
		if b.OSIS() == "Ps" {
			return Lxx, true
		}
		return Eng, true
	}
	return 0, false
}

// Lineage returns the system, then its parent, and so on up to Eng.
func (s System) Lineage(b Book) []System {
	out := []System{s}
	for cur := s; ; {
		p, ok := cur.Parent(b)
		if !ok {
			return out
		}
		out = append(out, p)
		cur = p
	}
}

// Gap says why numbering in this book is not fully encoded for this system,
// if it is not. Verses that no rule covers are then assumed to keep their
// parent's number, and are marked uncertain.
func (s System) Gap(b Book) (string, bool) {
	osis := b.OSIS()
	switch s {
	case Lxx:
		switch osis {
		case "Exod":
			return "Septuagint Exodus 35-40 orders the tabernacle account differently; that order is not encoded", true
		case "1Kgs":
			return "Septuagint 3 Kingdoms adds and moves passages (such as 2:35a-o and 12:24a-z); those are not encoded", true
		case "Ezra", "Neh":
			return "Rahlfs prints Ezra and Nehemiah as 2 Esdras (Nehemiah 1-13 is 2 Esdras 11-23); that is not encoded", true
		case "Esth":
			return "Greek Esther adds six passages (Additions A-F); those are not encoded", true
		case "Job":
			return "Greek Job is shorter than the Hebrew; verse-by-verse differences are not encoded", true
		case "Prov":
			return "Septuagint Proverbs 24-31 orders sections differently; that order is not encoded", true
		case "Jer":
			return "Septuagint Jeremiah moves the oracles against the nations (Hebrew 46-51) after 25:13 and renumbers chapters 25-51; that is not encoded", true
		case "Dan":
			return "Old Greek and Theodotion differ in Daniel 4-6; only the chapter 3 additions are encoded", true
		}
	case Vulgate:
		switch osis {
		case "1Sam", "1Kgs", "Neh", "Job", "Eccl", "Song", "Hos":
			return "Vulgate numbering in " + b.Name() + " differs from English in places that are not encoded; other verses are assumed to match eng", true
		case "Esth":
			return "Vulgate Esther adds the Greek passages as 10:4-16:24; those are not encoded", true
		}
	}
	return "", false
}
