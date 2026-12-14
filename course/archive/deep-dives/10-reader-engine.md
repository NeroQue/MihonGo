> **Archived deep dive.** This page is older background material, not part of the 80-lesson course. It assumes you already finished the course. Read it only after Lesson 80. Start at [START-HERE](../../START-HERE.md). The path is [the course map](../../CURRICULUM.md). The working reference app is [course/app](../../app/).

# Module 10 — The reader engine

**Goal:** build the part users spend 95% of their time in. Paged and webtoon reading, RTL, double spreads, zoom that behaves, prefetch, and resume. Build M3 properly.

**Time:** 10–12 hours.

**Builds:** `internal/reader` (pure state + paging math), `internal/ui/reader` (window, input, rendering), and tests for every non-obvious calculation.

---

## Repo reading

| File | Read for |
|---|---|
| the original reader view | the whole file. It is the reader, and it is the cautionary tale. |
| `internal/reader/reader.go` | page state, PDF data URI, `TotalPages` returning 0. |
| `internal/ui/manga_details_unified.go:openLocalReader` | constructing a fake `Manga` just to open a chapter. |
| `internal/config/config.go` | `ReadingDirection` is read; `ImageQuality` is not. |

---

## 1. What the original does, and why each thing is wrong

| Line | Problem | Lesson |
|---|---|---|
| `var scale, scroll` at package level | one zoom and one scroll for all windows | state belongs to the view instance |
| `baseWidth = image.Size().Width` read before layout | always the 800×600 fallback | measure the source, not the widget |
| `canvas.NewImageFromFile(dataURI)` for PDFs | cannot decode | render pages to `image.Image` |
| `TotalPages() = len(Pages)` | 0 for PDFs → "1/0" | the page provider owns the count |
| `NextPage` only walks `Pages` | PDFs cannot advance | navigation belongs to the controller, not the file type |
| `reader.New` extracts a CBZ | temp dirs, slow open | stream (module 06) |
| two assignments to `scrollWrapper.Moved` | first closure dead (F-33) | one input map, one handler |
| no prefetch | every page turn waits for disk | prefetch ±2 |
| `currentPagePath` returns a path | PDF path is a lie | return `image.Image` from a `PageSource` |

## 2. Split the reader in three

```
ReaderWindow (Fyne)        ← input, widgets, fullscreen, chrome
      │ calls
ReaderController (pure)    ← index, zoom, fit, direction, spread, chapter nav
      │ asks
PageSource (module 01)     ← Count / Page(ctx,i) / Close
      │ backed by
PageCache (module 08)      ← LRU by bytes + prefetch
```

The controller has no Fyne import and is fully testable. That is where the bugs are, so that is where the tests go.

```go
package reader

type Direction int

const (
    LTR Direction = iota
    RTL
    Webtoon
)

type Fit int

const (
    FitWidth Fit = iota
    FitHeight
    FitOriginal
    FitCustom
)

type State struct {
    Index     int
    Total     int
    Chapter   domain.Chapter
    Direction Direction
    Fit       Fit
    Zoom      float32     // 1.0 = fit
    Offset    image.Point // pan within the zoomed page
    Spread    bool        // two pages side by side
    Chrome    bool        // toolbar visible
}
```

**You write this:** four pure functions that take a `State` and return a new one: `Next(State) (State, bool)` (false at the end of the chapter), `Prev(State) (State, bool)`, `ZoomAt(State, factor float32, cursor, viewport image.Point) State`, and `FitPage(State, page, viewport image.Point) State`. No mutation. Tests become a series of one-line assertions.

## 3. The paging math

Fit modes, computed from the decoded page's bounds and the viewport:

```go
func fitScale(page, viewport image.Point, mode Fit) float32 {
    if page.X == 0 || page.Y == 0 { return 1 }
    sw := float32(viewport.X) / float32(page.X)
    sh := float32(viewport.Y) / float32(page.Y)
    switch mode {
    case FitWidth:  return sw
    case FitHeight: return sh
    case FitOriginal: return 1
    default:        return min(sw, sh) // "contain"
    }
}
```

Display size = `page * fitScale * Zoom`. Do the calculation in `float64` for offsets, convert at the end. Cumulative float error makes zoom drift otherwise.

**Zoom to cursor.** Keep the point under the cursor fixed:

```go
// before: screen = world*oldZoom + offset
// after:  screen = world*newZoom + newOffset
// solve for newOffset with screen fixed at cursor:
func zoomAt(offset image.Point, cursor image.Point, oldZ, newZ float32) image.Point {
    f := float64(newZ) / float64(oldZ)
    return image.Pt(
        int(float64(cursor.X)-f*(float64(cursor.X)-float64(offset.X))),
        int(float64(cursor.Y)-f*(float64(cursor.Y)-float64(offset.Y))),
    )
}
```

**Clamp the pan** so the page cannot leave the viewport. With `content` and `viewport` sizes:

```go
maxX := max(0, content.X-viewport.X)
offset.X = min(max(offset.X, 0), maxX)   // when content > viewport
offset.X = (viewport.X - content.X) / 2  // when content < viewport: centre
```

Write a `clampOffset` and test all four cases: larger than viewport, smaller, equal, zero.

**Exercise 10.1** — Implement `fitScale`, `zoomAt`, `clampOffset` and table-test each with at least eight cases, including portrait pages in a landscape window and 1-pixel pages.

## 4. Reading directions

Three modes, one state machine:

**LTR paged.** Right arrow/space = next. Left = previous. Pages left to right.

**RTL paged.** Right arrow = previous, left arrow = next. Page 1 on the right. Spreads pair `(2,3)`, `(4,5)` with the cover alone.

**Webtoon.** Vertical continuous scroll. No page turns; track the topmost page for progress. Prefetch below.

The direction affects three things: key mapping, spread pairing, and the side the "next" click zone sits on. Write it as data, not `if direction == "Right to Left"` in five places:

```go
type Key int

const (
    KeyNext Key = iota
    KeyPrev
    KeyZoomIn
)
```

Add `func (d Direction) KeyAction(k Key) Action` and `func (d Direction) Pairs(index int) (int, int, bool)`. `Key` is your own type, not Fyne's. The window maps `fyne.KeyName` to `Key` in one table and calls `KeyAction`, so the controller stays testable and never imports Fyne.

**Spread pairing rule.** For RTL manga with a cover: page 0 alone, then (1,2), (3,4). For LTR comics: (0,1), (2,3). Make it a function and test both.

**Exercise 10.2** — Implement `Pairs(total int, d Direction, coverAlone bool) [][2]int` and test with 1, 2, 5 and 6 pages in both directions.

## 5. Input

One table, one handler:

```go
type Action int
const (
    ActNext Action = iota
    ActPrev
    ActZoomIn
    ActZoomOut
    ActZoomReset
    ActToggleChrome
    ActFullscreen
    ActNextChapter
    ActPrevChapter
    ActClose
)

func (w *ReaderWindow) onKey(ev *fyne.KeyEvent) {
    if w.canvas.Focused() != nil { return }   // do not steal keys from entries
    if act, ok := w.keymap[ev.Name]; ok { w.do(act) }
}
```

Defaults: `→ ← ↑ ↓`, `Space`, `PageUp/PageDown`, `+ - 0`, `f`, `Esc`, `n`/`p` for chapters. Document them in an overlay (`?`).

Mouse:

- Wheel = scroll/pan. `Ctrl+wheel` = zoom at cursor.
- Left click on the right/left third = next/previous (optional; many readers prefer no click zones to avoid accidents).
- Drag = pan, with a cursor change (module 02's `desktop.Mouseable`).
- Double-click = zoom 1× ↔ 2× at the cursor.

**Exercise 10.3** — Build the keymap table and a `?` overlay generated from it. One source of truth for shortcuts and documentation.

## 6. Rendering without flicker

Reuse one `canvas.Image` for paged mode. Change its `Resource`; do not rebuild the widget tree per page.

```go
img := canvas.NewImageFromResource(nil)
img.FillMode = canvas.ImageFillOriginal
img.ScaleMode = canvas.ImageScaleSmooth

func (w *ReaderWindow) show(p *decodedPage) {
    img.Resource = fyne.NewStaticResource("page", p.PNG)
    img.SetMinSize(p.DisplaySize)
    img.Refresh()
}
```

Rules:

- Encode once to PNG bytes and keep them as the resource. Re-encoding on every zoom step is slow; instead resize from the decoded image and encode at the new size, debounced (100 ms) while a zoom gesture runs.
- For sharp zoom, keep the decoded source image at full resolution, and render a downscaled copy for display. Above 2× zoom, crop the visible region and scale that — do not display a 2000 px image at 8000 px.
- Do not set `ImageFillCover` on pages; it crops content. `Original` + explicit size is correct.
- Background: a neutral colour from the theme (black in dark mode, near-white in light), with a small gutter between double pages.

**PDF pages** come from the rasteriser at viewport width, so a page looks sharp at 1× and soft at 3×. Re-render at higher width when zoom exceeds 1.5×, debounced. That is the same "render at display size" rule from module 08.

## 7. Prefetch and caching

```go
type Key struct {
    Chapter domain.ChapterID
    Page    int
    Width   int   // bucket: 768, 1280, 1920
}
```

On page change: request `i+1, i+2, i-1` at the current width bucket, through the decode pool. Cancel requests for pages more than 3 away. Keep at most 5 decoded pages or 96 MB, whichever comes first.

Do not prefetch on a metered connection for remote pages unless the user enabled it. Add `Prefetch` to reader settings.

**Exercise 10.4** — Instrument page turns: log decode time and cache hits. Assert that the second visit to page 3 is a cache hit in a test with a fake `PageSource` that counts calls.

## 8. Resume, progress, chapters

- On open, load `Progress` for the series. If the chapter matches, start at the saved page. Otherwise start at page 0 and update progress.
- Save progress debounced (1 s) and on close. Store `chapterID`, `page`, `total`, timestamp.
- At the last page: if the user enabled auto-advance, load the next chapter and keep the window. Otherwise show a footer: "End of chapter · Next: Ch 12 →".
- At the first page and previous pressed: go to the previous chapter's last page, not page 0. That is the behaviour readers expect.
- A chapter dropdown in the toolbar lets the user jump without going back to the series screen.

This is the feature that makes the app feel complete, and it is only possible because `Chapter` exists (module 04).

## 9. Window behaviour

- Open the reader as a separate window, sized to 90% of the screen, centred, titled with the series and chapter.
- Fullscreen toggles the OS fullscreen; hide the toolbar in fullscreen (auto-hide on mouse idle is a nice touch, not required).
- `Esc`: leave fullscreen, then close (if not fullscreen). Never close immediately: users press Esc to dismiss the toolbar.
- Remember window geometry in config.
- On close: save progress, close the `PageSource`, cancel prefetch, drop the image cache reference.

**Exercise 10.5** — Implement the close path with a test double that records `Close` calls. Assert exactly one close, even if the user closes the window twice quickly.

## 10. Errors in the reader

- A corrupt page: show a placeholder tile with the page number and a "retry" click; log the error with the source index. Do not close the book.
- A missing chapter (deleted while open): show "This chapter is no longer available" with "Back to series".
- A network page failure: retry twice with backoff, then placeholder; prefetch failures are silent.
- A PDF that will not parse: an error at open with the file name and the parser's reason.

None of these are dialogs on top of the page. The reader is a workspace; errors appear inside it.

## 11. Testing the reader

Pure state tests, no window:

```go
func TestNextAtEnd(t *testing.T) {
    s := State{Index: 9, Total: 10}
    if _, ok := Next(s); ok { t.Fatal("advanced past the last page") }
}

func TestZoomToCursorKeepsPoint(t *testing.T) {
    s := State{Total: 1, Zoom: 1}
    got := ZoomAt(s, 2, image.Pt(400, 300), image.Pt(800, 600))
    if want := image.Pt(-400, -300); got.Offset != want {
        t.Fatalf("offset = %v, want %v", got.Offset, want)
    }
}
```

Window tests with `fyne.io/fyne/v2/test`:

```go
a := test.NewApp()
w := a.NewWindow("reader")
rv := NewReaderWindow(...)
test.Tap(rv.nextButton)
```

Keep these few. The state tests carry the weight.

---

## Checkpoint — M3

- [ ] `internal/reader` has no Fyne import and 20+ table-test cases for navigation, fit, zoom and pairing.
- [ ] Paged LTR, paged RTL and webtoon modes all work.
- [ ] Double-page spreads follow the documented pairing rule.
- [ ] Zoom centres on the cursor and clamps pan; `0` resets; the toolbar shows the percentage.
- [ ] Page turn from cache is under 50 ms on your machine; uncached under 250 ms.
- [ ] Progress saves, resumes, and survives a kill -9 in a manual test.
- [ ] End of chapter offers the next chapter; previous at page 1 goes to the previous chapter's last page.
- [ ] Keyboard-only reading works, and `?` shows the shortcuts.
- [ ] Closing the window saves progress and releases the page source exactly once.
- [ ] No temp dirs accumulate after 20 opens (`Cache/tmp` is empty after restart).

## Pitfalls

- **Making the whole reader one widget with a custom renderer.** Use containers and a `canvas.Image`; write a renderer only for the page area if you must.
- **Rescaling the source image on every zoom event.** Debounce and use width buckets.
- **Assuming page index == file index.** Natural sort and filtering can differ; the `PageSource` is the authority.
- **Saving progress on every page synchronously.** Debounce. The original has no progress at all; do not overcorrect into a write per tap.
- **Forgetting RTL affects spreads, not just keys.**
- **Testing only with one 10-page chapter.** Use 1, 2, 3, 20 pages and a single-page final spread.

## Resources

- `docs.fyne.io/explore/canvas` — image fill and scale modes.
- `fyne.io/fyne/v2/test` — headless app and tap helpers.
- The "Mihon" and "Tachiyomi" reader settings as product reference (webtoon, RTL, double page, crop borders).
- `image/draw` docs for crop-and-scale operations.
