package sources

import (
	"context"
	"errors"
	"sort"
	"strings"

	"example.com/yomu/internal/domain"
)

var ErrBlocked = errors.New("source blocked this client")

type Source interface {
	Info() domain.SourceInfo
	Search(ctx context.Context, query string, page int) (domain.Page[domain.Series], error)
	Series(ctx context.Context, id domain.SeriesID) (domain.Series, error)
	Chapters(ctx context.Context, id domain.SeriesID) (domain.Page[domain.Chapter], error)
	Pages(ctx context.Context, ch domain.Chapter) ([]domain.PageRef, error)
}

type Registry struct {
	list []Source
}

func NewRegistry() *Registry { return &Registry{} }

func (r *Registry) Add(s Source) error {
	if s == nil {
		return errors.New("sources: nil source")
	}
	for _, old := range r.list {
		if old.Info().ID == s.Info().ID {
			return errors.New("sources: duplicate ID " + s.Info().ID)
		}
	}
	r.list = append(r.list, s)
	sort.Slice(r.list, func(i, j int) bool {
		return r.list[i].Info().Name < r.list[j].Info().Name
	})
	return nil
}

func (r *Registry) Put(s Source) error {
	if s == nil {
		return errors.New("sources: nil source")
	}
	for i, old := range r.list {
		if old.Info().ID == s.Info().ID {
			r.list[i] = s
			sort.Slice(r.list, func(i, j int) bool {
				return r.list[i].Info().Name < r.list[j].Info().Name
			})
			return nil
		}
	}
	return r.Add(s)
}

func (r *Registry) Remove(id string) bool {
	for i, s := range r.list {
		if s.Info().ID == id {
			r.list = append(r.list[:i], r.list[i+1:]...)
			return true
		}
	}
	return false
}

func (r *Registry) Get(id string) (Source, bool) {
	for _, s := range r.list {
		if s.Info().ID == id {
			return s, true
		}
	}
	return nil, false
}

func (r *Registry) All() []Source {
	out := make([]Source, len(r.list))
	copy(out, r.list)
	return out
}

// Search asks every source. A failed source is reported, not hidden, and does
// not remove the results from the sources that worked.
func (r *Registry) Search(ctx context.Context, query string) ([]domain.Series, []error) {
	var out []domain.Series
	var errs []error
	seen := make(map[domain.SeriesID]bool)
	for _, s := range r.list {
		page, err := s.Search(ctx, query, 0)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		for _, series := range page.Items {
			if !seen[series.ID] {
				seen[series.ID] = true
				out = append(out, series)
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return strings.ToLower(out[i].Title) < strings.ToLower(out[j].Title)
	})
	return out, errs
}
