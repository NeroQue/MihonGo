package ui

import (
	"fmt"

	"example.com/yomu/internal/stats"
)

type StatsScreen struct {
	Report stats.Report
	Theme  Theme
}

func (s *StatsScreen) SetTheme(name string) {
	s.Theme = ThemeByName(name)
}

func (s *StatsScreen) Summary() string {
	return fmt.Sprintf("%d pages · %d min · %d-day streak", s.Report.TotalPages, minutes(s.Report.TotalSeconds), s.Report.Streak)
}

func (s *StatsScreen) DailyRows(limit int) []string {
	if limit <= 0 {
		return nil
	}
	out := make([]string, 0, limit)
	for i := len(s.Report.Days) - 1; i >= 0 && len(out) < limit; i-- {
		day := s.Report.Days[i]
		if day.Pages == 0 && day.Seconds == 0 {
			continue
		}
		out = append(out, fmt.Sprintf("%s · %d pages · %d min", day.Date.Format("Jan 2"), day.Pages, minutes(day.Seconds)))
	}
	return out
}

func (s *StatsScreen) SeriesRows(limit int) []string {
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
