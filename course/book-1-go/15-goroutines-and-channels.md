# 15. Goroutines and channels

**Time:** 45 minutes.

A search that asks three sources one after another is slow. If each source takes 70 ms, the user waits 210 ms. If the sources run at the same time, the wait is about 70 ms.

A **goroutine** runs a function beside the rest of the program. A **channel** carries values between goroutines.

The app runs independent work through `internal/work/pool.go`.

## Type this

Replace `main.go` with this:

```go
package main

import (
	"fmt"
	"time"
)

type result struct {
	source string
	titles []string
}

func search(name string, delay time.Duration) result {
	time.Sleep(delay)
	return result{
		source: name,
		titles: []string{name + ": One", name + ": Two"},
	}
}

func searchAll(names []string) []result {
	ch := make(chan result, len(names))
	for _, name := range names {
		go func(name string) {
			ch <- search(name, delayFor(name))
		}(name)
	}

	results := make([]result, 0, len(names))
	for range names {
		results = append(results, <-ch)
	}
	return results
}

func delayFor(name string) time.Duration {
	if name == "Local" {
		return 50 * time.Millisecond
	}
	if name == "MangaDex" {
		return 60 * time.Millisecond
	}
	return 70 * time.Millisecond
}

func main() {
	start := time.Now()
	for _, r := range searchAll([]string{"Local", "MangaDex", "Slow Site"}) {
		fmt.Printf("%s: %d results\n", r.source, len(r.titles))
	}
	fmt.Println("took", time.Since(start).Round(10*time.Millisecond))
}
```

Run it:

```bash
go run .
```

You should see:

```text
Local: 2 results
MangaDex: 2 results
Slow Site: 2 results
took 70ms
```

The time can differ a little. The important number is near 70 ms, not 180 ms.

## Why it works

```text
ch := make(chan result, len(names))
```

`make(chan result, 3)` makes a channel that carries `result` values and has room for three. A buffered channel lets every worker send its result even if the collector is busy.

```text
go func(name string) {
	ch <- search(name, delayFor(name))
}(name)
```

`go` starts a goroutine. The function calls `search` and sends the result into the channel with `<-`. The `(name)` at the end passes the current name into the function.

Pass the name as a parameter. If the closure used the loop variable directly, older Go versions would give every goroutine the last value. Go 1.22 changed the loop rule, but the explicit parameter is clear and works everywhere.

```text
for range names {
	results = append(results, <-ch)
}
```

Receive once per source. `<-ch` waits until a result is ready. The loop ends after three receives.

The channel is not closed. You know exactly how many results to expect, so closing is not needed. Close a channel only when you need to tell a receiver "no more values".

## Completion order

Results come back in the order the sources finish: Local, MangaDex, Slow Site. That is not the input order. If the UI needs a fixed order, sort the results after collection or store each result at its source index.

## Your turn

1. Add a fourth source called `"Backup"` with a 65 ms delay. **Check:** the `delayFor` function has a `Backup` branch that returns `65 * time.Millisecond`.
2. Add it to the `names` slice. **Check:** the program prints four `results` lines.
3. Run it. **Check:** `Backup: 2 results` appears before `Slow Site: 2 results`.

The output order follows the finish time, not the slice order. That is expected.

## Check

1. What does the `go` keyword do?
2. Why is the channel buffered?
3. Why receive exactly `len(names)` times?

## Next

[Lesson 16 — Context and HTTP](16-context-and-http.md)
