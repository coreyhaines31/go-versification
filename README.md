# go-versification

A Go library and command-line tool that maps Bible references between versification systems: English, Hebrew (Masoretic), Greek (Septuagint and Byzantine) and Latin (Vulgate). English Psalm 51:1 is Hebrew Psalm 51:3 and Greek and Latin Psalm 50:3; English Joel 2:28-32 is Hebrew Joel 3:1-5. This tool tells you which.

This is the Go version of [blood-versification](https://github.com/coreyhaines31/blood-versification), with the same rules, command, output and exit codes. There is also a Rust version, [rust-versification](https://github.com/coreyhaines31/rust-versification).

It works with references only. It contains no Bible text, and it does not fetch, display, search or redistribute any. It does not call any Bible API or network service, and it has no accounts, analytics or telemetry. Everything runs locally from rules and counts compiled into the library.

## What it does

- Parses references such as `Ps 51:1`, `Psalm 51:1-3`, `Joel 2:28-32`, `Joel 2:28-3:5`, `1 Sam 23:29`, `I Samuel 23:29`, `Mal 4` and `Jude 3`, with common names and abbreviations for all 66 books.
- Maps a verse, a verse range, a cross-chapter range or whole chapters from one system to another, in either direction.
- Reports when a verse splits into several (one-to-many), when several verses share one (many-to-one), when a verse has no equivalent (such as a Hebrew Psalm superscription), and when a mapping is uncertain.
- Lists the known numbering differences for a book.
- Prints text or JSON.

## Systems

| ID | Also accepted | What it is | Defined against |
|---|---|---|---|
| `eng` | `english`, `kjv`, `en` | The common Protestant English numbering (KJV and most modern English Bibles). Chapter and verse counts come from the KJV. | (base) |
| `hebrew` | `org`, `heb`, `masoretic`, `mt`, `bhs` | The Hebrew Masoretic Text as numbered in BHS. Old Testament only. | `eng` |
| `lxx` | `septuagint`, `greek`, `rahlfs`, `gr` | The Greek Septuagint as numbered in Rahlfs-Hanhart. Old Testament only (the 66-book canon; deuterocanonical books are not covered). | `hebrew` |
| `vulgate` | `vul`, `vulg`, `latin`, `la` | The Latin Vulgate (Clementine and Stuttgart numbering). | `lxx` for Psalms, `eng` elsewhere |
| `byz` | `byzantine`, `majority`, `rp` | The Byzantine (Majority) Greek New Testament, Robinson-Pierpont. New Testament only. | `eng` |

Each system is described by its differences from the system in the last column. A verse that no rule moves keeps its number. To map between two systems, the library walks up from the source to the nearest system both share and back down to the target, so `hebrew` to `vulgate` goes through `eng`, and `lxx` to `vulgate` in Psalms is direct.

## Differences covered in v1

**English and Hebrew** (the most complete set):

- Psalm superscriptions. Hebrew counts a Psalm's title as verse 1 in Psalms 3-9, 12, 18-22, 30-31, 34, 36, 38-42, 44-49, 53, 55-59, 61-65, 67-70, 75-77, 80-81, 83-85, 88-89, 92, 102, 108, 140 and 142 (Hebrew = English + 1), and as verses 1-2 in Psalms 51, 52, 54 and 60 (Hebrew = English + 2). Psalm 13 also has a one-verse title, and its English 13:5 and 13:6 are both Hebrew 13:6. The Hebrew title verses have no English verse.
- Chapter breaks: Gen 31:55-32:32; Exod 8:1-32, 22:1-31; Lev 6:1-30; Num 16:36-17:13, 29:40-30:16; Deut 12:32-13:18, 22:30-23:25, 29:1-29; 1 Sam 21:1-15, 23:29-24:22; 2 Sam 18:33-19:43; 1 Kgs 4:21-5:18; 2 Kgs 11:21-12:21; 1 Chr 6:1-81; 2 Chr 2:1-18, 14:1-15; Neh 4:1-23, 9:38-10:39; Job 41:1-34; Eccl 5:1-20; Song 6:13-7:13; Isa 9:1-21, 64:2-12; Jer 9:1-26; Ezek 20:45-21:32; Dan 4:1-37, 5:31-6:28; Hos 1:10-2:23, 11:12-12:14, 13:16-14:9; Joel 2:28-3:21 (Hebrew Joel has four chapters); Jonah 1:17-2:10; Mic 5:1-15; Nah 1:15-2:13; Zech 1:18-2:13; Mal 4:1-6 (Hebrew Malachi has three chapters: English 4 is Hebrew 3:19-24).
- Split verses (one-to-many): English Num 26:1 is Hebrew 25:19 and 26:1; 1 Sam 20:42 is Hebrew 20:42 and 21:1; 1 Kgs 22:43 is Hebrew 22:43 and 22:44; 1 Chr 12:4 is Hebrew 12:4 and 12:5; Hebrew Isa 63:19 is English 63:19 and 64:1.
- A missing verse: English Neh 7:68 is absent from most Hebrew manuscripts (marked uncertain).

**Septuagint** (against Hebrew):

- Psalms: Hebrew 9-10 are Greek 9 (10:1-18 is 9:22-39); Hebrew 11-113 are 10-112; 114-115 are 113 (115:1-18 is 113:9-26); 116 is 114 (116:1-9) and 115 (116:10-19); 117-146 are 116-145; 147 is 146 (147:1-11) and 147 (147:12-20); Psalm 151 has no Hebrew or English equivalent. Verse numbers inside a Psalm follow the Hebrew, superscriptions included.
- Daniel 3: the Greek additions (Prayer of Azariah, Song of the Three Young Men) are 3:24-90, so Hebrew 3:24-33 is Greek 3:91-100.
- Malachi 3:22-24: the Septuagint puts the verse about the law of Moses (Hebrew 3:22) after the two Elijah verses (marked uncertain).

**Vulgate** (against English, or the Septuagint in Psalms):

- Psalms: the Greek chapter numbers above, with Hebrew-style verse numbers (English Ps 51:1 is Vulgate 50:3). No Psalm 151.
- Daniel: the additions at 3:24-90; English 3:24-30 is 3:91-97, English 4:1-3 is 3:98-100 and English 4:4-37 is 4:1-34; Susanna (chapter 13) and Bel and the Dragon (chapter 14) have no English equivalent.
- Hosea 13:16-14:9 and Jonah 1:17-2:10 follow the Hebrew chapter breaks. Joel and Malachi follow the English.
- 2 Cor 13:12-14 (English 13:12-13 is Vulgate 13:12, 13:14 is 13:13), 3 John 14 (Vulgate 14 and 15) and Rev 13:1 (its first sentence is Vulgate 12:18).

**Byzantine Greek New Testament** (against English):

- Romans 16:25-27, the closing doxology, is 14:24-26.

## Limits of v1

- **Uncovered differences are assumed away, and flagged where known.** Where no rule applies, a verse keeps its parent system's number. For books known to differ in ways v1 does not encode, results are marked uncertain with a note: Septuagint Exodus 35-40, 3 Kingdoms (1 Kings), Ezra-Nehemiah (2 Esdras), Esther, Job, Proverbs 24-31, Jeremiah 25-51 and Daniel 4-6; Vulgate 1 Samuel, 1 Kings, Nehemiah, Esther, Job, Ecclesiastes, Song of Songs and Hosea. `versify --list-differences BOOK` shows these as `not fully encoded`.
- Only the 66-book Protestant canon is supported. Deuterocanonical books (Tobit, Sirach, 1 Maccabees, ...) are unknown books, even in `lxx` and `vulgate`.
- Partial verses (`Ps 51:1a`), lists (`Ps 51:1,3`) and several books in one reference are not parsed. Pass several references as separate arguments.
- Verse splits are reported as "partial" without saying which words fall where.
- Small edition-to-edition differences inside the named systems (for example between printings of the Vulgate, or the Old Greek and Theodotion texts of Daniel) are not modeled.
- `lxx` follows the Hebrew everywhere it is not listed above, and `vulgate` follows the English. That is the common case but not a guarantee.

## Build

You need Go 1.24 or newer. There are no third-party dependencies: the library and the command use only the Go standard library.

```sh
go build ./...
go test -race ./...
go build -o versify ./cmd/versify   # builds the CLI
sh tools/smoke.sh ./versify
```

Or install the command:

```sh
go install github.com/coreyhaines31/go-versification/cmd/versify@latest
```

## Command line

```console
$ versify --from eng --to hebrew "Ps 51:1"
eng Ps 51:1 -> hebrew Ps 51:3

$ versify --from hebrew --to eng "Joel 3:1-5"
hebrew Joel 3:1-5 -> eng Joel 2:28-32

$ versify --from eng --to hebrew "Joel 2:20-32" "Mal 4" "1 Sam 23:29"
eng Joel 2:20-32 -> hebrew Joel 2:20-27; 3
eng Mal 4 -> hebrew Mal 3:19-24
eng 1 Sam 23:29 -> hebrew 1 Sam 24:1

$ versify --from hebrew --to eng "Ps 51:1-3"
hebrew Ps 51:1-3 -> eng Ps 51:1  [partly without equivalent]
  51:1-2 -> -  none: superscription (title); English prints it as an unnumbered heading
  51:3 -> 51:1  moved: Hebrew numbers the superscription as verses 1-2; English prints it as an unnumbered heading

$ versify --from eng --to hebrew "1 Sam 20:42"
eng 1 Sam 20:42 -> hebrew 1 Sam 20:42; 21:1  [one-to-many]
  20:42 -> 20:42  partial: English 20:42 is split: its first half is Hebrew 20:42
  20:42 -> 21:1  partial: English 20:42 is split: its second half is Hebrew 21:1

$ versify --from eng --to lxx "Ps 23"
eng Ps 23 -> lxx Ps 22

$ versify --list-differences Ps
Psalms: 138 known numbering differences
hebrew Ps 3:1: no eng equivalent
    superscription (title); English prints it as an unnumbered heading
eng Ps 3:1-8 = hebrew Ps 3:2-9
    Hebrew numbers the superscription as verse 1; English prints it as an unnumbered heading
...
```

Options:

- `--from SYSTEM`: the system the references are numbered in (default `eng`).
- `--to SYSTEM`: the system to map to (required when mapping).
- `--list-differences BOOK`: list the known differences for a book. Add `--from` or `--to` to keep only those involving that system.
- `--list-systems`: list the systems and their aliases.
- `--json`: print JSON instead of text.
- `-h`, `--help` and `-V`, `--version`.

Options may come before or after the references, a value may be joined with `=` (`--to=hebrew`), and `--` ends the options. A whole chapter in the output is written as its number (`Joel 3`), and several ranges are separated by `; `.

Exit status: `0` on success (including a mapping whose answer is "no equivalent"), `1` when a reference, book or system cannot be read or mapped, and `2` for a usage error.

### JSON

One reference prints one object; several print an array, with an `{"error": ...}` object in place of any reference that failed.

```console
$ versify --from eng --to hebrew --json "Ps 51:1"
{"from":"eng","to":"hebrew","book":"Ps","source":"Ps 51:1","target":"Ps 51:3","exact":true,"one_to_many":false,"many_to_one":false,"uncertain":false,"unmapped":false,"segments":[{"source":"51:1","target":"51:3","source_start":{"chapter":51,"verse":1},"source_end":{"chapter":51,"verse":1},"target_start":{"chapter":51,"verse":3},"target_end":{"chapter":51,"verse":3},"kind":"moved","uncertain":false,"note":"Hebrew numbers the superscription as verses 1-2; English prints it as an unnumbered heading"}]}

$ versify --to hebrew --json "Hezekiah 1:1"
{"error":{"code":"unknown_book","message":"unknown book \"Hezekiah\"","input":"Hezekiah 1:1"}}
```

Segment `kind` is `same` (number unchanged), `moved` (verse for verse, new number), `partial` (a split or joined verse) or `none` (no equivalent; `target` is `null`). Error codes are `unknown_book`, `ambiguous_book`, `bad_reference`, `unknown_system` and `not_in_system`.

## Library

```sh
go get github.com/coreyhaines31/go-versification
```

```go
package main

import (
	"fmt"
	"log"

	"github.com/coreyhaines31/go-versification"
)

func main() {
	// Where English Malachi 4:1 falls in the Hebrew numbering.
	m, err := versification.MapReference("Mal 4:1", versification.Eng, versification.Hebrew)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(m.Target) // Mal 3:19
}
```

Main entry points (package `versification`):

- `ParseReference(input) (Reference, error)` and `ParseBook(input) (Book, error)`.
- `ParseSystem(name)`, `Systems()`, and on a `System`: `ID()`, `Aliases()`, `Title()`, `Covers(book)`.
- `MapReference(input, from, to) (Mapping, error)`: parse and map in one call.
- `NewTable()` builds the rule table once; reuse it for many lookups (it is safe for concurrent use):
  - `t.Map(reference, from, to) (Mapping, error)`
  - `t.MapVerse(book, loc, from, to) []Hit` for a single verse
  - `t.Differences(book) []Difference`
  - `t.Exists(system, book, loc)`, `t.VerseCount(system, book, chapter)`, `t.ChapterCount(system, book)`
- `Mapping`, `Segment`, `Difference` and `Loc` have JSON tags, so `json.Marshal(m)` gives the CLI's JSON.
- Errors are `*versification.Error`; its `Code` field (`ErrUnknownBook`, `ErrBadReference`, ...) is the stable code and `Error()` the message.

## Data and license

The code is MIT licensed; see [LICENSE](LICENSE). Copyright (c) 2026 Corey Haines.

There is no Bible text in this repository. The bundled data is listed in [data/NOTICE.md](data/NOTICE.md):

- **Versification rules** (`rules.go`) were written by hand for blood-versification from well-known, published numbering differences, and carried over table for table. No third-party mapping dataset was copied. MIT licensed.
- **English chapter and verse counts** (`data/eng_counts.blood`, 1,189 chapters and 31,102 verses) were computed by `tools/gen_eng_counts.py` from the public-domain King James Version (1769 text) in eBible.org's `eng-kjv2006` USFM edition. Only the chapter and verse markers were read; no text was kept. The file is byte for byte the Blood repository's data file. It is embedded in the library with `go:embed`, so the CLI needs no data files at runtime, and a test checks that the file still matches the Blood file's SHA-256.

## Development

- `go test -race ./...` runs every test, including exhaustive round trips: every verse in each system is mapped to the others and back.
- `sh tools/smoke.sh ./versify` checks the built CLI's answers and exit codes.
- To regenerate the English counts, follow the steps at the top of `tools/gen_eng_counts.py`. It writes the same file format as the Blood repository.
- CI (`.github/workflows/ci.yml`) runs `gofmt`, `go vet`, `go test -race`, `go build` and the smoke test.

## Related

[Scholion Bible](https://scholionbible.com) is a free study Bible.

## Other Go church libraries

- [go-cross-references](https://github.com/coreyhaines31/go-cross-references): looks up public-domain Treasury of Scripture Knowledge cross references for a verse
- [go-strongs](https://github.com/coreyhaines31/go-strongs): looks up public-domain Strong's Hebrew and Greek dictionary entries by number
- [go-lectionary](https://github.com/coreyhaines31/go-lectionary): returns the appointed readings for a date from the 1871 revision of the 1662 Book of Common Prayer Table of Lessons, as references
- [go-liturgical-calendar](https://github.com/coreyhaines31/go-liturgical-calendar): computes Western church-year dates and seasons for a given year
