# 34. Folders and CBZ

**Time:** 90 min
**Builds on:** [Lesson 29 — Ports: Repository and Scanner](29-ports.md). You need: `Series`, `Chapter`, `PageRef`, and the scanner port.

## What you build

The store has a library folder. A folder on disk can hold one series in two shapes: loose images, or a `.cbz` file, which is a ZIP archive with a different name. Both must give the reader one ordered list of pages.

Order is the whole problem. `os.ReadDir` returns names sorted by text, so `10.jpg` comes before `2.jpg`. A reader that trusts that order shows page ten second. You sort by the number inside the name instead, and fall back to text when a name has no number.

The lab builds its own folder and its own CBZ in a temporary directory, scans both, and prints the page lists. Nothing depends on files you happen to own, and one `go run main.go` is enough. The app version returns `domain.PageRef` values with a zero-based index, and the scan stays lazy so a 200-page archive does not unpack on the library screen.

## Type this

A local chapter has two shapes: a folder of images, or a ZIP file with a `.cbz` name. Both give an ordered list of page names. The order is natural, so `2.jpg` comes before `10.jpg`.

This program scans a folder and a CBZ it creates in a temporary folder. In the app, the code goes in `internal/formats/formats.go`; the `PageRef` it returns is in `internal/domain/domain.go`.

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

`ReadDir` returns names in file order, not page order. `scanFolder` filters images and sorts by the number in the name. `zip.OpenReader` reads the central directory without extracting every file. `filepath.Base` removes any folder inside the archive. Files that start with `._` are macOS metadata, not pages; the next task filters them.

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

### Step 2: a natural comparison needs two numbers

`lessNatural` takes the base name, drops the extension, and tries `strconv.Atoi`. When both names are numbers, it compares the numbers, so `2.jpg` comes first. When either name has no number, it compares the text, so an extra page called `cover.jpg` lands somewhere stable instead of jumping between runs.

### Step 3: the zip directory is enough to list pages

`zip.OpenReader` reads the central directory at the end of the archive and gives one entry per file. No page bytes are read. `f.FileInfo().IsDir()` skips folder entries, which some archivers add. `filepath.Base(f.Name)` drops a folder inside the archive, so `chapter/002.jpg` becomes `002.jpg` and matches what a loose folder would give.

### Step 4: a limit protects memory

An archive is a file from the internet. It can claim a million entries while being a few kilobytes. A `maxEntries` check before the loop keeps the app from building a slice it cannot hold, and it fails with a clear message instead of an out-of-memory kill.

### Step 5: indexes are assigned after the sort

The page number in a file name is not the index. `Index: i` in the sorted loop gives `0, 1, 2` even when the names are `1.jpg, 2.jpg, 10.jpg`. The reader uses the index to move one page forward, so a gap or a repeated value turns into a page that never appears.

## Your turn

1. Add a `maxEntries = 5000` constant. Count the non-folder entries in the CBZ and return an error above the limit. **Check:** a synthetic list of 5,001 names returns the limit error.
2. Reject a page name that starts with `._` in both the folder scan and the CBZ scan. **Check:** a file called `._001.jpg` does not appear in either result.
3. In the app, return `[]domain.PageRef` instead of `[]string`. Set `Index` from `0` after the sort. **Check:** a three-page chapter returns indexes `0`, `1`, `2`.
4. Keep `zip.OpenReader` and read an entry only when the reader asks for it. **Check:** the scan does not create an unpacked page folder.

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
