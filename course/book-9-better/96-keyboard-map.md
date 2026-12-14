# 96. Keyboard map and help

**Time:** 60 min
**Builds on:** [Lesson 56 — Reader input and zoom](../book-5-product/56-reader-input-zoom.md). You need: the reader key handler, the action names it uses, and a way to show a help panel.

A shortcut is a promise. If two actions claim the same key, one of them silently loses. This lesson builds a small registry that owns the promise. It rejects a duplicate key, lists every action in a help table, and gives the reader one place to look when a key does nothing.

The registry is data, not a chain of `if` statements. A registry is one table that answers "which action does this key run?" and "what keys does this action use?". Each action has an ID, a label and one key. The ID is stable; the label can change. The key is the part users see. Store all three so the help panel and the key handler cannot drift apart.

In `course/app`, the key handler is `FromKey` in `internal/reader/input.go`. It turns a key name into an action. The model has no Fyne window; the screen model in `internal/ui/series.go` is where the help rows become text. Keep the registry in the reader package so tests can use it without a window.

## Type this

This program registers three actions and then tries to bind a fourth action to a key that is already taken. The failed bind is the important output. It names both actions, so the reader knows what to change.

```go
package main

import (
	"fmt"
	"sort"
)

type Binding struct {
	Action string
	Label  string
	Key    string
}

type Registry struct {
	byKey map[string]Binding
}

func NewRegistry() *Registry {
	return &Registry{byKey: make(map[string]Binding)}
}

func (r *Registry) Bind(b Binding) error {
	if b.Action == "" || b.Key == "" {
		return fmt.Errorf("action and key are required")
	}
	if old, ok := r.byKey[b.Key]; ok {
		return fmt.Errorf("%s conflicts with %s on %s", b.Action, old.Action, b.Key)
	}
	r.byKey[b.Key] = b
	return nil
}

func (r *Registry) Help() []string {
	keys := make([]string, 0, len(r.byKey))
	for key := range r.byKey {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	rows := make([]string, 0, len(keys))
	for _, key := range keys {
		b := r.byKey[key]
		rows = append(rows, fmt.Sprintf("%s | %s | %s", key, b.Action, b.Label))
	}
	return rows
}

func main() {
	r := NewRegistry()
	actions := []Binding{
		{Action: "previous", Label: "Previous page", Key: "Left"},
		{Action: "next", Label: "Next page", Key: "Right"},
		{Action: "page-down", Label: "Page down", Key: "Space"},
	}
	for _, b := range actions {
		if err := r.Bind(b); err != nil {
			fmt.Println("bind:", err)
		}
	}
	if err := r.Bind(Binding{Action: "toggle-help", Label: "Toggle help", Key: "Space"}); err != nil {
		fmt.Println("conflict:", err)
	}
	fmt.Println("help rows:")
	for _, row := range r.Help() {
		fmt.Println(row)
	}
}
```

The `byKey` map makes the duplicate check O(1). `Help` sorts the keys, so the panel does not jump around after a map read. The failed bind does not change the map. That last detail matters: a rejected shortcut must leave the old one working.

## Run this

```bash
go run main.go
```

## See this

```text
conflict: toggle-help conflicts with page-down on Space
help rows:
Left | previous | Previous page
Right | next | Next page
Space | page-down | Page down
```

## Your turn

Wire the registry into the reader, one layer at a time. Stop at each check.

1. In `internal/reader/input.go`, add a stable `ActionID` string type and constants for previous, next, page-down, zoom-in, zoom-out and help. A named string type stops a display label from being passed where an action ID is required. Keep the existing `Action` value too: the ID is for help and config, while `Action` is what `Apply` consumes. **Check:** `go test ./internal/reader` passes, and a table test proves the six IDs are different.
2. In the same file, add a `KeyBinding` type and a registry with `Bind`, `Lookup` and `Help`. A binding is one row: action ID, label, key and the existing `Action`. Reject an empty action, an empty key and a duplicate key with an error that names both actions. **Check:** binding `next` to `Right` twice returns an error, and `Lookup("Right")` still returns the first binding with its `Action`.
3. Replace the `switch` in `FromKey` with `Lookup`: read the binding and return its `Action`. Keep the direction rule in one function: after lookup, swap `NextPage` and `PrevPage` when `reader.State.Direction == reader.RTL`. The state index is the page counter; no window is needed. **Check:** one table test covers both directions for Left and Right, and `State.Index` changes on each page action.
4. Add a help action. Put `HelpRows` on `SeriesScreen` in `internal/ui/series.go`; it reads `Help` from the same registry and returns one row per key, sorted by key. Do not write a second list in the screen. **Check:** adding a new binding changes both the key lookup and `HelpRows` with no screen edit.
5. In `internal/config/config.go`, add optional key overrides. An override replaces one default key for an action while keeping the action ID. Validate an override before saving: unknown action and duplicate key are errors, not silent replacements. **Check:** save, reload and confirm the override; a bad override leaves the previous config unchanged.
6. Add a conflict test table in `internal/reader` with these cases: same key twice, empty key, empty action, and a valid rebind that removes the old key first. **Check:** every case returns the expected error or binding, and no test opens a window.
7. Run `go test ./...` and `go test -race ./internal/reader ./internal/ui`. Then call `FromKey` for Left, Right, Space and the help key, apply each action to a `reader.State`, and read `SeriesScreen.HelpRows`. **Check:** both commands exit 0, the index follows the RTL setting, and the help rows list exactly those keys.

## Check your work

- [ ] One registry owns both key lookup and the help rows.
- [ ] A duplicate key is rejected, and the old binding still works.
- [ ] Left and Right follow the saved reading direction.
- [ ] The help panel is sorted and contains no duplicate keys.
- [ ] Config overrides round-trip and reject unknown actions.
- [ ] The full test suite and the race detector pass.

## If it fails

- **The help panel has a key that does nothing:** the view still has a second switch or a hard-coded key. Delete it and call `Lookup` for every key event.
- **Right and Left are reversed in RTL mode:** the registry maps physical keys to actions, but the reader still decides direction. Apply the RTL swap after lookup, not before it.
- **A bad override replaces the working key:** validate the whole map into a temporary value first. Assign it to `Config` only after every override passes.
- **The help panel order changes between runs:** you iterate over a map without sorting. Sort the keys before you build the rows.
- **The test passes but the screen ignores the key:** the screen still calls `FromKey` directly or has its own switch. Make the screen call the registry lookup, and keep one direction helper in the reader package.
- **A rebind removes the old key but not the old action:** delete the old key entry and insert the new one in the same validated step; do not keep two entries for one action.
