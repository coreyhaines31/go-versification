// Command versify maps Bible references between versification systems. It
// works with references only: it contains, fetches and prints no verse text.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/coreyhaines31/go-versification"
)

// outcome is what a run printed and how it ends.
type outcome struct {
	stdout string
	stderr string
	code   int
}

func main() {
	o := runArgs(os.Args[1:])
	if o.stdout != "" {
		if _, err := os.Stdout.WriteString(o.stdout); err != nil {
			os.Exit(1)
		}
	}
	if o.stderr != "" {
		fmt.Fprintln(os.Stderr, strings.TrimRight(o.stderr, " \t\r\n"))
	}
	os.Exit(o.code)
}

// runArgs parses the command line and runs it.
func runArgs(argv []string) outcome {
	a, err := parseArgs(argv)
	if err != nil {
		var u *usageError
		errors.As(err, &u)
		return outcome{stderr: u.render(), code: 2}
	}
	switch {
	case a.help:
		return outcome{stdout: helpText}
	case a.version:
		return outcome{stdout: "versify " + version + "\n"}
	}
	return run(a)
}

func usage(message string) outcome {
	return outcome{stderr: "error: " + message + "\n\nFor more information, try '--help'.\n", code: 2}
}

// encode writes v as compact JSON without escaping <, > and &.
func encode(v any) string {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		panic(err)
	}
	return strings.TrimSuffix(b.String(), "\n")
}

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Input   string `json:"input"`
}

func errorJSON(err error, input string) string {
	var e *versification.Error
	if !errors.As(err, &e) {
		panic(err)
	}
	return encode(struct {
		Error errorBody `json:"error"`
	}{errorBody{string(e.Code), e.Error(), input}})
}

func inputError(err error, input string, asJSON bool) outcome {
	if asJSON {
		return outcome{stdout: errorJSON(err, input) + "\n", code: 1}
	}
	return outcome{stderr: "error: " + err.Error() + "\n", code: 1}
}

// run runs the command for parsed arguments without touching the terminal.
func run(a args) outcome {
	modes := 0
	if a.listSystems {
		modes++
	}
	if a.listDifferences != nil {
		modes++
	}
	if len(a.refs) > 0 {
		modes++
	}
	switch {
	case modes == 0:
		return usage("give references to map, --list-differences BOOK, or --list-systems")
	case modes > 1:
		return usage("use only one of: references, --list-differences, --list-systems")
	case a.listSystems:
		return listSystems(a.json)
	case a.listDifferences != nil:
		return listDifferences(*a.listDifferences, a.from, a.to, a.json)
	case a.to == nil:
		return usage("--to SYSTEM is required when mapping references")
	}
	from := "eng"
	if a.from != nil {
		from = *a.from
	}
	return mapAll(a.refs, from, *a.to, a.json)
}

func listSystems(asJSON bool) outcome {
	type systemOut struct {
		ID      string   `json:"id"`
		Aliases []string `json:"aliases"`
		Title   string   `json:"title"`
	}
	var rows []systemOut
	var text strings.Builder
	for _, s := range versification.Systems() {
		rows = append(rows, systemOut{s.ID(), s.Aliases(), s.Title()})
		fmt.Fprintf(&text, "%s\t%s\t%s\n", s.ID(), strings.Join(s.Aliases(), ", "), s.Title())
	}
	if asJSON {
		return outcome{stdout: encode(rows) + "\n"}
	}
	return outcome{stdout: text.String()}
}

func listDifferences(bookName string, from, to *string, asJSON bool) outcome {
	book, err := versification.ParseBook(bookName)
	if err != nil {
		return inputError(err, bookName, asJSON)
	}
	var only []string
	for _, name := range []*string{from, to} {
		if name == nil {
			continue
		}
		s, err := versification.ParseSystem(*name)
		if err != nil {
			return inputError(err, *name, asJSON)
		}
		only = append(only, s.ID())
	}
	kept := []versification.Difference{}
	for _, d := range versification.NewTable().Differences(book) {
		if len(only) == 0 || slices.Contains(only, d.From) || slices.Contains(only, d.To) {
			kept = append(kept, d)
		}
	}
	if asJSON {
		return outcome{stdout: encode(kept) + "\n"}
	}
	var text strings.Builder
	plural := "s"
	if len(kept) == 1 {
		plural = ""
	}
	fmt.Fprintf(&text, "%s: %d known numbering difference%s\n", book.Name(), len(kept), plural)
	for _, d := range kept {
		source, target := deref(d.Source), deref(d.Target)
		var head string
		switch d.Kind {
		case "absent":
			head = d.From + " " + source + ": no " + d.To + " equivalent"
		case "extra":
			head = d.To + " " + target + ": no " + d.From + " equivalent"
		case "not_encoded":
			head = d.To + ": not fully encoded"
		case "partial":
			head = d.From + " " + source + " ~ " + d.To + " " + target + " (partial)"
		default:
			head = d.From + " " + source + " = " + d.To + " " + target
		}
		if d.Uncertain {
			head += " (uncertain)"
		}
		fmt.Fprintf(&text, "%s\n    %s\n", head, d.Note)
	}
	return outcome{stdout: text.String()}
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func mapAll(refs []string, fromName, toName string, asJSON bool) outcome {
	from, err := versification.ParseSystem(fromName)
	if err != nil {
		return inputError(err, fromName, asJSON)
	}
	to, err := versification.ParseSystem(toName)
	if err != nil {
		return inputError(err, toName, asJSON)
	}
	t := versification.NewTable()
	var out, errs strings.Builder
	var items []string
	code := 0
	for _, input := range refs {
		m, err := mapOne(t, input, from, to)
		if err != nil {
			code = 1
			items = append(items, errorJSON(err, input))
			errs.WriteString("error: " + err.Error() + "\n")
			continue
		}
		items = append(items, encode(m))
		out.WriteString(describe(m))
	}
	if asJSON {
		body := items[0]
		if len(items) > 1 {
			body = "[" + strings.Join(items, ",") + "]"
		}
		return outcome{stdout: body + "\n", code: code}
	}
	return outcome{stdout: out.String(), stderr: errs.String(), code: code}
}

func mapOne(t *versification.Table, input string, from, to versification.System) (versification.Mapping, error) {
	r, err := versification.ParseReference(input)
	if err != nil {
		return versification.Mapping{}, err
	}
	return t.Map(r, from, to)
}

// describe is the text form of one mapping: a summary line, then a line per
// segment unless the mapping is exact.
func describe(m versification.Mapping) string {
	target := m.Target
	if target == "" {
		target = "(no equivalent)"
	}
	var flags []string
	if m.OneToMany {
		flags = append(flags, "one-to-many")
	}
	if m.ManyToOne {
		flags = append(flags, "many-to-one")
	}
	if m.Unmapped && m.Target != "" {
		flags = append(flags, "partly without equivalent")
	}
	if m.Uncertain {
		flags = append(flags, "uncertain")
	}
	var text strings.Builder
	text.WriteString(m.From + " " + m.Source + " -> " + m.To + " " + target)
	if len(flags) > 0 {
		text.WriteString("  [" + strings.Join(flags, ", ") + "]")
	}
	text.WriteString("\n")
	if m.Exact {
		return text.String()
	}
	for _, s := range m.Segments {
		if s.Kind == "same" && !s.Uncertain {
			continue
		}
		dst := "-"
		if s.Target != nil {
			dst = *s.Target
		}
		note := ""
		if s.Note != "" {
			note = ": " + s.Note
		}
		text.WriteString("  " + s.Source + " -> " + dst + "  " + s.Kind + note + "\n")
	}
	return text.String()
}
