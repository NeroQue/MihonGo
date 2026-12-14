# 52. Search debounce

**Time:** 60 min
**Builds on:** [Lesson 43 — Aggregated search](../book-4-sources/43-aggregated-search.md) and [Lesson 47 — The router](47-router.md). You need: a search function and a screen that can be closed.

## Type this

A user types a burst. Only the last query in the burst should reach the sources. The wait is 300 ms.

In the app, this is `internal/ui/search.go`.

```go
package main

import "fmt"

type Event struct {
	Query string
	At    int
}

func debounce(events []Event, wait int) []string {
	var out []string
	var pending string
	last := 0
	for _, e := range events {
		if pending != "" && e.At-last >= wait {
			out = append(out, pending)
		}
		pending = e.Query
		last = e.At
	}
	if pending != "" {
		out = append(out, pending)
	}
	return out
}

func main() {
	events := []Event{
		{Query: "b", At: 0},
		{Query: "bl", At: 50},
		{Query: "blu", At: 100},
		{Query: "blue", At: 150},
		{Query: "moon", At: 600},
		{Query: "moo", At: 650},
	}
	queries := debounce(events, 300)
	fmt.Println("searches:", len(queries))
	for _, q := range queries {
		fmt.Println("query:", q)
	}
}
```

## Run this

```bash
go run main.go
```

## See this

```text
searches: 2
query: blue
query: moo
```

## Your turn

A debounce is a timer plus a rule for old results. A **generation number** is a counter that goes up on every keystroke; a callback may apply its result only when its number is still the newest.

1. Add a `time.Timer` with a 300 ms delay in `internal/ui/search.go`. On every keystroke, stop the old timer before you start the new one. **Check:** typing eight characters fast writes one request line, not eight.
2. Add a generation number. Increase it on every keystroke and capture it in the timer callback. Apply a result only when its generation is still current. **Check:** an old callback cannot replace the newest results, even when it finishes last.
3. Stop the timer when the search screen closes. **Check:** closing the screen before 300 ms produces no request afterward.
4. Type `one piece` by hand with the network on. **Check:** the log has one request for the full text and no request for each prefix.

## Check your work

- [ ] A burst of typing produces one request.
- [ ] The timer is stopped on every new keystroke.
- [ ] An old result cannot replace a newer one.
- [ ] Closing the screen stops pending work.

## If it fails

- **Every character sends a request:** the timer is recreated but the old one is not stopped, or the search runs outside the callback.
- **An old result replaces a new one:** compare the captured generation with the current one before you assign results.
- **The race detector reports the timer:** protect the timer and generation with one mutex, or keep them on one goroutine.
- **A request runs after the screen closes:** call `Stop` in the close path and check a closed flag inside the callback.
