# 43. Aggregated search

**Time:** 60 min

**Builds on:** [Lesson 41 — MangaDex details, chapters and pages](41-mangadex-chapters.md) and [Lesson 42 — Comick and the registry](42-comick-registry.md). You need: two `Source` implementations and the registry.

One source can fail while the other has good results. Do not throw away the good ones. Return both the results and the error for each source.

## Type this

This is a complete program. It searches two sources in order, keeps the good result, and prints the failed source. In the app, `internal/sources/source.go` holds `Registry.Search`; it returns one merged series list plus a list of errors, removes duplicate IDs and sorts by title. The lab keeps one result per source so each error stays visible.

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

The loop is sequential here so the output has one order. A real aggregate runs the sources at the same time with a worker goroutine and a result channel. The data shape does not change.

A failed source is not a failed search. The caller shows the good rows and a small message for the failed source.

Do not deduplicate by title. Two sources can have the same title and different IDs. Deduplicate for display only, if you must.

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

## Your turn

One failed source must not hide the good rows.

1. Add a third source that returns one result. **Check:** the output has three source rows and `total=3`.
2. Give one source an already-cancelled context. In the loop, print `skipped` and keep its error. **Check:** that row says `skipped` and still carries the context error.
3. Keep the two healthy results. **Check:** the final total counts only the series that came back; a failure does not zero the total.
4. Add a test with one success and one error. **Check:** the result slice has two entries and neither is dropped.

## Check your work

- [ ] The total includes the third source's one result.
- [ ] A cancelled source is reported as skipped, not silent.
- [ ] A failed source still has a `result` entry.
- [ ] Good results are returned even when one source fails.

## If it fails

- **The total stays 2:** the new source is not appended or its result is skipped; append one `result` for every source.
- **The cancelled source disappears:** `continue` is before the append; append the error result, then continue.
- **The good rows vanish after an error:** the function returns on the first error; collect every result and return the slice.
