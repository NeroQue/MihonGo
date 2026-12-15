package engine

import (
	"context"
	"os"
	"testing"
	"time"
)

// TestLiveEngine runs the real client against a running Suwayomi server. It is
// skipped unless YOMU_ENGINE_URL is set, so the normal suite needs no Java.
func TestLiveEngine(t *testing.T) {
	addr := os.Getenv("YOMU_ENGINE_URL")
	if addr == "" {
		t.Skip("set YOMU_ENGINE_URL to run the live engine test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	c, err := New(addr, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	srcs, err := c.Sources(ctx)
	if err != nil {
		t.Fatalf("Sources: %v", err)
	}
	var mangaDex string
	for _, s := range srcs {
		if s.Name == "MangaDex" && s.Lang == "en" {
			mangaDex = s.ID
		}
	}
	if mangaDex == "" {
		t.Fatalf("no English MangaDex source in %d sources; install the extension first", len(srcs))
	}
	hits, _, err := c.Search(ctx, mangaDex, "blue", 1)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(hits) == 0 {
		t.Fatal("search returned no series")
	}
	chapters, err := c.Chapters(ctx, hits[0].ID)
	if err != nil {
		t.Fatalf("Chapters: %v", err)
	}
	if len(chapters) == 0 {
		t.Fatal("chapter list is empty")
	}
	t.Logf("sources=%d search=%d chapters=%d first=%q", len(srcs), len(hits), len(chapters), chapters[0].Name)
}
