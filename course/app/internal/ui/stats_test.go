package ui

import (
	"testing"
	"time"

	"example.com/yomu/internal/stats"
)

func TestStatsScreen(t *testing.T) {
	report := stats.Report{
		TotalPages:   9,
		TotalSeconds: 130,
		Streak:       2,
		Days: []stats.Day{
			{Date: time.Date(2026, 1, 13, 0, 0, 0, 0, time.UTC), Pages: 0, Seconds: 30},
			{Date: time.Date(2026, 1, 14, 0, 0, 0, 0, time.UTC), Pages: 4, Seconds: 70},
			{Date: time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC), Pages: 5, Seconds: 60},
		},
		Series: []stats.SeriesSummary{
			{Title: "Blue Hour", Pages: 7, Seconds: 70, Chapters: 1},
			{Title: "Green Road", Pages: 2, Seconds: 20, Chapters: 1},
		},
	}
	screen := &StatsScreen{Report: report}
	screen.SetTheme("nonsense")
	if screen.Theme.Name != "light" {
		t.Fatalf("theme = %q, want light", screen.Theme.Name)
	}
	if got := screen.Summary(); got != "9 pages · 3 min · 2-day streak" {
		t.Fatalf("summary = %q", got)
	}
	days := screen.DailyRows(3)
	if len(days) != 3 || days[0] != "Jan 15 · 5 pages · 1 min" || days[1] != "Jan 14 · 4 pages · 2 min" || days[2] != "Jan 13 · 0 pages · 1 min" {
		t.Fatalf("days = %#v", days)
	}
	series := screen.SeriesRows(2)
	if len(series) != 2 || series[0] != "Blue Hour · 7 pages · 2 min · 1 chapter" {
		t.Fatalf("series = %#v", series)
	}
}

func TestStatsScreenLimits(t *testing.T) {
	screen := &StatsScreen{}
	if got := screen.Summary(); got != "0 pages · 0 min · 0-day streak" {
		t.Fatalf("summary = %q", got)
	}
	if got := screen.DailyRows(3); len(got) != 0 {
		t.Fatalf("days = %#v", got)
	}
	if got := screen.SeriesRows(3); len(got) != 0 {
		t.Fatalf("series = %#v", got)
	}
	if got := screen.DailyRows(-1); got != nil {
		t.Fatalf("negative daily limit = %#v", got)
	}
	if got := screen.SeriesRows(-1); got != nil {
		t.Fatalf("negative series limit = %#v", got)
	}
}
