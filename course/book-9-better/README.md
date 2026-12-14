# Book 9 — Make it better

The core course ends with a working reader, a release and two extension books. This book is the next pass: 25 product features that turn a working reader into one you can use every day.

Each lesson takes one feature from the first question to a wired change. You get the data model, the edge cases, the tests to write, and the app files that own the feature. You do not get the finished code. The **Type this** lab proves the idea in one small program; the numbered tasks ask you to put it in Yomu and prove it there.

The `internal/ui` files in `course/app` are screen models, not Fyne widgets. When a lesson names one, add state and a method to the model. A desktop window can render that state later; it is not a second source of truth. A few lessons say this directly; keep the rule for every screen task.

Do this book after the capstone, or after Book 8. You can take the lessons in order or pick one feature and finish it. The order below is deliberate: metadata, library actions and progress come before downloads and source infrastructure, because those later features reuse the earlier records.

## The lessons

| # | Lesson | Time |
|---|---|---|
| 81 | [Series metadata](81-series-metadata.md) | 75 min |
| 82 | [Metadata editor](82-metadata-editor.md) | 75 min |
| 83 | [Custom covers](83-custom-covers.md) | 60 min |
| 84 | [Tags and smart shelves](84-tags-and-smart-shelves.md) | 75 min |
| 85 | [Library sort and group](85-library-sort-and-group.md) | 60 min |
| 86 | [Bulk actions](86-bulk-actions.md) | 75 min |
| 87 | [Search history and suggestions](87-search-history.md) | 60 min |
| 88 | [Duplicate merge](88-duplicate-merge.md) | 75 min |
| 89 | [Bookmarks and notes](89-bookmarks-and-notes.md) | 75 min |
| 90 | [Reading queue](90-reading-queue.md) | 60 min |
| 91 | [Chapter read state](91-chapter-read-state.md) | 60 min |
| 92 | [Reading goals](92-reading-goals.md) | 75 min |
| 93 | [Session timer](93-session-timer.md) | 60 min |
| 94 | [Reader prefetch](94-reader-prefetch.md) | 75 min |
| 95 | [Reader tone](95-reader-tone.md) | 45 min |
| 96 | [Keyboard map and help](96-keyboard-map.md) | 60 min |
| 97 | [Command palette](97-command-palette.md) | 75 min |
| 98 | [Download pause and retry](98-download-pause-retry.md) | 75 min |
| 99 | [Storage quota](99-storage-quota.md) | 75 min |
| 100 | [Offline conflicts](100-offline-conflicts.md) | 75 min |
| 101 | [Source priority and fallback](101-source-priority.md) | 75 min |
| 102 | [Health scheduler](102-health-scheduler.md) | 60 min |
| 103 | [HTTP cache](103-http-cache.md) | 75 min |
| 104 | [Update feed](104-update-feed.md) | 75 min |
| 105 | [Backup rotation and verified restore](105-backup-rotation.md) | 75 min |

## Before you start

You need the app from Lesson 80, a clean `go test ./...`, and a backup of your library. Make one branch for this book:

```bash
git switch -c feature-pass
```

Keep each lesson in its own commit. A feature that changes the save schema needs a migration and a test before the next feature uses it.

The lessons assume these ideas from the core course:

- a `Store` save is atomic and has a backup;
- models live in `internal/domain` and files live beside their owner;
- the UI reads state from a store or a model, not from a second copy;
- tests use a fixed clock, a fake fetcher and no live network;
- every mutation returns an error to its caller.

If one of those is shaky, re-read the lesson named at the top of the feature before you wire it.

## What you build

By the end you can:

- store and edit series metadata without losing old records;
- find, sort, group and act on many series at once;
- merge duplicates and keep one progress record;
- bookmark pages, queue series and mark chapters read;
- measure goals and reading time with a clock you can test;
- pause and resume downloads, enforce a storage limit and reconcile offline changes;
- rank sources, schedule health checks, cache HTTP responses and show new chapters;
- rotate backups and prove that a restore works.

That is **M10 Product+**. Show one feature to another person and ask them to break it. If they can, the edge case belongs in your test list, not in a later patch.

## Start

Open [Lesson 81 — Series metadata](81-series-metadata.md).
