# 36. The first library rows

**Time:** 90 min
**Builds on:** [Lesson 29 — Ports](29-ports.md), [Lesson 31 — Save and queries](31-store-save-and-query.md), [Lesson 33 — Settings and paths](33-settings-and-paths.md), and [Lesson 35 — PDF, images and covers](35-pdf-images-covers.md). You need: the store, the ports, the paths and the cover choice.

## Type this

The library view is one pure function: series in, rows out. The row has a title, a chapter count and the percent read. Keep it out of Fyne so you can run and test it.

This is a complete lab program. In the app, the same query goes in `internal/ui/library.go`; the Fyne widgets call it.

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

type Store struct {
	series   []Series
	chapters map[SeriesID][]Chapter
	progress map[SeriesID]Progress
}

func (s *Store) Rows() []string {
	var out []string
	for _, v := range s.series {
		chapters := s.chapters[v.ID]
		p := s.progress[v.ID]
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
	s.series = append(s.series, v)
	s.chapters[v.ID] = chapters
	s.progress[v.ID] = p
}

func main() {
	s := &Store{chapters: map[SeriesID][]Chapter{}, progress: map[SeriesID]Progress{}}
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

## Your turn

Keep each change small enough to test alone.

1. Add `Continue() (Series, Progress, bool)`. It returns the unfinished series with the highest page number. If two have the same page number, choose the newest `AddedAt`. Return `false` when every series is finished. **Check:** a test with one finished and one unfinished series returns the unfinished one; a test with all finished returns `false`.
2. Add a `Filter` type with `All`, `Local`, `Remote` and `Unread`. `Unread` means no reading progress yet. Change `Rows` to take the filter. **Check:** one test per value returns the expected count.
3. Add a title query. Compare lower-case titles, and return the full list for an empty query. **Check:** `blue` finds `Blue Hour`; `zzz` returns no rows.
4. In `internal/ui/library.go`, connect `app.Library`, `library.Store` and `cover.Provider`. Build rows or cards from the store; do not copy the series into a second slice. **Check:** the window shows the same count as `Store.Series()`.
5. This is **M1**. Run the window. Add one local folder, restart, and check that the cover and chapter list are still there. **Check:** after the restart the folder is still present and opens to its chapters.

## Check your work

- [ ] Continue skips finished series and returns `false` when none are left.
- [ ] Each filter has a test with a known result.
- [ ] A query is case-insensitive and an empty query shows all rows.
- [ ] The window reads the store; it does not keep a second series slice.

## If it fails

- **Continue returns a finished series:** filter on `!p.Finished` before you compare pages.
- **A filter hides everything:** check the origin value on the stored series; an empty origin is local by default.
- **The cover is blank:** check the path returned by `cover.Provider` and log the error instead of ignoring it.
- **The window shows old rows:** rebuild the shown list after the store changes; do not cache a copy at startup.
