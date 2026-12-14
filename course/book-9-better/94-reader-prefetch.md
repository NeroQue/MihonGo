# 94. Reader prefetch

**Time:** 75 min
**Builds on:** [Lesson 54 — Reader state and paging](../book-5-product/54-reader-state.md) and [Lesson 80 — Wire the screens](../book-8-measure/80-wire-screens.md). You need: a current page, a page loader and the reader's page-change path.

A reader should load the next page before the reader asks for it. It should not load every page in the chapter. It should also stop loading pages that are no longer near the current page. Without a limit, a fast page turn can start dozens of requests, fill memory and make the page the reader wants wait behind old work.

This lesson builds the small policy before the goroutines. A prefetch plan is a list of page numbers. The plan has a current page, a total page count and a look-ahead count. It never includes the current page, because the reader loads that page now. It never goes past the last page, and it returns an empty plan at the last page. Moving into the next chapter is a separate decision; the last page must not silently download chapter two.

A cache key identifies one image completely. The key includes the series, the chapter and the page. If the app has more than one image quality, the key includes that too. Two chapters can both have page 4; a key with only the page number would show the wrong image.

A context carries cancellation through the loader. The prefetcher checks the context before each page and returns as soon as it is canceled. The cache is bounded separately from the request limit. The request limit caps work in flight; the cache limit caps memory after the work returns. Both limits are needed.

## What you build

A page turn shows a blank frame while the next image loads. Loading every page when the chapter opens fixes that and costs memory for 200 images the reader may never see.

**Prefetch** loads a few pages around the current one. The plan is a pure function: given the current page, the total and a look-ahead count, it returns the pages worth loading. A separate loader does the work, and a call budget stops it when the reader turns pages faster than the images arrive.

The plan and the cache live in `internal/reader/state.go`. The lab plans pages for a middle page and for the last page of a ten-page chapter.

## Type this

`Plan` holds the whole policy. It takes three integers and returns page numbers, so you can test it without a network. Page 3 with two pages ahead gives 4 and 5. The current page is left out because the reader loads that page now. The last page gives an empty plan.

`Prefetcher.Run` walks the plan. Before each page it checks `ctx`, and when the context is done it returns the error and keeps what is already cached. `Max` counts calls, so a reader who turns pages faster than images arrive cannot grow the queue.

The cache is a map from `Key` to a name. `Key` carries the series, the chapter and the page, because page 4 exists in every chapter. The loader in the lab is a fake, and it cancels the context on its second call.

```go
package main

import (
	"context"
	"fmt"
)

type Key struct {
	Series  string
	Chapter string
	Page    int
}

func (k Key) String() string {
	return fmt.Sprintf("%s/%s/%d", k.Series, k.Chapter, k.Page)
}

type Prefetcher struct {
	Max   int
	Load  func(context.Context, Key) (string, error)
	Cache map[Key]string
	Calls int
}

func (p *Prefetcher) Run(ctx context.Context, keys []Key) error {
	if p.Max <= 0 {
		return fmt.Errorf("max must be positive")
	}
	for _, key := range keys {
		if p.Calls >= p.Max {
			break
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		p.Calls++
		value, err := p.Load(ctx, key)
		if err != nil {
			return err
		}
		p.Cache[key] = value
	}
	return ctx.Err()
}

func Plan(current, total, ahead int) []int {
	if current < 1 || current >= total || ahead < 1 {
		return nil
	}
	last := current + ahead
	if last > total {
		last = total
	}
	pages := make([]int, 0, last-current)
	for page := current + 1; page <= last; page++ {
		pages = append(pages, page)
	}
	return pages
}

func main() {
	plan := Plan(3, 5, 2)
	fmt.Printf("plan: %v\n", plan)
	fmt.Printf("last page plan: %d\n", len(Plan(5, 5, 2)))

	ctx, cancel := context.WithCancel(context.Background())
	prefetch := &Prefetcher{
		Max:   3,
		Cache: make(map[Key]string),
	}
	calls := 0
	prefetch.Load = func(ctx context.Context, key Key) (string, error) {
		calls++
		if calls == 2 {
			cancel()
		}
		return key.String(), nil
	}

	err := prefetch.Run(ctx, []Key{
		{Series: "blue", Chapter: "ch1", Page: 4},
		{Series: "blue", Chapter: "ch1", Page: 5},
		{Series: "blue", Chapter: "ch2", Page: 1},
	})
	fmt.Printf("cached=%d\n", len(prefetch.Cache))
	fmt.Printf("calls=%d\n", prefetch.Calls)
	fmt.Printf("error=%v\n", err)
	fmt.Printf("cache blue/ch1/4=%s\n", prefetch.Cache[Key{Series: "blue", Chapter: "ch1", Page: 4}])
	fmt.Printf("cache blue/ch1/5=%s\n", prefetch.Cache[Key{Series: "blue", Chapter: "ch1", Page: 5}])
}
```

The plan from page 3 with two pages ahead is pages 4 and 5. At page 5 the plan is empty. The fake loader cancels the context on its second call. `Run` sees the cancellation before the third request, so it has cached two pages and made two calls. The `Max` field would stop the loop at three even without cancellation. That is the difference between a bound and a cancellation.

## Run this

```bash
go run main.go
```

## See this

```text
plan: [4 5]
last page plan: 0
cached=2
calls=2
error=context canceled
cache blue/ch1/4=blue/ch1/4
cache blue/ch1/5=blue/ch1/5
```

## How it works

### Step 1: the plan clamps at both ends

`current < 1 || current >= total` returns no pages, and the look-ahead stops at `total`. A plan that asks for page 11 of 10 makes the loader request a page that does not exist, and the reader sees an error at the end of every chapter.

### Step 2: the cache key names all three parts

`Key{Series, Chapter, Page}` prints as `series/chapter/page`. A key of the page number alone returns chapter two's page three when the reader opens chapter three. The series is in the key because two sources can use the same chapter number.

### Step 3: the budget is counted, not timed

`if p.Calls >= p.Max { break }` stops after a fixed number of loads. A time-based limit depends on how fast the network is, and a slow connection then starts forty requests inside one second of wall time.

### Step 4: the context ends stale work

`ctx.Err()` is checked before each load. A page turn cancels the old context, and the loop returns at the next check. Without it, a fast reader queues work for pages they have already left.

### Step 5: policy stays pure

`Plan` takes three numbers and returns a slice of numbers. It imports no image package and no Fyne type. That is what makes the four cases in task 1 a table test, and it keeps the loader the only part that can hang.

## Your turn

Keep the policy pure and the I/O outside it. The pure part is easy to test; the loader is the part that can hang or leak.

1. Create a prefetch model next to `internal/reader/state.go`. It owns the look-ahead count, the cache key and the bounded request plan. It must not import Fyne. **Check:** a test calls the plan with pages 1 of 1, 1 of 10, 9 of 10 and 10 of 10.

2. Add the image quality or format to the cache key if the app requests more than one variant. Do not add the full URL as the key; a CDN URL can change while the image stays the same. **Check:** two chapters with page 4 produce two cache entries.

3. Start one prefetch window when the reader opens and when the current page changes. Cancel the previous window before starting the next. **Check:** a fake loader sees no request from the old window after a page change.

4. Limit concurrent loads with `internal/work/pool.go` or a small semaphore. The plan may name three pages; the pool decides how many run at once. **Check:** a loader that records the maximum active calls never records more than the configured limit.

5. Add a byte budget to the cache. Evict the least recently used page when the budget is exceeded, but keep the current page and the next page. **Check:** loading 20 pages of 1 MiB with a 5 MiB budget leaves at most 5 MiB and never evicts the current page.

6. At the last page, return an empty plan. Do not start the next chapter until the reader asks to advance. **Check:** turning to the last page starts zero loads for the next chapter.

7. Keep the loaded image on the screen model in `internal/ui/series.go`. If your app has a Fyne window, deliver the widget update with `fyne.Do`; the loader goroutine must never touch a widget. **Check:** `go test -race ./...` passes while a fake loader runs in the background, and the model has no second image copy.

8. Add a test that cancels the context after the first page. The test must assert that the second page was not requested and that the first page stayed in the cache. **Check:** the call count is one and the returned error is `context.Canceled`.

## Check your work

- [ ] The plan never includes the current page.
- [ ] The plan stops at the last page and never starts the next chapter.
- [ ] A page change cancels the previous window.
- [ ] The cache key includes series, chapter and page.
- [ ] Load concurrency and cache memory both have limits.
- [ ] The screen model keeps no second copy of the loaded image.

## If it fails

- **The wrong cover appears on page 4:** the cache key uses only the page number. Include the series and chapter, and the image variant if one exists.
- **A fast page turn shows an old page:** the old context was not canceled. Cancel before you start the new window, and check `ctx.Err()` before every load.
- **The app runs out of memory after a long read:** the cache has no byte budget. Evict by size, not by page count, because page images differ in size.
- **The last page downloads the next chapter:** the plan does not know the last page. Return an empty plan when `current >= total`.
- **The window freezes on a slow load:** the loader runs on the UI goroutine. Start it in the pool and deliver the result with `fyne.Do`.
- **The race detector reports a map write:** the cache is shared without a mutex. Protect it, or keep one cache per reader session.

## Next

[Lesson 95 — Reader tone](95-reader-tone.md)
