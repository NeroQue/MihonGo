# 85. Library sort and group

**Time:** 60 min
**Builds on:** [Lesson 84 — Tags and smart shelves](84-tags-and-smart-shelves.md) and [Lesson 48 — Library state and filter](../book-5-product/48-library-state.md). You need: the filtered library rows.

A sort needs a total order. Two series can have the same status, the same unread count and the same title. Without a final tie-breaker, their order can change between runs. Add the series ID last. Then every comparison has one answer, and the list no longer jumps when the reader reloads it.

Use `sort.SliceStable` when the incoming order matters. A stable sort keeps the original order of equal items. That is useful when a second filter has already made a useful order. Use a strict comparator: return true only when the first item must come before the second. Do not use `<=`; equal items would both claim to come first and the sort can produce strange results.

Grouping is a second view over the sorted list. Do not sort a map and expect stable output. Keep a fixed status order, then append each series to its group. The groups inherit the order of the sorted list.

Persist the reader's choice as a small string. On load, parse it with a default. A value from an older build, a hand-edited config or a typo must not crash the library; fall back to the default and keep the rest of the settings.

The lab sorts five series, prints the groups and shows the fallback for an unknown mode.

## Type this

```go
package main

import (
	"fmt"
	"sort"
	"strings"
)

type Series struct {
	ID      string
	Title   string
	Status  string
	Unread  int
	Updated int
}

func statusRank(status string) int {
	switch status {
	case "ongoing":
		return 0
	case "paused":
		return 1
	case "completed":
		return 2
	default:
		return 3
	}
}

func less(a, b Series) bool {
	ra, rb := statusRank(a.Status), statusRank(b.Status)
	if ra != rb {
		return ra < rb
	}
	if a.Unread != b.Unread {
		return a.Unread > b.Unread
	}
	at, bt := strings.ToLower(a.Title), strings.ToLower(b.Title)
	if at != bt {
		return at < bt
	}
	if a.Updated != b.Updated {
		return a.Updated > b.Updated
	}
	return a.ID < b.ID
}

func titles(series []Series) string {
	names := make([]string, 0, len(series))
	for _, item := range series {
		names = append(names, item.Title)
	}
	return strings.Join(names, ", ")
}

type SortMode string

const (
	SortStatus SortMode = "status"
	SortTitle  SortMode = "title"
	SortUnread SortMode = "unread"
)

func ParseSort(value string) SortMode {
	switch SortMode(value) {
	case SortTitle, SortUnread:
		return SortMode(value)
	default:
		return SortStatus
	}
}

func main() {
	library := []Series{
		{ID: "blue", Title: "Blue Hour", Status: "ongoing", Unread: 2, Updated: 5},
		{ID: "salt", Title: "Salt", Status: "ongoing", Unread: 0, Updated: 9},
		{ID: "orbit", Title: "Orbit", Status: "paused", Unread: 4, Updated: 3},
		{ID: "ash", Title: "Ash", Status: "ongoing", Unread: 2, Updated: 7},
		{ID: "beta", Title: "Beta", Status: "completed", Unread: 1, Updated: 4},
	}
	sorted := append([]Series(nil), library...)
	sort.SliceStable(sorted, func(i, j int) bool {
		return less(sorted[i], sorted[j])
	})
	fmt.Println("sorted:", titles(sorted))

	for _, status := range []string{"ongoing", "paused", "completed"} {
		var group []Series
		for _, item := range sorted {
			if item.Status == status {
				group = append(group, item)
			}
		}
		if len(group) > 0 {
			fmt.Printf("%s: %s\n", status, titles(group))
		}
	}

	fmt.Println("invalid sort fallback:", ParseSort("bogus"))
}
```

The comparator checks status first, then unread count, then title, then updated time, then ID. Each field answers a different question. The ID is not visible in the list, but it decides the rare exact tie.

`ParseSort` returns `SortStatus` for an empty or unknown value. That is a shared default, not a silent guess about what the reader meant. If the saved value is `title`, it returns `title`; if it is `bogus`, it returns `status`.

## Run this

```bash
go run main.go
```

## See this

```text
sorted: Ash, Blue Hour, Salt, Orbit, Beta
ongoing: Ash, Blue Hour, Salt
paused: Orbit
completed: Beta
invalid sort fallback: status
```

## Your turn

Sort a copy, never the store's slice. The library screen may read the same slice from another goroutine.

1. Add a persisted sort field to `internal/config/config.go`. Its zero value must be valid; use `status` as the default. **Check:** load a config with no sort field and it returns the default without an error.
2. Add `SortMode` constants and a parser in `internal/ui/library.go`, beside `SortKey`. Accept only the three known values and return the default for anything else. **Check:** `ParseSort("unread")` returns `unread`; `ParseSort("bogus")` returns `status`.
3. In `internal/ui/library.go`, copy the filtered rows before sorting. Sort the copy with `sort.SliceStable`. **Check:** the stored slice order is unchanged after rendering.
4. Put the tie-breakers in one comparator: status rank, unread count, lower-case title, updated time, then ID. **Check:** two series with equal titles and unread counts still have a fixed order after two renders.
5. Build groups from the sorted list in a fixed status order. Do not iterate a map. **Check:** ongoing, paused and completed groups always print in that order.
6. Save the chosen sort when the reader changes it. Reload the screen and use the saved choice. **Check:** choose `title`, restart, and the menu shows `title` with the same list.
7. Add tests for an unknown saved value, equal titles, equal unread counts and an empty library. **Check:** each test has a deterministic result and no panic.
8. Run the sort tests, then the full app tests and the race detector, and compare the demo. **Check:** the tie-breaker, unknown-mode and empty-library tests pass; the full suite exits 0; the demo is unchanged.

## Check your work

- [ ] The comparator is strict and has a final ID tie-breaker.
- [ ] Sorting uses a copy, not the store's slice.
- [ ] Groups follow a fixed status order.
- [ ] An unknown saved sort falls back without an error dialog.
- [ ] The chosen sort survives a restart.

## If it fails

- **The list changes between runs:** two equal items have no final tie-breaker. Compare the IDs after the visible fields.
- **The store's order changes after a render:** the code sorted the shared slice in place. Copy it first.
- **Groups print in a random order:** the code ranges over a map. Use a fixed status slice and append the matches.
- **The app crashes on an old config:** the parser casts the string without a default. Return `SortStatus` for an empty or unknown value.
- **Two rows swap when their unread counts are equal:** the comparator returns true for both directions. Use a strict `<` chain, not `<=`.
