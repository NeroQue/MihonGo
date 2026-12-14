# 60. Library updates

**Time:** 45 min
**Builds on:** [Lesson 51 — The series screen](51-series-screen.md). You need: the chapter list for one series.

## Type this

Compare the chapters you have with the chapters the source returns. Ask for the new ones in small batches.

In the app, this is `internal/updates/updates.go`.

```go
package main

import (
	"fmt"
	"strings"
)

func newChapters(old, fresh []string) []string {
	have := make(map[string]bool, len(old))
	for _, n := range old {
		have[n] = true
	}
	var out []string
	for _, n := range fresh {
		if !have[n] {
			out = append(out, n)
		}
	}
	return out
}

func batches(items []string, size int) [][]string {
	if size < 1 {
		size = 1
	}
	var out [][]string
	for i := 0; i < len(items); i += size {
		end := i + size
		if end > len(items) {
			end = len(items)
		}
		out = append(out, items[i:end])
	}
	return out
}

func main() {
	old := []string{"1", "2"}
	fresh := []string{"1", "2", "3", "4", "5"}
	added := newChapters(old, fresh)
	fmt.Println("new:", strings.Join(added, " "))
	for _, batch := range batches(added, 2) {
		fmt.Println("batch:", strings.Join(batch, " "))
	}
}
```

## Run this

```bash
go run main.go
```

## See this

```text
new: 3 4 5
batch: 3 4
batch: 5
```

## Your turn

Keep the update check out of the UI goroutine. A **set** is a map used only to answer "is this ID here?". A **new badge** is a boolean flag on the series row; it says the last check added a chapter the reader has not seen.

1. Make `newChapters` compare chapter IDs with a set, not by position, and run `go test ./internal/updates`. **Check:** a source that returns `2 1 3` against old `1 2` adds only `3`, once.
2. Add a 500 ms gap between series checks and run `go test ./internal/updates`. One series at a time; a slow source must not start the next series early. **Check:** a log shows at least 500 ms between the end of one check and the start of the next.
3. Save the last successful check time and sort the queue with the oldest check first; run `go test ./internal/updates`. **Check:** restart the app and the first series checked is the one with the oldest timestamp.
4. Add a `new` badge to a series when its update adds chapters and run `go test ./internal/updates`. **Check:** the badge appears after a successful check and clears when the series is opened or the chapters are seen.

## Check your work

- [ ] Duplicate fresh chapters do not create duplicate badges.
- [ ] Checks run one at a time with the promised gap.
- [ ] A restart does not reset every last-check time.
- [ ] A failed check does not mark the series as up to date.

## If it fails

- **The same chapter is added twice:** build a `map[string]bool` from the old list and check membership.
- **Every series checks at launch:** load the saved timestamps before you build the queue.
- **The UI freezes during updates:** run the check in a worker and send the result with `fyne.Do`.
- **The badge never clears:** clear it only after the learner opens the series or the new chapter list is saved.
