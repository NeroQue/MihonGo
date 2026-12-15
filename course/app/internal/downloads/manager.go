package downloads

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"example.com/yomu/internal/domain"
)

type PageFetcher interface {
	Page(ctx context.Context, ref domain.PageRef) ([]byte, error)
}

type JobState int

const (
	JobQueued JobState = iota
	JobRunning
	JobPaused
	JobFailed
	JobDone
)

func (s JobState) String() string {
	switch s {
	case JobQueued:
		return "queued"
	case JobRunning:
		return "running"
	case JobPaused:
		return "paused"
	case JobFailed:
		return "failed"
	case JobDone:
		return "done"
	default:
		return "unknown"
	}
}

type Job struct {
	SourceID string
	SeriesID domain.SeriesID
	Chapter  domain.Chapter
	Pages    []domain.PageRef
	State    JobState
	Done     int
	Err      error
}

type PageSource interface {
	Page(ctx context.Context, index int) ([]byte, error)
}

type FolderSource struct {
	Dir string
}

func (f FolderSource) Page(ctx context.Context, index int) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return os.ReadFile(filepath.Join(f.Dir, pageName(index)))
}

type Manager struct {
	jobs    chan *Job
	workers int
	fetch   PageFetcher
	dir     string
	once    sync.Once
	wg      sync.WaitGroup
}

func NewManager(fetch PageFetcher, dir string, workers int) *Manager {
	if workers < 1 {
		workers = 1
	}
	return &Manager{jobs: make(chan *Job), workers: workers, fetch: fetch, dir: dir}
}

func (m *Manager) Start(ctx context.Context) {
	m.once.Do(func() {
		for i := 0; i < m.workers; i++ {
			m.wg.Add(1)
			go m.worker(ctx)
		}
	})
}

func (m *Manager) Enqueue(ctx context.Context, j *Job) error {
	j.State = JobQueued
	select {
	case <-ctx.Done():
		return ctx.Err()
	case m.jobs <- j:
		return nil
	}
}

func (m *Manager) Close() {
	close(m.jobs)
	m.wg.Wait()
}

func (m *Manager) Run(ctx context.Context, j *Job) {
	m.run(ctx, j)
}

func (m *Manager) worker(ctx context.Context) {
	defer m.wg.Done()
	for j := range m.jobs {
		if ctx.Err() != nil {
			j.State = JobPaused
			continue
		}
		j.State = JobRunning
		m.run(ctx, j)
	}
}

func (m *Manager) run(ctx context.Context, j *Job) {
	dir := m.dirFor(j)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		j.State = JobFailed
		j.Err = err
		return
	}
	for i, ref := range j.Pages {
		if ctx.Err() != nil {
			j.State = JobPaused
			return
		}
		path := filepath.Join(dir, pageName(i))
		if ok, _ := complete(path); ok {
			j.Done++
			continue
		}
		data, err := m.fetch.Page(ctx, ref)
		if err != nil {
			j.State = JobFailed
			j.Err = err
			return
		}
		if err := writeAtomic(path, data); err != nil {
			j.State = JobFailed
			j.Err = err
			return
		}
		j.Done++
	}
	if err := writeMeta(dir, j); err != nil {
		j.State = JobFailed
		j.Err = err
		return
	}
	j.State = JobDone
}

func (m *Manager) PageSource(ch domain.Chapter) (PageSource, bool) {
	dir := m.dirForChapter(ch)
	if !chapterComplete(dir, ch.PageCount) {
		return nil, false
	}
	return FolderSource{Dir: dir}, true
}

func (m *Manager) dirFor(j *Job) string {
	return filepath.Join(m.dir, j.SourceID, string(j.SeriesID), string(j.Chapter.ID))
}

func (m *Manager) dirForChapter(ch domain.Chapter) string {
	return filepath.Join(m.dir, ch.SourceID, string(ch.SeriesID), string(ch.ID))
}

func pageName(i int) string {
	return fmt.Sprintf("%03d.jpg", i+1)
}

func writeMeta(dir string, j *Job) error {
	meta := struct {
		Title      string    `json:"title"`
		Number     string    `json:"number"`
		PageCount  int       `json:"pageCount"`
		SourceID   string    `json:"sourceID"`
		Downloaded time.Time `json:"downloadedAt"`
	}{
		Title:      j.Chapter.Title,
		Number:     j.Chapter.Number,
		PageCount:  len(j.Pages),
		SourceID:   j.SourceID,
		Downloaded: time.Now().UTC(),
	}
	data, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(filepath.Join(dir, "chapter.json"), data)
}

func writeAtomic(path string, data []byte) error {
	tmp := path + ".part"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func complete(path string) (bool, error) {
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	return info.Size() > 0, nil
}

func chapterComplete(dir string, want int) bool {
	for i := 0; i < want; i++ {
		ok, _ := complete(filepath.Join(dir, pageName(i)))
		if !ok {
			return false
		}
	}
	return true
}
