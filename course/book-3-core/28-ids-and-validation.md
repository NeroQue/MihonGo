# 28. IDs, validation and dates

**Time:** 45 min
**Builds on:** [Lesson 27 ,  Series and Chapter](27-series-and-chapter.md). You need: `Series`, `Chapter`, `SeriesID`, `ChapterID` and `Origin`.

## What you build

![28-ids-and-validation](../images/28-ids-and-validation.png)

Your series has a title, but no stable name. Rename the folder and the title changes, and a save that used the title as a key now points at nothing. An **ID** is a name that survives a rename, a restart and a move between machines.

A local series gets an ID from its absolute folder path. A **hash** is a fixed-length fingerprint of some text: the same text always gives the same fingerprint, and a different path gives a different one. You take a hash of the clean path, so `/books/Blue Hour/` and `/books/Blue Hour` give one ID, not two.

A remote series gets its ID from the source name and the source's own ID. The source already promises that combination is unique, so you do not invent a second scheme.

You also add **validation**: a small function that says no when a value cannot be saved. The app files are `internal/domain/domain.go` and its test, `internal/domain/domain_test.go`.

Without validation the store accepts a series with no title or a zero date, and the grid later shows a blank card nobody can find or delete. Validation is cheap at the door and expensive after the save.

## Type this

The lab builds two IDs and validates one record. `LocalSeriesID` cleans and hashes a folder path. `LocalChapterID` joins that hash to the archive name. `Validate` answers one question about a value.

Without a stable ID, a folder rename makes a second series and the save points at nothing.

`LocalSeriesID` cleans the path, hashes it, keeps the first eight bytes and writes them as hex. Eight bytes give 64 bits, which is enough for a personal library and short enough to read.

`LocalChapterID` does not hash. It joins the series ID and the archive name with `#`, after `filepath.ToSlash`, so a Windows path and a macOS path produce the same ID.

`Validate` returns `error`, and `main` compares the result with `nil` to print `true` or `false`. That comparison is the whole test: a nil error means the value is good.

```go
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"
)

type SeriesID string
type ChapterID string

type Series struct {
	ID      SeriesID
	Title   string
	AddedAt time.Time
}

type Chapter struct {
	ID        ChapterID
	SeriesID  SeriesID
	Number    string
	PageCount int
}

func LocalSeriesID(abs string) SeriesID {
	sum := sha256.Sum256([]byte(filepath.Clean(abs)))
	return SeriesID("local:" + hex.EncodeToString(sum[:8]))
}

func LocalChapterID(seriesID SeriesID, rel string) ChapterID {
	return ChapterID(string(seriesID) + "#" + filepath.ToSlash(filepath.Clean(rel)))
}

func (s Series) Validate() error {
	if strings.TrimSpace(s.Title) == "" {
		return errors.New("series: empty title")
	}
	if s.AddedAt.IsZero() {
		return errors.New("series: zero added date")
	}
	return nil
}

func (c Chapter) Validate() error {
	if c.SeriesID == "" {
		return errors.New("chapter: empty series ID")
	}
	if c.Number == "" {
		return errors.New("chapter: empty number")
	}
	if c.PageCount < 0 {
		return errors.New("chapter: negative page count")
	}
	return nil
}

func main() {
	when := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	s := Series{ID: LocalSeriesID("/books/Blue Hour"), Title: "Blue Hour", AddedAt: when}
	ch := Chapter{ID: LocalChapterID(s.ID, "Chapter 1.cbz"), SeriesID: s.ID, Number: "1", PageCount: 20}

	fmt.Println("series", s.ID)
	fmt.Println("chapter", ch.ID)
	fmt.Println("series valid:", s.Validate() == nil)
	fmt.Println("chapter valid:", ch.Validate() == nil)

	bad := Series{ID: "local:empty"}
	fmt.Println("empty title:", bad.Validate())
}
```

## Run this

```bash
go run main.go
```

## See this

```text
series local:98a9a5754534c411
chapter local:98a9a5754534c411#Chapter 1.cbz
series valid: true
chapter valid: true
empty title: series: empty title
```

Your hash can differ if your path differs. In the lab, use `/books/Blue Hour` exactly. The point is that one path always gives one ID.

## How it works

### Step 1: `filepath.Clean` before the hash

`Clean` drops a trailing slash, resolves `.` and `..`, and returns one spelling for one path. Without it, a reader who pastes the path with a slash at the end gets a second series with the same folder. That is a duplicate cover, and the fix is one function call.

On Windows the same function also fixes the drive letter case, so `C:\Books` and `c:\books` do not become two IDs.

### Step 2: eight bytes of SHA-256

`sha256.Sum256` returns 32 bytes. `sum[:8]` takes the first eight, and `hex.EncodeToString` writes them as 16 characters. The result is not secret and not reversible. It is a name, not a password.

Hash the cleaned, slash-normalised path and nothing else. Hash the absolute path with the user's home folder in it and the same book gets two IDs on two machines, so a synced library stops matching its own files.

### Step 3: the chapter ID keeps the archive name

`"#" + filepath.ToSlash(filepath.Clean(rel))` gives `local:98a9…411#Chapter 1.[cbz](../reference/glossary.md#cbz)`. The hash belongs to the series, so the chapter ID inherits it. Rename the archive and the ID changes, which is correct: it is a different chapter file.

Keep the name in the ID. A chapter numbered only by its position in the folder gets a new ID when one file is added at the top, and the reading progress attached to it is lost.

### Step 4: validation fails on the empty value

`strings.TrimSpace(s.Title) == ""` catches both a missing title and a title of spaces. `s.AddedAt.IsZero()` catches the zero date, which is `0001-01-01`. A zero date in the store sorts every new series to the top or the bottom, so reject it at the door.

A title of three spaces passes a plain `== ""` test. Trim before you compare, or the blank card gets saved and no later check will catch it. It breaks when this part is missing in IDs, validation and dates, so the check exists for a reason. ### Step 5: the error text names the field

`errors.New("series: empty title")` starts with the type and then the rule. When the reader sees that line at 3 a.m. in a log, the message alone says what to fix. Lesson 31 wraps these errors with the file name, so the full message has two halves.

Return a message that names the value. `invalid series` tells nobody which of ten series failed; the ID or title in the text does. Keep the error short enough to read in one line.

## Your turn

1. In `Chapter.Validate`, reject a number that is only spaces. Use `strings.TrimSpace` before the empty check. **Check:** a chapter with `Number: "   "` returns an error.
2. Add `Chapter.SortKey() float64`. Parse `12.5` and return `-1` for `Extra` or a parse error. **Check:** `"12.5"` gives `12.5`, and `"Extra"` gives `-1`.
3. Print both results in the lab. **Check:** the output shows the two values on separate lines.
4. Add one table test for an empty number, a padded number and `Extra` in `internal/domain/domain_test.go`. **Check:** `go test ./internal/domain` passes, and the padded-number case fails before your fix.
5. Add the same rules to the app domain type, and extend `internal/domain/domain_test.go` to cover them. **Check:** the chapter keeps its original number string, and the parsed key is a separate method result.

## Check your work

- [ ] A spaces-only chapter number is rejected.
- [ ] `12.5` parses to `12.5`, and `Extra` returns `-1`.
- [ ] The table test covers all three cases.
- [ ] The app stores the number string, not the parsed float.

## If it fails

- **A spaces-only number passes:** call `strings.TrimSpace` before comparing with `""`.
- **`Extra` returns `0`:** return `-1` when `strconv.ParseFloat` returns an error. Zero is a real chapter number.
- **The chapter shows `12.5` in the UI:** keep `Number` as the source text and store `SortKey()` separately.
- **The test passes before the fix:** make the input exactly the bad value the rule must reject.
- **`cannot use ... as SeriesID`:** the ID types are separate. Build the value with `SeriesID(v.ID)` at the boundary.

## Next

[Lesson 29 ,  Ports: Repository and Scanner](29-ports.md)
