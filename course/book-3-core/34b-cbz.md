# 34b. CBZ and archive scanning

**Time:** 45 min
**Builds on:** [34a — Folders](34a-folders.md).

## What you build

Scan a [CBZ](../reference/glossary.md#cbz) (a renamed ZIP) without extracting it.

## Type this

```go
package main

import (
	"archive/zip"
	"fmt"
	"path/filepath"
	"strings"
)

func isImage(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".jpg", ".jpeg", ".png", ".webp", ".gif":
		return true
	}
	return false
}

func scanCBZ(path string) ([]string, error) {
	r, err := zip.OpenReader(path)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	var out []string
	for _, f := range r.File {
		if f.FileInfo().IsDir() {
			continue
		}
		if strings.HasPrefix(filepath.Base(f.Name), "._") {
			continue
		}
		if isImage(f.Name) {
			out = append(out, filepath.Base(f.Name))
		}
	}
	return out, nil
}

func main() {
	fmt.Println("scanCBZ reads the central directory only")
}
```

## Run this

```
go run main.go
```

## See this

```
scanCBZ reads the central directory only
```

## Your turn

1. Add a `maxEntries = 5000` check. **Check:** 5001 entries returns an error.
2. Use `zip.OpenReader`, not extraction. **Check:** no page folder is created.
3. Return `[]PageRef` with `Index` after sort. **Check:** indexes are 0, 1, 2.

## Check your work

- [ ] The limit counts files, not directories.
- [ ] macOS `._` names are filtered.
- [ ] The scan reads the zip directory only.

## If it fails

- **The limit fires on an empty archive:** count non-directory entries before comparing.
- **App returns strings:** convert each name to `PageRef` with its path and index.