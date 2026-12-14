package ui

import (
	"testing"
	"time"

	"example.com/yomu/internal/engine"
)

var checkedAt = time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)

func TestEngineRowReportsReachability(t *testing.T) {
	ok := engine.Status{
		URL: "http://127.0.0.1:4567", Reachable: true, CheckedAt: checkedAt,
		Sources: []engine.Source{{ID: "1", Name: "MangaDex"}},
	}
	screen := &HealthScreen{Engine: ok}
	if got := screen.EngineRow(); got != "engine · http://127.0.0.1:4567 · ok · 1 source · checked 2026-01-15 12:00 UTC" {
		t.Fatalf("engine row = %q", got)
	}

	down := engine.Status{URL: "http://127.0.0.1:4567", Err: "connection refused", CheckedAt: checkedAt}
	screen.Engine = down
	if got := screen.EngineRow(); got != "engine · http://127.0.0.1:4567 · unreachable: connection refused · checked 2026-01-15 12:00 UTC" {
		t.Fatalf("down row = %q", got)
	}
}

func TestRowsPutTheEngineFirst(t *testing.T) {
	screen := &HealthScreen{
		Engine: engine.Status{URL: "http://127.0.0.1:4567", Reachable: true, CheckedAt: checkedAt},
		Sources: []SourceHealth{{
			ID: "1", Name: "MangaDex", Version: "1.4.207", Installed: true,
			OK: true, CheckedAt: checkedAt,
		}},
	}
	rows := screen.Rows()
	if len(rows) != 2 {
		t.Fatalf("rows = %v", rows)
	}
	if rows[0] != screen.EngineRow() {
		t.Fatalf("first row is not the engine: %v", rows)
	}
	if rows[1] != "MangaDex · 1.4.207 · ok · checked 2026-01-15 12:00 UTC" {
		t.Fatalf("source row = %q", rows[1])
	}
}

func TestEngineRowWithNoCheck(t *testing.T) {
	screen := &HealthScreen{Engine: engine.Status{URL: "http://127.0.0.1:4567"}}
	if got := screen.EngineRow(); got != "engine · http://127.0.0.1:4567 · unreachable" {
		t.Fatalf("row = %q", got)
	}
}
