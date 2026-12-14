# 35. PDF, images and covers

**Time:** 90 min
**Builds on:** [Lesson 34 — Folders and CBZ](34-folders-and-cbz.md). You need: the scanner, `PageRef`, and the image names it returns.

## What you build

Lesson 34 gave you page names from a folder and from an archive. It trusted the extension. That trust is misplaced. A `.cbz` can be a PNG with a new name, and a `.pdf` can be a renamed ZIP. The reader must look at the bytes.

Every format has a **signature**: a few fixed bytes at the start of the file. A PDF starts with `%PDF`. A ZIP starts with `PK`, then two bytes. A PNG starts with an eight-byte header. Signatures do not lie, because the program that wrote the file had to write them to be read.

You also choose a cover. The rules are ordered: `cover.jpg`, then `cover.jpeg`, then `cover.png`, then the first image in the list. An ordered list means every series gets the same cover on every machine, and a user who adds a proper cover file gets it without a setting.

The shipped `cover.Find(series, chapters)` returns the path string. An empty string means no cover, and that is not an error; the grid draws its placeholder. `cover.CacheKey(path)` turns a cleaned path into a short key. `work.NewCache(maxBytes)` makes the byte cache, and `Get`/`Put` move cover bytes through it.

PDF support is a licence question, not a coding question. The usual Go PDF library is AGPL or paid. The app keeps PDF off, prints a clear error, and leaves the decision recorded in `docs/adr/`. You build detection and covers here. You do not add the dependency.

## Type this

A file extension is a hint, not a fact. A `.cbz` can hold a PNG. A `.pdf` can be a renamed ZIP. Read the first bytes and decide, because the name is chosen by whoever made the file and it can be wrong.

The same rule picks a cover. The shipped `cover.Find` tries `cover.jpg`, then `cover.jpeg`, then `cover.png`, then the first image in page order. It returns an empty string for a missing cover, and the grid draws one placeholder instead of a blank card.

`detect` compares prefixes with `bytes.HasPrefix`. `%PDF`, `PK\x03\x04` and the PNG signature are fixed byte sequences. `image.Decode` then proves the bytes are a real image, since a signature alone can pass on a truncated file.

In the app, detection goes in `internal/formats/formats.go` and cover choice in `internal/cover/cover.go`.

```go
package main

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
)

func detect(data []byte) string {
	switch {
	case bytes.HasPrefix(data, []byte("%PDF")):
		return "pdf"
	case bytes.HasPrefix(data, []byte("PK\x03\x04")):
		return "cbz"
	case bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")):
		return "image"
	case bytes.HasPrefix(data, []byte("\xff\xd8\xff")):
		return "image"
	default:
		return "unknown"
	}
}

func Find(names []string) string {
	for _, want := range []string{"cover.jpg", "cover.jpeg", "cover.png"} {
		for _, name := range names {
			if name == want {
				return name
			}
		}
	}
	for _, name := range names {
		if detectName(name) == "image" {
			return name
		}
	}
	return ""
}

func detectName(name string) string {
	lower := name
	if len(lower) >= 4 {
		lower = lower[len(lower)-4:]
	}
	if lower == ".jpg" || lower == "jpeg" || lower == ".png" {
		return "image"
	}
	return "unknown"
}

func main() {
	var buf bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	_ = png.Encode(&buf, img)
	pngData := buf.Bytes()

	fmt.Println("pdf:", detect([]byte("%PDF-1.7")))
	fmt.Println("zip:", detect([]byte("PK\x03\x04")))
	fmt.Println("png:", detect(pngData))
	decoded, _, err := image.Decode(bytes.NewReader(pngData))
	fmt.Println("size:", decoded.Bounds().Dx(), "x", decoded.Bounds().Dy(), "error:", err)
	fmt.Println("cover:", Find([]string{"001.jpg", "cover.png", "cover.jpg"}))

	pdfSupported := false
	fmt.Println("pdf supported:", pdfSupported)
}
```

`bytes.HasPrefix` compares the first bytes. `%PDF` is the PDF signature. `PK\x03\x04` is the ZIP local header. A PNG starts with a fixed 8-byte signature.

PDF support is a **licence decision**, not only a code decision. The common Go PDF library is AGPL or paid. This course keeps PDF off by default and shows a clear error. You can add a permissive reader later and record the decision in `docs/adr/`.

## Run this

```bash
go run main.go
```

## See this

```text
pdf: pdf
zip: cbz
png: image
size: 1 x 1 error: <nil>
cover: cover.jpg
pdf supported: false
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
