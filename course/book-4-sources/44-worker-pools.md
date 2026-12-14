# 44. Worker pools

**Time:** 60 min

**Builds on:** [Lesson 15 — Goroutines and channels](../book-1-go/15-goroutines-and-channels.md). You need: goroutines, a channel, `sync.WaitGroup` and `close`.

Scanning 1,000 folders with 1,000 goroutines is not fast. It is a memory spike and a disk storm. Use a small fixed pool and a queue.

## Type this

This is a complete program. Two workers take six jobs and return their squares. The results are sorted before printing, so the output is stable. In the app, this goes in `internal/work/pool.go`. The lab squares numbers so the result is visible; the app pool runs a function over real work.

```go
package main

import (
	"fmt"
	"sort"
	"sync"
)

func worker(jobs <-chan int, out chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	for j := range jobs {
		out <- j * j
	}
}

func main() {
	jobs := make(chan int)
	out := make(chan int)

	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go worker(jobs, out, &wg)
	}

	go func() {
		for j := 1; j <= 6; j++ {
			jobs <- j
		}
		close(jobs)
	}()

	go func() {
		wg.Wait()
		close(out)
	}()

	results := make([]int, 0, 6)
	for v := range out {
		results = append(results, v)
	}
	sort.Ints(results)

	sum := 0
	for _, v := range results {
		sum += v
	}
	fmt.Println("workers=2 jobs=6")
	fmt.Printf("results=%v\n", results)
	fmt.Println("sum=", sum)
}
```

`jobs` is unbuffered. The producer waits when both workers are busy. That is **backpressure**: the queue cannot grow without limit.

`close(jobs)` tells the workers there are no more jobs. `wg.Wait()` waits for both, then `close(out)` tells the collector the results are done.

`sort.Ints` makes the output deterministic. The workers finish in a different order on different runs; the result set is the same.

The pool size is a choice. Start with `runtime.NumCPU()` or a small number such as 4. Do not use one goroutine per file.

## Run this

```bash
go run main.go
```

## See this

```text
workers=2 jobs=6
results=[1 4 9 16 25 36]
sum= 91
```

## Your turn

Keep the output sorted so you compare values, not timing.

1. Change the pool from two workers to one. **Check:** the output says `workers=1`, the result slice is still `1 4 9 16 25 36`, and the sum is still 91.
2. Make `jobs` buffered with room for three items. **Check:** the same six results print and the program does not deadlock.
3. Add a short comment above `close(jobs)` that says who closes it. **Check:** the producer closes the queue; no worker closes it.
4. Run the program twice. **Check:** both runs print the same sorted results; only the worker order changes internally.

## Check your work

- [ ] One worker produces the same six squares.
- [ ] The buffered queue has capacity 3.
- [ ] The collector reads until `out` is closed.
- [ ] The sum is 91 in both pool sizes.

## If it fails

- **The program hangs:** `out` is never closed; call `wg.Wait()` and then `close(out)` in the collector goroutine.
- **Results are missing:** the producer closes `jobs` before all sends finish; close after the send loop.
- **The output order changes:** the collector prints as results arrive; sort `results` before printing.
