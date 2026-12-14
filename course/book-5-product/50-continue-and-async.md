# 50. Continue reading and async load

**Time:** 60 min
**Builds on:** [Lesson 49 — The library screen](49-library-screen.md). You need: the library state and the rows it draws.

## Type this

The library loads on a goroutine. The UI gets one ready message on a channel. A **buffered channel** holds a result until the receiver is ready, so the worker does not wait forever. The continue row is built from progress, not from the grid.

In the app, this is `internal/ui/library.go`.

```go
package main

import (
	"fmt"
	"time"
)

type Series struct {
	ID    string
	Title string
}

type Progress struct {
	SeriesID string
	Page     int
	Total    int
}

type Result struct {
	Series   []Series
	Continue []Progress
	Err      error
}

func load() <-chan Result {
	ch := make(chan Result, 1)
	go func() {
		time.Sleep(10 * time.Millisecond)
		ch <- Result{
			Series:   []Series{{ID: "s1", Title: "Blue Hour"}, {ID: "s2", Title: "Paper Moon"}},
			Continue: []Progress{{SeriesID: "s1", Page: 4, Total: 20}},
		}
		close(ch)
	}()
	return ch
}

func main() {
	fmt.Println("status: loading")
	result := <-load()
	if result.Err != nil {
		fmt.Println("status: error")
		return
	}
	fmt.Printf("status: ready (%d series)\n", len(result.Series))
	for _, p := range result.Continue {
		fmt.Printf("continue: %s page %d/%d\n", p.SeriesID, p.Page, p.Total)
	}
}
```

## Run this

```bash
go run main.go
```

## See this

```text
status: loading
status: ready (2 series)
continue: s1 page 4/20
```

## Your turn

Keep the UI thread free while the repository works.

1. Add a result type that carries the series list, the continue list and one error. **Check:** the type compiles and a zero result is safe to read.
2. Move `repo.Series()` and `repo.Continue(5)` into one goroutine. Send exactly one result on a buffered channel. **Check:** a log line shows each repository call once per load.
3. Set `StatusLoading` before the goroutine starts. In the UI callback, set `StatusReady` or `StatusError`. **Check:** the window says `Loading...` before the result and never stays there after it.
4. Draw the continue row above the grid. Use the page and total from the progress record. **Check:** the row names the series and shows `page 4/20`, and an empty continue list leaves no blank row.

## Check your work

- [ ] One load makes one `Series` call and one `Continue` call.
- [ ] The channel has room for the result, so the worker cannot block forever.
- [ ] Loading, ready and error are visible states.
- [ ] The continue row is above the grid and uses the saved page.

## If it fails

- **The window freezes during load:** the repository calls are still on the UI thread. Move both calls into the worker.
- **The worker blocks forever:** the channel is unbuffered and the UI never receives. Use the result channel shown in the lab, with room for one.
- **The screen stays on `Loading...`:** send a result on every error path, not only on success.
- **The race detector reports the list:** copy the result before you change the screen state; do not write the same slice from both goroutines.
