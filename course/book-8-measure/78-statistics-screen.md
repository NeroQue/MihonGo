# 78. The statistics screen

**Time:** 60 min
**Builds on:** [Lesson 75 ,  A design pass](../book-7-extend/75-design-pass.md) and [Lesson 77 ,  The statistics report](77-statistics-report.md). You need: the report and the theme tokens.

A report is data. A screen is a small set of rows. Keep the two apart, so the screen can change without changing the math.

A row is a sentence a person can read: `Blue Hour · 7 pages · 2 min · 1 chapter`. It is not a widget. You can test the sentence without a display.

The stats screen shows one summary, the last active days and the top series. It uses the same theme as the library.

## What you build

![78-statistics-screen](../images/78-statistics-screen.png)

The report is numbers. The screen is sentences. `Blue Hour · 7 pages · 2 min · 1 chapter` is a row a person reads without decoding a table.

Keeping the row building out of Fyne is what makes the screen testable.

`Screen` holds the `Report` and the theme name, and it owns three methods: `Summary`, `DailyRows` and `SeriesRows`. `Day` is one row of the report, and `Series` is one row of the per-series totals. `minutes` and `chapterWord` are the two small helpers that keep the wording the same on every row. `Screen` holds a `Report` and a theme name, and its methods return strings. The widget layer turns those strings into labels and nothing else.

The lab prints the summary, five daily rows and one series row from a fixed report. The app file is `internal/ui/stats.go`.

## Type this

The program prints the summary, five daily rows and one series row from a fixed report. `Screen` holds a `Report` and a theme name, and `Summary`, `DailyRows` and `SeriesRows` return strings. Lesson 77 computed the numbers. This program turns them into sentences.

The split is the point. No method here imports Fyne, so the whole screen can be tested with `go test` and no window. `minutes` and `chapterWord` keep the two fiddly rules in one place.

`Day` carries a date, pages and seconds for one bucket. `Series` carries a title, pages, seconds and a chapter count for one series. `Report` holds both slices. The program builds one by hand, so the output never depends on the clock or on a saved file.

Watch the rounding. Minutes round up, and zero seconds stay zero. A singular gets its own branch, so one page does not print as `1 pages`. Daily rows come newest first, because that is the order a reader scans.

```go
package main

import (
	"fmt"
	"time"
)

type Day struct {
	Date    time.Time
	Pages   int
	Seconds int
}

type Series struct {
	Title    string
	Pages    int
	Seconds  int
	Chapters int
}

type Report struct {
	TotalPages   int
	TotalSeconds int
	Streak       int
	Days         []Day
	Series       []Series
}

type Screen struct {
	Report Report
	Theme  string
}

func minutes(seconds int) int {
	if seconds <= 0 {
		return 0
	}
	return (seconds + 59) / 60
}

func chapterWord(n int) string {
	if n == 1 {
		return "chapter"
	}
	return "chapters"
}

func (s Screen) Summary() string {
	return fmt.Sprintf("%d pages · %d min · %d-day streak", s.Report.TotalPages, minutes(s.Report.TotalSeconds), s.Report.Streak)
}

func (s Screen) DailyRows(limit int) []string {
	if limit <= 0 {
		return nil
	}
	var out []string
	for i := len(s.Report.Days) - 1; i >= 0 && len(out) < limit; i-- {
		day := s.Report.Days[i]
		if day.Pages == 0 && day.Seconds == 0 {
			continue
		}
		out = append(out, fmt.Sprintf("%s · %d pages · %d min", day.Date.Format("Jan 2"), day.Pages, minutes(day.Seconds)))
	}
	return out
}

func (s Screen) SeriesRows(limit int) []string {
	if limit <= 0 {
		return nil
	}
	out := make([]string, 0, limit)
	for i, series := range s.Report.Series {
		if i >= limit {
			break
		}
		out = append(out, fmt.Sprintf("%s · %d pages · %d min · %d %s", series.Title, series.Pages, minutes(series.Seconds), series.Chapters, chapterWord(series.Chapters)))
	}
	return out
}

func main() {
	screen := Screen{
		Theme: "dark",
		Report: Report{
			TotalPages:   9,
			TotalSeconds: 130,
			Streak:       2,
			Days: []Day{
				{Date: time.Date(2026, 1, 14, 0, 0, 0, 0, time.UTC), Pages: 0, Seconds: 30},
				{Date: time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC), Pages: 5, Seconds: 60},
			},
			Series: []Series{{Title: "Blue Hour", Pages: 7, Seconds: 70, Chapters: 1}},
		},
	}
	fmt.Println(screen.Summary())
	for _, row := range screen.DailyRows(2) {
		fmt.Println(row)
	}
	fmt.Println(screen.SeriesRows(1)[0])
	fmt.Println("theme:", screen.Theme)
}
```

`minutes` rounds up. A 61-second session is 2 minutes, not 1. `chapterWord` keeps the row grammar correct for one chapter. A zero or negative limit returns no rows, so a bad caller cannot make the slice with a negative capacity.

The screen never prints a day with no pages and no seconds. A day with time but no page turn still counts as reading. The report keeps the zero day for the streak and the window.

## Run this

```bash
go run main.go
```

## See this

```text
9 pages · 3 min · 2-day streak
Jan 15 · 5 pages · 1 min
Jan 14 · 0 pages · 1 min
Blue Hour · 7 pages · 2 min · 1 chapter
theme: dark
```

## How it works

### Step 1: minutes round up, and zero stays zero

`(seconds + 59) / 60` rounds up, so 61 seconds reads as 2 minutes. A reader who spent a minute and a half expects to see 2, not 1, and rounding down would make a week of short sessions look smaller than it was. The `seconds <= 0` guard keeps a missing value at 0. Without it, an event with no duration rounds up to 1 and invents a minute that nobody read.

### Step 2: a singular needs a branch

`chapterWord` returns `chapter` for one and `chapters` for the rest. The library row already had this rule, and the stats screen reuses it so both screens agree. A screen that prints `1 chapters` looks unfinished, and a reader notices that before any number on the row. The function takes a count, not a list, so the same call works for a series with a hundred chapters.

### Step 3: daily rows come newest first

`DailyRows` walks the day slice backwards and stops at `limit`. `Report` stores days oldest first, because that is the order a chart needs, and a list of recent days needs the opposite. Reversing at the edge keeps one order in the data and one place to change it. The limit is a cap, not a promise: a report with three days returns three rows, and a limit of zero returns none. Walk forwards by mistake and the screen shows last month above today, which reads as an empty week at the top.

### Step 4: the theme name is a string

`SetTheme` takes a name and calls `ThemeByName`. An unknown name falls back to light, so a config file written by an older version does not produce a blank window. The screen holds no colour value of its own. That is what lets one layout serve both themes, and it means a test can check the choice without a display. For The statistics screen, step Step 4: the theme name is a string matters because without it the value is wrong and the program fails. ### Step 5: no widget in the model file

The check in task 1 builds `internal/ui` and looks for a Fyne import. That build is the cheapest proof that the split survived the edit, A model file that imports a widget cannot be tested in a terminal, and every later change to the report then needs a window to see. The import list is the cheapest test of the split, and it fails at build time instead of at review time.

## Your turn

Stop after each number and make the program print the new result.

1. Add `internal/ui/stats.go`. Give `StatsScreen` a `Report` and a `Theme`. Do not put a Fyne widget in this file. **Check:** `go build ./internal/ui` passes and the file has no Fyne import.
2. Add `SetTheme(name string)`. It must call `ThemeByName` from `internal/ui/theme.go`. An unknown name must fall back to light. **Check:** a test with `SetTheme("nonsense")` gets the light theme.
3. Add `Summary()`. Use pages, rounded minutes and the streak. Test the empty report first. **Check:** an empty report prints `0 pages · 0 min · 0-day streak`.
4. Add `DailyRows(limit int)`. Start at the last day and move backward. Skip only days with no pages and no seconds; a timed session still produced a row. Stop at the limit. Return no rows for a zero or negative limit. **Check:** the newest day is first, and a timed-only day still appears.
5. Add `SeriesRows(limit int)`. Show pages, minutes and the chapter count. Use the singular `chapter` for one. Guard the limit the same way. **Check:** a one-chapter series prints `1 chapter`, not `1 chapters`.
6. Write one test for an unknown theme, one for an empty report and one for a negative limit. Run `go test ./internal/ui`. **Check:** all three tests pass.
7. Keep the Fyne view outside `internal/ui/stats.go`. If you have a window from Book 5, put `Summary` above `DailyRows(3)`. The model stays testable without a display; do not draw a chart yet, because a chart without a clear question is noise. **Check:** the model still builds without Fyne, and your window shows the zero summary for an empty report.

## Check your work

- [ ] The empty report shows zero, not a blank screen.
- [ ] The newest active day is the first row.
- [ ] A timed day with zero pages still has a row.
- [ ] A one-chapter series says `1 chapter`.
- [ ] A negative limit does not panic.
- [ ] The screen reads its colours from `ThemeByName`.

## If it fails

- **A blank summary:** check that `Report` is passed into the screen. A zero value is valid, but it prints zeros.
- **The newest day is last:** the loop must start at `len(Days)-1` and go down.
- **A panic on the limit:** guard `limit <= 0` before `make`.
- **A Fyne import in the test:** move the widget code to the view file; the model must stay testable without a display.

## Next

[Lesson 79 ,  Source health](79-source-health.md)
