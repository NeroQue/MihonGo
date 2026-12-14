# 31. The store save and queries

**Time:** 75 min
**Builds on:** [Lesson 30 — The store schema and load](30-store-schema.md). You need: `fileV1`, `Series`, `Chapter`, `Store.Load`.

## What you build

Lesson 30 gave the store a shape on disk and a loader that refuses the wrong version. The store still cannot write a file, and it has no protection against two callers at once.

The screen changes that. A click on "Add folder" runs on the Fyne event goroutine. A background scan that refreshes covers runs on its own goroutine. Both can reach the store in the same second. A Go map is not safe for that. Two writes at the same time can stop the program with `fatal error: concurrent map writes`, and no `recover` catches it.

A **mutex** makes the callers take turns. This lesson adds the lock, the writes that replace instead of duplicate, the sorted reads the screen needs, and `Save`, all in `internal/library/store.go`.

## Type this

A **mutex** has two modes. `Lock` gives one caller exclusive access. `RLock` lets many readers in at once, but no writer. A write must use `Lock`. A read may use `RLock`.

`Store` gains five methods. `PutSeries` and `PutChapter` write. `Series` and `Chapters` read and return copies. `Save` builds the file. The stored type is `fileV1`: a `[]domain.Series` slice named `Series`, a `map[string][]domain.Chapter` named `Chapters`, and the runtime `domain.Series` and `domain.Chapter` values. The store keeps that one value in `s.data`.

This lesson's lab uses the same shape: one `fileV1` value on `Store`. Its own `Series` and `Chapter` types stand in for `domain.Series` and `domain.Chapter`, keyed by `SeriesID`.

Three rules keep the lock correct:

- `s.mu.Lock()` then `defer s.mu.Unlock()` releases the lock on every return path, including early ones. Without the `defer`, one early return leaves the store locked and the next call hangs.
- Copy inside the lock, then release the lock before sorting. A sort under the lock blocks writers for no reason.
- The zero `sync.RWMutex` is ready to use. `new(sync.RWMutex)` adds nothing and hides that fact.

`Save` takes the read lock and builds a snapshot of `fileV1`. Two saves at once are safe. A save during a write waits for the write to finish.

```go
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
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
	Version  int                  `json:"version"`
	Series   []Series             `json:"series"`
	Chapters map[string][]Chapter `json:"chapters"`
}

type Store struct {
	mu   sync.RWMutex
	path string
	data fileV1
}

func NewStore(path string) *Store {
	return &Store{path: path, data: fileV1{Version: 1, Series: []Series{}, Chapters: map[string][]Chapter{}}}
}

func (s *Store) PutSeries(v Series) error {
	if strings.TrimSpace(v.Title) == "" {
		return fmt.Errorf("series %q: empty title", v.ID)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.Series = append(s.data.Series, v)
	return nil
}

func (s *Store) PutChapter(v Chapter) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	list := s.data.Chapters[string(v.SeriesID)]
	for i := range list {
		if list[i].ID == v.ID {
			list[i] = v
			s.data.Chapters[string(v.SeriesID)] = list
			return nil
		}
	}
	s.data.Chapters[string(v.SeriesID)] = append(list, v)
	return nil
}

func (s *Store) Series() []Series {
	s.mu.RLock()
	out := make([]Series, 0, len(s.data.Series))
	for _, v := range s.data.Series {
		out = append(out, v)
	}
	s.mu.RUnlock()
	sort.Slice(out, func(i, j int) bool { return out[i].Title < out[j].Title })
	return out
}

func (s *Store) Chapters(id SeriesID) []Chapter {
	s.mu.RLock()
	out := append([]Chapter(nil), s.data.Chapters[string(id)]...)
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

func (s *Store) Save() error {
	s.mu.RLock()
	data, err := json.MarshalIndent(s.data, "", "  ")
	s.mu.RUnlock()
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0o644)
}

func main() {
	dir, _ := os.MkdirTemp("", "yomu-store-")
	s := NewStore(filepath.Join(dir, "library.json"))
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
	err := s.Save()
	info, _ := os.Stat(s.path)
	fmt.Println("save error:", err, "bytes:", info != nil && info.Size() > 0)
}
```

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

## How it works

### Step 1: the store owns the mutex

`mu sync.RWMutex` sits above the two maps inside `Store`. Every method that touches a map locks the same mutex. A second mutex, or a lock taken in the caller, breaks the guarantee, because two methods then guard different things. `NewStore` returns `&Store{...}`, and the zero mutex inside it is ready to use. Copy this file's header into the next method you add. A method that forgets `s.mu.Lock()` compiles, passes a quick test on one goroutine, and fails only under a real scan.

### Step 2: validate before you lock

`PutSeries` checks the title first, then locks. The check needs no map access, so it does not belong inside the locked section. A validator that calls another method taking the same lock waits on itself, and the store freezes on the first bad title.

`defer s.mu.Unlock()` releases the lock on every return path. Without the `defer`, an early `return` leaves the store locked and the next call hangs with no error to read.

### Step 3: PutChapter replaces by ID

```go
for i := range list {
    if list[i].ID == v.ID {
        list[i] = v
```

The loop uses the index, not the copied value. `list[i] = v` changes the element in the slice. A loop with `for _, ch := range list` changes only the copy, and the stored page count stays wrong after the rescan. A chapter with a new ID is appended. A chapter with an ID already present is replaced. A rescan of the same folder therefore updates page counts and does not add duplicates. Two appends would double the chapter list on every scan, and the reader would see the same chapter twice.

### Step 4: read, copy, release, sort

`Series()` holds the read lock while it copies, releases it, then sorts. Sorting calls a comparison function on every pair. Doing that under the lock blocks writers for no reason, and a slow comparison makes the whole store slow. The screen can sort or filter the copy without touching the map. Returning `s.data.Series` directly would be faster and wrong. The caller then owns the map's memory, and the next write in another goroutine changes a slice the screen is still reading.

### Step 5: Chapters() sorts numbers, not text

`append([]domain.Chapter(nil), s.data.Chapters[string(id)]...)` makes a copy in one line. Without the copy, the caller would hold the store's own slice, and an append in the caller could write into the store's memory.

The sort tries `strconv.Atoi` on both numbers. `10` and `2` become integers, so the order is `1, 2, 10`. Text order would give `1, 10, 2`. If a number is not numeric, as in `12.5` or `extra`, the comparison falls back to text so the program does not crash.

### Step 6: Save builds the file type

`Save` encodes `fileV1`, not `Store`. The fields already hold `domain.Series` and `domain.Chapter`, so no second type is needed. The chapter map key is `string(id)` because JSON object keys are text. Encode `Store` directly and the mutex, the maps and the private fields all try to reach the file.

`MarshalIndent` returns a new byte slice. The lab prints whether the slice has bytes. The app writes those bytes to disk with the atomic writer in Lesson 32.

## The shipped calls

This block names the store calls this lesson builds. The gate compiles each type against the shipped package.

```go api
var _ func(string) (*library.Store, error) = library.New
var _ func(*library.Store, domain.SeriesID) error = (*library.Store).Delete
var _ func(*library.Store) error = (*library.Store).Save
var _ func(*library.Store) error = (*library.Store).Load
```

## Your turn

1. In `internal/library/store.go`, add `Delete(id domain.SeriesID) error`. Remove the series, its chapters and its progress under one write lock. **Check:** `Series()` no longer holds the ID, `Chapters(id)` is empty and `Progress(id)` returns zero progress.
2. Add `Get(id domain.SeriesID) (domain.Series, error)`. Return an error when the ID is missing. **Check:** a saved ID returns its series, and a deleted ID returns an error.
3. Add a second series with two chapters before the delete. **Check:** the second series and its two chapters are still there after the first delete.
4. Sort the chapter copy by number before `Chapters` returns it. **Check:** chapters numbered `1`, `2` and `10` come back in that order.
5. Put the tests in `internal/library/store_test.go` with `package library`. In `TestStoreDelete`, call `PutChapter` twice before `Delete`. **Check:** `go test ./internal/library` passes, and the delete test fails if chapters are left behind.

## Check your work

- [ ] Every method that touches a map holds the same mutex.
- [ ] `Delete` removes the series, its chapters and its progress together.
- [ ] `Chapters` returns `1 2 10`, not `1 10 2`.
- [ ] A chapter saved twice with one ID appears once.
- [ ] `Save` returns version 1 with a chapter map per series.

## If it fails

- **`fatal error: concurrent map writes`:** one write path skips `Lock`. Search the file for `s.data.Series` and `s.data.Chapters` outside a locked method.
- **`fatal error: all goroutines are asleep - deadlock!`:** a method locks and then calls another method that locks the same mutex, or `Unlock` runs twice. Call the unexported body, not the public method.
- **Chapters print `1 10 2`:** the comparison uses strings. Convert both numbers with `strconv.Atoi` first.
- **A rescan doubles the chapters:** `PutChapter` appends without checking the ID. Return after `list[i] = v`.
- **`json: unsupported value: NaN` or a blank save:** the byte slice is empty because `MarshalIndent` returned an error and it was ignored. Print `err` before you print the bytes.

## Next

[Lesson 32 — Atomic writes and backup](32-atomic-and-backup.md)
