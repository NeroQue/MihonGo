# 79. Source health

**Time:** 60 min
**Builds on:** [Lesson 72 ,  The repository index](../book-7-extend/72-repository-index.md) and [Lesson 73 ,  Search and chapters](../book-7-extend/73-use-an-extension.md). You need: an installed extension and the engine probe.

A source can stop working after it is installed. The app must show that. A source-health check makes one small request and records the time and the error.

The check is not a new source. It is a probe. It does not download a chapter or change the library.

## What you build

![79-source-health](../images/79-source-health.png)

An extension can stop working without telling anyone. The site changes a path, a key expires, or the source blocks this app. The search screen then returns nothing, and the reader cannot tell an empty result from a dead source.

A **health check** makes one small request per source and records the outcome. The record has a name, a version, a result, a time and an error. The screen turns that record into one row per source. Nothing is cached as "healthy" for good: each check replaces the last one.

The lab builds three records: one never checked, one healthy, one failed. The app keeps the engine probe in `internal/engine/status.go` and the row in `internal/ui/health.go`.

The app splits the same idea over two packages, and the tasks name both. `Status` and `Probe` go in `internal/engine/status.go`; `Probe` holds a `Client` and a clock function in `Now`. `SourceHealth` goes in `internal/ui/health.go` and holds what the settings row needs: the source name, its flag, the checked time and the error. The lab's `probe` is the small version of the checker without the network.

## Type this

The program builds three health records and prints one row for each. `probe` makes a record from a name, a version and an error. `Health.Row` turns that record into the line the settings screen shows.

A zero time means never checked, and that is a state of its own. It is not a failure and it is not a success, so the row says `not checked`. `State` returns the word, and `CheckedLabel` returns the time. Two methods, because one line needs both and a test needs each one alone.

The check is one request. It does not download a chapter and it does not touch the library. The time is printed in UTC with a fixed format, so a test compares text and not a machine's clock. Lesson 72 gave the app its installed extension.

`Health` is one source and one result: the name, the version, when it was last checked and whether it worked. `probe` builds that record from a clock, a name, a version and an error. `State` returns the word, `CheckedLabel` returns the time, and `Row` joins them into the line the screen shows.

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

`CheckedAt.IsZero()` returns `not checked`, not `failed`. A source that was installed a second ago has not failed, and showing it as failed teaches the reader to distrust a check that never ran. The zero value of `time.Time` is the one marker Go gives you for free, so use it instead of adding a `bool` that can contradict the date. 

### Step 2: the state is derived, not stored

`State()` reads `CheckedAt` and `OK` and returns one of three strings. Nothing writes that string into the record. A stored state can disagree with its own fields after an edit, for example when a retry sets `OK` but forgets the label. A derived one cannot disagree with itself, and a new state needs one place to change. 

### Step 3: the error text goes in the row

A failed row adds `: ` and the error. `failed` alone sends the reader to the docs, while `failed: 403 Forbidden` says the source refused the request and points at the key. The row stays one line because the settings screen is a list, and a wrapped error would push the next source out of view. 

### Step 4: the label is fixed-width UTC

`Format("2006-01-02 15:04 UTC")` gives the same text in every zone. The layout is a Go reference time, not a mask: `15` is the hour in 24-hour form and `04` is minutes. A local format with `3:04 PM` makes two machines print different rows for one check, and a test then fails depending on where it runs. 

### Step 5: `probe` turns one request into one record

`probe` takes the clock, the name, the version and an error, and returns a `Health`. A nil error means `OK`, and a non-nil one keeps its text. The network call stays outside this function, which is what lets a test build every state, including a failure, without a server. Pass the clock in, so the printed minute is fixed and not the moment of the test run.

### Step 6: the row is built for a list

`Row()` returns one line, and the settings screen is the only place it goes. That screen stacks one row per source, so a second line per source doubles the height and pushes the next source below the fold. Keep the newline out of the row and let the list own the layout. A row that is one string is also the piece a test can compare, which is why the lab prints it instead of drawing it.

## Your turn

Test each layer before you connect the next one.

1. Add `internal/engine/status.go`. Define `Status` with the engine address, a reachable flag, the error text, the checked time and the source list. **Check:** the package builds with the new type.
2. Add `Probe` with a `Client` and an injected `Now`. `Check` calls `Client.Sources` and records the result. **Check:** a fake engine with one source returns `Reachable` and a checked time.
3. If `Client` is nil, return a status with `no engine client` and the checked time. Do not call a method on nil. **Check:** the nil-client test returns an error, not a panic.
4. Test one reachable engine, one error reply and the nil client. Use a fixed clock and a fake engine. No test may use the network. **Check:** `cd course/app && go test ./internal/engine` passes with the network off.
5. Add `SourceHealth` in `internal/ui/health.go`. It needs `Installed`, `OK`, `CheckedAt` and `Err` in addition to the name and version. **Check:** a row built from an engine source keeps its name and version.
6. Add `State` and `Row`. The row must show `ok`, `failed: error` or `not checked`, then `checked YYYY-MM-DD HH:MM UTC`. **Check:** a zero `CheckedAt` gives `not checked`, not `failed`.
7. In `SettingsScreen.Sources`, read the engine status and one row per source. A failed source must stay in the list, and an unreachable engine gives zero rows plus an engine row that carries the error. **Check:** one failed source still has one row.
8. In the demo, pass a fixed clock to the probe and print the first source row. **Check:** two runs print the same checked time and the same row.

## Check your work

- [ ] The healthy row ends with a real checked time.
- [ ] The failed row keeps the error text and the checked time.
- [ ] A source with no probe says `not checked`.
- [ ] A missing client does not panic.
- [ ] Removing a source removes its row.
- [ ] `cd course/app && go test ./internal/engine ./internal/ui` passes without a network.

## If it fails

- **The time changes on every run:** inject `Now` in the test and the demo. Do not call `time.Now` inside the row formatter.
- **A failed source disappears:** build `SourceHealth` from the engine's source list, not from the check results.
- **The state says `failed` before any probe:** check `CheckedAt.IsZero()` before the `OK` branch.
- **A nil pointer panic:** test `Fetch == nil` before `NewSource(...).Search`.

## Next

[Lesson 80 ,  Wire the screens](80-wire-screens.md)
