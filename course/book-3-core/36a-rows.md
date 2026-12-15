# 36a. Library rows from scan results

**Time:** 45 min
**Builds on:** [35b — Covers](35b-covers.md).

## What you build

Turn scan results into library rows with a series and its chapters.

## Type this

```go
package main

import (
	"fmt"
)

type Series struct {
	ID    string
	Title string
}

type Chapter struct {
	SeriesID string
	Number   string
	Pages    int
}

func main() {
	s := Series{ID: "s1", Title: "Demo"}
	chs := []Chapter{{SeriesID: s.ID, Number: "1", Pages: 3}}
	fmt.Println(s.Title, len(chs))
}
```

## Run this

```
go run main.go
```

## See this

```
Demo 1
```

## Your turn

1. Build rows from a scanned folder. **Check:** one series with N chapters.
2. Set `PageRef.Index` from 0 after sort. **Check:** indexes are 0, 1, 2.
3. Add a cover path to the series. **Check:** the grid shows the cover.