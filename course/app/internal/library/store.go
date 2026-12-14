package library

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"example.com/yomu/internal/domain"
	"example.com/yomu/internal/stats"
)

const Version = 1

type fileV1 struct {
	Version  int                         `json:"version"`
	Series   []domain.Series             `json:"series"`
	Chapters map[string][]domain.Chapter `json:"chapters"`
	Progress map[string]domain.Progress  `json:"progress"`
	Events   []domain.ReadingEvent       `json:"events"`
}

type Store struct {
	mu   sync.RWMutex
	path string
	data fileV1
}

func New(path string) (*Store, error) {
	s := &Store{path: path, data: empty()}
	if path != "" {
		if err := s.Load(); err != nil {
			return nil, err
		}
	}
	return s, nil
}

func empty() fileV1 {
	return fileV1{
		Version:  Version,
		Series:   []domain.Series{},
		Chapters: make(map[string][]domain.Chapter),
		Progress: make(map[string]domain.Progress),
		Events:   []domain.ReadingEvent{},
	}
}

func (s *Store) Load() error {
	if s.path == "" {
		return errors.New("library: empty path")
	}
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err == nil {
		if err := s.decode(data); err == nil {
			return nil
		}
	}
	backup, berr := os.ReadFile(s.path + ".bak")
	if berr != nil {
		if err != nil {
			return err
		}
		return fmt.Errorf("library: main file is invalid and no backup: %w", berr)
	}
	if err := s.decode(backup); err != nil {
		return fmt.Errorf("library: main and backup are invalid: %w", err)
	}
	return nil
}

func (s *Store) decode(data []byte) error {
	var f fileV1
	if err := json.Unmarshal(data, &f); err != nil {
		return err
	}
	if f.Version != Version {
		return fmt.Errorf("library: version %d, want %d", f.Version, Version)
	}
	if f.Chapters == nil {
		f.Chapters = make(map[string][]domain.Chapter)
	}
	if f.Progress == nil {
		f.Progress = make(map[string]domain.Progress)
	}
	if f.Events == nil {
		f.Events = []domain.ReadingEvent{}
	}
	s.mu.Lock()
	s.data = f
	s.mu.Unlock()
	return nil
}

func (s *Store) Save() error {
	if s.path == "" {
		return errors.New("library: empty path")
	}
	s.mu.RLock()
	data, err := json.MarshalIndent(s.data, "", "  ")
	s.mu.RUnlock()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	if old, err := os.ReadFile(s.path); err == nil {
		if err := os.WriteFile(s.path+".bak", old, 0o644); err != nil {
			return err
		}
	}
	tmp := s.path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func (s *Store) Series() []domain.Series {
	s.mu.RLock()
	out := make([]domain.Series, 0, len(s.data.Series))
	for _, series := range s.data.Series {
		chapters := s.data.Chapters[string(series.ID)]
		series.UnreadCount = len(chapters)
		if p, ok := s.data.Progress[string(series.ID)]; ok {
			series.LastReadAt = p.UpdatedAt
			if p.Finished {
				series.UnreadCount = 0
			}
		}
		for _, ch := range chapters {
			if ch.LocalPath != "" {
				series.Downloaded++
			}
		}
		out = append(out, series)
	}
	s.mu.RUnlock()
	slices.SortFunc(out, func(a, b domain.Series) int {
		return strings.Compare(strings.ToLower(a.Title), strings.ToLower(b.Title))
	})
	return out
}

func (s *Store) Get(id domain.SeriesID) (domain.Series, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, series := range s.data.Series {
		if series.ID == id {
			return series, nil
		}
	}
	return domain.Series{}, fmt.Errorf("series %q not found", id)
}

func (s *Store) Chapters(id domain.SeriesID) ([]domain.Chapter, error) {
	s.mu.RLock()
	saved := s.data.Chapters[string(id)]
	out := make([]domain.Chapter, len(saved))
	copy(out, saved)
	s.mu.RUnlock()
	slices.SortFunc(out, func(a, b domain.Chapter) int {
		if a.SortKey != b.SortKey {
			if a.SortKey < b.SortKey {
				return -1
			}
			return 1
		}
		return strings.Compare(a.Number, b.Number)
	})
	return out, nil
}

func (s *Store) AllChapters() ([]domain.Chapter, error) {
	s.mu.RLock()
	var out []domain.Chapter
	for sid, chapters := range s.data.Chapters {
		for _, ch := range chapters {
			ch.SeriesID = domain.SeriesID(sid)
			out = append(out, ch)
		}
	}
	s.mu.RUnlock()
	slices.SortFunc(out, func(a, b domain.Chapter) int {
		if a.SeriesID != b.SeriesID {
			return strings.Compare(string(a.SeriesID), string(b.SeriesID))
		}
		return strings.Compare(a.Number, b.Number)
	})
	return out, nil
}

func (s *Store) PutSeries(series domain.Series) error {
	if err := series.Validate(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.data.Series {
		if s.data.Series[i].ID == series.ID {
			s.data.Series[i] = series
			return nil
		}
	}
	s.data.Series = append(s.data.Series, series)
	return nil
}

func (s *Store) PutChapter(ch domain.Chapter) error {
	if err := ch.Validate(); err != nil {
		return err
	}
	key := string(ch.SeriesID)
	s.mu.Lock()
	defer s.mu.Unlock()
	list := s.data.Chapters[key]
	for i := range list {
		if list[i].ID == ch.ID {
			list[i] = ch
			s.data.Chapters[key] = list
			return nil
		}
	}
	s.data.Chapters[key] = append(list, ch)
	return nil
}

func (s *Store) Delete(id domain.SeriesID) error {
	key := string(id)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.Series = slices.DeleteFunc(s.data.Series, func(series domain.Series) bool {
		return series.ID == id
	})
	s.data.Events = slices.DeleteFunc(s.data.Events, func(event domain.ReadingEvent) bool {
		return event.SeriesID == id
	})
	delete(s.data.Chapters, key)
	delete(s.data.Progress, key)
	return nil
}

func (s *Store) Progress(id domain.SeriesID) (domain.Progress, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if p, ok := s.data.Progress[string(id)]; ok {
		return p, nil
	}
	return domain.Progress{SeriesID: id}, nil
}

func (s *Store) PutProgress(p domain.Progress) error {
	if p.SeriesID == "" {
		return errors.New("progress: empty series ID")
	}
	s.mu.Lock()
	s.data.Progress[string(p.SeriesID)] = p
	s.mu.Unlock()
	return nil
}

func (s *Store) AllProgress() ([]domain.Progress, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]domain.Progress, 0, len(s.data.Progress))
	for _, p := range s.data.Progress {
		out = append(out, p)
	}
	return out, nil
}

func (s *Store) LogReading(event domain.ReadingEvent) error {
	if err := event.Validate(); err != nil {
		return err
	}
	s.mu.Lock()
	s.data.Events = append(s.data.Events, event)
	s.mu.Unlock()
	return nil
}

func (s *Store) ReadingEvents() []domain.ReadingEvent {
	s.mu.RLock()
	out := make([]domain.ReadingEvent, len(s.data.Events))
	copy(out, s.data.Events)
	s.mu.RUnlock()
	slices.SortFunc(out, func(a, b domain.ReadingEvent) int {
		return a.At.Compare(b.At)
	})
	return out
}

// ReadingReport uses the same record file as the library and progress. The
// caller passes the clock, so tests and the demo can use a fixed day.
func (s *Store) ReadingReport(now time.Time) stats.Report {
	return stats.Compute(s.ReadingEvents(), s.Series(), now)
}

func (s *Store) Continue(limit int) ([]domain.Progress, error) {
	all, err := s.AllProgress()
	if err != nil {
		return nil, err
	}
	out := make([]domain.Progress, 0, len(all))
	for _, p := range all {
		if !p.Finished {
			out = append(out, p)
		}
	}
	slices.SortFunc(out, func(a, b domain.Progress) int {
		return b.UpdatedAt.Compare(a.UpdatedAt)
	})
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}
