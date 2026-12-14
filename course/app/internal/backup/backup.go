package backup

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"example.com/yomu/internal/domain"
)

const (
	Format  = "yomu-backup"
	Version = 1
)

type File struct {
	Format     string                `json:"format"`
	Version    int                   `json:"version"`
	ExportedAt time.Time             `json:"exportedAt"`
	Series     []domain.Series       `json:"series"`
	Chapters   []domain.Chapter      `json:"chapters"`
	Progress   []domain.Progress     `json:"progress"`
	Events     []domain.ReadingEvent `json:"events"`
}

type Report struct {
	SeriesAdded   int
	SeriesKept    int
	ChaptersAdded int
	ProgressAdded int
	EventsAdded   int
}

type Missing struct {
	SeriesID domain.SeriesID
	Path     string
}

type Repository interface {
	Series() []domain.Series
	Get(domain.SeriesID) (domain.Series, error)
	Chapters(domain.SeriesID) ([]domain.Chapter, error)
	AllChapters() ([]domain.Chapter, error)
	AllProgress() ([]domain.Progress, error)
	Progress(domain.SeriesID) (domain.Progress, error)
	ReadingEvents() []domain.ReadingEvent
	PutSeries(domain.Series) error
	PutChapter(domain.Chapter) error
	PutProgress(domain.Progress) error
	LogReading(domain.ReadingEvent) error
	Save() error
}

func Export(path string, repo Repository) error {
	out := File{
		Format:     Format,
		Version:    Version,
		ExportedAt: time.Now().UTC(),
		Series:     repo.Series(),
	}
	chapters, err := repo.AllChapters()
	if err != nil {
		return err
	}
	progress, err := repo.AllProgress()
	if err != nil {
		return err
	}
	out.Chapters = chapters
	out.Progress = progress
	out.Events = repo.ReadingEvents()
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func Import(path string, repo Repository) (Report, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Report{}, err
	}
	var in File
	if err := json.Unmarshal(data, &in); err != nil {
		return Report{}, err
	}
	if in.Format != Format {
		return Report{}, fmt.Errorf("backup: format %q", in.Format)
	}
	if in.Version != Version {
		return Report{}, fmt.Errorf("backup: version %d", in.Version)
	}
	var report Report
	for _, series := range in.Series {
		if _, err := repo.Get(series.ID); err == nil {
			report.SeriesKept++
			continue
		}
		if err := repo.PutSeries(series); err != nil {
			return report, err
		}
		report.SeriesAdded++
	}
	for _, ch := range in.Chapters {
		old, err := repo.Chapters(ch.SeriesID)
		if err == nil && hasChapter(old, ch.ID) {
			continue
		}
		if err := repo.PutChapter(ch); err != nil {
			return report, err
		}
		report.ChaptersAdded++
	}
	for _, p := range in.Progress {
		if _, err := repo.Get(p.SeriesID); err != nil {
			continue
		}
		current, err := repo.Progress(p.SeriesID)
		if err == nil && !current.UpdatedAt.IsZero() {
			continue
		}
		if err := repo.PutProgress(p); err != nil {
			return report, err
		}
		report.ProgressAdded++
	}
	existing := repo.ReadingEvents()
	for _, event := range in.Events {
		if _, err := repo.Get(event.SeriesID); err != nil {
			continue
		}
		if hasEvent(existing, event) {
			continue
		}
		if err := repo.LogReading(event); err != nil {
			return report, err
		}
		existing = append(existing, event)
		report.EventsAdded++
	}
	if report.SeriesAdded+report.ChaptersAdded+report.ProgressAdded+report.EventsAdded > 0 {
		if err := repo.Save(); err != nil {
			return report, err
		}
	}
	return report, nil
}

func MissingPaths(series []domain.Series) []Missing {
	var out []Missing
	for _, s := range series {
		if s.Origin != domain.OriginLocal || s.LocalPath == "" {
			continue
		}
		if _, err := os.Stat(s.LocalPath); err != nil {
			out = append(out, Missing{SeriesID: s.ID, Path: s.LocalPath})
		}
	}
	return out
}

func hasChapter(list []domain.Chapter, id domain.ChapterID) bool {
	for _, ch := range list {
		if ch.ID == id {
			return true
		}
	}
	return false
}

func hasEvent(list []domain.ReadingEvent, want domain.ReadingEvent) bool {
	for _, event := range list {
		if event.SeriesID == want.SeriesID && event.ChapterID == want.ChapterID &&
			event.Pages == want.Pages && event.Seconds == want.Seconds && event.At.Equal(want.At) {
			return true
		}
	}
	return false
}
