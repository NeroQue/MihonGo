package extensions

import (
	"context"
	"time"
)

// Health is the result of one probe. CheckedAt and Latency are recorded even
// when the probe fails, so the screen can show when it last tried.
type Health struct {
	ID        string
	Name      string
	OK        bool
	CheckedAt time.Time
	Error     string
	Latency   time.Duration
}

type HealthChecker struct {
	Fetch Fetcher
	Now   func() time.Time
	Query string
}

func (c HealthChecker) Check(ctx context.Context, manifests []Manifest) []Health {
	now := c.Now
	if now == nil {
		now = time.Now
	}
	query := c.Query
	if query == "" {
		query = "test"
	}
	out := make([]Health, 0, len(manifests))
	for _, manifest := range manifests {
		start := now()
		health := Health{ID: manifest.ID, Name: manifest.Name}
		if c.Fetch == nil {
			health.CheckedAt = start
			health.Error = "health: no fetcher"
			out = append(out, health)
			continue
		}
		_, err := NewSource(manifest, c.Fetch).Search(ctx, query, 0)
		checked := now()
		health.OK = err == nil
		health.CheckedAt = checked
		health.Latency = checked.Sub(start)
		if err != nil {
			health.Error = err.Error()
		}
		out = append(out, health)
	}
	return out
}
