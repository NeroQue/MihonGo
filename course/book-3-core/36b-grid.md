# 36b. Cover grid and click handling

**Time:** 45 min
**Builds on:** [36a — Rows](36a-rows.md).

## What you build

Show covers in a grid and open the chapter list on click.

## Type this

```go
package main

import (
	"fmt"
)

type Cell struct {
	Title string
}

func (c Cell) Label() string { return c.Title }

func main() {
	cells := []Cell{{"A"}, {"B"}}
	for _, c := range cells {
		fmt.Println(c.Label())
	}
}
```

## Run this

```
go run main.go
```

## See this

```
A
B
```

## Your turn

1. Render covers with `widget.NewGridWrap`. **Check:** the grid scrolls.
2. On tap, open the series screen. **Check:** the chapter list appears.
3. Keep the sidebar visible. **Check:** the split layout holds.