package ui

import (
	"context"
	"strings"
	"testing"
	"time"

	"example.com/yomu/internal/extensions"
)

func testManifest() extensions.Manifest {
	return extensions.Manifest{
		ID:      "example",
		Name:    "Example Source",
		Version: "1.0.0",
		BaseURL: "https://example.test",
		Endpoints: extensions.Endpoints{
			Search:   "/search?q={query}",
			Series:   "/series/{id}",
			Chapters: "/series/{id}/chapters",
			Pages:    "/chapters/{id}/pages",
		},
	}
}

func TestSourceHealthRows(t *testing.T) {
	now := time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)
	ok := SourceHealth{Name: "Example", Version: "1.0.0", Installed: true, OK: true, CheckedAt: now}
	if got := ok.Row(); got != "Example · 1.0.0 · ok · checked 2026-01-15 12:00 UTC" {
		t.Fatalf("row = %q", got)
	}
	failed := SourceHealth{Name: "Broken", Version: "0.1.0", Installed: true, Err: "timeout", CheckedAt: now}
	if got := failed.Row(); got != "Broken · 0.1.0 · failed: timeout · checked 2026-01-15 12:00 UTC" {
		t.Fatalf("row = %q", got)
	}
	unchecked := SourceHealth{Name: "Waiting", Version: "1.0.0", Installed: true}
	if got := unchecked.State(); got != "not checked" {
		t.Fatalf("state = %q", got)
	}
	if got := unchecked.Row(); got != "Waiting · 1.0.0 · not checked" {
		t.Fatalf("row = %q", got)
	}
	missing := SourceHealth{Name: "Gone", Version: "1.0.0"}
	if got := missing.State(); got != "not installed" {
		t.Fatalf("state = %q", got)
	}
	screen := &HealthScreen{Sources: []SourceHealth{ok, failed}}
	screen.SetTheme("dark")
	if screen.Theme.Name != "dark" {
		t.Fatalf("theme = %q", screen.Theme.Name)
	}
	if got := screen.Rows(); len(got) != 2 || !strings.Contains(got[0], "checked 2026-01-15 12:00 UTC") {
		t.Fatalf("rows = %#v", got)
	}
}

func TestSettingsSources(t *testing.T) {
	manifest := testManifest()
	fake := &fakeExtensions{installed: []extensions.Manifest{manifest}}
	now := time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)
	fetch := extensions.FetcherFunc(func(ctx context.Context, raw string) ([]byte, error) {
		return []byte(`{"items":[],"total":0}`), nil
	})
	screen := &SettingsScreen{
		Extensions: fake,
		Health:     extensions.HealthChecker{Fetch: fetch, Now: func() time.Time { return now }},
	}
	sources := screen.Sources(context.Background())
	if len(sources) != 1 || !sources[0].Installed || !sources[0].OK || sources[0].State() != "ok" {
		t.Fatalf("sources = %+v", sources)
	}
	if sources[0].CheckedAt != now {
		t.Fatalf("checked = %s", sources[0].CheckedAt)
	}

	screen.Health.Fetch = extensions.FetcherFunc(func(ctx context.Context, raw string) ([]byte, error) {
		return nil, context.DeadlineExceeded
	})
	sources = screen.Sources(context.Background())
	if len(sources) != 1 || sources[0].OK || sources[0].State() != "failed" || sources[0].Err == "" {
		t.Fatalf("failed sources = %+v", sources)
	}

	screen.Health = extensions.HealthChecker{}
	sources = screen.Sources(context.Background())
	if len(sources) != 1 || sources[0].State() != "not checked" {
		t.Fatalf("unchecked sources = %+v", sources)
	}
}
