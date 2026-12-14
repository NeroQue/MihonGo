# 48. Library state and filter

**Time:** 60 min
**Builds on:** [Lesson 36 — The first library screen](../book-3-core/36-first-library-rows.md) and [Lesson 47 — The router](47-router.md). You need: the series list and the screen stack.

## Type this

The screen keeps every series in `All`. A pure function makes `Shown` from `All` plus the query, filter and sort. A **filter** removes items that do not match. A **sort** changes their order. `slices.SortFunc` compares two items and returns a negative, zero or positive number.

A **finished flag** is a yes/no value that says the reader reached the end. It is separate from the unread count. `Origin` says whether a series is local or remote. A zero `LastRead` time means the series was never read; keep it last.

In the app, this is `internal/ui/library.go`.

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

## Your turn

Add one rule and one test before you add the next rule.

1. Add `FilterOnline` to the app filter. It keeps only remote series. **Check:** a list with one local and one remote series returns the remote series and no error.
2. Add `SortLastRead`. Sort newest first. **Check:** three fixed dates print newest, middle, oldest. A zero time goes last.
3. Make the unread filter use the finished flag as well as the count. Add the flag to the series row used by `Apply`, or pass a progress map into the filter; keep one source of truth. **Check:** a finished series with `Unread: 1` does not appear in the unread list.
4. Add table cases for an empty query, a lower-case query and a query with a leading space. **Check:** `"  Blue "` finds `Blue Hour`, and an empty query returns every series.

## Check your work

- [ ] The online filter returns only remote series.
- [ ] Last-read order is newest first and zero dates go last.
- [ ] A finished series is never in the unread list.
- [ ] Query matching ignores case and outer spaces.

## If it fails

- **A zero date appears first:** compare zero times before the main sort and put them at the end.
- **The unread list is empty:** check both `Unread` and the finished flag; do not use one as a substitute for the other.
- **A filter removes everything:** print each series origin and filter value before the `continue`; one enum value is probably wrong.
- **The test order changes between runs:** use fixed dates and a stable title tie-break. Do not use `time.Now` in the test.
