> **Archived deep dive.** This page is older background material, not part of the 80-lesson course. It assumes you already finished the course. Read it only after Lesson 80. Start at [START-HERE](../../START-HERE.md). The path is [the course map](../../CURRICULUM.md). The working reference app is [course/app](../../app/).

# Module 12 — Quality: tests, gates and reviews

**Goal:** make correctness cheap to check. Build the test suite, lint gates and CI that catch the original's 49 findings if they ever come back.

**Time:** 6–8 hours.

**Builds:** a test suite with fakes and fixtures, a race-clean CI pipeline, `govulncheck`, and a manual QA script.

---

## Repo reading

| File | Read for |
|---|---|
| `pkg/image/image_test.go` | the only test: fake JPEGs, order assertion, `ioutil.TempDir`. |
| every package | zero tests everywhere else. |

That is the starting point. One test that would pass with any bytes, and no test for saves, parsing, paging, sorting or threading.

---

## 1. The test pyramid for a desktop app

```
        manual QA script        (10 minutes, before a release)
      UI smoke tests            (few: window opens, nav works, reader turns)
    adapter tests               (httptest, temp dirs, fixtures, fake clock)
  pure logic tests              (most: state machines, sorting, parsing, math)
```

Weighting: 80% pure, 15% adapter, 5% UI. The original invests 0% in all three, which is why its bugs are in pure functions that would take five lines to test (`parseChapterNumber`, natural sort, page count).

Coverage targets by package, not one global number:

| Package | Target | Why |
|---|---|---|
| `domain` | 90% | pure data and validation; cheap |
| `reader` (state) | 90% | paging maths is where bugs hide |
| `store`, `config` | 85% | data loss risk |
| `formats` | 80% | parsing paths, but fixtures are work |
| `sources` | 80% | fixture-driven conversions |
| `ui` | 30% | smoke only; do not chase widget coverage |
| `cmd` | 0–20% | wiring; test `run` with fakes if easy |

Write the table in `docs/QUALITY.md` and report per package in CI. A single global percentage hides an untested store behind a well-tested UI.

## 2. Fakes, not mock frameworks

Go's interfaces are small, so write fakes by hand. They are readable, reusable and catch API drift.

```go
type fakeRepo struct {
    mu       sync.Mutex
    series   map[domain.SeriesID]domain.Series
    chapters map[domain.SeriesID][]domain.Chapter
    failNext error
}

func (f *fakeRepo) PutSeries(s domain.Series) error {
    f.mu.Lock(); defer f.mu.Unlock()
    if f.failNext != nil { err := f.failNext; f.failNext = nil; return err }
    f.series[s.ID] = s
    return nil
}
```

Rules: fakes live in the test file or a `fake_test.go`; no `_test` package gymnastics; no generated mocks unless the interface is huge (none here are).

**Table tests for logic.** One test function, many cases, `t.Run`, and a `want` that is data, not a closure. If the case needs five lines of setup, extract a helper.

## 3. Fixtures that are real

- **Images**: generate in code — `image.NewRGBA`, fill with two colours, `png.Encode` into a buffer. Fast, no binary files, and you can assert on pixels.
- **Archives**: build with `archive/zip.Writer` in the test, including junk entries and odd names.
- **PDFs**: check in one small real PDF (a 2-page scan) under `testdata/`. Do not generate PDFs by hand.
- **API responses**: check in JSON recorded from the real API, trimmed to the fields you read. One file per behaviour.
- **Config/state**: JSON files in `testdata/`, including a corrupt one, an empty one, a newer schema, and a legacy v0.

The original's image test writes `[]byte("this is image a")` into `.jpg` files. It never decodes, so it proves nothing about image handling. Your fixtures must be valid inputs.

**Exercise 12.1** — Write `testutil.Image(t, w, h, colour)` returning PNG bytes, and `testutil.Zip(t, files map[string][]byte)`. Use them in at least three packages.

## 4. Test the things that break

Prioritise by the findings register:

| Test | Finding it guards |
|---|---|
| Save with a failing writer keeps the old file | F-01 |
| 100 concurrent `PutSeries` + `Series()` under `-race` | F-02 |
| Corrupt state file falls back to `.bak` | F-03 |
| Remove saves before deleting files | F-04 |
| `TotalPages` for a 3-page PDF equals 3 | F-18 |
| `Page(ctx, 0)` for a PDF returns a non-nil image | F-19 |
| Pagination collects 250 chapters in 3 requests | F-41 |
| 429 → retry → success; 404 → no retry | F-42 |
| Archive entry escaping the root (including a symlink) is rejected | F-46 |
| Natural sort: `2.png` before `10.png` | F-47 |
| Search cancel does not block a second search | F-27 |
| Theme has input/selection colours in both variants | F-34 |

That list is your suite's spine. Write it before the code, and every future regression has a home.

## 5. Fuzzing, in four targets

Go's native fuzzing is cheap and finds real crashes.

```go
func FuzzChapterNumber(f *testing.F) {
    for _, s := range []string{"12", "10.5", "12.5.1", "", "Extra", "-1"} { f.Add(s) }
    f.Fuzz(func(t *testing.T, s string) {
        _ = domain.ParseChapterNumber(s)   // must not panic
    })
}
```

Targets: chapter-number parsing, natural sort comparison, archive entry validation, config JSON decode. Run each for 60 s locally and add the corpus files to `testdata/fuzz` if a crash is found.

`go test -fuzz=FuzzX -fuzztime=60s ./internal/...`

**Exercise 12.2** — Add the four fuzz targets. Run each for a minute. Fix whatever they find. (Natural sort comparators often violate strict weak ordering; fuzzing finds it.)

## 6. Testing Fyne without brittle screenshots

`fyne.io/fyne/v2/test` gives a headless driver:

```go
func TestReaderAdvance(t *testing.T) {
    a := test.NewApp()
    defer a.Quit()
    w := a.NewWindow("reader")
    rv := newReaderWindow(w, fakeSource{pages: 3}, domain.Chapter{})
    w.SetContent(rv.Content())
    test.Tap(rv.next)
    if rv.state.Index != 1 { t.Fatalf("index=%d, want 1", rv.state.Index) }
}
```

Rules:

- Test behaviour through the state struct and a few taps. Do not assert pixel output.
- No screenshots in CI. If you want visual regression, do it manually, with two or three reference screenshots in `docs/screens/`.
- UI tests need a display on Linux CI; `xvfb-run` works, or skip them with a build tag and run them on one job only.

## 7. Gates

Run all of these locally before every commit (a `make check` target), and in CI on every push:

```bash
gofmt -l .                       # must print nothing
go vet ./...
staticcheck ./...
go test -race ./... -count=1
go test -cover ./... | tee cover.txt
govulncheck ./...
```

`staticcheck` finds dead code and suspicious constructs. `govulncheck` finds known CVEs in dependencies — run it before every release and in CI weekly.

Minimal `.golangci.yml` if you prefer one tool:

```yaml
linters:
  enable: [errcheck, govet, staticcheck, ineffassign, unused, gosec, bodyclose, errorlint]
issues:
  exclude-rules:
    - path: _test\.go
      linters: [gosec]
```

`errcheck` alone would have caught `c.Save()` in `config.SetReadingDirection` (F-08) and every ignored `os.RemoveAll`.

## 8. CI on three operating systems

Fyne needs CGO, so each OS builds natively. A matrix job is simpler than cross-compiling.

```yaml
name: ci
on: [push, pull_request]
jobs:
  test:
    strategy:
      fail-fast: false
      matrix:
        os: [ubuntu-latest, windows-latest, macos-latest]
    runs-on: ${{ matrix.os }}
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version-file: go.mod
          cache: true
      - name: Linux deps
        if: runner.os == 'Linux'
        run: sudo apt-get update && sudo apt-get install -y libgl1-mesa-dev xorg-dev
      - run: go vet ./...
      - run: go test -race ./... -count=1
      - run: go build -tags desktop ./cmd/yomu
```

Add a `govulncheck` job and a `gofmt`-diff job. Cache Go modules; the Fyne dependency tree is large.

**Exercise 12.3** — Get the matrix green on all three OSes. It will fail at least once on Windows (path separators) or macOS (CGO). Fix the test, not the CI.

## 9. The manual QA script

Automated tests do not click through a window. Keep `docs/QA.md` with ten steps and run it before each release:

1. Fresh config: app opens to an empty library with a useful empty state.
2. Add a folder with a CBZ series: covers appear, order is correct.
3. Open a chapter, turn 10 pages with the keyboard, zoom to 2×, reset.
4. Switch direction to RTL; arrows reverse; spreads pair correctly.
5. Open a PDF; page count is right; pages render; no `1/0`.
6. Search both sources; add a result; it appears in the library with a cover.
7. Download a chapter; disable the network; read it offline.
8. Kill the app with Task Manager while reading; reopen; progress is within one page.
9. Change theme and reading direction; both apply live.
10. Delete a series; confirm files and progress are gone and nothing else is.

Each step is also an acceptance test for a module. Run it after every module from M1 onwards; it takes ten minutes.

## 10. Code review, for yourself and others

Before you merge your own work (yes, use PRs even alone — it forces a diff review):

- [ ] Does every exported identifier have a doc comment that says what it does, not how?
- [ ] Is every error wrapped with context and checked?
- [ ] Are there goroutines without an owner or a cancel?
- [ ] Is there a lock held across I/O or a callback?
- [ ] Are Fyne calls outside the UI thread?
- [ ] Does any new file I/O go through the atomic writer?
- [ ] Does the change add a dependency? Is it justified in the PR description?
- [ ] Is the new behaviour covered by a test that fails without the change?

The last one is the only one that matters long-term. Write the test first for bug fixes, always.

## 11. Definition of done

A feature is done when:

1. It works for the happy path and the three obvious failures.
2. It has tests at the right level (logic or adapter; UI only if it is UI-only).
3. Empty, loading and error states exist in the UI.
4. It logs what it did at info level, and what failed at warn/error.
5. It is in the QA script if a human must see it.
6. The docs (README or `docs/`) mention it if a user can notice it.

---

## Checkpoint — M6

- [ ] Per-package coverage meets `docs/QUALITY.md`.
- [ ] The twelve regression tests in section 4 exist and pass.
- [ ] Four fuzz targets run clean for 60 s each.
- [ ] `gofmt`, `vet`, `staticcheck`, `errcheck`, `govulncheck` are clean.
- [ ] CI is green on Ubuntu, Windows and macOS.
- [ ] `make check` runs everything locally in under two minutes.
- [ ] `docs/QA.md` has ten steps you have actually run.
- [ ] `git tag m6`.

## Pitfalls

- **Chasing a global coverage number** by testing getters. Coverage per package, targeted at risk.
- **Mock frameworks** that assert call order. You will rewrite tests when the internals change. Assert outcomes.
- **UI tests for logic.** Move the logic to the controller and test it there.
- **Ignoring a flaky test.** A flaky test is a race or a time dependency. Fix the cause; do not retry.
- **`-race` only on Linux/macOS.** Windows supports it too; include it in the matrix.

## Resources

- `go doc testing`, `go doc testing.F`, the `testing` docs on fuzzing.
- `go doc net/http/httptest`.
- `staticcheck.dev` checks list — read the names; they are a checklist of Go mistakes.
- `pkg.go.dev/golang.org/x/vuln/cmd/govulncheck`.
- Google Testing Blog, "Test Sizes" — the small/medium/large distinction behind the pyramid.
