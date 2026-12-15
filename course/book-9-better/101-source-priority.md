# 101. Source priority and fallback

**Time:** 75 min
**Builds on:** [Lesson 43 ,  Aggregated search](../book-4-sources/43-aggregated-search.md) and [Lesson 79 ,  Source health](../book-8-measure/79-source-health.md). You need: two sources, the registry and the `Source` [interface](../reference/glossary.md#interface).

A search can ask one source, then another. The order is a product choice: the first source is the one you trust most. If it is slow or down, the next source still answers. A **fallback** is that second attempt, not a second copy of the search.

Two sources often return the same series. Do not show it twice. Pick a **deduplication key** that describes the work, not the source record. A normalized title plus the first author is a good start. Keep the row from the higher-priority source and record where the duplicate came from.

A per-source **timeout** stops one slow source from holding the whole search. The timeout is not a retry. It is a deadline. When the deadline passes, close that attempt and move on. The app records the timeout in the result, so the reader can see which source missed its deadline.

## What you build

![101-source-priority](../images/101-source-priority.png)

Two sources can both answer a search, and they can disagree. A **priority** list says which one the app tries first, and a **fallback** is the second attempt when the first is slow or down.

The result is not only the second list. Two sources often return the same series with different spellings, so the merged answer needs a normalized title and one row per title, with the higher-priority source winning.

The app file is `internal/sources/source.go`, beside the interface from Lesson 39. The lab searches three sources where one is slow, normalizes the titles and prints the merged rows in priority order.

## Type this

Three names carry the merge. `Series` is one result row: an ID, a title, a source ID and the rank that found it. `source` is one searchable endpoint behind the interface from Lesson 39. `answer` is what one search returns: the rows and the error.

`search` walks the ranked slice in priority order and gives each call its own deadline with `context.WithTimeout`, then runs it through `bounded`. `normalize` lower-cases a title and collapses spaces, so two sources that spell one series differently produce one row.

Without the rank, the list order follows the slice and the first source to answer wins. Without `normalize`, the reader sees the same series twice and cannot tell which row to open. Both rules are tested in the lab before you write them in the app.

```go
package main

import (
	"context"
	"fmt"
	"strings"
	"time"
)

type Series struct {
	Title  string
	Source string
}

type source struct {
	Name   string
	Search func(context.Context) ([]Series, error)
}

type answer struct {
	series []Series
	err    error
}

func normalize(title string) string {
	return strings.Join(strings.Fields(strings.ToLower(title)), " ")
}

func bounded(ctx context.Context, fn func(context.Context) ([]Series, error)) ([]Series, error) {
	ch := make(chan answer, 1)
	go func() {
		series, err := fn(ctx)
		ch <- answer{series: series, err: err}
	}()
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case got := <-ch:
		return got.series, got.err
	}
}

func search(ctx context.Context, sources []source) ([]Series, []string) {
	seen := make(map[string]string)
	keptTitle := make(map[string]string)
	var kept []Series
	var notes []string
	for _, src := range sources {
		one, cancel := context.WithTimeout(ctx, 10*time.Millisecond)
		series, err := bounded(one, src.Search)
		cancel()
		if err != nil {
			notes = append(notes, fmt.Sprintf("source %s: %v", src.Name, err))
			continue
		}
		notes = append(notes, fmt.Sprintf("source %s: %d", src.Name, len(series)))
		for _, item := range series {
			key := normalize(item.Title)
			if first, ok := seen[key]; ok {
				notes = append(notes, fmt.Sprintf("duplicate %s (%s, kept %s)", keptTitle[key], src.Name, first))
				continue
			}
			seen[key] = src.Name
			keptTitle[key] = item.Title
			item.Source = src.Name
			kept = append(kept, item)
		}
	}
	return kept, notes
}

func main() {
	sources := []source{
		{
			Name: "mangadex",
			Search: func(context.Context) ([]Series, error) {
				return []Series{{Title: "Blue Hour"}, {Title: "Night Port"}}, nil
			},
		},
		{
			Name: "comick",
			Search: func(context.Context) ([]Series, error) {
				return []Series{{Title: " blue   hour "}, {Title: "Ash Road"}, {Title: "Night Port"}}, nil
			},
		},
		{
			Name: "broken",
			Search: func(ctx context.Context) ([]Series, error) {
				<-ctx.Done()
				return nil, ctx.Err()
			},
		},
	}

	kept, notes := search(context.Background(), sources)
	for _, note := range notes {
		fmt.Println(note)
	}
	for _, item := range kept {
		fmt.Printf("kept: %s [%s]\n", item.Title, item.Source)
	}
	fmt.Printf("total=%d\n", len(kept))
}
```

The normalizer ignores case and repeated spaces. The map stores the source that kept each key, so the duplicate line can name both sides. The timeout wraps only one source. The next source receives the original parent context.

The output order is deterministic because the sources are a slice, not a map. The kept result also follows priority order. A real search should still show an error row for a source that failed; a fallback is not permission to hide the failure.

## Run this

```bash
go run main.go
```

## See this

```text
source mangadex: 2
source comick: 3
duplicate Blue Hour (comick, kept mangadex)
duplicate Night Port (comick, kept mangadex)
source broken: context deadline exceeded
kept: Blue Hour [mangadex]
kept: Night Port [mangadex]
kept: Ash Road [comick]
total=3
```

## How it works

### Step 1: the rank lives beside the source

`Ranked` pairs a source with a number; the lab keeps the order in the slice itself, and the app will use `Ranked`. The `Source` interface stays as it was in Lesson 39, so a source does not need to know its own priority. A rank field inside every source would be copied wrong in a plugin, and two sources could claim the same rank.

The rank sits in the caller's list because priority is a user setting, not a property of the site. The reader can move a source up without a new build of that source.

### Step 2: a slow source is bounded by the caller's context

`bounded` runs one search in a [goroutine](../reference/glossary.md#goroutine) and selects on `ctx.Done()` and the result channel. The caller sets the deadline. Without it, a source that never answers holds the search screen until the user closes the app.

The goroutine must send on a buffered channel, or it leaks when the deadline wins. The send blocks forever because nobody reads, and every timed-out search leaves one goroutine behind.

### Step 3: a failure falls through, a timeout does not wait

A source that returns an error moves the loop to the next rank. A source that hits the deadline returns `ctx.Err()` and the loop stops, because the caller's time is gone. Retrying a third source after the deadline spends time the screen no longer has.

A source that fails is skipped in the output, but the error is printed. A fallback that hides failures looks like a working search, and the reader never learns that half their library is unreachable.

### Step 4: normalization decides what counts as a duplicate

`normalize` lower-cases, splits on spaces and joins with one. `Blue Hour` and `blue  hour` become one key. A byte comparison keeps both, and the reader sees two rows for one series, from two sources.

Normalization is not fuzzy matching. `Blue Hour` and `Blue Hour: Side Story` stay apart, because they are different series and merging them would hide a volume the reader wants. For Source priority and fallback, step Step 4: normalization decides what counts as a duplicate matters because without it the value is wrong and the program fails. ### Step 5: the first rank wins the tie

The merged list keeps the row from the higher-priority source and records where it came from. The `Source` field on the row is what lets the series screen call the right source later. A merged row without a source cannot open its chapters.

Ties are decided once, at merge time, not at draw time. A screen that re-sorts by source name would show a different winner from the one the merge recorded, and the chapter list would open the wrong source.

## Your turn

Build the fallback one layer at a time. Stop at every check.

A `Ranked` value is a small pair: the source and the number that says when to try it. It lets the registry keep the existing `Source` interface; the source does not need to know its own rank. A `Fallback` call is one search over the ranked list. The parent context cancels the whole search; the per-source timeout cancels only one attempt. Keep those two contexts separate.

1. `internal/sources/source.go`: add a `Ranked` value that holds a `Source` and an integer priority. Do not change the `Source` interface. **Check:** `go build ./internal/sources` passes and a zero `Ranked` does not panic when its priority is read.
2. Add a `Fallback` function that accepts a context, an ordered list and a per-source timeout. It must try each source once, in order, and return the successful rows plus one error per failed source. **Check:** a fake source that returns after the deadline produces a timeout error, and the next fake source still returns its row.
3. Add `NormalizeTitle`. Fold case, trim space and collapse runs of spaces. Keep punctuation: `Blue Hour!` and `Blue Hour` are different works until you decide otherwise. **Check:** the two spellings in the lab produce one kept row.
4. Add a deduplication key and keep the first source's row. Record the losing source in a note. **Check:** two sources with the same title produce one kept row and one duplicate note.
5. `internal/ui/search.go`: add a result row for each failed source. The row must show the source name and the error. Do not put the error only in a log. **Check:** a failed source still appears in the view, and the successful rows remain visible.
6. Add a test with one success, one timeout and one duplicate. Use a fixed parent context and no network. **Check:** the kept slice has the expected order, the error slice has one timeout, and the duplicate note names both sources.
7. Run `go test ./internal/sources ./internal/ui`. **Check:** both packages exit 0. Then run the app's short search path twice; the same fake data must produce the same order.

Do not merge on title alone in the real app. Add the author, and a source-specific ID when the author is missing. The key is a decision; write it down in `docs/DESIGN-NOTES.md` so a later source cannot change it by accident.

## Check your work

- [ ] The first source's copy wins a duplicate.
- [ ] A timed-out source does not stop the next source.
- [ ] Every failed source produces one visible error row.
- [ ] The total counts unique works, not source records.
- [ ] The kept order is the priority order.
- [ ] A test proves the timeout path without a live network.

## If it fails

- **The total is larger than the kept lines:** you counted source records before deduplication, or appended the duplicate after the key check. Count `kept`, not the raw input.
- **The broken source runs for the whole test:** the timeout context is created outside the loop or is never passed to `bounded`. Create one child context inside each iteration and cancel it immediately after the call.
- **The duplicate line names the wrong source:** the map stores a bool instead of the first source. Store the source name when you insert the key.
- **The next source never runs after a timeout:** the loop returns on the first error. Append the error note and continue.
- **The search order changes between runs:** sources come from a map. Build a sorted slice from the registry before you search.
- **The UI hides good rows after one failure:** the view returns early on the first error. Keep the kept rows and render the error rows separately.

## Next

[Lesson 102 ,  Health scheduler](102-health-scheduler.md)
