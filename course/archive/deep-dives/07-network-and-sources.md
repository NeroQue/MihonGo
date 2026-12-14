> **Archived deep dive.** This page is older background material, not part of the 80-lesson course. It assumes you already finished the course. Read it only after Lesson 80. Start at [START-HERE](../../START-HERE.md). The path is [the course map](../../CURRICULUM.md). The working reference app is [course/app](../../app/).

# Module 07 — Network, sources and other people's APIs

**Goal:** talk to the outside world politely, robustly and behind one interface. Build M3: search two sources, list chapters, read pages, without a single duplicated HTTP client.

**Time:** 8–10 hours.

**Builds:** `internal/httpclient` (retry, rate limit, errors), `internal/sources` (registry + `Source` with contexts), `internal/sources/mangadex`, `internal/sources/comick`, and fixture-based tests.

---

## Repo reading

| File | Read for |
|---|---|
| `internal/sources/core/types.go` | the interface to keep; the DTOs to replace. |
| `internal/sources/manager.go` | the map registry and its ordering bug. |
| `internal/sources/mangadex/*.go` | pagination TODO, UUID authors, cover URL construction. |
| `internal/sources/comick/*.go` | duplicated client, fake browser headers. |
| `internal/ui/search_view.go` | the caller: no context, no cancel, channel leak. |

---

## 1. The interface, once more, with contexts

```go
package sources

type Source interface {
    Info() domain.SourceInfo
    Search(ctx context.Context, query string, page int) (domain.Page[domain.Series], error)
    Series(ctx context.Context, id domain.SeriesID) (domain.Series, error)
    Chapters(ctx context.Context, id domain.SeriesID) (domain.Page[domain.Chapter], error)
    Pages(ctx context.Context, ch domain.Chapter) ([]domain.PageRef, error)
}

// domain.Page[T] and domain.SourceInfo live in the domain package (module 03).
// One page per call keeps every source paginated and lets the caller report progress.
```

Two changes from the original: `ctx` everywhere, and pagination in the signature. The original's `GetChapters` cannot express "there are 300 chapters, here are the first 100" (F-41). Once pagination is part of the contract, every source has to think about it.

`SourceInfo` is data, so the UI can render the source list without holding live clients (module 03).

## 2. One HTTP client, not two

Both original clients implement `doRequest`, header setting, status checks, JSON decode and logging. They differ in headers. That is one implementation with a config, not two packages.

```go
package httpclient

import (
    "context"
    "log/slog"
    "net/http"
    "time"
)

type Option func(*Client)

type Client struct {
    hc      *http.Client
    ua      string
    limiter interface{ Wait(context.Context) error } // x/time/rate's Limiter satisfies this
    retries int
    log     *slog.Logger
}

func New(opts ...Option) *Client {
    c := &Client{
        hc:      &http.Client{Timeout: 30 * time.Second},
        ua:      "Yomu/dev (+https://github.com/you/yomu)",
        retries: 3,
        log:     slog.Default(),
    }
    for _, opt := range opts { opt(c) }
    return c
}

func (c *Client) backoff(ctx context.Context, attempt int, wait time.Duration) {
    if wait <= 0 { wait = time.Duration(1<<attempt) * 200 * time.Millisecond }
    select {
    case <-time.After(wait):
    case <-ctx.Done():
    }
}
```

`New` builds the client. `GetJSON` is the one method every source calls; its full body is in section 4.

Implement:

- **Timeout** per request (`context.WithTimeout`), not only on the `http.Client`, so per-call budgets work.
- **Retries** on `429`, `500`, `502`, `503`, `504`, and on network errors that are not context cancellations. 3 attempts, exponential backoff with jitter: `base * 2^n` plus random 0–250 ms. Honour `Retry-After` when present.
- **Rate limit**: a token bucket per host. MangaDex documents roughly 5 requests/second; Comick is stricter. Default to 2/s per host and make it configurable. One burst of page requests should never produce a 429.
- **Body limits**: `io.LimitReader` at, say, 8 MiB for JSON and 32 MiB for images. Do not let a bad response exhaust memory.
- **Structured errors**: `HTTPError{Status, URL, Body}` with the body truncated to 4 KiB. Never log a full HTML page.
- **User-Agent**: `Yomu/1.2.3 (+https://github.com/you/yomu)`. Identify yourself. Do not impersonate a browser (F-43).
- **`Accept`**: `application/json`. Let Go handle gzip; do not set `Accept-Encoding` manually unless you also decompress manually.
- **Decode**: `json.NewDecoder(io.LimitReader(...))`, and check for trailing data (`dec.More()`) so a truncated response is an error.

```go
func (c *Client) GetJSON(ctx context.Context, raw string, q url.Values, out any) error {
    u, err := url.Parse(raw)
    if err != nil { return fmt.Errorf("parse url: %w", err) }
    u.RawQuery = q.Encode()
    for attempt := 0; ; attempt++ {
        req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
        if err != nil { return err }
        req.Header.Set("User-Agent", c.ua)
        req.Header.Set("Accept", "application/json")
        if err := c.limiter.Wait(ctx); err != nil { return err }
        resp, err := c.hc.Do(req)
        if err != nil {
            if ctx.Err() != nil { return ctx.Err() }
            if attempt < c.retries { c.backoff(ctx, attempt, 0); continue }
            return fmt.Errorf("GET %s: %w", u.Redacted(), err)
        }
        body := io.LimitReader(resp.Body, 8<<20)
        if resp.StatusCode == http.StatusOK {
            if err := json.NewDecoder(body).Decode(out); err != nil {
                resp.Body.Close()
                return fmt.Errorf("decode %s: %w", u.Redacted(), err)
            }
            resp.Body.Close()
            return nil
        }
        snippet, _ := io.ReadAll(body)
        resp.Body.Close()
        if retryable(resp.StatusCode) && attempt < c.retries {
            c.backoff(ctx, attempt, retryAfter(resp))
            continue
        }
        return &HTTPError{Status: resp.StatusCode, URL: u.Redacted(), Body: string(snippet)}
    }
}
```

```go
func retryable(status int) bool {
    switch status {
    case http.StatusTooManyRequests, http.StatusInternalServerError,
        http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
        return true
    }
    return false
}

func retryAfter(resp *http.Response) time.Duration {
    if s := resp.Header.Get("Retry-After"); s != "" {
        if n, err := strconv.Atoi(s); err == nil { return time.Duration(n) * time.Second }
    }
    return 0
}

type HTTPError struct {
    Status int
    URL    string
    Body   string // truncated to 4 KiB by GetJSON
}

func (e *HTTPError) Error() string {
    return fmt.Sprintf("GET %s: status %d", e.URL, e.Status)
}
```

**Exercise 7.1** — Implement the client, then test it with `httptest.Server`: 200 JSON, 429 with `Retry-After` then 200, 503 twice then 200, permanent 404, a body over the limit, and a cancelled context. Assert the number of attempts and total elapsed time (use a fake clock or very short backoffs).

## 3. DTOs, not domain types

The original returns its API structs (`mangaData`) converted ad hoc, and the conversion loses information: authors become IDs (F-40), status is a string with source-specific values, dates are zero values.

Write one file per source for wire types, with tags that match the API, and one file for conversion:

```go
type tagDTO struct {
    Attributes struct {
        Name map[string]string `json:"name"`
    } `json:"attributes"`
}

type relDTO struct {
    Type string `json:"type"`
    ID   string `json:"id"`
}

type mangaDTO struct {
    ID         string `json:"id"`
    Attributes struct {
        Title       map[string]string `json:"title"`
        Description map[string]string `json:"description"`
        Status      string            `json:"status"`
        Year        *int              `json:"year"`
        Tags        []tagDTO          `json:"tags"`
    } `json:"attributes"`
    Relationships []relDTO `json:"relationships"`
}
```

Conversion is a pure function, tested against a saved fixture: `func toSeries(m mangaDTO, base string) domain.Series`.

**You write this:** `mangadex.New` and the `Source` methods it returns. The test later in this module uses them.

Rules:

- DTO fields use pointers when "missing" matters (`*int` for year, `*string` for chapter).
- Never put DTO types in `domain`. Never let a DTO escape the source package.
- Conversion is a pure function; test it with a saved JSON fixture. No network in tests.
- Missing translations: fall back `title["en"]` → first alt title → first title → "(untitled)". The original takes `["en"]` and gets an empty string for a Japanese-only entry.

## 4. MangaDex, specifically

Endpoints you need:

| Need | Endpoint | Notes |
|---|---|---|
| search | `GET /manga?title=…&limit=20&offset=0&includes[]=cover_art&includes[]=author&includes[]=artist` | paginate with `offset` until `total` |
| details | `GET /manga/{id}?includes[]=cover_art&includes[]=author&includes[]=artist` | |
| chapters | `GET /manga/{id}/feed?translatedLanguage[]=en&order[chapter]=asc&limit=500&offset=0` | the feed endpoint allows 500 per page |
| pages | `GET /at-home/server/{chapterID}` | returns `baseUrl`, `chapter.hash`, `data`, `dataSaver` |

Three defects in the original, all worth fixing deliberately:

1. **Cover URL.** It builds `https://mangadex.org/covers/{mangaID}/{relationshipID}.jpg`. The relationship ID is not the filename. The `cover_art` relationship carries `attributes.fileName` when you request `includes[]=cover_art`. Use `https://uploads.mangadex.org/covers/{mangaID}/{fileName}.512.jpg` for a 512 px thumbnail (the `.256`/`.512`/`.1024` variants are documented). This is **F-48** in the register.
2. **Authors.** Without `includes[]`, relationships have only IDs. With it, `attributes.name` is present. Map to `[]string` of names, deduplicated, preserving order.
3. **Chapters.** `limit=100` on `/chapter` with a TODO. The feed endpoint gives 500 per page; loop on `offset`, respect `total`, and stop on an empty page. The caller loops and reports progress, so a 600-chapter series shows a progress bar without the source knowing about the UI.

Also: `contentRating[]` should default to `safe,suggestive` and be a setting, not hard-coded to `safe`. `dataSaver` images are smaller and lower quality; pick based on the user's quality setting (which the original stores but never reads).

## 5. Comick, specifically

Comick exposes a JSON API under `api.comick.io`. Endpoints you will use: `/v1.0/search?q=`, `/v1.0/manga/{id}`, `/v1.0/manga/{id}/chapters`, `/v1.0/chapter/{hid}`.

Rules for this source:

- **Verify the response shape against the live API before you code it.** Write the fixture from a real response, then code to the fixture. Do not trust the original's `chapter.images[][]` assumption; check it.
- Cloudflare may return an HTML challenge with `200 OK` or `403`. Detect "not JSON" (decode error) and surface `ErrBlocked` with a clear message ("Comick is blocking this app; try again later or another source"). Do not add fake browser headers (F-43) — they are brittle and dishonest.
- Chapter list may be paginated. Loop, or request a large page and check `total`.
- Images may be relative (`/uploads/...`). Resolve them against the API's image host, and do not assume a single CDN.
- Group/scanlator is part of identity: two groups can have chapter 10. Key chapters by `(chapter number, group)` or use the site's chapter ID. The original uses `Hid` as the ID, which is right; keep that.

## 6. The registry, without `init()`

```go
type Registry struct {
    mu      sync.RWMutex
    sources map[string]Source
}

func (r *Registry) Add(s Source) {
    r.mu.Lock()
    defer r.mu.Unlock()
    if r.sources == nil { r.sources = make(map[string]Source) }
    id := s.Info().ID
    if _, ok := r.sources[id]; ok {
        panic("duplicate source: " + id) // a wiring bug, not a runtime condition
    }
    r.sources[id] = s
}

func (r *Registry) All() []Source {
    r.mu.RLock()
    defer r.mu.RUnlock()
    out := make([]Source, 0, len(r.sources))
    for _, s := range r.sources { out = append(out, s) }
    slices.SortFunc(out, func(a, b Source) int {
        return strings.Compare(a.Info().Name, b.Info().Name)
    })
    return out
}

func (r *Registry) Get(id string) (Source, bool) {
    r.mu.RLock()
    defer r.mu.RUnlock()
    s, ok := r.sources[id]
    return s, ok
}
```

`main` builds it:

```go
reg := sources.NewRegistry()
reg.Add(mangadex.New(http, "https://api.mangadex.org"))
if !cfg.DisableComick { reg.Add(comick.New(http)) }
```

Now you can construct a registry with a fake source in a test, disable a source from config, and see the dependency in `main`. F-38 and F-39 gone.

## 7. Aggregated search

Searching "all sources" is a fan-out with partial failure tolerance:

```go
type Result struct {
    Source domain.SourceInfo
    Items  []domain.Series
    Err    error
}

type Search struct {
    reg *Registry
}

func (s *Search) All(ctx context.Context, q string) ([]Result, error) {
    ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
    defer cancel()

    var (
        mu  sync.Mutex
        wg  sync.WaitGroup
        out []Result
    )
    for _, src := range s.reg.All() {
        src := src
        wg.Add(1)
        go func() {
            defer wg.Done()
            items, err := src.Search(ctx, q, 0)
            mu.Lock()
            out = append(out, Result{Source: src.Info(), Items: items.Items, Err: err})
            mu.Unlock()
        }()
    }
    wg.Wait()
    return out, nil
}
```

- One slow source must not block the others: per-source timeout (`context.WithTimeout(ctx, 8*time.Second)`).
- Partial results are the normal case. The UI shows what came back and a small note per failed source.
- Deduplicate by title + author only for display grouping, never for identity.
- Cap total results and add "load more" per source.

**Exercise 7.2** — Implement `All` with a fake source that sleeps 10 s and another that errors. Assert the first two return within 1 s and the slow one is reported as timed out.

## 8. Caching and politeness

You do not need a full HTTP cache. You need three small things:

1. **In-memory memo** for series details and chapter lists, TTL 10 minutes, keyed by `(sourceID, id)`. `singleflight` so ten UI paths asking for the same series cause one request.
2. **Disk cover cache** (module 06) so a grid scroll does not refetch covers.
3. **Conditional requests** for lists you refetch: store `ETag`/`Last-Modified` per URL in a small file and send `If-None-Match`. MangaDex supports it; if the 304 path is not available, skip it rather than guessing.

Politeness rules: at most 2–3 concurrent requests per host, no request bursts, a descriptive `User-Agent`, no scraping of HTML when an API exists, and respect `Retry-After`. Put this in the README; it is part of shipping a source.

**Legal/ethical line.** Use published APIs. Do not bypass access controls or paywalls. Do not redistribute content. Make every source user-configurable and allow disabling it. If a site's terms forbid third-party clients, do not ship that source. This is not legal advice; it is the standard the project should hold itself to.

## 9. Testing without the network

```go
func TestMangaDexSearch(t *testing.T) {
    srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if got := r.URL.Query().Get("title"); got != "berserk" { t.Errorf("title=%q", got) }
        w.Header().Set("Content-Type", "application/json")
        io.Copy(w, mustOpen(t, "testdata/search_berserk.json"))
    }))
    defer srv.Close()

    src := mangadex.New(httpclient.New(), srv.URL)
    page, err := src.Search(context.Background(), "berserk", 0)
    if err != nil { t.Fatal(err) }
    if len(page.Items) != 1 || page.Items[0].Title != "Berserk" {
        t.Fatalf("got %+v", page)
    }
}

func mustOpen(t *testing.T, path string) io.Reader {
    t.Helper()
    f, err := os.Open(path)
    if err != nil { t.Fatal(err) }
    t.Cleanup(func() { f.Close() })
    return f
}
```

- Fixtures in `testdata/`, recorded once by hand from the real API and committed.
- One test per behaviour: happy path, empty result, 429 then success, malformed JSON, missing translation.
- A fuzz test on each DTO decoder: `FuzzDecode(f *testing.F)` with a few seeds, asserting "no panic". This finds nil-map and index panics cheaply.
- Never hit the live API in `go test`. It makes CI flaky and pounds someone else's server.

**Exercise 7.3** — Add a third source of your choice (a public API). Time yourself: from reading its docs to passing fixture tests should be under three hours. If it takes longer, your `Source` interface is wrong.

---

## Checkpoint — source layer

This deep dive ends the source layer. The course signs **M2 Sources** in Book 5, Lesson 47, after the search screen can open a chapter.

- [ ] One `httpclient` with retry, backoff, `Retry-After`, per-host rate limit, body caps, structured errors.
- [ ] `Source` has contexts and pagination; `Registry` is explicit and sorted.
- [ ] MangaDex: search with pagination, details with names, chapters via feed (all pages), covers via `fileName`.
- [ ] Comick: works against a recorded fixture; blocked responses produce a clear error, no fake headers.
- [ ] Aggregated search returns partial results and per-source errors.
- [ ] All tests pass offline with `-race`.
- [ ] `go test ./... -run TestNoNetwork` exists and fails if any test dials a real host (use a `http.Client` guard).
- [ ] README documents the source policy and how to add a source.

## Pitfalls

- **Assuming a 200 means JSON.** Cloudflare and captive portals serve HTML with 200.
- **Parsing numbers as floats everywhere.** Chapter "10.5" is a string; IDs are strings in MangaDex and integers in Comick. Normalise to string at the DTO boundary.
- **Building URLs with `fmt.Sprintf` and unescaped query values.** Use `url.Values`.
- **Retrying a 401/403/404.** You will hammer the server and get rate-limited. Retry only 429/5xx/network.
- **Forgetting `resp.Body.Close()` in the retry path.** Connection leak; the second attempt hangs.
- **Letting source DTOs define your UI.** The UI should not care that MangaDex calls a description `description` and Comick calls it `desc`.

## Resources

- MangaDex API docs — read `/manga`, `/manga/{id}/feed`, `/at-home/server/{id}`, and the rate-limit section.
- Comick API documentation/community notes — verify current endpoints and limits before coding.
- `go doc net/http`, `net/url`, `encoding/json`.
- `golang.org/x/time/rate`, `golang.org/x/sync/singleflight`, `golang.org/x/sync/errgroup`.
- Google SRE Book, chapter 22, "Addressing Cascading Failures" — retries and jitter, done properly.
