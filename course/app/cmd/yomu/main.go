package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"time"

	"example.com/yomu/internal/app"
	"example.com/yomu/internal/engine"

	"example.com/yomu/internal/backup"
	"example.com/yomu/internal/cloudbackup"
	"example.com/yomu/internal/buildinfo"
	"example.com/yomu/internal/config"
	"example.com/yomu/internal/cover"
	"example.com/yomu/internal/domain"
	"example.com/yomu/internal/downloads"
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
	cfg.RepositoryURL = "https://repo.test/index.min.json"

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

	installed := false
	engineServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Query string `json:"query"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		doc := req.Query
		switch {
		case strings.Contains(doc, "fetchExtensions"):
			fmt.Fprint(w, `{"data":{"fetchExtensions":{"clientMutationId":null}}}`)
		case strings.Contains(doc, "addExtensionStore"):
			fmt.Fprint(w, `{"data":{"addExtensionStore":{"extensionStore":{"indexUrl":"https://repo.test/index.min.json"}}}}`)
		case strings.Contains(doc, "updateExtensions"):
			installed = true
			fmt.Fprint(w, `{"data":{"updateExtensions":{"extensions":[{"pkgName":"eu.kanade.tachiyomi.extension.all.mangadex","name":"MangaDex","versionName":"1.4.207","isInstalled":true}]}}}`)
		case strings.Contains(doc, "extensions {"):
			fmt.Fprintf(w, `{"data":{"extensions":{"nodes":[{"pkgName":"eu.kanade.tachiyomi.extension.all.mangadex","name":"MangaDex","versionName":"1.4.207","lang":"all","isInstalled":%t,"apkName":"tachiyomi-all.mangadex-v1.4.207.apk","iconUrl":""}]}}}`, installed)
		case strings.Contains(doc, "sources {"):
			fmt.Fprint(w, `{"data":{"sources":{"nodes":[{"id":"2499283573021220255","name":"MangaDex","lang":"all","iconUrl":"","contentWarning":"SAFE","extension":{"pkgName":"eu.kanade.tachiyomi.extension.all.mangadex","versionName":"1.4.207"}}]}}}`)
		case strings.Contains(doc, "fetchSourceManga"):
			fmt.Fprint(w, `{"data":{"fetchSourceManga":{"mangas":[{"id":12,"title":"Blue Hour","thumbnailUrl":"https://example.test/blue.jpg","author":"A. Writer","description":"A story"}],"hasNextPage":false}}}`)
		case strings.Contains(doc, "manga(id"):
			fmt.Fprint(w, `{"data":{"manga":{"id":12,"title":"Blue Hour","thumbnailUrl":"https://example.test/blue.jpg","author":"A. Writer","artist":"A. Writer","description":"A story","genre":["Drama"],"status":"ONGOING","source":{"id":"2499283573021220255"}}}}`)
		case strings.Contains(doc, "fetchMangaAndChapters"):
			fmt.Fprint(w, `{"data":{"fetchMangaAndChapters":{"chapters":[{"id":7,"name":"Arrival","chapterNumber":1,"pageCount":3,"uploadDate":0}]}}}`)
		case strings.Contains(doc, "fetchChapterPages"):
			fmt.Fprint(w, `{"data":{"fetchChapterPages":{"pages":["/api/v1/page/1","/api/v1/page/2","https://cdn.test/003.jpg"]}}}`)
		default:
			http.Error(w, "demo engine: unknown document", http.StatusBadRequest)
		}
	}))
	defer engineServer.Close()

	cfg.EngineURL = engineServer.URL
	configPath := filepath.Join(dir, "config.json")
	if err := cfg.Save(configPath); err != nil {
		return err
	}
	cfg, err = config.Load(configPath)
	if err != nil {
		return err
	}
	engineState := app.StartEngine(ctx, cfg, engineServer.Client())
	fmt.Println(engineState.Line())

	extManager, err := engine.NewManager(engineState.Client)
	if err != nil {
		return err
	}
	extensionApp, err := app.NewExtensions(extManager, registry)
	if err != nil {
		return err
	}
	installedExt, err := extensionApp.Install(ctx, cfg.RepositoryURL, "eu.kanade.tachiyomi.extension.all.mangadex")
	if err != nil {
		return err
	}
	fmt.Printf("extension: %s %s\n", installedExt.Name, installedExt.VersionName)
	engineSources, err := extManager.Sources(ctx)
	if err != nil {
		return err
	}
	installedResults, installedErrs := registry.Search(ctx, "blue")
	fmt.Printf("extension search: %d found, %d errors\n", len(installedResults), len(installedErrs))

	adapter := engine.NewSource(engineState.Client, engineSources[0])
	engineHits, err := adapter.Search(ctx, "blue", 0)
	if err != nil {
		return err
	}
	engineChapters, err := adapter.Chapters(ctx, engineHits.Items[0].ID)
	if err != nil {
		return err
	}
	engineRefs, err := adapter.Pages(ctx, engineChapters.Items[0])
	if err != nil {
		return err
	}
	fmt.Printf("chapters: %d, pages: %d\n", len(engineChapters.Items), len(engineRefs))
	freeze := func() time.Time { return readAt }

	theme := libScreen.Theme
	card := libScreen.Cards()[0]
	fmt.Printf("theme: %s, accent %s\n", theme.Name, theme.Accent)
	fmt.Printf("card: %s | %s\n", card.Title, card.Subtitle)

	settings := &ui.SettingsScreen{Current: cfg, Draft: cfg, Extensions: extensionApp,
		Health: engine.Probe{Client: engineState.Client, Now: freeze},
		Apply: func(c config.Config) error {
			return c.Save(filepath.Join(dir, "config.json"))
		}}
	settings.SetTheme("light")
	if err := settings.Save(); err != nil {
		return err
	}
	fmt.Printf("settings: %s\n", settings.Current.Theme)
	sourceRows := settings.Sources(ctx)
	fmt.Printf("sources: %d installed\n", len(sourceRows))
	healthScreen := &ui.HealthScreen{Engine: settings.EngineStatus(ctx), Sources: sourceRows}
	rows := healthScreen.Rows()
	fmt.Printf("health: %d rows, %d failed\n", len(rows), failedRows(sourceRows))
	if len(rows) > 1 {
		fmt.Printf("health row: %s\n", rows[1])
	}
	if len(sourceRows) > 0 {
		fmt.Printf("source: %s\n", sourceRows[0].Row())
	}

	engineServer.Close()
	fmt.Println(app.StartEngine(ctx, cfg, engineServer.Client()).Line())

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

	// cloud backup round-trip (no extra output)
	cb, err := cloudbackup.New(filepath.Join(dir, "cloudbackup.json"), cloudbackup.NewInMemoryTransport())
	if err != nil {
		return err
	}
	data, err := os.ReadFile(backupPath)
	if err != nil {
		return err
	}
	if _, err := cb.Backup("backup.json", data); err != nil {
		return err
	}
	restored, err := cb.Restore("backup.json")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "restored.json"), restored, 0644); err != nil {
		return err
	}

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

func failedRows(list []ui.SourceHealth) int {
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
