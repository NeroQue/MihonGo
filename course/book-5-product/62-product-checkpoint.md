# 62. Product checkpoint

**Time:** 45 min
**Builds on:** [Lesson 61 — Export and import](61-export-import.md), [Lesson 60 — Library updates](60-library-updates.md) and [Lesson 59 — Downloads: offline and resume](59-download-offline.md). You need: the whole product path, from the library to a backup.

## Type this

Run the three gates in the app folder. They are the same gates CI will run.

These are the gates for the whole app; write the result in `docs/QA.md`.

The checkpoint touches six files. `internal/ui/library.go` holds the library state and rows. `internal/ui/series.go` holds the chapter rows and actions. `internal/reader/state.go` holds page movement. `internal/progress/store.go` saves the page and builds Continue and History. `internal/downloads/manager.go` owns the offline pages. `internal/backup/backup.go` exports and imports the library. The screens call these models; a widget does not own the state.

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
