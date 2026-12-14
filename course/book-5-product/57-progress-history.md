# 57. Progress and history

**Time:** 60 min
**Builds on:** [Lesson 50 — Continue reading and async load](50-continue-and-async.md) and [Lesson 54 — Reader state and paging](54-reader-state.md). You need: a series ID, a chapter ID and a page count.

## What you build

The reader knows the page. Now the app has to remember it after the window closes, and answer two different questions. Continue asks "what was I reading, newest first, unfinished only". History asks "everything I read, newest first".

Those two questions read the same records and must not disagree. One record per series is enough for Continue: a reader who jumps between chapters of one series still wants that series in one place. History wants the same records, including finished ones, so it is one sorted list with a filter.

The lab uses a fixed clock, so the order is the same on every run. The app files are `internal/progress/store.go` and the Continue row from Lesson 50.

## Type this

One record per series. Continue reading and history are two views of the same records.

A record holds the series ID, the chapter ID, the page you stopped on, the page count, a finished flag and the time of the last change. `Total` lets the app print `4/20` without opening the chapter again.

One record per series is enough for Continue. The question there is which series to open next, not which chapter. Saving chapter two of a series replaces the record for chapter one, and the newest save wins.

History asks a different question: everything you read, finished chapters included. Both screens read the same records, so they cannot disagree about a page number.

The store keeps the clock in a field. A test passes a fixed time, so three saves have three known timestamps and the printed order is the same on every run.

In the app, this is `internal/progress/store.go`.

```go
package main

import (
	"fmt"
	"slices"
	"time"
)

type Progress struct {
	SeriesID  string
	ChapterID string
	Page      int
	Total     int
	Finished  bool
	UpdatedAt time.Time
}

type Store struct {
	bySeries map[string]Progress
	now      time.Time
}

func NewStore(now time.Time) *Store {
	return &Store{bySeries: make(map[string]Progress), now: now}
}

func (s *Store) Save(p Progress) {
	p.UpdatedAt = s.now
	s.bySeries[p.SeriesID] = p
	s.now = s.now.Add(time.Minute)
}

func (s *Store) all() []Progress {
	out := make([]Progress, 0, len(s.bySeries))
	for _, p := range s.bySeries {
		out = append(out, p)
	}
	slices.SortFunc(out, func(a, b Progress) int {
		return b.UpdatedAt.Compare(a.UpdatedAt)
	})
	return out
}

func (s *Store) Continue(limit int) []Progress {
	out := make([]Progress, 0)
	for _, p := range s.all() {
		if !p.Finished {
			out = append(out, p)
		}
	}
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out
}

func (s *Store) History() []Progress {
	return s.all()
}

func main() {
	s := NewStore(time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC))
	s.Save(Progress{SeriesID: "s1", ChapterID: "c1", Page: 19, Total: 20, Finished: true})
	s.Save(Progress{SeriesID: "s2", ChapterID: "c1", Page: 9, Total: 10, Finished: true})
	s.Save(Progress{SeriesID: "s1", ChapterID: "c2", Page: 4, Total: 20})

	for _, p := range s.Continue(5) {
		fmt.Printf("continue: %s %s %d/%d\n", p.SeriesID, p.ChapterID, p.Page, p.Total)
	}
	for _, p := range s.History() {
		fmt.Printf("history: %s %s %d/%d\n", p.SeriesID, p.ChapterID, p.Page, p.Total)
	}
}
```

## Run this

```bash
go run main.go
```

## See this

```text
continue: s1 c2 4/20
history: s1 c2 4/20
history: s2 c1 9/10
```

## How it works

### Step 1: the map is keyed by series

`bySeries map[string]Progress` keeps one record per series. Saving chapter two of a series you already read replaces the record for chapter one, which is what Continue needs. A history table with every chapter would grow without bound and still need a query to pick one row per series.

### Step 2: the clock is a field, not `time.Now`

`Store` holds `now` and `Save` writes it into the record. The lab passes a fixed time and adds a minute per save, so three saves have three different timestamps and one known order. A test that read the real clock would pass or fail depending on how fast the machine is.

### Step 3: sort before you filter

`all()` copies the map into a slice and sorts it by `UpdatedAt`, newest first. A map has no order in Go, and ranging over it twice can give two orders. Copy, then sort, then filter, so every caller sees the same list.

### Step 4: Continue is History with a filter

`Continue` skips `Finished` records and cuts the list at `limit`. It reuses `all()`, so the sort order cannot differ between the two screens. `limit > 0` keeps a zero or negative limit meaning "no limit" instead of "return nothing".

### Step 5: the print shows both lists

The lab saves a finished chapter, another finished chapter and an unfinished one. Continue prints only the unfinished record, and History prints all three, newest first. Those two outputs are the contract the screens rely on.

## Your turn

The reader saves often, so a write should wait for a quiet second. A **debounce** waits for that quiet period and keeps only the newest pending save. A **fake clock** is a fixed time value, so the test does not depend on the real clock.

1. Add `Finish(p)` that sets `Page` to the last page and `Finished` to `true`. Run `go test ./internal/progress` with page `18` of `20` before and after the last page. **Check:** only the last page marks the chapter finished.
2. Add a one-second debounce to `Save` and run `go test ./internal/progress`. A burst of saves must replace the pending record, not append a write. **Check:** after three quick saves and one flush, the fake store received one write with the newest page.
3. Add `Flush` and call it from `Close`; run the same test package. **Check:** closing the reader flushes a pending page even when the timer has not fired.
4. Ask `Continue` and `History` after a finish and run `go test ./internal/progress`. **Check:** the finished chapter is absent from Continue and still present in History.

## Check your work

- [ ] A quick burst produces one write, not one per page.
- [ ] `Close` flushes before it returns.
- [ ] A chapter on page 19 of 20 is not finished.
- [ ] History keeps finished chapters; Continue does not.

## If it fails

- **Every page writes to disk:** reset the timer on each save and flush only the last pending record.
- **Closing loses the last page:** call `Flush` from `Close` and return its error.
- **Page 20 is not finished:** the last page is `Total-1`; check the index you store.
- **Finished chapters vanish from History:** only filter `Finished` in `Continue`.

## Next

[Lesson 58 — Downloads: the queue](58-download-queue.md)
