# 52. Search debounce

**Time:** 60 min
**Builds on:** [Lesson 43 — Aggregated search](../book-4-sources/43-aggregated-search.md) and [Lesson 47 — The router](47-router.md). You need: a search function and a screen that can be closed.

## What you build

Lesson 43 gave you a search that asks two sources and merges the answers. Each answer costs a network round trip, and a text field sends one change per key press. Typing `blue` would send four searches, and the last answer to arrive wins, which is often the answer for `blu`.

Two ideas fix this. A **debounce** waits for a short quiet period after the last key press and then runs one search. A **generation number** is a counter that rises on every key press, and a result is applied only when its number is still the newest.

The app file is `internal/ui/search.go`. The lab is a simulation with fixed timestamps, so the result is the same on every machine and needs no window and no network.

## Type this

The lab replaces the text field with a list of events. Each `Event` has the query text and the time it arrived, in milliseconds. A list like that makes the timing checkable: the same six events always produce the same two searches, on any machine, with no window and no network.

`debounce` walks the list once. It holds the pending query and the time of the last event. It appends the pending query only when 300 milliseconds pass with no new key press. It appends the last query after the loop, because the end of a burst has no event after it to trigger the wait.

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

## How it works

### Step 1: a debounce needs a clock, and a list is a clock

`Event` carries a query and a time in milliseconds. A real timer measures wall time; the list measures the same thing with numbers you can read. `debounce(events, 300)` walks the list and keeps a query only when 300 ms passed before the next key press.

### Step 2: the pending value is replaced, not queued

`pending = e.Query` overwrites the last key press each time. A reader who types `b`, `bl`, `blu`, `blue` in 150 ms has one pending query at the end, `blue`. A queue would search four times, in order, for text nobody wants.

### Step 3: the last query is always sent

The loop can only send a query when a later event exists, so the final pending value is sent after the loop. Without that last `append`, a reader who types one word and stops gets no results at all.

### Step 4: the timer must be stopped, not only replaced

A `time.Timer` in the app fires once. Starting a new timer without `Stop` on the old one leaves two callbacks that both run a search. Task 1 makes you stop first, and the check is the request count in the log.

### Step 5: a late answer is not an answer

A generation number turns a race into a decision. A callback reads the number it was created with and compares it with the current number. A mismatch means a newer key press exists, so the result is dropped. The screen then shows the answer for the text in the field, not the answer that happened to arrive last. That is the whole rule: a result may only be shown by the key press that asked for it, and every later key press makes the earlier number useless.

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

## Next

[Lesson 53 — Settings drafts](53-settings-draft.md)
