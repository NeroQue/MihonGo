# 42. Comick and the registry

**Time:** 75 min
**Builds on:** [Lesson 39 ,  The Source [interface](../reference/glossary.md#interface)](39-source-interface.md). You need: `Source` and its two methods. This lesson defines `SourceInfo` and the registry.

## What you build

![42-comick-registry](../images/42-comick-registry.png)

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

Lesson 39 gave the app one `Source` with two methods. Lessons 40 and 41 filled in MangaDex behind it. Comick is the second source, and the first real cost of having more than one.

Without a registry, every new source adds work in three places: a field in `main`, a branch in the search screen, and a row in settings. Each branch is a place to forget. Add a third source and the search screen still shows two, because one branch was never written. Nothing fails to compile, so nothing tells you.

The program has four moving parts. `Source` is the two-method contract. `SourceInfo` is the small display record: an ID and a name. `Registry` keeps a map from ID to `Source`, with `Add` to write and `List` to read. `fakeSource` is a test double whose `Search` returns either a few `Series` or `ErrBlocked`.

`List` returns `[]SourceInfo`, not `[]Source`: the settings screen only needs an ID and a name, and handing out the whole source invites a caller to search during a list. In the app the same code lives in `internal/sources/source.go`.

The lab also shows the block case. A source that answers with a block page must return an error the caller can name. If it returns `nil, nil`, the search screen shows "no results" and the reader believes the series does not exist.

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

### Step 1: the interface is satisfied, not declared

An interface in Go is satisfied by having the methods. There is no `implements` keyword and no registration step in the type system. `fakeSource` has `Info` and `Search`, so a `fakeSource` value is a `Source`. The compiler checks the assignment where it happens.

That check is the reason this lesson can add a source without touching the search code. If `fakeSource` loses its `Search` method, the error appears at the `reg.Add` call, with the exact type and the missing method in the message. It does not appear at run time, three screens away, as an empty list.

### Step 2: the map is keyed by ID, and Add is deliberate

`Registry` holds `byID map[string]Source`, created once in `NewRegistry`. `Add` writes one entry under `s.Info().ID`. The key is the ID, not the name: a name is for people and can change, an ID is for code and stays.

`Add` is a separate call for a reason. A reader of `main` sees every source in one list. Delete a line and the source is gone at compile time, not at run time. Note what `Add` does not do: it does not reject a nil source, and it does not reject a duplicate ID. Both are real bugs in the app, and the app's `Registry.Add` in `internal/sources/source.go` rejects them. Task 4 adds those checks to your version. The lab keeps the small version so you can see the shape first.

### Step 3: the list is sorted because maps are not

A map stores keys so lookups are fast. It does not promise an order, and Go varies the order on purpose, so code that relies on it fails in testing instead of in front of a user. Without the `sort.Slice` line, the two printed rows swap places between runs. A test that compares the whole output then passes and fails at random.

The sort compares `Name`, not `ID`, because the user reads names. Sorting by ID puts `comick` before `mangadex` by luck, and a source named `Zeta` above one named `Alpha` for no reason the reader can see. Ties are not broken here. Add a second key on `ID` when two sources share a display name.

### Step 4: the error carries who and what

`fakeSource.Search` checks `ctx.Err()` first. A cancelled context returns `context.Canceled`, and a blocked source returns `ErrBlocked`. The caller prints `comick:` from the map key and the error text after it.

Order matters. Check the context before the block, because a cancelled search should stop even if the source is fine. The app wraps the error with the source name, so the search screen can show one small line per failed source and keep the good rows. Returning `nil, nil` for a block is the mistake to avoid: it looks like a valid empty answer, and the reader gets an empty screen with no message.

### Step 5: what the registry is not

The registry is not a cache, not a downloader and not a scheduler. It holds sources and answers "which ones exist". Anything else belongs to the caller.

Keeping that line clear is why the type has two methods in the lab and a handful in the app. When a function needs a source, it asks the registry for one by ID. When a screen needs a list, it asks for `List`. Neither needs to know how a source talks to the network, and neither can break when a third source arrives.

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

[Lesson 43 ,  Aggregated search](43-aggregated-search.md)
