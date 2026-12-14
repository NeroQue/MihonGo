# 30. The store schema and load

**Time:** 75 min
**Builds on:** [Lesson 28 — IDs, validation and dates](28-ids-and-validation.md). You need: `SeriesID`, `Series`, `Chapter`, and the rule that a save must survive a crash.

## Type this

The file on disk is not the runtime type. It has a version, and it stores only simple fields. A **schema** is the shape of that file. `fileV1` is version 1.

## New idea: a map

The store keeps series in a **map**. A map is a lookup table: you give it a key, and it gives you a value. `map[SeriesID]Series` means "the key is a `SeriesID`, the value is a `Series`".

- `s.series[id]` reads a value. If the key is missing, you get the zero value. Use `v, ok := s.series[id]` when you must know whether it was there.
- `s.series[id] = v` writes a value. The key is replaced if it already exists.
- `delete(s.series, id)` removes a key.
- `for _, v := range s.series` visits every value, but the order is **not** stable. Sort the result before you show it.
- A nil map can be read, but a write to a nil map panics. `NewStore` creates the map with `make` before any write.

This program loads a fixed JSON document into a store. In the app, the schema goes in `internal/library/store.go`.

```go
package main

import (
	"encoding/json"
	"fmt"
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

func main() {
	data := []byte(`{
	  "version": 1,
	  "series": [
	    {"id": "local:blue-hour", "title": "Blue Hour", "addedAt": "2026-01-02T00:00:00Z"}
	  ]
	}`)

	store := NewStore()
	fmt.Println("load:", store.Load(data))
	fmt.Println("version:", 1)
	fmt.Println("series:", len(store.series))
	for _, s := range store.series {
		fmt.Println("title:", s.Title)
	}
}
```

`json.Unmarshal` fills `fileV1`, not `Series`. The dates are strings in JSON, so you parse them once at the boundary. The runtime map uses `SeriesID`, so a plain string cannot slip in later.

The app's `fileV1` in `internal/library/store.go` stores chapters under a series ID, not in one flat slice. That keeps the lookup cheap and matches the runtime map.

## Run this

```bash
go run main.go
```

## See this

```text
load: <nil>
version: 1
series: 1
title: Blue Hour
```

## Your turn

1. Define `chapterV1` with `ID`, `SeriesID`, `Number` and `PageCount`. Give each field a `json` tag in lower camel case. **Check:** the struct compiles and the tags match the JSON in the lab.
2. Add `Chapters map[string][]chapterV1` to `fileV1`. Add two chapters under one series key in the fixture JSON. **Check:** `json.Unmarshal` fills both entries under that key and reports no error.
3. Add `chapters map[SeriesID][]Chapter` to `Store`; create it in `NewStore`. Convert each `chapterV1` and append it under its `SeriesID`. **Check:** the printed chapter count is `2`.
4. Load the same data twice into a fresh store. **Check:** the count is still `2`; you replace the maps, not append to global state.
5. Put the schema in `internal/library/store.go`. **Check:** the file has data types and decoding only; no mutex, file write or Fyne widget.

## Check your work

- [ ] `chapterV1` has all four fields and lower-case JSON tags.
- [ ] `fileV1` has a `Chapters` slice.
- [ ] The chapter map is created before the first write.
- [ ] A fresh load prints two chapters and a restart does not duplicate them.

## If it fails

- **`assignment to entry in nil map`:** create the map in `NewStore` with `make`.
- **The count is zero:** the JSON key is `chapters` but the struct tag says something else; match them exactly.
- **The chapter has no series:** copy `SeriesID` from the JSON into the runtime `Chapter`.
- **A mutex or widget appears in the schema:** remove it. The schema is only the on-disk shape.
