> **Archived deep dive.** This page is older background material, not part of the 80-lesson course. It assumes you already finished the course. Read it only after Lesson 80. Start at [START-HERE](../../START-HERE.md). The path is [the course map](../../CURRICULUM.md). The working reference app is [course/app](../../app/).

# Module 02 — Fyne from zero

**Goal:** build M0, a themed window with a working sidebar, a cover grid and correct background work. Learn the toolkit properly, especially the parts the original gets wrong.

**Time:** 8–10 hours.

**Builds:** `cmd/yomu/main.go`, `internal/ui/app.go`, `internal/ui/theme.go`, `internal/ui/nav.go`, `internal/ui/covers.go`.

---

## Repo reading

| File | Read for |
|---|---|
| `internal/app/app.go` | how a window is created, sized, and given content. |
| `internal/ui/sidebar.go` | a `Border` layout, buttons, a custom split layout, and manual resizing. |
| `internal/ui/theme.go` | a partial theme; note which colours are missing. |
| `internal/ui/library_view.go` | `AdaptiveGrid`, a custom widget with a renderer, and a cache inside a renderer. |
| the original reader view | keyboard handling, drag, scroll, and package-level state. |

---

## 1. The mental model

Fyne has five ideas. Learn these and the rest is API names.

1. **`App`** is the process-level object: driver, preferences, lifecycle. One per process, made by `app.New()` or `app.NewWithID(id)`. The ID matters: it names the preferences file.
2. **`Window`** is a top-level OS window. It holds a **`Canvas`**, which holds a tree of **`CanvasObject`**.
3. **`CanvasObject`** is anything drawable with a size and position: `canvas.Rectangle`, `canvas.Text`, `canvas.Image`, and every widget. Containers are canvas objects too, so the tree nests.
4. **`Widget`** is a `CanvasObject` with behaviour and **its own renderer**. A renderer builds and owns the child objects and implements `Layout(size)`, `MinSize()`, `Refresh()`, `Destroy()`.
5. **`Layout`** is a function of container children and available space. A container = objects + layout.

Everything visible is a tree of these. Everything else — data, network, files — should live outside the tree.

```go
a := app.NewWithID("com.you.yomu")
w := a.NewWindow("Yomu")
w.SetContent(container.NewBorder(header, status, sidebar, nil, body))
w.Resize(fyne.NewSize(1200, 800))
w.ShowAndRun()
```

`ShowAndRun` blocks until the last window closes. Do all setup **before** it. If you need a first-run wizard, show it as a normal window from inside the running app (a goroutine plus `fyne.Do`), not before `Run` — that is what `app.New` does in the original and why its folder dialog can appear behind the main window (F-37).

**Do now:** create `cmd/yomu/main.go` that opens a window titled "Yomu", 1200×800, with a `container.NewCenter(widget.NewLabel("M0"))`. Build it. On Linux you should see a window; on Windows the console version keeps logs visible.

## 2. The threading rule (read twice)

Since **Fyne 2.6**, all events and all drawing happen on one goroutine. Your callbacks from Fyne already run there. Any goroutine **you** start must not touch Fyne APIs directly. Use `fyne.Do` (fire and forget) or `fyne.DoAndWait` (wait for completion).

```go
go func() {
    covers, err := loadCovers()          // no Fyne here
    if err != nil { /* log */ return }
    fyne.Do(func() {                     // now it is safe
        grid.Refresh()
    })
}()
```

What counts as a Fyne API: setting widget fields, calling `Refresh`, `SetText`, `Show`, `Hide`, building dialogs, resizing images. What does not: creating objects that are not yet in a window, and data binding. When in doubt, wrap it.

The original breaks this in `manga_browser.performSearch` (F-25) and calls `fyne.Do` in other places, so it is inconsistent rather than unaware. In Fyne 2.8, the toolkit logs a warning at startup if your app has not migrated. Treat any such log line as a failing test.

**Rule for your codebase:** Fyne types never cross out of `internal/ui`. No other package imports `fyne.io/fyne/v2` except for the theme, image caches, and tests. When you need an image in the UI, pass an `image.Image`, not a `canvas.Image`.

## 3. Layouts and containers

You will use eight containers. Learn what each does to the children's sizes.

| Container | Behaviour | Use for |
|---|---|---|
| `container.NewBorder(top, bottom, left, right, center)` | edges get min size, centre fills the rest | app shell, reader chrome, dialogs |
| `container.NewVBox(...)` | stacked, each at min height, full width | forms, settings |
| `container.NewHBox(...)` | side by side at min width, full height | toolbars |
| `container.NewStack(...)` | all children fill the same space, last on top | background rectangle + content, overlays |
| `container.NewGridWithColumns(n)` | equal columns, rows as needed | card grids, label/value pairs |
| `container.NewGridWithRows(n)` | equal rows | the same, transposed |
| `container.NewAdaptiveGrid(n)` | like grid, fewer columns when narrow | responsive card grids |
| `container.NewGridWrap(size, ...)` | fixed cell size, wraps | cover thumbnails of equal size |
| `container.NewPadded(obj)` | adds theme padding | spacing without magic numbers |
| `container.NewVScroll(obj)` | scrolls vertically; child keeps its min height | long lists, reader page |
| `container.NewAppTabs(...)` | tab bar + pages | settings sections |
| `container.NewHSplit(left, right)` / `NewVSplit` | user-draggable divider | sidebar, if you want resizing |

Sizing is the part that surprises people. Every object has `MinSize()`, `Size()` and `Position()`. A layout sets `Resize` and `Move` on children; you rarely call them yourself. If a widget collapses, its `MinSize` is zero — usually because a custom widget has no content or a renderer returns `0,0`.

**Custom layouts.** The original writes `FixedSplitLayout` to give the sidebar a fixed 240 px. You get the same result with `container.NewBorder(nil,nil,sidebar,nil,content)` and a sidebar whose `MinSize().Width` is 240 — no custom layout, no type assertion into `window.Content()` (F-35). Write a custom `fyne.Layout` only when none of the built-ins fits, for example a paged reader that shows two pages side by side with a gutter.

**Exercise 2.1** — Build the shell with `NewBorder`. Left: a 240 px sidebar (`canvas.Rectangle` with a `MinSize` wrapper or a padded `VBox`). Top: title bar. Centre: a `Stack` of background colour plus content. Resize the window and check nothing overlaps.

## 4. Widgets you will actually use

| Widget | Notes |
|---|---|
| `widget.Label` | `Wrapping = fyne.TextWrapWord`, `Truncation`, `TextStyle{Bold:true}` |
| `widget.Button` | `Importance` (Low/Medium/High/Danger), `Icon`, `OnTapped`; `widget.NewButtonWithIcon` |
| `widget.Entry` | `OnSubmitted`, `OnChanged`, `SetPlaceHolder`, `Validator`, `Password` |
| `widget.Select` | `OnChanged`, `SetSelected`, `PlaceHolder` |
| `widget.Check` | `SetChecked`, three states since 2.6 (`Partial`) |
| `widget.List` | virtualised: `Length`, `CreateItem`, `UpdateItem`; rows are reused |
| `widget.Table` | 2D virtualised; use for chapter × page matrices, rarely |
| `widget.Card` | title/subtitle/content; not clickable |
| `widget.Icon` | themed icon resource |
| `widget.Separator` | a line |
| `widget.ProgressBar` / `Infinite` | determinate vs busy |
| `widget.Hyperlink` | opens the browser |
| `widget.Form` | label + control rows, `OnSubmit`; good for settings |
| `container.AppTabs` | tabs; `OnSelected`, `SetTabLocation` |

`widget.List` is the single most important widget for this app. It creates a handful of row objects and reuses them as you scroll, so 10,000 chapters cost the same as 10. The catch: `UpdateItem` must fully set the row state, because the row you get may have shown a different item a moment ago. The original's `search_view` does that with positional type assertions (F-28). You will use a typed row.

```go
type chapterRow struct {
    widget.BaseWidget
    title *widget.Label
    date  *widget.Label
    btn   *widget.Button
}

func (r *chapterRow) Update(c Chapter) { r.title.SetText(c.Title); ... }
```

**Exercise 2.2** — Build a `widget.List` of 5,000 fake chapters. Scroll fast. If it stutters, you are doing work in `UpdateItem` that belongs in the model.

## 5. Custom widgets and renderers

The original's `mangaItem` is a custom widget. It is a good idea with three mistakes: it holds a mutex while reading from disk in `CreateRenderer`, it overrides `MinSize` on the widget instead of the renderer, and it never handles theme changes explicitly.

Correct shape:

```go
type coverTile struct {
    widget.BaseWidget
    series  Series
    onTap   func(Series)
    thumb   *canvas.Image
    title   *widget.Label
}

func newCoverTile(s Series, onTap func(Series)) *coverTile {
    t := &coverTile{series: s, onTap: onTap}
    t.ExtendBaseWidget(t)       // REQUIRED: connects the widget to its renderer
    return t
}

func (t *coverTile) CreateRenderer() fyne.WidgetRenderer {
    t.thumb = canvas.NewImageFromResource(theme.FileImageIcon())
    t.thumb.FillMode = canvas.ImageFillContain
    t.thumb.SetMinSize(fyne.NewSize(140, 200))
    t.title = widget.NewLabel(t.series.Title)
    t.title.Wrapping = fyne.TextWrapWord
    t.title.Alignment = fyne.TextAlignCenter
    c := container.NewVBox(t.thumb, t.title)
    return widget.NewSimpleRenderer(c)   // for simple composites
}

func (t *coverTile) Tapped(_ *fyne.PointEvent) { t.onTap(t.series) }
```

`widget.NewSimpleRenderer(content)` is enough when the widget is a composite. Write a full renderer only for custom drawing with `canvas.Rectangle`, `canvas.Text` and so on, or when you need `Refresh` to update colours on theme change.

Rules:
- Call `ExtendBaseWidget` exactly once, in the constructor.
- Never block in `CreateRenderer` or `Layout`. Load data before, or start a goroutine and update later.
- `Refresh()` must not call `Refresh()` on its parent; that loops.
- Theme colours are read at draw time via `theme.Color(...)`. A custom renderer should re-read them in `Refresh`, and Fyne refreshes on theme change.

**Exercise 2.3** — Build `coverTile` with a placeholder, then a real thumbnail resource loaded off-thread. Tap it and log the series title.

## 6. Images and resources

- `canvas.Image` draws a `fyne.Resource`. `FillMode` is `Contain` (letterbox), `Cover` (crop), `Original`, `ScaleDown`.
- Build resources from bytes you already have: `fyne.NewStaticResource("cover", pngBytes)`. From a file: `fyne.LoadResourceFromPath(path)` — **blocking disk I/O**.
- Remote images: download bytes, decode once, resize to the display size, store the thumbnail bytes. Do not keep full-resolution decodes in memory.
- `canvas.Image` in a scroll is cheap only if its resource is small. A 4000×6000 JPEG decoded at full size is ~96 MB in RGBA. Ten of them will kill the app.

The original caches `fyne.Resource` per path, unbounded, and never resizes (F-31). Your version: an LRU of decoded thumbnails keyed by `(path, width)`, filled by a worker pool, capped by bytes, not entries.

```go
type Thumbs struct {
    mu    sync.Mutex
    lru   *list.List
    cache map[string]*list.Element
    max   int64 // bytes
}

func (t *Thumbs) Get(key string) (fyne.Resource, bool)
func (t *Thumbs) Put(key string, r fyne.Resource)
```

Use `golang.org/x/image/draw` (`draw.CatmullRom`) to resize, or `image/draw` with `draw.Src` for speed. The project's `nfnt/resize` is unmaintained; `golang.org/x/image` is maintained and already in Fyne's tree.

**Exercise 2.4** — Load 50 covers from a folder, resize to 160×220, show them in a `GridWrap`. Measure startup and memory with `runtime.ReadMemStats` before and after.

## 7. Themes

`fyne.Theme` has four methods: `Color(name, variant)`, `Font(style)`, `Icon(name)`, `Size(name)`. Embed `theme.DefaultTheme()` and override only what you must.

The implementation for both variants, including `Size`, `Font` and `Icon`, lives in the [cookbook](../../reference/fyne-cookbook.md#theme-colours-that-always-look-right). One theme type, one place to change a colour. Do not reprint it in a second file.

Two mistakes to avoid:

1. **Forgetting the variant.** `Color` receives the current variant; return different colours for light and dark. The original wraps the theme in `MihonThemeWithVariant` to force one — which breaks the OS setting. Instead, implement both and let the user override in settings through `app.Settings().SetTheme` only when they chose "Dark"/"Light"; leave "System" alone.
2. **Theming only the background and foreground.** Then inputs, selections, disabled text and buttons fall back to default blue-grey and look wrong (F-34). Check at least: `Background`, `Foreground`, `Primary`, `InputBackground`, `InputBorder`, `Hover`, `Selection`, `Disabled`, `Shadow`, `ScrollBar`.

Contrast: run your preferred pair through a contrast checker. 4.5:1 for body text. Do not trust your eyes on a laptop in a bright room.

**Exercise 2.5** — Implement `Theme` with both variants and at least twelve colour names. Add a settings toggle later. Verify with `FYNE_THEME=dark go run ./cmd/yomu` and the light equivalent.

## 8. Dialogs, windows, and lifecycle

- Dialog vs window: a dialog blocks the flow on the current window; a window is a workspace. A reader is a window. An "add source" form is a dialog.
- Progress: `dialog.NewProgress` for busy, `dialog.ShowCustom` for content, `dialog.NewFileOpen`/`NewFolderOpen` for pickers. Always pass the parent window.
- Closing: `window.SetCloseIntercept(fn)`. Use it once, for a single shutdown path (F-36). Inside: cancel contexts, stop workers, flush, then `window.Close()`. Never call `os.Exit` from a UI callback.
- `window.SetOnClosed` runs after close; free resources there. `reader.Close()` is the original's use, and it is right — except it does not run on a crash. Your temp dirs get a startup sweep too (F-17).

**Exercise 2.6** — Add one close path: `app.RequestQuit()` cancels a context, waits up to 2 s for workers, flushes the store, closes windows.

## 9. Keyboard, mouse and focus

```go
w.Canvas().SetOnTypedKey(func(ev *fyne.KeyEvent) {
    switch ev.Name {
    case fyne.KeyRight, fyne.KeySpace: next()
    case fyne.KeyLeft:                 prev()
    }
})
w.Canvas().SetOnTypedRune(func(r rune) { /* 'f' fullscreen, 'd' dark */ })
```

For modifiers and mouse buttons, use the desktop interfaces: `desktop.Mouseable`, `desktop.Hoverable`, `desktop.Keyable`. `fyne.CurrentApp().Driver().(desktop.Driver).CurrentKeyModifiers()` gives Ctrl/Shift/Alt. The original checks Ctrl for zoom — the idea is right.

Focus matters for `Entry`: a canvas-level key handler also fires while typing. Check `w.Canvas().Focused()` before acting on single-letter shortcuts, or attach shortcuts with `desktop.CustomShortcut` and `Canvas().AddShortcut`.

**Exercise 2.7** — Reader key map: arrows, space, `+`/`-`, `0` to reset, `f` fullscreen, `Esc` close. Show a shortcut cheat-sheet overlay with `?`.

## 10. Preferences, settings and persistence

Fyne gives you `app.Preferences()` — a key/value store tied to the app ID. Tempting, and wrong for this app: settings must be inspectable, portable and testable.

Use your own JSON config (module 05). Use `Preferences()` only for window geometry or "last used source" — trivial, disposable state. Do not split settings across both.

## 11. Async patterns for the UI

Three patterns cover everything:

**Request/response with a cancel token** — search, chapter list, series details. Cancel the previous request; ignore stale results by comparing a generation number.

```go
type searchGen int

func (c *Controller) Search(q string) {
    c.mu.Lock(); c.gen++; gen := c.gen; ctx := c.newCtx(); c.mu.Unlock()
    go func() {
        res, err := c.src.Search(ctx, q)
        fyne.Do(func() {
            if gen != c.currentGen() { return } // stale
            c.show(res, err)
        })
    }()
}
```

**Background job with progress** — downloads, scanning. Use a worker with a job channel, report progress through a field plus `fyne.Do`, and support cancel.

**Debounce** — search-as-you-type. `time.AfterFunc(300*time.Millisecond, ...)`, reset on each keystroke. The original's browser has a `TODO: Add debounce` and searches on every character.

**Exercise 2.8** — Implement debounced search on your (future) source, with cancel and stale-result protection. Add a test for the debounce logic with a fake clock or a short duration.

## 12. Debugging Fyne

- Set `FYNE_SCALE=1` when layout looks different across screens.
- `FYNE_THEME=dark` tests the other variant without changing settings.
- On Linux, `FYNE_DRIVER=software` avoids GPU driver problems in a VM.
- A blank window usually means content was set from a goroutine, or the root object has zero min size.
- A freeze usually means blocking I/O on the UI thread (file dialog, `fyne.LoadResourceFromPath`, network).
- Panics in a goroutine kill the process. `defer recover()` only inside that goroutine; the original's `defer recover()` in `NewSidebar` catches nothing because the panic happens later, in a callback.

**Exercise 2.9** — Add a debug key (`Ctrl+D`) that prints the canvas tree depth and the min size of the root. It is five lines and saves you hours.

---

## Checkpoint — M0

- [ ] A window titled Yomu opens at 1200×800 and centres.
- [ ] The shell is a `Border` with sidebar, header, content, status bar.
- [ ] Nine sidebar entries switch content. No custom layout, no type assertions on `window.Content()`.
- [ ] Light and dark both look correct; at least twelve theme colours are defined.
- [ ] A grid of 50 placeholder tiles scrolls smoothly.
- [ ] Thumbnails load off-thread through `fyne.Do`, resized to display size, with an LRU cap.
- [ ] One close path cancels work, waits, flushes.
- [ ] `go vet ./...` passes. The app logs no Fyne thread warnings.
- [ ] `git tag m0` and a journal entry with one thing that surprised you.

## Pitfalls

- **Fighting the layout.** If you are computing pixel positions, stop. Use a container.
- **Goroutines that call `Refresh`.** Wrap them. Then look for the ones you missed with `-race`.
- **Huge images in `canvas.Image`.** Resize before display. Always.
- **Copying the sidebar's custom split layout.** You do not need it.
- **Doing "just one" blocking read in a renderer.** Renderers run on the UI thread, many times.

## Resources

- `docs.fyne.io/started/goroutines` — the threading contract (Fyne 2.6+).
- `docs.fyne.io/explore/` — containers, layouts, widgets, theming, canvas.
- `developer.fyne.io/api/v2/` — API reference.
- `fyne.io/fyne/v2/test` — headless test helpers: `test.NewApp()`, `test.NewWindow()`, `test.Tap()`. You will use these in module 12.
- Run `go doc fyne.io/fyne/v2/container` and read every function once. It takes ten minutes.
