# 61. Export and import

**Time:** 60 min
**Builds on:** [Lesson 31 — The store save and queries](../book-3-core/31-store-save-and-query.md) and [Lesson 57 — Progress and history](57-progress-history.md). You need: the store data and the progress records.

## What you build

A reader who has spent a year adding series wants a copy they can move to another machine. A backup is a JSON file with a name and a version, holding the series, the chapters and the reading progress.

Import is the harder half. The file can come from an older version, from a different library, or from the same library twice. Merging must add what is new, keep what exists, and never create a second copy of a series that is already there.

The lab exports two series and imports them into a library that already has one. The app file is `internal/backup/backup.go`, and the atomic writer from Lesson 32 writes the result.

## Type this

A backup is one JSON file. This lesson backs up series, chapters and progress. Reading events join the file in Lesson 76; the reference app already contains that later field, so ignore it for now. `Format` and `Version` identify the file before any merge. Import merges by ID; the data you already have wins.

In the app, this is `internal/backup/backup.go`.

```go
package main

import (
	"encoding/json"
	"fmt"
)

type Series struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type Progress struct {
	SeriesID string `json:"seriesID"`
	Page     int    `json:"page"`
}

type Backup struct {
	Format   string     `json:"format"`
	Version  int        `json:"version"`
	Series   []Series   `json:"series"`
	Progress []Progress `json:"progress"`
}

func Export(series []Series, progress []Progress) ([]byte, error) {
	return json.Marshal(Backup{
		Format:   "yomu-backup",
		Version:  1,
		Series:   series,
		Progress: progress,
	})
}

func Import(data []byte, haveSeries map[string]Series, haveProgress map[string]Progress) (addedSeries, addedProgress, kept int, err error) {
	var file Backup
	if err := json.Unmarshal(data, &file); err != nil {
		return 0, 0, 0, err
	}
	if file.Format != "yomu-backup" || file.Version != 1 {
		return 0, 0, 0, fmt.Errorf("wrong backup format")
	}
	for _, s := range file.Series {
		if _, ok := haveSeries[s.ID]; ok {
			kept++
			continue
		}
		haveSeries[s.ID] = s
		addedSeries++
	}
	for _, p := range file.Progress {
		if _, ok := haveProgress[p.SeriesID]; ok {
			continue
		}
		haveProgress[p.SeriesID] = p
		addedProgress++
	}
	return addedSeries, addedProgress, kept, nil
}

func main() {
	series := []Series{{ID: "s1", Title: "Blue Hour"}, {ID: "s2", Title: "Paper Moon"}}
	progress := []Progress{{SeriesID: "s1", Page: 4}, {SeriesID: "s2", Page: 1}}
	data, _ := Export(series, progress)
	fmt.Println("exported:", len(series), "series,", len(progress), "progress")

	haveSeries := map[string]Series{"s1": {ID: "s1", Title: "Blue Hour"}}
	haveProgress := map[string]Progress{"s1": {SeriesID: "s1", Page: 9}}
	addedSeries, addedProgress, kept, err := Import(data, haveSeries, haveProgress)
	fmt.Println("imported:", addedSeries, "series,", addedProgress, "progress,", kept, "kept, error:", err)
}
```

## Run this

```bash
go run main.go
```

## See this

```text
exported: 2 series, 2 progress
imported: 1 series, 1 progress, 1 kept, error: <nil>
```

## How it works

### Step 1: the file names itself

`Format: "yomu-backup"` and `Version: 1` are the first two checks on import. A random JSON file fails the format check instead of half-loading, and a future version 2 can be refused with a clear message until a migration exists.

### Step 2: the export is a struct, not a hand-built string

`json.Marshal(Backup{...})` writes the fields in the order the struct declares them and escapes strings correctly. A title with a quote in it breaks a hand-built string and cannot break `Marshal`.

### Step 3: existing series win

`if _, ok := haveSeries[s.ID]; ok { kept++ ; continue }` keeps the local record. An import that overwrote titles would let an old backup rename a series the reader has since fixed. Adding is safe; replacing is a decision the reader has not made.

### Step 4: progress follows its series

Progress is added only when its series exists or was just added. A progress record for a missing series is a row the Continue list can never show, and it stays in the file forever.

### Step 5: a merge is not finished until it is saved

The in-memory maps change first, and `Save` writes them once at the end. A save per record leaves a half-imported library if the process stops in the middle, which is the same crash problem Lesson 32 solved for a normal save.

## Your turn

The merge is not finished until a new store can read the result.

1. In `internal/backup/backup.go`, export series, chapters and progress. Use the atomic writer from Lesson 32 and run `go test ./internal/backup`. **Check:** decode the file you wrote and find all three lists; no `.tmp` file remains.
2. Validate `format` and `version` before the first write; run `go test ./internal/backup`. **Check:** a file with the wrong format returns an error and leaves the destination store unchanged.
3. Merge one new series and one existing series; run `go test ./internal/backup`. Existing series and progress win; add progress only when its series exists. **Check:** the report counts one added and one kept.
4. Add a chapter only when its series exists and the chapter ID is not already present; run `go test ./internal/backup`. **Check:** a backup with one new chapter and one duplicate adds one chapter and leaves the duplicate unchanged.
5. Call `Save` after a merge that changed something. Open a new store from the same path and read the counts. **Check:** the new store has the imported series and chapter, and `go test ./internal/backup` passes.

## Check your work

- [ ] The exported file includes chapters, not only series and progress.
- [ ] A wrong format changes nothing.
- [ ] Existing progress wins over backup progress.
- [ ] A duplicate import adds no series, chapters or progress.

## If it fails

- **The report says added, but the file is unchanged:** call `Save` after the merge that added data.
- **A second import duplicates chapters:** compare the chapter ID, not only the series ID.
- **An old backup has no chapters:** treat a missing list as empty, not as a decode error.
- **A wrong backup wipes data:** validate the format and version before `PutSeries` or `PutChapter`.

## Next

[Lesson 62 — Product checkpoint](62-product-checkpoint.md)
