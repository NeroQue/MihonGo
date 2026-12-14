# 78. The statistics screen

**Time:** 60 min
**Builds on:** [Lesson 75 — A design pass](../book-7-extend/75-design-pass.md) and [Lesson 77 — The statistics report](77-statistics-report.md). You need: the report and the theme tokens.

A report is data. A screen is a small set of rows. Keep the two apart, so the screen can change without changing the math.

A row is a sentence a person can read: `Blue Hour · 7 pages · 2 min · 1 chapter`. It is not a widget. You can test the sentence without a display.

The stats screen shows one summary, the last active days and the top series. It uses the same theme as the library.

## Type this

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
