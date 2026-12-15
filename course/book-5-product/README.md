# Book 5 — The product

You add the screens, search, reader, progress, downloads and backup.

## The lessons

| # | Lesson | Time |
|---|---|---|
| 47 | [The router](47-router.md) | 60 min |
| 48 | [Library state and filter](48-library-state.md) | 60 min |
| 49 | [The library screen](49-library-screen.md) | 75 min |
| 50 | [Continue reading and async load](50-continue-and-async.md) | 60 min |
| 51 | [The series screen](51-series-screen.md) | 75 min |
| 52 | [Search debounce](52-search-debounce.md) | 60 min |
| 53 | [Settings drafts](53-settings-draft.md) | 45 min |
| 54 | [Reader state and paging](54-reader-state.md) | 75 min |
| 55 | [Fit, spreads and webtoon](55-reader-fit-and-spread.md) | 75 min |
| 56 | [Reader input and zoom](56-reader-input-zoom.md) | 60 min |
| 57 | [Progress and history](57-progress-history.md) | 60 min |
| 58 | [Downloads: the queue](58-download-queue.md) | 75 min |
| 59 | [Downloads: offline and resume](59-download-offline.md) | 60 min |
| 60 | [Library updates](60-library-updates.md) | 45 min |
| 61 | [Export and import](61-export-import.md) | 60 min |
| 62 | [Product checkpoint](62-product-checkpoint.md) | 45 min |

## Before you start

You need the Fyne shell from Book 2 and the store from Book 3. You do not need to finish Book 4 first for the library and reader lessons, but the search lesson builds on it.

Build each screen as a small model first: state in, rows out. Then connect the Fyne widgets. If the model has a test, you can fix a logic bug without opening a window.

## When you finish

You can route between screens, filter the library, continue reading, search with debounce, read in three modes, save progress, download a chapter and export a backup. That is **M5**. Turn off the network and read one downloaded chapter.

## Start

Open [Lesson 47 — The router](47-router.md).
