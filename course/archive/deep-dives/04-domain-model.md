> **Archived deep dive.** This page is older background material, not part of the 80-lesson course. It assumes you already finished the course. Read it only after Lesson 80. Start at [START-HERE](../../START-HERE.md). The path is [the course map](../../CURRICULUM.md). The working reference app is [course/app](../../app/).

# Module 04 — The domain model

**Goal:** one model that describes a series, its chapters and its pages the same way whether they come from a folder, a CBZ, a PDF or a website. Every later module depends on this.

**Time:** 6–8 hours.

**Builds:** `internal/domain` with types, IDs, invariants and tests; `internal/library/scan.go` that turns a folder into `Series` + `Chapter`; a legacy import from `.mihonlib`.

---

## Repo reading

| File | Read for |
|---|---|
| `internal/library/manga.go` | one struct doing three jobs; `MangaType` inferred from a sibling file. |
| `internal/library/library.go` | two parallel slices (`Mangas`, `OnlineMangas`) with different shapes. |
| `internal/sources/core/types.go` | `Manga`/`Chapter`/`Page` as transport DTOs; note `Page.URL` and `Page.ImageURL`. |
| `internal/ui/manga_details_unified.go` | the `MangaData` union type built to paper over the split. |
| `internal/ui/library_view.go` | two item types (`mangaItem`, `onlineMangaItem`) for one concept. |

That last pair is the clearest evidence: the UI needed a union type because the model has none.

---

## 1. The bug you are fixing

In the original, `library.Manga` means all of these at once:

- a **series** ("One Piece", a folder with 100 CBZ files),
- a **chapter** (one CBZ inside that folder),
- a **book** (a single PDF added to the library root),
- a **library entry** (a row in `.mihonlib`, with no chapters),
- and a **page container** (`Pages []string`, filled at scan time).

`CreateManga` shows the confusion in eight lines: it walks the directory, breaks on the first entry, and decides the type from that entry. A folder of CBZ files becomes a "folder" manga whose `Path` is the folder, `Pages` is the images directly inside it (usually none), and the CBZ files are only discovered later by `getLocalChapters`, which re-derives chapters by looking at the directory again. Meanwhile an online series is an `OnlineManga` with no chapters at all, fetched on demand, stored in a different slice.

Consequences you can see in the running app:

- you cannot show a chapter list for a local series without re-scanning the disk;
- you cannot mark a chapter as read, because a chapter is not a thing;
- downloads have nowhere to go;
- `reader.New` takes a `Manga` and has to guess the format again.

## 2. Three entities, one shape

```
Series 1 ──── * Chapter 1 ──── * Page
   │                              │
   └── Progress (per series)      └── lazily resolved bytes
```

- **Series** — the work. Title, authors, cover, description, status, source.
- **Chapter** — an ordered unit of reading. Number, title, language, scanlator, page count, and where its pages come from.
- **Page** — a position in a chapter. Not a decoded image. A reference that can be resolved when needed.

Write exactly this. Nothing else. The UI gets what it needs through queries, not by reaching into storage.

### Identity

`SeriesID` and `ChapterID` must be stable across restarts and unique across sources. Two good schemes:

```go
// local: hash of the cleaned absolute path
func LocalSeriesID(abs string) SeriesID {
    sum := sha256.Sum256([]byte(filepath.Clean(abs)))
    return SeriesID("local:" + hex.EncodeToString(sum[:8]))
}

// remote: source plus the site's own ID
func RemoteSeriesID(sourceID, remoteID string) SeriesID {
    return SeriesID(sourceID + ":" + remoteID)
}
```

Do not use the title as an ID. Titles change, collide, and differ by punctuation. Do not use the slice index — the original's `getLocalChapters` does, implicitly, by rebuilding the list every time.

A chapter inside a series needs a stable ID too: `seriesID + "#" + chapterKey`, where `chapterKey` is the natural-sorted index or, better, the source's chapter ID when it has one. For local folders, use the relative path — it survives sorting changes.

**Rename handling:** store both the ID and the path. If the path disappears and a new path appears with the same title, offer to relink; do not silently drop the entry. The original's `Load` deletes entries whose directory is missing, which loses progress on a moved folder.

### Local and remote are the same type

`Origin` and `Series` live in module 03. `Series` carries `Origin` and `SourceID`: remote series set `SourceID`, local series leave it empty.

Every screen branches on `Origin` at most once, and only to choose an action ("open folder" vs "refresh chapters"). If you find yourself writing `if localManga != nil ... else ...` in three places, you have rebuilt `MangaData`.

### Chapters: keep the string, sort by number

Real chapter lists look like this:

```
0, 1, 2, 10, 10.5, 11, 12.5.1, Extra, Oneshot
```

The original parses with `fmt.Sscanf("%f")` and silently returns 0 on failure, so "Extra" and "0" and "Chapter 0" all sort together. Keep the raw string for display and a separate sort key:

Add these fields to module 03's `Chapter`: `Number string` (what the source said: `"10.5"`, `"Extra"`), `SortKey float64` (parsed; `-1` when unparsable so those sort first), and `Volume string` (`"1"`, `"1.5"`, `""`).

Natural sort the strings first, then break ties by `SortKey`, then by title. Write the comparator once and test it with real data from both sources.

```go
package domain

func ParseChapterNumber(s string) float64 {
    f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
    if err != nil {
        return -1 // "Extra", "Oneshot": sort before numbered chapters
    }
    return f
}
```

### Pages: references, not bytes

```go
package domain

type PageRef struct {
    Index   int
    URL     string  // remote
    Path    string  // local, inside an archive or a folder
    Width   int     // 0 if unknown
    Height  int
}
```

Do not put `image.Image` in the domain. Do not put `fyne.Resource`. A page is *where the bytes are*, not the bytes. The reader resolves `PageRef` → decoded image through a `PageSource`, which is where caching, prefetching and PDF rendering live (module 10).

The original's `Page` has `URL` and `ImageURL` always set to the same string (F-44). One field.

### Progress belongs to the series

```go
type Progress struct {
    SeriesID  SeriesID
    ChapterID ChapterID
    Page      int
    Total     int
    Finished  bool
    UpdatedAt time.Time
}
```

Store the chapter, not just the page, because "continue reading" must reopen the right chapter. Update it on page change, debounced (once per second is plenty). If you only store it on close, a crash loses your place — and crashes are exactly when you need it.

Do not put `Progress` inside `Series` in the file format. It changes constantly; the library index should not be rewritten on every page turn. Separate file or separate section with its own save path (module 05).

## 3. Invariants, and where to enforce them

```go
func (s Series) Validate() error {
    if strings.TrimSpace(s.Title) == "" { return errors.New("series: empty title") }
    if s.Origin == OriginRemote && s.SourceID == "" { return errors.New("series: remote without source") }
    if s.Origin == OriginLocal && s.ID == "" { return errors.New("series: local without id") }
    return nil
}

func (c Chapter) Validate() error {
    if c.SeriesID == "" { return errors.New("chapter: missing series") }
    if c.PageCount < 0 { return errors.New("chapter: negative page count") }
    return nil
}
```

Enforce at the boundary: scan builds a `Series`, validates, then stores. Do not sprinkle `if title == ""` through the UI. One validator, one error type, one place that calls it.

## 4. The scan: folder to model

This is the function the original does not have (F-06). It replaces `CreateManga`, `getLocalChapters`, `findImageFiles` and the three places that decide a file type.

**Signature:** `ScanSeries(root string) (domain.Series, []domain.Chapter, error)`. It scans one directory that represents one series.

Rules:

1. Read `root` once. Sort entries with natural order.
2. If an entry is a directory containing images → it is one chapter (volume folders with subfolders are the exception; see below).
3. If an entry is `.cbz`, `.zip` or `.pdf` → one chapter each.
4. If `root` itself is a CBZ/PDF → one series with one chapter.
5. A `cover.png`/`cover.jpg` in `root` is the series cover.
6. Record where each chapter's pages live. Do **not** count pages here: that is the format layer's job (module 06). A cheap count is tempting, but it makes the scanner depend on every format.
7. Do not decode images during the scan. Do not extract archives.

Subfolder case: a folder like `Series/Volume 1/Chapter 1/01.png` should not become 40 chapters. Detect one level of nesting, and if the child folders contain only images, treat the parent as a chapter. Document the rule; do not guess silently.

**Exercise 4.1** — Implement `ScanSeries` with these rules, plus tests using `t.TempDir()` and generated fixture folders: a flat image folder, a CBZ-per-chapter folder, a PDF, a nested volume layout, and an empty folder. Assert chapter order and which entries became chapters; page counts arrive in module 06.

## 5. Merging local and remote

One series can exist twice: once downloaded, once from a source. Decide a policy now.

Recommended: **do not merge automatically.** Keep them as separate entries, and offer "attach download" on the remote series. Automatic merging by title produces false positives ("Berserk" vs "Berserk (2016)"). If you do merge, merge by `(sourceID, remoteID)` stored on the local series at download time — that is exact.

Store the link explicitly:

Add `DownloadOf SeriesID` to module 03's `Series`: it is set on a local series that mirrors a remote one.

The original has no such concept, which is why downloads could not exist.

## 6. Migrating the old library

You have (or the user has) a `.mihonlib` with `mangas` and `online_mangas`. Write an importer. It is the best test of your model, and it is 100 lines.

**Signature:** `ImportLegacy(path string) ([]domain.Series, []domain.Chapter, error)`.

Map:

| Legacy | New |
|---|---|
| `Mangas[i].Name` | `Series.Title`, `OriginLocal` |
| `Mangas[i].Path` (folder) | scan for chapters; cover from `CoverImage` |
| `Mangas[i].Path` (`.cbz`/`.pdf`) | one `Chapter` |
| `Mangas[i].Pages` | ignore; recompute |
| `OnlineMangas[i]` | `Series{Origin: OriginRemote, ID: source+":"+ID}` |
| `OnlineMangas[i].AddedAt` | `Series.AddedAt` |

Report skipped entries and why. Never write to the original file.

**Exercise 4.2** — Write the importer and a test with a hand-written legacy JSON file containing one folder series, one CBZ, one PDF and two online series. Assert you get 4 series, correct origins, and no panics.

## 7. What to leave out of the domain

- Fyne types. No exceptions.
- HTTP clients or URLs used for requests. `PageRef.URL` is data, not a client.
- File handles. The scan closes what it opens.
- Logging. Domain code returns errors; the caller logs.
- `time.Now()` inside methods. Pass a `now func() time.Time` where time matters, so tests are deterministic.

---

## Checkpoint

- [ ] `domain.Series`, `domain.Chapter`, `domain.PageRef`, `domain.Progress` exist with `Validate`.
- [ ] IDs are stable and documented: local by hashed path, remote by source + remote ID.
- [ ] `ScanSeries` handles a folder of images, a folder of CBZs, a single CBZ, a PDF, and one nesting level. It extracts nothing.
- [ ] Chapter ordering is natural, with a tie-break rule you can state.
- [ ] `go test -race ./internal/domain/... ./internal/library/...` passes.
- [ ] Legacy import works on a real `.mihonlib` and reports skips.
- [ ] `docs/adr/0004-identity.md` records the ID scheme and why titles are not IDs.

## Pitfalls

- **Modelling for the UI.** If a field exists only to label a widget, derive it in the UI.
- **Modelling for the file format.** Domain types are not storage types. Map between them in module 05.
- **Making `Chapter` embed `Series`.** It duplicates data and invites inconsistency. Keep IDs.
- **One `Item` interface for both series and chapters.** Go interfaces describe behaviour, not "anything with a title".
- **Storing `image.Image`.** Memory, encoding and cache concerns leak into the model.

## Resources

- Eric Evans, *Domain-Driven Design*, chapters 1–5 (entities, value objects, invariants). Read the short version, not the whole book.
- Martin Fowler, "Anemic Domain Model" — know the argument, then ignore the hype: this app's domain is data plus validation, and that is fine.
- Your own fixtures: collect ten real folder layouts from comics you own and make the scanner handle all ten.
