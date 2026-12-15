package progress

import (
	"slices"
	"sync"
	"time"

	"example.com/yomu/internal/domain"
)

type Repository interface {
	AllProgress() ([]domain.Progress, error)
	PutProgress(domain.Progress) error
}

type Store struct {
	mu      sync.Mutex
	repo    Repository
	now     func() time.Time
	timer   *time.Timer
	pending map[domain.SeriesID]domain.Progress
}

func New(repo Repository) *Store {
	return &Store{
		repo:    repo,
		now:     time.Now,
		pending: make(map[domain.SeriesID]domain.Progress),
	}
}

func (s *Store) Save(p domain.Progress) {
	s.mu.Lock()
	p.UpdatedAt = s.now().UTC()
	s.pending[p.SeriesID] = p
	if s.timer != nil {
		s.timer.Stop()
	}
	s.timer = time.AfterFunc(time.Second, func() { _ = s.Flush() })
	s.mu.Unlock()
}

func (s *Store) Flush() error {
	s.mu.Lock()
	pending := s.pending
	s.pending = make(map[domain.SeriesID]domain.Progress)
	if s.timer != nil {
		s.timer.Stop()
	}
	s.timer = nil
	s.mu.Unlock()

	var first error
	for _, p := range pending {
		if err := s.repo.PutProgress(p); err != nil && first == nil {
			first = err
		}
	}
	return first
}

func (s *Store) Continue(limit int) []domain.Progress {
	all, err := s.repo.AllProgress()
	if err != nil {
		return nil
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
	return out
}

func (s *Store) Finish(p domain.Progress) {
	if p.Total > 0 {
		p.Page = p.Total - 1
	}
	p.Finished = true
	s.Save(p)
}

func (s *Store) History() []domain.Progress {
	all, _ := s.repo.AllProgress()
	slices.SortFunc(all, func(a, b domain.Progress) int {
		return b.UpdatedAt.Compare(a.UpdatedAt)
	})
	return all
}

func (s *Store) Close() error {
	return s.Flush()
}
