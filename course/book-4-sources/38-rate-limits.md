# 38. Rate limits and errors

**Time:** 60 min

**Builds on:** [Lesson 37 — One HTTP client: retry](37-http-retry.md). You need: the retry loop and the `429` rule.

A `404` is permanent. A `429` is temporary. A `503` is temporary. Your client must tell them apart and wait when its own bucket is empty. This lab makes both rules visible.

## Type this

This is a complete program. It prints the retry decision for three status codes, then shows a one-token limiter refusing the second request. In the app, this goes in `internal/httpclient/client.go`; the retry rule and the limiter share that file.

```go
package main

import (
	"fmt"
	"net/http"
	"time"
)

type HTTPError struct {
	Method string
	URL    string
	Status int
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("%s %s: %d %s", e.Method, e.URL, e.Status, http.StatusText(e.Status))
}

func retryable(status int) bool {
	return status == http.StatusTooManyRequests || status >= 500
}

type limiter struct {
	tokens int
	wait   time.Duration
}

func (l *limiter) take() (bool, time.Duration) {
	if l.tokens > 0 {
		l.tokens--
		return true, 0
	}
	return false, l.wait
}

func main() {
	for _, code := range []int{
		http.StatusNotFound,
		http.StatusTooManyRequests,
		http.StatusServiceUnavailable,
	} {
		err := &HTTPError{Method: "GET", URL: "https://example.test", Status: code}
		fmt.Printf("%d retry=%v error=%s\n", code, retryable(code), err)
	}

	l := limiter{tokens: 1, wait: time.Second}
	ok, wait := l.take()
	fmt.Println("request 1:", ok, wait)
	ok, wait = l.take()
	fmt.Println("request 2:", ok, wait)
}
```

`HTTPError` keeps the status as data. A caller can use `errors.As` to read it; a plain string cannot be inspected. `errors.As` walks an error chain until it finds a matching type.

`retryable` is a policy, in one place. `404`, `401` and `403` return `false`.

The limiter is deliberately simple: one token, one wait. A **token bucket** holds a small number of permits; each request spends one, and the bucket refills over time. The reference client records the last request per host and waits before the next one. The principle is the same: wait before you send, not after the server complains.

## Run this

```bash
go run main.go
```

## See this

```text
404 retry=false error=GET https://example.test: 404 Not Found
429 retry=true error=GET https://example.test: 429 Too Many Requests
503 retry=true error=GET https://example.test: 503 Service Unavailable
request 1: true 0s
request 2: false 1s
```

## Your turn

Keep the existing status output visible so you can compare it.

1. Change `limiter` to two tokens and a `250ms` wait. Print three `take` calls. **Check:** the first two print `true 0s`; the third prints `false 250ms`.
2. Add a `RetryAfter time.Duration` field to `HTTPError`. Set it on one error in `main`. **Check:** `Error()` prints the wait only when the field is greater than zero.
3. Keep `retryable` unchanged and add one assertion for a `404`. **Check:** the `404` is not retryable; `429` and `503` still are.
4. Run the program again. **Check:** the three status lines still match the `See this` block, with the new retry text on the error you changed.

## Check your work

- [ ] The third `take` call returns the `250ms` wait.
- [ ] A zero `RetryAfter` adds nothing to the error text.
- [ ] The policy still retries only `429` and `5xx`.
- [ ] `HTTPError` still carries the method, URL and status.

## If it fails

- **The third call still waits one second:** the `wait` field is still `time.Second`; change it to `250*time.Millisecond`.
- **`Error()` prints `retry after 0s`:** guard the new text with `if e.RetryAfter > 0`.
- **A `404` is retried:** the status rule was widened; keep the `429` or `>=500` test.
