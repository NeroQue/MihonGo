# 44. Worker pools

**Time:** 60 min
**Builds on:** [Lesson 15 — Goroutines and channels](../book-1-go/15-goroutines-and-channels.md). You need: goroutines, a channel, `sync.WaitGroup` and `close`.

## What you build

Lesson 43 searched two sources one after the other. Two calls at 400 ms each
cost 800 ms, and the search field waits the whole time. Starting one goroutine
per source fixes the wait: the slowest call sets the total.

That fix breaks down at the next size. Scanning a library of 1,000 folders with
1,000 goroutines opens 1,000 files at once. The disk thrashes, memory jumps, and
the machine does less work than it did with four.

A worker pool is the middle: a queue of jobs and a fixed number of workers that
take from it. The pool in this lab runs two workers over six jobs. In the app,
`internal/work/pool.go` holds the same idea with a context and an error path.

## Type this

There are three moving parts. `jobs` carries work in. `out` carries results
back. `wg` counts the workers that are still running.

The producer sends six jobs in its own goroutine, then closes `jobs`. Each
worker loops over `jobs` until the channel closes, and sends a square to `out`.
A third goroutine waits for the workers and then closes `out`. `main` reads
`out` until it closes and sorts what it read.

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

`jobs` is unbuffered. A send waits until a worker is ready, so the producer can
never run far ahead of the workers. That waiting is **backpressure**: the queue
cannot grow without limit.

`close(jobs)` tells the workers there are no more jobs. A `range` over a closed
channel ends after the last value, which is how a worker stops without a flag.

`wg.Wait()` waits for both workers. Only after that is `close(out)` safe: no
worker can send on a closed channel, because there are no workers left.

`sort.Ints` makes the output stable. Two workers finish in a different order on
different runs; the set of squares is the same.

The pool size is a choice you must write down. Start with a small number such
as 4, or `runtime.NumCPU()` for work that is CPU bound. Disk and network work
usually wants fewer workers than CPU work.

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

## How it works

### Step 1: a job is a value in a channel

`jobs := make(chan int)` creates the queue. The producer sends `1` to `6` into
it. Nothing in the channel knows what the numbers mean, and the workers do not
care. When the pool runs over folders, the job is a path.

### Step 2: each worker takes the next job

```go
for j := range jobs {
	out <- j * j
}
```

`range` on a channel receives one value at a time and stops when the channel is
closed and empty. Two workers in this loop take jobs as fast as they can. If
one is slower, the other takes more. No worker has an assigned share, and that
is what keeps the pool busy.

### Step 3: the sender closes the queue

Only the goroutine that sends all the jobs closes `jobs`. A receiver that
closed it would cut off jobs that are still on their way. A worker that closed
it would break the other worker. Write the rule on the line: the sender closes.

### Step 4: wait, then close the results

`wg.Wait()` returns when both workers called `wg.Done()`. `defer wg.Done()` at
the top of `worker` runs on every return, including a panic. After the wait,
`close(out)` is safe, and the `range` in `main` ends. Reverse the two and a
worker can send on a closed channel, which panics.

### Step 5: backpressure is the point

With an unbuffered `jobs`, the producer blocks until a worker takes the next
value. Memory stays flat no matter how long the job list is. A buffered channel
of 100 eases short bursts and costs 100 slots. A buffer of 1,000,000 is a queue
that eats memory and hides a slow consumer.

### Step 6: sort before you print

The workers write to `out` in whatever order they finish. Sorting after the
collect turns that into one stable line. The app does the same before it writes
results to disk, so two runs produce byte-identical files.

## Your turn

Keep the output sorted so you compare values, not timing.

1. Change the pool from two workers to one. **Check:** the output says
   `workers=1`, the slice is still `1 4 9 16 25 36`, and the sum is still 91.
2. Make `jobs` buffered with room for three items. **Check:** the same six
   results print and the program does not deadlock.
3. Add a comment above `close(jobs)` that names who closes the queue, then move
   the close into a worker and run it. **Check:** the program panics with
   `send on closed channel`, which proves the rule matters.
4. Open `Pool` in `internal/work/pool.go`. Give it three items and a function
   that returns an error on the second one. **Check:** `Pool` returns that
   error, and a counter shows the third item never started.
5. Run the lab twice and compare the two outputs. **Check:** both runs print the
   same sorted results; only the worker order changes inside.

## Check your work

- [ ] One worker produces the same six squares.
- [ ] The buffered queue has capacity 3.
- [ ] The collector reads until `out` is closed.
- [ ] The sum is 91 with one worker and with two.

## If it fails

- **The program hangs:** `out` is never closed. Call `wg.Wait()` and then
  `close(out)` in the collector goroutine.
- **`fatal error: all goroutines are asleep - deadlock!`:** every worker is
  blocked on a send to `out` while `main` is still sending jobs. Start the
  collector before the producer, or buffer `out`.
- **Results are missing:** the producer closed `jobs` before its last send.
  Close after the send loop.
- **The output order changes:** the collector prints as results arrive. Sort
  `results` before printing.

## Next

[Lesson 45 — Cancellation and caches](45-cancel-and-cache.md)
