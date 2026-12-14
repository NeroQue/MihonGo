package updates

import (
	"context"
	"sync"
	"time"

	"example.com/yomu/internal/domain"
)

type Source interface {
	Chapters(ctx context.Context, id domain.SeriesID) (domain.Page[domain.Chapter], error)
}

type Update struct {
	SeriesID domain.SeriesID
	New      []domain.Chapter
}

func Check(ctx context.Context, series domain.Series, local []domain.Chapter, src Source) (Update, error) {
	page, err := src.Chapters(ctx, series.ID)
	if err != nil {
		return Update{SeriesID: series.ID}, err
	}
	have := make(map[domain.ChapterID]bool, len(local))
	for _, ch := range local {
		have[ch.ID] = true
	}
	var fresh []domain.Chapter
	for _, ch := range page.Items {
		if !have[ch.ID] {
			fresh = append(fresh, ch)
		}
	}
	return Update{SeriesID: series.ID, New: fresh}, nil
}

type Throttle struct {
	Every time.Duration
	mu    sync.Mutex
	last  map[string]time.Time
}

func NewThrottle(every time.Duration) *Throttle {
	return &Throttle{Every: every, last: make(map[string]time.Time)}
}

func (t *Throttle) Wait(ctx context.Context, key string) error {
	if t.Every <= 0 {
		return nil
	}
	t.mu.Lock()
	last := t.last[key]
	t.mu.Unlock()
	if !last.IsZero() {
		if d := t.Every - time.Since(last); d > 0 {
			timer := time.NewTimer(d)
			defer timer.Stop()
			select {
			case <-timer.C:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
	}
	t.mu.Lock()
	t.last[key] = time.Now()
	t.mu.Unlock()
	return nil
}
