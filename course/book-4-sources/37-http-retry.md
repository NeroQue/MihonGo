# 37. One HTTP client: retry

**Time:** 60 min

**Builds on:** [Lesson 16 — Context and HTTP](../book-1-go/16-context-and-http.md). You need: `http.Client`, `context.Context`, and `httptest`.

A server can say "try again" with `429` or `5xx`. You should try again in one place, not in every source. This lab shows the smallest safe retry loop.

## Type this

This is a complete program. It starts a local server that answers `429` twice, then `200`. The client retries and prints the body. In the app, this code goes in `internal/httpclient/client.go`.

```go
package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"time"
)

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

func getWithRetry(ctx context.Context, client *http.Client, url string, retries int) (string, int, error) {
	var lastErr error
	for attempt := 0; attempt <= retries; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return "", attempt, err
		}
		resp, err := client.Do(req)
		if err != nil {
			if ctx.Err() != nil {
				return "", attempt, ctx.Err()
			}
			lastErr = err
		} else {
			body, readErr := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
			resp.Body.Close()
			if readErr != nil {
				return "", attempt, readErr
			}
			if resp.StatusCode == http.StatusOK {
				return string(body), attempt, nil
			}
			lastErr = fmt.Errorf("status %d: %s", resp.StatusCode, body)
			if resp.StatusCode != http.StatusTooManyRequests && resp.StatusCode < 500 {
				return "", attempt, lastErr
			}
			if s := resp.Header.Get("Retry-After"); s != "" {
				if n, err := strconv.Atoi(s); err == nil {
					if err := wait(ctx, time.Duration(n)*time.Second); err != nil {
						return "", attempt, err
					}
				}
			}
		}
		if attempt < retries {
			if err := wait(ctx, time.Duration(attempt+1)*time.Millisecond); err != nil {
				return "", attempt, err
			}
		}
	}
	return "", retries, lastErr
}

func main() {
	attempts := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if attempts < 3 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		io.WriteString(w, `{"ok":true}`)
	}))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	body, tries, err := getWithRetry(ctx, srv.Client(), srv.URL, 3)
	fmt.Println("tries:", tries)
	fmt.Println("error:", err)
	fmt.Println("body:", body)
}
```

`retries` is the number of **extra** tries. With `3`, the loop can run four times. The example succeeds on the third request, at index `2`. The app's `internal/httpclient/client.go` receives a context from its caller; this lab creates one so the deadline is visible.

`NewRequestWithContext` attaches the context to the request. If the caller cancels, the request stops.

`io.LimitReader` caps the body at 1 MiB. Read it and close it on every path.

Retry only `429` and `5xx`. A `404` will not fix itself. `Retry-After: 0` keeps this lab fast; a real server sends a real wait.

## Run this

```bash
go run main.go
```

## See this

```text
tries: 2
error: <nil>
body: {"ok":true}
```

The number is the retry index, not the total attempt count. Three requests were sent; the last one returned `200`.

## Your turn

Each step has a result you can see.

1. In `internal/httpclient/client.go`, create one context with a 10-second deadline before the retry loop. Pass that same context to every attempt. **Check:** `go test ./internal/httpclient` compiles, and the context is created once, outside the loop.
2. Point a local `httptest` server at `503` for every request. Call the client and print the error. **Check:** the error names the deadline or the last `503`, and the call stops near 10 seconds, not after every retry.
3. Add a `404` case to the same test. **Check:** the `404` returns after one request and does not wait for the deadline.
4. Run `mkdir -p notes`, then write the error text in `notes/journal.md` under `Lesson 37`. **Check:** the note contains the exact text and the number of requests the server saw.

## Check your work

- [ ] The deadline covers the whole loop, not one attempt.
- [ ] A `404` stops after one request.
- [ ] A `503` server is asked more than once, then the call ends at the deadline.
- [ ] Every response body is closed on the success, error and retry paths.

## If it fails

- **The call waits through every retry after 10 seconds:** the context is recreated inside the loop; create it once before the first attempt.
- **The `404` is retried:** the status branch retries anything above `400`; keep the `429` and `5xx` rule in `retryable`.
- **The test takes ten real seconds:** give the client a timeout field and set it to `50*time.Millisecond` in the test.
