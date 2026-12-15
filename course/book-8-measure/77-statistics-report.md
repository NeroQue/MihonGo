# 77. The statistics report

**Time:** 75 min
**Builds on:** [Lesson 57 ,  Progress and history](../book-5-product/57-progress-history.md) and [Lesson 76 ,  Reading events](76-reading-events.md). You need: saved reading events and a fixed clock for tests.

A report answers four questions: how many pages, how many minutes, which days, and how many days in a row. It uses one window: the last 30 days.

The window ends today. Put every event into a UTC date. UTC is the common clock used by servers and tests; it has no daylight-saving jump. Two computers must get the same streak.

## What you build

![77-statistics-report](../images/77-statistics-report.png)

A report is a claim about a period. The period must be written down, or the numbers mean nothing. This report covers the last 30 days, ending today, and answers four questions: how many pages, how many minutes, how many days were active, and how long the current streak is.

The hard part is the day. A timestamp is an instant, and a day is a bucket. Two events at 23:50 and 00:10 belong to different days, and the bucket must not depend on the machine's time zone. So every timestamp is converted to UTC and cut to midnight before it is counted.

The lab computes the report from three events with a fixed clock. The app file is `internal/stats/stats.go`.

## Type this

The program turns a list of events into four numbers: pages, minutes, active days and the current streak. The window is the last 30 days and it ends today. `compute` is a plain function over `events` and `now`, so the same input always gives the same `Report`.

The day is the hard part. `day` cuts a timestamp to midnight in UTC, so an event at 23:50 and one at 00:10 land in different buckets, and no daylight-saving jump moves an event to another date.

Then read the streak walk. It starts at today, or at yesterday when today is empty. It stops at the first day with no events. A single empty day ends the streak, and every active day adds one.

`Event` is one saved record: a series ID, a chapter ID, a time, a page count and a seconds count. `Report` is the answer: the window, one row per day and one row per series. `day` cuts a time to a date, and `compute` fills the report from a list of `Event` and a fixed `now`.

```go
package main

import (
	"fmt"
	"time"
)

type Event struct {
	At    time.Time
	Pages int
}

type Report struct {
	Pages  int
	Streak int
	Days   int
}

func day(t time.Time) time.Time {
	t = t.UTC()
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func compute(events []Event, now time.Time) Report {
	today := day(now)
	from := today.AddDate(0, 0, -29)
	active := map[time.Time]bool{}
	pages := 0
	for _, event := range events {
		d := day(event.At)
		if d.Before(from) || d.After(today) {
			continue
		}
		active[d] = true
		pages += event.Pages
	}

	report := Report{Pages: pages, Days: 30}
	cursor := today
	if !active[cursor] {
		cursor = cursor.AddDate(0, 0, -1)
	}
	for active[cursor] {
		report.Streak++
		cursor = cursor.AddDate(0, 0, -1)
	}
	return report
}

func main() {
	now := time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)
	events := []Event{
		{At: now.AddDate(0, 0, -2), Pages: 2},
		{At: now.AddDate(0, 0, -1), Pages: 2},
		{At: now, Pages: 2},
	}
	report := compute(events, now)
	fmt.Printf("pages=%d streak=%d days=%d\n", report.Pages, report.Streak, report.Days)
}
```

The streak starts today when today has an event. When today is empty, it starts yesterday. Two empty days end the streak at zero. That rule keeps the number useful before you read in the morning.

A session with no pages and no seconds is not activity, so skip it. A session with time but no page turn still counts as reading.

A `SeriesSummary` is one row for one series: its pages, seconds, distinct chapter count and last read time. It is not a widget. The report holds these rows in a slice after the day totals.

## Run this

```bash
go run main.go
```

## See this

```text
pages=6 streak=3 days=30
```

## How it works

### Step 1: `day` removes everything below a date

`day(t)` converts to UTC and rebuilds the time at midnight. Two events on the same date then compare equal, which is what lets `map[time.Time]bool` act as a set of days. Both halves matter. `t.UTC()` drops the machine's zone, and `time.Date` with zero hour, minute and second removes the time inside the day. Skip the cut and every timestamp becomes its own key, so a reader who turns five pages in one evening scores a five-day streak.

### Step 2: the window is inclusive at both ends

`from := today.AddDate(0, 0, -29)` and `d.Before(from)` skip anything older. Thirty days that include today reach back 29 days, not 30. An off-by-one here is invisible in the code and wrong in the report: a reader comparing two weeks sees 31 days in one and 29 in the next. Write the window as one constant, then test both edges. For The statistics report, step Step 2: the window is inclusive at both ends matters because without it the value is wrong and the program fails. ### Step 3: only active days enter the set

`active[d] = true` runs only for events inside the window. A day with no reading is absent from the map, and absent is not the same as zero pages. The streak walk needs that difference. If you pre-filled all thirty days with `false`, the walk cannot tell a quiet day from a day that was never counted, and the streak then ends at the wrong place. The set holds only days that happened.

### Step 4: the streak starts today or yesterday

A reader who has not opened the app yet today still has a streak from yesterday. The walk asks `active[today]` first, and when today has no event it asks `active[yesterday]` instead. Starting at today only breaks every streak at midnight, which is the hour most readers look at the number. One fallback of a single day is enough, because two days of grace would hide a real gap and report a streak that already ended.

### Step 5: the walk stops at the first empty day

`for active[cursor]` counts backwards until a day is missing. A streak is a run of consecutive days, so one gap ends it. Summing every active day would give a total, which answers a different question and flatters the reader. The loop also needs a stop at the window edge, or an old library with a long gap keeps the loop running past the report.

## Your turn

Build the report in small pieces. Each piece has a test before you add the next one.

1. Add `internal/stats/stats.go` with `Day`, `SeriesSummary` and `Report`. Use `time.Time` for every date. **Check:** the package builds and an empty report has 30 day rows.
2. Make `Compute(events, series, now)` return exactly 30 UTC days, ending today. The first day is 29 days before today. **Check:** January 15 gives January 15 as `To` and December 17 as `From`.
3. Fill a title map from the series list. Walk the events once. Skip an event that fails `Validate`, or that falls outside the window. Add its pages and seconds to the matching day and to the totals. **Check:** an event 30 days ago is outside; one 29 days ago is inside.
4. Count active days in a map. Start the streak at today. If today is empty, start at yesterday. Stop at the first empty day. **Check:** today plus yesterday gives 2; two empty days gives 0.
5. Build one series summary per series ID. Count distinct chapter IDs. Keep the last read time. If the title map has no entry, show the ID. **Check:** two chapters by one series count as 2 chapters, not 2 series.
6. Sort the series by pages, largest first. If two are equal, sort by lowercase title, then by ID. **Check:** equal-page series do not swap order between runs.
7. Test an empty report, a three-day streak, a gap, a yesterday-only streak, both window edges, a future event and a series with no title. **Check:** run `go test ./internal/stats`; all cases pass.
8. Add a test with empty IDs and negative counts. **Check:** those events do not change totals, series or streak.

`ReadingReport` in `internal/library/store.go` passes the saved events and series into `Compute`; it does not compute a second report. Inject `now` in every test. Do not call `time.Now` inside `Compute`; the caller passes the clock. Keep the window length in one constant, not in three places.

## Check your work

- [ ] The report has exactly 30 days, in order.
- [ ] A timed session with no page turn still counts as active.
- [ ] A zero-page, zero-second event does not count.
- [ ] Two runs with the same clock and events produce the same series order.

## If it fails

- **The report has 31 days:** count the first and last day once; `from` is today minus 29, not minus 30.
- **The streak is one too high:** do not start at today when today is empty; start at yesterday before the loop.
- **Series order changes between runs:** add the final `SeriesID` tie-breaker; map order is random.
- **Tests pass on one machine and fail on another:** use `time.UTC()` and an injected `now`, not the local clock.

## Next

[Lesson 78 ,  The statistics screen](78-statistics-screen.md)
