> **Archived deep dive.** This page is older background material, not part of the 80-lesson course. It assumes you already finished the course. Read it only after Lesson 80. Start at [START-HERE](../../START-HERE.md). The path is [the course map](../../CURRICULUM.md). The working reference app is [course/app](../../app/).

# Module 08 — Concurrency, performance and the UI thread

**Goal:** keep the app smooth while it scans, downloads, decodes and searches. Learn to measure before you optimise, and to prove there are no races.

**Time:** 7–9 hours.

**Builds:** a worker pool, a prefetching page cache, a thumbnail pipeline, graceful shutdown, benchmarks, and a clean `-race` run.

---

## Repo reading

| File | Read for |
|---|---|
| `internal/library/library.go:LoadMangas` | one goroutine per folder; an error channel nobody drains until the end. |
| `internal/library/library.go:Save` | reading shared slices without the lock. |
| the original reader view | package-level `scale` and `scroll`; two assignments to `Moved`. |
| `internal/ui/library_view.go` | a mutex held during disk I/O in a renderer. |
| `internal/ui/search_view.go` | an unbuffered-in-practice channel that blocks the second search. |

---

## 1. The contract

Write these rules in `docs/CONCURRENCY.md` and hold yourself to them:

1. **Fyne objects are touched only on the app goroutine.** From your goroutines, wrap in `fyne.Do`. No exceptions for "just a Refresh".
2. **Every goroutine has an owner.** The owner cancels it and waits for it. If you cannot name the owner, do not start it.
3. **Every mutex has a scope.** No I/O, no callbacks, no `fyne.Do` while holding a lock.
4. **Every blocking call takes a context.**
5. **Shared state is either immutable, copied on read, or guarded.** Document which.

## 2. The bugs this prevents

The original reader view declares `scale` and `scroll` at package level. Open two books: the second window overwrites `scroll`, so zoom in the first window scrolls the second. The variable is shared mutable state with no owner (F-26).

`Library.Save` reads `l.Mangas` while another goroutine appends. `go test -race` would catch it if there were a test. There is not (F-02).

`library_view.CreateRenderer` locks a package-level mutex and then calls `fyne.LoadResourceFromPath`, which reads the disk. Renderers run on the UI thread, so the UI thread is doing file I/O behind a lock, once per visible tile (F-31).

`search_view.performSearch` sends to `sv.searchDone` after each search. The channel holds one value and is never drained, so the second search blocks in its goroutine forever — a leaked goroutine per search after the first (F-27).

Each bug is a different lesson: ownership, locking scope, I/O on the wrong thread, and a channel without a receiver.

## 3. Patterns you need, precisely

### Bounded worker pool (F-05)

```go
type Pool struct {
    jobs chan func()
    wg   sync.WaitGroup
}

func NewPool(workers int) *Pool {
    if workers <= 0 { workers = min(runtime.NumCPU(), 8) }
    p := &Pool{jobs: make(chan func())}
    for i := 0; i < workers; i++ {
        p.wg.Add(1)
        go func() {
            defer p.wg.Done()
            for job := range p.jobs {
                func() {
                    defer func() {
                        if r := recover(); r != nil {
                            slog.Error("worker panic", "panic", r, "stack", string(debug.Stack()))
                        }
                    }()
                    job()
                }()
            }
        }()
    }
    return p
}

func (p *Pool) Do(ctx context.Context, job func()) error {
    select {
    case p.jobs <- job: return nil
    case <-ctx.Done():  return ctx.Err()
    }
}

func (p *Pool) Close() { close(p.jobs); p.wg.Wait() }
```

Use one pool for metadata scans (CPU + disk) and one for image decoding (CPU + memory). Sizes: scans 4, decodes `max(2, NumCPU/2)`. Measure.

### Generation counter (stale results)

```go
type gen struct {
    mu sync.Mutex
    n  uint64
}
func (g *gen) Next() uint64 { g.mu.Lock(); defer g.mu.Unlock(); g.n++; return g.n }
func (g *gen) Current() uint64 { g.mu.Lock(); defer g.mu.Unlock(); return g.n }
```

In the UI: increment before the request, capture the value, compare when the result arrives, drop stale results. This solves the "type fast, old result overwrites new" bug without any clever cancellation, and it complements cancellation.

### Debounce

One implementation lives in the [cookbook](../../reference/fyne-cookbook.md#debounced-search); do not write a second one. Use 300 ms for search, 1 s for progress saves, 300 ms for config.

### Singleflight

Ten code paths ask for the same series details. One request, ten waiters:

```go
var group singleflight.Group
v, err, _ := group.Do(key, func() (any, error) { return src.Series(ctx, id) })
```

Do not use it for user-initiated refreshes where a stale in-flight call is wrong; use a generation check there.

### Graceful shutdown

```go
type App struct {
    store interface {
        Saver(context.Context)
        Flush() error
    }
    ui interface {
        SetOnQuit(func())
        Run()
    }
}

func (a *App) Run() {
    ctx, cancel := context.WithCancel(context.Background())
    var wg sync.WaitGroup
    wg.Add(1); go func() { defer wg.Done(); a.store.Saver(ctx) }()

    a.ui.SetOnQuit(func() {
        cancel()                       // stop accepting work
        done := make(chan struct{})
        go func() { wg.Wait(); close(done) }()
        select {
        case <-done:
        case <-time.After(2 * time.Second):
            slog.Warn("shutdown timed out")
        }
        a.store.Flush()                 // final atomic write
    })
    a.ui.Run()
}
```

`os.Exit` skips defers. Structure `main` as `func main(){ os.Exit(run()) }` and keep every `defer` inside `run`.

### Lock ordering

If two locks must be held, define a global order and document it. Better: do not hold two locks. In this app you can avoid it entirely — one store lock, one cache lock, never nested. If you must call out while holding a lock, copy what you need, unlock, then call.

## 4. Measure first

Do not guess where it is slow. Three commands answer almost every question.

```bash
# CPU profile of a benchmark
go test ./internal/formats -bench . -cpuprofile cpu.out -benchtime 3s
go tool pprof -top -nodecount=20 cpu.out

# Memory: who allocates
go test ./internal/thumbs -bench . -memprofile mem.out
go tool pprof -top -alloc_space mem.out

# Live app: block and mutex profiles reveal locks held too long
# add net/http/pprof on a localhost port behind a -debug flag, then:
go tool pprof http://localhost:6060/debug/pprof/block
```

Also use `go test -benchmem` for allocation counts per operation; that number predicts GC pressure better than time does.

**Exercise 8.1** — Write benchmarks: `BenchmarkScanSeries` (100 chapters on disk), `BenchmarkDecodeZipPage`, `BenchmarkThumbnail160`, `BenchmarkStoreSeries1000`. Record the numbers in `notes/journal.md`. You will compare after optimising.

## 5. Performance targets

Set targets, then design backwards. Suggested:

| Interaction | Target | How |
|---|---|---|
| Cold start to interactive | < 1 s with 500 series | load index only; no decoding; no network |
| Library scroll | 60 fps | thumbnails pre-sized, virtualised or lazy grid |
| Open a chapter | < 200 ms to first page | streaming ZIP, cached thumbnail-sized decode first |
| Page turn | < 50 ms cached, < 250 ms uncached | prefetch ±2 pages at display resolution |
| Search | < 2 s to first results | per-source timeout, partial results |
| Memory, 500 series | < 300 MB RSS | LRU thumbnails, page window of 5 |
| Quit | < 2 s | cancel and flush, no blocking joins |

The original violates most of these: it decodes nothing at startup but extracts whole archives on open, renders every PDF page at 1600 px, and holds an unbounded image cache.

## 6. Making it fast, in order of payoff

1. **Do less.** No decode during scan. No extraction for ZIP. No full-book PDF render. No network on startup.
2. **Decode at display size.** A 2000 px page displayed at 800 px width wastes 6× the memory and time. Decode, then downscale, keep the source only if zoom requires it. For zoom, cache the decoded original but resize on demand and cache resized tiles.
3. **Prefetch a small window.** Next and previous page, plus the next two in the reading direction. Cancel when the user jumps.
4. **Virtualise.** `widget.List` already reuses rows. Do not build 5,000 widgets in a `VBox` — the original's chapter grid does exactly that and will stall on a long series.
5. **Cache with a cap.** LRU by bytes for thumbnails and pages. A cache without a cap is a leak with extra steps.
6. **Avoid allocations in hot paths.** Reuse buffers with `sync.Pool` for decode buffers and JSON bodies. Build strings with `strings.Builder`, not `+=` in a loop.
7. **Sort once.** Natural sort is O(n log n); doing it in `UpdateItem` is O(n² log n) across a scroll.

**Exercise 8.2** — Build a library fixture of 1,000 generated series (tiny PNGs, 3 chapters each). Measure startup, scroll, and memory. Apply items 1–5. Measure again. Write the before/after table in your journal. Do not claim an improvement without the numbers.

## 7. Races you will actually hit

| Symptom | Cause | Fix |
|---|---|---|
| Blank panel after clicking fast | UI update from goroutine | `fyne.Do` + generation check |
| Crash in `Refresh` | slice mutated during range | snapshot under lock |
| Second search never returns | channel send with no receiver | delete the channel, use contexts |
| Zoom jumps to another window | package-level state | state on the view struct |
| Dialog appears twice | double-click starts two goroutines | disable the button until done |
| Data race on a slice header | append from two goroutines | one writer, or lock around append + copy |

Run `go test -race ./...` in CI from now on. It is not optional. A race that "works" on your machine is a bug that ships.

**Exercise 8.3** — Write a deliberately racy test (two goroutines appending to a slice), confirm `-race` catches it, then fix it. Keep the fixed version as a regression test.

## 8. Memory, specifically images

Image memory is the whole ballgame for a reader:

```
RGBA bytes = width × height × 4
2000×3000 page = 24 MB
```

Five pages in memory = 120 MB. Twenty = 480 MB. So:

- A page window of 3–5, not 20.
- Thumbnails at 320 px wide: 320×440×4 ≈ 0.56 MB each; 200 of them ≈ 112 MB. Cap by bytes at ~96 MB.
- Drop the decoded page when it scrolls more than 3 pages away.
- `runtime.GC()` is not a fix. Reducing retained memory is.

**Exercise 8.4** — Add a memory budget to the page cache: `maxBytes`, evict LRU, and a test that inserts 50 fake 1 MB images and asserts the cache stays under the cap.

## 9. What not to do

- **`time.Sleep` as synchronisation.** The original's `downloadChapter` sleeps 2 seconds and reports success. Never ship fake work.
- **`sync.WaitGroup` inside a loop without `Add` before the goroutine.** Classic race, `Add` after `go` can panic or under-wait.
- **Recovering panics globally and continuing.** Recover per worker job, log with stack, drop that job. A global recover hides corruption.
- **`GOMAXPROCS` tuning.** Leave it alone unless you have a measurement.
- **Goroutine pools for everything.** A pool is for CPU-bound or IO-limited work. For one-off fire-and-forget with an owner, a bare goroutine is fine.

---

## Checkpoint

- [ ] `docs/CONCURRENCY.md` exists with the five rules.
- [ ] One bounded scan pool and one decode pool, both closed on quit.
- [ ] Every goroutine is cancellable and awaited; quit finishes in under 2 s.
- [ ] Search uses cancellation + generation; no stray channels.
- [ ] Page cache has a byte cap and prefetches ±2.
- [ ] Thumbnails are decoded off-thread, sized for display, cached in an LRU.
- [ ] `go test -race ./...` is clean locally (the CI gate arrives in module 12).
- [ ] Benchmarks exist and the before/after table is in your journal.
- [ ] Startup with 1,000 series is under 1.5 s on your machine (state the machine).

## Pitfalls

- **Optimising without profiling.** You will make the wrong thing fast.
- **Caching without a key that includes mtime/size.** Stale forever.
- **Fyne `Do` in a tight loop.** Ten thousand queued closures freeze the UI as surely as ten thousand direct calls. Batch updates.
- **A `context.WithCancel` whose cancel is never called.** Leaks the context and its children. `defer cancel()` always.
- **Benchmarking with a warm cache only.** Measure cold start too, with `-count=1` and a fresh temp dir.

## Resources

- `go doc runtime/pprof`, `go doc net/http/pprof`, `go tool pprof -h`.
- "Profiling Go Programs" (Go blog) — the standard walkthrough.
- `docs.fyne.io/started/goroutines` — re-read it after this module; it will make more sense.
- `golang.org/x/sync` — `errgroup`, `singleflight`, `semaphore`.
