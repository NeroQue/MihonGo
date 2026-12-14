# 16. Context and HTTP

**Time:** 45 minutes.

A real source is a web server. The request can be slow, or the user can leave the screen. A **context** carries a cancel signal and a deadline to the request. When the context stops, the request stops.

This lab starts a small HTTP server in the same program. That keeps the lesson offline and repeatable. The client code is the same code you will use for a real source.

The app's HTTP client lives in `internal/httpclient/client.go` and takes a context on every call.

## Type this

Replace `main.go` with this:

```go
package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"
)

func fetchStatus(ctx context.Context, client *http.Client, url string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", fmt.Errorf("build request: %w", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("get %s: %w", url, err)
	}
	defer resp.Body.Close()

	return resp.Status, nil
}

func main() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "ok")
	}))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	status, err := fetchStatus(ctx, srv.Client(), srv.URL)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("local:", status)
}
```

Run it:

```bash
go run .
```

You should see:

```text
local: 200 OK
```

This needs no network. The server listens on a random local port. `srv.Client()` is an HTTP client that trusts that test server.

## Why it works

```text
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()
```

`context.Background()` is the empty parent. `WithTimeout` makes a child that cancels itself after five seconds. It returns the context and a `cancel` function.

`defer cancel()` runs when `main` returns. It frees the timer and tells the request that no more work is needed. Always call `cancel`, even when the deadline already passed.

```text
http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
```

This builds a `GET` request with the context attached. `http.MethodGet` is the string `"GET"`. The last argument is the body; `nil` means no body.

`http.Get(url)` is shorter, but it cannot take a context. For an app, the longer form is the right one.

```text
resp, err := client.Do(req)
```

`Do` sends the request. A network failure returns an error. The response has a status, headers and a body. `client` is a parameter so a test can pass `srv.Client()` or a fake.

```text
defer resp.Body.Close()
```

The body holds a network connection. Close it when you are done. If you forget, connections leak. `defer` runs the close when the function returns, even on the error path after this line.

```text
return resp.Status, nil
```

`resp.Status` is text such as `"200 OK"`. `resp.StatusCode` is the number `200`. A 404 is **not** a Go error; check the code if you need to branch on it.

## Break it on purpose

Change the timeout to one nanosecond:

```text
ctx, cancel := context.WithTimeout(context.Background(), 1*time.Nanosecond)
```

Run it. You should see an error like:

```text
error: get http://127.0.0.1:PORT/: context deadline exceeded
```

The port number changes. **Check:** the error contains `context deadline exceeded` and the program does not crash. Change the timeout back to `5*time.Second`.

## Error wrapping

```text
fmt.Errorf("get %s: %w", url, err)
```

`%w` wraps the original error. The message keeps the URL, and the original cause stays in the error chain. A caller can ask `errors.Is(err, context.DeadlineExceeded)` and get true. A `%v` would only keep the text and lose the cause.

## Your turn

Keep the test server. The checks are about the client, not a public website.

1. Call `fetchStatus` a second time against the same `srv.URL`. **Check:** the second call also returns `200 OK`.
2. Print both statuses with different labels, such as `first:` and `second:`. **Check:** the terminal shows two `200 OK` lines.
3. Move the second call after the context deadline by cancelling before it. **Check:** the second call returns an error containing `context canceled`, and the first result is still printed.

To try a real site, replace `srv.URL` with `https://example.com/` and use `http.DefaultClient`. That needs a network connection and can fail for reasons outside your program. Keep the local lab as your repeatable check.

You now have an HTTP client with a deadline. Book 1 is finished.

## Check

1. What does a context carry?
2. Why is `defer cancel()` required?
3. What is the difference between `resp.Status` and `resp.StatusCode`?

## Next

[Book 2 — Fyne from zero](../book-2-fyne/README.md) starts with a real window. Keep your `yomu` folder; you will add the window to it.
