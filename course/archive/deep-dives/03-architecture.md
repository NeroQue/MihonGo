> **Archived deep dive.** This page is older background material, not part of the 80-lesson course. It assumes you already finished the course. Read it only after Lesson 80. Start at [START-HERE](../../START-HERE.md). The path is [the course map](../../CURRICULUM.md). The working reference app is [course/app](../../app/).

# Module 03 — Architecture under control

**Goal:** set the dependency direction so that everything later — storage, sources, reader, tests — is easy. Replace the original's globals and `init()` magic with explicit wiring.

**Time:** 5–7 hours.

**Builds:** `internal/domain` (types only), `internal/library` (service), `internal/sources` (interface + manager), `internal/ui` (thin screens), `cmd/yomu` (composition root). One headless test proves the design.

---

## Repo reading

| File | Read for |
|---|---|
| `internal/app/app.go` | the composition root, and everything it does that it should not. |
| `internal/sources/manager.go` | a map, a mutex, and `registerDefaultSources`. |
| `internal/sources/*/init.go` | `init()` registration through blank imports. |
| `internal/ui/library_view.go` | UI code that saves the library. |
| `internal/config/config.go` | a config type with a UI callback on it. |

---

## 1. What is wrong with the wiring

Four problems, all structural.

**a) `init()` registration + blank imports.** A source registers itself when its package is imported. The only reason it is imported is the blank import in `app.go`. So the dependency graph is invisible: delete that line and the source disappears with no compile error. You cannot register a fake source in a test without importing every real one. And `RegisterSource` writes to a package-level map without a lock (safe only because it runs before `main`).

**b) The UI is the application.** `LibraryView.showAddMangaForm` appends to `lib.Mangas` and never saves. `SearchView.onAddManga` calls `library.AddOnlineManga` and then saves from a goroutine. `AddMangaForm.handleSubmit` writes domain state directly. Business rules live in callbacks.

**c) The config knows the UI.** `ThemeApplyCallback` is a `func(string)` on the config struct. That makes `config` depend on Fyne at runtime, prevents headless use, and creates a callback cycle: config → UI → config.

**d) Two truths.** `Library.Mangas` is read directly by the UI while the library also guards it with a mutex. `Library.OnlineMangas` has a separate add path with a comment about deadlocks. There is no single place where "the library" is defined.

## 2. The target shape

```
cmd/yomu            composition root: build everything, start the UI
  │
  ├── internal/ui            Fyne. Screens, theme, dialogs. No file or network I/O.
  │        │ uses interfaces declared here
  ├── internal/app           use cases: AddSeries, RemoveSeries, Search, Download,
  │        │                 SetProgress. Owns orchestration and cancellation.
  ├── internal/domain        Series, Chapter, Page, Progress. No imports outside stdlib.
  ├── internal/library       store: load/save/query. Implements app.Repository.
  ├── internal/sources       Source interface + registry. Implements app.Searcher.
  └── internal/paths         OS directories. No logic.
```

The arrow means "imports". Nothing points back up. `ui` imports `app` and `domain`. `app` imports `domain` and declares the interfaces it needs (`Repository`, `Searcher`, `Downloader`, `Clock`). `library` and `sources` implement those interfaces without knowing about `app`.

This is ports and adapters: `app` defines ports, adapters fill them. It is also just "interfaces at the consumer", which you already met in module 01.

**Do not** create a `services` package that imports `ui`, or a `models` package that everything imports for convenience. `domain` is the only shared package, and it is tiny.

## 3. Domain types

Write these first. No methods that touch files, network or Fyne.

```go
package domain

type SeriesID string

type Origin int

const (
    OriginLocal Origin = iota
    OriginRemote
)

type Status string

const (
    StatusOngoing   Status = "ongoing"
    StatusCompleted Status = "completed"
    StatusHiatus    Status = "hiatus"
    StatusCancelled Status = "cancelled"
)

// CoverRef is a cache key, not image bytes: a local path or a remote URL.
type CoverRef struct {
    Path string
    URL  string
}

type Series struct {
    ID       SeriesID
    Title    string
    AltTitle string
    Author   []string
    Artist   []string
    Genres   []string
    Status   Status
    Summary  string
    Cover    CoverRef      // local path or remote URL, plus a cached thumb key
    SourceID string        // "" for local
    Origin   Origin        // local or remote
    AddedAt  time.Time
    UpdatedAt time.Time
}

type ChapterID string

type Chapter struct {
    ID          ChapterID
    SeriesID    SeriesID
    Number      string    // keep the source string: "12.5.1" is real
    SortKey     float64   // parsed, for ordering; -1 if unparsable
    Title       string
    Volume      string
    Language    string
    Scanlator   string
    PublishedAt time.Time
    PageCount   int
    SourceID    string
    LocalPath   string    // "" for online
}

type Progress struct {
    SeriesID  SeriesID
    ChapterID ChapterID
    Page      int
    Total     int
    Finished  bool
    UpdatedAt time.Time
}

type Event struct {
    Kind     string
    SeriesID SeriesID
}
```

Why `Number string` plus `SortKey float64`? Because real manga has "10.5", "Extra", "12.5.1", and "Chapter 0". Sorting by float is what the original does (`parseChapterNumber` silently returns 0 for unparsable) and it loses information. Store what the source said; keep a sort key for ordering. Show the string.

`Progress` is not in the original at all. It is the feature that makes a reader feel finished (milestone M5). Design the type now so storage and UI do not need a schema change later.

## 4. Ports

Declare only what `app` uses. Book 3, Lesson 26 owns the two shared types. Do not define them twice. Their fields are:

| Type | Fields |
|---|---|
| `Page[T]` | `Items []T`, `Total int`, `HasNext bool` |
| `SourceInfo` | `ID`, `Name`, `Language`, `Nsfw` |

The rest of this deep dive uses `domain.Page` and `domain.SourceInfo` as if they were defined here. The current course adds `LibraryQuery` in Book 3, Lesson 27 for whole-library reads. `Repository` stays this small.

Back in `app`, the ports:

```go
// package app

type Repository interface {
    Series() []domain.Series                       // sorted copy
    Get(id domain.SeriesID) (domain.Series, error)
    Chapters(id domain.SeriesID) ([]domain.Chapter, error)
    PutSeries(s domain.Series) error
    PutChapter(ch domain.Chapter) error
    Delete(id domain.SeriesID) error
    Progress(id domain.SeriesID) (domain.Progress, error)
    PutProgress(p domain.Progress) error
}

type Searcher interface {
    Sources() []domain.SourceInfo
    Search(ctx context.Context, sourceID, query string, page int) (domain.Page[domain.Series], error)
    Chapters(ctx context.Context, sourceID string, id domain.SeriesID) (domain.Page[domain.Chapter], error)
    Pages(ctx context.Context, sourceID string, ch domain.Chapter) ([]domain.PageRef, error)
}

```

`Opener` is the factory port: `Open(ctx context.Context, path string) (PageSource, error)`. `PageSource` is defined in module 01 (`Count`, `Page`, `Close`); the library never needs its methods, only the factory. Keep it an interface so folder, CBZ and PDF stay swappable.

`SourceInfo` is `{ID, Name, Language, Nsfw}` — plain data, no client inside. The UI shows names from it. This replaces `Manager.List()` returning live source objects, which is how the map-order bug became visible in the first place.

Notice what is **not** here: no `Save()`. Saving is the repository's job, not a use case's. That one change deletes findings F-02 and F-08.

## 5. Use cases

One method per user intention, each small, each testable without a window.

```go
type Scanner interface { // module 04's ScanSeries, injected
    ScanSeries(root string) (domain.Series, []domain.Chapter, error)
}

type Library struct {
    repo   Repository
    scan   Scanner
    events *Events
}

func (l *Library) AddLocal(ctx context.Context, path string) (domain.Series, error) {
    s, chapters, err := l.scan.ScanSeries(path)
    if err != nil { return domain.Series{}, fmt.Errorf("scan %q: %w", path, err) }
    if existing, err := l.repo.Get(s.ID); err == nil {
        return existing, nil // already imported: adding is idempotent
    }
    if err := l.repo.PutSeries(s); err != nil { return domain.Series{}, err }
    for _, ch := range chapters {
        if err := l.repo.PutChapter(ch); err != nil { return domain.Series{}, err }
    }
    l.events.Emit(domain.Event{Kind: "series-added", SeriesID: s.ID})
    return s, nil
}
```

`Scanner` is an interface; module 04's `ScanSeries` is the adapter that satisfies it. The use case orchestrates: scan, check, store, save the chapters, notify. The `ctx` is there because a scan of a network mount can block.

Rules:
- Use cases return domain errors, not Fyne dialogs. The UI decides how to show them.
- Use cases accept `context.Context` if they may block.
- Use cases never touch widgets and never import Fyne.
- A use case that needs progress takes a callback: `func(done, total int)`.

## 6. Explicit wiring in `main`

`main` reads top to bottom:

1. `paths.Default()` then `Ensure()`.
2. Open the log file and build the `slog` logger.
3. `config.Load(p.ConfigFile())` with defaults applied first.
4. `library.NewStore(p.LibraryFile(), log)`, then `Load()`; a corrupt file logs a warning and falls back.
5. Build the registry: `sources.NewRegistry()`, add MangaDex and Comick with `httpclient.Default()`.
6. `app.NewLibrary(store, log)` and `app.NewSearch(reg, store, log)`.
7. `ui.New(ui.Deps{Config, Library, Search, Store, Log})`, then `ui.Run()`.

Every dependency is visible. There is no global, no `init()`, no blank import. To test the headless half, construct `library.NewStore` + `app.NewLibrary` with a temp path, no Fyne.

**Rule:** `main` is the only place that knows every concrete type. If another package needs to know two concrete adapters, something is in the wrong layer.

## 7. Navigation without a framework

The original swaps `content.Objects = []fyne.CanvasObject{...}` from a sidebar with a `string` for the selected view. It works, barely, and it throws away the previous screen every time (scroll position, search results).

Use a small router:

```go
type Screen interface {
    CanvasObject() fyne.CanvasObject
    OnShow()          // start or refresh
    OnHide()          // cancel work
}

type Router struct {
    host    *fyne.Container
    screens map[Route]Screen
    stack   []Route
    current Route
}

func (r *Router) Go(route Route)
func (r *Router) Back()
```

Keep up to N screens alive in a map; call `OnShow`/`OnHide`. This gives you back navigation for free, keeps search results when you return to the tab, and makes "open series from search, then back to results" work. The original's details view has a Back button with a `// TODO: Navigate back`. That TODO is the missing router.

A `Route` can be a struct: `{Kind: RouteSeries, ID: "mangadex:abc"}`.

## 8. Events: keep them boring

You need three notifications: series added/removed, progress changed, download finished. Do not build an event bus with subscriptions by string. Use a typed callback list on the app service, called synchronously, documented as "must return fast":

```go
type Events struct {
    mu    sync.RWMutex
    next  int
    funcs map[int]func(domain.Event)
}

func (e *Events) Subscribe(fn func(domain.Event)) (cancel func()) {
    e.mu.Lock()
    if e.funcs == nil { e.funcs = make(map[int]func(domain.Event)) }
    e.next++
    id := e.next
    e.funcs[id] = fn
    e.mu.Unlock()
    return func() {
        e.mu.Lock()
        delete(e.funcs, id)
        e.mu.Unlock()
    }
}

func (e *Events) Emit(ev domain.Event) {
    e.mu.RLock()
    fns := make([]func(domain.Event), 0, len(e.funcs))
    for _, fn := range e.funcs { fns = append(fns, fn) }
    e.mu.RUnlock()
    for _, fn := range fns { fn(ev) }
}
```

A map, not a slice, so `cancel` can remove exactly one subscriber.

The UI subscribes once and dispatches to the current screen, wrapped in `fyne.Do` if the emit came from a goroutine. Easier: emit only on the Fyne goroutine. If you cannot guarantee that, wrap at the subscription point.

## 9. Error policy per layer

| Layer | Responsibility |
|---|---|
| Adapter (http, files, pdf) | return wrapped errors with context: `fmt.Errorf("GET %s: %w", url, err)` |
| Use case | classify, attach a domain meaning, do not format for humans |
| UI | choose the presentation: inline message, toast, dialog, retry button |
| `main` | log the full chain once, exit non-zero if startup fails |

The original logs errors in three layers and shows raw `err.Error()` in dialogs. Pick one place to log (the UI boundary for user actions, `main` for startup) and one place to present.

## 10. Logging with `slog`

```go
log := slog.New(slog.NewTextHandler(w, &slog.HandlerOptions{Level: slog.LevelInfo}))
log.Info("scan finished", "series", n, "took", d)
```

- No `fmt.Printf` in library code, and no `runtime.SetFinalizer` to flush logs (F-12): `defer logFile.Sync()` in `main`.
- No environment dump (F-11).
- Include a request ID for network calls and a series ID for scans.
- Debug level for per-page events; info for user actions; warn for recoverable; error for failed operations.
- Redact: tokens, full URLs with query strings, file paths under the user's home (shorten to `~/…`).

`log/slog` is in the standard library since Go 1.21. No dependency needed.

---

## Exercise: prove the architecture

Write this test before you write a single widget: build a `Library` with a fake `Repository` and a fake `Scanner` that returns one series with one chapter; call `AddLocal`; assert `repo.Series()` has 1 series and `repo.Chapters(id)` has 1 chapter; then call `AddLocal` again and assert it is idempotent (still 1 series). Module 12's `fakeRepo` is the reusable version. Do not wait for the UI to prove the design.

No window. No Fyne import. Runs in milliseconds. When this passes, the UI is just a viewer.

## Checkpoint

- [ ] `internal/domain` has `Series`, `Chapter`, `Progress`, and imports only stdlib.
- [ ] `app` declares `Repository`, `Searcher`, and the `Opener` signature in prose (`PageSource` itself is in module 01), plus one use-case type per area.
- [ ] `library` implements `Repository` without importing `app` (verify with `go list -deps`).
- [ ] Sources are registered explicitly in `main`; no `init()` registration remains.
- [ ] `ui` imports `fyne`, `app`, `domain` — and **no** `os` file writing.
- [ ] The headless test above passes with `-race`.
- [ ] `docs/adr/0002-layering.md` and `0003-explicit-wiring.md` are written.
- [ ] `go list -deps ./internal/domain` shows zero project imports.

## Pitfalls

- **Abstraction tourism.** You do not need a `UnitOfWork`, an event bus, or a plugin loader. Three ports and a router are enough.
- **Putting methods on domain types that do I/O.** `Series.Save()` is how the original ended up mixing layers. Domain types are data with maybe a validation method.
- **Letting the UI call the store directly.** Once one screen does, the pattern spreads. Screens call use cases.
- **Making the manager return live sources to the UI.** Return `SourceInfo` data. The UI cannot accidentally call `Search` with the wrong context.
- **Building the router before you have two screens.** Start with three: Library, Search, Settings.

## Resources

- Alistair Cockburn, "Hexagonal Architecture" — the original ports-and-adapters write-up.
- Ben Johnson, "Standard Package Layout" — `cmd/`, `internal/`, and domain-first thinking.
- Dave Cheney, "Practical Go" — package design and error handling.
- `go doc log/slog`.
