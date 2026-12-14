# 34. Folders and CBZ

**Time:** 90 min
**Builds on:** [Lesson 33 — Settings and paths](33-settings-and-paths.md). You need: a library folder and a config.

## What you build

A series folder can hold chapters as loose images or as `.cbz` files. Both must give one ordered page list. `os.ReadDir` sorts names as text, so `10.jpg` comes before `2.jpg`; the reader would show page ten second.

The shipped `internal/formats` package has three entry points. `Detect(path)` reads the first bytes and returns a `Kind`: folder, CBZ, PDF or image. `Pages(path)` returns `[]domain.PageRef` with `Index` from zero. `ScanSeries(root)` returns one `domain.Series` and its `[]domain.Chapter`, with a page count for each chapter.

The lab builds a series folder with one chapter, scans it, and prints the kind, the chapter count and the page indexes. No files of your own are needed.

## Type this

`Detect` opens the path and reads the first bytes. A folder returns `KindFolder`. A ZIP header returns `KindCBZ`, a PDF header returns `KindPDF`, and an image name returns `KindImage`. The extension alone is not trusted.

`Pages` takes one chapter path. For a folder it lists image files; for a CBZ it opens the archive and lists its image entries. Both lists go through the same natural sort, so `2.jpg` comes before `10.jpg`. `Index` is set after the sort, starting at `0`.

`ScanSeries` takes the series root. It creates a `domain.Series` with `domain.LocalSeriesID`, then walks the child folders or files. Each chapter gets `domain.ParseChapterNumber`, its page count and its local path. The result is the value the library store saves.

Each function returns its result and an error. The caller checks the error before it uses the slice or the series. A missing folder, a bad ZIP, or an unreadable image is a failure the screen can show, not a panic.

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

### Step 1: filter first, then order

`isImage` looks at the extension in lower case, so `.JPG` and `.jpg` both pass. `scanFolder` keeps only files, never folders, and only names that pass the filter. Sorting a short list of real pages is cheaper than sorting every entry and removing some later.

The `e.IsDir()` check runs before the extension test. Remove it and a folder called `pages.jpg` enters the list, then fails when the reader tries to open it as an image.

### Step 2: a natural comparison needs two numbers

`lessNatural` takes the base name, drops the extension, and tries `strconv.Atoi`. When both names are numbers, it compares the numbers, so `2.jpg` comes first. When either name has no number, it compares the text, so an extra page called `cover.jpg` lands somewhere stable instead of jumping between runs.

Numbers with leading zeros compare equal after `Atoi`, so `007.jpg` and `7.jpg` keep the order the folder gave them. That is stable, which is what the reader needs.

### Step 3: the zip directory is enough to list pages

`zip.OpenReader` reads the central directory at the end of the archive and gives one entry per file. No page bytes are read. `f.FileInfo().IsDir()` skips folder entries, which some archivers add. `filepath.Base(f.Name)` drops a folder inside the archive, so `chapter/002.jpg` becomes `002.jpg` and matches what a loose folder would give.

Without `filepath.Base`, the name keeps `chapter/` in front and the reader's image loader looks for the file in the wrong folder. The archive opens, the list has three names, and every page is blank.

### Step 4: a limit protects memory

An archive is a file from the internet. It can claim a million entries while being a few kilobytes. Task 1 adds a `maxEntries` check before the loop, which keeps the app from building a slice it cannot hold, and it fails with a clear message instead of an out-of-memory kill. The limit is a product decision, so pick a number a real chapter cannot reach. The app then refuses a hostile archive before it opens a single page, which is the cheapest place to say no.

### Step 5: indexes are assigned after the sort

The page number in a file name is not the index. `Index: i` in the sorted loop gives `0, 1, 2` even when the names are `1.jpg, 2.jpg, 10.jpg`. The reader uses the index to move one page forward, so a gap or a repeated value turns into a page that never appears.

Counting from one is the easy mistake. The first Left press then shows a page that does not exist, and the reader thinks the chapter is broken.

## The shipped calls

These are the three format calls this lesson builds. The gate compiles each type against the shipped package.

```go api
var _ func(string) (formats.Kind, error) = formats.Detect
var _ func(string) ([]domain.PageRef, error) = formats.Pages
var _ func(string) (domain.Series, []domain.Chapter, error) = formats.ScanSeries
```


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
