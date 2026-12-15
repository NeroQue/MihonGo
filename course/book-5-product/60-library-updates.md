# 60. Library updates

**Time:** 45 min
**Builds on:** [Lesson 51 ,  The series screen](51-series-screen.md). You need: the chapter list for one series.

## What you build

![60-library-updates](../images/60-library-updates.png)

A remote series gets new chapters while you are not looking. The app needs to notice, without asking every source about every series at once, and without marking a series new when nothing changed.

Two small pieces do the work. A **set** answers "have I seen this chapter ID?" in one lookup, and a **batch** is a fixed-size group. Sets make the difference cheap, and batches keep the requests inside the rate limit from Lesson 38.

The lab compares an old chapter list with a fresh one and splits the new names into groups of two. The app files are `internal/updates/updates.go` and the library row that shows a new badge.

## Type this

Compare the chapters you have with the chapters the source returns. Ask for the new ones in small batches.

A remote series gets chapters after you add it. The library has to notice a new chapter without asking every source about every series in one burst.

Compare IDs, not positions. A source can reorder its list for its own reasons, and a positional compare reports a change on every reorder. A set built from the old IDs answers `is this chapter new?` in one lookup.

The other half is traffic. Three hundred series checked at once is three hundred requests in one second, and the rate limit from Lesson 38 answers that with `429`. `batches` cuts the new names into fixed groups, so the check can wait between groups.

The lab compares two chapter lists and splits the result into groups of two.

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

## How it works

### Step 1: compare IDs, not positions

`have` holds the old IDs, and the loop adds a fresh ID only when the set does not contain it. Positional comparison fails the moment a source reorders its list: `2 1 3` against `1 2` would report two changes when only one chapter is new.

A `map[string]bool` is the smallest set in Go. The value is ignored; the key is the answer. Two hundred chapters cost two hundred lookups, and the cost does not grow with the list.

### Step 2: a set loses order, so the output is rebuilt

The result is built by walking `fresh`, not by walking the map, so the added names keep the source order. A map range would print `3` in one run and another chapter in the next.

That randomness is not only cosmetic. A test that compares two slices fails at random, and the reader sees the new badge land on a different chapter each time the app starts.

### Step 3: batches keep the request count honest

`batches(items, size)` cuts the slice with `i += size` and clamps the last `end`. A batch of two means two checks per round, which is what the 500 ms gap in task 2 is spaced around.

Without batching, a library of 300 series starts 300 checks in one second. The source answers with `429`, every series in that round fails, and the next launch repeats the burst. A batch turns one wall of requests into a queue the app can pace.

### Step 4: a badge is a flag, not a count

The `new` flag says "the last check added something". It clears when the reader opens the series. A count of new chapters would need its own bookkeeping and would still not tell the reader which series to open first.

A badge that never clears is wrong in two ways: the reader learns to ignore it, and a real new chapter goes unseen. That is why the clear step belongs in the same test as the set step.

### Step 5: the oldest check goes first

Task 3 saves the last success time and sorts by it. A library larger than one pass gets fair coverage: the series checked longest ago goes next, so no series waits forever because it sorts late by title.

Without the sort, the pass walks the library in title order, reads no `lastCheck` value, and stops at the same place when the app closes. The last twenty series never get checked, and nothing in the app says so. The sort is the only state the update pass needs between runs, and it fits in one timestamp per series.

## Your turn

Keep the update check out of the UI [goroutine](../reference/glossary.md#goroutine). A **set** is a map used only to answer "is this ID here?". A **new badge** is a boolean flag on the series row; it says the last check added a chapter the reader has not seen.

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

## Next

[Lesson 61 ,  Export and import](61-export-import.md)
