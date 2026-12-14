# 29. Ports: Repository and Scanner

**Time:** 60 min
**Builds on:** [Lesson 27 — Series and Chapter](27-series-and-chapter.md). You need: `Series`, `Chapter`, `SeriesID`.

## Type this

A **port** is an interface that says what the app needs. An **adapter** is the type that does the work. The app declares the port; the store and the scanner satisfy it.

This program has a repository port, a scanner port and a save port. The use case adds a local folder once, even if you call it twice.

```go
package main

import (
	"errors"
	"fmt"
	"sort"
)

type SeriesID string

type Series struct {
	ID    SeriesID
	Title string
}

type Chapter struct {
	ID       string
	SeriesID SeriesID
	Number   string
}

type Repository interface {
	Series() []Series
	Get(id SeriesID) (Series, error)
	Chapters(id SeriesID) ([]Chapter, error)
	PutSeries(Series) error
	PutChapter(Chapter) error
}

type Scanner interface {
	ScanSeries(root string) (Series, []Chapter, error)
}

type Saver interface {
	Save() error
}

type Library struct {
	repo Repository
	scan Scanner
	save Saver
}

func NewLibrary(repo Repository, scan Scanner, save Saver) *Library {
	return &Library{repo: repo, scan: scan, save: save}
}

func (l *Library) AddLocal(root string) (Series, error) {
	s, chapters, err := l.scan.ScanSeries(root)
	if err != nil {
		return Series{}, err
	}
	if old, err := l.repo.Get(s.ID); err == nil {
		return old, nil
	}
	if err := l.repo.PutSeries(s); err != nil {
		return Series{}, err
	}
	for _, ch := range chapters {
		if err := l.repo.PutChapter(ch); err != nil {
			return Series{}, err
		}
	}
	return s, l.save.Save()
}

type memoryRepo struct {
	series   map[SeriesID]Series
	chapters map[SeriesID][]Chapter
}

func newRepo() *memoryRepo {
	return &memoryRepo{series: map[SeriesID]Series{}, chapters: map[SeriesID][]Chapter{}}
}

func (r *memoryRepo) Series() []Series {
	out := make([]Series, 0, len(r.series))
	for _, s := range r.series {
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Title < out[j].Title })
	return out
}

func (r *memoryRepo) Get(id SeriesID) (Series, error) {
	s, ok := r.series[id]
	if !ok {
		return Series{}, errors.New("not found")
	}
	return s, nil
}

func (r *memoryRepo) Chapters(id SeriesID) ([]Chapter, error) {
	return r.chapters[id], nil
}

func (r *memoryRepo) PutSeries(s Series) error {
	r.series[s.ID] = s
	return nil
}

func (r *memoryRepo) PutChapter(ch Chapter) error {
	r.chapters[ch.SeriesID] = append(r.chapters[ch.SeriesID], ch)
	return nil
}

func (r *memoryRepo) Save() error { return nil }

type folderScanner struct{}

func (folderScanner) ScanSeries(root string) (Series, []Chapter, error) {
	if root == "" {
		return Series{}, nil, errors.New("empty root")
	}
	s := Series{ID: "local:blue-hour", Title: "Blue Hour"}
	ch := Chapter{ID: "local:blue-hour#1", SeriesID: s.ID, Number: "1"}
	return s, []Chapter{ch}, nil
}

func main() {
	repo := newRepo()
	lib := NewLibrary(repo, folderScanner{}, repo)

	first, err := lib.AddLocal("/books/Blue Hour")
	fmt.Println("added:", first.Title, "error:", err)
	second, err := lib.AddLocal("/books/Blue Hour")
	fmt.Println("second add:", second.Title, "error:", err)
	fmt.Println("series:", len(repo.Series()))
	list, _ := repo.Chapters(first.ID)
	fmt.Println("chapters:", len(list))
}
```

`AddLocal` asks the scanner for a series. It asks the repository whether the ID exists. If it does, it returns the old record. That is **idempotent**: two calls have the same result as one.

A **progress record** stores the last page and the total pages for one series. It is small on purpose; the reader can rebuild the percentage from those two numbers.

## Run this

```bash
go run main.go
```

## See this

```text
added: Blue Hour error: <nil>
second add: Blue Hour error: <nil>
series: 1
chapters: 1
```

## Your turn

1. Add `Progress` with `SeriesID`, `ChapterID`, `Page` and `Total`. **Check:** `go run main.go` compiles before you add a method.
2. Add `PutProgress(Progress) error` to `Repository`. **Check:** the compiler names `memoryRepo` as incomplete until you implement it.
3. Make `memoryRepo` hold `progress map[SeriesID]Progress`; create it in `newRepo`. Save one record and print `Page`. **Check:** the printed page is the value you saved.
4. Add a small test that saves and reads the progress. **Check:** `go test ./...` passes in your app.
5. Put the ports in `internal/app/ports.go` and the use case in `internal/app/library.go`. **Check:** the UI package imports the port, not the concrete store.

## Check your work

- [ ] `Progress` has all four fields.
- [ ] `Repository` includes `PutProgress`.
- [ ] The fake map is initialized before the first write.
- [ ] The UI does not import `library.Store` directly.

## If it fails

- **`invalid memory address` on save:** initialize the progress map in `newRepo` with `make`.
- **`*memoryRepo does not implement Repository`:** match the method name and the exact `Progress` parameter.
- **The saved page prints `0`:** read from the same map you wrote to, not a fresh `Progress{}`.
- **The app will not compile because the UI imports the store:** move the interface to the consumer package and pass the store in as a `Repository`.
