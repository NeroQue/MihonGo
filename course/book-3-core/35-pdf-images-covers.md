# 35. PDF, images and covers

**Time:** 90 min
**Builds on:** [Lesson 34 — Folders and CBZ files](34-folders-and-cbz.md). You need: `Detect`, `Pages`, `ScanSeries`.

## What you build

A file extension is a hint. A `.cbz` can hold a PNG, and a `.pdf` can be a renamed ZIP. `formats.Detect` reads the first bytes and returns the kind, so the reader does not trust the name.

A cover is a choice with a fixed order: `cover.jpg`, `cover.jpeg`, `cover.png`, `cover.webp`, then the first image in chapter order. The shipped `cover.Find(series, chapters)` returns the path string. It returns `""` when nothing is found, and that is not an error; the grid draws a placeholder. `cover.CacheKey(path)` turns a cleaned path into a short key. `work.NewCache(maxBytes)` stores cover bytes and evicts the entry used longest ago.

The lab builds a series folder with one cover and one page, finds the cover, keys it and puts an 8-byte value in a 10-byte cache. It prints the chosen file name, the key length and the cache count.

## Type this

`Find` checks the series folder for the four lower-case cover names in order. It then scans the chapters and returns the first image it finds. The return type is `string`, not `(string, error)`: no cover is an ordinary state, and the caller checks for `""` before it opens a file.

`CacheKey` cleans the path and hashes it with SHA-1. It returns an eight-byte hex prefix, so the same file gets the same key after a restart. A key built from the displayed file name alone can collide when two series share `cover.jpg`.

`NewCache(maxBytes)` returns a `*work.Cache`. `Put` copies the bytes into a list node and evicts from the back when the byte total passes the limit. `Get` moves a hit to the front, so a cover the user keeps seeing stays. `Len` and `Bytes` report what the cache holds.

The cache key is not the cover path. The path can be long and can contain characters a file name should not; the hash is short and safe. The cache value is the image bytes, and the grid decodes them once.

Stay in `$HOME/yomu-book3` and replace `main.go` with this program.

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

### Step 1: Find checks the series folder first

`cover.Find(series, chapters)` looks in `series.LocalPath` for `cover.jpg`, then `cover.jpeg`, `cover.png` and `cover.webp`. The first file that exists and is not a folder wins. The program writes `cover.png` and prints that base name. The order is part of the contract: two machines with the same files must choose the same cover, or the grid changes when the user moves the library. A path that exists but is a folder is skipped, and a permission error is treated as no file, so the search moves to the next name instead of stopping the screen.

### Step 2: a miss is an empty string

When the series folder has no cover, `Find` scans the chapters for the first image. If neither place has one, it returns `""`. The program calls `Find` with an empty series and prints `true` for the miss. There is no error value because a missing cover is normal. The caller checks for `""` and draws the placeholder; treating the miss as an error would fill the screen with failures for every series without art.

### Step 3: CacheKey hashes the path

`cover.CacheKey(path)` cleans the path and hashes it with SHA-1, then keeps the first eight bytes as hex. The program prints a length of `16`. The same file gives the same key after a restart, and two files with the same base name in different folders get different keys. The key is short and safe for a file name; the full path is not.

If the key used only the base name, two series with `cover.png` would share a cache entry and one cover would appear on the other series. The failure is a collision: two paths map to one key, and one cover replaces the other. The hash makes that collision unlikely, and the screen shows no error when it happens; the wrong cover appears with no warning. The user cannot tell which file is wrong.

### Step 4: the cache evicts by bytes

`work.NewCache(10)` makes a cache with a ten-byte limit. `Put` adds an eight-byte value and `Len` reports `1`; `Bytes` reports `8`. A second value would push the total past ten and evict the least recently used entry. `Get` moves a hit to the front, so a cover the user keeps seeing stays. The limit counts bytes, not entries, because images differ in size.

### Step 5: the program cleans up

`os.MkdirTemp` creates the series folder and `defer os.RemoveAll` removes it after `main`. The cache lives in memory and dies with the process. The program prints only stable values: the base name, a boolean, a key length and two counts. A temporary absolute path would change on every run and break the committed `See this` output. A leftover folder fills the temp disk and makes the next run read stale files.

## Your turn

1. In `internal/formats`, widen the image-name check to the JPEG, PNG, WebP and GIF extensions. Make `Detect` return `KindImage` for a WebP file. **Check:** `cover.webp` returns `KindImage`; a text file returns `KindUnknown`.
2. In `internal/cover/cover.go`, add a `Find` function that takes a series and its chapters. It looks for a lower-case cover image in the series folder, then for an image in a chapter folder. Return an empty string when none is found. **Check:** a series folder with `cover.jpg` returns that path; a folder with only `notes.txt` returns `""`.
3. Add a `CacheKey` function that takes a path. Hash the cleaned path and return an eight-byte hex prefix. **Check:** the same path gives the same key; a different path gives a different key.
4. In `internal/work/cache.go` with `package work`, add a byte cache type. Give it a constructor with a byte limit, a get method, a put method, and methods for the entry count and byte total. Evict the entry used longest ago when the byte limit is crossed. **Check:** a cache of 10 bytes keeps one 8-byte value and drops the older one.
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
