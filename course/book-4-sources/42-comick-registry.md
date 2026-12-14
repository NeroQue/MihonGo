# 42. Comick and the registry

**Time:** 75 min
**Builds on:** [Lesson 39 — The Source interface](39-source-interface.md). You need: `Source`, `SourceInfo`, and a fake implementation.

## What you build

Lesson 39 gave the app one `Source` with two methods. Lessons 40 and 41 filled
in MangaDex behind it. Comick is the second source, and the first real cost of
having more than one.

Without a registry, every new source adds work in three places: a field in
`main`, a branch in the search screen, and a row in settings. Each branch is a
place to forget. The registry is one list, written once and read everywhere.
A second source then adds one file and one line.

The lab registers two fake sources, lists them in a stable order, and shows the
error Comick returns when it answers with a block page. In the app, the same
code lives in `internal/sources/source.go`.

## Type this

An interface in Go is satisfied by having the methods. There is no
`implements` keyword and no registration step in the type system. `fakeSource`
has `Info` and `Search`, so a `fakeSource` value *is* a `Source`. The compiler
checks the assignment where it happens.

The registry keeps a map from ID to `Source`. `Add` writes one entry. `List`
reads every entry into a slice and sorts it by display name. The sort is not
decoration: Go randomizes map order on purpose, and a list that jumps around
between runs is a list you cannot compare or test.

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"sort"
)

var ErrBlocked = errors.New("blocked by the source")

type SourceInfo struct {
	ID   string
	Name string
}

type Series struct {
	ID    string
	Title string
}

type Source interface {
	Info() SourceInfo
	Search(ctx context.Context, query string) ([]Series, error)
}

type fakeSource struct {
	info    SourceInfo
	series  []Series
	blocked bool
}

func (f fakeSource) Info() SourceInfo { return f.info }

func (f fakeSource) Search(ctx context.Context, query string) ([]Series, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if f.blocked {
		return nil, ErrBlocked
	}
	return f.series, nil
}

type Registry struct {
	byID map[string]Source
}

func NewRegistry() *Registry {
	return &Registry{byID: make(map[string]Source)}
}

func (r *Registry) Add(s Source) {
	r.byID[s.Info().ID] = s
}

func (r *Registry) List() []SourceInfo {
	out := make([]SourceInfo, 0, len(r.byID))
	for _, s := range r.byID {
		out = append(out, s.Info())
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func main() {
	reg := NewRegistry()
	reg.Add(fakeSource{
		info:   SourceInfo{ID: "mangadex", Name: "MangaDex"},
		series: []Series{{ID: "m1", Title: "Blue Hour"}},
	})
	reg.Add(fakeSource{
		info:    SourceInfo{ID: "comick", Name: "Comick"},
		blocked: true,
	})

	for _, info := range reg.List() {
		fmt.Printf("%s: %s\n", info.ID, info.Name)
	}

	_, err := reg.byID["comick"].Search(context.Background(), "blue")
	fmt.Println("comick:", err)
}
```

`Add` is explicit, and that is the point. A reader of `main` sees every source
in one place. Delete a line and the source is gone at compile time, not at
runtime.

`List` sorts by display name. The app keeps a slice and uses the same order, so
the settings screen and the search screen never disagree about which source is
second.

`ErrBlocked` is a value. `errors.New` makes a sentinel error: one value that a
caller compares with `errors.Is`. It is not a panic, because a site blocking a
client is expected, and not an empty result, because the user must know that
the source is missing rather than quiet.

`init()` is not used. An `init` function runs by itself when its package loads,
so a source could appear after a blank import from a file nobody reads. A
registry filled in `main` keeps the list visible.

## Run this

```bash
go run main.go
```

## See this

```text
comick: Comick
mangadex: MangaDex
comick: blocked by the source
```

## How it works

### Step 1: the type does the branching

Look at the two `Add` calls. They pass a `fakeSource`, and `Add` asks for a
`Source`. Go checks the methods at the call, then stores the value behind the
interface. Nothing in `Add` or `List` mentions MangaDex or Comick. A third
source adds no code here.

### Step 2: the map key comes from the source

`r.byID[s.Info().ID] = s` writes the ID inside the value. A caller cannot pass
an ID that disagrees with the source, because there is no second argument.
The app makes the same choice, and its `Add` also rejects a nil source and a
duplicate ID with an error, which is a decision the lab leaves out.

### Step 3: the list is sorted because maps are not

A map stores keys so lookups are fast. It does not promise an order, and Go
deliberately varies the order to stop code that relies on it. Without the
`sort.Slice` line, the two printed rows swap places between runs. The sort
compares `Name`, not `ID`, because the user reads names.

### Step 4: the error carries who and what

`fakeSource.Search` checks `ctx.Err()` first. A cancelled context returns
`context.Canceled`, and a blocked source returns `ErrBlocked`. The caller prints
`comick:` from the map key and the error text after it. The app wraps the error
with the source name, so a search screen can show one small line per failed
source and keep the good rows.

### Step 5: what the registry is not

The registry is not a cache and not a downloader. It holds sources and it
answers "which ones exist". Anything else belongs to the caller. Keeping that
line clear is why the type has three methods in the lab and a handful in the
app.

## Your turn

The registry is the only place that knows the source list.

1. Add a third fake source with ID `local`, name `Local`, and one series. Add it
   with `reg.Add`. **Check:** `List` prints `Comick`, `Local`, `MangaDex` in that
   order.
2. Change `List` to skip a source whose `Name` is empty, then add a fourth fake
   with no name. **Check:** the unnamed source is absent and `local` is still
   printed.
3. Search the blocked Comick source again after the changes. **Check:** the call
   still returns `ErrBlocked`, and `errors.Is(err, ErrBlocked)` is `true`.
4. Open `Registry.Add` in `internal/sources/source.go`. Write a test that adds
   the same source ID twice. **Check:** the second `Add` returns a non-nil
   error and `All()` still has one entry.
5. Register your new source in the app next to the others, in `cmd`. **Check:**
   `grep -rn "func init" internal/sources` finds no registration, and the new
   source appears in the settings list when you run the app.

## Check your work

- [ ] The list is sorted by display name, not by map order.
- [ ] A source with an empty name is hidden from the list.
- [ ] The local source has a non-empty name and one search result.
- [ ] A blocked source returns an error the caller can show.

## If it fails

- **The order changes between runs:** `List` returns map values directly; sort
  by `Name` before you build the result.
- **The local source disappears:** its `Name` is empty and your new filter
  hides it. Set `SourceInfo{ID: "local", Name: "Local"}`.
- **The blocked source looks healthy:** the fake returns `nil` with the error,
  or the caller ignores `err`. Return `nil, ErrBlocked` and check `err`.
- **`invalid memory address or nil pointer dereference` in `Add`:** a nil
  `Source` reached `Info()`. Reject nil before you call `Info()`.

## Next

[Lesson 43 — Aggregated search](43-aggregated-search.md)
