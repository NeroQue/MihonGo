package ui

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"example.com/yomu/internal/config"
	"example.com/yomu/internal/extensions"
	"example.com/yomu/internal/sources"
)

type fakeExtensions struct {
	installed []extensions.Manifest
	removed   string
	indexURL  string
}

func (f *fakeExtensions) Install(ctx context.Context, indexURL, id string) (extensions.Manifest, error) {
	f.indexURL = indexURL
	m := extensions.Manifest{ID: id, Name: "Example", Version: "1.0.0"}
	f.installed = append(f.installed, m)
	return m, nil
}

func (f *fakeExtensions) Remove(id string) error {
	f.removed = id
	return nil
}

func (f *fakeExtensions) Installed() []extensions.Manifest { return f.installed }

func TestSettingsExtensionFlow(t *testing.T) {
	fake := &fakeExtensions{}
	screen := &SettingsScreen{Current: config.Default(), Draft: config.Default(), Extensions: fake}
	screen.SetRepository("https://repo.test/index.json")
	if _, err := screen.InstallExtension(context.Background(), "example"); err != nil {
		t.Fatal(err)
	}
	if fake.indexURL != "https://repo.test/index.json" {
		t.Fatalf("index URL = %q", fake.indexURL)
	}
	list, err := screen.InstalledExtensions()
	if err != nil || len(list) != 1 || list[0].ID != "example" {
		t.Fatalf("installed = %+v, %v", list, err)
	}
	if err := screen.RemoveExtension("example"); err != nil {
		t.Fatal(err)
	}
	if fake.removed != "example" {
		t.Fatalf("removed = %q", fake.removed)
	}
}

func TestSettingsInstallThroughManager(t *testing.T) {
	manifest := testManifest()
	const indexURL = "https://repo.test/index.json"
	fetch := extensions.FetcherFunc(func(ctx context.Context, raw string) ([]byte, error) {
		switch {
		case raw == indexURL:
			return json.Marshal(extensions.Index{Version: 1, Extensions: []extensions.Entry{{
				ID: manifest.ID, Name: manifest.Name, Version: manifest.Version,
				ManifestURL: "https://repo.test/manifest.json",
			}}})
		case raw == "https://repo.test/manifest.json":
			return json.Marshal(manifest)
		case strings.HasPrefix(raw, "https://example.test/search"):
			return []byte(`{"items":[],"total":0}`), nil
		default:
			return nil, context.DeadlineExceeded
		}
	})
	storePath := filepath.Join(t.TempDir(), "extensions.json")
	store, err := extensions.NewStore(storePath)
	if err != nil {
		t.Fatal(err)
	}
	registry := sources.NewRegistry()
	manager, err := extensions.NewManager(extensions.Repository{Fetch: fetch}, store, registry)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)
	screen := &SettingsScreen{
		Current: config.Default(), Draft: config.Default(), Extensions: manager,
		Health: extensions.HealthChecker{Fetch: fetch, Now: func() time.Time { return now }},
	}
	screen.SetRepository(indexURL)
	if _, err := screen.InstallExtension(context.Background(), "example"); err != nil {
		t.Fatal(err)
	}
	list, err := screen.InstalledExtensions()
	if err != nil || len(list) != 1 || list[0].ID != "example" {
		t.Fatalf("installed = %+v, %v", list, err)
	}
	if _, ok := registry.Get("example"); !ok {
		t.Fatal("installed source is not registered")
	}
	health := screen.Sources(context.Background())
	if len(health) != 1 || !health[0].OK || health[0].State() != "ok" {
		t.Fatalf("health = %+v", health)
	}
	if got, want := health[0].Row(), "Example Source · 1.0.0 · ok · checked 2026-01-15 12:00 UTC"; got != want {
		t.Fatalf("health row = %q, want %q", got, want)
	}

	// A new store reads the manifest from disk, not from the manager's memory.
	reloaded, err := extensions.NewStore(storePath)
	if err != nil {
		t.Fatal(err)
	}
	if got := reloaded.List(); len(got) != 1 || got[0].ID != "example" {
		t.Fatalf("persisted install = %+v", got)
	}

	if err := screen.RemoveExtension("example"); err != nil {
		t.Fatal(err)
	}
	list, err = screen.InstalledExtensions()
	if err != nil || len(list) != 0 {
		t.Fatalf("installed after remove = %+v, %v", list, err)
	}
	if _, ok := registry.Get("example"); ok {
		t.Fatal("removed source is still registered")
	}
	reloaded, err = extensions.NewStore(storePath)
	if err != nil {
		t.Fatal(err)
	}
	if got := reloaded.List(); len(got) != 0 {
		t.Fatalf("persisted remove = %+v", got)
	}
}

func TestSettingsInstallNeedsRepository(t *testing.T) {
	screen := &SettingsScreen{Current: config.Default(), Draft: config.Default(), Extensions: &fakeExtensions{}}
	if _, err := screen.InstallExtension(context.Background(), "example"); err == nil {
		t.Fatal("wanted a repository URL error")
	}
	screen.Extensions = nil
	screen.Draft.RepositoryURL = "https://repo.test/index.json"
	if _, err := screen.InstallExtension(context.Background(), "example"); err == nil {
		t.Fatal("wanted a manager error")
	}
}
