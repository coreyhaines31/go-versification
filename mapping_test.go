package versification_test

import (
	"strings"
	"testing"

	v "github.com/coreyhaines31/go-versification"
)

func mapped(t *testing.T, input, from, to string) v.Mapping {
	t.Helper()
	m, err := tryMap(input, from, to)
	if err != nil {
		t.Fatalf("map %q %s -> %s: %v", input, from, to, err)
	}
	return m
}

func tryMap(input, from, to string) (v.Mapping, error) {
	f, err := v.ParseSystem(from)
	if err != nil {
		return v.Mapping{}, err
	}
	g, err := v.ParseSystem(to)
	if err != nil {
		return v.Mapping{}, err
	}
	return v.MapReference(input, f, g)
}

// target returns the mapping's target summary, or "error CODE".
func target(input, from, to string) string {
	m, err := tryMap(input, from, to)
	if err != nil {
		return "error " + codeOf(err)
	}
	return m.Target
}

type targetCase struct{ in, from, to, want string }

func checkTargets(t *testing.T, cases []targetCase) {
	t.Helper()
	for _, c := range cases {
		if got := target(c.in, c.from, c.to); got != c.want {
			t.Errorf("%s %q -> %s = %q, want %q", c.from, c.in, c.to, got, c.want)
		}
	}
}

func book(t *testing.T, osis string) v.Book {
	t.Helper()
	b, ok := v.BookFromOSIS(osis)
	if !ok {
		t.Fatalf("no book %s", osis)
	}
	return b
}

func system(t *testing.T, name string) v.System {
	t.Helper()
	s, err := v.ParseSystem(name)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

type countCase struct {
	system, osis string
	chapter      int
	want         int
}

func checkVerseCounts(t *testing.T, cases []countCase) {
	t.Helper()
	tab := v.NewTable()
	for _, c := range cases {
		if got := tab.VerseCount(system(t, c.system), book(t, c.osis), c.chapter); got != c.want {
			t.Errorf("%s %s %d has %d verses, want %d", c.system, c.osis, c.chapter, got, c.want)
		}
	}
}

func checkChapterCount(t *testing.T, sys, osis string, want int) {
	t.Helper()
	if got := v.NewTable().ChapterCount(system(t, sys), book(t, osis)); got != want {
		t.Errorf("%s %s has %d chapters, want %d", sys, osis, got, want)
	}
}

func TestPsalmSuperscriptions(t *testing.T) {
	checkTargets(t, []targetCase{
		{"Ps 51:1", "eng", "hebrew", "Ps 51:3"},
		{"Psalm 51:1-3", "eng", "hebrew", "Ps 51:3-5"},
		{"Ps 3:1", "eng", "hebrew", "Ps 3:2"},
		{"Ps 60:12", "eng", "hebrew", "Ps 60:14"},
		{"Ps 23:1", "eng", "hebrew", "Ps 23:1"},
		{"Ps 51", "eng", "hebrew", "Ps 51:3-21"},
		{"Ps 51:3", "hebrew", "eng", "Ps 51:1"},
	})
	m := mapped(t, "Ps 51:3", "eng", "org")
	if !m.Exact || m.Segments[0].Kind != "moved" {
		t.Errorf("eng Ps 51:3 -> org: exact %v, kind %s; want exact moved", m.Exact, m.Segments[0].Kind)
	}
}

func TestHebrewSuperscriptionHasNoEnglishVerse(t *testing.T) {
	m := mapped(t, "Ps 51:1-3", "hebrew", "eng")
	if m.Target != "Ps 51:1" || !m.Unmapped || m.Exact || len(m.Segments) != 2 {
		t.Fatalf("got %+v", m)
	}
	s0, s1 := m.Segments[0], m.Segments[1]
	if s0.Source != "51:1-2" || s0.Kind != "none" || s0.Target != nil || s0.TargetStart != nil {
		t.Errorf("first segment %+v", s0)
	}
	if s1.Source != "51:3" || s1.Target == nil || *s1.Target != "51:1" {
		t.Errorf("second segment %+v", s1)
	}
}

func TestPsalm13(t *testing.T) {
	checkTargets(t, []targetCase{{"Ps 13:1", "eng", "hebrew", "Ps 13:2"}})
	joined := mapped(t, "Ps 13:5-6", "eng", "hebrew")
	if joined.Target != "Ps 13:6" || !joined.ManyToOne || joined.OneToMany || len(joined.Segments) != 1 || joined.Segments[0].Kind != "partial" {
		t.Errorf("eng Ps 13:5-6 -> hebrew: %+v", joined)
	}
	split := mapped(t, "Ps 13:6", "hebrew", "eng")
	if split.Target != "Ps 13:5-6" || !split.OneToMany {
		t.Errorf("hebrew Ps 13:6 -> eng: %+v", split)
	}
	if len(split.Segments) != 1 || split.Segments[0].Source != "13:6" || *split.Segments[0].Target != "13:5-6" {
		t.Errorf("hebrew Ps 13:6 -> eng segments: %+v", split.Segments)
	}
}

func TestJoel(t *testing.T) {
	checkTargets(t, []targetCase{
		{"Joel 2:28-32", "eng", "hebrew", "Joel 3"},
		{"Joel 3:1-5", "hebrew", "eng", "Joel 2:28-32"},
		{"Joel 3", "eng", "hebrew", "Joel 4"},
		{"Joel 3:1", "eng", "hebrew", "Joel 4:1"},
		{"Joel 4:21", "hebrew", "eng", "Joel 3:21"},
		{"Joel 2:27", "eng", "hebrew", "Joel 2:27"},
		{"Joel 2:20-32", "eng", "hebrew", "Joel 2:20-27; 3"},
		{"Joel 2:30-3:2", "eng", "hebrew", "Joel 3:3-5; 4:1-2"},
		{"Joel 2-3", "eng", "hebrew", "Joel 2-4"},
	})
	checkChapterCount(t, "hebrew", "Joel", 4)
	checkVerseCounts(t, []countCase{{"hebrew", "Joel", 2, 27}, {"hebrew", "Joel", 3, 5}})
	if m := mapped(t, "Joel 2-3", "eng", "hebrew"); m.Source != "Joel 2-3" {
		t.Errorf("source of a chapter range = %q, want Joel 2-3", m.Source)
	}
	if m := mapped(t, "Joel 2:28-3:21", "eng", "hebrew"); m.Source != "Joel 2:28-3:21" {
		t.Errorf("source of a verse range = %q, want Joel 2:28-3:21", m.Source)
	}
}

func TestMalachi(t *testing.T) {
	checkTargets(t, []targetCase{
		{"Mal 4:1", "eng", "hebrew", "Mal 3:19"},
		{"Mal 4", "eng", "hebrew", "Mal 3:19-24"},
		{"Mal 3:19-24", "hebrew", "eng", "Mal 4"},
		{"Mal 3:18", "hebrew", "eng", "Mal 3:18"},
		{"Mal 4:1", "hebrew", "eng", "error bad_reference"},
	})
	checkChapterCount(t, "hebrew", "Mal", 3)
	checkVerseCounts(t, []countCase{{"hebrew", "Mal", 3, 24}})
}

func TestChapterBreaks(t *testing.T) {
	checkTargets(t, []targetCase{
		{"1 Sam 23:29", "eng", "hebrew", "1 Sam 24:1"},
		{"1 Sam 24:1", "eng", "hebrew", "1 Sam 24:2"},
		{"Gen 31:55", "eng", "hebrew", "Gen 32:1"},
		{"Exod 8:1", "eng", "hebrew", "Exod 7:26"},
		{"Exod 22:1", "eng", "hebrew", "Exod 21:37"},
		{"Lev 6:8", "eng", "hebrew", "Lev 6:1"},
		{"Num 16:36", "eng", "hebrew", "Num 17:1"},
		{"Deut 29:1", "eng", "hebrew", "Deut 28:69"},
		{"1 Kgs 4:21", "eng", "hebrew", "1 Kgs 5:1"},
		{"1 Chr 6:16", "eng", "hebrew", "1 Chr 6:1"},
		{"Job 41:1", "eng", "hebrew", "Job 40:25"},
		{"Eccl 5:1", "eng", "hebrew", "Eccl 4:17"},
		{"Song 6:13", "eng", "hebrew", "Song 7:1"},
		{"Isa 9:2", "eng", "hebrew", "Isa 9:1"},
		{"Dan 4:1", "eng", "hebrew", "Dan 3:31"},
		{"Hos 11:12", "eng", "hebrew", "Hos 12:1"},
		{"Jonah 1:17", "eng", "hebrew", "Jonah 2:1"},
		{"Nah 1:15", "eng", "hebrew", "Nah 2:1"},
		{"Zech 2:1", "eng", "hebrew", "Zech 2:5"},
		{"Zech 2:5", "hebrew", "eng", "Zech 2:1"},
	})
}

func TestHebrewChapterLengths(t *testing.T) {
	checkVerseCounts(t, []countCase{
		{"hebrew", "Gen", 32, 33},
		{"hebrew", "Exod", 7, 29},
		{"hebrew", "Exod", 21, 37},
		{"hebrew", "Lev", 5, 26},
		{"hebrew", "Num", 17, 28},
		{"hebrew", "Neh", 7, 72},
		{"hebrew", "1Kgs", 22, 54},
		{"hebrew", "1Chr", 6, 66},
		{"hebrew", "Dan", 3, 33},
		{"hebrew", "Ps", 3, 9},
		{"hebrew", "Ps", 13, 6},
		{"hebrew", "Ps", 18, 51},
		{"hebrew", "Ps", 119, 176},
		{"eng", "Ps", 119, 176},
	})
}

func TestSplitVerses(t *testing.T) {
	m := mapped(t, "1 Sam 20:42", "eng", "hebrew")
	if m.Target != "1 Sam 20:42; 21:1" || !m.OneToMany || m.Exact {
		t.Errorf("eng 1 Sam 20:42 -> hebrew: %+v", m)
	}
	checkTargets(t, []targetCase{
		{"Num 26:1", "eng", "hebrew", "Num 25:19; 26:1"},
		{"Isa 64:1", "eng", "hebrew", "Isa 63:19"},
		{"Isa 63:19", "hebrew", "eng", "Isa 63:19; 64:1"},
	})
}

func TestMissingHebrewVerse(t *testing.T) {
	m := mapped(t, "Neh 7:68", "eng", "hebrew")
	if !m.Unmapped || !m.Uncertain || m.Target != "" {
		t.Errorf("eng Neh 7:68 -> hebrew: %+v", m)
	}
	checkTargets(t, []targetCase{{"Neh 7:69", "eng", "hebrew", "Neh 7:68"}})
}

func TestSeptuagintPsalms(t *testing.T) {
	checkTargets(t, []targetCase{
		{"Ps 51:1", "eng", "lxx", "Ps 50:3"},
		{"Ps 23:1", "eng", "lxx", "Ps 22:1"},
		{"Ps 10:1", "eng", "lxx", "Ps 9:22"},
		{"Ps 115:1", "eng", "lxx", "Ps 113:9"},
		{"Ps 116:10", "eng", "lxx", "Ps 115:1"},
		{"Ps 147:12", "eng", "lxx", "Ps 147:1"},
		{"Ps 148:1", "eng", "lxx", "Ps 148:1"},
		{"Ps 9:22", "lxx", "hebrew", "Ps 10:1"},
		{"Ps 9", "lxx", "eng", "Ps 9-10"},
	})
	if m := mapped(t, "Ps 151:1", "lxx", "eng"); !m.Unmapped {
		t.Errorf("lxx Ps 151:1 -> eng should be unmapped: %+v", m)
	}
	checkChapterCount(t, "lxx", "Ps", 151)
	checkVerseCounts(t, []countCase{{"lxx", "Ps", 9, 39}, {"lxx", "Ps", 113, 26}, {"lxx", "Ps", 147, 9}})
}

func TestDanielAdditions(t *testing.T) {
	checkTargets(t, []targetCase{
		{"Dan 3:24", "eng", "lxx", "Dan 3:91"},
		{"Dan 4:1", "eng", "lxx", "Dan 3:98"},
		{"Dan 3:24", "eng", "vulgate", "Dan 3:91"},
		{"Dan 4:1-3", "eng", "vulgate", "Dan 3:98-100"},
		{"Dan 4:4", "eng", "vulgate", "Dan 4:1"},
	})
	for _, in := range []string{"Dan 3:50", "Dan 13:1"} {
		if m := mapped(t, in, "vulgate", "eng"); !m.Unmapped {
			t.Errorf("vulgate %s -> eng should be unmapped", in)
		}
	}
	checkChapterCount(t, "vulgate", "Dan", 14)
	checkVerseCounts(t, []countCase{{"vulgate", "Dan", 3, 100}})
}

func TestVulgate(t *testing.T) {
	checkTargets(t, []targetCase{
		{"Joel 2:28", "eng", "vulgate", "Joel 2:28"},
		{"Joel 3:1", "hebrew", "vulgate", "Joel 2:28"},
		{"Mal 4:1", "eng", "vulgate", "Mal 4:1"},
		{"Mal 3:19", "hebrew", "vulgate", "Mal 4:1"},
		{"Ps 51:1", "eng", "vulgate", "Ps 50:3"},
		{"Ps 50:3", "vulgate", "lxx", "Ps 50:3"},
		{"Jonah 1:17", "eng", "vulgate", "Jonah 2:1"},
		{"Rev 13:1", "eng", "vulgate", "Rev 12:18; 13:1"},
		{"Ps 151:1", "lxx", "vulgate", ""},
	})
	checkChapterCount(t, "vulgate", "Ps", 150)
}

func TestByzantineRomans(t *testing.T) {
	checkTargets(t, []targetCase{
		{"Rom 16:25-27", "eng", "byz", "Rom 14:24-26"},
		{"Rom 14:24", "byz", "eng", "Rom 16:25"},
		{"Rom 16:24", "eng", "byz", "Rom 16:24"},
		{"Rom 16:25", "byz", "eng", "error bad_reference"},
	})
	checkVerseCounts(t, []countCase{{"byz", "Rom", 14, 26}, {"byz", "Rom", 16, 24}})
}

func TestNotFullyEncodedIsUncertain(t *testing.T) {
	m := mapped(t, "Jer 30:1", "eng", "lxx")
	if !m.Uncertain || m.Exact || !strings.Contains(m.Segments[0].Note, "Jeremiah") {
		t.Errorf("eng Jer 30:1 -> lxx: %+v", m)
	}
	if m := mapped(t, "Gen 1:1", "eng", "lxx"); m.Uncertain {
		t.Errorf("eng Gen 1:1 -> lxx should be certain: %+v", m)
	}
}

func TestRefusals(t *testing.T) {
	checkTargets(t, []targetCase{
		// Systems that do not number a book.
		{"John 3:16", "eng", "hebrew", "error not_in_system"},
		{"Gen 1:1", "eng", "byz", "error not_in_system"},
		{"Gen 1:1", "byz", "eng", "error not_in_system"},
		{"John 3:16", "eng", "vulgate", "John 3:16"},
		// Unknown books, unknown systems and missing verses.
		{"Hezekiah 1:1", "eng", "hebrew", "error unknown_book"},
		{"Ps 51:1", "eng", "klingon", "error unknown_system"},
		{"Ps 51:20", "eng", "hebrew", "error bad_reference"},
		{"Ps 151:1", "eng", "lxx", "error bad_reference"},
		{"Joel 4:1", "eng", "hebrew", "error bad_reference"},
		{"Joel 2:28", "hebrew", "eng", "error bad_reference"},
		{"Ps 51:1-30", "eng", "hebrew", "error bad_reference"},
		{"Ps", "eng", "hebrew", "error bad_reference"},
	})
	for _, c := range []struct{ in, from, to, want string }{
		{"John 3:16", "eng", "hebrew", "John is not numbered in the hebrew system"},
		{"Ps 51:20", "eng", "hebrew", `bad reference "Ps 51:20": Psalms 51 has 19 verses in eng`},
		{"Joel 4:1", "eng", "hebrew", `bad reference "Joel 4": Joel has 3 chapters in eng`},
		{"Ps 1:1", "eng", "klingon", `unknown system "klingon" (try eng, hebrew, lxx, vulgate or byz)`},
	} {
		_, err := tryMap(c.in, c.from, c.to)
		if err == nil || err.Error() != c.want {
			t.Errorf("%s %q -> %s error = %v, want %s", c.from, c.in, c.to, err, c.want)
		}
	}
}

func TestParseSystem(t *testing.T) {
	for in, want := range map[string]v.System{
		"eng": v.Eng, "English": v.Eng, " KJV ": v.Eng, "org": v.Hebrew, "MT": v.Hebrew,
		"LXX": v.Lxx, "septuagint": v.Lxx, "la": v.Vulgate, "rp": v.Byz,
	} {
		if got, err := v.ParseSystem(in); err != nil || got != want {
			t.Errorf("ParseSystem(%q) = %v, %v; want %v", in, got, err, want)
		}
	}
}
