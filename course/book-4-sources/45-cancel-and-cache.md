# 45. Cancellation and caches

**Time:** 75 min
**Builds on:** [Lesson 44 ,  Worker pools](44-worker-pools.md). You need: a pool that runs jobs, a `context`, and a collection with a size limit.

## What you build

![45-cancel-and-cache](../images/45-cancel-and-cache.png)

Lesson 44 left you with a pool of workers that take jobs from a channel. The pool has one fault. When the reader closes a search screen, the jobs keep running. Each job still counts a result nobody will read. The app feels busy while the screen is gone.

The second fault is memory. A thumbnail cache that only adds entries grows until the process runs out of memory. Every cache needs a limit and a rule for what leaves when the limit is reached.

This lesson adds both rules. A `context` carries a cancel signal into the loop, and the loop reads that signal before each item. A small cache with a fixed limit drops the oldest key when a new key arrives.

In the app, the cancel check belongs with the client in `internal/httpclient/client.go`, and the cache belongs in `internal/work/cache.go`.

## Type this

A **cancel signal** is a value that flips from "go on" to "stop". `context.WithCancel` returns two values: a context and a function. Call the function and the context is cancelled. Every function that holds the same context can see the change.

The check is `ctx.Err()`. It returns `nil` while the work may continue. After `cancel()` it returns an error. The loop reads it at the top of each pass, so no new item starts after the signal arrives.

`Put` writes a key and `Get` reads one back with a second value that says whether the key was there. The cache is a **FIFO** cache: first in, first out. New keys join the end of a list. When the cache is full, the key at the front of the list leaves. FIFO is the easiest eviction rule to see in output, and it is not the best one. A real thumbnail cache should drop the least recently used image. `internal/work/cache.go` does that; this lab keeps the simple rule so the counters stay readable.

```go
package main

import (
	"context"
	"fmt"
)

type cache struct {
	limit   int
	keys    []string
	data    map[string]string
	evicted int
}

func newCache(limit int) *cache {
	return &cache{
		limit: limit,
		keys:  make([]string, 0, limit),
		data:  make(map[string]string),
	}
}

func (c *cache) Put(key, value string) {
	if _, ok := c.data[key]; !ok && len(c.data) >= c.limit {
		oldest := c.keys[0]
		delete(c.data, oldest)
		c.keys = c.keys[1:]
		c.evicted++
	}
	if _, ok := c.data[key]; !ok {
		c.keys = append(c.keys, key)
	}
	c.data[key] = value
}

func (c *cache) Get(key string) (string, bool) {
	value, ok := c.data[key]
	return value, ok
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	done := 0
	for i := 0; i < 5; i++ {
		if ctx.Err() != nil {
			break
		}
		done++
		if done == 1 {
			cancel()
		}
	}
	fmt.Printf("done=%d cancelled=%v\n", done, ctx.Err() != nil)

	c := newCache(2)
	c.Put("a", "1")
	c.Put("b", "2")
	c.Put("c", "3")
	_, hit := c.Get("a")
	fmt.Printf("cache=%d evicted=%d hit-a=%v\n", len(c.data), c.evicted, hit)
}
```

## Run this

```bash
go run main.go
```

## See this

```text
done=1 cancelled=true
cache=2 evicted=1 hit-a=false
```

## How it works

### Step 1: two values from one call

```go
ctx, cancel := context.WithCancel(context.Background())
```

`context.Background()` is the empty parent. `WithCancel` wraps it and returns the new context plus the cancel function. The function is the only way to cancel this context, so keep it next to the code that starts the work.

Two mistakes live on this line. Swap the order and write `cancel, ctx :=` and `ctx` is a function, so `ctx.Err()` does not compile. Drop `cancel` with `_` and the context is never cancelled: the loop runs to the end, the screen shows work for a page the reader left, and nothing in the code looks wrong.

### Step 2: the check goes at the top of the loop

```go
if ctx.Err() != nil {
	break
}
```

Put the check before the work, not after it. The work costs time. If the check runs at the bottom, one more item always runs after the cancel arrives. With the check at the top, the loop stops before the next item starts.

`break` leaves the loop. The function still returns normally, and the caller can read `ctx.Err()` to learn why the loop ended early.

### Step 3: cancel from inside the loop

```go
done++
if done == 1 {
	cancel()
}
```

The first pass finishes one item, then cancels. The second pass reads the cancelled context and stops. `done` stays at 1, and the loop never reaches 5.

Calling `cancel()` twice is safe. Go runs the cancel work once and ignores the second call. The reason to call it is not tidiness: a context holds a reference to its parent until it is cancelled. Long-lived servers leak memory when they forget this.

### Step 4: the printed line proves the count

`fmt.Printf("done=%d cancelled=%v\n", done, ctx.Err() != nil)` prints `done=1 cancelled=true`. Two facts in one line: the loop stopped after one item, and the reason was a cancel.

If the line prints `done=5`, the check is in the wrong place or `cancel` is not the function returned by `WithCancel`. If it prints `cancelled=false` with `done=1`, something else stopped the loop, and the reason you think you have is not the reason the code has. Read both parts of the line together, never one alone.

### Step 5: two structures for one cache

```go
keys  []string
data  map[string]string
```

A map answers "what is the value for this key" in one step. A map has no order. The cache also needs to know which key arrived first, so it keeps a slice of keys in arrival order. The slice is the memory of the eviction rule; the map is the fast lookup.

Two structures mean one rule: every write must keep both in step. A key in `keys` with no entry in `data` is the easy bug to write. The eviction then deletes a key that is not there, `delete` does nothing and reports nothing, and the cache quietly stops at its limit with entries it can never free. Read `len(c.keys)` against `len(c.data)` in a test and the drift shows up at once.

### Step 6: evict before insert, and only for a new key

```go
if _, ok := c.data[key]; !ok && len(c.data) >= c.limit {
```

The comma-ok form asks two questions at once: is the key present, and what is its value. A write to an existing key must not evict anything, because the cache does not grow. A write to a new key is the only case where the limit matters.

`c.keys = c.keys[1:]` drops the first key by moving the slice start. That is cheap, and it keeps the order for the next eviction.

### Step 7: what the lab leaves out

`len(c.data)` counts keys. For images, count bytes. A four-thousand-pixel PNG and a small icon are not equal cache entries, and a limit of 200 keys says nothing about memory: twenty large covers can take more room than two thousand icons. `internal/work/cache.go` counts bytes and drops the least recently used entry. The lesson after this measures both.

The eviction rule is the other gap. FIFO drops the image the reader opened first, even if they opened it again a second ago. A cache used that way keeps the oldest entry and throws away the one in front of the reader, so the next page turn misses. LRU fixes it and costs one more field per entry.

## Your turn

Keep the FIFO rule while you make the limit visible.

1. Change the cache limit to three and run the program. **Check:** the second line reads `cache=3 evicted=0 hit-a=true`.
2. Add a fourth insert with a new key. **Check:** the oldest key `a` is gone, `evicted=1`, and the cache still holds three entries.
3. Add a `Bytes` method to `internal/work/cache.go` that returns the total length of every stored value. **Check:** three values of one byte report `3`, and the number changes when one value grows.
4. Call `cancel()` once before the loop starts and run again. **Check:** with the check at the top the line reads `done=0 cancelled=true`. Move the check to the bottom of the loop and it reads `done=1`, which shows why the check belongs at the top. Put it back.
5. Add a test in `internal/work` for the byte limit: insert values until the limit is crossed, then assert that the total stays under the limit. **Check:** `go test ./internal/work` passes, and the test fails when you raise the limit inside the test setup only.

## Check your work

- [ ] A limit of three keeps the first three keys and evicts nothing.
- [ ] The fourth insert removes exactly one key.
- [ ] `Bytes` sums value lengths, not the number of keys.
- [ ] A cancelled context stops the loop before the next item starts.

## If it fails

- **`done=5 cancelled=true`:** the check runs after the work. Move `if ctx.Err() != nil` above `done++`.
- **`panic: runtime error: index out of range [0] with length 0`:** `Put` evicted from an empty `keys` slice. Create it with `make` in `newCache` and evict only when `len(c.data) >= c.limit`.
- **`cache=3 evicted=0`:** the limit is still two, or the eviction test uses `>` instead of `>=`. Print `c.limit` to see which.
- **`assignment to entry in nil map`:** `newCache` was replaced by a struct literal without `data: make(map[string]string)`.
- **`cache=1 evicted=2`:** `Put` adds the key twice. The append must sit inside the `if _, ok := c.data[key]; !ok` check.

## Next

[Lesson 46 ,  Measure and checkpoint](46-measure.md)
