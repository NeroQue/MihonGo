> **Archived deep dive.** This page is older background material, not part of the 80-lesson course. It assumes you already finished the course. Read it only after Lesson 80. Start at [START-HERE](../../START-HERE.md). The path is [the course map](../../CURRICULUM.md). The working reference app is [course/app](../../app/).

# Module 01 — Go for a real program

**Goal:** use the parts of Go this app needs, correctly, before you write a single widget. Every idea here appears in the original, often done twice or done wrong.

**Time:** 6–8 hours.

**Builds:** `internal/paths`, `internal/errs`, a bounded worker pool, a `PageSource` interface with three fakes, and your first table test and benchmark.

**Before this module:** finish [Book 1 — Go from zero](../../book-1-go/README.md), Lessons 1–16, or have the same Go knowledge. If you have never written Go, do those lessons first.

---

## Repo reading

| File | Read for |
|---|---|
| `internal/sources/core/types.go` | a small, correct interface. This is the model to copy. |
| `internal/library/library.go` | `sync.RWMutex`, goroutines, error channels, JSON streaming. |
| `internal/config/config.go` | `encoding/json`, `os.UserConfigDir`, ignored errors. |
| `pkg/file/file.go` | `io.Copy`, `filepath.Walk`, `defer`. |
| `internal/reader/reader.go` | interface-shaped behaviour hard-coded as `if` chains. |
| `cmd/mihongo/main.go` | `defer`, `runtime`, log setup, and a misuse of finalizers. |

---

## 1. Packages and the shape of a module

Go's unit is the package, not the file. The compiler enforces the import graph, so packages *are* your architecture.

The original uses:

```
cmd/mihongo        → internal/app → all internals → pkg/*
```

and violates it in two directions: `internal/config` calls up into the UI through a function field, and `internal/ui` writes library files. Imports must point inward: UI → application → domain, never back.

Rules for your project:

- `internal/` for code you may change freely. Nothing outside your module can import it. That is the point.
- `cmd/yomu/main.go` is the only `package main`. It does three things: parse flags, construct dependencies, call `Run`. Nothing else. If your `main` exceeds 60 lines, move code.
- `pkg/` in the original is a lie: nothing external imports it. Use `internal/` for all of it. Create `pkg/` only when you publish a library.
- Name packages by what they provide (`library`, `reader`, `sources`), not by layer (`utils`, `helpers`, `models`).

**Do:** `go list -deps ./... | wc -l` at the end of each module. If the number jumps, find out why.

## 2. Interfaces: accept small, return concrete

**The original's** `Source` interface (not the one you will write: yours is `domain.Page`-based and lives in module 07) is good:

```text
type Source interface {
    ID() string
    Name() string
    Search(query string) ([]Manga, error)
    GetMangaDetails(id string) (Manga, error)
    GetChapters(mangaID string) ([]Chapter, error)
    GetPages(chapterID string) ([]Page, error)
}
```

It is defined *where it is used* (in the consumer's package, `core`), not next to each implementation. That is the Go convention: the consumer declares what it needs.

What is wrong around it is the extra `BaseSource` with `GetID()` and `GetName()` — methods the interface never asks for. Two ways to do one thing is a smell. Pick one.

For your rebuild, define capability interfaces at the point of use:

```go
// package page — a leaf imported by both the reader and the format adapters
type PageSource interface {
    Count() int
    Page(ctx context.Context, i int) (image.Image, error)
    Close() error
}
```

Three implementations: folder, archive, PDF. The reader never asks "what type is this?" again. That single interface deletes findings F-14, F-18, F-19 and half of F-47.

**Exercise 1.1** — Write `PageSource` plus three stubs: `folderSource`, `archiveSource`, `pdfSource`. Return `errors.ErrUnsupported` from PDF for now. Write a table test that calls `Count` and `Page(0)` on all three.

## 3. Errors: wrap, classify, never swallow

The original does all three wrong:

- `config.SetReadingDirection` calls `c.Save()` and throws the error away.
- `app.New` uses `fmt.Errorf(errMsg)` with a variable (vet error) instead of `errors.New`.
- `mangadex.doRequest` discards the response body, so a 400 says only "unexpected status code: 400".
- `ui.BaseApp.ShowError` is a TODO that calls `fyne.LogError`.

Your rules:

```go
// 1. Add context, keep the chain.
return fmt.Errorf("open %q: %w", path, err)

// 2. Sentinel errors for callers that must branch (package errs below).

// 3. A typed error when the caller needs fields.
type HTTPError struct {
    Status int
    URL    string
    Body   string // truncated to 4 KiB
}
func (e *HTTPError) Error() string { ... }
```

The sentinels live in one package, so every adapter returns the same values:

```go
package errs

import "errors"

var (
    ErrNotFound    = errors.New("not found")
    ErrUnsupported = errors.New("unsupported format")
)
```

Then classify once, at the edge:

```go
switch {
case errors.Is(err, ErrNotFound):      // show "not found"
case errors.As(err, &httpErr) && httpErr.Status == 429: // back off
default:                                // show generic message + log detail
}
```

The user sees a sentence. The log sees the chain. Never show a raw Go error in a dialog unless it is the only text you have.

**Exercise 1.2** — Create `internal/errs` with `ErrNotFound`, `ErrUnsupported`, `ErrUnauthorised`, `HTTPError` and a `Classify(err) Kind` function. Table-test it with wrapped errors (`fmt.Errorf("x: %w", ...)`) so you prove `errors.Is`/`As` still work.

## 4. `context`: cancellation is a feature

The original uses `context.Background()` in both source clients, so a search keeps running after the user starts another one. Nothing can be cancelled, and the 30-second timeout is the only limit.

Every long operation in your app takes a `context.Context` as its first argument:

**Signature:** `func (s *MangaDex) Search(ctx context.Context, q string) ([]Series, error)` — a single line, so it is shown inline rather than as a code block that looks copyable.

The UI owns the cancel:

```go
type controller struct {
    mu     sync.Mutex
    cancel context.CancelFunc
}

func (c *controller) newSearch() context.Context {
    c.mu.Lock(); defer c.mu.Unlock()
    if c.cancel != nil { c.cancel() }
    ctx, cancel := context.WithCancel(context.Background())
    c.cancel = cancel
    return ctx
}
```

Rules: never store a `Context` in a struct; pass it down; check `ctx.Err()` in loops between pages; use `context.WithTimeout` for each HTTP request; call `cancel` in `defer` even when you also store it.

**Exercise 1.3** — Add `ctx` to every method of your `PageSource` and to the two HTTP methods. Prove cancellation with a test that cancels after 1 ms and expects `context.Canceled`.

## 5. Concurrency: ownership, not goroutines

`library.LoadMangas` starts one goroutine per folder and never bounds them. That is the classic mistake: goroutines are cheap, but the disk is not.

Three patterns you need:

**Bounded workers.**

```go
func scanAll(ctx context.Context, dirs []string, workers int, fn func(string) error) error {
    if workers <= 0 {
        workers = min(runtime.NumCPU(), 8)
    }
    jobs := make(chan string)
    var (
        wg      sync.WaitGroup
        mu      sync.Mutex
        errList []error
    )
    for i := 0; i < workers; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            for d := range jobs {
                if err := fn(d); err != nil { // fn wraps the directory into its error
                    mu.Lock()
                    errList = append(errList, err)
                    mu.Unlock()
                }
            }
        }()
    }
    go func() {
        defer close(jobs)
        for _, d := range dirs {
            select {
            case jobs <- d:
            case <-ctx.Done():
                return
            }
        }
    }()
    wg.Wait()
    return errors.Join(errList...) // Go 1.20+
}
```

**One owner per mutable value.** The original's `Library` is guarded by a mutex, but `Save` reads without it, and the UI reads `lib.Mangas` directly to build the grid. Two owners, no invariant. In your rebuild, the store is the only code that touches its slice. Callers get a copy.

**`sync.Once` for expensive setup, not for global singletons.** `ui.NewUI` uses `sync.Once` to create a package-level UI that nothing calls. Delete that pattern from your vocabulary.

Also: `sync.Mutex` is not re-entrant. `AddOnlineManga` avoids calling `Save` because `Save` would... actually not deadlock, since `Save` takes no lock — it *races*. The comment in the source says "to avoid deadlocks"; the real problem is the missing lock. When a comment explains why you cannot call a method, the locking design is wrong.

**Exercise 1.4** — Write `scanAll` above, with tests for: zero workers (default to `runtime.NumCPU()` capped at 8), a cancelled context, and one failing job among ten good ones. Run with `-race`.

## 6. Slices, maps and deterministic output

`Manager.List()` in the original ranges a map, so the source order changes on each launch. That is a small bug with a big lesson: **maps are unordered, so never let a map reach the UI.** Write one generic helper for every map of named things:

```go
func Sorted[T interface{ Name() string }](m map[string]T) []T {
    out := make([]T, 0, len(m))
    for _, v := range m { out = append(out, v) }
    slices.SortFunc(out, func(a, b T) int { return strings.Compare(a.Name(), b.Name()) })
    return out
}
```

Also: return copies, not the internal slice. `append(l.Mangas[:i], l.Mangas[i+1:]...)` inside `RemoveOnlineManga` mutates the caller's view and can leak the removed element. Prefer `slices.Delete`, and copy on the way out.

**Exercise 1.5** — Write `func (s *Store) Series() []Series` that returns a sorted copy under `RLock`. Benchmark it with 1,000 series.

## 7. JSON done properly

The original marshals the whole `Library` struct, including a `sync.RWMutex` field tagged `json:"-"`, and writes it straight to the live file. Three lessons:

1. **Never marshal your runtime struct.** Define a separate on-disk schema. Fields you rename in code then do not silently break saved files.

```go
type fileV1 struct {
    Schema  int        `json:"schema"`
    SavedAt string     `json:"savedAt"`
    Series  []seriesV1 `json:"series"`
}

type seriesV1 struct {
    ID    string `json:"id"`
    Title string `json:"title"`
}
```

2. **Tag every exported field.** `Manga` has no tags, so the JSON keys are `"Name"`, `"Path"`, `"CoverImage"` — Go-style keys in a user-visible file. Use `snake_case` or `camelCase` consistently.
3. **Use `json.Decoder` with `DisallowUnknownFields`** for config, so a typo in a hand-edited file is an error instead of silently ignored.

For errors: `encoding/json` gives you `*json.SyntaxError` (with byte offset) and `*json.UnmarshalTypeError` (with field and line-ish offset). Report both.

**Exercise 1.6** — Write `internal/store` with `Load(path) (*Store, error)` and `Save() error`, using a separate on-disk schema with `schema: 1`. Write tests for: empty file, `{}`, wrong schema, unknown field, and valid v1. For now, the save can just be `json.MarshalIndent` + `os.WriteFile`; module 05 makes it atomic.

## 8. Files, paths, and `defer`

- `os.UserConfigDir()` gives `%AppData%` on Windows, `~/Library/Application Support` on macOS, `~/.config` on Linux. Do not build paths with `+`; use `filepath.Join`.
- `filepath.Ext` returns the extension **with case preserved**. `".PDF" != ".pdf"`. Lowercase before you compare (F-21), or sniff content.
- `os.MkdirTemp` gives you a directory the OS will not clean for you. Every temp dir needs an owner and a `defer Close()`.
- `defer` runs in LIFO order and does not run on `os.Exit`. The original's `main` defers the log `Sync`, then calls `os.Exit(1)` on error — the defer never runs. Structure `main` as `func main() { os.Exit(run()) }` and keep all defers inside `run`.

Write your paths in one place:

```go
package paths

import (
    "os"
    "path/filepath"
)

type Paths struct{ ConfigDir, DataDir, CacheDir string }

func Default() (Paths, error) {
    cfg, err := os.UserConfigDir()
    if err != nil { return Paths{}, err }
    cache, err := os.UserCacheDir()
    if err != nil { return Paths{}, err }
    return Paths{
        ConfigDir: filepath.Join(cfg, "yomu"),
        DataDir:   filepath.Join(cfg, "yomu"),
        CacheDir:  filepath.Join(cache, "yomu"),
    }, nil
}

func (p Paths) LibraryFile() string { return filepath.Join(p.DataDir, "library.json") }
func (p Paths) ThumbDir() string    { return filepath.Join(p.CacheDir, "thumbs") }
func (p Paths) LogFile() string     { return filepath.Join(p.CacheDir, "logs", "yomu.log") }
```

and allow overrides for tests: `YOMU_CONFIG_DIR`, `YOMU_DATA_DIR`.

**Exercise 1.7** — Implement `paths` with tests using `t.Setenv`. Assert no path contains `..` and all directories are created with `0o755`.

## 9. Time, sorting and natural order

Three separate traps in this repo:

- `Chapter.Chapter` is a `float64` parsed with `fmt.Sscanf`. Fine for "12.5", but `"12.5.1"` becomes 12.5. Keep the original string alongside the number.
- Page sorting: `pkg/image` sorts by `filepath.Base`, `pkg/archive` sorts by full path, and neither sorts numerically. `page10.png` sorts before `page2.png`. That is wrong in both places.
- `time.Time` zero values marshal as `"0001-01-01T00:00:00Z"`. That is what `Comick` does for a missing date.

Write a natural sort once:

The implementation lives in one place, the [cookbook](../../reference/fyne-cookbook.md#natural-sort). Split into digit and non-digit runs, compare numbers as numbers. Table-test with real filenames from a few sources.

**Exercise 1.8** — Implement `natural.Less` and use it in all three page providers. Test: `1, 2, 10`, `001, 01, 1`, `ch1, ch2, ch10`, `cover.jpg` first if you want covers first (decide and document).

## 10. Testing that pays for itself

The one test in the repo asserts extraction order on fake JPEGs. It would pass with any bytes. On top of that, it writes into `ioutil.TempDir("")` — the OS temp root — not `t.TempDir()`.

Your standard:

```go
func TestNaturalLess(t *testing.T) {
    tests := []struct{ a, b string; want bool }{
        {"1.png", "2.png", true},
        {"2.png", "10.png", true},
        {"ch9", "ch10", true},
    }
    for _, tt := range tests {
        t.Run(tt.a+"_"+tt.b, func(t *testing.T) {
            if got := natural.Less(tt.a, tt.b); got != tt.want {
                t.Fatalf("Less(%q,%q)=%v, want %v", tt.a, tt.b, got, tt.want)
            }
        })
    }
}
```

Rules: `t.TempDir()` for files, `t.Setenv` for env, table tests for logic, `httptest.NewServer` for HTTP, fakes for interfaces, `-race` always in CI. Test behaviour, not structure: if you rename a field and a test breaks, the test was testing the wrong thing.

**Exercise 1.9** — Table-test `errs.Classify`, `natural.Less`, and `Store.Load`. Aim for the edges, not the happy path.

## 11. Generics: use them twice, not everywhere

You need two generic helpers, no more:

```go
func Map[T, U any](in []T, f func(T) U) []U {
    out := make([]U, len(in))
    for i, v := range in {
        out[i] = f(v)
    }
    return out
}

func Filter[T any](in []T, keep func(T) bool) []T {
    out := make([]T, 0, len(in))
    for _, v := range in {
        if keep(v) {
            out = append(out, v)
        }
    }
    return out
}
```

Chapters, series, search results and sources all need the same loops. `slices` and `maps` in the standard library cover sorting, searching and cloning — use those before writing your own.

Do not build a generic repository abstraction, an event bus, or an `Option[T]` type. The app does not need them, and every one of them is a wall between you and the next reader of your code.

## 12. Functional options, for the two things that need them

You will construct an HTTP client and a store. Both have optional settings. Functional options keep call sites readable:

```go
type Option func(*client)

func WithTimeout(d time.Duration) Option  { ... }
func WithLimiter(l Limiter) Option        { ... }
func WithUserAgent(s string) Option       { ... }

func NewClient(baseURL string, opts ...Option) *Client
```

Use options when there are more than three optional values and you expect more. Otherwise, use a config struct. Do not mix both.

---

## Checkpoint

- [ ] `internal/paths` exists, with tests and env overrides.
- [ ] `internal/errs` has four sentinels, `HTTPError`, and `Classify` with table tests.
- [ ] `internal/natural` sorts page names correctly, with table tests.
- [ ] `scanAll` is bounded, cancellable, and tested with `-race`.
- [ ] `Store` loads a versioned on-disk schema and returns a sorted copy of the series slice.
- [ ] `go vet ./...` and `go test -race ./...` pass.
- [ ] You can explain why `fmt.Errorf(errMsg)` is a bug and why `%w` matters.

## Pitfalls

- **Starting with an abstraction layer.** You do not need a repository, a service, or a DI container. You need three packages and a constructor.
- **Using `interface{}`/`any` for domain values.** The original's `AddOnlineManga` logs `%T` for a reason: something upstream was not typed. Keep types.
- **Goroutines with no owner.** If you cannot say who cancels it and who waits for it, do not start it.
- **Ignoring errors to keep the compiler quiet.** `_ = c.Save()` is a decision to lose data silently. Return it or log it with context.

## Resources

- *Effective Go* — interfaces, embedding, errors. Short and still correct.
- Go blog: "Errors are values", "Working with Errors in Go 1.13", "Context".
- `go doc slices`, `go doc maps`, `go doc errors.Join`.
- `testing` package docs, section on `t.Run`, `t.TempDir`, `t.Setenv`.
