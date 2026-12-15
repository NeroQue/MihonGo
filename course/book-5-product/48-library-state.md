# 48. Library state and filter

**Time:** 60 min
**Builds on:** [Lesson 36 ,  The first library screen](../book-3-core/36-first-library-rows.md) and [Lesson 47 ,  The router](47-router.md). You need: the series list and the screen stack.

## What you build

![48-library-state](../images/48-library-state.png)

The library screen from Lesson 36 shows every series in the store, in the order the store gives them. That order comes from a map, so it changes between runs. The reader cannot find anything in a list that moves.

This lesson gives the screen one state and one pure function. The state holds every series the reader owns. The function takes that state plus a query, a filter and a sort key, and returns the list to draw. Nothing else changes the drawing.

A **pure function** returns the same result for the same input and changes nothing outside itself. That property is what makes the library testable: a table of inputs and expected titles proves the filter, without a window and without a store.

In the app, this is `internal/ui/library.go`.

## Type this

Three small types describe the reader's choices. `Filter` is what to show: everything, only unread, only local. `SortKey` is the order: by title, by date added, by last read. `Origin` says where a series came from: a folder on this machine, or a source online.

Each type is an `int` with named constants. `iota` numbers the constants from zero upward. Named values read better than `2`, and the compiler still works with plain numbers underneath.

`Series` is the row the function reads: a title, an origin, an unread count and two dates. `apply` is the pure function that takes the whole state plus the three choices and returns the rows to draw.

Two rules in `apply` matter. The query is trimmed and lower-cased before it is compared, so `"  Blue "` finds `Blue Hour`. The sort compares lower-case titles as well, so `blue` and `Blue` do not split the list into two blocks.

Get either rule wrong and the list looks broken in a way the reader cannot describe: a search for a title they can see returns nothing, or the list has two alphabetical runs with the same letter.

```go
package main

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

type Origin int

const (
	Local Origin = iota
	Remote
)

type Series struct {
	Title    string
	Origin   Origin
	Unread   int
	AddedAt  time.Time
	LastRead time.Time
}

type SortKey int

const (
	ByTitle SortKey = iota
	ByAdded
	ByLastRead
)

type Filter int

const (
	All Filter = iota
	OnlyUnread
	OnlyLocal
)

func apply(list []Series, query string, f Filter, s SortKey) []Series {
	q := strings.ToLower(strings.TrimSpace(query))
	out := make([]Series, 0, len(list))
	for _, series := range list {
		if q != "" && !strings.Contains(strings.ToLower(series.Title), q) {
			continue
		}
		if f == OnlyUnread && series.Unread == 0 {
			continue
		}
		if f == OnlyLocal && series.Origin != Local {
			continue
		}
		out = append(out, series)
	}
	slices.SortFunc(out, func(a, b Series) int {
		switch s {
		case ByAdded:
			return b.AddedAt.Compare(a.AddedAt)
		case ByLastRead:
			return b.LastRead.Compare(a.LastRead)
		default:
			return strings.Compare(strings.ToLower(a.Title), strings.ToLower(b.Title))
		}
	})
	return out
}

func main() {
	day := time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC)
	all := []Series{
		{Title: "Paper Moon", Origin: Local, Unread: 0, AddedAt: day},
		{Title: "Blue Hour", Origin: Remote, Unread: 3, AddedAt: day.Add(time.Hour)},
		{Title: "Green Road", Origin: Local, Unread: 1, AddedAt: day.Add(2 * time.Hour)},
	}
	for _, s := range apply(all, "", OnlyUnread, ByTitle) {
		fmt.Println("unread:", s.Title)
	}
	for _, s := range apply(all, "road", All, ByTitle) {
		fmt.Println("search:", s.Title)
	}
	for _, s := range apply(all, "", All, ByAdded) {
		fmt.Println("added:", s.Title)
	}
}
```

## Run this

```bash
go run main.go
```

## See this

```text
unread: Blue Hour
unread: Green Road
search: Green Road
added: Green Road
added: Blue Hour
added: Paper Moon
```

## How it works

### Step 1: three types with names

```go
const (
	Local Origin = iota
	Remote
)
```

`iota` starts at 0 and adds one per line inside the block. `Local` is 0 and `Remote` is 1. The type on the first line sets the type for the rest of the block.

Named constants do two jobs. They make a call readable: `OnlyUnread` says more than `1`. They also give the compiler a chance to catch a wrong type, while a bare `int` would pass anywhere.

### Step 2: a new slice, never the input

```go
out := make([]Series, 0, len(list))
```

`make` with two arguments creates a slice with a length of 0 and room for `len(list)` items. Room is not length: `len(out)` is 0, and `append` can fill the space without reallocating.

Writing to a fresh slice is the rule that keeps `apply` pure. The caller's list stays as it was, so a second call with a different filter sees the same input. A function that sorted the caller's slice in place would break the first screen that called it.

### Step 3: three ways to skip a series

```go
if q != "" && !strings.Contains(strings.ToLower(series.Title), q) {
	continue
}
```

`continue` jumps to the next item in the loop. The three checks read as a list of reasons to drop a series: the query is not in the title, the unread filter wants a count above zero, the local filter wants a local origin.

The order matters for speed, not for correctness. The query check rejects most series in a large library, so it comes first and the cheaper comparisons run on fewer items.

An empty query is a special case: `strings.Contains(title, "")` is always true, so the `q != ""` guard is only there to save work.

### Step 4: why trim before lower-case

```go
q := strings.ToLower(strings.TrimSpace(query))
```

`TrimSpace` removes spaces, tabs and newlines at both ends. `ToLower` folds case. Do both once, before the loop, instead of once per series.

The same treatment is not applied to the stored title until the comparison, because the title must keep its real spelling on screen. The comparison uses a lower-case copy of each title and throws it away.

### Step 5: a comparator returns a sign

```go
return b.AddedAt.Compare(a.AddedAt)
```

`Compare` returns -1, 0 or 1, and `SortFunc` uses that sign to order two items. The argument order is the whole trick: `a.Compare(b)` sorts oldest first, and `b.Compare(a)` sorts newest first.

A wrong sign does not break the sort. It reverses it, which looks correct until the reader notices that the newest series is at the bottom.

For titles, `strings.Compare` on lower-case copies gives alphabetical order. `SortFunc` is not stable: two equal titles may swap places between runs. If the order must repeat, add a tie-break such as the series ID. `slices.SortStableFunc` keeps the input order for equal items and costs a little more.

### Step 6: the date that is not there

`LastRead` is the zero time for a series that was never read. The zero time is year 1, so a plain comparison puts it before every real date, which is the wrong end of the list when sorting newest first.

The fix belongs in the comparator: send zero values to the end before comparing. This lab prints only title and added order, so the bug does not show here. `Your turn` adds the last-read sort and the test that catches it.

### Step 7: fixed dates make the output readable

```go
day := time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC)
```

`time.Date` builds an exact instant from year, month, day, hour, minute, second, nanosecond and location. `day.Add(time.Hour)` makes the next one.

`time.Now()` would make the output different on every run and hide a wrong sort order. Fixed dates make the three printed lines a proof: added order is newest first, and the names are in the expected order.

## Your turn

Add one rule and one test before you add the next rule.

1. Add `FilterOnline` to the app filter. It keeps only remote series. **Check:** a list with one local and one remote series returns the remote series and nothing else.
2. Add `SortLastRead`, newest first, with the zero time last. **Check:** three fixed dates print newest, middle, oldest, and a series with no last-read date prints after all three.
3. Make the unread filter respect a finished flag as well as the count. Add the flag to the series row used by `apply`, and keep one source of truth for "finished". **Check:** a finished series with `Unread: 1` does not appear in the unread list.
4. Add table cases for an empty query, a lower-case query and a query with a leading space. **Check:** `"  Blue "` finds `Blue Hour`, and an empty query returns every series.
5. Move the three calls in `main` into a test in `internal/ui/library.go` and delete the prints. **Check:** `go test ./internal/ui` passes, and a deliberately wrong filter makes one case fail.

## Check your work

- [ ] The online filter returns only remote series.
- [ ] Last-read order is newest first, and zero dates go last.
- [ ] A finished series is never in the unread list.
- [ ] Query matching ignores case and outer spaces.
- [ ] `apply` does not change the list it was given.

## If it fails

- **A zero date appears first:** the comparator sends the zero time to the front. Test `IsZero` before the main comparison and return the opposite sign there.
- **The unread list is empty:** the filter checks `Unread` and the finished flag with `||` instead of `&&`, or uses one as a substitute for the other. Print both values inside the loop.
- **A filter removes everything:** print each series origin and the filter value before the `continue`. One constant is probably the wrong number.
- **The test order changes between runs:** the test uses `time.Now` or an unordered map. Use fixed dates and a title tie-break.
- **The list starts with empty rows:** `make([]Series, 0, len(list))` was written as `make([]Series, len(list))`. That slice already holds `len(list)` zero-value series, so the real ones are appended after them. Keep the length at 0 and pass the size as the capacity.

## Next

[Lesson 49 ,  The library screen](49-library-screen.md)
