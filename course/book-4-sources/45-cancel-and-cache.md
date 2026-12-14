# 45. Cancellation and caches

**Time:** 75 min

**Builds on:** [Lesson 44 — Worker pools](44-worker-pools.md). You need: a pool, a context, and a bounded collection.

Two habits keep a desktop app responsive: stop work when the user leaves, and cap every cache by bytes. This lab shows both with small counters.

## Type this

This is a complete program. A loop stops after the context is cancelled. A two-item cache evicts the oldest item. In the app, the cancel check belongs with the client in `internal/httpclient/client.go`; the cache belongs in `internal/work/cache.go`.

```go
package main

import (
	"context"
	"fmt"
)

type cache struct {
	cap     int
	order   []string
	data    map[string]string
	evicted int
}

func newCache(cap int) *cache {
	return &cache{
		cap:   cap,
		data:  make(map[string]string),
		order: make([]string, 0, cap),
	}
}

func (c *cache) Put(key, value string) {
	if _, ok := c.data[key]; !ok && len(c.data) >= c.cap {
		oldest := c.order[0]
		delete(c.data, oldest)
		c.order = c.order[1:]
		c.evicted++
	}
	if _, ok := c.data[key]; !ok {
		c.order = append(c.order, key)
	}
	c.data[key] = value
}

func (c *cache) Get(key string) (string, bool) {
	v, ok := c.data[key]
	return v, ok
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

A **context** carries a cancel signal and an optional deadline between functions. `cancel()` closes its `Done` channel. `ctx.Err()` is checked before each item; after `cancel()`, the next pass stops. The worker does not finish the whole queue.

The cache evicts the **oldest inserted** item (FIFO). A real thumbnail cache should evict the least recently used item (LRU). The app's `internal/work/cache.go` uses a byte-capped LRU; this lab uses FIFO items so the eviction is visible. Start with FIFO; the important part is the cap.

`len(c.data)` is the item count. For images, count bytes, not items. A 4,000-pixel PNG and a 100-byte icon are not equal.

## Run this

```bash
go run main.go
```

## See this

```text
done=1 cancelled=true
cache=2 evicted=1 hit-a=false
```

## Your turn

Keep the FIFO rule while you make the size visible.

1. Change the cache cap to three. Run the program. **Check:** `hit-a=true`, `evicted=0`, and the cache holds three entries.
2. Add a fourth insert. **Check:** the oldest key `a` is evicted, `evicted=1`, and the cache still holds three entries.
3. Add `Bytes()` to `internal/work/cache.go`. It returns the total length of every stored value. **Check:** three values of 1 byte report `3`, not `3` entries.
4. Add a test for the cap and one for `Bytes`. **Check:** the cap test never exceeds three entries; the byte test changes when a value changes size.

## Check your work

- [ ] A cap of three keeps all three first keys.
- [ ] The fourth insert evicts exactly one key.
- [ ] `Bytes()` sums value lengths, not the number of keys.
- [ ] Cancelling the context still stops the loop.

## If it fails

- **`hit-a` is still false:** the cap is still two; change `newCache(3)`.
- **`Bytes()` returns 3 for three 4-byte values:** it counts entries; sum `len(value)` instead.
- **The cache grows past three:** the eviction loop runs only on an existing key; run it after every new insert.
