# 46. Measure and checkpoint

**Time:** 60 min
**Builds on:** [Lesson 43 ,  Aggregated search](43-aggregated-search.md) and [Lesson 45 ,  Cancellation and caches](45-cancel-and-cache.md). You need: a cache with a limit and a search that can fail.

## What you build

![46-measure](../images/46-measure.png)

A number you did not measure is a guess. Lesson 45 added a cache with a limit. Nobody knows yet whether that cache saves work in the real search, because nobody counted.

This lesson counts. The program runs a thousand lookups over a hundred keys and prints hits, misses and entries. Those three numbers are the same on every machine, so a reader on Windows and a reader on Linux can compare notes.

Time is the other kind of number. A millisecond count from one laptop means nothing on another, so this lesson keeps time out of the printout. It shows how to measure time properly, in a benchmark, and what to write next to the number so another person can repeat it.

In the app, the count belongs with the cache in `internal/work/cache.go`, and the result goes in `notes/journal.md`.

Three counters and one constant are the whole program: `operations`, `hits`, `misses` and `cache entries`. `main` prints them in one block, then prints the target as a separate line, labelled as a promise.

## Type this

The lab maps each operation to a key in a fixed range: `key := i % 100`. The modulo operator returns the remainder of a division, so the key walks 0 to 99 and then starts again.

The first hundred operations meet each key once, so every one of them misses. The next nine hundred operations meet keys that are already in the map, so every one of them hits. A **hit rate** is hits divided by all lookups. Here it is 900 / 1000, or 90 per cent.

The map stores `bool`, because this lab only asks whether a key is present. A real cache stores the response body or the image bytes. The counting rule does not change.

`operations`, `hits`, `misses` and `cache entries` are the four names to keep apart. `operations` is what the loop asked for. The other three describe what happened. Print all four, because a hit count alone cannot tell you whether the cache helped or the loop ran fewer times.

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

## How it works

### Step 1: a constant, not a magic number

```go
const operations = 1000
```

`const` gives a name to a value that never changes. The loop bound and the printout read the same name. When you change the workload in `Your turn`, one edit changes both, so the printed count cannot disagree with the work done.

`const` values are replaced at compile time. There is no variable to read at run time, and no way to change the count by accident. Hard-code `1000` in the loop and again in the print and the two drift: change one, forget the other, and the printed numbers are wrong about the work that just ran.

### Step 2: the key repeats

```go
key := i % 100
```

With `i` from 0 to 999 and 100 as the divisor, the key covers each value exactly ten times. The first pass through 0 to 99 fills the map. The nine passes after it find every key.

Change 100 to 1000 and the result flips to `hits=0 misses=1000`. Change it to 1 and the result is `hits=999 misses=1`. The hit rate is a property of the key space, not of the machine.

That is the trap in a measurement like this. Pick the divisor to make the cache look good and `hits=999` proves nothing: the key never repeats within a page turn, so the cache is never asked a second question. Write down why the key space is 100 before you read the rate, or the number tells you a story about the loop instead.

### Step 3: one counter per lookup

```go
if c.data[key] {
	hits++
} else {
	misses++
	c.data[key] = true
}
```

Every pass adds exactly one to exactly one counter. That invariant is what makes the printout trustworthy. If both counters can stay still, or both can grow, the totals stop matching `operations` and the measurement is worthless.

The map read on a missing key returns the zero value for `bool`, which is `false`. No error, no panic. That is why a plain `if` is enough here, and why a map is a good fit for a set of seen keys.

### Step 4: three numbers with different jobs

`operations` says how much work was asked for. `hits` and `misses` say how the cache answered. `cache entries` says how much memory the cache holds.

Read them together. A cache with an entry count of 100 and no limit is fine. A cache with an entry count of 100 000 is the bug Lesson 45 fixed. A hit rate of 90 per cent with a hundred entries is the useful case; a hit rate of 0 per cent with a hundred entries means the key changes on every call, so the cache never helps.

Read one number alone and it misleads. `hits=900` sounds good until you divide by `operations` and see 900 out of 2000. Print the rate, or do the division by hand, before you call a cache useful.

### Step 5: the target line is a promise, not a result

`fmt.Println("target: page turn under 50ms cached")` prints a sentence the program never checks. A target is a decision made before measuring: this action should feel instant, so the budget is 50 ms. Keep targets separate from results. A result is a number the program produced; a target is the number you wanted.

Mixing them is the mistake this line prevents. Put a target in the results block and the next reader copies `50ms` as if the program had measured it. Six months later nobody knows whether the cache met the budget or the number was typed. Two headings, two meanings, no ambiguity.

### Step 6: where time belongs

Wall-clock time changes with the CPU, the load from other programs and the temperature of the machine. A **benchmark** is a test function named `Benchmark...` that runs the same code many times and reports the average cost. Run it like this:

```bash
cd ~/code/yomu
go test -bench . -benchmem ./internal/work
```

The output has one line per benchmark with `ns/op` (nanoseconds per operation), `B/op` (bytes allocated per operation) and `allocs/op` (separate allocations per operation). Bytes and allocations are as important as time: an allocation per lookup means the garbage collector runs during a page turn.

Three rules make a benchmark believable. Run it three times and keep the middle result. Write the machine name next to the number. Measure one change at a time, so you know what caused the difference.

## Your turn

Write the prediction before you run the program. A prediction that turns out wrong teaches more than a number you copied.

1. Create `notes/journal.md` with a table of three columns: operations, hits, misses. Add the row `1000 | 900 | 100`. **Check:** the file exists and the row is readable in a plain editor.
2. Change the loop to 2000 operations over the same 100 keys and write your predicted hits and misses before you run it. **Check:** the prediction is in the journal above the result.
3. Run the program and write the real counts beside the prediction. **Check:** the real counts match the output, and you can say why the first 100 lookups miss.
4. Add a benchmark for the cache in `internal/work` and run `go test -bench . -benchmem ./internal/work` three times. **Check:** the command exits 0 and the middle run shows `ns/op`, `B/op` and `allocs/op`.
5. Write the machine name and the middle numbers in the journal. **Check:** another person on the same machine can repeat the number within a few per cent.

## Check your work

- [ ] The journal holds the prediction before the result.
- [ ] The 2000-operation run reports 1900 hits and 100 misses.
- [ ] The benchmark command names the package, not one file.
- [ ] The timing record includes the machine name and the middle of three runs.

## If it fails

- **The new run still says 1000:** the print uses the `operations` constant, so change the constant, not the text in `Printf`.
- **Hits and misses do not add to operations:** one branch increments nothing. Every pass must reach one counter, and a miss must also store the key.
- **`go test -bench` reports no benchmarks:** the function must start with `Benchmark`, take `*testing.B`, and sit in a `_test.go` file inside the package directory.
- **`go: cannot find main module`:** the command ran outside the app. Use `.\internal\work` on Windows PowerShell and `./internal/work` in bash.
- **The hit rate is 0 per cent:** the key includes the operation number, so no key repeats. Use `i % 100`, not `i`.

## Next

[Lesson 47 ,  The router](../book-5-product/47-router.md)
