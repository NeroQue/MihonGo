# 37. One HTTP client: retry

**Time:** 60 min

**Builds on:** [Lesson 16 ,  Context and HTTP](../book-1-go/16-context-and-http.md). You need: `http.Client`, `context.Context`, and `httptest`.

## What you build

![37-http-retry](../images/37-http-retry.png)

Your library reads folders on this machine. Lesson 36 made those folders appear as covers. The next place to get series is a web server, and a web server fails. It is busy, it is restarting, or it asks you to slow down.

If each source writes its own retry code, the app retries in five places with five rules. One of those rules will forget to close a response body, and the app leaks a connection on every failure.

This lesson puts retry in one file, `internal/httpclient/client.go`. The lab is a small copy of the loop that file uses. You end with one function that sends a request, decides if the answer is worth another try, waits, and stops when the caller's deadline ends.

## Type this

A status code is a three-digit number in the response. `200` means the request worked. `404` means the URL is wrong, and asking again gives the same `404`. `429` means too many requests. `5xx` means the server broke on its side. Only `429` and `5xx` can fix themselves, so those are the only codes worth a second try.

Three rules keep the loop safe:

- the caller's context bounds the whole loop, not one attempt;
- every response body is read and closed, on the success path and the error path;
- the wait between attempts is short, and it grows.

The lab starts a local server with `httptest`. That package runs an HTTP server inside the test program, so the lab needs no network and no account. The server answers `429` twice, then `200`. In the app, the same loop lives in `internal/httpclient/client.go`.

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

`retries` counts the **extra** tries. With `3`, the loop can run four times. This server succeeds on the third request, at index `2`.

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

## How it works

### Step 1: the deadline belongs to the caller

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()
```

`context.Background()` is an empty context. It never ends. `WithTimeout` copies it and adds a deadline five seconds from now. `cancel` releases the timer early, and `defer` runs it when `main` returns.

The lab creates the context so you can see it. In the app, the caller creates it. The screen that starts a search owns the deadline, because the screen knows when the user leaves. The client receives the context and never invents one. A client that makes its own deadline cannot be stopped by its caller.

### Step 2: the request carries the context

```go
req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
```

`http.NewRequestWithContext` builds the request and attaches the context to it. When the context ends, the request stops at the next network read. Without this call, a cancel does nothing until the server answers. A slow server then holds the screen for as long as it likes.

The `nil` at the end is the request body. A `GET` sends no body.

### Step 3: read the body once, close it always

```go
body, readErr := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
resp.Body.Close()
```

`resp.Body` is a stream, not a string. `io.ReadAll` reads it to the end. `io.LimitReader` caps that read at `1<<20` bytes, which is 1 MiB. A hostile or broken server cannot fill memory with a 2 GiB answer.

The `Close` call is on the next line, not deferred. A `defer` inside the loop runs when the function returns, so four attempts would keep four connections open until the end. Close each body on the attempt that opened it.

`readErr` is separate from the request error. A body can break in the middle of a read, after the server already answered `200`.

### Step 4: decide whether another try can help

```go
if resp.StatusCode != http.StatusTooManyRequests && resp.StatusCode < 500 {
	return "", attempt, lastErr
}
```

This is the whole policy. A `404`, `401` or `403` returns at once, with the status inside the error. A `429` or a `503` falls through to the wait and the next attempt.

`lastErr` holds the reason, not a boolean. When the retries run out, the caller gets the last real failure. An error that says only "gave up" hides the status the server sent.

Treat a `404` as retryable and every typo in a URL costs four requests, then returns the same status. The reader waits for an answer that was never going to change, and the server logs four times the traffic for one mistake.

### Step 5: wait, and let the context win

```go
t := time.NewTimer(d)
defer t.Stop()
select {
case <-t.C:
	return nil
case <-ctx.Done():
	return ctx.Err()
}
```

`time.Sleep` cannot be interrupted. A timer plus `select` can: whichever channel fires first wins. If the caller cancels during the wait, `wait` returns `ctx.Err()` and the loop ends.

`defer t.Stop()` frees the timer. A timer that is never stopped keeps a small amount of memory until it fires.

The `Retry-After` header is the server's own request for a pause. `strconv.Atoi` turns the text into a number. A missing or unreadable header is not an error here; the loop uses its own short wait.

### Step 6: the retry index, not the attempt count

The function returns `attempt`, the index of the request that produced the answer. Index `2` is the third request. `tries: 2` therefore means three requests reached the server.

This is easy to get wrong in the other direction: return `attempt+1` and the log says three tries when the third one worked. Pick one meaning and keep it. The app's client returns the body and an error, and the tests count requests on the server side.

## Your turn

1. In `internal/httpclient/client.go`, add a loop to `Get` that runs `for attempt := 0; attempt <= c.Retries; attempt++`. **Check:** a test server that always answers `503` records exactly `Retries+1` requests.
2. Add a private `once` method that builds the request with `http.NewRequestWithContext`, reads at most 1 MiB, closes the body and returns the body, the status and the error. **Check:** `go test ./internal/httpclient` passes, and the client makes three requests to a server with `Retries: 2`.
3. Add a `retryable(status int) bool` that is true for `429` and `5xx` only, and use it in the loop. **Check:** a `404` server sees one request; a `503` server sees three.
4. Bound the loop with the caller's context. Send a request to a handler that sleeps 50 ms, with a context that ends after 10 ms. **Check:** the error contains `context deadline exceeded` and the call returns in under 100 ms.
5. Give the client `BaseDelay: 50 * time.Millisecond`, doubled after each attempt. **Check:** three failed attempts finish in under one second, and the test prints that duration.

## Check your work

- [ ] The deadline covers the whole loop, not one attempt.
- [ ] A `404` stops after one request, and a `503` is retried.
- [ ] Every response body is closed on the success path, the error path and the retry path.
- [ ] A cancelled context ends the loop during a wait, not after the next request.

## If it fails

- **`panic: runtime error: invalid memory address or nil pointer dereference`:** `resp` is nil because the request failed, and the code reads `resp.Body` anyway. Check `err` first.
- **`context deadline exceeded` after the first attempt:** `cancel` runs inside the loop and kills the context. Create the context once, outside, and defer `cancel` once.
- **`tries: 3` when the server answered once:** the `200` branch sets `lastErr` and falls through. Return from inside the `200` branch.
- **`Get "http://127.0.0.1:PORT/": EOF`:** the server closed while the body was being read. Read the body before `srv.Close()`, and let `defer` close the server after `main` prints.

## Next

[Lesson 38 ,  Rate limits and errors](38-rate-limits.md)


## What can go wrong

- A wrong value gives a wrong result. Print the value before you use it.
- A missing check hides a bug. Add a test for the edge case.
- A typo stops the build. Read the error message top to bottom.
