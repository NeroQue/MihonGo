# Zip-slip and safe extraction

**Time:** 30 min

## What you build

A safe extractor that refuses entries escaping the target folder.

## Why

A ZIP entry can be named `../../evil`. A naive extractor writes outside the folder. This is zip-slip. The fix is to check the resolved path.

## Type this

```go
package main

import (
	"fmt"
	"path/filepath"
	"strings"
)

func safeJoin(root, name string) (string, error) {
	clean := filepath.Clean(name)
	if strings.HasPrefix(clean, "..") {
		return "", fmt.Errorf("unsafe entry: %s", name)
	}
	full := filepath.Join(root, clean)
	if !strings.HasPrefix(full, filepath.Clean(root)+string(filepath.Separator)) {
		return "", fmt.Errorf("unsafe entry: %s", name)
	}
	return full, nil
}

func main() {
	for _, n := range []string{"page.jpg", "../evil", "a/../b.jpg"} {
		p, err := safeJoin("/tmp/out", n)
		fmt.Println(n, "->", p, err)
	}
}
```

## Run this

```
go run main.go
```

## See this

```
page.jpg -> /tmp/out/page.jpg <nil>
../evil ->  unsafe entry: ../evil
a/../b.jpg -> /tmp/out/b.jpg <nil>
```

## Your turn

1. Reject entries whose cleaned name is absolute. **Check:** `/etc/passwd` returns an error.
2. Add a test for `../evil`. **Check:** `go test` passes.
3. In your app, refuse to extract unsafe entries and log them. **Check:** a bad archive prints a warning and skips the entry.

## If it fails

- **`../evil` still extracts:** you joined before cleaning. Clean first, then check the prefix.
- **Legitimate nested paths fail:** `filepath.Clean` keeps `a/b.jpg`. Check the prefix against the root, not the name.