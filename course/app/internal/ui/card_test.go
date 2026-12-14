package ui

import (
	"reflect"
	"testing"

	"example.com/yomu/internal/domain"
)

func series(title string, downloaded int) domain.Series {
	return domain.Series{
		ID:         "local:test",
		Title:      title,
		Origin:     domain.OriginLocal,
		Downloaded: downloaded,
	}
}

func TestCardFor(t *testing.T) {
	card := CardFor(series("Blue Hour", 0), 2, domain.Progress{Page: 10, Total: 20})
	if card.Title != "Blue Hour" {
		t.Fatalf("title = %q", card.Title)
	}
	if card.Subtitle != "2 chapters · 50%" {
		t.Fatalf("subtitle = %q", card.Subtitle)
	}
	if card.Badge != "" {
		t.Fatalf("badge = %q; want empty", card.Badge)
	}
	if card.Progress != 50 {
		t.Fatalf("progress = %d, want 50", card.Progress)
	}
}

func TestCardForSingularChapter(t *testing.T) {
	card := CardFor(series("Green Road", 0), 1, domain.Progress{Page: 0, Total: 0})
	if card.Subtitle != "1 chapter · 0%" {
		t.Fatalf("subtitle = %q", card.Subtitle)
	}
}

func TestCardForOffline(t *testing.T) {
	card := CardFor(series("Blue Hour", 2), 2, domain.Progress{Page: 0, Total: 20})
	if card.Badge != "OFFLINE" {
		t.Fatalf("badge = %q, want OFFLINE", card.Badge)
	}
	lines := card.Lines()
	if got := lines[len(lines)-1]; got != "OFFLINE" {
		t.Fatalf("last line = %q, want OFFLINE", got)
	}
}

func TestCardForClamps(t *testing.T) {
	high := CardFor(series("High", 0), 2, domain.Progress{Page: 30, Total: 20})
	if high.Progress != 100 {
		t.Fatalf("high progress = %d, want 100", high.Progress)
	}

	low := CardFor(series("Low", 0), 2, domain.Progress{Page: -5, Total: 20})
	if low.Progress != 0 {
		t.Fatalf("low progress = %d, want 0", low.Progress)
	}

	missing := CardFor(series("Missing", 0), 2, domain.Progress{Page: 4, Total: 0})
	if missing.Progress != 0 {
		t.Fatalf("missing total progress = %d, want 0", missing.Progress)
	}

	finished := CardFor(series("Finished", 0), 2, domain.Progress{Page: 1, Total: 20, Finished: true})
	if finished.Progress != 100 {
		t.Fatalf("finished progress = %d, want 100", finished.Progress)
	}
}

func TestCardForEmptyTitle(t *testing.T) {
	card := CardFor(series("   ", 0), 0, domain.Progress{})
	if card.Title != "Untitled" {
		t.Fatalf("title = %q, want Untitled", card.Title)
	}
	if card.Subtitle != "0 chapters · 0%" {
		t.Fatalf("subtitle = %q", card.Subtitle)
	}
}

func TestCardLines(t *testing.T) {
	card := Card{Title: "Blue Hour", Subtitle: "2 chapters · 50%", Progress: 50}
	want := []string{"Blue Hour", "2 chapters · 50%", "[#####-----]"}
	if got := card.Lines(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Lines() = %#v, want %#v", got, want)
	}
}

func TestCardLinesBarEdges(t *testing.T) {
	if got := (Card{Progress: 0}).Lines()[2]; got != "[----------]" {
		t.Fatalf("0%% bar = %q", got)
	}
	if got := (Card{Progress: 100}).Lines()[2]; got != "[##########]" {
		t.Fatalf("100%% bar = %q", got)
	}
	if got := (Card{Progress: 150}).Lines()[2]; got != "[##########]" {
		t.Fatalf("clamped high bar = %q", got)
	}
	if got := (Card{Progress: -1}).Lines()[2]; got != "[----------]" {
		t.Fatalf("clamped low bar = %q", got)
	}
}

func TestCardLinesBadgeOnlyWhenPresent(t *testing.T) {
	plain := Card{Title: "Plain", Subtitle: "1 chapter · 0%"}
	if len(plain.Lines()) != 3 {
		t.Fatalf("plain lines = %#v, want 3", plain.Lines())
	}

	badge := Card{Title: "Offline", Subtitle: "1 chapter · 0%", Badge: "OFFLINE"}
	lines := badge.Lines()
	if len(lines) != 4 || lines[3] != "OFFLINE" {
		t.Fatalf("badge lines = %#v", lines)
	}
}

func TestProgressLabel(t *testing.T) {
	if got := (Card{Progress: 50}).ProgressLabel(); got != "50%" {
		t.Fatalf("label = %q", got)
	}
	if got := (Card{Progress: 120}).ProgressLabel(); got != "100%" {
		t.Fatalf("high label = %q", got)
	}
	if got := (Card{Progress: -2}).ProgressLabel(); got != "0%" {
		t.Fatalf("low label = %q", got)
	}
}
