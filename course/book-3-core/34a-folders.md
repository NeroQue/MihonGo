# 34a. Folders and natural sort

**Time:** 45 min
**Builds on:** [Lesson 29 — Ports](29-ports.md).

## What you build

Scan a folder of images and return them in page order.

## Type this

```go
package main

import (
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

func main() {
	dir, _ := os.MkdirTemp("", "pages-")
	defer os.RemoveAll(dir)
	for _, n := range []string{"10.jpg", "2.jpg", "1.jpg"} {
		_ = os.WriteFile(filepath.Join(dir, n), []byte("x"), 0o644)
	}
	pages, _ := scanFolder(dir)
	fmt.Println(strings.Join(pages, " "))
}
```

## Run this

```
go run main.go
```

## See this

```
1.jpg 2.jpg 10.jpg
```

## Your turn

1. Filter out folders. **Check:** a subfolder named `2.jpg` does not appear.
2. Reject `._` names. **Check:** `._1.jpg` is absent.
3. Return `[]PageRef` with `Index` set after sort. **Check:** indexes are 0, 1, 2.

## Check your work

- [ ] Images are filtered by extension, case-insensitive.
- [ ] Sort uses numbers, not text.
- [ ] No extraction happens during scan.

## If it fails

- **`10.jpg` before `2.jpg`:** the comparison uses strings. Parse with `strconv.Atoi`.
- **`._` file appears:** add the prefix check before `isImage`.