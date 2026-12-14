# 79. Source health

**Time:** 60 min
**Builds on:** [Lesson 72 — The repository index](../book-7-extend/72-repository-index.md) and [Lesson 73 — Search and chapters](../book-7-extend/73-use-an-extension.md). You need: an installed source and its fetcher.

A source can stop working after it is installed. The app must show that. A source-health check makes one small request and records the time and the error.

The check is not a new source. It is a probe. It does not download a chapter or change the library.

## What you build

An extension can stop working without telling anyone. The site changes a path, a key expires, or the source blocks this app. The search screen then returns nothing, and the reader cannot tell an empty result from a dead source.

A **health check** makes one small request per source and records the outcome. The record has a name, a version, a result, a time and an error. The screen turns that record into one row per source. Nothing is cached as "healthy" for good: each check replaces the last one.

The lab builds three records: one never checked, one healthy, one failed. The app files are `internal/extensions/health.go` and the settings screen that shows the rows.

## Type this

The program builds three health records and prints one row for each. `probe` makes a record from a name, a version and an error. `Health.Row` turns that record into the line the settings screen shows.

A zero time means never checked, and that is a state of its own. It is not a failure and it is not a success, so the row says `not checked`. `State` and `CheckedLabel` are separate methods because the state is a word and the label is a time.

The check is one request. It does not download a chapter and it does not touch the library. The time is printed in UTC with a fixed format, so a test compares text and not a machine's clock. Lesson 72 gave the app its installed source.

```go
package main

import (
	"errors"
	"fmt"
	"time"
)

type Health struct {
	Name      string
	Version   string
	OK        bool
	CheckedAt time.Time
	Err       string
}

func (h Health) State() string {
	if h.CheckedAt.IsZero() {
		return "not checked"
	}
	if h.OK {
		return "ok"
	}
	return "failed"
}

func (h Health) CheckedLabel() string {
	if h.CheckedAt.IsZero() {
		return "not checked"
	}
	return "checked " + h.CheckedAt.UTC().Format("2006-01-02 15:04 UTC")
}

func (h Health) Row() string {
	row := fmt.Sprintf("%s · %s · %s", h.Name, h.Version, h.State())
	if h.State() == "failed" && h.Err != "" {
		row += ": " + h.Err
	}
	checked := h.CheckedLabel()
	if checked == h.State() {
		return row
	}
	return row + " · " + checked
}

func probe(now time.Time, name, version string, err error) Health {
	health := Health{Name: name, Version: version, OK: err == nil, CheckedAt: now}
	if err != nil {
		health.Err = err.Error()
	}
	return health
}

func main() {
	now := time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)
	checks := []Health{
		probe(now, "Example Source", "1.0.0", nil),
		probe(now, "Broken Source", "0.1.0", errors.New("no route")),
		{Name: "Waiting Source", Version: "1.0.0"},
	}
	for _, check := range checks {
		fmt.Println(check.Row())
	}
}
```

The probe records `CheckedAt` even when it fails. The row shows that time in UTC, so two people in different time zones see the same moment. A zero time means the probe has not run; the state is `not checked`, not `failed`.

**Latency** is the time from the start of the probe to its result. It is not the server's response time alone; it includes waiting, the request and the read. Record it even when the result is an error, because a slow failure is still useful.

## Run this

```bash
go run main.go
```

## See this

```text
Example Source · 1.0.0 · ok · checked 2026-01-15 12:00 UTC
Broken Source · 0.1.0 · failed: no route · checked 2026-01-15 12:00 UTC
Waiting Source · 1.0.0 · not checked
```

## How it works

### Step 1: the zero time is a state

`CheckedAt.IsZero()` returns `not checked`, not `failed`. A source installed a second ago has not failed. Showing it as failed teaches the reader to distrust a feature that has not run yet.

### Step 2: the state is derived, not stored

`State()` reads `CheckedAt` and `OK` and returns one of three strings. A stored state string can disagree with its own fields after an edit. A derived one cannot.

### Step 3: the error text goes in the row

A failed row adds `: ` and the error. `failed` alone sends the reader to the docs, while `failed: 403 Forbidden` says the source refused the request. The row is one line because the screen is a list.

### Step 4: the label is fixed-width UTC

`Format("2006-01-02 15:04 UTC")` gives the same text in every time zone. The layout string is a Go reference time, not a mask: `15` is the hour in 24-hour form and `04` is minutes.

### Step 5: `probe` turns one request into one record

`probe` takes the clock, the name, the version and an error, and returns a `Health`. A nil error means `OK`. Keeping the request out of this function is what lets a test build every state without a network.

## Your turn

Test each layer before you connect the next one.

1. Add `internal/extensions/health.go`. Define `Health` with the source ID, name, OK flag, checked time, error text and latency. **Check:** the package builds with the new type.
2. Add `HealthChecker` with a `Fetcher`, an injected `Now` and a query. For each manifest, build a `Source`, call `Search`, and record the result. **Check:** one healthy fake returns `OK` and a checked time.
3. If `Fetcher` is nil, return a row with `health: no fetcher` and the checked time. Do not call a method on nil. **Check:** the nil-fetcher test returns an error row, not a panic.
4. Test one healthy source, one fetcher error and the nil fetcher. Use a fixed clock. No test may use the network. **Check:** `go test ./internal/extensions` passes with the network off.
5. Add `SourceHealth` in `internal/ui/health.go`. It needs `Installed`, `OK`, `CheckedAt` and `Err` in addition to the name and version. **Check:** a row built from a manifest keeps its name and version.
6. Add `State` and `Row`. The row must show `ok`, `failed: error` or `not checked`, then `checked YYYY-MM-DD HH:MM UTC`. **Check:** a zero `CheckedAt` gives `not checked`, not `failed`.
7. In `SettingsScreen.Sources`, join the installed list to the checks. A failed source must stay in the list. If no fetcher is configured, show every installed source as `not checked`. **Check:** one failed source still has one row.
8. In the demo, pass a fixed clock to the checker and print the first row. **Check:** two runs print the same checked time and the same row.

## Check your work

- [ ] The healthy row ends with a real checked time.
- [ ] The failed row keeps the error text and the checked time.
- [ ] A source with no probe says `not checked`.
- [ ] A missing fetcher does not panic.
- [ ] Removing a source removes its row.
- [ ] `go test ./internal/extensions ./internal/ui` passes without a network.

## If it fails

- **The time changes on every run:** inject `Now` in the test and the demo. Do not call `time.Now` inside the row formatter.
- **A failed source disappears:** build `SourceHealth` from the installed manifests, not from the check results.
- **The state says `failed` before any probe:** check `CheckedAt.IsZero()` before the `OK` branch.
- **A nil pointer panic:** test `Fetch == nil` before `NewSource(...).Search`.

## Next

[Lesson 80 — Wire the screens](80-wire-screens.md)
