# 35. PDF, images and covers

**Time:** 90 min
**Builds on:** [Lesson 34 — Folders and CBZ](34-folders-and-cbz.md). You need: the scanner, `PageRef`, and the image names it returns.

## Type this

A file extension is a hint, not a fact. A `.cbz` can be a PNG. A `.pdf` can be a renamed ZIP. Read the first bytes and decide. The same rule picks a cover: `cover.jpg`, then `cover.png`, then the first image.

This program detects three formats, decodes a 1×1 PNG, and chooses a cover from names. In the app, detection goes in `internal/formats/formats.go` and cover choice in `internal/cover/cover.go`.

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

func chooseCover(names []string) string {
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
	fmt.Println("cover:", chooseCover([]string{"001.jpg", "cover.png", "cover.jpg"}))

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

## Your turn

1. Add JPEG detection to `detect`: the first three bytes are `0xff 0xd8 0xff`. **Check:** a small JPEG byte slice prints `image`; a text slice prints `unknown`.
2. Add `cover.png` to the cover search after the JPEG names. **Check:** a list with only `cover.png` returns that name.
3. Make `chooseCover` return `(string, error)`. Return a clear error when no image is found. **Check:** `[]string{"notes.txt"}` prints an error and no empty name.
4. In the app, resize a cover to 320 px wide before caching it. Use the series ID and file modification time as the cache key. **Check:** the grid never decodes a 4000 px image at full size.

## Check your work

- [ ] JPEG bytes are detected, not only the `.jpg` extension.
- [ ] `cover.png` is chosen when no JPEG cover exists.
- [ ] A missing cover returns an error instead of `""`.
- [ ] The cover cache key changes when the file changes.

## If it fails

- **A renamed JPEG is `unknown`:** compare the first three bytes, not the file extension.
- **`cover.png` is skipped:** put it in the preferred-name list after `cover.jpg` and `cover.jpeg`.
- **The empty result is treated as success:** return an error from `chooseCover` and check it at the call site.
- **The UI is slow on covers:** resize before caching and decode only the thumbnail, not the original.
