package versification_test

import (
	"slices"
	"testing"

	v "github.com/coreyhaines31/go-versification"
)

func differencesOf(t *testing.T, osis string) []v.Difference {
	t.Helper()
	b, ok := v.BookFromOSIS(osis)
	if !ok {
		t.Fatalf("no book %s", osis)
	}
	return v.NewTable().Differences(b)
}

func orDash(s *string) string {
	if s == nil {
		return "-"
	}
	return *s
}

func line(d v.Difference) string {
	return d.Kind + ": " + d.From + " " + orDash(d.Source) + " | " + d.To + " " + orDash(d.Target)
}

func TestDifferencesJoel(t *testing.T) {
	ds := differencesOf(t, "Joel")
	if len(ds) != 2 {
		t.Fatalf("Joel has %d differences, want 2", len(ds))
	}
	if got, want := line(ds[0]), "moved: eng Joel 2:28-32 | hebrew Joel 3:1-5"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
	if got, want := line(ds[1]), "moved: eng Joel 3:1-21 | hebrew Joel 4:1-21"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestDifferencesPsalms(t *testing.T) {
	var lines []string
	for _, d := range differencesOf(t, "Ps") {
		lines = append(lines, line(d))
	}
	for _, want := range []string{
		"extra: eng - | hebrew Ps 51:1-2",
		"moved: eng Ps 51:1-19 | hebrew Ps 51:3-21",
		"partial: eng Ps 13:5-6 | hebrew Ps 13:6",
		"moved: hebrew Ps 11-113 | lxx Ps 10-112",
		"moved: hebrew Ps 10:1-18 | lxx Ps 9:22-39",
		"absent: lxx Ps 151:1-7 | vulgate -",
	} {
		if !slices.Contains(lines, want) {
			t.Errorf("Psalms differences lack %q", want)
		}
	}
	// 62 superscription Psalms, two rules each, plus Psalm 13's three, ten
	// Septuagint rules and one Vulgate rule.
	if want := 62*2 + 3 + 10 + 1; len(lines) != want {
		t.Errorf("Psalms has %d differences, want %d", len(lines), want)
	}
}

func TestDifferencesNotEncoded(t *testing.T) {
	ds := differencesOf(t, "Jer")
	var gaps []string
	for _, d := range ds {
		if d.Kind == "not_encoded" {
			gaps = append(gaps, d.To)
			if !d.Uncertain || d.Source != nil || d.Target != nil {
				t.Errorf("not_encoded difference %+v should be uncertain with no verses", d)
			}
		}
	}
	if !slices.Equal(gaps, []string{"lxx"}) || len(ds) != 3 {
		t.Errorf("Jeremiah: gaps %v in %d differences, want [lxx] in 3", gaps, len(ds))
	}
}

func TestDifferencesNone(t *testing.T) {
	for _, osis := range []string{"Ruth", "Mark"} {
		if ds := differencesOf(t, osis); len(ds) != 0 {
			t.Errorf("%s has %d differences, want 0", osis, len(ds))
		}
	}
}
