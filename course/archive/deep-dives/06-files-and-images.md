> **Archived deep dive.** This page is older background material, not part of the 80-lesson course. It assumes you already finished the course. Read it only after Lesson 80. Start at [START-HERE](../../START-HERE.md). The path is [the course map](../../CURRICULUM.md). The working reference app is [course/app](../../app/).

# Module 06 — Files, archives, images and PDFs

**Goal:** open every common manga format lazily, safely and without copying gigabytes to `/tmp`. Build M1: a real library that shows covers and opens books.

**Time:** 8–10 hours.

**Builds:** `internal/formats` (format detection + page providers for folder, ZIP/CBZ, PDF), `internal/thumbs` (cover extraction and cache), and the library grid wired to the reader.

---

## Repo reading

| File | Read for |
|---|---|
| `pkg/archive/archive.go` | extract-everything, temp dirs, two formats, no limits. |
| `pkg/image/image.go` | a second copy of the same extraction, with a different sort rule. |
| `internal/library/manga.go:CreateManga` | type detection by looking at one sibling file. |
| `internal/ui/add_manga_form.go` | accepts `.epub` in the validator, but nothing can open EPUB. |
| `internal/reader/reader.go` | extension-based branching, PDF page count by byte counting. |

---

## 1. Know the formats

| Format | Reality | What you must handle |
|---|---|---|
| Folder of images | `Series/ch01/001.png` | natural sort, nesting rule, ignored junk (`.DS_Store`, `Thumbs.db`, `__MACOSX`) |
| `.cbz` / `.zip` | ZIP, one image per entry | stream entries; never extract; ignore directories and junk |
| `.cbr` / `.rar` | RAR | optional; needs `nwaples/rardecode`; extraction only (no random access) |
| `.cb7` | 7z | optional; needs a 7z library |
| `.pdf` | page objects, often one image per page | count pages, get one page as an image |
| `.epub` | ZIP + XHTML + OPF spine | **not** a comic format. Reject it, or implement it properly. Do not accept it in a file picker and fail later. |
| `.avif` / `.webp` | image codecs | `golang.org/x/image/webp`; AVIF needs a third-party decoder |

Decide your support matrix now, write it in the README, and make the picker match it. The original lists `.epub` and cannot open it (part of F-47): a validator that accepts what the reader cannot read is a bug, not a feature flag.

## 2. Streaming beats extracting

`archiver.Unarchive` writes every entry to disk, then walks the directory, then sorts. For a 300 MB CBZ, opening the first page costs 300 MB of writes and a lot of time. It also trusts entry names, and `mholt/archiver/v3` carries unfixed traversal CVEs (F-46).

`archive/zip` gives you random access with no writes:

```go
type Kind int

const (
    KindUnknown Kind = iota
    KindFolder
    KindCBZ
    KindPDF
    KindRAR
    KindImage
)

func isJunk(name string) bool {
    base := strings.ToLower(filepath.Base(name))
    return strings.HasPrefix(base, ".") || base == "thumbs.db" || base == "comicinfo.xml"
}

func isImageName(name string) bool {
    switch strings.ToLower(filepath.Ext(name)) {
    case ".jpg", ".jpeg", ".png", ".webp", ".gif", ".bmp", ".avif":
        return true
    }
    return false
}

func imageKind(head []byte) Kind {
    switch {
    case bytes.HasPrefix(head, []byte("\x89PNG\r\n\x1a\n")):
        return KindImage
    case bytes.HasPrefix(head, []byte{0xff, 0xd8, 0xff}):
        return KindImage
    case bytes.HasPrefix(head, []byte("GIF8")):
        return KindImage
    }
    return KindUnknown
}

func sniffZip(path string) (Kind, error) {
    r, err := zip.OpenReader(path)
    if err != nil { return KindUnknown, err }
    defer r.Close()
    for _, f := range r.File {
        if f.Name == "mimetype" || strings.HasSuffix(strings.ToLower(f.Name), ".opf") {
            return KindUnknown, errs.ErrUnsupported // EPUB, not a comic archive
        }
        if isImageName(f.Name) { return KindCBZ, nil }
    }
    return KindUnknown, errs.ErrUnsupported
}
```

```go
type zipPages struct {
    r     *zip.ReadCloser
    files []*zip.File   // images only, natural sorted
}

func openZip(path string) (*zipPages, error) {
    r, err := zip.OpenReader(path)
    if err != nil { return nil, fmt.Errorf("open zip %q: %w", path, err) }
    var imgs []*zip.File
    for _, f := range r.File {
        if f.FileInfo().IsDir() { continue }
        if isJunk(f.Name) { continue }
        if !isImageName(f.Name) { continue }
        imgs = append(imgs, f)
    }
    slices.SortFunc(imgs, func(a, b *zip.File) int { return natural.Compare(a.Name, b.Name) })
    return &zipPages{r: r, files: imgs}, nil
}

func (z *zipPages) Count() int { return len(z.files) }

func (z *zipPages) Page(_ context.Context, i int) (image.Image, error) {
    if i < 0 || i >= len(z.files) { return nil, errs.ErrNotFound }
    rc, err := z.files[i].Open()
    if err != nil { return nil, err }
    defer rc.Close()
    img, _, err := image.Decode(bufio.NewReader(rc))
    return img, err
}

func (z *zipPages) Close() error { return z.r.Close() }
```

Benefits: instant open, no temp files, no traversal risk, one `Close` (F-16). Cost: the ZIP must stay open while reading, and RAR cannot do this. That is fine — RAR is optional and can extract into the managed cache dir.

**Do not** keep decoded images in the provider. Decode on demand; the reader caches a window of pages (module 10).

## 3. Format detection you can defend

Never rely on the extension alone (F-21). Three layers:

```go
func Detect(path string) (Kind, error) {
    f, err := os.Open(path); if err != nil { return KindUnknown, err }
    defer f.Close()
    head := make([]byte, 512)
    n, _ := io.ReadFull(f, head)
    head = head[:n]

    switch {
    case bytes.HasPrefix(head, []byte("%PDF-")): return KindPDF, nil
    case bytes.HasPrefix(head, []byte("PK\x03\x04")):
        // ZIP could be CBZ, EPUB or something else: look for mimetype/epub or an image count
        return sniffZip(path)
    case bytes.HasPrefix(head, []byte("Rar!\x1a\x07")): return KindRAR, nil
    }
    if k := imageKind(head); k != KindUnknown { return k, nil }
    return KindUnknown, errs.ErrUnsupported
}
```

Then normalise the extension for the decision about *presentation*, not for *parsing*. A `.zip` full of PNGs is a CBZ; an EPUB starts with `PK` too, so check `mimetype` first.

Return a `Kind` and a `PageSource` from one factory:

**Signature:** `Open(ctx context.Context, path string) (PageSource, error)`.

`Kind` drives icons and labels. `PageSource` drives reading. Both come from the same place, so they cannot disagree (F-15).

## 4. PDF: decide the licence before the code

The original renders every page of a PDF to a PNG at 1600 px on open, using `unipdf`. Three problems: the licence (F-45); the library needs a licence key that the repo never sets, so as shipped PDF calls error or return watermarked pages; and all the work happens up front.

Licence options, honestly stated:

| Choice | Licence | Rendering | Cost |
|---|---|---|---|
| `unipdf` (current) | AGPL-3.0 **or** commercial | yes, pure Go | publish your source, or pay per developer |
| PDFium binding | BSD-3 (the binding); PDFium itself BSD-3 | yes, via CGO | build complexity, binary per platform |
| MuPDF binding (`go-fitz`) | AGPL-3.0 | yes, fast | same copyleft problem as unipdf |
| `pdfcpu` | Apache-2.0 | **no page rasteriser** | cannot render to an image |

Recommendation for a manga reader: **most manga PDFs are one embedded image per page.** Extract embedded images with `pdfcpu` first. It is permissive, pure Go, and lossless — you get the original scan, not a re-render. Fall back to a rasteriser only for vector or mixed PDFs, and make that a pluggable `Rasteriser` port so the licence decision is confined to one file.

```go
package pdf

type Rasteriser interface {
    PageCount(ctx context.Context, path string) (int, error)
    Render(ctx context.Context, path string, page int, width int) (image.Image, error)
    Close() error
}
```

Two implementations: `embedded` (pdfcpu image extraction) and `raster` (unipdf or PDFium, chosen by build tag). A `nullRasteriser` returns `errs.ErrUnsupported` so the app builds and runs without the heavy dependency:

```go
//go:build pdf_unipdf
```

That is how you ship a permissive build by default and a full build for users who accept AGPL.

Page count: never count bytes (F-20). Use the parser. Cache the count per `(path, size, mtime)` so opening a 400-page PDF is not repeated work.

Rendering: render on demand at display width, save to `Cache/pdf/<hash>-<page>-<width>.png`, and cap the number of cached pages. Render ahead by one page in a goroutine, not the whole book.

## 5. Images, decoded once and small

Decode rules:

- `image.DecodeConfig` first. Reject images over a pixel budget (say 80 megapixels) before allocating. A malicious 30,000×30,000 PNG is a memory bomb.
- Decode at full size only for the page you display at full screen; for thumbnails, decode then resize immediately and drop the original.
- Resize with `golang.org/x/image/draw`:

```go
dst := image.NewRGBA(image.Rect(0, 0, w, h))
draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Over, nil)
```

- Keep an LRU capped by **bytes**, not entries. `runtime.MemStats` in a test tells you the right cap.
- Cache keys include the file's size and modification time; otherwise replacing a chapter shows the old thumbnail.

Register decoders explicitly in one file so the supported set is obvious:

```go
import (
    _ "image/gif"
    _ "image/jpeg"
    _ "image/png"
    _ "golang.org/x/image/webp"
)
```

## 6. Covers

Priority order for a series cover:

1. `cover.png` / `cover.jpg` / `cover.webp` in the series folder (explicit, user-controlled).
2. First page of the first chapter (in natural order), downscaled.
3. Generated placeholder with the series initials and a deterministic colour from the title hash — not the same grey icon for every series (F-32).

Do the work once, store a thumbnail in the cache:

```
Cache/thumbs/<seriesID-hash>-<width>.jpg
```

A JPEG at quality 80 for a 320 px thumbnail is ~15 KB. 1,000 series is 15 MB. Acceptable. PNG is 5–10× bigger for photos.

**Exercise 6.1** — Implement `cover.For(ctx, series, width) (image.Image, error)` with this priority, a pixel-budget guard, and a disk cache keyed by mtime. Test with a folder that has no cover, a folder with a cover, and a CBZ whose first entry is `__MACOSX/._001.jpg` (junk that must be ignored).

## 7. Safety limits

Write them down and enforce them in one place:

| Limit | Suggested value | Why |
|---|---|---|
| Max entries per archive | 10,000 | zip bomb |
| Max uncompressed size | 4 GiB | zip bomb |
| Max compression ratio | 200:1 | zip bomb |
| Max single entry | 512 MiB | memory bomb |
| Max image pixels | 80 MP | memory bomb |
| Max path length in entry | 1,024 | weird archives |
| Symlinks in folder scans | not followed | loops, escaping the library |
| Junk entries | skipped by name | `__MACOSX`, `.DS_Store`, `Thumbs.db`, `._*` |

Streaming removes zip-slip entirely, because you never write the entries. If you extract anything (RAR, PDF page cache), validate with `filepath.IsLocal` (Go 1.20+) or check that `filepath.Clean(root+"/"+name)` still has `root` as a prefix.

**Exercise 6.2** — Write `safezip.Check(f *zip.File) error` and a test with a crafted archive containing `../../evil.txt`, a symlink entry that points outside the root, a 1 GB entry header, and 20,000 entries. All four must be rejected before any data is read.

## 8. Natural order, one implementation

Module 01 built `natural.Compare`. Use it for:

- pages inside an archive (by name),
- pages in a folder (by name),
- chapter files in a series folder (by name),
- chapters from a source (by number, then title).

The original uses `sort.Strings` in three places, which puts `page10` before `page2`. Fix it once, use it everywhere.

**Exercise 6.3** — Test natural order against real filenames: `001.jpg`, `1.jpg`, `01.jpg`, `page 2.jpg`, `p10.png`, `10.png`, `Chapter 2/01.jpg`. Write down the expected order in the test table before you run it.

## 9. Page providers, side by side

Use the three-method `PageSource` you defined in module 01 (`Count`, `Page(ctx, i)`, `Close`). It has exactly one definition in this course; this module implements it four times. Put the interface in `internal/page`, the implementations and `Open` in `internal/formats`: `formats` imports `page`, the reader imports `page`, and neither imports the other, so there is no cycle.

| Implementation | Count | Page | Close |
|---|---|---|---|
| `folderSource` | image files found at scan time | decode file (with pixel guard) | no-op |
| `zipSource` | filtered, sorted entries | `f.Open` + decode | close archive |
| `pdfSource` | parser page count (cached) | extract embedded image, else rasterise | close parser |
| `rarSource` (optional) | extracted files | decode file | remove temp dir |

The reader takes a `PageSource`. It does not know about formats. That is the whole module in one sentence.

---

## Checkpoint — M1

- [ ] `formats.Open` detects folder, ZIP/CBZ and PDF by content, with extension as a fallback.
- [ ] Opening a 300 MB CBZ shows page 1 in under 200 ms and writes nothing to `/tmp`.
- [ ] No page is decoded during a library scan.
- [ ] Covers follow the priority rule and land in the cache; a 1,000-series scan does not exceed 200 MB RSS.
- [ ] Archive limits, image pixel limits and nesting rules are implemented and tested.
- [ ] `.epub` is either fully supported or rejected by the file picker — no middle state.
- [ ] PDF builds and runs without the AGPL dependency; the rasteriser is behind a build tag.
- [ ] A corrupt ZIP and a truncated PDF produce a clear error, not a panic.
- [ ] `git tag m1`.

## Pitfalls

- **Extracting because it is easy.** Streaming is less code and more correct.
- **Sorting with `sort.Strings`.** Numeric suffixes break. Always natural.
- **Decoding during scan.** You will scan 1,000 series and wait a minute.
- **Caching by path only.** File replaced, stale thumbnail forever.
- **Treating PDF as one thing.** Embedded-image PDFs and vector PDFs need different paths.
- **Shipping the AGPL dependency by accident.** Check `go list -m all` before every release.

## Resources

- `go doc archive/zip`, `go doc image`, `go doc image/draw`, `go doc golang.org/x/image/draw`.
- `pdfcpu` docs — `extract` and `images` subcommands, API examples.
- The CBZ spec, informal: "a ZIP with images, sorted by name". Read comic file naming discussions; real archives are messy.
- `go doc path/filepath.IsLocal` and `os.Root` (Go 1.24) for path confinement.
