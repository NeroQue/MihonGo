package stats

import (
	"sort"
	"strings"
	"time"

	"example.com/yomu/internal/domain"
)

const windowDays = 30

type Day struct {
	Date    time.Time
	Pages   int
	Seconds int
}

type SeriesSummary struct {
	SeriesID domain.SeriesID
	Title    string
	Pages    int
	Seconds  int
	Chapters int
	LastRead time.Time
}

type Report struct {
	From         time.Time
	To           time.Time
	Days         []Day
	TotalPages   int
	TotalSeconds int
	Streak       int
	Series       []SeriesSummary
}

// Compute builds the last 30 days of reading activity. It uses UTC calendar
// days so the result does not depend on the machine's time zone.
func Compute(events []domain.ReadingEvent, series []domain.Series, now time.Time) Report {
	today := date(now)
	from := today.AddDate(0, 0, -(windowDays - 1))
	report := Report{
		From: from,
		To:   today,
		Days: make([]Day, windowDays),
	}
	for i := range report.Days {
		report.Days[i].Date = from.AddDate(0, 0, i)
	}

	titles := make(map[domain.SeriesID]string, len(series))
	for _, s := range series {
		titles[s.ID] = s.Title
	}

	active := make(map[time.Time]bool)
	type aggregate struct {
		summary  SeriesSummary
		chapters map[domain.ChapterID]bool
	}
	bySeries := make(map[domain.SeriesID]*aggregate)

	for _, event := range events {
		if err := event.Validate(); err != nil {
			continue
		}
		// A session with no pages and no seconds is not activity. A session
		// with time but no page turn still counts as reading.
		if event.Pages == 0 && event.Seconds == 0 {
			continue
		}
		day := date(event.At)
		if day.Before(from) || day.After(today) {
			continue
		}
		index := int(day.Sub(from).Hours() / 24)
		report.Days[index].Pages += event.Pages
		report.Days[index].Seconds += event.Seconds
		report.TotalPages += event.Pages
		report.TotalSeconds += event.Seconds
		active[day] = true

		got := bySeries[event.SeriesID]
		if got == nil {
			got = &aggregate{
				summary:  SeriesSummary{SeriesID: event.SeriesID, Title: titles[event.SeriesID]},
				chapters: make(map[domain.ChapterID]bool),
			}
			bySeries[event.SeriesID] = got
		}
		if got.summary.Title == "" {
			got.summary.Title = string(event.SeriesID)
		}
		got.summary.Pages += event.Pages
		got.summary.Seconds += event.Seconds
		got.chapters[event.ChapterID] = true
		if event.At.After(got.summary.LastRead) {
			got.summary.LastRead = event.At
		}
	}

	cursor := today
	if !active[cursor] {
		cursor = cursor.AddDate(0, 0, -1)
	}
	for active[cursor] {
		report.Streak++
		cursor = cursor.AddDate(0, 0, -1)
	}

	for _, got := range bySeries {
		got.summary.Chapters = len(got.chapters)
		report.Series = append(report.Series, got.summary)
	}
	sort.Slice(report.Series, func(i, j int) bool {
		if report.Series[i].Pages != report.Series[j].Pages {
			return report.Series[i].Pages > report.Series[j].Pages
		}
		left := strings.ToLower(report.Series[i].Title)
		right := strings.ToLower(report.Series[j].Title)
		if left != right {
			return left < right
		}
		return report.Series[i].SeriesID < report.Series[j].SeriesID
	})
	return report
}

func date(t time.Time) time.Time {
	t = t.UTC()
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}
