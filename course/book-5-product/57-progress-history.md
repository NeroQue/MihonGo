# 57. Progress and history

**Time:** 60 min
**Builds on:** [Lesson 50 ,  Continue reading and async load](50-continue-and-async.md) and [Lesson 54 ,  Reader state and paging](54-reader-state.md). You need: a series ID, a chapter ID and a page count.

## What you build

![57-progress-history](../images/57-progress-history.png)

The reader knows the page. Now the app has to remember it after the window closes, and answer two different questions. Continue asks "what was I reading, newest first, unfinished only". History asks "everything I read, newest first".

Those two questions read the same records and must not disagree. One record per series is enough for Continue: a reader who jumps between chapters of one series still wants that series in one place. History wants the same records, including finished ones, so it is one sorted list with a filter.

The lab uses a fixed clock, so the order is the same on every run. The app files are `internal/progress/store.go` and the Continue row from Lesson 50.

## Type this

The reader knows which page it is on. Close the window and that knowledge is gone, because nothing wrote it down.

A **progress record** holds where the reader stopped: the series, the chapter, the page, the page count, and whether the chapter is finished. `Progress` is that struct. `Store` keeps the records in a map keyed by series ID, and `NewStore` builds one with a fixed clock. `Save` writes a record and stamps it with the clock time. `all`, `Continue` and `History` read the map back as sorted slices.

Two screens ask those records two different questions. Continue wants the newest unfinished series. History wants everything, finished chapters included. Two separate lists would drift apart, and the same chapter would show two page numbers.

`Save` replaces the record for a series ID. That rule is why Continue lists a series once, and it is the whole difference between the two arrays in the output.

Type the program in a new folder as `main.go`. The app file is `internal/progress/store.go`.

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

`bySeries map[string]Progress` holds one record per series. Saving chapter two of a series you already read replaces the record for chapter one, which is what Continue needs.

Key the map by chapter instead and `Continue` has to group and pick a winner on every call. The table also grows with every chapter ever read. Without the replace, the screen fails at its only job: it shows the same series twice and sends the reader back to a chapter already finished. Keying by series makes that rule part of the write.

### Step 2: the clock is a field, not `time.Now`

`Store` keeps `now`, and `Save` copies it into the record before writing. The lab passes one fixed time and adds a minute per save, so three saves have three known stamps.

A store that called `time.Now` inside `Save` would give two saves the same stamp on a fast machine. The sort would then fall back to map order, and the printed order would change between runs, so the output check fails on some machines and passes on others. The field is what makes the output checkable.

### Step 3: sort before you filter

`all()` copies the map into a slice and sorts it with `slices.SortFunc` on `UpdatedAt`, newest first.

A map has no order in Go, and ranging over it twice can give two orders. Without the sort, Refresh would move rows under the reader's cursor, and `## See this` could not name a fixed list. Sorting the copy keeps the map private and the order fixed.

### Step 4: Continue is History with a filter

`Continue` calls `all()`, skips the records where `Finished` is true, and cuts the list at `limit`.

Reusing `all()` is what stops the two screens disagreeing: one sort, one order. The guard `limit > 0` keeps zero and negative values meaning "no limit". A bare `out[:limit]` with a negative limit panics, and a zero limit would return nothing and make Continue look empty.

### Step 5: the print is the contract

The lab saves a finished chapter for `s1`, a finished chapter for `s2`, then an unfinished chapter for `s1`. Continue prints one line and History prints two.

If `Save` appended instead of replacing, Continue would print `s1` twice, and the two lists would no longer describe one reader's place. That single difference is what the output proves. For Progress and history, step Step 5: the print is the contract matters because without it the value is wrong and the program fails. 
## Your turn

The reader saves often, so a write should wait for a quiet second. A **debounce** waits for that quiet period and keeps only the newest pending save. A **fake clock** is a fixed time value, so the test does not depend on the real clock.

1. Add `Finish(p)` that sets `Page` to the last page and `Finished` to `true`. Run `go test ./internal/progress` with page `18` of `20` before and after the last page. **Check:** only the last page marks the chapter finished.
2. Add a one-second debounce to `Save` and run `go test ./internal/progress`. A burst of saves must replace the pending record, not append a write. **Check:** after three quick saves and one flush, the fake store received one write with the newest page.
3. Add `Flush` and give the store a `Close` method that calls it; run the same test package. **Check:** closing the reader flushes a pending page even when the timer has not fired.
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

[Lesson 58 ,  Downloads: the queue](58-download-queue.md)
