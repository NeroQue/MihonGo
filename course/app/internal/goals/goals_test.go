package goals

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"example.com/yomu/internal/domain"
)

func TestStoreRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "goals.json")
	s, err := New(path)
	if err != nil {
		t.Fatal(err)
	}
	g, err := s.Add(Goal{Period: PeriodDaily, TargetPages: 10})
	if err != nil {
		t.Fatal(err)
	}
	if g.ID == "" {
		t.Fatal("expected id")
	}
	list, err := s.List()
	if err != nil || len(list) != 1 {
		t.Fatalf("list: %+v err=%v", list, err)
	}
	if err := s.Delete(g.ID); err != nil {
		t.Fatal(err)
	}
	list2, _ := s.List()
	if len(list2) != 0 {
		t.Fatalf("after delete: %d", len(list2))
	}
	// reload
	s2, _ := New(path)
	list3, _ := s2.List()
	if len(list3) != 0 {
		t.Fatalf("reload: %d", len(list3))
	}
}

func TestStoreValidation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "goals.json")
	s, _ := New(path)
	if _, err := s.Add(Goal{}); err == nil {
		t.Fatal("expected zero target error")
	}
	if _, err := s.Add(Goal{TargetPages: -1}); err == nil {
		t.Fatal("expected negative error")
	}
	if _, err := s.Add(Goal{Period: "yearly", TargetPages: 1}); err == nil {
		t.Fatal("expected unknown period error")
	}
	if err := s.Delete("nope"); err == nil {
		t.Fatal("expected not found error")
	}
	if _, err := New(""); err == nil {
		t.Fatal("expected empty path error")
	}
}

func TestStoreMissingFileIsEmpty(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nope.json")
	s, _ := New(path)
	list, err := s.List()
	if err != nil || len(list) != 0 {
		t.Fatalf("list: %+v err=%v", list, err)
	}
}

func TestProgressFor(t *testing.T) {
	now := time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)
	g := Goal{ID: "g1", Period: PeriodDaily, TargetPages: 5, TargetMinutes: 10}
	events := []domain.ReadingEvent{
		{Pages: 3, Seconds: 300, At: time.Date(2026, 1, 15, 9, 0, 0, 0, time.UTC)},
		{Pages: 4, Seconds: 400, At: time.Date(2026, 1, 14, 9, 0, 0, 0, time.UTC)}, // previous day
	}
	p := ProgressFor(g, events, now)
	if p.Pages != 3 {
		t.Fatalf("pages: %d", p.Pages)
	}
	if p.Minutes != 5 {
		t.Fatalf("minutes: %d", p.Minutes)
	}
	if p.Done {
		t.Fatal("should not be done")
	}
	// complete
	events2 := []domain.ReadingEvent{{Pages: 5, Seconds: 600, At: now}}
	p2 := ProgressFor(g, events2, now)
	if !p2.Done {
		t.Fatal("should be done")
	}
}

func TestWindowWeekly(t *testing.T) {
	// Monday Jan 12 2026
	now := time.Date(2026, 1, 14, 12, 0, 0, 0, time.UTC) // Wednesday
	start, end := Window(Goal{Period: PeriodWeekly}, now)
	if start.Weekday() != time.Monday {
		t.Fatalf("start weekday: %v", start.Weekday())
	}
	if end.Sub(start).Hours() != 24*7 {
		t.Fatalf("week length: %v", end.Sub(start))
	}
}

func TestReport(t *testing.T) {
	path := filepath.Join(t.TempDir(), "goals.json")
	s, _ := New(path)
	s.Add(Goal{Period: PeriodDaily, TargetPages: 1})
	now := time.Now().UTC()
	out, err := Report(s, nil, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 1 {
		t.Fatalf("report len: %d", len(out))
	}
}

func TestCorruptFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "goals.json")
	os.WriteFile(path, []byte("{bad"), 0644)
	s, _ := New(path)
	if _, err := s.List(); err == nil {
		t.Fatal("expected decode error")
	}
}
