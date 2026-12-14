# 93. Session timer

**Time:** 60 min
**Builds on:** [Lesson 77 — The statistics report](../book-8-measure/77-statistics-report.md) and [Lesson 91 — Chapter read state](91-chapter-read-state.md). You need: reading events, a progress record and a clock you can replace in tests.

A reading session is a length of time, not a pair of timestamps. If you store “started at 19:00” and subtract it from “closed at 20:00”, a clock change, a sleep or a crash can invent an hour that nobody read. Go's `time.Time` values from `time.Now` carry a monotonic reading. Subtraction uses that reading, so it is not affected by a wall-clock adjustment. The lab below uses fixed times so its output is stable; the app uses `time.Now` and the same subtraction.

A session also needs an idle rule. Turning one page and leaving the app open for an hour is not an hour of reading. Activity moves a `last` mark. A tick closes the active part when the gap since the last activity is longer than the idle limit. The timer stops at the idle boundary, not at the tick time, so a late tick cannot add the idle hour.

Only the active total is persisted. Do not save the in-memory `last` time and resume from it after a restart: the computer may have been off for a day. Restore the total in a paused state. The next real activity starts a new segment.

## What you build

The statistics need seconds. A reading session is a length of time, not a pair of wall-clock stamps: a clock change, a sleep or a crash between two stamps invents an hour nobody read.

So the timer accumulates. `Start` records a mark, `Tick` adds the time since the last mark, and an idle gap is capped. The total is a `time.Duration` built from additions, and a long pause adds the cap and ends the session instead of adding an hour.

The app file is `internal/progress/store.go`, where the timer sits beside the saved record. The lab runs a session with one long pause and prints the total.

## Type this

Lesson 91 stores which chapters are read. Time spent needs its own record. `Session` holds three values: the active total, the mark of the last activity and an idle limit. `Start` and `Touch` move the mark forward. `Tick` takes the time since the mark, adds it to the total and moves the mark.

The program drives that with fixed times, so no line depends on the machine. Read the fourth line. The tick at forty minutes finds a gap of thirty, which is longer than the idle limit. It adds the limit and stops. The touch at forty-five begins a new active stretch without adding the idle time.

```go
package main

import (
	"fmt"
	"time"
)

type Session struct {
	total   time.Duration
	last    time.Time
	idle    time.Duration
	running bool
}

func (s *Session) Start(now time.Time) {
	if s.running {
		return
	}
	s.running = true
	s.last = now
}

func (s *Session) Touch(now time.Time) {
	if !s.running {
		s.Start(now)
		return
	}
	gap := now.Sub(s.last)
	if gap > s.idle {
		gap = s.idle
		s.running = false
	}
	if gap > 0 {
		s.total += gap
	}
	s.last = now
}

func (s *Session) Tick(now time.Time) {
	if !s.running {
		return
	}
	gap := now.Sub(s.last)
	if gap > s.idle {
		gap = s.idle
		s.running = false
	}
	if gap > 0 {
		s.total += gap
	}
	s.last = now
}

func (s *Session) Duration() time.Duration {
	return s.total
}

func main() {
	start := time.Date(2026, 4, 1, 19, 0, 0, 0, time.UTC)
	session := &Session{idle: 10 * time.Minute}
	session.Start(start)

	session.Touch(start.Add(5 * time.Minute))
	fmt.Printf("5m: %s running=%t\n", session.Duration(), session.running)

	session.Touch(start.Add(10 * time.Minute))
	fmt.Printf("10m: %s running=%t\n", session.Duration(), session.running)

	session.Tick(start.Add(40 * time.Minute))
	fmt.Printf("40m: %s running=%t\n", session.Duration(), session.running)

	session.Touch(start.Add(45 * time.Minute))
	fmt.Printf("45m: %s running=%t\n", session.Duration(), session.running)
}
```

At five minutes the session has five minutes. At ten it has ten. The tick at forty sees thirty minutes since the last activity. It adds only ten, the idle limit, and stops. The touch at forty-five starts a new segment but does not add the idle gap.

`time.Time.Sub` uses the monotonic reading when both times came from the system clock. That is why elapsed time stays correct if the user changes the wall clock. The lab's fixed `time.Date` values have no monotonic reading, but the arithmetic is the same.

## Run this

```bash
go run main.go
```

## See this

```text
5m: 5m0s running=true
10m: 10m0s running=true
40m: 20m0s running=false
45m: 20m0s running=true
```

## How it works

### Step 1: `now.Sub` uses the monotonic reading

A `time.Time` from `time.Now` carries a monotonic value beside the wall clock. `Sub` uses it, so a clock change during a session does not move the total. Rebuilding a time from year, month and day loses that value, which is why the marks are kept as they arrive.

### Step 2: the idle cap is the rule that keeps the number honest

`if gap > s.idle { gap = s.idle; s.running = false }` turns a two-hour pause into one capped interval and stops the session. A reader who leaves the window open overnight gets two hours of "reading" without this line.

### Step 3: `Touch` starts a session

`Touch` on a stopped timer calls `Start`. A page turn after a break is the reader coming back, and the next interval must begin from that turn. A version that only added to a running timer loses the first interval after every pause.

### Step 4: `Duration` returns what was measured

`Duration()` returns `s.total` and never calls `time.Now`. A getter with a clock in it changes the answer on every read, and two reads in one render disagree. The caller decides when to tick.

### Step 5: the widget sends events, the model owns time

The reader screen calls `Touch` on a page turn and `Tick` from a timer. It does not compute a duration. That split is what lets the whole session run in a test with fixed times, and it keeps the window code free of arithmetic.

## Your turn

Keep the timer out of the widget. The widget sends activity and ticks; the model owns the duration. This course app has models, not a Fyne window. `SeriesScreen` is the small screen model that turns values into display text; your window can render the same row later.

1. Add a session record to `internal/progress/store.go` with the series ID, the chapter ID, the total seconds and the last update time. Do not store a running flag as proof of activity. **Check:** an old record with no session fields loads as zero seconds.

2. Put the timer model in the reader package, next to `internal/reader/state.go`. It needs `Start`, `Touch`, `Tick`, `Pause`, `Duration` and `Reset`. **Check:** a test starts at a fixed time, touches twice and gets the sum of the two active gaps.

3. Call `Touch` on page turns, chapter changes and reader key presses. Do not call it from a render or a frame callback, because redraws would keep a forgotten window alive. **Check:** leaving the window idle for three idle periods adds no time after the last page turn.

4. Run `Tick` once per second while the reader is open. When it returns a paused state, stop the ticker until the next real activity. **Check:** a fake clock advances two idle periods and the total stops at one idle period.

5. Save a checkpoint every 30 seconds and when the reader closes. Save the total as whole seconds or as a duration, not as a start timestamp. On load, restore the session paused. **Check:** close at 4m50s, reopen, and the total is 4m50s; waiting one minute before the first page turn adds nothing.

6. Add a configurable idle limit in `internal/config/config.go`. Accept 30 seconds to 15 minutes; reject zero and negative values. **Check:** an invalid value keeps the last good limit and the reader still runs.

7. In `internal/ui/series.go`, add the session total to the status row that already shows progress. Read the total from the timer model; do not calculate it in the row. **Check:** the row changes only when the model's duration changes, and the chapter values stay the same.

8. Add a test with a five-minute jump forward and a one-minute jump backward in wall time. Use a fake clock that keeps a monotonic step. **Check:** the backward jump never makes the total smaller, and `go test -race ./...` passes.

## Check your work

- [ ] A long idle gap adds only the idle limit.
- [ ] Activity after a pause starts a new segment without the gap.
- [ ] The saved value is a duration, not a start timestamp.
- [ ] A reload restores the total in a paused state.
- [ ] A wall-clock jump cannot change elapsed time.
- [ ] The reader stops its ticker when the session pauses.

## If it fails

- **The total grows while the app is idle:** the UI calls `Touch` from a render. Move activity to page and key handlers only.
- **The first page after a pause adds the whole break:** `Start` or `Touch` sets `last` to the old value. Start a new segment at the current time.
- **The timer jumps after the computer sleeps:** the code uses wall-clock fields or `Unix()` subtraction. Keep `time.Time` values from the same clock and use `Sub`.
- **A reopened reader has a huge session:** the last running time was saved. Save only the total and restore paused.
- **The total loses a few seconds on close:** the last tick has not run. Flush the current segment before you save.
- **The timer runs twice after a restart:** two goroutines both start a ticker. Stop the old ticker before starting a new one and guard the state with a mutex.

## Next

[Lesson 94 — Reader prefetch](94-reader-prefetch.md)
