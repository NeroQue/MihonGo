# 43. Aggregated search

**Time:** 60 min
**Builds on:** [Lesson 41 ,  MangaDex chapters](41-mangadex-chapters.md) and [Lesson 42 ,  Comick and the registry](42-comick-registry.md). You need: two `Source` implementations and the registry.

## What you build

![43-aggregated-search](../images/43-aggregated-search.png)

Lesson 42 gave the app a list of sources. A search field now has to ask all of
them and show one list of series. The first version is tempting: loop over the
sources, and return on the first error.

That version fails in a way users notice. Comick answers with a block page.
MangaDex had twelve good results. The screen shows an error and no series, and
the twelve results are thrown away for no reason.

The fix is a small data type. Each source gets one row: its ID, its series, and
its error. The caller prints the good rows, prints a short line for each failed
source, and keeps the total. In the app, `Registry.Search` in
`internal/sources/source.go` does this and returns one merged list plus a slice
of errors.

## Type this

Lesson 42 gave the app a list of sources. A search field now has to ask all of them and show one list of series. The first version is tempting: loop over the sources and return on the first error.

That version fails in a way users notice. Comick answers with a block page. MangaDex had twelve good results. The screen shows an error and no series, and the twelve results are thrown away for no reason. The reader concludes that nothing matched.

The program has four names. `Series` is one row of the result list. `namedSource` is a test source: an ID and a `search` function. `result` is one row per source, holding the ID, the series and the error together. `searchAll` walks the sources and builds one `result` for each, in order.

The function field is a lab shortcut. A real source is a type with methods, as in Lesson 39. Here three lines define a source, which keeps the program short and the failure easy to see. The app uses the [interface](../reference/glossary.md#interface), because its sources live in their own files.

In the app, `Registry.Search` in `internal/sources/source.go` does this and returns one merged list plus a slice of errors. A source that fails costs one warning line, not the whole screen.

```go
package main

import (
	"context"
	"errors"
	"fmt"
)

type Series struct {
	ID    string
	Title string
}

type namedSource struct {
	id     string
	search func(context.Context, string) ([]Series, error)
}

type result struct {
	id     string
	series []Series
	err    error
}

func searchAll(ctx context.Context, sources []namedSource, query string) []result {
	out := make([]result, 0, len(sources))
	for _, src := range sources {
		s, err := src.search(ctx, query)
		out = append(out, result{id: src.id, series: s, err: err})
	}
	return out
}

func main() {
	sources := []namedSource{
		{
			id: "mangadex",
			search: func(ctx context.Context, query string) ([]Series, error) {
				return []Series{
					{ID: "m1", Title: query + " One"},
					{ID: "m2", Title: query + " Two"},
				}, nil
			},
		},
		{
			id: "comick",
			search: func(ctx context.Context, query string) ([]Series, error) {
				return nil, errors.New("blocked by the source")
			},
		},
	}

	results := searchAll(context.Background(), sources, "blue")
	total := 0
	for _, r := range results {
		if r.err != nil {
			fmt.Printf("%s: error: %v\n", r.id, r.err)
			continue
		}
		fmt.Printf("%s: %d results\n", r.id, len(r.series))
		total += len(r.series)
	}
	fmt.Printf("total=%d\n", total)
}
```

## Run this

```bash
go run main.go
```

## See this

```text
mangadex: 2 results
comick: error: blocked by the source
total=2
```

## How it works

### Step 1: one row per source

`searchAll` returns `[]result`, not `[]Series`. A `result` keeps the source ID, the series it found, and the error it returned, in one place.

That shape is the fix. With a plain `[]Series` the caller cannot tell which source failed, and with an early `return` it never sees the rows that did arrive. One blocked source should cost one row. The caller then prints the good rows and a short line for the bad one.

### Step 2: a function value is a source with no type

`namedSource.search` is a field whose type is a function: same parameters and results as `Source.Search`. Assign a closure to it and the struct behaves like a source, with no new type per case.

This is a lab choice, not the app design. The app's sources are types with methods because each one lives in its own file and has state: a client, a base URL, a rate limiter. A function field carries no state, which is what makes it short here. Leave `search` nil and the call panics with `invalid memory address or nil pointer dereference`. A real source cannot be nil in that way, because the method set is checked at compile time.

### Step 3: the loop never returns early

`searchAll` appends a `result` for every source, whatever happened. The error is stored, not acted on.

Acting on it here is the mistake. Add `if err != nil { return nil, err }` and the caller loses every row collected so far. Add `continue` and the failed source vanishes from the list, so the caller cannot show which one failed. Both look like error handling and both hide information the screen needs.

### Step 4: the caller decides what an error looks like

`main` prints the count for a good row and one line for a failed row. It adds to `total` only for good rows.

That split is the lesson. "A failed source is not a failed search." The caller knows the screen: a warning line, a small icon, or nothing at all. Returning one error for the whole search throws that choice away. Get this wrong and the total lies. Adding `len(r.series)` for a failed row adds zero and looks harmless, but the printout then claims a count for a source that answered nothing.

### Step 5: the order is sequential on purpose

Two sources run in order, so the output order is fixed and a test can compare it. Lesson 44 replaces this loop with a small pool and keeps the `result` shape exactly as it is.

Do not start goroutines here to save time. The printout would interleave between runs, the totals would still be right, and the test would fail at random. A pool is worth its cost when there are many sources or slow calls, and that is the next lesson's problem.

### Step 6: do not deduplicate by title

Two sources can hold the same title with different IDs, and a remake shares a name with the original. Deduplicate by `ID` when the same source answers twice, then sort for display.

Deduplicating by title silently removes a real series. The reader searches for a name, sees one row, and never learns that the second source had a different edition. Keep both, and let the ID decide identity. It breaks when this part is missing in Aggregated search, so the check exists for a reason. 
## Your turn

One failed source must not hide the good rows.

1. Add a third source that returns one series. **Check:** the output has three
   source rows and `total=3`.
2. Give the third source an already-cancelled context. `context.WithCancel`
   returns a context and a cancel function; call `cancel()` before `searchAll`. Make the
   search return `ctx.Err()` and print `skipped` for that row.
   **Check:** the row says `skipped` and carries `context canceled`.
3. Keep the two healthy results through that failure. **Check:** `total` still
   counts the series that came back, and a failure adds zero.
4. Merge the good results into one `[]Series` and sort by `Title`. **Check:** the
   merged list has three entries in alphabetical order and no source ID.
5. Add a test with one success and one error. **Check:** the result slice has
   two entries, the second has a non-nil `err`, and neither is dropped.

## Check your work

- [ ] The total includes the third source's one result.
- [ ] A cancelled source is reported as skipped, not silent.
- [ ] A failed source still has a `result` entry.
- [ ] Good results survive when one source fails.

## If it fails

- **The total stays 2:** the new source is not appended, or its result is
  skipped. Append one `result` for every source, before the error check.
- **The cancelled source disappears:** `continue` runs before the append. Append
  the error result, then continue.
- **The good rows vanish after an error:** the function returns on the first
  error. Collect every result and return the slice.
- **`cannot use ... as func(context.Context, string)`:** the function literal
  has the wrong parameter list or the wrong result list; copy the signature
  exactly.

## Next

[Lesson 44 ,  Worker pools](44-worker-pools.md)
