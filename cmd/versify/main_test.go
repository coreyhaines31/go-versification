package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestMapsAReferenceToText(t *testing.T) {
	o := runArgs([]string{"--from", "eng", "--to", "hebrew", "Ps 51:1"})
	if o.code != 0 || o.stdout != "eng Ps 51:1 -> hebrew Ps 51:3\n" || o.stderr != "" {
		t.Errorf("got %+v", o)
	}
}

func TestFromDefaultsToEngAndOrgMeansHebrew(t *testing.T) {
	o := runArgs([]string{"--to", "org", "Joel 2:28-32"})
	if o.stdout != "eng Joel 2:28-32 -> hebrew Joel 3\n" {
		t.Errorf("got %q", o.stdout)
	}
}

func TestMapsHebrewJoelBackToEnglish(t *testing.T) {
	o := runArgs([]string{"--from", "hebrew", "--to", "eng", "Joel 3:1-5"})
	if o.stdout != "hebrew Joel 3:1-5 -> eng Joel 2:28-32\n" {
		t.Errorf("got %q", o.stdout)
	}
}

func TestInexactMappingsExplainEachSegment(t *testing.T) {
	o := runArgs([]string{"--from", "eng", "--to", "hebrew", "1 Sam 20:42"})
	if o.code != 0 ||
		!strings.HasPrefix(o.stdout, "eng 1 Sam 20:42 -> hebrew 1 Sam 20:42; 21:1  [one-to-many]\n") ||
		!strings.Contains(o.stdout, "  20:42 -> 21:1  partial: ") {
		t.Errorf("got %+v", o)
	}
	o = runArgs([]string{"--from", "hebrew", "--to", "eng", "Ps 51:1-3"})
	want := "hebrew Ps 51:1-3 -> eng Ps 51:1  [partly without equivalent]\n" +
		"  51:1-2 -> -  none: superscription (title); English prints it as an unnumbered heading\n" +
		"  51:3 -> 51:1  moved: Hebrew numbers the superscription as verses 1-2; English prints it as an unnumbered heading\n"
	if o.stdout != want {
		t.Errorf("got %q, want %q", o.stdout, want)
	}
	o = runArgs([]string{"--to", "hebrew", "Neh 7:68"})
	want = "eng Neh 7:68 -> hebrew (no equivalent)  [uncertain]\n" +
		"  7:68 -> -  none: English 7:68 is absent from most Hebrew manuscripts\n"
	if o.code != 0 || o.stdout != want {
		t.Errorf("got %+v, want stdout %q", o, want)
	}
}

func TestSeveralReferencesInText(t *testing.T) {
	o := runArgs([]string{"--from", "eng", "--to", "hebrew", "Joel 2:20-32", "Mal 4", "1 Sam 23:29"})
	want := "eng Joel 2:20-32 -> hebrew Joel 2:20-27; 3\neng Mal 4 -> hebrew Mal 3:19-24\neng 1 Sam 23:29 -> hebrew 1 Sam 24:1\n"
	if o.code != 0 || o.stdout != want {
		t.Errorf("got %+v", o)
	}
	// Good references still print when another one fails.
	o = runArgs([]string{"--to", "hebrew", "Ps 51:1", "Hezekiah 3:1"})
	if o.code != 1 || o.stdout != "eng Ps 51:1 -> hebrew Ps 51:3\n" || o.stderr != "error: unknown book \"Hezekiah\"\n" {
		t.Errorf("got %+v", o)
	}
}

func TestJSONForOneReferenceIsAnObject(t *testing.T) {
	o := runArgs([]string{"--to", "hebrew", "--json", "Mal 4:1"})
	if o.code != 0 {
		t.Fatalf("got %+v", o)
	}
	var m struct {
		Target string `json:"target"`
		From   string `json:"from"`
		Exact  bool   `json:"exact"`
	}
	if err := json.Unmarshal([]byte(o.stdout), &m); err != nil {
		t.Fatal(err)
	}
	if m.Target != "Mal 3:19" || m.From != "eng" || !m.Exact {
		t.Errorf("got %+v", m)
	}
}

func TestJSONShape(t *testing.T) {
	o := runArgs([]string{"--from", "eng", "--to", "hebrew", "--json", "Ps 51:1"})
	want := `{"from":"eng","to":"hebrew","book":"Ps","source":"Ps 51:1","target":"Ps 51:3","exact":true,"one_to_many":false,"many_to_one":false,"uncertain":false,"unmapped":false,"segments":[{"source":"51:1","target":"51:3","source_start":{"chapter":51,"verse":1},"source_end":{"chapter":51,"verse":1},"target_start":{"chapter":51,"verse":3},"target_end":{"chapter":51,"verse":3},"kind":"moved","uncertain":false,"note":"Hebrew numbers the superscription as verses 1-2; English prints it as an unnumbered heading"}]}` + "\n"
	if o.stdout != want {
		t.Errorf("got  %s\nwant %s", o.stdout, want)
	}
	o = runArgs([]string{"--from", "hebrew", "--to", "eng", "--json", "Ps 51:1"})
	if !strings.Contains(o.stdout, `"target":null,"source_start":{"chapter":51,"verse":1},"source_end":{"chapter":51,"verse":1},"target_start":null,"target_end":null,"kind":"none"`) {
		t.Errorf("a verse without equivalent should have null targets: %s", o.stdout)
	}
}

func TestJSONForSeveralReferencesIsAnArrayWithErrors(t *testing.T) {
	o := runArgs([]string{"--to", "hebrew", "--json", "Ps 51:1", "Hezekiah 3:1"})
	if o.code != 1 || !strings.HasPrefix(o.stdout, "[{") || o.stderr != "" ||
		!strings.Contains(o.stdout, `{"error":{"code":"unknown_book","message":"unknown book \"Hezekiah\"","input":"Hezekiah 3:1"}}`) {
		t.Errorf("got %+v", o)
	}
	o = runArgs([]string{"--to", "hebrew", "--json", "Hezekiah 1:1"})
	if o.code != 1 || o.stdout != `{"error":{"code":"unknown_book","message":"unknown book \"Hezekiah\"","input":"Hezekiah 1:1"}}`+"\n" {
		t.Errorf("got %+v", o)
	}
	o = runArgs([]string{"--to", "klingon", "--json", "Ps 1:1"})
	if o.code != 1 || !strings.Contains(o.stdout, `"code":"unknown_system"`) || !strings.Contains(o.stdout, `"input":"klingon"`) {
		t.Errorf("got %+v", o)
	}
}

func TestListsDifferences(t *testing.T) {
	o := runArgs([]string{"--list-differences", "Mal"})
	if o.code != 0 || !strings.HasPrefix(o.stdout, "Malachi: 3 known numbering differences\neng Mal 4:1-6 = hebrew Mal 3:19-24\n") {
		t.Errorf("got %+v", o)
	}
	if !strings.Contains(o.stdout, "hebrew Mal 3:22 = lxx Mal 3:24 (uncertain)\n    the Septuagint") {
		t.Errorf("uncertain differences should say so: %s", o.stdout)
	}
	o = runArgs([]string{"--list-differences", "Mal", "--to", "lxx"})
	if !strings.HasPrefix(o.stdout, "Malachi: 2 known numbering differences\n") {
		t.Errorf("got %q", o.stdout)
	}
	o = runArgs([]string{"--list-differences", "Ps"})
	for _, want := range []string{
		"Psalms: 138 known numbering differences\nhebrew Ps 3:1: no eng equivalent\n    superscription (title); English prints it as an unnumbered heading\neng Ps 3:1-8 = hebrew Ps 3:2-9\n",
		"eng Ps 13:5-6 ~ hebrew Ps 13:6 (partial)\n",
		"lxx Ps 151:1-7: no vulgate equivalent\n",
	} {
		if !strings.Contains(o.stdout, want) {
			t.Errorf("Psalms list lacks %q", want)
		}
	}
	o = runArgs([]string{"--list-differences", "Jer"})
	if !strings.Contains(o.stdout, "lxx: not fully encoded (uncertain)\n") {
		t.Errorf("got %q", o.stdout)
	}
	o = runArgs([]string{"--list-differences", "Jonah", "--from", "vulgate"})
	if !strings.HasPrefix(o.stdout, "Jonah: 2 known numbering differences\n") {
		t.Errorf("got %q", o.stdout)
	}
	o = runArgs([]string{"--list-differences", "Ruth"})
	if o.stdout != "Ruth: 0 known numbering differences\n" {
		t.Errorf("got %q", o.stdout)
	}
	o = runArgs([]string{"--list-differences", "Byz"})
	if o.code != 1 || o.stderr != "error: unknown book \"Byz\"\n" {
		t.Errorf("got %+v", o)
	}
}

func TestListDifferencesJSON(t *testing.T) {
	o := runArgs([]string{"--list-differences", "Joel", "--json"})
	want := `[{"book":"Joel","from":"eng","to":"hebrew","source":"Joel 2:28-32","target":"Joel 3:1-5","kind":"moved","uncertain":false,"note":"Hebrew makes English 2:28-32 its own chapter 3"},{"book":"Joel","from":"eng","to":"hebrew","source":"Joel 3:1-21","target":"Joel 4:1-21","kind":"moved","uncertain":false,"note":"Hebrew Joel has four chapters: English chapter 3 is Hebrew chapter 4"}]` + "\n"
	if o.code != 0 || o.stdout != want {
		t.Errorf("got %+v", o)
	}
	o = runArgs([]string{"--list-differences", "Ruth", "--json"})
	if o.stdout != "[]\n" {
		t.Errorf("got %q, want an empty array", o.stdout)
	}
	o = runArgs([]string{"--list-differences", "Mal", "--to", "klingon", "--json"})
	if o.code != 1 || !strings.Contains(o.stdout, `"code":"unknown_system"`) {
		t.Errorf("got %+v", o)
	}
}

func TestListsSystems(t *testing.T) {
	o := runArgs([]string{"--list-systems"})
	if o.code != 0 || !strings.HasPrefix(o.stdout, "eng\teng, english, kjv, en\tEnglish: ") || strings.Count(o.stdout, "\n") != 5 {
		t.Errorf("got %+v", o)
	}
	o = runArgs([]string{"--list-systems", "--json"})
	if !strings.HasPrefix(o.stdout, `[{"id":"eng","aliases":["eng","english","kjv","en"],"title":"English: `) {
		t.Errorf("got %q", o.stdout)
	}
}

func TestBadInputExits1(t *testing.T) {
	o := runArgs([]string{"--to", "hebrew", "Hezekiah 3:1"})
	if o.code != 1 || o.stdout != "" || o.stderr != "error: unknown book \"Hezekiah\"\n" {
		t.Errorf("got %+v", o)
	}
	for _, argv := range [][]string{
		{"--to", "hebrew", "Ps 51:99"},
		{"--to", "hebrew", "John 3:16"},
		{"--to", "klingon", "Ps 1:1"},
		{"--from", "klingon", "--to", "eng", "Ps 1:1"},
		{"--list-differences", "Jo"},
		{"--list-differences", "Ps", "--from", "klingon"},
	} {
		if o := runArgs(argv); o.code != 1 || o.stderr == "" {
			t.Errorf("versify %q = %+v, want exit 1 with a message", argv, o)
		}
	}
}

func TestUsageErrorsExit2(t *testing.T) {
	for _, argv := range [][]string{
		{},
		{"Ps 51:1"},
		{"--list-systems", "Ps 51:1"},
		{"--list-systems", "--list-differences", "Ps"},
		{"--no-such-flag"},
		{"-x"},
		{"--to"},
		{"--to", "--json", "Ps 51:1"},
		{"--json=yes", "--list-systems"},
		{"--to", "hebrew", "--to", "lxx", "Ps 51:1"},
	} {
		o := runArgs(argv)
		if o.code != 2 || o.stdout != "" || !strings.HasPrefix(o.stderr, "error: ") || !strings.HasSuffix(o.stderr, "For more information, try '--help'.\n") {
			t.Errorf("versify %q = %+v, want a usage error", argv, o)
		}
	}
	o := runArgs([]string{"Ps 51:1"})
	if o.stderr != "error: --to SYSTEM is required when mapping references\n\nFor more information, try '--help'.\n" {
		t.Errorf("got %q", o.stderr)
	}
	o = runArgs([]string{"--jsn"})
	if !strings.Contains(o.stderr, "tip: a similar argument exists: '--json'") {
		t.Errorf("got %q", o.stderr)
	}
}

func TestOptionForms(t *testing.T) {
	want := "eng Ps 51:1 -> hebrew Ps 51:3\n"
	for _, argv := range [][]string{
		{"--to=hebrew", "Ps 51:1"},
		{"Ps 51:1", "--to", "hebrew"},
		{"--to", "hebrew", "--", "Ps 51:1"},
	} {
		if o := runArgs(argv); o.code != 0 || o.stdout != want {
			t.Errorf("versify %q = %+v", argv, o)
		}
	}
}

func TestHelpAndVersion(t *testing.T) {
	for _, flag := range []string{"-h", "--help"} {
		o := runArgs([]string{flag})
		if o.code != 0 || !strings.Contains(o.stdout, "Usage: versify") || !strings.Contains(o.stdout, "--list-differences <BOOK>") {
			t.Errorf("versify %s = %+v", flag, o)
		}
	}
	for _, flag := range []string{"-V", "--version"} {
		if o := runArgs([]string{flag}); o.code != 0 || o.stdout != "versify 0.1.0\n" {
			t.Errorf("versify %s = %+v", flag, o)
		}
	}
}
