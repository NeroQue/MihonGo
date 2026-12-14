# 35. PDF, images and covers

**Time:** 90 min
**Builds on:** [Lesson 34 — Folders and CBZ files](34-folders-and-cbz.md). You need: `Detect`, `Pages`, `ScanSeries`.

## What you build

A file extension is a hint. A `.cbz` can hold a PNG, and a `.pdf` can be a renamed ZIP. `formats.Detect` reads the first bytes and returns the kind, so the reader does not trust the name.

A cover is a choice with a fixed order: `cover.jpg`, `cover.jpeg`, `cover.png`, `cover.webp`, then the first image in chapter order. The shipped `cover.Find(series, chapters)` returns the path string. It returns `""` when nothing is found, and that is not an error; the grid draws a placeholder. `cover.CacheKey(path)` turns a cleaned path into a short key. `work.NewCache(maxBytes)` stores cover bytes and evicts the least recently used entry.

The lab builds a series folder with one cover and one page, finds the cover, keys it and puts an 8-byte value in a 10-byte cache. It prints the chosen file name, the key length and the cache count.

## Type this

`Find` checks the series folder for the four lower-case cover names in order. It then scans the chapters and returns the first image it finds. The return type is `string`, not `(string, error)`: no cover is an ordinary state, and the caller checks for `""` before it opens a file.

`CacheKey` cleans the path and hashes it with SHA-1. It returns the first eight bytes as hex, so the same file gets the same key after a restart. A key built from the displayed file name alone can collide when two series share `cover.jpg`.

`NewCache(maxBytes)` returns a `*work.Cache`. `Put` copies the bytes into a list node and evicts from the back when the byte total passes the limit. `Get` moves a hit to the front, so a cover the user keeps seeing stays. `Len` and `Bytes` report what the cache holds.

The cache key is not the cover path. The path can be long and can contain characters a file name should not; the hash is short and safe. The cache value is the image bytes, and the grid decodes them once.

```go
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"example.com/yomu/internal/cover"
	"example.com/yomu/internal/domain"
	"example.com/yomu/internal/work"
)

func main() {
	dir, _ := os.MkdirTemp("", "yomu-cover-")
	defer os.RemoveAll(dir)
	os.WriteFile(filepath.Join(dir, "cover.png"), []byte("png"), 0o644)
	os.WriteFile(filepath.Join(dir, "1.jpg"), []byte("jpg"), 0o644)

	series := domain.Series{ID: "local:blue", Title: "Blue Hour", LocalPath: dir}
	path := cover.Find(series, nil)
	fmt.Println("cover:", filepath.Base(path))
	fmt.Println("missing:", cover.Find(domain.Series{}, nil) == "")

	key := cover.CacheKey(path)
	fmt.Println("key length:", len(key))

	cache := work.NewCache(10)
	cache.Put(key, []byte("12345678"))
	fmt.Println("cache:", cache.Len(), "bytes:", cache.Bytes())
}
```

## Run this

```bash
go run main.go
```

## See this

```text
cover: cover.png
missing: true
key length: 16
cache: 1 bytes: 8
```

## How it works

### Step 1: `HasPrefix` compares bytes, not names

`bytes.HasPrefix(data, []byte("%PDF"))` checks the first four bytes of the file. `data` can come from a file header read of 16 bytes, so the check costs almost nothing even for a large file. The extension never enters the decision.

Pass the whole file and the check still works, but the read costs more than it needs to. Read the header, decide, then read the rest only for a format the app supports.

### Step 2: ZIP and PNG signatures carry control bytes

`PK\x03\x04` is the local file header of a ZIP. The `\x03\x04` part is not text; the backslash escape writes those exact byte values. A PNG header is `\x89PNG\r\n\x1a\n`, eight bytes that a text editor cannot show. Copy them exactly, because one wrong byte turns every PNG into `unknown`.

A ZIP entry and a whole ZIP file start with the same four bytes. That is why the reader opens the archive instead of trusting the signature for anything else.

### Step 3: the cover list is ordered, so the result is stable

`Find` tries names in a fixed order, and for each name it scans the list once. A map from name to page would lose the order. The fallback picks the first image in natural page order, which is the first page the reader would see anyway.

A wildcard match would be shorter to write and wrong. `cover-2024.jpg` would become the cover of every series that happens to hold that name, which is a surprise the reader cannot undo.

### Step 4: decode proves the image is real

`image.Decode` reads the header and returns an `image.Image`; `Bounds().Dx()` and `Dy()` give the size. The lab encodes a 1×1 PNG first, so the decode has real bytes to read. A signature check alone can pass on a truncated file, and the decode is what catches it. That check keeps a broken cover out of the cache. Cache the file before decoding and the grid stores the failure, then shows the grey box on every later start.

### Step 5: a missing cover is an error, not an empty string

`""` is a valid string, so a caller can pass it to the grid and draw a blank card without noticing. A caller that tests `if cover != ""` cannot tell a missing cover from a chosen one, so the mistake travels one layer further before it shows. Task 3 changes the result to `(string, error)` for that reason. An error forces the caller to choose a placeholder once, in one place.

A missing file and a file that is not an image both end here. The caller cannot tell them apart from an empty string, and the user sees the same grey card for two different problems.

## The shipped calls

These are the cover and cache calls this lesson builds. The gate compiles each type against the shipped package.

```go api
var _ func(domain.Series, []domain.Chapter) string = cover.Find
var _ func(string) string = cover.CacheKey
var _ func(int) *work.Cache = work.NewCache
```


## Your turn

1. In `internal/formats`, widen the image-name check to the JPEG, PNG, WebP and GIF extensions. Make `Detect` return `KindImage` for a WebP file. **Check:** `cover.webp` returns `KindImage`; a text file returns `KindUnknown`.
2. In `internal/cover/cover.go`, add a `Find` function that takes a series and its chapters. It looks for a lower-case cover image in the series folder, then for an image in a chapter folder. Return an empty string when none is found. **Check:** a series folder with `cover.jpg` returns that path; a folder with only `notes.txt` returns `""`.
3. Add a `CacheKey` function that takes a path. Hash the cleaned path and return the first eight bytes as hex. **Check:** the same path gives the same key; a different path gives a different key.
4. In `internal/work/cache.go` with `package work`, add a byte cache type. Give it a constructor with a byte limit, a get method, a put method, and methods for the entry count and byte total. Evict the least recently used entry when the byte limit is crossed. **Check:** a cache of 10 bytes keeps one 8-byte value and drops the older one.
5. Call `cover.Find` and `work.NewCache` from `main`. The cache key can be a short literal for now; Book 5 adds the real key. **Check:** `go build ./...` compiles and `go test ./internal/cover ./internal/work` passes.

## Check your work

- [ ] JPEG bytes are detected, not only the `.jpg` extension.
- [ ] `cover.png` is chosen when no JPEG cover exists.
- [ ] A missing cover returns `""`, and the grid draws its placeholder.
- [ ] The cover cache key changes when the file changes.

## If it fails

- **A renamed JPEG is `unknown`:** compare the first three bytes, not the file extension.
- **`cover.png` is skipped:** put it in the preferred-name list after `cover.jpg` and `cover.jpeg`.
- **The empty result reaches the image widget:** check for `""` at the call site and draw the placeholder.
- **The UI is slow on covers:** resize before caching and decode only the thumbnail, not the original.

## Next

[Lesson 36 — The first library rows](36-first-library-rows.md)
