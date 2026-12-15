# 50. Continue reading and async load

**Time:** 60 min
**Builds on:** [Lesson 49 ,  The library screen](49-library-screen.md). You need: the library state and the rows it draws.

## What you build

![50-continue-and-async](../images/50-continue-and-async.png)

The library screen loads from disk, and reading a folder with 400 archives takes seconds. If that work runs on the UI thread, the window stops drawing and the reader sees a frozen app. The usual reaction is to click again, which starts a second load.

The fix is one worker and one result. A **[goroutine](../reference/glossary.md#goroutine)** is a function that runs beside `main`. A **channel** carries values between goroutines, and a buffered channel holds a value until the receiver is ready. The worker sends exactly one `Result`, then closes the channel.

The continue row is the second half of the lesson. The library can answer "what was I reading" from saved progress, and that answer must appear above the grid without the grid waiting for it. The app file is `internal/ui/library.go`.

## Type this

Reading a folder of 400 archives takes seconds. If that work runs on the UI thread, the window stops drawing, and the reader sees a frozen app. The usual reaction is to click again, which starts a second load.

`load` returns a channel, not a value. A **goroutine** is a function that runs beside `main`. A **channel** carries values between goroutines. `<-chan Result` is a receive-only channel, so the caller can wait for a result and cannot send into it. The signature says the work already started and the answer will arrive later.

`Result` is one value with three fields: `Series`, the list for the grid; `Continue`, the rows for the continue strip; and `Err`, the failure. `Err` is a field and not a second return value because a channel carries one type. `Series` is one row of the grid, and `Progress` is one saved position: a series ID, a page and a total.

The lab sleeps for 10 milliseconds to stand in for the folder read. That wait is the slow part in the app, so the printed order matters: `status: loading` comes before `status: ready`. Move the sleep out of the goroutine and the order stays the same, but the window would freeze for those 10 milliseconds.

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

## How it works

### Step 1: `load` returns a channel, not a value

`<-chan Result` is a receive-only channel. The caller can wait on it and cannot send into it. That signature says the work already started and the result will arrive later. A function that returned `Result` would have to finish the work before it returned, and the window would wait for the whole folder.

The arrow on the left of `chan` is the direction. `chan Result` accepts sends and receives, `<-chan Result` accepts receives only, and `chan<- Result` accepts sends only. The lab uses the strictest of the three for the caller, because the caller has nothing to send.

### Step 2: the goroutine owns the slow calls

Everything inside `go func() { ... }()` runs beside the caller. The sleep stands in for your store's `Series()` and `Continue(5)` calls. Both calls happen once, inside one goroutine, so the UI thread does no disk work and the log shows one call per load.

If you leave either call outside the goroutine, that call blocks the thread that draws the window. The window looks frozen while the call runs, and a second click starts a second load on top of the first.

### Step 3: the buffer has room for one result

`make(chan Result, 1)` lets the worker send and leave even if nobody is waiting yet. An unbuffered channel makes the worker wait for a receiver, and a screen that closes mid-load leaves the goroutine stuck until the program ends.

One slot is enough because one load sends one result. A larger buffer hides a second load: two results wait in the channel and the screen shows whichever it reads first, which may be the older folder.

### Step 4: close after the send

`close(ch)` marks the end of the stream. A receiver that ranges over the channel stops after the last value. Without the close, a loop that waits for more results waits forever, and the goroutine leaks.

The worker sends once and closes once, in that order. A send on a closed channel panics, so the close must come last, after every value the worker intends to send.

### Step 5: the state changes on the UI side

`main` prints `status: loading` before it reads from the channel, and `status: ready` after. That order is the contract: the loading state appears first and is replaced by a result. The same two lines map to the loading and ready states of the library screen from Lesson 49.

Every error path must also send a result. If one branch returns without sending, the screen stays on `Loading...` for good, and the reader has no way to tell a slow load from a failed one.

### Step 6: continue comes from progress, not from the grid

`Continue` holds `SeriesID`, `Page` and `Total`, and the print reads all three. The row above the grid is built from this record, so a series scrolled out of view still shows the page where the reader stopped.

The strip is separate from `Series` on purpose. A reader may have progress in a series that the current filter hides, and the continue row must still appear. If you built the strip by walking the grid, a filter would hide the row the reader wants most.

## Your turn

Keep the UI thread free while the repository works.

1. Add a result type that carries the series list, the continue list and one error. **Check:** the type compiles and a zero result is safe to read.
2. Move your store's `Series()` and `Continue(5)` calls into one goroutine. Send exactly one result on a buffered channel. **Check:** a log line shows each repository call once per load.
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

## Next

[Lesson 51 ,  The series screen](51-series-screen.md)
