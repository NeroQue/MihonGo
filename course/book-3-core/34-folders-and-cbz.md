# 34. Folders and CBZ

**Time:** 90 min
**Builds on:** [Lesson 33 — Settings and paths](33-settings-and-paths.md). You need: a library folder and a config.

## What you build

A series folder can hold chapters as loose images or as `.cbz` files. Both must give one ordered page list. `os.ReadDir` sorts names as text, so page ten would come second; the reader would show it there.

The shipped `internal/formats` package has three entry points. `Detect(path)` reads the first bytes and returns a `Kind`: folder, CBZ, PDF or image. `Pages(path)` returns `[]domain.PageRef` with `Index` from zero. `ScanSeries(root)` returns one `domain.Series` and its `[]domain.Chapter`, with a page count for each chapter.

The lab builds a series folder with one chapter, scans it, and prints the kind, the chapter count and the page indexes. No files of your own are needed.

## Type this

`Detect` opens the path and reads the first bytes. A folder returns `KindFolder`. A ZIP header returns `KindCBZ`, a PDF header returns `KindPDF`, and an image name returns `KindImage`. The extension alone is not trusted.

`Pages` takes one chapter path. For a folder it lists image files; for a CBZ it opens the archive and lists its image entries. Both lists go through the same natural sort, so page two appears first. `Index` is set after the sort, starting at `0`.

`ScanSeries` takes the series root. It creates a `domain.Series` with `domain.LocalSeriesID`, then walks the child folders or files. Each chapter gets `domain.ParseChapterNumber`, its page count and its local path. The result is the value the library store saves.

Each function returns its result and an error. The caller checks the error before it uses the slice or the series. A missing folder, a bad ZIP, or an unreadable image is a failure the screen can show, not a panic.

Stay in `$HOME/yomu-book3` and replace `main.go` with this program.

```go
package main

import (
	"fmt"
	"os"
	"path/filepath"

	"example.com/yomu/internal/formats"
)

func main() {
	dir, _ := os.MkdirTemp("", "yomu-scan-")
	defer os.RemoveAll(dir)
	ch := filepath.Join(dir, "Chapter 1")
	os.MkdirAll(ch, 0o755)
	for _, name := range []string{"1.jpg", "2.jpg", "10.jpg"} {
		os.WriteFile(filepath.Join(ch, name), []byte("image"), 0o644)
	}

	kind, err := formats.Detect(dir)
	fmt.Println("kind:", kind, "error:", err)
	series, chapters, err := formats.ScanSeries(dir)
	fmt.Println("series:", series.Title != "", "chapters:", len(chapters), "error:", err)
	pages, err := formats.Pages(ch)
	fmt.Println("pages:", len(pages), "first index:", pages[0].Index, "error:", err)
}
```

## Run this

```bash
go run main.go
```

## See this

```text
kind: folder error: <nil>
series: true chapters: 1 error: <nil>
pages: 3 first index: 0 error: <nil>
```

## How it works

### Step 1: Detect reads bytes before names

`formats.Detect(dir)` stats the path first. A folder returns `KindFolder` without opening a file. A regular file is opened, and the first bytes choose `KindCBZ` for a ZIP header, `KindPDF` for `%PDF-`, or `KindImage` for an image name. The program prints `folder` and a `nil` error. A missing path returns the error, so the caller does not scan a folder that is not there.

### Step 2: ScanSeries builds the saved shape

`formats.ScanSeries(dir)` makes one `domain.Series` and a slice of chapters. It gives the series a local ID from its absolute path, uses the folder name as the title, and walks each child folder or CBZ. Each chapter gets a number from `domain.ParseChapterNumber`, a page count and a local path. The program checks the series is non-empty, gets one chapter and prints a `nil` error.

### Step 3: Pages lists one chapter

`formats.Pages(path)` lists the images in that one chapter. For a folder it reads the directory; for a CBZ it opens the archive and reads its central directory. Both paths use the same image-name filter, so `._001.jpg` and other hidden files do not enter the list. The program prints three pages. A bad archive returns an error instead of a short list, and the screen can show that error.

### Step 4: sorting happens before indexes

`Pages` sorts names with a natural comparison, so `2.jpg` comes before `10.jpg`. It sets `Index` after the sort, starting at `0`. The program prints `first index: 0`. If indexes were set during the directory read, the reader would ask for page two and get page ten. Sorting first and numbering second keeps the page number and the list position the same thing. Reverse that order and the failure is silent: every page opens, but page two shows the wrong image.

### Step 5: no files are unpacked

The folder scan reads names and sizes only. The CBZ scan reads the ZIP directory and does not write page files to disk. The program removes its temporary folder with `defer os.RemoveAll`, so a second run starts clean. In the app the same lazy rule matters: opening a series with a 200-page archive must not copy 200 images before the first page appears. A scan that unpacks first makes the library wait on work the reader did not ask for.

## Your turn

1. Create `internal/formats/formats.go` with `package formats` and a `Kind` type: `KindUnknown`, `KindFolder`, `KindCBZ`, `KindPDF` and `KindImage`. Add `Detect(path) (Kind, error)` that reads the first bytes. **Check:** a folder, a zip and a PDF return their kinds; a text file returns `KindUnknown`.
2. Add `Pages(path) ([]domain.PageRef, error)`. For a folder, list image files. For a CBZ, open it with `zip.OpenReader` and list image entries. Sort by a natural name order and set `Index` from `0`. **Check:** a three-page chapter returns indexes `0`, `1`, `2`.
3. Ignore names that start with `._` and do not unpack pages. **Check:** `._001.jpg` is absent and no page folder is created.
4. Add `ScanSeries(root) (domain.Series, []domain.Chapter, error)` using `domain.LocalSeriesID` and `domain.ParseChapterNumber`. Give each chapter its page count. **Check:** a folder with two chapters returns one series and two chapters.
5. Put the tests in `internal/formats/formats_test.go` with `package formats`. **Check:** `go test ./internal/formats` passes.

## Check your work

- [ ] The limit counts files, not directories.
- [ ] macOS metadata names are filtered in both scanners.
- [ ] Page indexes are contiguous after sorting.
- [ ] The scan reads the zip directory and does not extract every page.

## If it fails

- **The limit fires on an empty archive:** count only non-directory entries before comparing.
- **`._001.jpg` still appears:** apply the prefix check before `isImage` or in the same condition.
- **Indexes start at 1 or skip a number:** assign `Index: i` in the sorted loop, not from the file name.
- **The app returns strings:** convert each sorted name to a `domain.PageRef` with its path and index.

## Next

[Lesson 35 — PDF, images and covers](35-pdf-images-covers.md)
