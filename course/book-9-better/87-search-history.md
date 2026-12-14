# 87. Search history and suggestions

**Time:** 60 min
**Builds on:** [Lesson 52 — Search debounce](../book-5-product/52-search-debounce.md). You need: the search entry, a submitted query, and the idea that a search box can show old queries before it sends a request.

A search history is a small, bounded list. It is not a log. It holds recent queries so the reader can repeat one, and it drops the oldest query when it is full.

Two rules prevent most bugs. First, trim and collapse whitespace before you compare. Second, compare case-insensitively. `Drama`, `drama` and `  DRAMA ` are the same query to a user. Store one display form, not three.

The history also needs a clear button. A query can contain a private title. Do not write the history to the system log, and do not send it to a source. It belongs in local settings, and the user can erase it.

## What you build

A reader searches for the same three words every week. Typing them again is work the app can remove. A **history** is a short, bounded list of recent queries, newest first, shown under an empty search field.

It is not a log. A log grows without limit and is read once. The history keeps ten or twenty entries, drops the oldest, and moves a repeated query to the front instead of storing it twice.

The app file is `internal/ui/search.go`. The lab adds four queries, one of them in a different case and with extra spaces, and lists the result.

## Type this

The lab keeps three entries. It adds a duplicate with different spacing and case, then removes one entry and clears the rest. Watch the order: the newest query is first.

`New(max)` sets the size limit. `Add` normalizes the text, drops a repeat and pushes the new query to the front. `Remove` returns a boolean, and `Clear` returns the number it removed. You have the search box and its debounce from Lesson 52.

Read `List` at the end. It returns a copy, so a caller cannot change the history by editing the slice it got back.

```go
package main

import (
	"fmt"
	"strings"
)

type History struct {
	max   int
	items []string
}

func New(max int) *History {
	if max < 1 {
		max = 1
	}
	return &History{max: max}
}

func normalize(q string) string {
	return strings.ToLower(strings.Join(strings.Fields(q), " "))
}

func (h *History) Add(q string) {
	q = normalize(q)
	if q == "" {
		return
	}
	for i, old := range h.items {
		if old == q {
			h.items = append(h.items[:i], h.items[i+1:]...)
			break
		}
	}
	h.items = append([]string{q}, h.items...)
	if len(h.items) > h.max {
		h.items = h.items[:h.max]
	}
}

func (h *History) Remove(q string) bool {
	q = normalize(q)
	for i, old := range h.items {
		if old == q {
			h.items = append(h.items[:i], h.items[i+1:]...)
			return true
		}
	}
	return false
}

func (h *History) Clear() int {
	n := len(h.items)
	h.items = nil
	return n
}

func (h *History) List() []string {
	out := make([]string, len(h.items))
	copy(out, h.items)
	return out
}

func main() {
	h := New(3)
	for _, q := range []string{
		"drama",
		"action",
		"DRAMA",
		"  blue   hour ",
		"comedy",
	} {
		h.Add(q)
	}
	fmt.Printf("history=%s\n", strings.Join(h.List(), ", "))
	fmt.Printf("size=%d\n", len(h.List()))

	removed := h.Remove("BLUE HOUR")
	fmt.Printf("removed=%t\n", removed)
	fmt.Printf("size=%d\n", len(h.List()))

	cleared := h.Clear()
	fmt.Printf("cleared=%d\n", cleared)
	fmt.Printf("size=%d\n", len(h.List()))
}
```

`normalize` does three jobs: it trims the ends, collapses runs of spaces and folds case. The loop removes the old copy before the new copy goes to the front. That is why a repeated query moves up instead of appearing twice.

The cap is applied after the insert. A history with `max == 3` can never grow to four entries, even if the user submits quickly.

## Run this

```bash
go run main.go
```

## See this

```text
history=comedy, blue hour, drama
size=3
removed=true
size=2
cleared=2
size=0
```

## How it works

### Step 1: normalize before every comparison

`strings.Fields` splits on any run of spaces and drops the ends, and `ToLower` folds case. `  DRAMA ` and `drama` become one key after that. Comparing raw strings stores both and shows two rows that do the same thing.

### Step 2: a repeat moves to the front

The loop removes the old copy, then the new query is prepended. A version that only skipped the repeat keeps the old position, so the query the reader just used sits at the bottom of the list.

### Step 3: the cap is applied after the insert

`h.items = h.items[:h.max]` runs after the prepend. Trimming before the insert drops the wrong entry when the list is full, and the newest query is the one lost.

### Step 4: `List` returns a copy

A caller that receives the internal slice can `append` to it and write into the history's backing array. `slices.Clone` or `append([]string(nil), ...)` costs a few words and removes the whole class of bug.

### Step 5: history and results are separate stores

An empty field shows history; a typed field shows results. A slow result must not reorder history, and a history hit must not clear the current results. Two lists, one owner each.

## Your turn

Keep the history separate from the search results. A slow request must not reorder the history.

1. Add a `History` type in `internal/ui/search.go`. Give it a maximum size and methods to add, list, remove and clear. Return copies from `List`, so the caller cannot edit the internal slice. **Check:** changing the returned slice does not change the next `List` result.
2. Normalize with `strings.Fields` and `strings.ToLower`. Add the normalized form only. **Check:** `  Blue   Hour ` and `blue hour` produce one entry.
3. Move a repeated query to the front, then apply the cap after every add. A max of zero or a negative number falls back to one. **Check:** after adding `a`, `b`, then `a`, the list starts with `a` and has two entries; four queries in a max-three history leave three.
4. Store the history in `internal/config/config.go` as a normal config field. Load it at startup and save it after a submitted search, not on every keystroke. **Check:** restart the app and the last three queries are still there.
5. Show suggestions under the search entry when it is empty and focused. Limit the visible rows to eight, even if the stored history is larger. **Check:** a history of ten shows eight rows.
6. Let the keyboard choose a suggestion. Up and Down move the highlight; Enter puts the chosen query in the entry and starts one search; Escape closes the list. **Check:** two Down presses choose the second row, and Enter sends one request.
7. Add a clear action with a confirmation. It removes the stored list and closes the suggestion panel. **Check:** after clear, the panel is empty and a restart does not restore the queries.
8. Add tests for empty input, duplicate input, the cap and clear. Run `go test ./...` and `go test -race ./...`. **Check:** both commands exit 0, and no test writes a real config file.

## Check your work

- [ ] The history is bounded and the newest query is first.
- [ ] Case and extra spaces do not create duplicate rows.
- [ ] A returned list cannot mutate the history.
- [ ] Clear removes both the memory list and the saved list.
- [ ] The search entry does not save on every keystroke.
- [ ] No query is written to a log or sent to a source.

## If it fails

- **The history grows past its limit:** apply the cap after the insert, not before it. Check the `max` value that reached the constructor.
- **`Drama` and `drama` both appear:** compare normalized values, and store the normalized value too. Do not compare the raw text.
- **The newest query is last:** prepend it, or move the existing entry to index zero before you cut the slice.
- **A repeated query disappears:** the remove loop and the insert must use the same normalized string.
- **Clear works until restart:** save the empty slice, not only the in-memory field. A nil slice can be omitted by JSON; use an empty slice.
- **Typing one letter fires a request per letter:** keep the existing debounce; history suggestions are local and do not call a source.

## Next

[Lesson 88 — Duplicate merge](88-duplicate-merge.md)
