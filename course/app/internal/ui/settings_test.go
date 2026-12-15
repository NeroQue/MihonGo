package ui

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"example.com/yomu/internal/config"
	"example.com/yomu/internal/engine"
)

type fakeManager struct {
	installed []engine.Extension
	store     string
	pkg       string
	err       error
}

func (f *fakeManager) Install(ctx context.Context, storeURL, pkg string) (engine.Extension, error) {
	f.store, f.pkg = storeURL, pkg
	if f.err != nil {
		return engine.Extension{}, f.err
	}
	return engine.Extension{PkgName: pkg, Name: "MangaDex", VersionName: "1.4.207", Installed: true}, nil
}

func (f *fakeManager) Remove(ctx context.Context, pkg string) error { return f.err }

func (f *fakeManager) Installed(ctx context.Context) ([]engine.Extension, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.installed, nil
}

func TestInstallExtensionUsesTheDraftEngineAndStore(t *testing.T) {
	manager := &fakeManager{}
	screen := &SettingsScreen{Extensions: manager}
	screen.SetEngine("http://127.0.0.1:4567")
	screen.SetRepository("https://repo.test/index.min.json")

	ext, err := screen.InstallExtension(context.Background(), "eu.kanade.tachiyomi.extension.all.mangadex")
	if err != nil {
		t.Fatalf("InstallExtension: %v", err)
	}
	if ext.Name != "MangaDex" || manager.pkg != "eu.kanade.tachiyomi.extension.all.mangadex" {
		t.Fatalf("install sent %q, got %+v", manager.pkg, ext)
	}
	if manager.store != "https://repo.test/index.min.json" {
		t.Fatalf("store = %q", manager.store)
	}
}

func TestInstallExtensionNeedsAnEngineAddress(t *testing.T) {
	screen := &SettingsScreen{Extensions: &fakeManager{}}
	if _, err := screen.InstallExtension(context.Background(), "x"); err == nil {
		t.Fatal("install ran with no engine address")
	}
}

func TestSettingsWithoutManagerDoesNotPanic(t *testing.T) {
	screen := &SettingsScreen{}
	if _, err := screen.InstalledExtensions(context.Background()); err == nil {
		t.Fatal("expected an error with no manager")
	}
	if rows := screen.Sources(context.Background()); len(rows) != 0 {
		t.Fatalf("Sources with no probe = %v", rows)
	}
}

func TestSourcesComeFromTheEngine(t *testing.T) {
	fake := newFakeEngine()
	client, _ := fake.serve(t)
	ready := time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)
	screen := &SettingsScreen{
		Health: engine.Probe{Client: client, Now: func() time.Time { return ready }},
	}
	screen.SetEngine(client.Base.String())
	rows := screen.Sources(context.Background())
	if len(rows) != 1 {
		t.Fatalf("rows = %+v", rows)
	}
	if rows[0].Name != "MangaDex" || rows[0].Version != "1.4.207" || !rows[0].OK {
		t.Fatalf("row = %+v", rows[0])
	}
	if got := rows[0].Row(); got != "MangaDex · 1.4.207 · ok · checked 2026-01-15 12:00 UTC" {
		t.Fatalf("row text = %q", got)
	}
}

func TestSavePersistsTheEngineAddress(t *testing.T) {
	var saved config.Config
	screen := &SettingsScreen{
		Current: config.Default(),
		Draft:   config.Default(),
		Apply:   func(c config.Config) error { saved = c; return nil },
	}
	screen.SetEngine("http://192.168.1.10:4567")
	if err := screen.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}
	if saved.EngineURL != "http://192.168.1.10:4567" {
		t.Fatalf("saved engine = %q", saved.EngineURL)
	}
	if screen.Current.EngineURL != saved.EngineURL {
		t.Fatal("Current was not updated after Save")
	}
}

// TestSettingsSaveWritesTheEngineToDisk runs the real config writer and reads
// the file back, so the saved address is not only a value in memory.
func TestSettingsSaveWritesTheEngineToDisk(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	draft := config.Default()
	draft.LibraryDir = dir
	draft.DownloadsDir = filepath.Join(dir, "downloads")
	screen := &SettingsScreen{
		Current: draft,
		Draft:   draft,
		Apply:   func(c config.Config) error { return c.Save(path) },
	}
	screen.SetEngine("http://192.168.1.20:4567")
	if err := screen.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}
	loaded, err := config.Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if loaded.EngineURL != "http://192.168.1.20:4567" {
		t.Fatalf("saved engine = %q", loaded.EngineURL)
	}
}
