# Findings register

49 defects and design smells in `MihonGo`, in the format `F-xx [severity] file:function — evidence → consequence → fix`. Severity: **S1** loses data, breaks a core feature, or blocks distribution; **S2** race, leak, or crash; **S3** duplication or dead code; **S4** polish.

Use this as the answer key for module 00 and as a "do not repeat" list while you build. The last column tells you where the course replaces the problem with a design.

---

## A. Storage and configuration

**F-01 [S1] `internal/library/library.go:Save`** — `os.Create` truncates `.mihonlib`, then `json.Encoder` writes into it. A crash, a full disk, or an encoder error leaves an empty or half-written file. → Total library loss. → Write to `.mihonlib.tmp` in the same directory, `Sync`, `Close`, then `os.Rename` over the target. Keep the previous file as `.bak`. Book 3, Lessons 30–33.

**F-02 [S2] `internal/library/library.go:Save`** — reads `l.Mangas` and `l.OnlineMangas` with no lock while `AddOnlineManga`, `RemoveOnlineManga` and `AddManga` mutate them under `l.mu`. → Data race; `go test -race` fails; a save can capture a torn slice. → Make the store the only owner of the data and its lock; expose `Snapshot()` that copies under `RLock`, and marshal the snapshot. Book 3, Lessons 30–33.

**F-03 [S1] `internal/library/library.go:LoadMangas`** — on a missing or corrupt state file it falls back to scanning, then calls `Save`, which overwrites the corrupt file before anyone can recover it. → Silent destruction of the only evidence. → On decode error, rename the bad file to `.mihonlib.corrupt-<timestamp>`, log loudly, and ask the user before rebuilding. Book 3, Lessons 30–33.

**F-04 [S2] `internal/library/library.go:RemoveManga`** — deletes the manga directory first, then saves state. If the save fails, the files are gone and the library still lists them. → Ghost entries and permanent loss. → Save first with the entry removed, then trash the directory; or move to a `.trash` folder and purge later. Book 3, Lessons 30–33.

**F-05 [S1] `internal/library/library.go:LoadMangas`** — one goroutine per subdirectory, each doing a full `filepath.Walk`; no limit, no cancellation. → Hundreds of goroutines and random disk reads on a large library; startup freezes. → A bounded worker pool (4–8) fed by a channel, with `context` cancellation on window close. Book 4, Lessons 44–46.

**F-06 [S2] `internal/library/manga.go:CreateManga`** — `break`s on the first entry that is a directory, using whichever `os.ReadDir` returned first, and caches `Pages` at scan time. → Chapter order is filesystem order (not sorted); a folder with both images and subfolders becomes one series with the wrong pages; pages go stale when files change. → Separate scan (cheap, cached metadata) from resolve (pages read at open, sorted naturally). Book 3, Lessons 27 and 34.

**F-07 [S1] `internal/config/config.go:Load`** — if `LibraryDir` does not exist (unmounted drive, moved folder), it sets the field to `""` and saves. → The setting is destroyed by a temporary condition. → Keep the value, mark it `unavailable`, and offer "locate folder" in the UI. Book 3, Lessons 30–33.

**F-08 [S2] `internal/config/config.go:Set*`** — every setter calls `Save()` on the calling goroutine, which is the Fyne thread in `settings_view.go`. Two saves for one change: the setter persists, then the callback calls `Save` again (lines 52, 85, 93). → UI micro-stalls on a slow disk; error return ignored, so failures are invisible. → One `Update(func(*Config))` method, debounced save off-thread, errors surfaced once. Book 5, Lessons 47–56.

**F-09 [S3] `internal/config/config.go`** — no `Version` field. JSON decode ignores unknown fields and missing fields get zero values. → You cannot migrate a config written by an older build. → Add `"version": 1`, decode into a raw map first, run migrations in order. Book 3, Lessons 30–33.

**F-10 [S3] `internal/config/config.go`** — `ThemeApplyCallback func(string)` lives on the config struct and calls into Fyne. → Configuration depends on the UI toolkit; `config` cannot be used headless or in tests. → Config is data. The UI subscribes to changes through an interface it defines. Book 3, Lesson 29.

**F-11 [S1] `cmd/mihongo/main.go:setupLogging`** — logs `os.Environ()` in full. → API keys, tokens and paths leak into `logs/*.log`, which users paste into issue reports. → Log a version, OS, and the selected paths. Add a redaction pass if you must log env. Book 6, Lessons 63–65.

**F-12 [S2] `cmd/mihongo/main.go:setupLogging`** — flushes the log with `runtime.SetFinalizer` on `*os.File`. → Finalizers are not guaranteed to run; a panic or a hard exit loses the end of the log, exactly the part you need. → `defer logFile.Sync()` in `main`, plus a panic handler that syncs before exit. Book 6, Lessons 63–65.

**F-13 [S4] `.gitignore`** — targets `log/` while the app writes `logs/`; `*.log` happens to catch the files, so nothing leaks today. But the rule is wrong, and `dist/`, `.DS_Store` and coverage output are not ignored. → Future non-`.log` files in `logs/`, plus build output, get committed. → Fix the directory pattern; add `dist/`, `.DS_Store`, `cover.out`. Book 6, Lessons 66–69.

## B. Domain model and library

**F-14 [S1] `internal/library/manga.go`** — one `Manga` type serves as series, chapter and archive: `Path` points at a directory *or* a single CBZ *or* a PDF; `Pages` is both scan output and render input. `MangaType` is inferred from a sibling file. → Downloads, progress, chapter lists and offline reading all need special cases. This is the root cause of half the bugs in this register. → `Series` → `Chapter` → `Page`. Book 3, Lesson 27.

**F-15 [S1] `internal/library/manga.go:CreateManga`** — `.pdf` files are classified as `MangaTypeArchive`, then `GetPages` sends them to the archive extractor; `reader.New` has a separate PDF path keyed on the extension. Three places decide what a file is, with three different rules. → Any format change breaks one of them silently. → One `Open(path) (ChapterSource, error)` factory that returns a reader for the detected format. Book 3, Lessons 34–35.

**F-16 [S3] `internal/library/manga.go:GetPages`** — for an archive it calls `archive.ExtractPages` and discards the returned temp directory. → Every call leaks a temp folder of extracted images until reboot. → Extraction returns a handle with `Close()`; call it from the reader's `defer`. Book 3, Lessons 34–35.

**F-17 [S2] `internal/reader/reader.go:New`** — extracts a CBZ to `os.MkdirTemp` and removes it only when `reader.Close` runs from `SetOnClosed`. → Crash or force-quit leaves hundreds of MB in `/tmp`. → Use a per-session cache directory you clean on start, plus best-effort delete on close. Book 3, Lessons 34–35.

**F-18 [S1] `internal/reader/reader.go`** — `TotalPages()` returns `len(r.Pages)`, which is 0 for a PDF, while `CurrentPageNumber()` returns 1. `NextPage` and `PreviousPage` do nothing for a PDF because `Pages` is nil. → The counter reads `1/0` and the arrow keys do nothing. PDF books are unreadable. → One page provider interface: `Count() int`, `At(i) image.Image`, for folders, archives and PDFs. Book 3, Lesson 27 and Book 5, Lesson 54.

**F-19 [S1] `internal/reader/reader.go:CurrentPagePath`** — returns `data:application/pdf;base64,...`, and the original reader view passes it to `canvas.NewImageFromFile`. → Fyne cannot decode a data URI as a file; the PDF reader shows nothing. → Render the page to an image with a PDF renderer, return `image.Image`. Book 5, Lessons 54–57.

**F-20 [S1] `internal/reader/reader.go:New`** — PDF page count is `bytes.Count(data, []byte("/Type /Page"))`. → Counting matches `/Type /Pages`, misses objects in compressed streams, and breaks on linearised files. Wrong count, wrong navigation. → Ask the PDF parser for `GetNumPages()`. Book 5, Lessons 54–57.

**F-21 [S3] `internal/reader/reader.go`** — extension checks use `strings.HasSuffix(manga.Path, ".pdf")` without lowercasing. → `Chapter.PDF` takes the archive path and fails. → Normalise once, via a detector that sniffs content and falls back to extension. Book 3, Lessons 34–35.

**F-22 [S3] `internal/ui/library_view.go`** — `showMangaDetailsView` is defined and never called; `getImageResource` is defined and never called. The grid opens the reader directly, so there is no per-series screen for local content. → Missing feature hidden as dead code. → A series screen that works for local and online series alike. Book 5, Lessons 47–56.

**F-23 [S3] `internal/library/folder.go`** — `CreateLibraryFolder`, `ensureLibraryFolder`, `IsDirEmpty` are never used; the app uses `os.UserHomeDir()` + `MkdirAll` instead. → Two competing ideas about where the library lives. → One `paths` package: config dir, data dir, cache dir, each overridable by env var for tests. Book 3, Lessons 30–33.

**F-24 [S4] `internal/library/library.go`** — state file name `.mihonlib` is a bare constant, JSON has no `version`, and `Mangas`/`OnlineMangas` are stored as two parallel arrays with different schemas. → No migration path, no integrity check. → `library.json` with `schema`, `savedAt`, and counts; validate on load. Book 3, Lessons 30–33.

## C. UI and threading

**F-25 [S2] `internal/ui/manga_browser.go:performSearch`** — calls `b.results.Objects = nil` and `updateResults` from a raw goroutine. → Mutating canvas objects off the Fyne thread. Since Fyne 2.6 all events and drawing happen on one goroutine; this is a data race that surfaces as crashes or blank panels. → `fyne.Do(func(){ ... })`. Book 2 and Book 4, Lesson 44.

**F-26 [S2] The original reader view** — `scale` and `scroll` are package-level variables, shared by every reader window. `baseWidth`/`baseHeight` are read from `image.Size()` before any layout, so they are always the 800×600 default. → Opening a second reader resets the first window's zoom target; zoom-to-centre maths is wrong from page one. → Zoom state belongs to a `ReaderView` struct, one per window; base size comes from the decoded image, not the canvas object. Book 5, Lessons 54–57.

**F-27 [S2] `internal/ui/search_view.go:performSearch`** — sends to `sv.searchDone` (buffer 1) after every search; nothing ever receives. → The second search blocks its goroutine forever. → Delete the channel, or use `context.WithCancel` and cancel the previous search. Book 4, Lessons 44–46.

**F-28 [S3] `internal/ui/search_view.go`** — list rows are addressed as `container.Objects[1].(*fyne.Container).Objects[0]`. → Any layout change panics at runtime. → A typed row struct with its own `Update(manga)` method, or `widget.NewList` with a custom row widget. Book 5, Lessons 47–56.

**F-29 [S3] `internal/ui/manga_browser.go:createMangaCard`** — builds `widget.NewCard`, discards it, returns an empty button. → The feature was never finished; the whole file is dead (`NewMangaBrowser` has no callers). → Delete it. Do not port it. Book 5, Lessons 47–56.

**F-30 [S3] `internal/ui/layout.go`** — `borderLayout.Layout` and `MinSize` are empty stubs returning zero; `NewUI` is a `sync.Once` singleton that nothing calls. `types.go`'s `AppInterface`, `BaseApp`, and `main_view.go` are likewise unused. → roughly 600 lines that look live but do nothing; a reader may believe the app uses a border layout when it uses `FixedSplitLayout`. → Delete. Prefer Fyne's `container.NewBorder`. Book 2.

**F-31 [S2] `internal/ui/library_view.go`** — package-level `imageCache map[string]fyne.Resource` guarded by one mutex, held while `fyne.LoadResourceFromPath` reads from disk inside `CreateRenderer`. → The UI thread blocks on disk I/O, and the cache grows without bound. → An LRU (say 200 covers, ~40 MB) filled by a background loader; widgets receive resources through `fyne.Do`. Book 4, Lessons 44–46.

**F-32 [S3] `internal/ui/library_view.go`** — `onlineMangaItem` always shows `theme.FileImageIcon()`; `CoverURL` is stored but never fetched. → An online library is a wall of identical placeholders. → Async thumbnail loader with decode at target size. Book 4, Lessons 44–46.

**F-33 [S2] The original reader view** — assigns `scrollWrapper.Moved` twice; the first closure is dead. Mouse drag reads `startPos` shared across windows. → Confusing pan behaviour and cross-window interference. → One `ReaderView` struct owns its drag state. Book 5, Lessons 54–57.

**F-34 [S4] `internal/ui/theme.go`** — `Font` returns the default font for both branches; `Color` has no `ColorNameInputBackground`, `Selection`, `Button`, or `Disabled` entries, so those fall back to Fyne defaults and clash with the custom background. → The "custom theme" is a partial colour override. → Theme every semantic colour you use; test both variants for WCAG AA contrast. Book 5, Lessons 47–56.

**F-35 [S3] `internal/ui/sidebar.go`** — `createSidebarButtons` sets `Importance` twice in a row (lines with identical conditions), `toggleExpand` type-asserts `window.Content().(*fyne.Container)` and mutates `layout.LeftWidth` from outside. → Fragile coupling between sidebar and layout. → A navigation controller with a `Nav` enum; layout listens to a width value. Book 5, Lessons 47–56.

**F-36 [S4] `internal/app/app.go`** — `SetCloseIntercept` is set twice (hide, then shutdown); `ui` field is never assigned; `shutdown` saves the library that `Run` never reloads. → Two shutdown policies; the first is dead. → One `onClose` path: cancel work, flush, close. Book 3, Lesson 29.

**F-37 [S4] `internal/app/app.go`** — opens a folder-picker window from a goroutine before `fyneApp.Run()`; `fmt.Errorf(errMsg)` uses a non-constant format string. → Ordering is undefined and `go vet` fails. → First-run wizard as a normal window after `Run` starts; use `errors.New`. Book 2.

## D. Sources and network

**F-38 [S3] `internal/sources/manager.go:List`** — ranges over a map. → Source order in the dropdown changes on every launch. → Sort by name (or a `Priority` field) before returning. Book 4, Lessons 37–43.

**F-39 [S3] `internal/sources/*/init.go`** — registration happens in `init()` through blank imports in `app.go`. → A new source requires editing `app.go`; you cannot build a source registry for tests without importing everything; there is no enable/disable. → Explicit `Manager.Register(source)` calls in `main`, or a registry keyed by ID built from a slice passed in. Book 3, Lesson 29 and Book 4, Lesson 37.

**F-40 [S3] `internal/sources/mangadex/mangadex.go:toManga`** — appends `rel.ID` to `Authors` and `Artists`; search does not request `includes[]`. → User sees raw UUIDs where names belong. → Request `includes[]=author,artist` and map relationship attributes; cache the name by ID. Book 4, Lessons 37–43.

**F-41 [S1] `internal/sources/mangadex/mangadex.go:GetChapters`** — `limit=100` with `// TODO: Implement pagination`. → A 300-chapter series shows 100 chapters. The UI gives no hint. → Paginate until `total` is reached, with a cancellable context and progress reporting. Book 4, Lessons 37–43.

**F-42 [S2] `internal/sources/*/client.go`** — two copies of `doRequest`; no retry, no backoff, no rate limiting, no ETag cache; 30 s timeout only; errors carry no body (MangaDex) or the entire body (Comick). → MangaDex rate-limits at roughly 5 requests/second; a burst of page requests gets 429s, and the app surfaces "unexpected status code: 429". → One shared HTTP client with retry/backoff on 429/5xx, `Retry-After` honoured, a token-bucket limiter per host, and structured errors. Book 4, Lessons 37–43.

**F-43 [S3] `internal/sources/comick/client.go`** — sends `Sec-Fetch-*`, `Upgrade-Insecure-Requests` and a fake browser profile to work around Cloudflare. → Brittle, easily broken, and against the spirit of the API's terms. → Use the documented API, identify your app in `User-Agent`, and handle 403 by telling the user the source is unavailable. Book 4, Lessons 37–43.

**F-44 [S3] `internal/sources/core/types.go`** — `Page` has `URL` and `ImageURL`, always set to the same value; `BaseSource` has `GetID`/`GetName` while the interface requires `ID()`/`Name()`; `Manga.URL` is built for Comick but left empty for MangaDex. → Redundant fields and two accessor styles invite inconsistency. → One field, one method set, one constructor per source. Book 3, Lesson 27.

## E. Images, PDFs, sources and tooling

**F-45 [S1] `go.mod`** — depends on `github.com/unidoc/unipdf/v3 v3.69.0`, which is licensed AGPL-3.0 **or** commercial; the repo has no `LICENSE` file and no decision. AGPL requires you to publish your source if you distribute the binary. Worse, `unipdf` requires a licence key at runtime and no key is configured, so PDF operations error or come back watermarked as shipped. → You cannot publish this app under a permissive licence, and PDF support does not work at all. → Choose: (a) AGPL for the whole app and register a key, (b) buy a licence, (c) replace it. For (c): `pdfcpu` (Apache-2.0, pure Go) can extract embedded page images, or a PDFium binding (BSD) can rasterise. Verify the current licence terms yourself before you ship. Book 3, Lessons 34–35 and Book 6, Lesson 66.

**F-46 [S1] `pkg/archive/archive.go:extractArchivePages`** — calls `archiver.Unarchive` on user-supplied archives. `mholt/archiver/v3 v3.5.1` is affected by CVE-2024-0406 (TAR path traversal) and CVE-2025-3445 / GO-2025-3605 (ZIP symlink escape, CVSS 8.1), and the v3 line has **no fixed release**. Its `CheckPath` does a prefix test, which a symlink entry defeats. → Opening a malicious CBZ can create or overwrite files outside the temp dir with the user's privileges. Separately, the whole archive is extracted just to show page one. → Do not extract: stream entries with `archive/zip` (module 06), validate paths and modes yourself, and run `govulncheck` in CI. If you must extract, use `mholt/archives` v4 (which removes `Unarchive`) or extract entry by entry under your own confinement. Book 3, Lessons 34–35 and Book 6, Lesson 63.

**F-47 [S3] `pkg/image/image.go` + `pkg/archive/archive.go`** — two implementations of "first image in a ZIP/PDF", with different sort rules (`filepath.Base` in one, full path in the other) and different PDF render widths (1200 vs 1600). `pkg/image/loader.go` decodes a downloaded image and then returns `nil, nil`, so `LoadImageAsync` "succeeds" with no image. → Cover and page order can disagree; the remote-image feature is a no-op. → One image package: open → decode → resize → cache. Delete the duplicate. Book 3, Lessons 34–35.

**F-48 [S3] `internal/sources/mangadex/mangadex.go:toManga`** — builds the cover URL as `https://mangadex.org/covers/{mangaID}/{relationshipID}.jpg`. The relationship ID is the cover object's UUID, not the file name. The real file name is `attributes.fileName` on the `cover_art` relationship, and it is only returned when you request `includes[]=cover_art`. → Every MangaDex cover is a 404. → Request the include and use `https://uploads.mangadex.org/covers/{mangaID}/{fileName}.512.jpg`. Book 4, Lessons 37–43.

**F-49 [S1] `cmd/mihongo/main.go`** — the file begins with `//go:build windows`, so the program does not build on Linux or macOS at all. The rest of the app (Fyne, a cross-platform toolkit) carries `//go:build !js && !wasm` tags, so nothing else is Windows-specific. → The project claims to be cross-platform and cannot be compiled on two of its three targets; the documented build commands fail. → Keep `//go:build !js && !wasm` where a desktop driver is required, remove the OS tag from `main`, and let CI build all three. Book 2 and Book 6, Lesson 66.

---

## What the register tells you

Four root causes, not 49 separate bugs:

1. **The model is wrong** (F-14, F-15). Almost every S1 in section B is a consequence.
2. **Ownership is unclear** (F-01, F-02, F-08, F-25). Nobody owns the lock, the save, or the Fyne thread.
3. **Duplication** (F-42, F-46, F-47, F-30). Two clients, two extractors, two layouts, two accessor styles.
4. **No gates** (F-11, F-12, F-45). No vet, no race detector, no licence check, no CI.

Fix those four and most individual findings disappear. That is the thesis of this course.
