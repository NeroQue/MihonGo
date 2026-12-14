package stats

import (
	"testing"
	"time"

	"example.com/yomu/internal/domain"
)

var now = time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)

func at(daysAgo int) time.Time {
	return now.AddDate(0, 0, -daysAgo)
}

func event(series domain.SeriesID, chapter domain.ChapterID, daysAgo, pages, seconds int) domain.ReadingEvent {
	return domain.ReadingEvent{
		SeriesID:  series,
		ChapterID: chapter,
		Pages:     pages,
		Seconds:   seconds,
		At:        at(daysAgo),
	}
}

func TestEmptyReport(t *testing.T) {
	report := Compute(nil, nil, now)
	if report.From != time.Date(2025, 12, 17, 0, 0, 0, 0, time.UTC) {
		t.Fatalf("From = %s", report.From)
	}
	if report.To != time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC) {
		t.Fatalf("To = %s", report.To)
	}
	if len(report.Days) != 30 {
		t.Fatalf("Days = %d, want 30", len(report.Days))
	}
	if report.TotalPages != 0 || report.TotalSeconds != 0 || report.Streak != 0 {
		t.Fatalf("report = %+v", report)
	}
}

func TestStreakAndDays(t *testing.T) {
	events := []domain.ReadingEvent{
		event("local:a", "c1", 0, 5, 60),
		event("local:a", "c2", 1, 3, 30),
		event("local:a", "c1", 2, 2, 20),
	}
	report := Compute(events, nil, now)
	if report.Streak != 3 {
		t.Fatalf("Streak = %d, want 3", report.Streak)
	}
	if report.TotalPages != 10 || report.TotalSeconds != 110 {
		t.Fatalf("totals = %d pages, %d seconds", report.TotalPages, report.TotalSeconds)
	}
	if report.Days[29].Pages != 5 || report.Days[28].Pages != 3 || report.Days[27].Pages != 2 {
		t.Fatalf("last days = %+v", report.Days[27:])
	}
}

func TestStreakWithGap(t *testing.T) {
	events := []domain.ReadingEvent{
		event("local:a", "c1", 0, 1, 1),
		event("local:a", "c1", 1, 1, 1),
		event("local:a", "c1", 3, 1, 1),
	}
	if got := Compute(events, nil, now).Streak; got != 2 {
		t.Fatalf("Streak = %d, want 2", got)
	}
}

func TestStreakYesterdayWithoutToday(t *testing.T) {
	events := []domain.ReadingEvent{event("local:a", "c1", 1, 1, 1)}
	if got := Compute(events, nil, now).Streak; got != 1 {
		t.Fatalf("Streak = %d, want 1", got)
	}
}

func TestStreakEndsAfterMissingTwoDays(t *testing.T) {
	events := []domain.ReadingEvent{event("local:a", "c1", 2, 1, 1)}
	if got := Compute(events, nil, now).Streak; got != 0 {
		t.Fatalf("Streak = %d, want 0", got)
	}
}

func TestWindowBoundaries(t *testing.T) {
	events := []domain.ReadingEvent{
		event("local:a", "c1", 29, 4, 40),
		event("local:a", "c1", 30, 8, 80),
		event("local:a", "c1", 0, 2, 20),
		event("local:a", "c1", -1, 16, 160),
	}
	report := Compute(events, nil, now)
	if report.TotalPages != 6 || report.TotalSeconds != 60 {
		t.Fatalf("totals = %d pages, %d seconds", report.TotalPages, report.TotalSeconds)
	}
	if report.Days[0].Pages != 4 || report.Days[29].Pages != 2 {
		t.Fatalf("boundary days = %+v %+v", report.Days[0], report.Days[29])
	}
}

func TestSeriesSummaryAndSort(t *testing.T) {
	series := []domain.Series{
		{ID: "local:a", Title: "Alpha"},
		{ID: "local:b", Title: "Beta"},
	}
	events := []domain.ReadingEvent{
		event("local:a", "a1", 0, 4, 40),
		event("local:a", "a2", 1, 6, 60),
		event("local:b", "b1", 0, 20, 200),
		event("local:b", "b1", 1, 5, 50),
	}
	report := Compute(events, series, now)
	if len(report.Series) != 2 {
		t.Fatalf("series = %+v", report.Series)
	}
	if report.Series[0].Title != "Beta" || report.Series[0].Pages != 25 || report.Series[0].Chapters != 1 {
		t.Fatalf("first = %+v", report.Series[0])
	}
	if report.Series[1].Title != "Alpha" || report.Series[1].Pages != 10 || report.Series[1].Chapters != 2 {
		t.Fatalf("second = %+v", report.Series[1])
	}
	if report.Series[1].LastRead != at(0) {
		t.Fatalf("LastRead = %s", report.Series[1].LastRead)
	}
}

func TestZeroSessionIgnored(t *testing.T) {
	report := Compute([]domain.ReadingEvent{event("local:a", "c1", 0, 0, 0)}, nil, now)
	if report.TotalPages != 0 || report.TotalSeconds != 0 || report.Streak != 0 || len(report.Series) != 0 {
		t.Fatalf("report = %+v", report)
	}
}

func TestInvalidEventsIgnored(t *testing.T) {
	events := []domain.ReadingEvent{
		{SeriesID: "", ChapterID: "c1", Pages: 1, Seconds: 1, At: now},
		{SeriesID: "local:a", ChapterID: "", Pages: 1, Seconds: 1, At: now},
		{SeriesID: "local:a", ChapterID: "c1", Pages: -1, Seconds: 1, At: now},
		{SeriesID: "local:a", ChapterID: "c1", Pages: 1, Seconds: -1, At: now},
		{SeriesID: "local:a", ChapterID: "c1", Pages: 1, Seconds: 1},
	}
	report := Compute(events, nil, now)
	if report.TotalPages != 0 || report.TotalSeconds != 0 || report.Streak != 0 || len(report.Series) != 0 {
		t.Fatalf("report = %+v", report)
	}
}

func TestSeriesTitleFallback(t *testing.T) {
	report := Compute([]domain.ReadingEvent{event("local:missing", "c1", 0, 1, 1)}, nil, now)
	if len(report.Series) != 1 || report.Series[0].Title != "local:missing" {
		t.Fatalf("series = %+v", report.Series)
	}
}
