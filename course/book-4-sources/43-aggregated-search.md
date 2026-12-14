# 43. Aggregated search

**Time:** 60 min
**Builds on:** [Lesson 41 — MangaDex chapters](41-mangadex-chapters.md) and [Lesson 42 — Comick and the registry](42-comick-registry.md). You need: two `Source` implementations and the registry.

## What you build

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

The lab uses `namedSource`, a struct with an ID and a `search` field. That
field holds a function: same parameters and results as `Source.Search`. A
function value lets the lab define a source in three lines, with no new type
per source. The app uses the interface from Lesson 39, because its sources live
in their own files.

`searchAll` walks the slice and builds one `result` per source. It never
returns early, so a failure costs one row and nothing else.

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

The loop is sequential on purpose. Two sources in order give one output order,
which is what a test needs. Lesson 44 replaces the loop with a small pool and
keeps this data shape.

A failed source is not a failed search. That sentence is the whole lesson. The
caller decides whether a screen shows a warning, a toast or nothing at all.

Do not deduplicate by title. Two sources can have the same title and different
IDs, and a remake shares a name with the original. Deduplicate by ID when the
same source answers twice, and sort after that.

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

### Step 1: one row per source, always

`searchAll` appends before it looks at the error. The append has no `if`, so the
number of rows equals the number of sources, every time. A caller can match rows
to sources by position or by `id`, and a missing row means a bug, not a quiet
failure.

### Step 2: the function field keeps the lab small

```go
type namedSource struct {
	id     string
	search func(context.Context, string) ([]Series, error)
}
```

`search` is a field whose type is a function. The literal in `main` writes
`search: func(ctx context.Context, query string) (...)`. The parameters must
match `Source.Search`, or the assignment fails to compile. The app passes real
sources instead, and the loop body is the same.

### Step 3: the error is data, and it travels with its source

`result.err` is the error value, unchanged. The caller prints `r.id` and `err`,
so the message names the source. If two sources fail, two lines appear. If the
caller wraps errors with `fmt.Errorf("%s: %w", id, err)`, the text is the same
and `errors.Is` still works on the cause.

### Step 4: the total counts series that arrived

`total` grows inside the branch that runs only when `err == nil`. A blocked
source adds zero. That is the difference between "the search found 2" and "the
search found 2 from one source and 0 from another". A UI that shows only the
total is honest either way; a UI that shows `total=0` after one failure is not.

### Step 5: order comes from the slice, not the map

`sources` is a slice, so the rows keep the order the caller wrote. The registry
from Lesson 42 sorts by name, so the app's rows follow that order. Nothing here
ranges over a map. If you change `sources` to a map, the output order changes
between runs and the test becomes flaky.

## Your turn

One failed source must not hide the good rows.

1. Add a third source that returns one series. **Check:** the output has three
   source rows and `total=3`.
2. Give the third source an already-cancelled context with
   `context.WithCancel` and a `cancel()` call before `searchAll`. Make the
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

[Lesson 44 — Worker pools](44-worker-pools.md)
