# 35a. Format detection by signature

**Time:** 45 min
**Builds on:** [34b — [CBZ](../reference/glossary.md#cbz)](34b-cbz.md).

## What you build

Detect a file's format from its first bytes, not its extension.

## Type this

```go
package main

import (
	"bytes"
	"fmt"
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

func main() {
	fmt.Println("pdf:", detect([]byte("%PDF-1.7")))
	fmt.Println("zip:", detect([]byte("PK\x03\x04")))
	fmt.Println("text:", detect([]byte("hello")))
}
```

## Run this

```
go run main.go
```

## See this

```
pdf: pdf
zip: cbz
text: unknown
```

## Your turn

1. Add JPEG detection. **Check:** a JPEG byte slice prints `image`.
2. Make `chooseCover` return `(string, error)`. **Check:** an empty list returns an error.
3. Resize a cover to 320 px before caching. **Check:** the grid never decodes a 4000 px image.

## Check your work

- [ ] Detection uses bytes, not names.
- [ ] Signatures are copied exactly.
- [ ] A missing cover returns an error, not `""`.

## If it fails

- **A renamed JPEG is `unknown`:** compare the first three bytes.
- **`cover.png` is skipped:** put it in the preferred-name list.