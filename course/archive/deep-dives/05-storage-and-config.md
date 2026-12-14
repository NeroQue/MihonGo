> **Archived deep dive.** This page is older background material, not part of the 80-lesson course. It assumes you already finished the course. Read it only after Lesson 80. Start at [START-HERE](../../START-HERE.md). The path is [the course map](../../CURRICULUM.md). The working reference app is [course/app](../../app/).

# Module 05 — Storage and settings

**Goal:** make it impossible to lose the library. Then make saving fast and invisible.

**Time:** 6–8 hours.

**Builds:** `internal/store` (atomic JSON store with schema version and migrations), `internal/config` (validated, atomic, no UI), `internal/paths`, and a crash-safety test.

---

## Repo reading

| File | Read for |
|---|---|
| `internal/library/library.go:Save` | `os.Create` then `Encode` — the truncation window. |
| `internal/library/library.go:Load` | fallback scanning, silent deletes of missing entries. |
| `internal/config/config.go` | direct field writes, `Save` in every setter, ignored errors. |
| `internal/ui/settings_view.go` | two saves on the UI thread for one user action: the setter persists, then the callback saves again. |

---

## 1. The rule

**Nothing may be lost if the process dies at any instruction.**

Two files are at risk: the library index and the settings. Both get the same treatment: write to a temporary file in the same directory, flush it, close it, rename it over the target. Rename is atomic on every OS you target (same filesystem). A reader either sees the old file or the new one, never a half-written one.

Write it once in `internal/store`. The complete function is in the [cookbook](../../reference/fyne-cookbook.md#atomic-file-write) so there is one implementation to keep correct. It does these things in this order: create a temp file in the target directory, write, `Sync`, `Close`, `Chmod`, `Rename`, then sync the directory.

Points that matter:

- `os.CreateTemp` in the **same directory** as the target. `/tmp` may be another filesystem, and `os.Rename` across filesystems fails or copies non-atomically.
- `Sync` before `Close` and `Rename`. Without it the rename can land before the data does, and a power cut leaves a zero-byte file with a valid name. That is the exact failure the original has.
- On Windows, `os.Rename` over an existing file works in Go (it uses `MoveFileEx` with replace). But it fails if another process has the file open. Keep files closed; antivirus can interfere — retry once after 50 ms.
- Do not keep a `.bak` by copying the old file on every save; that doubles the writes. Rotate: if `path` exists, `os.Rename(path, path+".bak")` *before* the atomic write. Then a corrupt new file still has yesterday's. This is two renames, both atomic.

## 2. Separate the stored schema from your types

```go
package store

type seriesV1 struct {
    ID      string    `json:"id"`
    Title   string    `json:"title"`
    AddedAt time.Time `json:"addedAt"`
}

type chapterV1 struct {
    ID     string `json:"id"`
    Number string `json:"number"`
    Pages  int    `json:"pages"`
}

type progressV1 struct {
    ChapterID string    `json:"chapterId"`
    Page      int       `json:"page"`
    Finished  bool      `json:"finished"`
    UpdatedAt time.Time `json:"updatedAt"`
}

type fileV1 struct {
    Schema int        `json:"schema"`      // 1
    SavedAt time.Time `json:"savedAt"`
    Series  []seriesV1 `json:"series"`
    Chapters map[string][]chapterV1 `json:"chapters"` // keyed by series ID
    Progress map[string]progressV1  `json:"progress"`
}

func fromV1(v seriesV1) domain.Series {
    return domain.Series{ID: domain.SeriesID(v.ID), Title: v.Title, AddedAt: v.AddedAt}
}
```

Why not marshal `domain.Series` directly?

- A rename of a Go field would change the file format. Your saved data would silently break between versions.
- You often need a different shape on disk: chapters grouped by series, progress in a separate map, timestamps as RFC 3339 strings.
- You can validate and migrate without touching domain types.

Write explicit `toV1`/`fromV1` functions and test them. Boring code, saved data.

**Progress is separate.** It changes on every page. Put it in `progress.json`, written at most once per second (debounced) and on close. The library index stays untouched while reading. This one decision keeps disk writes proportional to library changes, not page turns.

## 3. Versioning and migration

```go
const currentSchema = 1

// One step per old schema: old bytes in, current bytes out.
var migrations = map[int]func([]byte) ([]byte, error){
    0: func(b []byte) ([]byte, error) { return b, nil }, // pre-schema files
}

type migrator struct{ steps []func([]byte) ([]byte, error) }

func (s *Store) load(data []byte) error {
    var head struct{ Schema int `json:"schema"` }
    if err := json.Unmarshal(data, &head); err != nil { return err }

    for head.Schema < currentSchema {
        step, ok := migrations[head.Schema]
        if !ok { return fmt.Errorf("no migration from schema %d", head.Schema) }
        next, err := step(data)
        if err != nil { return err }
        data = next
        head.Schema++
    }
    return json.Unmarshal(data, &s.data)
}
```

Rules:
- Schema 0 is "no schema field", which is what a hand-written or early file looks like.
- Migrations are pure `[]byte → []byte`, tested with fixture files checked into `testdata/`.
- Never migrate in place without a backup: copy `library.json` to `library.v<old>.bak` first.
- Refuse to load a **newer** schema than you know. Do not "best effort" it; ask the user to upgrade.

This is the machinery the original has none of (F-09, F-24). Add it while the format is one day old, not after users exist.

## 4. One owner, one writer

The original has saves in the library, in the search view, in the add form, and in shutdown. No one knows which save wins.

Your store owns the data and the file. Everything else asks it.

```go
type Store struct {
    path  string
    log   *slog.Logger

    mu    sync.RWMutex
    data  fileV1

    saveCh chan struct{}   // coalescing channel
    done   chan struct{}
}
```

**Coalescing saver.** Mutations mark dirty; a single goroutine writes.

```go
func (s *Store) markDirty() {
    select { case s.saveCh <- struct{}{}: default: }   // one pending write, no queue
}

func (s *Store) Saver(ctx context.Context) {
    for {
        select {
        case <-ctx.Done(): s.Flush(); return
        case <-s.saveCh:
            time.Sleep(200 * time.Millisecond)      // batch a burst
            if err := s.Flush(); err != nil { s.log.Error("save library", "err", err) }
        }
    }
}
```

```go
func (s *Store) Flush() error {
    s.mu.RLock()
    data, err := json.MarshalIndent(s.data, "", "  ")
    s.mu.RUnlock()
    if err != nil { return err }
    return WriteAtomic(s.path, data, 0o644) // the cookbook's implementation
}
```

This gives you: no I/O under the lock, no I/O on the UI thread, at most one write per 200 ms, and a final flush on shutdown. It also means `PutSeries` is fast and cannot fail because of disk. (It can still fail validation — validate before.)

If you want durability on every change, call `Flush()` directly from `PutSeries`. It is still atomic. Measure before deciding; a 1,000-series JSON encode is around 1–2 ms, which is fine on a worker but not on every page turn.

**Snapshot, not pointers.**

```go
func (s *Store) Series() []domain.Series {
    s.mu.RLock(); defer s.mu.RUnlock()
    out := make([]domain.Series, 0, len(s.data.Series))
    for _, v := range s.data.Series { out = append(out, fromV1(v)) }
    slices.SortFunc(out, func(a, b domain.Series) int {
        return strings.Compare(a.Title, b.Title)
    })
    return out
}
```

Never return the internal slice, and never return a pointer into it. `slices.Clone` is not enough for structs with slice fields; copy those too.

## 5. Corruption and recovery

Decide what happens in each case, and test it:

| Case | Behaviour |
|---|---|
| File missing | empty library, no error; create on first save |
| Empty file (0 bytes) | treat as corrupt → try `.bak` → else empty + tell the user |
| Invalid JSON | same as empty; keep the bad file as `library.corrupt-<ts>.json` |
| Schema newer than app | refuse; dialog: "This library was made by a newer version" |
| One bad series entry | skip it, log with its ID, load the rest |
| Directory read-only | load fine; on save, show a persistent banner "changes are not being saved" |
| Disk full | save fails; keep the in-memory state; retry on next change; banner |

The last two are the ones apps forget. A save failure must be visible. The original logs it and moves on (F-01), so the user keeps adding series that will vanish.

**Crash test.** Write a test that:

1. saves a library with 3 series;
2. opens `library.json` and truncates it to half its length (simulating a torn write);
3. loads again and expects the `.bak` to be used;
4. asserts the 3 series are present.

Then a second test that fails the write after N bytes. `WriteAtomic` takes `(path, data, perm)`; factor its write step behind a small `io.Writer` hook or a test-only `writeFile` so a fake can fail. Assert the target file is either the old or the new content, never mixed.

## 6. Settings

Config is not a global, and it is not a UI concern.

```go
type Theme string // "system" | "light" | "dark"

type Reading struct {
    Direction  string `json:"direction"`  // ltr | rtl | webtoon
    Fit        string `json:"fit"`        // width | height | original
    Gap        int    `json:"gap"`
    DoublePage bool   `json:"doublePage"`
}

type Downloads struct {
    Dir        string `json:"dir"`
    Concurrent int    `json:"concurrent"`
    Quality    string `json:"quality"`
}

type Config struct {
    Schema          int      `json:"schema"`
    Theme           Theme    `json:"theme"`            // "system" | "light" | "dark"
    LibraryDir      string   `json:"libraryDir"` // keep the value if the drive is missing (F-07)
    Reading         Reading  `json:"reading"`          // direction, fit, gap, double page
    Downloads       Downloads `json:"downloads"`       // dir, concurrent, quality
    Sources         []string `json:"sources"`          // enabled IDs, order
    Language        string   `json:"language"`
    WindowW, WindowH int     `json:"windowW,omitempty"`
}
```

Rules:

- **Defaults are a value**, not a side effect: `config.Default()` returns a valid config. `Load` starts from it and overlays the file, so missing keys stay sane.
- **Validate once**, on load and on update: theme is one of three, directories are absolute, numbers in range. Return a list of problems, not the first.
- **One owner and one `Update` method**, so the caller cannot set half a state. The one implementation is `ConfigStore.Update` in the cookbook: [Config update, one path](../../reference/fyne-cookbook.md#config-update-one-path). It copies the value, validates the copy, stores it, marks dirty and schedules one debounced save. Do not write a second version here.

- **No UI callback on the struct** (F-10). The UI subscribes to a `Changes() <-chan Config` channel or a callback list it owns:

```go
cfg.OnChange(func(old, new Config) {
    if old.Theme != new.Theme { applyTheme(new.Theme) }   // this lives in ui
})
```

- **Debounce writes.** A slider that changes a number 60 times a second must not write 60 files. 300 ms of quiet is enough.
- **Env overrides for tests**: `YOMU_CONFIG_DIR`, `YOMU_DATA_DIR`. Never for secrets.

Move the theme application out of `config` and into `ui`. `config` should compile with `go build ./internal/config` and not a single Fyne import. Check with `go list -deps`.

## 7. Paths, once

Module 01 defined `Paths` (`ConfigDir`, `DataDir`, `CacheDir`) and its four methods. Use that type; do not define it twice (F-23). `DataDir` holds `library.json`, `progress.json` and `downloads/`. `CacheDir` holds `thumbs/`, `logs/` and `tmp/`.

Platform defaults:

| OS | Config | Cache |
|---|---|---|
| Windows | `%AppData%\Yomu` | `%LocalAppData%\Yomu\cache` |
| macOS | `~/Library/Application Support/Yomu` | `~/Library/Caches/Yomu` |
| Linux | `$XDG_CONFIG_HOME/yomu` | `$XDG_CACHE_HOME/yomu` |

`os.UserConfigDir()` and `os.UserCacheDir()` give you the roots. Data goes next to config on Windows and macOS, and under `$XDG_DATA_HOME` on Linux — or simply keep library data in config dir, which many desktop apps do. Pick one, document it in the README, and keep it stable forever.

**Temp pages** go under `Cache/tmp/<pid>-<random>/`, not the OS temp root. Then you can sweep old sessions at startup:

```go
func SweepTemp(root string, olderThan time.Duration) error {
    entries, err := os.ReadDir(root)
    if err != nil { return err }
    cutoff := time.Now().Add(-olderThan)
    for _, e := range entries {
        info, err := e.Info()
        if err != nil { continue }
        if info.IsDir() && info.ModTime().Before(cutoff) {
            _ = os.RemoveAll(filepath.Join(root, e.Name()))
        }
    }
    return nil
}
```

That is the fix for F-17: a crash leaves a directory you know about, and the next launch removes it.

## 8. Should this be SQLite?

Not yet. A JSON file of 1,000 series is ~300 KB and loads in a few milliseconds. You get inspectability, easy backup, and zero dependencies.

Move to SQLite when any of these becomes true: more than ~10,000 series; frequent partial updates while scanning; full-text search over descriptions; multiple processes writing. Then use `modernc.org/sqlite` (pure Go, no CGO) and keep the same `Repository` interface. The migration is a script over the JSON, not a rewrite of the app.

Write this decision down as `docs/adr/0005-json-store.md`, with the thresholds. It tells a reviewer you thought about it.

---

## Checkpoint

- [ ] `WriteAtomic` exists, with fsync, rename, and a directory sync.
- [ ] Store saves are coalesced and never run on the UI thread.
- [ ] Library file has `schema`, `savedAt`, and separate sections for series, chapters, progress.
- [ ] `.bak` rotation works and is used when the main file is corrupt.
- [ ] A truncated-file test passes and restores 3 series.
- [ ] Save failures surface in the UI as a persistent message.
- [ ] `config` has no Fyne import and no callback field; `go list -deps` proves it.
- [ ] Config has defaults, validation, versioning and env overrides.
- [ ] Temp page dirs live under the cache dir and are swept at startup.
- [ ] `docs/adr/0005-json-store.md` states the thresholds for moving to SQLite.

## Pitfalls

- **`defer f.Close()` on a file you are about to rename.** Close first, then rename, then sync the directory.
- **Saving inside a mutex.** Encoding under `RLock` blocks every reader for the duration. Snapshot, release, encode, write.
- **Marshalling `time.Time` without thinking.** Zero times serialize as year 1; decide whether to omit them (`omitempty` does not work on structs — use `*time.Time` or a string).
- **Trusting `os.UserConfigDir()` to exist.** Create with `MkdirAll` before first save.
- **Testing with the real config dir.** One test run pollutes your dev environment. `t.Setenv` every path.

## Resources

- Dan Luu, "Files are hard" — the definitive essay on rename/fsync and why crash safety is subtle.
- SQLite docs, "Atomic commit" — background for the decision you are deferring.
- `go doc os.Rename`, `go doc os.File.Sync`, `go doc os.CreateTemp`.
- `os.UserConfigDir`, `os.UserCacheDir` docs for the platform table.
