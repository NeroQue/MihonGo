# 30. The store schema and load

**Time:** 75 min
**Builds on:** [Lesson 28 ,  IDs, validation and dates](28-ids-and-validation.md). You need: `SeriesID`, `Series`, `Chapter`, and an in-memory store you can query.

## What you build

![30-store-schema](../images/30-store-schema.png)

Lesson 28 gave you real types: `SeriesID` is a string with rules, `Series` carries an `AddedAt` time, and nothing invalid gets past a constructor. Lesson 29 gave you the ports, so the app can ask for data without knowing where it comes from.

The data lives in memory, so it dies with the process. A reader who adds ten series and closes the window loses all ten.

A file fixes that, but the file outlives the code. The file you write today must still load after the code changes three more times. Field names change, new fields arrive, old files stay on disk. That is why this lesson keeps two shapes: the shape in memory, and the shape in the file.

The file shape is the **schema**. It has a version number, and it holds only the fields a file may carry. Version 1 is `fileV1`.

`Store` holds one map of `Series`. `Load` reads the bytes and fills that map. One row in that file is a `seriesV1`: plain strings, no strong types. Without the separate file type, a change to `Series` changes the file, and last week's library fails to load.

Type the lab in a new folder, as `main.go`. The app file that keeps this code is `internal/library/store.go`.

## Type this

The lab defines `Store`, `fileV1`, `seriesV1` and `Load`. `Store` holds one map of `Series`. The file shape is `fileV1`, one row in it is a `seriesV1`, and `Load` reads bytes into the map.

Without the separate file type, a change to `Series` rewrites the file, and an old library fails to load.

**A map is a lookup table.** You give it a key, it gives you a value. `map[SeriesID]Series` means the key is a `SeriesID` and the value is a `Series`.

| Code | What it does |
|---|---|
| `s.series[id]` | Reads a value. A missing key gives the zero value, not an error. |
| `v, ok := s.series[id]` | Reads a value and says whether the key was there. |
| `s.series[id] = v` | Writes a value. An existing key is replaced. |
| `delete(s.series, id)` | Removes a key. |
| `make(map[SeriesID]Series)` | Creates an empty map you can write to. |
| `for _, v := range s.series` | Visits every value. The order is not stable. |

A nil map can be read. A write to a nil map panics. The empty literal `map[SeriesID]Series{}` does the same job as `make`; both give you a map that accepts writes. That is why every store is built by a function that creates its maps first.

**A file keeps the date as text.** A `time.Time` holds a year, a month, a day and a zone. The file keeps one string, `2026-01-02T00:00:00Z`, so the format is visible when you open the file, and a bad date fails with the record ID in the message. `time.Parse(time.RFC3339, v.AddedAt)` turns that string back into a `time.Time`.

The program also sorts with `sort.Slice`. It takes the slice and a function that answers one question: does item `i` come before item `j`? Sorting is what makes the printed order the same on every run.

```go
package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"time"
)

type SeriesID string

type Series struct {
	ID      SeriesID
	Title   string
	AddedAt time.Time
}

type seriesV1 struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	AddedAt string `json:"addedAt"`
}

type fileV1 struct {
	Version int        `json:"version"`
	Series  []seriesV1 `json:"series"`
}

type Store struct {
	series map[SeriesID]Series
}

func NewStore() *Store {
	return &Store{series: map[SeriesID]Series{}}
}

func (s *Store) Load(data []byte) error {
	var f fileV1
	if err := json.Unmarshal(data, &f); err != nil {
		return fmt.Errorf("decode library: %w", err)
	}
	if f.Version != 1 {
		return fmt.Errorf("library version %d: want 1", f.Version)
	}
	for _, v := range f.Series {
		when, err := time.Parse(time.RFC3339, v.AddedAt)
		if err != nil {
			return fmt.Errorf("series %q date: %w", v.ID, err)
		}
		s.series[SeriesID(v.ID)] = Series{
			ID:      SeriesID(v.ID),
			Title:   v.Title,
			AddedAt: when,
		}
	}
	return nil
}

func (s *Store) Series() []Series {
	out := make([]Series, 0, len(s.series))
	for _, v := range s.series {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Title < out[j].Title })
	return out
}

func main() {
	data := []byte(`{
	  "version": 1,
	  "series": [
	    {"id": "local:blue-hour", "title": "Blue Hour", "addedAt": "2026-01-02T00:00:00Z"}
	  ]
	}`)

	store := NewStore()
	if err := store.Load(data); err != nil {
		fmt.Println("load failed:", err)
		return
	}
	fmt.Println("series:", len(store.Series()))
	for _, v := range store.Series() {
		fmt.Println("title:", v.Title, "added:", v.AddedAt.Format("2006-01-02"))
	}

	future := []byte(`{"version": 2, "series": []}`)
	fmt.Println("v2 load:", store.Load(future))
}
```

## Run this

```bash
go run main.go
```

## See this

```text
series: 1
title: Blue Hour added: 2026-01-02
v2 load: library version 2: want 1
```

## How it works

### Step 1: two types for one series

`Series` is the runtime type. `ID` is a `SeriesID`, and `AddedAt` is a `time.Time`. Every other package gets these strong types.

Inside the file, each row is a `seriesV1`. Its fields are plain strings. It exists so the file format can stay still while the runtime type moves.

If you tagged `Series` with JSON names and decoded into it directly, the file would change every time the runtime type changed. An old library file would stop loading. Two types cost you a copy loop and save you that failure.

### Step 2: struct tags name the file keys

```go
ID string `json:"id"`
```

The text in backticks is a **struct tag**. The `encoding/json` package reads it and uses `id` as the key in the file. Without a tag, the key would be `ID`, with a capital letter. Both work. Lower-case keys look like the rest of the JSON on the web, and they never collide with a Go field rename.

Tags do nothing else. They are not validation and not documentation for the screen.

### Step 3: the file holds a slice

`fileV1.Series` is a slice, not a map. A map would write each ID as a JSON key, which makes the file harder to read and harder to diff. The loader builds the map from the slice, one record at a time.

`Version` is the first field in the file on purpose. A future loader reads the version before it reads anything else.

Write the series as a map and each ID becomes a JSON key, so one missing comma in a long key list is invisible at a glance. Drop `Version` and a version 2 file fails only when some field turns out to be missing, far from the cause.

### Step 4: Unmarshal fills the file type

`json.Unmarshal(data, &f)` takes the bytes and a pointer to `fileV1`. It fills `f` field by field, matching JSON keys to tags. If the bytes are cut short mid-object, the call stops with `unexpected end of JSON input`.

A file cut in half is the common case here: an editor closed mid-write, and half an object reaches the loader.

The error is wrapped with `fmt.Errorf("decode library: %w", err)`. The reader then sees `decode library: unexpected end of JSON input`, which names the step that failed.

### Step 5: the version check comes before the data

`if f.Version != 1` refuses a file this code does not understand. Without that check, a version 2 file would load its series and silently drop every field that version 2 added.

Keep the check before the loop that reads records. A check after the loop has already trusted the bytes it was meant to reject, and the damage is done by the time the error appears. The user would lose data and see no error.

An error costs one click to report; a guess costs the reader a library they cannot get back.

### Step 6: parse once, when the file is read

`time.Parse(time.RFC3339, v.AddedAt)` reads the string and returns a `time.Time` or an error. `time.RFC3339` is the layout `2026-01-02T00:00:00Z`. A wrong date in one record fails the whole load, and the error names the record ID.

`s.series[SeriesID(v.ID)] = Series{...}` converts the plain string to a `SeriesID` and writes the map entry. `NewStore` already created the map, so the write is safe. For The store schema and load, step Step 6: parse once, when the file is read matters because without it the value is wrong and the program fails. ### Step 7: Series() copies and sorts

`Series()` builds a new slice from the map. The caller cannot change the map by changing the slice. `sort.Slice` orders the copy by title, so two runs print the same order.

Return the copy, not the map, and sort before you hand it out.

Sort the copy, never the map. A map has no order to sort, and a screen that sorts the shared map would change the store's data from a read.

## Your turn

1. Add `chapterV1` with `ID`, `SeriesID`, `Number` and `PageCount`. Give each field a lower camel case JSON tag. **Check:** this record decodes with no error: `{"id":"ch-1","seriesId":"local:blue-hour","number":1,"pageCount":20}`.
2. Add `Chapters map[string][]chapterV1` to `fileV1`. Put two chapters under one series key in the fixture. **Check:** the decoded map has two entries under that key.
3. Add a lab `Chapter` type for one chapter record, with an ID, a series ID, a number and a page count; the lab has no chapter record yet, so the next line cannot compile without it. Add `chapters map[SeriesID][]Chapter` to `Store` and create it in `NewStore`. Convert each `chapterV1` and append it under its `SeriesID`; the fixture number is a JSON number, so make it text with `strconv.Itoa`. **Check:** the printed chapter count is `2`.
4. Load one fixture with one series and two chapters, then load those same bytes again. **Check:** after each load the series count is `1` and the chapter count is `2`. Appending a second time doubles the chapters, so `Load` must start from empty maps or replace each chapter slice instead of appending to it.
5. In `~/code/yomu`, make `internal/library` and `store.go` with `package library` if they are new. Copy the JSON schema types, the store type, its constructor and `Load` from your lab into it. Change the store's series field to `[]domain.Series` and import `internal/domain`. The file holds types and decoding only. Add `PutProgress` to the store type now; the other methods the port asks for arrive in lessons 31 and 32, so the store does not satisfy the whole port yet. Lesson 32 adds `SaveTo` and `writeAtomic` to this same file. **Check:** `cd ~/code/yomu && go build ./...` compiles, and `store.go` has no write call and no Fyne import.

## Check your work

- [ ] `chapterV1` has four fields and four lower camel case tags.
- [ ] `fileV1` holds chapters, and the loader reads them.
- [ ] A store built by `NewStore` can be written to without a panic.
- [ ] Loading the same data twice leaves the counts unchanged.
- [ ] A version 2 file returns an error instead of loading.

## If it fails

- **`assignment to entry in nil map`:** the store was built as `&Store{}` instead of through `NewStore`. Create both maps in the constructor.
- **`json: cannot unmarshal string into Go struct field ... of type int`:** the file has `"pageCount": "20"`. Change the tag target to a string, or the file to a number. Pick one and keep it stable.
- **The chapter count is zero:** the JSON key is `chapters` and the tag says something else. Compare the tag text with the file character by character.
- **`parsing time "" as ...`:** a record has no `addedAt`, or the key is spelled `added_at`. Every record needs the field, or the loader must skip a missing date on purpose.
- **A chapter appears under the wrong series:** copy `SeriesID` from `chapterV1`, not from the series record in the loop.

## Next

[Lesson 31 ,  The store save and queries](31-store-save-and-query.md)
