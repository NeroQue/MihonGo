# Glossary

Terms used in the course. Short definitions, in the sense this project uses them.

**ADR** — Architecture Decision Record. A one-page note that records a decision, its context and its cost. Stored in `docs/adr/`.

**AGPL-3.0** — A copyleft licence. If you distribute a program that links AGPL code, you must offer its source. Stronger than GPL for network use. `unipdf` is AGPL or commercial.

**Atomic write** — Write to a temporary file, flush, close, then rename over the target. Readers see the old or the new file, never a half-written one.

**CGO** — Go calling C. Fyne needs it for OpenGL/GLFW, so builds need a C compiler and are platform-specific.

<a id="cbz"></a>
**CBZ / CBR / CB7** — Comic archives: ZIP, RAR, 7z containing images. CBZ is the common one and needs no extraction to read pages.

**Chapter** — One readable unit of a series. Has a number (kept as a string), a title, a page count and a page source.

**Composition root** — The one place where concrete types are constructed and wired: `cmd/yomu/main.go`. Nothing else knows every adapter.

**Context** — `context.Context`. Carries cancellation and deadlines across API calls. First parameter of anything that can block.

**Debounce** — Delay an action until input stops for a while. 300 ms for search, 1 s for progress saves.

**Domain** — The types and rules of the problem, independent of UI, files and network. Here: Series, Chapter, PageRef, Progress.

**DTO** — Data transfer object. A struct that mirrors an API's JSON. Converted to domain types at the edge; never leaves the source package.

**Fyne** — A Go GUI toolkit for desktop and mobile. Uses a single event/drawing goroutine since v2.6. Widgets, canvas objects, containers, themes.

**Generation counter** — An integer bumped before each async request. Results tagged with an older value are dropped. Prevents stale results overwriting fresh ones.

**Golden file** — A checked-in expected output. Useful for JSON and text; brittle for pixels.

**LRU** — Least recently used cache. Evicts the oldest entry when full. Cap by bytes for images, not by count.

**Natural sort** — Sort strings so `2` comes before `10`. Splits digit runs and compares them numerically.

**Page source** — `Count`, `Page(ctx, i)`, `Close`. Implemented by folders, archives and PDFs. The reader knows nothing else.

**Port and adapter** — The application defines an interface (port); infrastructure implements it (adapter). `Repository` is a port, the JSON store is an adapter.

**Prefetch** — Decode pages ahead of the reading position. Keep the window small (±2) and cancel when the user jumps.

**Progress** — The saved position: series, chapter, page, total, finished, timestamp. Separate from the library index because it changes often.

**Race detector** — `go test -race`. Finds unsynchronised access to shared memory. Not optional in CI.

**Resource (Fyne)** — Bytes plus a name that `canvas.Image` can draw. Usually PNG-encoded, small, and cached.

**RTL** — Right-to-left reading, standard for Japanese manga. Affects key mapping and spread pairing, not just page order.

**Scanlator** — The group that translated and typeset a chapter. Part of chapter identity, because two groups can release chapter 10.

**Schema migration** — A pure function from stored version N to N+1. Run in order on load; never in place without a backup.

**Singleflight** — Collapse concurrent identical requests into one. Good for series details; wrong for user-triggered refresh.

**Slice snapshot** — A copy of a slice taken under a read lock, returned to callers so they cannot mutate internal state.

**Temp dir** — A directory for intermediate files. Must have an owner, a `Close`, and a startup sweep for crashes.

**Virtualisation** — Creating only the widgets visible on screen, reusing them while scrolling. `widget.List` does this; a `VBox` of 5,000 rows does not.

**Webtoon** — A vertical strip format read by scrolling, common for Korean comics. No page turns; progress follows the topmost page.

**Widget renderer** — The object that builds and lays out a custom widget's children. Created by `CreateRenderer`, runs on the UI thread.

**Zip-slip** — A malicious archive entry like `../../evil` that escapes the extraction directory. Avoiding extraction avoids it; otherwise confine paths.

**Zero value trap** — Relying on a Go zero value that is not meaningful, such as `time.Time{}` serialising as year 1. Use pointers or explicit checks.

<a id="goroutine"></a>
**Goroutine** — A lightweight thread managed by the Go runtime. Started with the `go` keyword. Many can run on a few OS threads.

<a id="interface"></a>
**Interface** — A set of method signatures. A type satisfies an interface by implementing its methods. No explicit declaration needed.
