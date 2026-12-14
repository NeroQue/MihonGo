package main

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"time"

	"example.com/yomu/internal/backup"
	"example.com/yomu/internal/buildinfo"
	"example.com/yomu/internal/config"
	"example.com/yomu/internal/cover"
	"example.com/yomu/internal/domain"
	"example.com/yomu/internal/downloads"
	"example.com/yomu/internal/extensions"
	"example.com/yomu/internal/formats"
	"example.com/yomu/internal/httpclient"
	"example.com/yomu/internal/library"
	"example.com/yomu/internal/progress"
	"example.com/yomu/internal/reader"
	"example.com/yomu/internal/sources"
	"example.com/yomu/internal/ui"
	"example.com/yomu/internal/updates"
	"example.com/yomu/internal/work"
)

type fetchFunc func(context.Context, domain.PageRef) ([]byte, error)

func (f fetchFunc) Page(ctx context.Context, ref domain.PageRef) ([]byte, error) {
	return f(ctx, ref)
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	ctx := context.Background()
	dir, err := os.MkdirTemp("", "yomu-demo")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)

	cfg := config.Default()
	cfg.LibraryDir = dir
	cfg.DownloadsDir = filepath.Join(dir, "downloads")
	cfg.RepositoryURL = "https://repo.test/index.json"

	root := filepath.Join(dir, "Blue Hour")
	if err := os.MkdirAll(filepath.Join(root, "Chapter 1"), 0o755); err != nil {
		return err
	}
	page := pngBytes()
	if err := os.WriteFile(filepath.Join(root, "cover.png"), page, 0o644); err != nil {
		return err
	}
	for _, name := range []string{"001.png", "002.png"} {
		if err := os.WriteFile(filepath.Join(root, "Chapter 1", name), page, 0o644); err != nil {
			return err
		}
	}

	series, chapters, err := formats.ScanSeries(root)
	if err != nil {
		return err
	}
	fmt.Printf("scan: %s, %d chapter, %d pages\n", series.Title, len(chapters), chapters[0].PageCount)
	fmt.Printf("cover: %v\n", cover.Find(series, chapters) != "")

	storePath := filepath.Join(dir, "library.json")
	store, err := library.New(storePath)
	if err != nil {
		return err
	}
	if err := store.PutSeries(series); err != nil {
		return err
	}
	if err := store.PutChapter(chapters[0]); err != nil {
		return err
	}
	record := domain.Progress{SeriesID: series.ID, ChapterID: chapters[0].ID, Page: 1, Total: chapters[0].PageCount}
	if err := store.PutProgress(record); err != nil {
		return err
	}
	readAt := time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)
	for daysAgo := 0; daysAgo < 3; daysAgo++ {
		event := domain.ReadingEvent{
			SeriesID:  series.ID,
			ChapterID: chapters[0].ID,
			Pages:     2,
			Seconds:   60,
			At:        readAt.AddDate(0, 0, -daysAgo),
		}
		if err := store.LogReading(event); err != nil {
			return err
		}
	}
	if err := store.Save(); err != nil {
		return err
	}
	loaded, err := library.New(storePath)
	if err != nil {
		return err
	}
	fmt.Printf("loaded: %s, %d chapter\n", loaded.Series()[0].Title, len(mustChapters(loaded, series.ID)))
	statsScreen := &ui.StatsScreen{Report: loaded.ReadingReport(readAt)}
	statsScreen.SetTheme(cfg.Theme)
	fmt.Printf("stats: %s\n", statsScreen.Summary())

	progressStore := progress.New(store)
	progressStore.Save(record)
	if err := progressStore.Flush(); err != nil {
		return err
	}
	fmt.Printf("progress: %d for %s\n", len(progressStore.Continue(5)), series.Title)
	if err := progressStore.Close(); err != nil {
		return err
	}

	registry := sources.NewRegistry()
	if err := registry.Add(sources.NewMangaDex()); err != nil {
		return err
	}
	if err := registry.Add(sources.NewComick()); err != nil {
		return err
	}
	found, searchErrs := registry.Search(ctx, "blue")
	fmt.Printf("search: %d result, %d error\n", len(found), len(searchErrs))

	state := reader.State{Index: 0, Total: 3, Direction: reader.LTR}
	state, _ = reader.Next(state)
	fmt.Printf("reader: %d/%d\n", state.Index, state.Total)

	router := ui.NewRouter()
	router.Go(ui.Route{Kind: "series", ID: string(series.ID)})
	fmt.Printf("router: %s, back %v\n", router.Current().Kind, router.Back())

	libScreen := &ui.LibraryScreen{Repo: store}
	libScreen.SetTheme(cfg.Theme)
	if err := libScreen.Load(); err != nil {
		return err
	}
	fmt.Printf("library rows: %d\n", len(libScreen.Rows()))

	seriesScreen := &ui.SeriesScreen{State: ui.SeriesState{Series: series, Chapters: chapters, Progress: record}}
	fmt.Printf("series row: %s\n", seriesScreen.Rows()[0])

	searchScreen := &ui.SearchScreen{Searcher: registry}
	searchScreen.Run(ctx, "paper")
	fmt.Printf("search screen: %d result\n", len(searchScreen.State.Results))

	repoFetch := extensions.FetcherFunc(func(ctx context.Context, raw string) ([]byte, error) {
		switch {
		case raw == cfg.RepositoryURL:
			return []byte(`{"version":1,"extensions":[{"id":"example","name":"Example Source","version":"1.0.0","manifestURL":"https://repo.test/example.json"}]}`), nil
		case raw == "https://repo.test/example.json":
			return []byte(`{"id":"example","name":"Example Source","version":"1.0.0","baseURL":"https://example.test","endpoints":{"search":"/search?q={query}&page={page}","series":"/series/{id}","chapters":"/series/{id}/chapters","pages":"/chapters/{id}/pages"}}`), nil
		case strings.HasPrefix(raw, "https://example.test/search"):
			return []byte(`{"items":[{"id":"blue","title":"Blue Hour","cover":"https://example.test/blue.jpg"}],"total":1,"hasNext":false}`), nil
		default:
			return nil, fmt.Errorf("demo repository: no fixture for %s", raw)
		}
	})
	extStore, err := extensions.NewStore(filepath.Join(dir, "extensions.json"))
	if err != nil {
		return err
	}
	extManager, err := extensions.NewManager(extensions.Repository{Fetch: repoFetch}, extStore, registry)
	if err != nil {
		return err
	}
	installed, err := extManager.Install(ctx, cfg.RepositoryURL, "example")
	if err != nil {
		return err
	}
	fmt.Printf("extension: %s %s\n", installed.Name, installed.Version)
	installedResults, installedErrs := registry.Search(ctx, "blue")
	fmt.Printf("extension search: %d found, %d errors\n", len(installedResults), len(installedErrs))
	freeze := func() time.Time { return readAt }
	health := extensions.HealthChecker{Fetch: repoFetch, Query: "blue", Now: freeze}.Check(ctx, extManager.Installed())
	fmt.Printf("health: %d probe, %d failed\n", len(health), failedHealth(health))

	theme := libScreen.Theme
	card := libScreen.Cards()[0]
	fmt.Printf("theme: %s, accent %s\n", theme.Name, theme.Accent)
	fmt.Printf("card: %s | %s\n", card.Title, card.Subtitle)

	settings := &ui.SettingsScreen{Current: cfg, Draft: cfg, Extensions: extManager, Health: extensions.HealthChecker{Fetch: repoFetch, Query: "blue", Now: freeze}, Apply: func(c config.Config) error {
		return c.Save(filepath.Join(dir, "config.json"))
	}}
	settings.SetTheme("light")
	if err := settings.Save(); err != nil {
		return err
	}
	fmt.Printf("settings: %s\n", settings.Current.Theme)
	sourceRows := settings.Sources(ctx)
	fmt.Printf("sources: %d installed\n", len(sourceRows))
	if len(sourceRows) > 0 {
		fmt.Printf("source: %s\n", sourceRows[0].Row())
	}

	backupPath := filepath.Join(dir, "backup.json")
	if err := backup.Export(backupPath, store); err != nil {
		return err
	}
	other, err := library.New(filepath.Join(dir, "other.json"))
	if err != nil {
		return err
	}
	report, err := backup.Import(backupPath, other)
	if err != nil {
		return err
	}
	fmt.Printf("backup: %d series, %d chapter\n", report.SeriesAdded, report.ChaptersAdded)

	remote := sources.NewMangaDex().SeriesData[0]
	update, err := updates.Check(ctx, remote, nil, sources.NewMangaDex())
	if err != nil {
		return err
	}
	fmt.Printf("updates: %d new chapter\n", len(update.New))

	manager := downloads.NewManager(fetchFunc(func(context.Context, domain.PageRef) ([]byte, error) {
		return []byte("page"), nil
	}), filepath.Join(dir, "downloads"), 1)
	manager.Start(ctx)
	job := &downloads.Job{
		SourceID: "mangadex",
		SeriesID: series.ID,
		Chapter:  chapters[0],
		Pages:    []domain.PageRef{{Index: 0}, {Index: 1}},
	}
	if err := manager.Enqueue(ctx, job); err != nil {
		return err
	}
	manager.Close()
	fmt.Printf("download: %s, %d pages\n", job.State, job.Done)

	cache := work.NewCache(1024)
	cache.Put("page", []byte("bytes"))
	fmt.Printf("cache: %d bytes\n", cache.Bytes())

	fmt.Printf("http retries: %d\n", httpclient.New(nil).Retries)
	fmt.Printf("version: %s\n", buildinfo.String())
	return nil
}

func failedHealth(list []extensions.Health) int {
	failed := 0
	for _, item := range list {
		if !item.OK {
			failed++
		}
	}
	return failed
}

func mustChapters(store *library.Store, id domain.SeriesID) []domain.Chapter {
	chapters, err := store.Chapters(id)
	if err != nil {
		return nil
	}
	return chapters
}

func pngBytes() []byte {
	var b bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	_ = png.Encode(&b, img)
	return b.Bytes()
}
