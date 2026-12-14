package ui

import (
	"context"
	"sync"
	"time"

	"example.com/yomu/internal/domain"
)

type Searcher interface {
	Search(ctx context.Context, query string) ([]domain.Series, []error)
}

type SearchState struct {
	Query   string
	Results []domain.Series
	Errors  []error
}

type SearchScreen struct {
	Searcher Searcher
	State    SearchState
}

func (s *SearchScreen) Run(ctx context.Context, query string) {
	s.State.Query = query
	if s.Searcher == nil {
		s.State.Results = nil
		return
	}
	s.State.Results, s.State.Errors = s.Searcher.Search(ctx, query)
}

type Debouncer struct {
	mu    sync.Mutex
	delay time.Duration
	timer *time.Timer
	gen   int
	fn    func(query string, gen int)
}

func NewDebouncer(delay time.Duration, fn func(string, int)) *Debouncer {
	return &Debouncer{delay: delay, fn: fn}
}

func (d *Debouncer) Push(query string) {
	d.mu.Lock()
	d.gen++
	gen := d.gen
	if d.timer != nil {
		d.timer.Stop()
	}
	d.timer = time.AfterFunc(d.delay, func() { d.fn(query, gen) })
	d.mu.Unlock()
}

func (d *Debouncer) Stop() {
	d.mu.Lock()
	if d.timer != nil {
		d.timer.Stop()
	}
	d.timer = nil
	d.mu.Unlock()
}
