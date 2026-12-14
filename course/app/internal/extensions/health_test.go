package extensions

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestHealthChecker(t *testing.T) {
	now := time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)
	fetch := FetcherFunc(func(ctx context.Context, raw string) ([]byte, error) {
		if strings.Contains(raw, "/search") {
			return []byte(`{"items":[{"id":"1","title":"Blue Hour"}],"total":1}`), nil
		}
		return nil, errors.New("unexpected URL")
	})
	manifests := []Manifest{validManifest()}
	got := HealthChecker{Fetch: fetch, Now: func() time.Time { return now }, Query: "blue"}.Check(context.Background(), manifests)
	if len(got) != 1 {
		t.Fatalf("health = %+v", got)
	}
	if !got[0].OK || got[0].Error != "" || got[0].Name != "Example Source" {
		t.Fatalf("health = %+v", got[0])
	}
	if got[0].CheckedAt != now || got[0].Latency != 0 {
		t.Fatalf("time = %s, latency = %s", got[0].CheckedAt, got[0].Latency)
	}
}

func TestHealthCheckerFailureAndDefaultQuery(t *testing.T) {
	now := time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)
	var asked string
	fetch := FetcherFunc(func(ctx context.Context, raw string) ([]byte, error) {
		asked = raw
		return nil, errors.New("source is down")
	})
	got := HealthChecker{Fetch: fetch, Now: func() time.Time { return now }}.Check(context.Background(), []Manifest{validManifest()})
	if len(got) != 1 || got[0].OK || !strings.Contains(got[0].Error, "source is down") {
		t.Fatalf("health = %+v", got)
	}
	if !strings.Contains(asked, "q=test") {
		t.Fatalf("query URL = %q, want the default test query", asked)
	}
}

func TestHealthCheckerEmptyList(t *testing.T) {
	got := HealthChecker{}.Check(context.Background(), nil)
	if len(got) != 0 {
		t.Fatalf("health = %+v", got)
	}
}

func TestHealthCheckerWithoutFetcher(t *testing.T) {
	now := time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)
	got := HealthChecker{Now: func() time.Time { return now }}.Check(context.Background(), []Manifest{validManifest()})
	if len(got) != 1 || got[0].OK || got[0].Error == "" || got[0].CheckedAt != now {
		t.Fatalf("health = %+v", got)
	}
}
