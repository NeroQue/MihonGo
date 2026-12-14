# 36. The first library rows

**Time:** 90 min
**Builds on:** [Lesson 29 — Ports](29-ports.md), [Lesson 31 — Save and queries](31-store-save-and-query.md), [Lesson 33 — Settings and paths](33-settings-and-paths.md), and [Lesson 35 — PDF, images and covers](35-pdf-images-covers.md). You need: the store, the ports, the paths and the cover choice.

## What you build

You have a store, a scanner, a cover rule and a settings file. Nothing shows them yet. This lesson puts the first real data on a screen, and it starts with a function that has no window in it.

A **row** is what one card needs: a title, a chapter count and a percent read. `Rows()` builds rows from the store. It is pure in the useful sense: same store, same strings, no Fyne, no network. You can test it in a terminal, and the grid in `internal/ui/library.go` only turns strings into cards.

This is **M1**, the first milestone. A milestone is a gate, not a chapter end. The gate has one question: after a restart, does the folder you added still appear with its cover and its chapters? If the answer is no, the store is not finished, no matter how many lessons you have read.

The lab shows two series with different states: one half read, one finished. The output is fixed, so you can compare it with your own run line by line.

## Type this

The library view is one pure function: series in, rows out. The lab keeps one `fileV1` value, as the store does. Pure means the function reads the store and returns strings, and it changes nothing on the way. Run it twice and the rows are the same both times. That is what lets `internal/ui/cards_test.go` test the view without a window, and it keeps the grid in `internal/ui/library.go` a thin layer.

Watch three things in the output. `Blue Hour` is half read, because page 10 of 20 gives 50 percent. `Green Road` is finished, and its percent is 0, because a finished series has no page total to divide by. The word is `chapter` for one and `chapters` for more than one.

The lab defines its own `Store` with one `data` field. That `fileV1` value holds `Series`, `Chapters` and `Progress`, keyed by `SeriesID`. `Add` fills the store. `Rows` turns the store into the strings the grid draws. One `go run main.go` prints them, and a second run prints the same order.

In the app, the same query goes in `internal/ui/library.go`; the Fyne widgets call it.

```go
package main

import (
	"fmt"
	"time"
)

type SeriesID string

type Series struct {
	ID      SeriesID
	Title   string
	AddedAt time.Time
}

type Chapter struct {
	ID       string
	SeriesID SeriesID
	Number   string
}

type Progress struct {
	SeriesID SeriesID
	Page     int
	Total    int
	Finished bool
}

type fileV1 struct {
	Series   []Series
	Chapters map[SeriesID][]Chapter
	Progress map[SeriesID]Progress
}

type Store struct {
	data fileV1
}

func (s *Store) Rows() []string {
	var out []string
	for _, v := range s.data.Series {
		chapters := s.data.Chapters[v.ID]
		p := s.data.Progress[v.ID]
		percent := 0
		if p.Total > 0 {
			percent = p.Page * 100 / p.Total
		}
		label := "chapters"
		if len(chapters) == 1 {
			label = "chapter"
		}
		out = append(out, fmt.Sprintf("%s — %d %s — %d%%", v.Title, len(chapters), label, percent))
	}
	return out
}

func (s *Store) Add(v Series, chapters []Chapter, p Progress) {
	s.data.Series = append(s.data.Series, v)
	s.data.Chapters[v.ID] = chapters
	s.data.Progress[v.ID] = p
}

func main() {
	s := &Store{data: fileV1{Chapters: map[SeriesID][]Chapter{}, Progress: map[SeriesID]Progress{}}}
	blue := Series{ID: "local:blue", Title: "Blue Hour", AddedAt: time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)}
	green := Series{ID: "local:green", Title: "Green Road", AddedAt: time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC)}
	s.Add(blue, []Chapter{
		{ID: "b1", SeriesID: blue.ID, Number: "1"},
		{ID: "b2", SeriesID: blue.ID, Number: "2"},
	}, Progress{SeriesID: blue.ID, Page: 10, Total: 20})
	s.Add(green, []Chapter{{ID: "g1", SeriesID: green.ID, Number: "1"}}, Progress{SeriesID: green.ID, Finished: true})

	for _, row := range s.Rows() {
		fmt.Println(row)
	}
}
```

`Rows` reads the chapters and progress for each series. It does not sort the store's maps. It returns strings, so the Fyne grid has one job: turn each string into a card.

## Run this

```bash
go run main.go
```

## See this

```text
Blue Hour — 2 chapters — 50%
Green Road — 1 chapter — 0%
```

## How it works

### Step 1: one owner per value

`Store` keeps series in a slice and chapters and progress in maps keyed by `SeriesID`. `Rows` reads all three and never writes. A query that also sorted the slice would make the next query depend on the last one, which is how a library screen starts showing a different order each time you open it.

`Add` is the only writer here, and it exists so the lab can fill the store without a file. The app has the real writers from Lesson 31.

### Step 2: percent read needs a guard

`p.Page * 100 / p.Total` divides by zero when a chapter has no pages or no progress is saved. The `if p.Total > 0` guard returns `0` instead of panicking. Integer division is enough here: a card shows a whole percent, and the reader does not care about the third decimal. A panic in `Rows` takes down the whole window. The guard turns a broken record into a plain `0%` card, and the reader can still open the series and fix it.

### Step 3: a singular needs a branch

`len(chapters) == 1` picks `chapter`, and everything else uses `chapters`. English output is part of the product. `1 chapters` reads as wrong to a user who does not read code, and that is the only opinion that counts here.

The check uses the chapter list, not `Progress`. A series can be finished and still have its chapters on disk, and the count must follow the files.

### Step 4: finished is a state, not a percent

`Progress.Finished` is separate from `Page` and `Total`, and the finished series prints `0%` in the lab. That is on purpose: a finished series with no saved page count still must not appear in Continue. Lesson 50 uses this flag to build the continue list, so the flag has to exist before the percent is right.

Derive finished from `Page == Total` and a series with no saved total looks unfinished forever. The flag records a decision the reader made, not a number the app can recompute.

### Step 5: the grid does one job

`Rows` returns strings, so `internal/ui/library.go` maps a string to a card and nothing else. The day the row needs a second line, one function changes. The day the grid changes, the rows stay the same. That split is what makes the M1 check possible without a running window.

Return widgets from `Rows` instead and the test needs a display. The check then fails on a build server with no screen, which is the one place it must pass.

## The shipped calls

This block names the store calls this lesson builds. The gate compiles each type against the shipped package.

```go api
var _ func(*library.Store, int) ([]domain.Progress, error) = (*library.Store).Continue
var _ = &LibraryScreen{}
```

## Your turn

Keep each change small enough to test alone.

1. Add `Continue(limit int) ([]domain.Progress, error)` to `library.Store`. Keep unfinished progress only, sort by `UpdatedAt` newest first, and cap the list at `limit`. Return an empty list when all series are finished. **Check:** one finished and one unfinished series returns the unfinished one; all finished returns an empty list.
2. In `internal/ui/library.go`, add `Filter` with `FilterAll`, `FilterLocal`, `FilterOnline` and `FilterUnread`. Add `Apply(list, query, filter, sort) []domain.Series`. **Check:** one test per filter returns the expected count.
3. Make `Apply` compare lower-case titles and return the full list for an empty query. **Check:** `blue` finds `Blue Hour`; `zzz` returns no rows.
4. Create `LibraryScreen` as a struct with `Repo LibraryRepo`, `State LibraryState` and `Theme Theme`. Add `Load()`, `SetTheme(name)`, `SetQuery(q)`, `Rows()` and `Cards()`. In `main`, build `&ui.LibraryScreen{Repo: store}`, set the theme, call `Load` and print `len(libScreen.Rows())`. **Check:** `go build ./...` compiles, and a store with three series gives three rows.
5. Run `go run ./cmd/yomu`. **Check:** the output includes `library rows: 1`, and the demo output matches `demo.txt` byte for byte.

## Check your work

- [ ] Continue skips finished series and returns an empty list when none are left.
- [ ] Each filter has a test with a known result.
- [ ] A query is case-insensitive and an empty query shows all rows.
- [ ] The window reads the store; it does not keep a second series slice.

## If it fails

- **Continue returns a finished series:** filter on `!p.Finished` before you compare pages.
- **A filter hides everything:** check the origin value on the stored series; an empty origin is local by default.
- **The cover is blank:** check the path returned by `cover.Provider` and log the error instead of ignoring it.
- **The window shows old rows:** rebuild the shown list after the store changes; do not cache a copy at startup.

## Next

[Lesson 37 — One HTTP client: retry](../book-4-sources/37-http-retry.md)
