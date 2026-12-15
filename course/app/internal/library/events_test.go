package library

import (
	"path/filepath"
	"testing"
	"time"

	"example.com/yomu/internal/domain"
)

func TestReadingEventsPersistAndReport(t *testing.T) {
	path := filepath.Join(t.TempDir(), "library.json")
	store, err := New(path)
	if err != nil {
		t.Fatal(err)
	}
	series := domain.Series{ID: "local:blue", Title: "Blue Hour", Origin: domain.OriginLocal}
	if err := store.PutSeries(series); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)
	events := []domain.ReadingEvent{
		{SeriesID: series.ID, ChapterID: "local:blue#1", Pages: 4, Seconds: 40, At: now.AddDate(0, 0, -1)},
		{SeriesID: series.ID, ChapterID: "local:blue#1", Pages: 6, Seconds: 60, At: now},
		{SeriesID: series.ID, ChapterID: "local:blue#2", Pages: 2, Seconds: 20, At: now},
	}
	for _, event := range events {
		if err := store.LogReading(event); err != nil {
			t.Fatal(err)
		}
	}
	if err := store.Save(); err != nil {
		t.Fatal(err)
	}

	reloaded, err := New(path)
	if err != nil {
		t.Fatal(err)
	}
	gotEvents := reloaded.ReadingEvents()
	pages := 0
	for _, event := range gotEvents {
		pages += event.Pages
	}
	if len(gotEvents) != 3 || pages != 12 {
		t.Fatalf("events = %+v", gotEvents)
	}
	report := reloaded.ReadingReport(now)
	if report.TotalPages != 12 || report.TotalSeconds != 120 || report.Streak != 2 {
		t.Fatalf("report = %+v", report)
	}
	if len(report.Series) != 1 || report.Series[0].Chapters != 2 || report.Series[0].Title != "Blue Hour" {
		t.Fatalf("series = %+v", report.Series)
	}

	if err := reloaded.Delete(series.ID); err != nil {
		t.Fatal(err)
	}
	if got := reloaded.ReadingEvents(); len(got) != 0 {
		t.Fatalf("events after delete = %+v", got)
	}
}

func TestReadingEventValidation(t *testing.T) {
	store, err := New(filepath.Join(t.TempDir(), "library.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := store.LogReading(domain.ReadingEvent{}); err == nil {
		t.Fatal("wanted a validation error")
	}
}
