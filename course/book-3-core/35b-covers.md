# 35b. Cover selection

**Time:** 45 min
**Builds on:** [35a — Detection](35a-detection.md).

## What you build

Choose a cover from a list of names by ordered rules.

## Type this

```go
package main

import (
	"fmt"
)

func chooseCover(names []string) string {
	for _, want := range []string{"cover.jpg", "cover.jpeg", "cover.png"} {
		for _, name := range names {
			if name == want {
				return name
			}
		}
	}
	if len(names) > 0 {
		return names[0]
	}
	return ""
}

func main() {
	fmt.Println("cover:", chooseCover([]string{"001.jpg", "cover.png", "cover.jpg"}))
}
```

## Run this

```
go run main.go
```

## See this

```
cover: cover.jpg
```

## Your turn

1. Add `cover.png` after the JPEG names. **Check:** a list with only `cover.png` returns that name.
2. Return `(string, error)` and error when no image exists. **Check:** `[]string{"notes.txt"}` prints an error.
3. In the app, resize before caching. **Check:** the grid never decodes a 4000 px image.

## Check your work

- [ ] The order is cover.jpg, cover.jpeg, cover.png, then first image.
- [ ] A missing cover returns an error.
- [ ] The cache key includes size and mtime.