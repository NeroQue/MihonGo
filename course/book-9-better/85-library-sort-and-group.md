# 85. Library sort and group

**Time:** 60 min
**Builds on:** [Lesson 84 ,  Tags and smart shelves](84-tags-and-smart-shelves.md) and [Lesson 48 ,  Library state and filter](../book-5-product/48-library-state.md). You need: the filtered library rows.

A sort needs a total order. Two series can have the same status, the same unread count and the same title. Without a final tie-breaker, their order can change between runs. Add the series ID last. Then every comparison has one answer, and the list no longer jumps when the reader reloads it.

Use `sort.SliceStable` when the incoming order matters. A stable sort keeps the original order of equal items. That is useful when a second filter has already made a useful order. Use a strict comparator: return true only when the first item must come before the second. Do not use `<=`; equal items would both claim to come first and the sort can produce strange results.

Grouping is a second view over the sorted list. Do not sort a map and expect stable output. Keep a fixed status order, then append each series to its group. The groups inherit the order of the sorted list.

Persist the reader's choice as a small string. On load, parse it with a default. A value from an older build, a hand-edited config or a typo must not crash the library; fall back to the default and keep the rest of the settings.

The lab sorts five series, prints the groups and shows the fallback for an unknown mode.

## What you build

![85-library-sort-and-group](../images/85-library-sort-and-group.png)

The library list has one order: whatever the store returned. A reader with 200 series cannot find anything in it, and the order can change between two loads because the store walks a map.

Sorting fixes the reading order, but only when the comparison answers every pair. Two series can share a status, an unread count and a title. Without one more field, their order depends on the input, and the list jumps under the cursor on reload. The series ID decides that case, and it never changes.

**Sorting** puts a list in order by one rule. A **total order** gives one answer for every pair, including pairs that look equal. A **stable** sort keeps the incoming order of items that compare equal, which is what a second filter wants.

Grouping is a second view over the sorted list. A map holds the groups, but the headings come from a fixed list, so the sections never reorder themselves.

The reader's choice is saved as text. A value from an older build, or a hand-edited config, must not stop the library from opening. `ParseSort` maps anything it does not know to `status`.

`Series` is the row this lesson sorts, and `SortMode` is the saved choice. The app files are `internal/config/config.go` for the mode and `internal/ui/library.go` for the comparison and the groups.

## Type this

The lab sorts five `Series` values and groups them by status. `less` is the one comparison every mode shares: status rank, then unread count, then title, then updated time, then ID. `statusRank` turns a status name into a number, so `ongoing` comes before `paused` instead of following the alphabet.

`SortMode` is the saved choice: a string with three legal values and a default. `ParseSort` turns stored text into a `SortMode` and returns `SortStatus` for anything else, so an old config cannot break the screen.

`titles` joins names for printing. It keeps `main` short and shows the order as one line the reader can check by eye.

Read the output in this order: the full sorted list, one line per group, then the fallback for `bogus`. If the last line prints `bogus`, the parser is casting the string instead of checking it, and a bad config will reach the screen.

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

## How it works

### Step 1: `statusRank` turns a name into a number

`ongoing` ranks 0, `paused` 1, `completed` 2, and any other status 3. Comparing the words would put `completed` first, because `c` comes before `o`. The reader expects active series at the top, so that order is a decision, and this function is where the decision is written down.

The `default` arm matters. A store from an older build can hold a status this lesson never saw. Rank 3 sends that row to the end instead of dropping it or panicking, so one unknown value cannot break the whole list.

### Step 2: `less` answers one pair at a time

`sort.SliceStable` calls `less(sorted[i], sorted[j])` for the pairs it needs. The function returns true only when the first argument must come before the second. Each `if` handles the case where every earlier rule returned equal: status, then unread count (`a.Unread > b.Unread` puts more unread first), then title, then the later update, then `a.ID < b.ID`.

The comparator must be strict. With `<=` on equal items, both directions return true, and the sort then produces a wrong order that changes between runs.

### Step 3: `ToLower` before comparing titles

`strings.ToLower` is applied to both titles before the `<`. A byte comparison puts every capital letter before every lower-case letter, so `Blue Hour` sorts before `ash`, which is the wrong order for a reader looking for titles.

Lower-case is enough here. Trimming spaces or removing accents would be a different rule, and one the reader has not asked for. For Library sort and group, step Step 3: `ToLower` before comparing titles matters because without it the value is wrong and the program fails. ### Step 4: sort a copy, not the store

`sorted := append([]Series(nil), library...)` copies the slice, then `sort.SliceStable` reorders the copy. The store still holds its own slice, and the library screen may read it from another [goroutine](../reference/glossary.md#goroutine). Sorting the shared slice in place is a data race, and `go test -race` fails on it rather than warning.

The copy also leaves `library` in its original order, which is what the printed groups are built from. A sort that writes through to the store would make the demo pass today and lose rows tomorrow.

### Step 5: groups follow a fixed list

The loop walks `[]string{"ongoing", "paused", "completed"}` and appends each match. Ranging over a map would give a different heading order on each run, and the reader would watch the sections move on every redraw.

An empty group is skipped by `if len(group) > 0`, so a library with no paused series shows two headings instead of a third heading with a blank line under it.

The saved mode is read at the edge. `ParseSort` runs once on the config value, and the rest of the screen receives a `SortMode` it can trust. Checking the string inside `less` would repeat the same test on every pair.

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

## Next

[Lesson 86 ,  Bulk actions](86-bulk-actions.md)
