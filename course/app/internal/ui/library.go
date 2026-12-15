package ui

import (
	"fmt"
	"slices"
	"strings"

	"example.com/yomu/internal/domain"
)

type LoadStatus int

const (
	StatusIdle LoadStatus = iota
	StatusLoading
	StatusReady
	StatusError
)

type SortKey int

const (
	SortTitle SortKey = iota
	SortAdded
	SortLastRead
)

type Filter int

const (
	FilterAll Filter = iota
	FilterLocal
	FilterOnline
	FilterUnread
)

type LibraryState struct {
	Status LoadStatus
	Err    error
	Query  string
	Sort   SortKey
	Filter Filter
	All    []domain.Series
	Shown  []domain.Series
}

type LibraryRepo interface {
	Series() []domain.Series
	Get(domain.SeriesID) (domain.Series, error)
	Continue(limit int) ([]domain.Progress, error)
}

// CardRepo is the optional read side the library needs for cover cards. The
// store implements it; a small test repository can skip it and still use Rows.
type CardRepo interface {
	Chapters(domain.SeriesID) ([]domain.Chapter, error)
	Progress(domain.SeriesID) (domain.Progress, error)
}

type LibraryScreen struct {
	Repo    LibraryRepo
	State   LibraryState
	Theme   Theme
	CardErr error
}

func Apply(list []domain.Series, query string, f Filter, s SortKey) []domain.Series {
	q := strings.ToLower(strings.TrimSpace(query))
	out := make([]domain.Series, 0, len(list))
	for _, series := range list {
		if q != "" && !strings.Contains(strings.ToLower(series.Title), q) {
			continue
		}
		switch f {
		case FilterLocal:
			if series.Origin != domain.OriginLocal {
				continue
			}
		case FilterOnline:
			if series.Origin != domain.OriginRemote {
				continue
			}
		case FilterUnread:
			if series.UnreadCount == 0 {
				continue
			}
		}
		out = append(out, series)
	}
	slices.SortFunc(out, func(a, b domain.Series) int {
		switch s {
		case SortAdded:
			if a.AddedAt.After(b.AddedAt) {
				return -1
			}
			if a.AddedAt.Before(b.AddedAt) {
				return 1
			}
		case SortLastRead:
			if a.LastReadAt.After(b.LastReadAt) {
				return -1
			}
			if a.LastReadAt.Before(b.LastReadAt) {
				return 1
			}
		}
		return strings.Compare(strings.ToLower(a.Title), strings.ToLower(b.Title))
	})
	return out
}

func (s *LibraryScreen) SetTheme(name string) {
	s.Theme = ThemeByName(name)
}

func (s *LibraryScreen) Load() error {
	if s.Repo == nil {
		s.State.Status = StatusError
		s.State.Err = fmt.Errorf("library: no repository")
		return s.State.Err
	}
	if s.Theme.Name == "" {
		s.Theme = LightTheme()
	}
	s.State.Status = StatusLoading
	list := s.Repo.Series()
	s.State.All = list
	s.State.Shown = Apply(list, s.State.Query, s.State.Filter, s.State.Sort)
	s.State.Status = StatusReady
	return nil
}

func (s *LibraryScreen) SetQuery(q string) {
	s.State.Query = q
	s.State.Shown = Apply(s.State.All, q, s.State.Filter, s.State.Sort)
}

func (s *LibraryScreen) Rows() []string {
	out := make([]string, len(s.State.Shown))
	for i, series := range s.State.Shown {
		out[i] = fmt.Sprintf("%s | %s | unread %d", series.Title, series.Origin, series.UnreadCount)
	}
	return out
}

// Cards is the data the cover grid renders. Counts and progress are read from
// the store when it supports them; Rows stays for lessons that only need text.
func (s *LibraryScreen) Cards() []Card {
	s.CardErr = nil
	out := make([]Card, 0, len(s.State.Shown))
	for _, series := range s.State.Shown {
		chapters := 0
		var progress domain.Progress
		if repo, ok := s.Repo.(CardRepo); ok {
			if list, err := repo.Chapters(series.ID); err == nil {
				chapters = len(list)
			} else if s.CardErr == nil {
				s.CardErr = fmt.Errorf("library: chapters for %s: %w", series.ID, err)
			}
			if got, err := repo.Progress(series.ID); err == nil {
				progress = got
			} else if s.CardErr == nil {
				s.CardErr = fmt.Errorf("library: progress for %s: %w", series.ID, err)
			}
		}
		out = append(out, CardFor(series, chapters, progress))
	}
	return out
}

func (s *LibraryScreen) ContinueRows(limit int) ([]string, error) {
	if s.Repo == nil {
		return nil, fmt.Errorf("library: no repository")
	}
	list, err := s.Repo.Continue(limit)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(list))
	for _, p := range list {
		series, err := s.Repo.Get(p.SeriesID)
		if err != nil {
			continue
		}
		out = append(out, fmt.Sprintf("%s | page %d/%d", series.Title, p.Page+1, p.Total))
	}
	return out, nil
}
