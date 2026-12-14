# 34. Folders and CBZ

**Time:** 90 min
**Builds on:** [Lesson 29 — Ports: Repository and Scanner](29-ports.md). You need: `Series`, `Chapter`, `PageRef`, and the scanner port.

## What you build

The store has a library folder. A folder on disk can hold one series in two shapes: loose images, or a `.cbz` file, which is a ZIP archive with a different name. Both must give the reader one ordered list of pages.

Order is the whole problem. `os.ReadDir` returns names sorted by text, so `10.jpg` comes before `2.jpg`. A reader that trusts that order shows page ten second. You sort by the number inside the name instead, and fall back to text when a name has no number.

The lab builds its own folder and its own CBZ in a temporary directory, scans both, and prints the page lists. Nothing depends on files you happen to own, and one `go run main.go` is enough. The app version returns `domain.PageRef` values with a zero-based index, and the scan stays lazy so a 200-page archive does not unpack on the library screen.

The shipped package `internal/formats` uses three functions. `Detect(path)` reads the first bytes and returns a `Kind`. `Pages(path)` returns `[]domain.PageRef` with indexes from zero. `ScanSeries(root)` returns one `domain.Series` and its `[]domain.Chapter`. Each takes a path and returns an error beside its result, and none unpacks an archive on disk.

## Type this

A local chapter has two shapes: a folder of images, or a ZIP file with a `.cbz` name. Both must give the same ordered list of page names, because the reader does not care which shape it opened.

The order is natural, not alphabetical. `2.jpg` comes before `10.jpg`. Sort the names as plain text and page 2 lands after page 10, so the reader moves backwards at the start of every chapter.

`scanFolder` lists a folder with `os.ReadDir`. `scanCBZ` reads the archive directory with `zip.OpenReader`. `isImage` decides what counts as a page. `lessNatural` orders two names. The program builds its own folder and CBZ under a temporary path, so one `go run main.go` needs no setup.

In the app, the code goes in `internal/formats/formats.go`. The `PageRef` it returns is in `internal/domain/domain.go`.

```go
package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

func isImage(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".jpg", ".jpeg", ".png", ".webp", ".gif":
		return true
	}
	return false
}

func lessNatural(a, b string) bool {
	na, ea := strconv.Atoi(strings.TrimSuffix(filepath.Base(a), filepath.Ext(a)))
	nb, eb := strconv.Atoi(strings.TrimSuffix(filepath.Base(b), filepath.Ext(b)))
	if ea == nil && eb == nil {
		return na < nb
	}
	return a < b
}

func scanFolder(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		if !e.IsDir() && isImage(e.Name()) {
			out = append(out, e.Name())
		}
	}
	sort.Slice(out, func(i, j int) bool { return lessNatural(out[i], out[j]) })
	return out, nil
}

func scanCBZ(path string) ([]string, error) {
	r, err := zip.OpenReader(path)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	var out []string
	for _, f := range r.File {
		if !f.FileInfo().IsDir() && isImage(f.Name) {
			out = append(out, filepath.Base(f.Name))
		}
	}
	sort.Slice(out, func(i, j int) bool { return lessNatural(out[i], out[j]) })
	return out, nil
}

func makeCBZ(path string, names []string) error {
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for _, name := range names {
		f, err := w.Create(name)
		if err != nil {
			return err
		}
		if _, err := f.Write([]byte("image")); err != nil {
			return err
		}
	}
	if err := w.Close(); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}

func main() {
	dir, _ := os.MkdirTemp("", "yomu-pages-")
	defer os.RemoveAll(dir)

	for _, name := range []string{"10.jpg", "2.jpg", "1.jpg"} {
		_ = os.WriteFile(filepath.Join(dir, name), []byte("image"), 0o644)
	}
	folderPages, _ := scanFolder(dir)
	fmt.Println("folder:", strings.Join(folderPages, " "))

	cbzPath := filepath.Join(dir, "chapter.cbz")
	_ = makeCBZ(cbzPath, []string{"10.jpg", "2.jpg", "1.jpg"})
	cbzPages, _ := scanCBZ(cbzPath)
	fmt.Println("cbz:", strings.Join(cbzPages, " "))
}
```

`ReadDir` returns names in text order, not page order, so `10.jpg` lands before `2.jpg`. `scanFolder` filters images and sorts by the number in the name. `zip.OpenReader` reads the central directory without extracting every file. `filepath.Base` removes any folder inside the archive. Files that start with `._` are macOS metadata, not pages; the next task filters them.

## Run this

```bash
go run main.go
```

## See this

```text
folder: 1.jpg 2.jpg 10.jpg
cbz: 1.jpg 2.jpg 10.jpg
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
