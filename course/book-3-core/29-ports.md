# 29. Ports: Repository and Scanner

**Time:** 60 min
**Builds on:** [Lesson 27 ,  Series and Chapter](27-series-and-chapter.md). You need: `Series`, `Chapter`, `SeriesID`.

## What you build

![29-ports](../images/29-ports.png)

Lesson 28 gave you the data types and the rules that keep them honest. A series has an ID you can trust. A chapter knows which series it belongs to. An empty title is refused before it reaches the screen.

The screen will need the library from two places. One is a folder on disk. The other is an online source, and Book 4 adds it. If the screen imports the concrete store, each new source must be wired into the screen. The screen would know too much about where data comes from.

The fix is to put the promise in the package that needs it. The app declares the methods it will call: list every series, `Get` one by ID, store a series, read the `Chapter` records of one series, and save. Any type with those methods fits. Go calls that list an **[interface](../reference/glossary.md#interface)**. App designers also call it a **port**, because it is the opening the rest of the app talks through.

The ports go in `internal/app/ports.go`. The one use case, `Library.AddLocal`, goes in `internal/app/library.go`. Your app may not have that folder yet: make `internal/app` and both files with `package app` before task 4.

## Type this

The lab defines the ports and one use case. `Repository` promises `Series`, `Get`, `PutSeries`, `Chapters` and `PutChapter`. `Scanner` promises one scan. `Saver` promises a save. `Library` holds all three, and its `AddLocal` asks before it writes. `Get` takes a `SeriesID`. The adapters are `memoryRepo`, which keeps both maps, and `folderScanner`, whose `ScanSeries` returns one fixed series.

Without the port, the screen imports the store and the second source breaks its build.

An interface is a list of method signatures. A type satisfies the interface when it has every method, with the same name, the same parameters and the same results. You do not write `implements`. You do not register the type anywhere. The compiler checks the fit when you assign a value to an interface variable, and the error names the missing method.

Three words to keep apart:

- A **port** is the interface the app needs.
- An **adapter** is the concrete type that does the work.
- A **use case** is the function that talks to ports and does not care who is behind them.

The program has three ports. `Repository` reads and writes records. `Scanner` turns a folder into a series and its chapters. `Saver` writes everything to disk. One use case, `AddLocal`, uses all three.

`AddLocal` is **idempotent**. Calling it twice with the same folder gives the same result as calling it once. The second call finds the ID and returns the record that is already there.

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

Read the line `NewLibrary(repo, folderScanner{}, repo)` before the rest. The value `repo` goes in twice, as two different ports. One value can satisfy two ports, because an interface asks for methods and nothing more.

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

## How it works

### Step 1: the three ports

`Repository` is five method signatures. Each one is a promise: there will be a `Series()` method that returns a slice of `Series`, and so on. `Scanner` promises one method. `Saver` promises one.

The interface has no fields and no code. A type with four of the five methods does not fit, and the compiler names the one that is missing. The value inside is always a concrete type; the interface only decides which methods the app may call.

### Step 2: the use case holds interfaces

`Library` keeps three fields: `repo`, `scan`, `save`. All three are interfaces. That means `Library` cannot call `newRepo` or open a file. It can only call the methods the ports name.

`NewLibrary` takes the three values and stores them. In the app, `main` builds the concrete store once and passes it in. The UI package never imports `library.Store`. For Ports: Repository and Scanner, step Step 2: the use case holds interfaces matters because without it the value is wrong and the program fails. ### Step 3: AddLocal asks before it writes

`AddLocal` runs five steps in a fixed order.

1. Ask the scanner for a series and its chapters. If the scan fails, return the error. The empty return value `Series{}` is the zero value: every field holds its empty form.
2. Ask the repository for the same ID. If `Get` returns no error, the series is already stored. Return that copy and stop.
3. Store the series.
4. Store each chapter in the loop.
5. Save, and return whatever save reports.

Step 2 is what makes the call idempotent. A user can click "Add folder" twice and the library still holds one series.

### Step 4: the errors decide the path

`if old, err := l.repo.Get(s.ID); err == nil` reads as: call `Get`; if the error is empty, the record exists. An interface method returns `(Series, error)`, so both values arrive together. The `err == nil` test is the branch.

Notice that the error from `Get` is not returned. A missing record is normal here, not a failure. Only the scanner error and the write errors leave the function.

Return the `Get` error instead and the first click on a new folder fails, which is the one case that must succeed.

### Step 5: the memory adapter

`memoryRepo` is the adapter. It has two maps, one for series and one for chapters. `newRepo` creates both maps, because a write to a nil map panics.

`Series()` copies every value into a new slice and sorts by title. Sorting matters: the map order changes on every run, and the screen would flicker.

`Get` uses the two-value form: `s, ok := r.series[id]`. The value `ok` says whether the key was there. A missing key gives the zero `Series`, which would look like a real record with no title, so the `ok` test is required.

`Chapters` returns the slice for one series and no error. `PutChapter` appends, which is fine here because this repo never scans the same folder twice in the lab.

### Step 6: the fake scanner

`folderScanner` is a fake. It takes a path, checks that it is not empty, and returns one fixed series. Nothing touches the disk.

A fake like this is useful for two reasons. The output is the same on every machine. And the use case can be tested without a folder of manga. In the app, the real scanner walks the directory and reads `.[cbz](../reference/glossary.md#cbz)` files. The port looks the same to `AddLocal`.

## Your turn

1. Add a `Progress` type with `SeriesID`, `ChapterID`, `Page` and `Total`. Add `PutProgress(Progress) error` to `Repository`. **Check:** the compiler names `memoryRepo` as incomplete until you add the method with the exact parameter type.
2. Give `memoryRepo` a `progress map[SeriesID]Progress` and create it in `newRepo`. Store one record and print its `Page`. **Check:** the printed page equals the page you stored.
3. Add a test for the idempotent path: call `AddLocal` twice, then assert the series count is `1` and the chapter count is `1`. **Check:** `go test ./...` passes, and removing the `Get` check makes the chapter count `2`, because the second add appends the chapter again.
4. In `~/code/yomu`, make `internal/app` with `package app`. Put `ports.go` there: the `Repository`, `Scanner` and `Saver` interfaces from your lab, with `PutProgress` added to `Repository`. In the same folder put `library.go`: the `Library` struct with its three fields, and `AddLocal` copied from the lab. Do not create the store method yet; Lesson 30 creates the store and 32 adds its file writes, so the method arrives there. **Check:** `cd ~/code/yomu && go build ./...` compiles.
5. Make `Library.AddLocal` return a wrapped error with the folder name, using `%w`. **Check:** a failed scan prints `add "/books/missing": ...` and `errors.Is` still finds the scanner error.

## Check your work

- [ ] `Repository` has `PutProgress` and `memoryRepo` implements it.
- [ ] The progress map is created in `newRepo` before any write.
- [ ] Two `AddLocal` calls print `series: 1`.

## If it fails

- **The build says memoryRepo does not implement Repository, missing PutProgress:** the method name or the parameter type differs from the port. Copy both from the interface.
- **`invalid memory address or nil pointer dereference` on the first save:** the map is nil. Create it in `newRepo`, not in the method.
- **`second add` prints an empty title:** `Get` returned an error for a record that exists. Check that `PutSeries` writes under `s.ID` and not under the title.

## Next

[Lesson 30 ,  The store schema and load](30-store-schema.md)
