# M1 — Library (after Lesson 36)

## What works

Folders and CBZ files in your library directory appear as covers. A click opens the chapter list. Settings persist across restarts. A crash during a save does not erase the library.

## Files you should have

- `internal/domain/series.go`, `chapter.go`, `pageref.go`
- `internal/library/store.go` with `PutSeries`, `PutChapter`, `Series`, `Chapters`, `Save`, `Load`
- `internal/formats/formats.go` with `scanFolder`, `scanCBZ`
- `internal/config/config.go` with `ConfigDir`, `DataDir`, `LibraryDir`, `Load`
- `internal/cover/cover.go` with `chooseCover`

## Check

```
go test ./internal/...
go run ./cmd/yomu
```

Add a folder with `1.jpg`, `2.jpg`, `10.jpg`. The cover appears. The chapter list shows `1 2 10`, not `1 10 2`.

## Common gap

If chapters print `1 10 2`, the sort compares strings. Convert with `strconv.Atoi` first.