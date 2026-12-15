# Review lab: Book 3 (data and files)

**Time:** 20 min. Revisits Lessons 27–35.

## Task

Scan a folder of images, sort them naturally, and detect a file's format from its bytes.

## Type this

```go
package main

import (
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
	case ".jpg", ".png":
		return true
	}
	return false
}

func lessNatural(a, b string) bool {
	na, _ := strconv.Atoi(strings.TrimSuffix(a, filepath.Ext(a)))
	nb, _ := strconv.Atoi(strings.TrimSuffix(b, filepath.Ext(b)))
	if na != 0 && nb != 0 {
		return na < nb
	}
	return a < b
}

func detect(data []byte) string {
	switch {
	case bytes.HasPrefix(data, []byte("%PDF")):
		return "pdf"
	case bytes.HasPrefix(data, []byte("PK")):
		return "cbz"
	default:
		return "unknown"
	}
}

func main() {
	dir, _ := os.MkdirTemp("", "rev-")
	defer os.RemoveAll(dir)
	for _, n := range []string{"10.jpg", "2.jpg", "1.jpg"} {
		_ = os.WriteFile(filepath.Join(dir, n), []byte("x"), 0o644)
	}
	entries, _ := os.ReadDir(dir)
	var names []string
	for _, e := range entries {
		if !e.IsDir() && isImage(e.Name()) {
			names = append(names, e.Name())
		}
	}
	sort.Slice(names, func(i, j int) bool { return lessNatural(names[i], names[j]) })
	fmt.Println(strings.Join(names, " "))
	fmt.Println(detect([]byte("%PDF-1.7")))
}
```

## Run this

```
go run main.go
```

## See this

```
1.jpg 2.jpg 10.jpg
pdf
```

## Check

- `10.jpg` comes last, not second.
- Detection uses bytes, not the extension.