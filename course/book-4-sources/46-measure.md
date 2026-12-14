# 46. Measure and checkpoint

**Time:** 60 min

**Builds on:** [Lesson 43 — Aggregated search](43-aggregated-search.md) and [Lesson 45 — Cancellation and caches](45-cancel-and-cache.md). You need: a cache with a cap and a search that can fail.

A number you did not measure is a guess. This lesson counts the work a cache does. It does not print wall-clock time, because that number changes on every machine.

## Type this

This is a complete program. It runs 1,000 lookups over 100 keys and counts hits and misses. In the app, write the result in `notes/journal.md`; the code belongs with the cache in `internal/work/cache.go`.

```go
package main

import "fmt"

type cache struct {
	data map[int]bool
}

func main() {
	const operations = 1000
	c := cache{data: make(map[int]bool)}

	hits := 0
	misses := 0
	for i := 0; i < operations; i++ {
		key := i % 100
		if c.data[key] {
			hits++
		} else {
			misses++
			c.data[key] = true
		}
	}

	fmt.Printf("operations=%d hits=%d misses=%d\n", operations, hits, misses)
	fmt.Printf("cache entries=%d\n", len(c.data))
	fmt.Println("target: page turn under 50ms cached")
}
```

The first 100 lookups miss. The next 900 hit. That is a **hit rate** of 90%.

`operations`, `hits` and `misses` are counts, not timings. They are stable on every machine. Start with counts; add timings only when you name the machine.

A **benchmark** is a test function named `Benchmark...` that runs code many times and reports the time and memory per operation. In the app, add a benchmark for the cache, then run it:

```bash
go test -bench . -benchmem ./internal/work
```

Read `ns/op`, `B/op` and `allocs/op`. Keep the middle of three runs, not the best. Write the machine name next to the number.

Book 4 ends here. You have one client, one `Source` contract, two sources, partial search, a worker pool, cancellation, a capped cache and a measurement habit. **M2 Sources is signed in Lesson 52**, when search and the series screen can open a chapter.

## Run this

```bash
go run main.go
```

## See this

```text
operations=1000 hits=900 misses=100
cache entries=100
target: page turn under 50ms cached
```

## Your turn

A prediction you write before the run is the point of the lesson.

1. Run `mkdir -p notes`, then create `notes/journal.md` with three columns: operations, hits and misses. Add the row `1000 | 900 | 100`. **Check:** the file exists and the row is readable.
2. Change the loop to 2,000 operations over the same 100 keys. Write your predicted hits and misses before you run it. **Check:** the prediction is in the journal, above the result.
3. Run the program and write the real counts beside the prediction. **Check:** the real counts match the output, and you can say why the first 100 lookups miss.
4. Add a cache benchmark in `internal/work` and run `go test -bench . -benchmem ./internal/work` three times. **Check:** the command exits 0 and the middle run has `ns/op`, `B/op` and `allocs/op`.
5. Write the machine name and the middle numbers in the journal. **Check:** another person can repeat the number on the same machine.

## Check your work

- [ ] The journal has the prediction before the result.
- [ ] The 2,000-operation run reports 1,900 hits and 100 misses.
- [ ] The benchmark command runs on the package, not one file.
- [ ] The timing includes the machine name and the middle of three runs.

## If it fails

- **The new run still says 1,000:** change the `operations` constant, not only the print text.
- **Hits and misses do not add up:** one branch increments neither; every lookup must add to exactly one counter.
- **`go test -bench` finds no benchmark:** the function must start with `Benchmark` and take `*testing.B`; keep it in the package directory.
