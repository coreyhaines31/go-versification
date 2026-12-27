package main

import (
	"strings"
)

const version = "0.1.0"

const usageLine = "Usage: versify [OPTIONS] [REFERENCE]..."

const helpText = `Map Bible references between versification systems. References only: no verse text.

` + usageLine + `

Arguments:
  [REFERENCE]...  References such as "Ps 51:1", "Joel 2:28-32" or "Mal 4"

Options:
      --from <SYSTEM>            System the references are numbered in (default: eng)
      --to <SYSTEM>              System to map the references to
      --list-differences <BOOK>  List the known numbering differences for BOOK (narrow with --from or --to)
      --list-systems             List the supported systems
      --json                     Print JSON instead of text
  -h, --help                     Print help
  -V, --version                  Print version

Systems: eng (English), hebrew (alias org; Masoretic), lxx (Septuagint), vulgate (Latin), byz (Byzantine Greek NT).

Examples:
  versify --from eng --to hebrew "Ps 51:1"
  versify --from hebrew --to eng "Joel 3:1-5"
  versify --list-differences Ps
  versify --from eng --to lxx --json "Ps 23"

Exit status: 0 on success, 1 for a reference, book or system that cannot be read or mapped, 2 for a usage error.
`

// args are the parsed command-line arguments. A nil string pointer means the
// option was not given.
type args struct {
	from, to        *string
	listDifferences *string
	listSystems     bool
	json            bool
	refs            []string
	help, version   bool
}

// option describes one long option.
type option struct {
	name  string // without the leading dashes
	value string // the value name, or "" for a flag
}

var options = []option{
	{"from", "SYSTEM"},
	{"to", "SYSTEM"},
	{"list-differences", "BOOK"},
	{"list-systems", ""},
	{"json", ""},
	{"help", ""},
	{"version", ""},
}

func (o option) display() string {
	if o.value == "" {
		return "--" + o.name
	}
	return "--" + o.name + " <" + o.value + ">"
}

// usageError is a command line that could not be read.
type usageError struct{ message string }

func (e *usageError) Error() string { return e.message }

// render writes the error the way clap does, ending with one newline.
func (e *usageError) render() string {
	return "error: " + e.message + "\n\n" + usageLine + "\n\nFor more information, try '--help'.\n"
}

// parseArgs reads the arguments after the program name. Options may appear
// anywhere among the references; "--" ends the options. Parsing stops at
// --help or --version.
func parseArgs(argv []string) (args, error) {
	var a args
	seen := map[string]bool{}
	onlyRefs := false
	for i := 0; i < len(argv); i++ {
		tok := argv[i]
		if onlyRefs || tok == "-" || !strings.HasPrefix(tok, "-") {
			a.refs = append(a.refs, tok)
			continue
		}
		if tok == "--" {
			onlyRefs = true
			continue
		}
		var name, value string
		hasValue := false
		switch {
		case tok == "-h":
			name = "help"
		case tok == "-V":
			name = "version"
		case strings.HasPrefix(tok, "--"):
			name, value, hasValue = strings.Cut(tok[2:], "=")
		default:
			return a, unknownFlag(tok)
		}
		opt, ok := findOption(name)
		if !ok {
			return a, unknownFlag(tok)
		}
		if opt.value == "" && hasValue {
			return a, &usageError{"unexpected value '" + value + "' for '" + tok[:len(tok)-len(value)-1] + "' found; no more were expected"}
		}
		if opt.value != "" && !hasValue {
			if i+1 >= len(argv) || (strings.HasPrefix(argv[i+1], "-") && argv[i+1] != "-") {
				return a, &usageError{"a value is required for '" + opt.display() + "' but none was supplied"}
			}
			i++
			value = argv[i]
		}
		if seen[opt.name] {
			return a, &usageError{"the argument '" + opt.display() + "' cannot be used multiple times"}
		}
		seen[opt.name] = true
		v := value
		switch opt.name {
		case "from":
			a.from = &v
		case "to":
			a.to = &v
		case "list-differences":
			a.listDifferences = &v
		case "list-systems":
			a.listSystems = true
		case "json":
			a.json = true
		case "help":
			a.help = true
			return a, nil
		case "version":
			a.version = true
			return a, nil
		}
	}
	return a, nil
}

func findOption(name string) (option, bool) {
	for _, o := range options {
		if o.name == name {
			return o, true
		}
	}
	return option{}, false
}

// unknownFlag is the error for a token that names no option, with a tip:
// the closest option name when one is near, or how to pass it as a reference.
func unknownFlag(tok string) error {
	msg := "unexpected argument '" + tok + "' found\n\n  tip: "
	if s, ok := suggest(tok); ok {
		return &usageError{msg + "a similar argument exists: '" + s + "'"}
	}
	return &usageError{msg + "to pass '" + tok + "' as a value, use '-- " + tok + "'"}
}

// suggest returns the option nearest to tok, if it is within the typo budget:
// none for names up to two letters, two edits up to six, three beyond.
func suggest(tok string) (string, bool) {
	name, _, _ := strings.Cut(strings.TrimLeft(tok, "-"), "=")
	budget := 3
	switch {
	case len(name) <= 2:
		return "", false
	case len(name) <= 6:
		budget = 2
	}
	best, bestDist := "", budget+1
	for _, o := range options {
		if d := editDistance(name, o.name); d < bestDist {
			best, bestDist = "--"+o.name, d
		}
	}
	return best, best != ""
}

func editDistance(a, b string) int {
	prev := make([]int, len(b)+1)
	cur := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev, cur = cur, prev
	}
	return prev[len(b)]
}
