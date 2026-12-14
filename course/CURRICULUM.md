# The course map

80 lessons in the core path, plus 25 optional improvement labs. The older intermediate module pages are [archived](archive/README.md); use only the lessons below. One idea per lesson. You type it, run it, see the output, then change it alone. In the 56 main-path lessons (25–80), the change is split into numbered steps so you always know what to do next and how to tell that it worked.

Book 9 is a separate, optional feature pass after Lesson 80. It does not change the core path or its milestones. Each feature lesson has the same six parts and its own runnable lab.

Lessons 1–24 are the on-ramp. Lessons 25–80 are the 56 main-path lessons, and they have the same six parts:

1. **Type this** — one small program or command, explained before it appears.
2. **Run this** — the exact command.
3. **See this** — the output you should get.
4. **Your turn** — numbered tasks, each with its own `**Check:**` sentence. No solution.
5. **Check your work** — a short list you can tick without guessing.
6. **If it fails** — the beginner mistakes for those exact tasks, with a fix.

The time in this table is the same time in the book README and the lesson.

## Book 1 — Go from zero

You start at the terminal. You end with a tested Go program that saves a library.

| # | Lesson | Time |
|---|---|---|
| 1 | [The terminal](book-1-go/01-terminal.md) | 20 min |
| 2 | [Install Go](book-1-go/02-install-go.md) | 30 min |
| 3 | [Your first program](book-1-go/03-first-program.md) | 30 min |
| 4 | [Variables and types](book-1-go/04-variables-and-types.md) | 30 min |
| 5 | [Functions](book-1-go/05-functions.md) | 30 min |
| 6 | [If and errors](book-1-go/06-if-and-errors.md) | 40 min |
| 7 | [Slices and loops](book-1-go/07-slices-and-loops.md) | 40 min |
| 8 | [Structs](book-1-go/08-structs.md) | 40 min |
| 9 | [Methods](book-1-go/09-methods.md) | 30 min |
| 10 | [Packages](book-1-go/10-packages.md) | 45 min |
| 11 | [Files](book-1-go/11-files.md) | 40 min |
| 12 | [JSON](book-1-go/12-json.md) | 45 min |
| 13 | [Tests](book-1-go/13-tests.md) | 45 min |
| 14 | [Interfaces](book-1-go/14-interfaces.md) | 40 min |
| 15 | [Goroutines and channels](book-1-go/15-goroutines-and-channels.md) | 45 min |
| 16 | [Context and HTTP](book-1-go/16-context-and-http.md) | 45 min |

## Book 2 — Fyne from zero

You build the shell of the reader: a window, a sidebar and a cover grid.

| # | Lesson | Time |
|---|---|---|
| 17 | [Install Fyne and open a window](book-2-fyne/17-install-and-window.md) | 45 min |
| 18 | [Widgets and events](book-2-fyne/18-widgets-and-events.md) | 40 min |
| 19 | [Layouts](book-2-fyne/19-layouts.md) | 45 min |
| 20 | [State and screens](book-2-fyne/20-state-and-screens.md) | 40 min |
| 21 | [Grids and scrolling](book-2-fyne/21-grids-and-scrolling.md) | 45 min |
| 22 | [Images and covers](book-2-fyne/22-images-and-covers.md) | 45 min |
| 23 | [Theme and dialogs](book-2-fyne/23-theme-and-dialogs.md) | 40 min |
| 24 | [Background work and M0](book-2-fyne/24-background-and-m0.md) | 45 min |

## Book 3 — The reader's core

You replace the practice programs with the real data model, store and files.

| # | Lesson | Time |
|---|---|---|
| 25 | [Build and run the original](book-3-core/25-read-the-original.md) | 45 min |
| 26 | [Map the original and write findings](book-3-core/26-map-and-findings.md) | 60 min |
| 27 | [Series and Chapter](book-3-core/27-series-and-chapter.md) | 60 min |
| 28 | [IDs, validation and dates](book-3-core/28-ids-and-validation.md) | 45 min |
| 29 | [Ports: Repository and Scanner](book-3-core/29-ports.md) | 60 min |
| 30 | [The store schema and load](book-3-core/30-store-schema.md) | 75 min |
| 31 | [The store save and queries](book-3-core/31-store-save-and-query.md) | 75 min |
| 32 | [Atomic writes and backup](book-3-core/32-atomic-and-backup.md) | 60 min |
| 33 | [Settings and paths](book-3-core/33-settings-and-paths.md) | 60 min |
| 34 | [Folders and CBZ](book-3-core/34-folders-and-cbz.md) | 90 min |
| 35 | [PDF, images and covers](book-3-core/35-pdf-images-covers.md) | 90 min |
| 36 | [The first library rows](book-3-core/36-first-library-rows.md) | 90 min |

## Book 4 — Sources and speed

You add two online sources behind one small interface, without freezing the app.

| # | Lesson | Time |
|---|---|---|
| 37 | [One HTTP client: retry](book-4-sources/37-http-retry.md) | 60 min |
| 38 | [Rate limits and errors](book-4-sources/38-rate-limits.md) | 60 min |
| 39 | [The Source interface](book-4-sources/39-source-interface.md) | 60 min |
| 40 | [MangaDex search](book-4-sources/40-mangadex-search.md) | 75 min |
| 41 | [MangaDex chapters](book-4-sources/41-mangadex-chapters.md) | 75 min |
| 42 | [Comick and the registry](book-4-sources/42-comick-registry.md) | 75 min |
| 43 | [Aggregated search](book-4-sources/43-aggregated-search.md) | 60 min |
| 44 | [Worker pools](book-4-sources/44-worker-pools.md) | 60 min |
| 45 | [Cancellation and caches](book-4-sources/45-cancel-and-cache.md) | 75 min |
| 46 | [Measure and checkpoint](book-4-sources/46-measure.md) | 60 min |

## Book 5 — The product

You add the screens, search, reader, progress, downloads and backup.

| # | Lesson | Time |
|---|---|---|
| 47 | [The router](book-5-product/47-router.md) | 60 min |
| 48 | [Library state and filter](book-5-product/48-library-state.md) | 60 min |
| 49 | [The library screen](book-5-product/49-library-screen.md) | 75 min |
| 50 | [Continue reading and async load](book-5-product/50-continue-and-async.md) | 60 min |
| 51 | [The series screen](book-5-product/51-series-screen.md) | 75 min |
| 52 | [Search debounce](book-5-product/52-search-debounce.md) | 60 min |
| 53 | [Settings drafts](book-5-product/53-settings-draft.md) | 45 min |
| 54 | [Reader state and paging](book-5-product/54-reader-state.md) | 75 min |
| 55 | [Fit, spreads and webtoon](book-5-product/55-reader-fit-and-spread.md) | 75 min |
| 56 | [Reader input and zoom](book-5-product/56-reader-input-zoom.md) | 60 min |
| 57 | [Progress and history](book-5-product/57-progress-history.md) | 60 min |
| 58 | [Downloads: the queue](book-5-product/58-download-queue.md) | 75 min |
| 59 | [Downloads: offline and resume](book-5-product/59-download-offline.md) | 60 min |
| 60 | [Library updates](book-5-product/60-library-updates.md) | 45 min |
| 61 | [Export and import](book-5-product/61-export-import.md) | 60 min |
| 62 | [Product checkpoint](book-5-product/62-product-checkpoint.md) | 45 min |

## Book 6 — Ship it

You test, package and release the app, then defend the design.

| # | Lesson | Time |
|---|---|---|
| 63 | [Table tests and fakes](book-6-ship/63-table-tests.md) | 75 min |
| 64 | [Fuzz and Fyne tests](book-6-ship/64-fuzz-fyne-tests.md) | 75 min |
| 65 | [CI on three systems](book-6-ship/65-ci.md) | 60 min |
| 66 | [Package the app](book-6-ship/66-package-app.md) | 75 min |
| 67 | [Version and build info](book-6-ship/67-version-info.md) | 45 min |
| 68 | [Licences and changelog](book-6-ship/68-licences-changelog.md) | 45 min |
| 69 | [Release and checksums](book-6-ship/69-release-checksums.md) | 60 min |
| 70 | [Capstone](book-6-ship/70-capstone.md) | 2 weeks |

## Book 7 — Extend it

You add a repository of declarative source extensions and a theme pass.

| # | Lesson | Time |
|---|---|---|
| 71 | [The extension manifest](book-7-extend/71-extension-manifest.md) | 60 min |
| 72 | [The repository index](book-7-extend/72-repository-index.md) | 75 min |
| 73 | [Search and chapters](book-7-extend/73-use-an-extension.md) | 75 min |
| 74 | [Pages from an extension](book-7-extend/74-pages.md) | 45 min |
| 75 | [A design pass](book-7-extend/75-design-pass.md) | 60 min |

## Book 8 — Measure it

You add reading statistics, source health, and wire the manager and theme into the screens.

| # | Lesson | Time |
|---|---|---|
| 76 | [Reading events](book-8-measure/76-reading-events.md) | 60 min |
| 77 | [The statistics report](book-8-measure/77-statistics-report.md) | 75 min |
| 78 | [The statistics screen](book-8-measure/78-statistics-screen.md) | 60 min |
| 79 | [Source health](book-8-measure/79-source-health.md) | 60 min |
| 80 | [Wire the screens](book-8-measure/80-wire-screens.md) | 75 min |

## Book 9 — Make it better (optional)

You add 25 product features to the working app. Each lesson starts with a small model, then names the app files and tests that own the change.

| # | Lesson | Time |
|---|---|---|
| 81 | [Series metadata](book-9-better/81-series-metadata.md) | 75 min |
| 82 | [Metadata editor](book-9-better/82-metadata-editor.md) | 75 min |
| 83 | [Custom covers](book-9-better/83-custom-covers.md) | 60 min |
| 84 | [Tags and smart shelves](book-9-better/84-tags-and-smart-shelves.md) | 75 min |
| 85 | [Library sort and group](book-9-better/85-library-sort-and-group.md) | 60 min |
| 86 | [Bulk actions](book-9-better/86-bulk-actions.md) | 75 min |
| 87 | [Search history and suggestions](book-9-better/87-search-history.md) | 60 min |
| 88 | [Duplicate merge](book-9-better/88-duplicate-merge.md) | 75 min |
| 89 | [Bookmarks and notes](book-9-better/89-bookmarks-and-notes.md) | 75 min |
| 90 | [Reading queue](book-9-better/90-reading-queue.md) | 60 min |
| 91 | [Chapter read state](book-9-better/91-chapter-read-state.md) | 60 min |
| 92 | [Reading goals](book-9-better/92-reading-goals.md) | 75 min |
| 93 | [Session timer](book-9-better/93-session-timer.md) | 60 min |
| 94 | [Reader prefetch](book-9-better/94-reader-prefetch.md) | 75 min |
| 95 | [Reader tone](book-9-better/95-reader-tone.md) | 45 min |
| 96 | [Keyboard map and help](book-9-better/96-keyboard-map.md) | 60 min |
| 97 | [Command palette](book-9-better/97-command-palette.md) | 75 min |
| 98 | [Download pause and retry](book-9-better/98-download-pause-retry.md) | 75 min |
| 99 | [Storage quota](book-9-better/99-storage-quota.md) | 75 min |
| 100 | [Offline conflicts](book-9-better/100-offline-conflicts.md) | 75 min |
| 101 | [Source priority and fallback](book-9-better/101-source-priority.md) | 75 min |
| 102 | [Health scheduler](book-9-better/102-health-scheduler.md) | 60 min |
| 103 | [HTTP cache](book-9-better/103-http-cache.md) | 75 min |
| 104 | [Update feed](book-9-better/104-update-feed.md) | 75 min |
| 105 | [Backup rotation and verified restore](book-9-better/105-backup-rotation.md) | 75 min |

Book 9 ends at **M10 Product+**: show one feature and a test for its edge case.
