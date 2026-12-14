> **Archived deep dive.** This page is older background material, not part of the 80-lesson course. It assumes you already finished the course. Read it only after Lesson 80. Start at [START-HERE](../../START-HERE.md). The path is [the course map](../../CURRICULUM.md). The working reference app is [course/app](../../app/).

# Module 11 — Features that make it better than the original

**Goal:** add the four features that turn a viewer into a reader people use daily: downloads and offline reading, progress and history, library updates, and a real series workflow. Build M4 and M5.

**Time:** 10–14 hours.

**Builds:** `internal/downloads` (queue + storage), `internal/history`, `internal/updates`, and the screens for each.

---

## Repo reading

| File | Read for |
|---|---|
| `internal/ui/library_view.go:downloadChapter` | a fake download: `time.Sleep(2s)` then "Download Complete". |
| `internal/ui/history_view.go` | one label: "History MihonGo - To be implemented". |
| `internal/library/library.go` | `OnlineMangas` with no chapters, no progress, no download link. |
| `internal/ui/manga_details_unified.go:openOnlineChapter` | "Online chapter reader will be implemented soon!" |

The original names these features and does not build them. That is the gap this module closes.

---

## 1. Choose deliberately

You cannot build everything. Rank by (user value × how much it shows off your architecture) ÷ effort.

| Feature | Value | Effort | Do it? |
|---|---|---|---|
| Reading progress + continue reading | very high | low | **yes, first** |
| Downloads + offline reading | very high | high | **yes, second** |
| History | medium | low | yes (falls out of progress) |
| Library updates (new chapters) | high | medium | yes |
| Series screen actions (read/unread/download) | high | low | yes (module 09) |
| Smart shelves / tags | medium | medium | later |
| Backup/export | medium | low | yes (one JSON file) |
| Stats (pages read) | low | low | optional |
| Cloud sync / accounts | low for now | very high | **no** |
| Extension system for third-party sources | medium | very high | **no** (until v2) |
| Torrent/magnet support | none | high | **never** |

Put this table in `docs/BACKLOG.md` with dates. A written "no" is as valuable as a "yes".

## 2. Progress and continue reading

You designed `Progress` in module 04 and saved it in module 05. Now use it.

**Data:** `domain.Progress` from module 04 — series, chapter, page, total, finished, updated. Save it through `Repository.PutProgress`; do not define a second progress struct here.

**Rules:**

- Update on page change, debounced 1 s; flush on close and on chapter change.
- `Finished` when `Page == Total-1`, or when the user reaches the end. Do not mark finished on open.
- "Continue reading" = the most recently updated unfinished progress, up to 10 entries, ordered by `UpdatedAt`.
- Marking a chapter read sets `Progress` to finished for that chapter without opening it.
- Deleting a series deletes its progress. Deleting a chapter clears progress that points at it.

**UI:**

- Library: a "Continue" row at the top, and a thin progress bar on tiles.
- Series screen: read checkmark per chapter, "Read" button jumps to progress.
- Sidebar: History screen listing recent progress with series, chapter, page, time, and a resume action.

**Test:** a fake clock, three series, simulate reads, assert continue-reading order and that finishing one chapter does not mark the series finished.

## 3. Downloads and offline reading

This is the biggest feature and the best test of your model. Design it before you code it.

### Storage layout

```
<downloads>/<sourceID>/<seriesID>/<chapterID>/
    chapter.json          metadata: title, number, page count, source URL, downloadedAt
    001.jpg               pages, natural-sorted, zero-padded
    002.jpg
    ...
```

Why flat files, not a CBZ? You can inspect, resume, and delete one page. Packing to CBZ at the end is a nice extra (`KeepOriginal` setting decides). Zero-padded names keep natural sort simple and consistent with module 06.

`chapter.json` lets you rebuild the library index without re-fetching metadata, and lets a download survive an index reset.

### The queue

```go
type Job struct {
    SeriesID  domain.SeriesID
    Chapter   domain.Chapter
    SourceID  string
    Pages     []domain.PageRef
    State     JobState // queued | running | paused | failed | done
    Done      int
    Err       error
}

type Manager struct {
    jobs     chan Job
    workers  int
    store    Store          // persists queue state
    client   PageFetcher
    progress func(Job)      // called on the UI thread via fyne.Do
}
```

Requirements:

- **Concurrency limit** (default 3): a semaphore or N workers, per-host limiter from module 07.
- **Resume**: before fetching page `i`, check if the file exists and is non-empty with the right size. Skip it. A killed download resumes where it stopped.
- **Verify**: the page count in `chapter.json` must equal the files on disk. If not, the download is incomplete and stays resumable.
- **Atomic per page**: write `.part`, `Sync`, rename.
- **Cancel**: per job and global, context-based; partial files stay for resume.
- **Retry**: 3 attempts per page with backoff; then fail the job with the first error, keeping the partial.
- **UI**: a Downloads screen with active/queued/done/failed, progress bars, pause/resume/cancel, and "clear completed". A badge in the sidebar with the active count.
- **Offline**: when a chapter is downloaded, the reader opens the local copy. `PageSource` selection: prefer local when complete, remote otherwise. One function:

**Signature:** `func (d *Downloads) PageSource(ch domain.Chapter) (PageSource, bool, error)`.

- **Disk space**: check free space before starting (a 300-page chapter at 400 KB ≈ 120 MB). Fail early with a clear message.
- **Delete**: remove the directory, update the index, keep progress if the user wants (or clear it — decide and document).

**Exercise 11.1** — Build the queue with a fake `PageFetcher` (an `httptest.Server` that serves generated images, or a function). Test: 3 workers never exceed 3 concurrent requests; a failure on page 5 keeps pages 1–4 and retries; resume after "crash" (new manager instance) fetches only the missing pages; `PageSource` prefers local.

### Offline verification

Test it the honest way: start a download, finish it, then stop the HTTP server (or set the client to a black hole), open the chapter, and read all pages. If that works, offline works. Do it manually before you claim the feature.

## 4. Library updates

The original has no concept of a series having new chapters.

Design:

- Per remote series, store `LastCheckedAt` and `KnownChapterCount` (or the highest chapter sort key).
- "Update library" runs a bounded job over remote series: fetch chapters, compare, insert new ones, set `UnreadCount`.
- Frequency: on start (if enabled, with a 24 h throttle), on demand from a toolbar button, and on series open (cheap, one request).
- UI: a "new" badge on tiles, a count in the sidebar, a filter "Has new chapters".
- Never auto-download new chapters without an explicit setting.
- Respect rate limits: 2 concurrent, sequential per host, and stop on 429.

**Exercise 11.2** — Implement `CheckSeries(ctx, id)` returning `{New int, Latest Chapter}`. Store the result. Write a test with a fake source that returns one extra chapter the second time.

## 5. Backup and import/export

One file, one button, no server:

```json
{
  "format": "yomu-backup",
  "version": 1,
  "exportedAt": "2026-12-13T10:00:00Z",
  "series": [...],
  "chapters": [...],
  "progress": [...],
  "config": {...}
}
```

- Export omits file paths that are machine-specific? No — keep them, but mark them. On import, offer "relink library folder".
- Import merges by ID: existing series keep their progress; new ones are added; conflicts reported.
- Do not export cover images; they regenerate.
- A `.yomu` extension (zip of JSON) is nicer but a plain `.json` is enough. Choose, document.

**Exercise 11.3** — Round-trip test: export → wipe temp dirs → import → assert series, chapters and progress are identical. Include a series with a chapter in progress and one finished.

## 6. The series workflow, end to end

Putting modules 09–11 together, the loop a user actually performs:

```
Search "berserk"  →  open series  →  add to library
      →  chapters load  →  tap chapter 1  →  read 3 pages
      →  close  →  library shows progress  →  continue reading
      →  download chapters 1–10  →  go offline  →  read
      →  back online  →  update library  →  "3 new" badge  →  read new
```

Write this as an end-to-end checklist in `notes/e2e.md` and walk it manually after every module from now on. It is your release test.

## 7. Features to refuse

Say no on purpose, and write why:

- **Accounts and cloud sync.** Needs a server, auth, encryption and a privacy policy. Not this project.
- **A plugin system.** Fyne + Go plugins are a platform nightmare (CGO, versions, security). Configurable sources compiled in are enough.
- **Scraping sites without an API.** Brittle and legally risky.
- **A built-in store or torrent client.** Out of scope, and a support burden.
- **An auto-updater that runs code from the network.** Sign your releases (module 13) and let the OS handle updates.

---

## Checkpoint — M4 and M5

- [ ] Progress saves debounced, resumes at the right page, survives a kill.
- [ ] Continue-reading row works and is ordered by recency.
- [ ] History screen lists recent reads with a resume action.
- [ ] Downloads: queue, 3 workers, per-page atomic write, resume, cancel, retry, progress UI.
- [ ] A downloaded chapter reads with the network unavailable — verified by hand.
- [ ] Deleting a download removes files and updates the UI.
- [ ] Library update finds new chapters, badges them, and respects rate limits.
- [ ] Export/import round-trips series, chapters and progress.
- [ ] The end-to-end checklist in `notes/e2e.md` passes.
- [ ] `docs/BACKLOG.md` lists what you refused and why.
- [ ] `git tag m5`.

## Pitfalls

- **Downloading into the library folder.** It mixes user content with app state, and deletion becomes dangerous. Use the downloads dir, link by ID.
- **Saving the queue only in memory.** A crash loses every download. Persist the queue (small JSON) and resume.
- **One goroutine per page.** 300 pages = 300 requests, a rate-limit ban, and no cancellation. Workers.
- **Marking finished on open.** Users lose their place by accident.
- **Blocking the UI while deleting a large folder.** Do it on a worker and show progress.
- **Building the UI before the queue works.** Test the queue headless first.

## Resources

- `golang.org/x/sync/semaphore` and `errgroup` for concurrency limits.
- `os.File.Sync`, `os.Rename` — re-read module 05 before writing page files.
- The download managers in mature readers (Mihon, Komga) for UI patterns, not code.
- `go doc context.WithCancelCause` — useful for "why did this job fail".
