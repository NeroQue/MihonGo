# 27. Series and Chapter

**Time:** 60 min
**Builds on:** [Lesson 26 — Map the original and write findings](26-map-and-findings.md). You need: the package map and your audit notes. This lesson starts the replacement model.

## Type this

The original uses one `Manga` type for a series, a chapter and a page list. You will use separate types. A series is the work. A chapter is one unit of reading. A page is a reference to bytes, not the bytes.

This is a complete lab program. In the app, the same types go in `internal/domain/domain.go`.

```go
package main

import (
	"fmt"
	"time"
)

type SeriesID string
type ChapterID string

type Origin int

const (
	OriginLocal Origin = iota
	OriginRemote
)

type Series struct {
	ID      SeriesID
	Title   string
	Author  []string
	Origin  Origin
	AddedAt time.Time
}

type Chapter struct {
	ID        ChapterID
	SeriesID  SeriesID
	Number    string
	Title     string
	PageCount int
}

type PageRef struct {
	Index int
	Path  string
}

func main() {
	s := Series{
		ID:      "local:blue-hour",
		Title:   "Blue Hour",
		Author:  []string{"Mika Sato"},
		Origin:  OriginLocal,
		AddedAt: time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC),
	}
	ch := Chapter{
		ID:        "local:blue-hour#1",
		SeriesID:  s.ID,
		Number:    "1",
		Title:     "Arrival",
		PageCount: 2,
	}
	pages := []PageRef{
		{Index: 0, Path: "001.jpg"},
		{Index: 1, Path: "002.jpg"},
	}

	fmt.Println(s.Title, "by", s.Author[0])
	fmt.Println("chapter", ch.Number+":", ch.Title)
	fmt.Println("pages", len(pages))
	fmt.Println("first page", pages[0].Path)
}
```

A `Series` has an ID, a title and an origin. `Status` is a short label such as `ongoing`; `Language` is a code such as `en`. A `Chapter` points back to its series with `SeriesID`. A `PageRef` says where a page is; it does not hold the image.

## Run this

```bash
go run main.go
```

## See this

```text
Blue Hour by Mika Sato
chapter 1: Arrival
pages 2
first page 001.jpg
```

## Your turn

1. Add `Status string` to `Series` and `Language string` to `Chapter`. **Check:** `go run main.go` compiles; the new fields start empty.
2. Set `Status: "ongoing"` on the series and `Language: "en"` on the chapter. Print both in one new line. **Check:** the line ends with `ongoing en`.
3. Add the same two fields to `internal/domain/domain.go`. **Check:** `go test ./internal/domain` compiles and passes.
4. Leave pages out of `Series`. **Check:** `Series` has no `Pages` field; pages stay in a chapter or a page reference.

## Check your work

- [ ] The lab prints the status and language on one line.
- [ ] The fields are exported, with capital first letters.
- [ ] The app domain package compiles with the new fields.
- [ ] `Series` still has no page list.

## If it fails

- **`unknown field Status`:** add the field to the `Series` struct, not to `main`.
- **The new line prints two empty strings:** set the values on the struct literals before printing.
- **The app test stops at a duplicate field:** remove the old field first; Go does not allow two fields with one name.
- **You added `Pages []string` to `Series`:** remove it. A series holds chapters; a chapter or page source holds pages.
