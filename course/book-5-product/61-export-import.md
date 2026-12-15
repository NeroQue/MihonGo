# 61. Export and import

**Time:** 60 min
**Builds on:** [Lesson 31 ,  The store save and queries](../book-3-core/31-store-save-and-query.md) and [Lesson 57 ,  Progress and history](57-progress-history.md). You need: the store data and the progress records.

## What you build

![61-export-import](../images/61-export-import.png)

A reader who has spent a year adding series wants a copy they can move to another machine. A backup is a JSON file with a name and a version, holding the series, the chapters and the reading progress.

Import is the harder half. The file can come from an older version, from a different library, or from the same library twice. Merging must add what is new, keep what exists, and never create a second copy of a series that is already there.

The lab exports two series and imports them into a library that already has one. The app file is `internal/backup/backup.go`, and the atomic writer from Lesson 32 writes the result.

## Type this

A reader who has spent a year adding series wants a copy that survives a new machine, a new disk, or a mistake with a delete key.

A **backup** is one JSON file that holds everything the reader built. `Series` is the series record in the lab, `Progress` is one reading position, and `Backup` wraps both with a format name and a version number. `Format` answers "is this one of the app's files?", `Version` answers "can this build read it?", and the two lists carry the data.

Import is the hard half. The file may come from an older build, from a different library, or from this same machine twice, and a wrong merge cannot be undone by hand once the old copy is gone. A merge that overwrites would let an old copy rename a series the reader fixed last week. A merge that appends would create a second copy of every series.

The rule is one line: keep what exists, add what is new. The program shows both halves, export and merge, with a library that already holds one of the two series.

Type the program in a new folder as `main.go`. The app file is `internal/backup/backup.go`.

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

`Format: "yomu-backup"` and `Version: 1` are the first two checks on import. The type is `Backup`, and those two fields sit above the lists on purpose.

Without the format check, a settings file or a chapter list would pass as a backup and half-load. Without the version check, a version 2 file loses every field this build has never heard of, and the reader sees an empty library with no error.

### Step 2: the export is a struct, not a hand-built string

`json.Marshal` takes the `Backup` value and writes the fields with their tags. Titles with a quote, a newline or a non-Latin script are escaped by the encoder.

Build the string by hand and a title like `Blue "Hour"` produces a file that no longer parses. The reader finds out at import, months later, when the old copy is the only one left.

### Step 3: existing series win

The merge checks `haveSeries[s.ID]` and skips the record when the key exists.

An import that overwrote `Series` would let a stale backup rename a series the reader fixed last week, and the reader has no way to know which title was the good one. Adding is safe; replacing is a decision the reader has not made. Skip the check and the wrong title wins, which the reader cannot undo. The count in the output is the evidence: one added, one kept.

### Step 4: progress follows its series

The lab's `Import` adds progress whenever `haveProgress` lacks the ID, so it never reads `haveSeries`. That works only because the file's progress belongs to series the file adds.

The app must check the series map. A record for a missing series is a row the Continue list fails to show, and it stays in the file forever. Import twice and the file grows with orphans nobody can see. The check is cheap and it keeps the file honest. Task 3 asks for it.

### Step 5: a merge is not finished until it is saved

The merge changes the maps in memory, and one `Save` writes them at the end.

Save per record and a crash halfway leaves half a library on disk, with no marker that the rest is missing. Lesson 32 solved that for one save with a temporary file and a rename; the import reuses the same writer for the same reason.

### Step 6: the output is the contract

The lab's `Export` and `Import` print two lines: the export counts, then the import counts with the error. The second line is the merge report: one series added, one kept and one progress record added. A record added twice would read two series and the kept count would drop. Two runs print the same two lines, so the counts are what the check compares.

That is the whole claim of the lesson, and these two lines are what the app test asserts later.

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

[Lesson 62 ,  Product checkpoint](62-product-checkpoint.md)
