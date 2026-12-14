package backup

import (
	"path/filepath"
	"testing"
	"time"

	"example.com/yomu/internal/domain"
	"example.com/yomu/internal/library"
)

func TestRoundTrip(t *testing.T) {
	dir := t.TempDir()
	from, err := library.New(filepath.Join(dir, "from.json"))
	if err != nil {
		t.Fatal(err)
	}
	s := domain.Series{ID: "s1", Title: "Blue Hour", Origin: domain.OriginLocal}
	ch := domain.Chapter{ID: "c1", SeriesID: s.ID, Number: "1", PageCount: 2}
	if err := from.PutSeries(s); err != nil {
		t.Fatal(err)
	}
	if err := from.PutChapter(ch); err != nil {
		t.Fatal(err)
	}
	if err := from.PutProgress(domain.Progress{SeriesID: s.ID, ChapterID: ch.ID, Page: 1, Total: 2}); err != nil {
		t.Fatal(err)
	}
	event := domain.ReadingEvent{
		SeriesID: s.ID, ChapterID: ch.ID, Pages: 2, Seconds: 60,
		At: time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC),
	}
	if err := from.LogReading(event); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "backup.json")
	if err := Export(path, from); err != nil {
		t.Fatal(err)
	}
	toPath := filepath.Join(dir, "to.json")
	to, err := library.New(toPath)
	if err != nil {
		t.Fatal(err)
	}
	report, err := Import(path, to)
	if err != nil {
		t.Fatal(err)
	}
	if report.SeriesAdded != 1 || report.ChaptersAdded != 1 || report.ProgressAdded != 1 || report.EventsAdded != 1 {
		t.Fatalf("report = %+v", report)
	}
	if got := len(to.Series()); got != 1 {
		t.Fatalf("series = %d", got)
	}
	if p, err := to.Progress(s.ID); err != nil || p.Page != 1 {
		t.Fatalf("progress = %+v, %v", p, err)
	}
	if events := to.ReadingEvents(); len(events) != 1 || events[0].Pages != 2 {
		t.Fatalf("events = %+v", events)
	}

	// Import must write the merge. A new object reads the file, not the
	// importer's memory.
	reloaded, err := library.New(toPath)
	if err != nil {
		t.Fatal(err)
	}
	if got := len(reloaded.Series()); got != 1 {
		t.Fatalf("persisted series = %d", got)
	}
	if got := reloaded.ReadingEvents(); len(got) != 1 {
		t.Fatalf("persisted events = %+v", got)
	}
}
