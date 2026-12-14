> **Archived deep dive.** This page is older background material, not part of the 80-lesson course. It assumes you already finished the course. Read it only after Lesson 80. Start at [START-HERE](../../START-HERE.md). The path is [the course map](../../CURRICULUM.md). The working reference app is [course/app](../../app/).

# Module 09 — UI architecture and product design

**Goal:** make the app feel like a finished product, not a demo. One state model per screen, three states for every screen, keyboard-first navigation, and a settings screen that applies instantly.

**Time:** 8–10 hours.

**Builds:** the router, the library screen with sort/filter/search, the series screen, the settings screen, and the design system (spacing, type, icons).

---

## Repo reading

| File | Read for |
|---|---|
| `internal/ui/sidebar.go` | string-based navigation, rebuilding screens, type-asserting the window layout. |
| `internal/ui/library_view.go` | a grid of tiles with no empty state, no sorting, no filters. |
| `internal/ui/search_view.go` | results as a list, no debounce, no filters, no empty state. |
| `internal/ui/manga_details_unified.go` | a `MangaData` union, a chapter list with no actions. |
| `internal/ui/settings_view.go` | two saves per change; kills the layout and rebuilds. |

---

## 1. Screen architecture

Each screen is a type with a controller, a view, and an explicit state. The pattern:

```go
type LibraryState struct {
    Status  LoadStatus          // idle | loading | ready | error
    Err     error
    Query   string
    Sort    SortKey
    Filter  Filter
    Series  []domain.Series
    Cursor  int
}

type LibraryScreen struct {
    app    *app.Library
    router *Router
    state  LibraryState
    grid   *fyne.Container
    // widgets...
}

func (s *LibraryScreen) OnShow()  { s.reload() }
func (s *LibraryScreen) OnHide()  { /* cancel in-flight */ }
func (s *LibraryScreen) render()  { /* state → widgets, on the UI thread */ }
```

Rules:

- **One state struct per screen.** Fields are plain data. No Fyne types in it.
- **`render()` is idempotent.** It reads state and sets widgets. It never fetches.
- **Events change state, then call `render()`.** Button → `s.state.Query = q; s.reload()`.
- **Async results go through `fyne.Do` and a generation check** (module 08).

This is enough architecture for a desktop app. Do not build Redux.

## 2. Every screen has four states

The original has one: content, or nothing. That is why an empty library is a blank grid and a failed search shows a red dialog.

| State | UI |
|---|---|
| **Empty** | what this screen is for, plus the primary action ("Add your first series", "Choose a folder") |
| **Loading** | skeleton tiles or a progress bar; never a frozen frame |
| **Error** | what failed, why (short), and a retry button |
| **Ready** | the content, plus filter/sort controls if the list is long |

Example empty state for the library:

```
┌────────────────────────────────────────────┐
│   No series yet                            │
│   Point Yomu at a folder of comics, or     │
│   search an online source.                 │
│   [ Choose folder ]   [ Search sources ]   │
└────────────────────────────────────────────┘
```

**Exercise 9.1** — Build a reusable `EmptyState{Title, Body, Primary, Secondary}` widget. Use it on the library, search, history and downloads screens.

## 3. Navigation and the router

You built `Router` in module 03. Details that matter:

- **Keep screens alive.** Returning to search should preserve the query and results. Rebuilding the screen on every navigation is what the original does and why it feels like a demo.
- **Back stack per section.** Library → series → reader → back goes reader → series, not reader → library.
- **Reader is a window, not a screen.** A manga reader wants fullscreen and its own keyboard handler. A window avoids fighting the sidebar for space.
- **Deep links**: a `Route` should be serialisable, so `yomu://series/mangadex:abc` can work later. Not required now; the structure makes it cheap.

```go
type RouteKind int

const (
    RouteLibrary RouteKind = iota
    RouteSearch
    RouteSeries
    RouteSettings
    RouteDownloads
    RouteHistory
)

type Route struct {
    Kind RouteKind
    ID   string
}
```

The router exposes `Go(Route)` (push), `Back()` (pop), and `Replace(Route)` (no push). Sidebar clicks use `Replace`; opening a series uses `Go`.

Sidebar clicks use `Replace`; opening a series uses `Go`. That one distinction fixes the back stack.

## 4. The library screen

The original is a fixed grid of 140×200 tiles with a name, no sorting, no filtering, no grouping, no progress.

Ship this:

| Element | Behaviour |
|---|---|
| Toolbar | search box (debounced), sort dropdown (Title, Recently added, Recently read, Unread first), filter (All, Local, Online, Downloaded, Unread) |
| Grid | responsive columns; tile = cover, title, badge (chapter count / downloaded / new), progress bar if started |
| Continue reading | a horizontal row at the top with the last 5 in-progress series |
| Context menu | right-click: open, mark read, download all, remove |
| Keyboard | arrows move focus, Enter opens, `/` focuses search, `Esc` clears |
| State | preserve scroll position when returning from a series |

Use `widget.List` with a custom row that holds a horizontal row of tiles, or `container.NewGridWrap` inside a scroll for simplicity. `GridWrap` is fine up to a few hundred tiles; beyond that, virtualise.

The original's `mangaItem` builds a `canvas.Rectangle` background and border, then draws it in three places (`Layout`, `Refresh`, `Draw`), which is unnecessary. `widget.NewSimpleRenderer(container.NewStack(bg, content))` does it once.

**Exercise 9.2** — Implement sort and filter as pure functions over `[]domain.Series` with table tests:

**Signature:** `func Apply(list []domain.Series, q Query, f Filter, s SortKey) []domain.Series`.

The screen calls `Apply`. The test does not need a window.

## 5. The series screen

This is the screen the original never finishes: `showMangaDetailsView` and `createMangaCard` are dead code (F-22, F-29), and online series get a dialog with a chapter list whose buttons say "View" and "Download" but do nothing (`viewChapterOnline` shows a message, `downloadChapter` sleeps).

Required layout:

```
┌──────────────────────────────────────────────────────┐
│ [cover]  Title                          [Read] [⋮]  │
│          Author · Status · Genres                    │
│          Source: MangaDex · 312 chapters · Updated   │
│          Description (4 lines, expandable)           │
├──────────────────────────────────────────────────────┤
│ Sort: [Volume ▾]   Filter: [All ▾]   [Mark all read] │
│  Vol 1  Ch 1   Title                         · read  │
│  Vol 1  Ch 2   Title                         [↓]     │
└──────────────────────────────────────────────────────┘
```

Actions: continue reading (jumps to the saved chapter/page), read, mark read/unread, download chapter, remove series. Chapter rows show a read state and a download state.

The series screen is the same component for local and remote series. The only difference is where chapters come from and whether "download" is offered.

**Exercise 9.3** — Build the series screen with a virtualised chapter list. Selecting a chapter opens the reader at the saved page. Add `TestSeriesScreenState` that drives the state struct (not the widgets) through: load, ready, error, filter, sort.

## 6. Search

The original: a source dropdown, a text entry, a search button, a list with a fixed row. No debounce (in the browser view there is an explicit TODO), no cancel, no filters, no empty state, no pagination.

Ship this:

- **Debounce** 300 ms, minimum 2 characters, Enter searches immediately.
- **Cancel** the previous search; drop stale results by generation.
- **Source chips**: "All sources" plus one per source. Multi-select.
- **Results**: thumbnail, title, author, status, source badge, genres (2–3), and an "in library" indicator.
- **Add**: one click adds to the library and turns the button into "In library". No modal success dialog.
- **Pagination**: "Load more" per source, or infinite scroll with a footer. Show "300+ results" when `HasNext`.
- **Retry per source**: if MangaDex fails but Comick works, show results plus "MangaDex: rate limited. Retry".

**Exercise 9.4** — Make search work with the keyboard only: type, arrow down into results, Enter to open, `Esc` back to the entry, `Ctrl+Enter` to add. Write the list of shortcuts in the README.

## 7. Settings that apply immediately

The original saves on every change and applies the theme by mutating config state (F-08, F-10). Do this instead:

- Settings screen edits a draft `Config` copy.
- "Apply" (or instant apply for toggles) sends one `Update` to the config service.
- The UI subscribes to config changes and applies them: theme, list density, reader defaults, language.
- Persistence is the config service's job, debounced, off-thread.
- Show a "Saved" indicator that fades, not a modal dialog.
- If a change needs a restart (library folder), say so before applying, with a "Restart now" action.

Settings groups for this app:

1. **Library**: folder, scan on start, watch for changes.
2. **Appearance**: theme (system/light/dark), density, language.
3. **Reading**: direction, fit mode (fit width/height/original), gap, double page, webtoon mode, background colour.
4. **Downloads**: folder, concurrent downloads, image quality, keep-original.
5. **Sources**: enable/disable, order, language preference, NSFW visibility.
6. **Advanced**: cache size, clear cache, open log folder, reset library index.

**Exercise 9.5** — Implement theme and reading direction as live-applied settings, and prove it: changing direction in settings changes the arrow keys in an open reader window.

## 8. The design system

Four numbers and two rules prevent most visual mess:

- **Spacing scale**: 4, 8, 16, 24, 32. Use one of these, never 13.
- **Type scale**: 12 (caption), 14 (body), 18 (subtitle), 24 (title), 32 (display). One bold weight, no italics for body.
- **Radius**: 4 for controls, 8 for cards, 0 everywhere else.
- **Icon size**: 16 in rows, 24 in toolbars, 48 in empty states.

Rules:

1. **Colour carries meaning once.** Primary = action. Red = destructive. Muted = metadata. Never decorate with primary.
2. **Contrast ≥ 4.5:1** for body text in both themes. Test with a checker, not by eye.

Fyne specifics: `theme.SizeNamePadding` sets the global padding; `container.NewPadded` uses it; `widget.Button.Importance` gives you Low/Medium/High/Danger without custom drawing. Prefer these to hand-built `canvas.Rectangle` cards.

## 9. Accessibility and keyboard

- Every control reachable by Tab, in visual order.
- Focus visible: Fyne draws a focus ring; do not put a `canvas.Rectangle` on top of it.
- Do not use colour alone for state: pair "read" with a check icon, "downloaded" with an arrow.
- Text must survive `FYNE_SCALE=1.5`. Test it.
- A reader needs shortcuts more than menus. Document them in an overlay (`?`).
- Screen readers: Fyne's support is limited; label icons with tooltips and meaningful text where possible.

## 10. Anti-patterns from the original, stated once

| Anti-pattern | Where | Do instead |
|---|---|---|
| Rebuilding a screen on every navigation | `sidebar.show*` | keep screens alive, `OnShow` refreshes |
| `content.Objects = []fyne.CanvasObject{...}` | sidebar | router with a stack |
| Modal dialog for success | `onAddManga`, `handleSubmit` | inline state change + toast |
| Raw `err.Error()` in a dialog | `sidebar`, `settings` | classify, then a sentence + retry |
| Same placeholder icon for everything | `onlineMangaItem` | real thumbnails, initials fallback |
| Fixed row indices for widgets | `search_view`, `chapter_list` | typed row structs |
| Settings saving three times per change | `settings_view` | one update, debounced |
| A grid of thousands of widgets | chapter grid | `widget.List` |

**Exercise 9.6** — Pick three anti-patterns and write the replacement in your code. Then write a one-line rule in `docs/UI.md` for each, so future-you does not reintroduce it.

---

## Checkpoint

- [ ] Router with a real back stack; screens keep their state.
- [ ] Every screen implements empty/loading/error/ready.
- [ ] Library has sort, filter, search, continue-reading row, context menu, keyboard navigation.
- [ ] Series screen is shared by local and remote series, with read and download state per chapter.
- [ ] Search has debounce, cancel, stale-drop, source chips, pagination, per-source errors.
- [ ] Settings apply live, save once, debounced, and never show a success modal.
- [ ] Spacing/type/radius values come from one `ui/design.go`.
- [ ] Contrast checked in both themes at 4.5:1.
- [ ] Keyboard-only pass: you can reach every screen and open a chapter without a mouse.
- [ ] `docs/UI.md` has your eight rules.

## Pitfalls

- **Building the design system before the screens.** You will design the wrong components. Build two screens, then extract.
- **One giant `ui` package.** Split by screen file, but keep shared widgets in `ui/widgets`.
- **State inside widgets.** `entry.Text` is a widget's state; your `state.Query` is yours. Sync one direction only: widget event → state → render.
- **`Refresh()` everywhere.** It schedules a redraw. Call it when data changed, not defensively.
- **Dark mode as an afterthought.** Build both variants from day one; it exposes hard-coded colours immediately.

## Resources

- *Refactoring UI* (Wathan & Schoger) — spacing, hierarchy, and why your buttons look wrong.
- Material Design 3, "Layout" and "Navigation" sections — patterns, not a mandate.
- `docs.fyne.io/explore/theme` and `widget` docs.
- WCAG 2.2 quick reference — the four rules that matter here: contrast, focus, labels, target size.
