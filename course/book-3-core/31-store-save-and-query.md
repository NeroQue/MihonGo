# 31. The store save and queries

**Time:** 75 min
**Builds on:** [Lesson 30 — The store schema and load](30-store-schema.md). You need: `fileV1`, `seriesV1`, `Store.Load`.

## Type this

The store is a map behind a mutex. Writes replace a record with the same ID. Reads return copies, sorted for the screen. `Save` encodes the whole file once.

## New idea: a lock

A map is not safe when two goroutines write at the same time. Go can stop the program with `fatal error: concurrent map writes`. A **mutex** makes the access take turns.

- `s.mu.Lock()` gives one writer exclusive access. `defer s.mu.Unlock()` releases it when the function returns.
- `s.mu.RLock()` lets many readers in at once. `defer s.mu.RUnlock()` releases it.
- A write must use `Lock`, not `RLock`.
- Copy the data while you hold the lock. Release the lock before you sort or call another function that may lock again.
- Do not hold a lock while you call UI code or a callback. That is how a deadlock starts.

This program adds two series and three chapters, then prints the sorted result. In the app, the code goes in `internal/library/store.go`.

```go
package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
)

type SeriesID string

type Series struct {
	ID    SeriesID `json:"id"`
	Title string   `json:"title"`
}

type Chapter struct {
	ID        string   `json:"id"`
	SeriesID  SeriesID `json:"seriesID"`
	Number    string   `json:"number"`
	PageCount int      `json:"pageCount"`
}

type fileV1 struct {
	Version  int       `json:"version"`
	Series   []Series  `json:"series"`
	Chapters []Chapter `json:"chapters"`
}

type Store struct {
	mu       sync.RWMutex
	series   map[SeriesID]Series
	chapters map[SeriesID][]Chapter
}

func NewStore() *Store {
	return &Store{series: map[SeriesID]Series{}, chapters: map[SeriesID][]Chapter{}}
}

func (s *Store) PutSeries(v Series) error {
	if strings.TrimSpace(v.Title) == "" {
		return fmt.Errorf("series %q: empty title", v.ID)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.series[v.ID] = v
	return nil
}

func (s *Store) PutChapter(v Chapter) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	list := s.chapters[v.SeriesID]
	for i := range list {
		if list[i].ID == v.ID {
			list[i] = v
			s.chapters[v.SeriesID] = list
			return nil
		}
	}
	s.chapters[v.SeriesID] = append(list, v)
	return nil
}

func (s *Store) Series() []Series {
	s.mu.RLock()
	out := make([]Series, 0, len(s.series))
	for _, v := range s.series {
		out = append(out, v)
	}
	s.mu.RUnlock()
	sort.Slice(out, func(i, j int) bool { return out[i].Title < out[j].Title })
	return out
}

func (s *Store) Chapters(id SeriesID) []Chapter {
	s.mu.RLock()
	out := append([]Chapter(nil), s.chapters[id]...)
	s.mu.RUnlock()
	sort.Slice(out, func(i, j int) bool {
		a, errA := strconv.Atoi(out[i].Number)
		b, errB := strconv.Atoi(out[j].Number)
		if errA == nil && errB == nil {
			return a < b
		}
		return out[i].Number < out[j].Number
	})
	return out
}

func (s *Store) Save() ([]byte, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	f := fileV1{Version: 1, Chapters: []Chapter{}}
	for _, v := range s.series {
		f.Series = append(f.Series, v)
	}
	for _, list := range s.chapters {
		f.Chapters = append(f.Chapters, list...)
	}
	return json.MarshalIndent(f, "", "  ")
}

func main() {
	s := NewStore()
	_ = s.PutSeries(Series{ID: "local:green", Title: "Green Road"})
	_ = s.PutSeries(Series{ID: "local:blue", Title: "Blue Hour"})
	_ = s.PutChapter(Chapter{ID: "b2", SeriesID: "local:blue", Number: "2", PageCount: 18})
	_ = s.PutChapter(Chapter{ID: "b10", SeriesID: "local:blue", Number: "10", PageCount: 20})
	_ = s.PutChapter(Chapter{ID: "b1", SeriesID: "local:blue", Number: "1", PageCount: 20})

	var titles []string
	for _, v := range s.Series() {
		titles = append(titles, v.Title)
	}
	fmt.Println(strings.Join(titles, " "))

	var numbers []string
	for _, ch := range s.Chapters("local:blue") {
		numbers = append(numbers, ch.Number)
	}
	fmt.Println(strings.Join(numbers, " "))
	data, err := s.Save()
	fmt.Println("save error:", err, "bytes:", len(data) > 0)
}
```

`PutSeries` validates at the boundary. `PutChapter` replaces by ID, so a rescan does not duplicate. `Chapters` sorts `1, 2, 10`, not `1, 10, 2`. `Save` takes the read lock and encodes a snapshot.

The lab returns the encoded bytes so you can see the size. The app's `internal/library/store.go` writes those bytes to disk atomically and returns an error.

## Run this

```bash
go run main.go
```

## See this

```text
Blue Hour Green Road
1 2 10
save error: <nil> bytes: true
```

## Your turn

1. Add `progress map[SeriesID]Progress` to `Store` and create it in `NewStore`. **Check:** the program compiles and a save to the map does not panic.
2. Add `Delete(id SeriesID) error`. Remove the series, its chapter slice and its progress entry. **Check:** after deleting one series, `Series()` no longer contains it.
3. Print the chapter count for the deleted ID. **Check:** the count is `0`, not a leftover chapter.
4. Add a second series before the delete. **Check:** the second series and its chapters are still there; only the deleted ID is gone.
5. Put `Delete` in `internal/library/store.go` and test it with `go test ./internal/library`. **Check:** the test covers a missing ID and a delete with all three records present.

## Check your work

- [ ] The progress map is initialized before use.
- [ ] `Delete` removes the series, chapters and progress together.
- [ ] Another series is unchanged after the delete.
- [ ] The test checks a missing ID without panicking.

## If it fails

- **A chapter remains:** delete `s.chapters[id]`, not only the series record.
- **A progress record remains:** delete the same key from the progress map.
- **The wrong series disappears:** compare `series.ID` with `id`; do not delete by title.
- **Delete panics on a missing ID:** `delete` is safe on a missing key; check for a nil map created outside `NewStore`.
