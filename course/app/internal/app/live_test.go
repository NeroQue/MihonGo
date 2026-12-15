package app

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"example.com/yomu/internal/config"
	"example.com/yomu/internal/engine"
)

// TestLiveEngineThroughTheApp starts from a saved engine address, builds the
// client in StartEngine, installs nothing (the setup does that) and reads a
// source, a search hit, its chapters and the first page. Skipped unless the
// address is set, so the normal suite needs no Java.
func TestLiveEngineThroughTheApp(t *testing.T) {
	addr := os.Getenv("YOMU_ENGINE_URL")
	if addr == "" {
		t.Skip("set YOMU_ENGINE_URL to run the live engine test")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	cfg := config.Default()
	cfg.EngineURL = addr
	state := StartEngine(ctx, cfg, nil)
	if !state.Status.Reachable || state.Client == nil {
		t.Fatalf("startup: %s", state.Message)
	}
	if !strings.Contains(state.Message, "ok at") {
		t.Fatalf("message = %q", state.Message)
	}
	manager, err := engine.NewManager(state.Client)
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	sources, err := manager.Sources(ctx)
	if err != nil {
		t.Fatalf("Sources: %v", err)
	}
	var mangaDex string
	for _, s := range sources {
		if s.Name == "MangaDex" && s.Lang == "en" {
			mangaDex = s.ID
		}
	}
	if mangaDex == "" {
		t.Fatalf("no English MangaDex in %d sources", len(sources))
	}
	hits, _, err := state.Client.Search(ctx, mangaDex, "blue", 1)
	if err != nil || len(hits) == 0 {
		t.Fatalf("Search: %v, %d hits", err, len(hits))
	}
	chapters, err := state.Client.Chapters(ctx, hits[0].ID)
	if err != nil || len(chapters) == 0 {
		t.Fatalf("Chapters: %v, %d rows", err, len(chapters))
	}
	pages, err := state.Client.Pages(ctx, chapters[0].ID)
	if err != nil || len(pages) == 0 {
		t.Fatalf("Pages: %v, %d pages", err, len(pages))
	}
	t.Logf("sources=%d search=%d chapters=%d pages=%d first=%q", len(sources), len(hits), len(chapters), len(pages), pages[0].URL)
}
