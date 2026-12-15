# 62. Product checkpoint

**Time:** 45 min
**Builds on:** [Lesson 61 ,  Export and import](61-export-import.md), [Lesson 60 ,  Library updates](60-library-updates.md) and [Lesson 59 ,  Downloads: offline and resume](59-download-offline.md). You need: the whole product path, from the library to a backup.

## What you build

![62-product-checkpoint](../images/62-product-checkpoint.png)

Book 5 added screens, search, the reader, progress, downloads, updates and backup. Each lesson had its own check, and each check passed on the day it was written. A product checkpoint asks a different question: do the parts still work together after all of them changed?

This lesson has no new lab program. The lab is the app. You run three commands that must exit `0`, then walk five paths by hand, and you write what you saw in `docs/QA.md`. A path that fails is a bug in an earlier lesson, and this is the moment to fix it, before Book 6 adds packaging on top.

The gate is **M5**. If a path fails, the milestone is not reached, and the next book starts from a broken base.

## Type this

Book 5 ends with a finished product, and no one has checked it as a whole. Each lesson so far tested one piece in its own folder. The pieces work alone; the product is what the reader uses.

The checkpoint runs three gates in the app folder. `go test ./...` runs the unit tests. `go vet ./...` reads the code for mistakes that still compile, such as a format string with the wrong verb. `go test -race ./...` runs the same tests with the race detector, which catches two goroutines touching one value.

The gates are commands, not new code, so the program block below is the three commands. CI in Lesson 65 runs the same three, which is the point: a check that only works on one laptop is not a check.

The checkpoint touches six app files. The library screen draws rows from a pure function, the series screen lists chapters, the reader moves pages, the progress store saves the place, the download manager owns offline pages, and the backup merges a file. Each of those is a model the screens call.

A wrong result here is not a compile error. The app runs, the screen looks right, and a page comes back wrong after a restart. The three gates are how you find that before a user does.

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

### Step 1: three commands cover three kinds of failure

`go test ./...` runs every package and reports each failure. Add `-failfast` if you want it to stop at the first one. `go vet ./...` reports code that compiles and is still wrong, such as a format string with the wrong verb or a lock copied by value.

The `-count=1` flag skips the test cache. Without it, a run can report a pass from an hour ago and hide a change you just made.

`go test -race ./...` runs the tests again with the race detector. A screen can look right, pass the first two commands, and still fail here when two goroutines touch one value.

### Step 2: the search path proves the sources

Searching two sources and opening a result proves that the [interface](../reference/glossary.md#interface) from Lesson 39 has two real implementations and that the router carries the series ID.

A `Search` that returns rows but opens the wrong series is a routing bug, not a source bug. Without this step, both sources can pass their own tests and still be wired to the same button.

### Step 3: the restart proves the store

Reading a chapter and reopening the app tests the write path, the schema and the load path in one move. The same page number must come back from `Store`.

If the page returns but the chapter list is empty, the save wrote progress without the chapter and the schema needs a look. No unit test sees this, because each package is right and the order between them is wrong.

### Step 4: the offline path proves the download folder

Turning the network off is the only honest test of offline reading. A page that comes from a cache warmed a minute ago looks exactly like a download.

With the network off, every page must come from disk. A blank page here means the reader chose the remote source, and `complete` from Lesson 59 answered for the wrong chapter. For Product checkpoint, step Step 4: the offline path proves the download folder matters because without it the value is wrong and the program fails. ### Step 5: the backup path proves the merge

Exporting and importing into a second library tests the whole round trip: the writer, the format check and the merge. The `Backup` file is the only thing that moves.

The count before and after must match, and no series may appear twice. A duplicate means the import compared titles instead of IDs, and the reader gets two copies of one series with different progress.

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

[Lesson 63 ,  Table tests and fakes](../book-6-ship/63-table-tests.md)
