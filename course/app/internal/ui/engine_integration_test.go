package ui

import (
	"context"
	"strings"
	"testing"
	"time"

	"example.com/yomu/internal/app"
	"example.com/yomu/internal/config"
	"example.com/yomu/internal/engine"
	"example.com/yomu/internal/sources"
)

// TestEngineReadEndToEnd drives the whole path through the app's own client,
// manager, source adapter and settings screen: store, install, list sources,
// search, chapters, pages. No Java and no network.
func TestEngineReadEndToEnd(t *testing.T) {
	fake := newFakeEngine()
	client, _ := fake.serve(t)
	manager, err := engine.NewManager(client)
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	ready := time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)
	registry := sources.NewRegistry()
	extensionApp, err := app.NewExtensions(manager, registry)
	if err != nil {
		t.Fatalf("NewExtensions: %v", err)
	}
	screen := &SettingsScreen{
		Current: config.Default(), Draft: config.Default(),
		Extensions: extensionApp,
		Health:     engine.Probe{Client: client, Now: func() time.Time { return ready }},
	}
	screen.SetEngine(client.Base.String())
	screen.SetRepository("https://repo.test/index.min.json")
	ctx := context.Background()

	ext, err := screen.InstallExtension(ctx, "eu.kanade.tachiyomi.extension.all.mangadex")
	if err != nil {
		t.Fatalf("InstallExtension: %v", err)
	}
	if ext.Name != "MangaDex" {
		t.Fatalf("installed = %+v", ext)
	}

	installed, err := screen.InstalledExtensions(ctx)
	if err != nil {
		t.Fatalf("InstalledExtensions: %v", err)
	}
	if len(installed) != 1 || installed[0].PkgName != ext.PkgName {
		t.Fatalf("installed list = %+v", installed)
	}

	list, err := manager.Sources(ctx)
	if err != nil {
		t.Fatalf("Sources: %v", err)
	}
	if len(list) != 1 || list[0].Name != "MangaDex" {
		t.Fatalf("sources = %+v", list)
	}

	if _, ok := registry.Get(list[0].ID); !ok {
		t.Fatal("install did not put the source in the registry")
	}
	found, errs := registry.Search(ctx, "blue")
	if len(errs) != 0 {
		t.Fatalf("search errors: %v", errs)
	}
	if len(found) != 1 || found[0].Title != "Blue Hour" {
		t.Fatalf("found = %+v", found)
	}
	if found[0].ID != "2499283573021220255:12" {
		t.Fatalf("series id = %q", found[0].ID)
	}

	adapter, ok := registry.Get(list[0].ID)
	if !ok {
		t.Fatal("source missing from the registry")
	}
	chapters, err := adapter.Chapters(ctx, found[0].ID)
	if err != nil {
		t.Fatalf("Chapters: %v", err)
	}
	if len(chapters.Items) != 1 || chapters.Items[0].PageCount != 3 {
		t.Fatalf("chapters = %+v", chapters.Items)
	}
	if chapters.Items[0].ID != "2499283573021220255:7" {
		t.Fatalf("chapter id = %q", chapters.Items[0].ID)
	}

	pages, err := adapter.Pages(ctx, chapters.Items[0])
	if err != nil {
		t.Fatalf("Pages: %v", err)
	}
	if len(pages) != 2 || pages[0].Index != 0 {
		t.Fatalf("pages = %+v", pages)
	}
	if pages[0].URL != client.Base.String()+"/api/v1/page/1" {
		t.Fatalf("relative page did not resolve: %q", pages[0].URL)
	}
	if pages[1].URL != "https://cdn.test/002.jpg" {
		t.Fatalf("absolute page changed: %q", pages[1].URL)
	}

	docs := fake.docs()
	want := []string{"addExtensionStore", "fetchExtensions", "updateExtensions", "extensions", "sources", "extensions", "sources", "fetchSourceManga", "fetchMangaAndChapters", "fetchChapterPages"}
	if len(docs) < len(want) {
		t.Fatalf("calls = %v", docs)
	}
	for i, name := range want {
		if docs[i] != name {
			t.Fatalf("call %d = %q, want %q (all: %v)", i, docs[i], name, docs)
		}
	}
}

// TestEngineUnreachableKeepsTheScreenUsable shows the settings screen with a
// dead engine: no panic, no sources, and one clear status row.
func TestEngineUnreachableKeepsTheScreenUsable(t *testing.T) {
	client, err := engine.New("http://127.0.0.1:1", nil)
	if err != nil {
		t.Fatalf("engine.New: %v", err)
	}
	ready := time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)
	screen := &SettingsScreen{
		Health: engine.Probe{Client: client, Now: func() time.Time { return ready }},
	}
	status := screen.EngineStatus(context.Background())
	if status.Reachable || status.Err == "" {
		t.Fatalf("status = %+v", status)
	}
	if !strings.Contains(status.Err, "engine: call") {
		t.Fatalf("error is not readable: %q", status.Err)
	}
	if rows := screen.Sources(context.Background()); len(rows) != 0 {
		t.Fatalf("rows = %+v", rows)
	}
	health := &HealthScreen{Engine: status, Sources: screen.Sources(context.Background())}
	if got := health.Rows(); len(got) != 1 || got[0][:27] != "engine · http://127.0.0.1:" {
		t.Fatalf("rows = %v", got)
	}
}
