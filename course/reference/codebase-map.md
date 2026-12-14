# Codebase map

The facts you need before module 00. 38 Go files, 6,426 lines, one module, four dependencies that matter.

```
module github.com/NeroQue/MihonGo
go 1.23.0   toolchain go1.23.9
fyne.io/fyne/v2 v2.6.1                  GUI toolkit (BSD-3)
github.com/mholt/archiver/v3 v3.5.1     ZIP/CBZ/RAR/7z extraction (MIT)
github.com/nfnt/resize v0.0.0-2018...   thumbnail resize (ISC) — unmaintained
github.com/unidoc/unipdf/v3 v3.69.0     PDF parse + render (AGPL-3.0 or paid)
```

`go.sum` also pulls GLFW, OpenGL, `go-text`, `oksvg` and friends — those are Fyne's dependencies, not yours.

## 1. Anatomy

| Path | Files | Job | Fyne? | Network? | Tests |
|---|---|---|---|---|---|
| `cmd/mihongo` | 1 | process entry, log file setup, `app.New`, `app.Run` | no | no | none |
| `internal/app` | 1 | composition root: build config → sources → library → window | yes | no | none |
| `internal/config` | 1 | JSON settings in the user config dir; theme callback | no (but calls back into UI) | no | none |
| `internal/library` | 3 | scan folders, build `Manga` values, add/remove, save `.mihonlib` | no | no | none |
| `internal/reader` | 1 | hold pages for one book; page navigation; temp dir cleanup | no | no | none |
| `internal/sources` | 3 | `Source` interface, `Manager`, global `init()` registry | no | no | none |
| `internal/sources/mangadex` | 4 | MangaDex REST client + models + conversion | no | yes | none |
| `internal/sources/comick` | 4 | Comick REST client + models + conversion | no | yes | none |
| `internal/ui` | 15 | every screen, sidebar, theme, dialogs, reader window | yes | no | none |
| `pkg/archive` | 1 | ZIP/CBZ → temp image files; PDF → rendered PNGs | no | no | none |
| `pkg/file` | 1 | copy file, copy dir, `IsImageFile`, `EnsureDir` | no | no | none |
| `pkg/image` | 3 | first page as cover; an unused remote image cache | partly (`fyne.Resource`) | partly | 1 test |

Only one test file exists: `pkg/image/image_test.go`. It writes text files named `.jpg` into a ZIP and asserts which one is picked first. It never decodes an image. The project has no CI, no `go vet` gate, and no race test.

## 2. Dependency shape

```
                    cmd/mihongo
                        │
                    internal/app ──────────────┐
                    │      │      │            │
            config │  library │  sources       │ ui
                   │      │      │  ├ mangadex │ ├ sidebar
                   │      │      │  └ comick   │ ├ library_view
                   │      │      │             │ ├ reader_view
                   │      │      └─────────────┤ ├ search_view
                   │      │                    │ ├ settings_view
                   └──────┴────────────────────┘ └ ...
                                  │
                          pkg/{archive,file,image}
```

`internal/sources` is the only clean seam: it defines an interface and knows nothing about Fyne. Everything else that needs to show something imports `fyne.io/fyne/v2` directly. There is no service layer, no view model, and no state store.

Layer violations, counted: `internal/config` has a UI callback; `internal/ui` writes library files and calls `Save`; `internal/library` formats nothing but knows about `cover.png` conventions; `internal/app` builds widgets.

## 3. Types that matter

| Type | Where | What it really is |
|---|---|---|
| `Manga` | `internal/library/manga.go` | a series, a chapter, or a file — the model does not say which |
| `OnlineManga` | same | a series from a source, with ID/title/cover/source and `AddedAt` |
| `MangaType` | same | `Archive`, `PDF`, `Folder`, `Online` — an enum used in three places with three rules |
| `Library` | `internal/library/library.go` | slice of local + slice of online + path + mutex, with `Load`/`Save` |
| `Source` | `internal/sources/core/types.go` | interface: `ID`, `Name`, `Search`, `GetMangaDetails`, `GetChapters`, `GetPages` |
| `core.Manga` / `Chapter` / `Page` | same | transport-shaped DTOs used as domain models |
| `Manager` | `internal/sources/manager.go` | map of id → `Source`, filled at startup from a package-level registry |
| `Reader` | `internal/reader/reader.go` | page list + index + optional whole PDF in memory |
| `Config` | `internal/config/config.go` | five fields, one of them a function |
| `App` | `internal/app/app.go` | window + library + manager + config (the `ui` field is nil) |
| `LibraryView`, `SearchView`, `Sidebar`, `ReaderView` | `internal/ui` | screens, each owning its own widgets and, sometimes, persistence |

## 4. Where state lives

| State | Location | Format | Written when |
|---|---|---|---|
| Settings | `os.UserConfigDir()/mihongo/config.json` | indented JSON | every settings change, immediately |
| Library index | `<LibraryDir>/.mihonlib` | indented JSON: `{mangas, online_mangas}` | after add/remove/scan, on shutdown, and after search-add |
| Local books | `<LibraryDir>/<Series>/…` | folders, `.cbz`, `.zip`, `.pdf` | by the user, outside the app |
| Covers | `<LibraryDir>/<Series>/cover.png` or `cover.jpg` | image | by the user |
| Extracted pages | `os.MkdirTemp("", "mihongo-extract-*")` | PNG/JPEG | every time a book is opened; removed on window close |
| Rendered PDF pages | `os.MkdirTemp("", "mihongo-pdf-*")` | PNG at 1600 px wide | every time a PDF is opened |
| Logs | `./logs/mihongo_<timestamp>.log` | text, `log` package | continuously; includes the full environment |

Two facts to remember. First, the library index is written by the UI as well as by the library, so "who saves" depends on where you are. Second, the extracted page cache has no shared root and no startup cleanup, so it grows until the OS clears `/tmp`.

## 5. The three journeys, in calls

**Startup.** `main` → `setupLogging` → `app.New` → `config.NewConfig` → `cfg.Load` → `cfg.ApplySettings` (needs Fyne, but Fyne is created *after* this) → `app.NewWithID` → default library dir + `save` → goroutine with `fyne.DoAndWait` to show a folder window → `sources.NewManager` (which runs every `init()` registration) → `library.New` → `lib.Load` → `NewLibraryView` → `NewSidebar` → `container.New(NewFixedSplitLayout(240), sidebar, mainContent)` → `mainWindow.Show` → `fyneApp.Run`.

**Search and add.** Sidebar → `NewSearchView` → `setupUI` builds a `Select`, an `Entry`, a `List` → `performSearch` → goroutine → `source.Search` → `fyne.Do` updates labels and list → user taps Add → `onAddManga` builds `OnlineManga` → `library.AddOnlineManga` (append under lock, no save) → goroutine → `library.Save` → `dialog.ShowInformation`.

**Read a CBZ.** `LibraryView.createMangaItem` → tap → `ShowReaderView` → `reader.New` → `archive.ExtractPages` → `os.MkdirTemp` + `archiver.Unarchive` + `filepath.Walk` + `sort.Strings` → `canvas.NewImageFromFile` → arrow key → `reader.NextPage` → `image.File = pages[i]` → `Refresh` → window close → `reader.Close` → `os.RemoveAll`.

## 6. What to carry over

- The `Source` interface. It is small, correct, and the right shape. Keep the idea; rename it if you like.
- The sidebar + content split. It is a good desktop layout.
- The file-format support list: folder, ZIP, CBZ, PDF. It is the right scope.
- `pkg/file`'s copy helpers, roughly. They are small and mostly correct.
- The decision to keep the library as plain files on disk that the user can see and touch. Do not hide content in a database.

## 7. What to leave behind

- One struct for series and chapter (F-14).
- The `init()` registry (F-39).
- Saves scattered across UI code (F-02).
- Two HTTP clients (F-42).
- Two image/PDF extractors (F-47).
- The PDF dependency with no licence decision (F-45).
- Every dead file listed in F-30.

## 8. Read in this order

If you only read five files, read these:

1. `internal/sources/core/types.go` — 60 lines. The best design in the repo.
2. `internal/library/manga.go` — the model, and its flaw.
3. `internal/library/library.go` — persistence, locking, and the save bug.
4. `internal/ui/reader_view.go` — the reader, and the threading/zoom problems.
5. `internal/app/app.go` — how it is all wired, and where the wiring is wrong.

Then skim the two source clients to see how much is duplicated. That is the shape of the app.
