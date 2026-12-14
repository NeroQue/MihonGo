# 28. IDs, validation and dates

**Time:** 45 min
**Builds on:** [Lesson 27 — Series and Chapter](27-series-and-chapter.md). You need: `Series`, `Chapter`, `SeriesID`, `ChapterID` and `Origin`.

## Type this

An ID must survive a restart and must not change when a title changes. A local series gets a hash of its absolute folder path. A remote series gets the source ID and the source's ID.

This program defines IDs, validation and one fixed date. In the app, the code goes in `internal/domain/domain.go`; the tests go in `internal/domain/domain_test.go`.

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

The hash is an **ID**, not a security feature. `filepath.Clean` makes `/books/Blue Hour/` and `/books/Blue Hour` the same path. `ToSlash` makes a Windows path stable on macOS.

A **sort key** is a number used only for ordering. Keep the chapter number as text too; `12.5` and `Extra` need different labels even when only one has a number.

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

Your hash may differ if your path differs. In the lab, use `/books/Blue Hour` exactly. The point is that the same path always gives the same ID.

## Your turn

1. In `Chapter.Validate`, reject a number that is only spaces. Use `strings.TrimSpace` before the empty check. **Check:** a chapter with `Number: "   "` returns an error.
2. Add `Chapter.SortKey() float64`. Parse `12.5`; return `-1` for `Extra` or a parse error. **Check:** `"12.5"` gives `12.5`, and `"Extra"` gives `-1`.
3. Print both results in the lab. **Check:** the output shows the two values on separate lines.
4. Add one table test for an empty number, a padded number and `Extra` in `internal/domain/domain_test.go`. **Check:** `go test ./internal/domain` passes and the padded-number case fails before the fix.
5. Add the same rules to the app domain type. **Check:** the chapter keeps its original number string, and the parsed key is a separate method result.

## Check your work

- [ ] Spaces-only numbers are rejected.
- [ ] `12.5` parses to `12.5`; `Extra` returns `-1`.
- [ ] The table test covers all three cases.
- [ ] The app stores the number string, not the parsed float.

## If it fails

- **A spaces-only number passes:** call `strings.TrimSpace` before comparing with `""`.
- **`Extra` returns `0`:** return `-1` when `strconv.ParseFloat` returns an error.
- **A chapter number becomes `12.5` in the UI:** keep `Number` as the source text and store `SortKey()` separately.
- **The test passes before the fix:** make the test input exactly the bad value the rule must reject.
