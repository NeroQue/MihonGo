# 92. Reading goals

**Time:** 75 min
**Builds on:** [Lesson 77 ,  The statistics report](../book-8-measure/77-statistics-report.md) and [Lesson 91 ,  Chapter read state](91-chapter-read-state.md). You need: page events with timestamps and the read-state rule.

## What you build

![92-reading-goals](../images/92-reading-goals.png)

"Twenty pages a day" sounds like one number and hides three decisions: where a day starts, where a week starts, and what a partial day should say before noon.

`Goal` holds the daily count, the weekly count and a location. `Entry` is one reading event with a time and a page count. `dayKey` turns a time into a local date string, and that string is the bucket. `startOfWeek` finds Monday in that location, and `report` adds the entries into today and into this week and says whether the day has ended yet.

The location is stored, not read from the computer. A reader who travels must keep the same day boundary, and two users in different zones must not disagree about which day a page belongs to.

A partial day reports progress without calling the goal failed. A goal judged at ten in the morning is a goal the reader learns to ignore, and then the feature is dead.

The app files are `internal/config/config.go` for the two numbers and `internal/stats/stats.go` for the count. The lab counts three entries against a fixed clock and a fixed zone.

## Type this

The lab counts entries against a fixed clock and a fixed zone. `Goal` holds the daily number, the weekly number and the location, and `Entry` is one event with a time and a page count.

`dayKey` formats a time in the goal's zone as `2006-01-02`, and `report` compares that string with today's key. `startOfWeek` walks back to Monday with `AddDate`, and the week ends seven days later, so next Monday is excluded from this week.

`report` returns today's pages, this week's pages, and whether the day is still open. The clock in `main` reads 10:00, so the day is partial and the report says so instead of failing the goal.

Read `dayKey` last and check the zone argument. The date moves when the zone changes, and that shift is the bug this lesson exists to prevent.


```go
package main

import (
	"fmt"
	"time"
)

type Goal struct {
	Daily  int
	Weekly int
	Loc    *time.Location
}

type Entry struct {
	At    time.Time
	Pages int
}

func dayKey(t time.Time, loc *time.Location) string {
	return t.In(loc).Format("2006-01-02")
}

func startOfWeek(t time.Time, loc *time.Location) time.Time {
	local := t.In(loc)
	offset := (int(local.Weekday()) + 6) % 7
	local = local.AddDate(0, 0, -offset)
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc)
}

func report(g Goal, entries []Entry, now time.Time) (today, week int, partial bool) {
	todayKey := dayKey(now, g.Loc)
	start := startOfWeek(now, g.Loc)
	end := start.AddDate(0, 0, 7)

	for _, entry := range entries {
		local := entry.At.In(g.Loc)
		if dayKey(local, g.Loc) == todayKey {
			today += entry.Pages
		}
		if !local.Before(start) && local.Before(end) {
			week += entry.Pages
		}
	}

	localNow := now.In(g.Loc)
	midnight := time.Date(localNow.Year(), localNow.Month(), localNow.Day()+1, 0, 0, 0, 0, g.Loc)
	return today, week, localNow.Before(midnight)
}

func main() {
	loc := time.FixedZone("UTC-5", -5*60*60)
	goal := Goal{Daily: 20, Weekly: 100, Loc: loc}
	now := time.Date(2026, 3, 10, 15, 0, 0, 0, time.UTC)

	entries := []Entry{
		{At: time.Date(2026, 3, 8, 2, 0, 0, 0, time.UTC), Pages: 10},
		{At: time.Date(2026, 3, 9, 2, 0, 0, 0, time.UTC), Pages: 10},
		{At: time.Date(2026, 3, 10, 2, 0, 0, 0, time.UTC), Pages: 8},
		{At: time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC), Pages: 12},
		{At: time.Date(2026, 3, 10, 14, 30, 0, 0, time.UTC), Pages: 2},
	}

	today, week, partial := report(goal, entries, now)
	fmt.Printf("today %s: %d/%d\n", dayKey(now, loc), today, goal.Daily)
	fmt.Printf("week %s: %d/%d\n", startOfWeek(now, loc).Format("2006-01-02"), week, goal.Weekly)
	fmt.Printf("partial day: %t\n", partial)
	fmt.Printf("daily met: %t\n", today >= goal.Daily)
	fmt.Printf("weekly met: %t\n", week >= goal.Weekly)
}
```

The entry at 02:00 UTC on 9 March is 21:00 on 8 March in the fixed zone. It belongs to Sunday, not Monday. The two entries on 10 March add 12 and 2 pages to the daily total. The Monday entry adds 8 to the week. The result is 14 pages today and 22 pages this week. The day is partial, so 14 of 20 is not a failure.

The fixed zone keeps this lab reproducible. In the app, the user chooses a real location name. `time.LoadLocation` reads a zone name such as `Europe/Berlin` from the system zone database and returns that location. Call it when loading settings and keep the location on the goal, not on every page event. Store the event time in UTC.

## Run this

```bash
go run main.go
```

## See this

```text
today 2026-03-10: 14/20
week 2026-03-09: 22/100
partial day: true
daily met: false
weekly met: false
```

## How it works

### Step 1: the day key is a string, not a time

`t.In(loc).Format("2006-01-02")` gives one key per calendar day in one zone. Comparing formatted strings is cheaper than cutting times to midnight, and it cannot drift by an hour when the zone has a daylight-saving change.

The zone comes from the goal, so the same timestamp lands in the same bucket for every reader with that goal. Reading the computer's offset instead would move a page read at 02:00 UTC onto a different local day for two users, and their counts would disagree.

### Step 2: the week starts on Monday

`(int(local.Weekday()) + 6) % 7` maps Sunday to 6 and Monday to 0, and `AddDate(0, 0, -offset)` walks back to Monday. A week that starts on Sunday in one place and Monday in another makes the weekly number disagree with the calendar the reader uses.

`time.Date` then rebuilds midnight in that location rather than subtracting hours. A day can be 23 or 25 hours long when the clocks change, and hour arithmetic fails on exactly those two days.

### Step 3: the week has an end as well as a start

`end := start.AddDate(0, 0, 7)` excludes entries from next week. Without the end, an entry dated next Monday counts in this week as well as the next one, and the weekly total grows by a day that has not happened.

The comparison is `!local.Before(start) && local.Before(end)`, which includes midnight on Monday and excludes midnight on the next Monday. Using `<=` on the end would count one page twice in two different weeks.

### Step 4: `partial` is a state, not an excuse

`report` returns `partial` when the day is still running. The screen shows `14 of 20 pages` and not `goal missed`. A goal that reports failure at ten o'clock is a goal the reader stops reading, and a number nobody reads fails at the one job it had.

The flag is computed from `now` and the next midnight in the goal's zone, so it stays correct across a zone change and across a clock change.

### Step 5: zero means no goal

`Daily: 0` is a valid config and means the reader set nothing. A negative or absurd value is rejected at the config boundary, so the report never divides by a goal that cannot exist.

Validation belongs to the loader, and `report` trusts its input. Two places validating the same number is how the two rules drift apart, and then a saved value passes one check and fails the other.

## Your turn

The goal belongs in settings, the page events belong in progress or stats, and the screen only formats the result. Keep those owners separate.

1. Add `DailyGoal` and `WeeklyGoal` to `internal/config/config.go`. Use zero for “no goal”. Validate that a negative value is rejected and that a value above 2000 is rejected with a clear error. **Check:** a config with `DailyGoal: -1` fails to load and keeps the previous value.

2. Add a timezone name to the config. Empty means the local zone. On load, call `time.LoadLocation` once and store the location; do not call it for every page. **Check:** `UTC` and `Europe/Berlin` produce different day keys for one fixed timestamp.

3. In `internal/stats/stats.go`, add a range report that takes a goal and a slice of page events. It must not read the clock. Pass `now` and the location as arguments. **Check:** the same events and `now` always produce the same totals.

4. Implement the Monday week start with `time.Date`, not by subtracting `7*24` hours. A week around a daylight-saving change is not always 168 hours. **Check:** a test in a zone with a spring change still starts on Monday at 00:00 local time.

5. Add a partial-day flag to the report. The screen must show “in progress” when the day is partial and the target is not met. **Check:** at 10:00 with 14/20 pages the UI says “in progress”, not “missed”.

6. Add a history view with one row per local day for the last 30 days. Each row shows pages, the target and one of met, missed or partial. **Check:** a day with no events and a zero goal says “no goal”, not “missed”.

7. In `internal/ui/stats.go`, add the goal summary above the chart. Do not recalculate totals in the widget; call the report function. **Check:** changing the daily goal changes the label but not the page totals.

8. Write tests for a page at 23:30 local, a page at 00:30 local and a Sunday page. Run `go test ./...` and `go test -race ./...`. **Check:** both commands pass and each page lands in exactly one day and one week.

## Check your work

- [ ] A page is grouped by its local date, not its UTC date.
- [ ] The week starts on Monday at local midnight.
- [ ] A partial day is not reported as missed.
- [ ] A zero goal disables that target without an error.
- [ ] The report takes its clock and location as inputs.
- [ ] The screen formats the report instead of rebuilding it.

## If it fails

- **The daily total changes when the clock changes:** the code calls `time.Now` inside the report. Pass `now` from one place and use it for every bucket.
- **A Sunday page lands in next week:** the week offset is wrong. Go uses Sunday as weekday 0; use `(weekday+6)%7` days before the current day.
- **A page near midnight lands on two days:** the code compares timestamps with `Before` and `After` but ignores the location. Convert to the goal location before you format the date key.
- **The week is 167 or 169 hours:** the code adds `7*24h`. Build the end with `start.AddDate(0, 0, 7)` instead.
- **A day with no pages says missed:** the screen treats “no data” as zero progress. Check whether the day has ended and whether a goal exists before you choose the label.
- **The app panics after a timezone change:** the saved location name is invalid. Keep the last valid location and show the setting error; do not replace it with a nil location.

## Next

[Lesson 93 ,  Session timer](93-session-timer.md)
