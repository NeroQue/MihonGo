package httpclient

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"
)

type HTTPError struct {
	URL    string
	Status int
	Body   string
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("http %s: %d: %s", e.URL, e.Status, e.Body)
}

type Client struct {
	HTTP      *http.Client
	Retries   int
	BaseDelay time.Duration
	Rate      time.Duration

	mu   sync.Mutex
	last map[string]time.Time
}

func New(h *http.Client) *Client {
	if h == nil {
		h = http.DefaultClient
	}
	return &Client{HTTP: h, Retries: 2, BaseDelay: 50 * time.Millisecond, last: make(map[string]time.Time)}
}

func (c *Client) Get(ctx context.Context, raw string) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= c.Retries; attempt++ {
		if err := c.waitRate(ctx, raw); err != nil {
			return nil, err
		}
		body, status, retryAfter, err := c.once(ctx, raw)
		if err != nil {
			lastErr = err
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
		} else if status == http.StatusOK {
			return body, nil
		} else {
			lastErr = &HTTPError{URL: raw, Status: status, Body: string(body)}
			if status != http.StatusTooManyRequests && status < 500 {
				return nil, lastErr
			}
			if retryAfter > 0 {
				if err := wait(ctx, retryAfter); err != nil {
					return nil, err
				}
			}
		}
		if attempt < c.Retries {
			if err := wait(ctx, c.BaseDelay*time.Duration(1<<attempt)); err != nil {
				return nil, err
			}
		}
	}
	return nil, lastErr
}

func (c *Client) GetJSON(ctx context.Context, raw string, dst any) error {
	body, err := c.Get(ctx, raw)
	if err != nil {
		return err
	}
	return json.Unmarshal(body, dst)
}

func (c *Client) once(ctx context.Context, raw string) ([]byte, int, time.Duration, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return nil, 0, 0, err
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, 0, 0, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, 0, 0, err
	}
	var d time.Duration
	if s := resp.Header.Get("Retry-After"); s != "" {
		if n, err := strconv.Atoi(s); err == nil && n > 0 {
			d = time.Duration(n) * time.Second
		}
	}
	return body, resp.StatusCode, d, nil
}

func (c *Client) waitRate(ctx context.Context, raw string) error {
	if c.Rate <= 0 {
		return nil
	}
	u, err := url.Parse(raw)
	if err != nil {
		return err
	}
	host := u.Host
	c.mu.Lock()
	last := c.last[host]
	c.mu.Unlock()
	if !last.IsZero() {
		if d := c.Rate - time.Since(last); d > 0 {
			if err := wait(ctx, d); err != nil {
				return err
			}
		}
	}
	c.mu.Lock()
	c.last[host] = time.Now()
	c.mu.Unlock()
	return nil
}

func wait(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
