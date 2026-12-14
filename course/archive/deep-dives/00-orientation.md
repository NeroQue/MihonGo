> **Archived deep dive.** This page is older background material, not part of the 80-lesson course. It assumes you already finished the course. Read it only after Lesson 80. Start at [START-HERE](../../START-HERE.md). The path is [the course map](../../CURRICULUM.md). The working reference app is [course/app](../../app/).

# Module 00 — Orientation and audit

**Goal:** know this codebase well enough to argue with it. Produce three artefacts: a map, an audit of your own, and one architectural decision that sets the direction of your rebuild.

**Time:** 4–6 hours.

**Builds:** nothing yet. You will leave with `notes/map.md`, `notes/audit.md`, and `docs/adr/0001-domain-model.md`.

**Before this module:** finish [Book 1 — Go from zero](../../book-1-go/README.md) and the Fyne lessons in Book 2, or have the same knowledge. You need to read Go and run a Fyne window. If you are new, start at [Book 1, Lesson 1](../../book-1-go/01-terminal.md). Until Book 2 is written, use [Module 02](02-fyne-foundations.md) for the Fyne basics.

---

## 1. Run the original first

You cannot judge code you have not seen work.

```bash
cd MihonGo
go mod tidy

# Windows: build.bat does this, or:
go build -ldflags -H=windowsgui -tags "desktop,windows" -o MihonGo.exe ./cmd/mihongo

# Linux / macOS: the entry point is tagged `//go:build windows` (F-49),
# so build from a scratch copy with the tag removed:
cp -r . /tmp/mihongo-read && cd /tmp/mihongo-read
sed -i.bak '1,2d' cmd/mihongo/main.go     # macOS: sed -i '' '1,2d' cmd/mihongo/main.go
go build -tags desktop ./cmd/mihongo
```

Notes before you start:

- `cmd/mihongo/main.go` has `//go:build windows`. The build tag cannot be overridden with `-tags`; the file must be edited (as above). That is finding **F-49**, and it is why the scratch copy, not the original, is built.
- The PDF path is broken as shipped. `unipdf` requires a licence key, and the repo sets none, so PDF operations error or come back watermarked (F-45). Do not treat "PDF appears in the library" as evidence that PDF reading works.
- Fyne needs CGO. If the build complains about `gcc`, `gl`, or `X11`, fix your toolchain — you need it for the whole course.
- The app writes logs into `./logs` next to the binary and a config file into your user config directory. Find both. Read the log.

Click through the app in this order: Library → Settings (change theme) → Search (search "one piece" on both sources) → add a result → Library → open it → chapter list. Then close the app and open it again. Ask yourself one question after each step: **what did the app store, and where?**

## 2. Map the codebase

Read [reference/codebase-map.md](../../reference/codebase-map.md) after you have done your own pass. Do not read it first — the point is to build the map yourself, then compare.

Your pass: open every `.go` file, read the top of each, and fill a table like this in `notes/map.md`:

| Package | Job (one sentence) | Types | Depends on | Called by |
|---|---|---|---|---|
| `cmd/mihongo` | process entry, logging | — | `internal/app` | OS |
| `internal/app` | wires config, library, sources, UI | `App` | nearly everything | `cmd` |
| ... | | | | |

Then answer these five questions in writing:

1. Where does a click on a manga cover end up? Trace the calls.
2. Which package owns the truth about "what is in the library"?
3. Which packages know about Fyne?
4. Which packages talk to the network?
5. Which two packages cannot be tested without a window?

If you struggle with question 3, you have found the central design problem of the original: **Fyne leaks into almost every layer**. `internal/sources` is clean. Everything else pulls a UI toolkit into business logic.

## 3. Trace three journeys

Write each as a numbered call chain with real function names. This is the single most valuable exercise in the module.

**Journey A — open the app with an empty config.**

Start at `app.New()`. Note: config load, default library path, `os.MkdirAll`, `library.New`, `lib.Load`, `ui.NewLibraryView`, `ui.NewSidebar`, `container.New(ui.NewFixedSplitLayout(...))`. Notice that a folder-picker window is opened from a goroutine *before* `fyneApp.Run()` starts. Ask: what happens on a slow disk?

**Journey B — add an online manga from search.**

`SearchView.performSearch` → goroutine → `selectedSource.Search` → `fyne.Do(...)` → `SearchView.onAddManga` → `library.AddOnlineManga` → goroutine → `library.Save`. Now find the call to `Save` inside `Library.AddOnlineManga`. There isn't one. The comment says the UI layer saves "to avoid deadlock". A design that forces you to split a transaction across two packages has a lock problem. You will replace it with a store that owns its own locking and saving.

**Journey C — read a CBZ.**

`LibraryView.showReaderView` → `ui.ShowReaderView` → `reader.New` → `archive.ExtractPages` → temp dir → `canvas.NewImageFromFile`. Then press the right arrow. Note what happens to the temp dir when the window closes, and what happens if the app crashes instead.

## 4. Audit it

Read [reference/findings.md](../../reference/findings.md) only after you have written at least **ten** findings of your own in `notes/audit.md`. Use this format:

```
F-xx  [severity]  [file:function]  evidence  →  consequence  →  fix
```

Severity: **S1** breaks correctness or loses data, **S2** race/crash/leak, **S3** duplication or dead code, **S4** style or polish.

Eleven findings that a careful reader gets in an hour, to check yourself against:

1. `Library.Save` truncates the state file before encoding. A crash mid-encode loses everything. (S1)
2. `Save` reads `l.Mangas` without the mutex while other goroutines append. (S2)
3. `reader.TotalPages()` returns `len(r.Pages)`, which is `0` for PDFs, so the counter shows `1/0`. (S1)
4. `Reader.CurrentPagePath` returns a `data:` URI that `canvas.NewImageFromFile` cannot decode. (S1)
5. `AddMangaForm` builds year options with `string(rune(year))`. That produces one glyph, not "2026". (S1)
6. `manga_browser.performSearch` calls `updateResults` from a goroutine, touching widgets off the Fyne thread. (S2)
7. `sources.Manager.List()` ranges over a map, so the source dropdown order changes between runs. (S4)
8. `mangadex.toManga` writes author **IDs** into `Authors`, so the details screen shows UUIDs. (S3)
9. `pkg/image.loader.downloadImage` decodes the image and then returns `nil, nil`. The feature is dead. (S3)
10. `go.mod` includes `unipdf` — AGPL-3.0 or a paid commercial licence. There is no licence file and no decision. (S1 for distribution)
11. `cmd/mihongo/main.go` is tag-constrained with `//go:build windows`, so the app cannot build on Linux or macOS although the rest of the code is portable. (S1)

Write your own list before you look at mine. The gap between the two lists tells you what to watch for in your own code.

## 5. Decide the direction: one ADR

An Architecture Decision Record is a short file that records a choice and its cost. Write `docs/adr/0001-domain-model.md` now. Use this template:

```markdown
# 0001 — Model series, chapters and pages as separate types

- Status: accepted
- Date: YYYY-MM-DD
- Context: The original uses one `Manga` struct for a series and for a single
  chapter. A folder of CBZ files becomes one `Manga` whose `Path` points at
  whichever archive was found first. This makes progress tracking, downloads
  and chapter lists impossible without special cases.
- Decision: `Series` has many `Chapter`. `Chapter` has many `Page`. `Page`
  resolves lazily to an image. Local and remote series share these types.
- Consequences: more types; a migration path for existing folders; the reader
  takes a `Chapter`, not a file path. Progress belongs to a `Chapter`.
- Alternatives considered: keep `Manga` and add a `Chapters []Chapter` field
  (rejected: two ways to represent the same thing); use a generic `Item`
  (rejected: hides the relationships).
```

Why this decision first? Because almost every later module depends on it. Downloads, progress, history, and the reader all assume a chapter exists as a thing. If you model this badly now, you will rewrite the middle of the app in module 11.

Keep ADRs short. One page. Written for the person who joins in six months.

## 6. Set up the lab

Create your repo skeleton now, not in module 02:

```
yomu/
  cmd/yomu/main.go        # placeholder main, prints version and exits
  internal/
  docs/adr/
  notes/
  .gitignore
  go.mod
```

Commit. Write the first journal entry. You are already ahead of most people who "start a project": you have read the code you are replacing.

---

## Checkpoint

- [ ] The original app builds and runs on your machine.
- [ ] `notes/map.md` has a row for every package, with dependencies.
- [ ] The three journeys are written out as call chains.
- [ ] `notes/audit.md` has at least ten findings in your own words, with severity.
- [ ] You compared your list to `reference/findings.md` and added what you missed.
- [ ] `docs/adr/0001-domain-model.md` is committed.
- [ ] `go build ./...` passes on your empty skeleton.

## Pitfalls

- **Reading every line before building anything.** You will drown. Read structure, not syntax.
- **Copying the audit instead of doing it.** The audit is the exercise. My list is the answer key.
- **Starting the UI first.** A beautiful shell around a broken model is the original's core mistake. Model first.
- **Skipping the licence question.** It is cheap now and expensive after you publish.

## Resources

- Michael Nygard, "Documenting Architecture Decisions" — the original ADR post.
- The Go blog, "Organizing a Go module" — `cmd/`, `internal/`, and why `internal` exists.
- `go doc fyne.io/fyne/v2/app` — read the package docs before module 02.
