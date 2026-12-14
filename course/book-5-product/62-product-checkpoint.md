# 62. Product checkpoint

**Time:** 45 min
**Builds on:** [Lesson 61 — Export and import](61-export-import.md), [Lesson 60 — Library updates](60-library-updates.md) and [Lesson 59 — Downloads: offline and resume](59-download-offline.md). You need: the whole product path, from the library to a backup.

## What you build

Book 5 added screens, search, the reader, progress, downloads, updates and backup. Each lesson had its own check, and each check passed on the day it was written. A product checkpoint asks a different question: do the parts still work together after all of them changed?

This lesson has no new lab program. The lab is the app. You run three commands that must exit `0`, then walk five paths by hand, and you write what you saw in `docs/QA.md`. A path that fails is a bug in an earlier lesson, and this is the moment to fix it, before Book 6 adds packaging on top.

The gate is **M5**. If a path fails, the milestone is not reached, and the next book starts from a broken base.

## Type this

Run the three gates in the app folder. They are the same gates CI will run.

These are the gates for the whole app; write the result in `docs/QA.md`.

The checkpoint touches six files. `internal/ui/library.go` holds the library state and rows. `internal/ui/series.go` holds the chapter rows and actions. `internal/reader/state.go` holds page movement. `internal/progress/store.go` saves the page and builds Continue and History. `internal/downloads/manager.go` owns the offline pages. `internal/backup/backup.go` exports and imports the library.

Every one of those files holds a model. The screens call the models, and a widget does not own the state.

```bash
go test ./... -count=1
go vet ./...
go test -race ./... -count=1
```

## Run this

```bash
go test ./... -count=1
```

## See this

This is a sample, not the full output. `go test` lists every package; packages without tests print `?`, and tested packages print `ok`. Your times differ.

```text
?   example.com/yomu/internal/app        [no test files]
?   example.com/yomu/internal/buildinfo  [no test files]
...
ok  example.com/yomu/internal/ui         0.010s
```

The tested packages include `cmd/yomu`, `backup`, `config`, `library`, `reader`, `stats` and `ui`. A failed package prints `FAIL` and a nonzero exit status.

## How it works

### Step 1: the three commands cover three kinds of failure

`go test ./...` runs the unit tests. `go vet ./...` finds code that compiles and is still wrong, such as a format string with the wrong verb. `go test -race ./...` runs the tests again with the race detector, which finds two goroutines touching one value. A screen can look right and still fail the third command.

### Step 2: the search path proves the sources

Searching two sources and opening a result proves that the interface from Lesson 39 has two real implementations and that the router carries the series ID. A search that returns rows but opens the wrong series is a routing bug, not a source bug.

### Step 3: the restart proves the store

Reading a chapter and reopening the app tests the write path, the schema and the load path in one move. If the page returns but the chapter list is empty, the save wrote progress without the chapter and the schema needs a look.

### Step 4: the offline path proves the download folder

Turning the network off is the only honest test of offline reading. A page that comes from a cache warm from the last minute looks like a download. With the network off, every page must come from disk.

### Step 5: the backup path proves the merge

Exporting and importing into a second library tests the whole round trip. The count before and after must match, and no series may appear twice. A duplicate means the import compared titles and the IDs did not match.

## Your turn

Do these groups in order. Stop at the first failure and fix it before the next group.

1. Run the three gates in the app folder: `go test ./... -count=1`, `go vet ./...` and `go test -race ./... -count=1`. **Check:** every command exits `0`; run `mkdir -p docs`, then write the result in `docs/QA.md`.
2. Search two sources, open a result, and open one chapter from the series screen. **Check:** the series screen lists the chapters and the reader opens the chapter you clicked.
3. Read one chapter, close the app, and reopen it. Then switch to RTL and webtoon. **Check:** the saved page returns; RTL reverses the pair order; webtoon scrolls page by page.
4. Download one chapter, turn off the network, and read every page. Then check Continue and History. **Check:** the whole chapter opens offline; Continue shows the last unfinished series; History shows the finished chapter.
5. Export a backup. Import it into a second library and reload that library. **Check:** the series count is unchanged and no series appears twice.

## Check your work

- [ ] The three gates pass without using the test cache.
- [ ] Every library, reader and download path in the list was used by hand.
- [ ] Offline reading used a complete downloaded chapter.
- [ ] The imported backup survived a restart without duplicates.

## If it fails

- **A gate fails:** copy the first failing package and test name into `docs/QA.md`; fix it before you continue.
- **A page does not resume:** check that `Close` flushed progress and that the saved chapter ID still exists.
- **Offline reading falls back to the network:** the chapter is not complete; check every page with `os.Stat` and a non-zero size.
- **The imported backup duplicates a series:** merge by ID and keep the existing record; do not append blindly.

## Next

[Lesson 63 — Table tests and fakes](../book-6-ship/63-table-tests.md)
