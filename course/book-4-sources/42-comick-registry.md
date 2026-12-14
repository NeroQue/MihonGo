# 42. Comick and the registry

**Time:** 75 min

**Builds on:** [Lesson 39 — The Source interface](39-source-interface.md). You need: `Source`, `SourceInfo`, and a fake implementation.

A second source should add a file and one line in `main`, not a new branch in the UI. The registry is that one line. No `init()` and no hidden import.

## Type this

This is a complete program. It registers two sources, lists them in a stable order, and shows Comick's blocked error. In the app, this goes in `internal/sources/source.go`.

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

`Add` is explicit. A reader of `main` can see every source. Delete the line and the source is gone at compile time, not at runtime. The app's registry in `internal/sources/source.go` returns an error for a nil source or a duplicate ID; the lab keeps the list and the error path small.

`List` sorts by display name. A map has no order; the UI needs a stable one. The app registry keeps a slice and uses the same name order.

`init()` is not used here. An `init` function runs automatically when a package loads; registration would then be hidden from the reader.

Comick can answer with a block page. That is `ErrBlocked`, not a panic and not an empty result. The UI can tell the user which source is unavailable.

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

## Your turn

The registry is the only place that should know the source list.

1. Add a third fake source with ID `local`, name `Local` and one series. Add it with `reg.Add`. **Check:** `List` prints three names in the order `Comick`, `Local`, `MangaDex`.
2. Change `List` to skip a source whose `Name` is empty. Add a fourth fake with no name. **Check:** the unnamed source is absent and `local` is still present.
3. Search the blocked Comick source again. **Check:** it still returns `ErrBlocked`, not an empty success.
4. Add the new source in the app at the same place as the other sources. **Check:** no `init()` function registers it; the call is visible in the list.

## Check your work

- [ ] The list is sorted by display name, not map order.
- [ ] The empty-name source is hidden.
- [ ] The local source has a non-empty name and one result.
- [ ] A blocked source returns an error the caller can show.

## If it fails

- **The order changes between runs:** `List` returns map values directly; sort by `Name` before you build the result.
- **The local source disappears:** its `Name` is empty; set `SourceInfo{ID: "local", Name: "Local"}`.
- **The blocked source looks healthy:** the fake returns `nil` with the error; return `nil, ErrBlocked` and check `err`.
