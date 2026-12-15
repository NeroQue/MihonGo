# 16. Context and HTTP

**Time:** 45 minutes.
**Builds on:** [Lesson 15 ,  Goroutines and channels](15-goroutines-and-channels.md). You need: goroutines, channels, and the program that starts with `go run .`.

## What you build

![16-context-and-http](../images/16-context-and-http.png)

A source is a web server somewhere else. The reply can arrive in 40 ms or in 40 s. In between, the user gets bored and closes the screen. The [goroutine](../reference/glossary.md#goroutine) that waits for the reply keeps running, and its result goes to a screen that no longer exists.

A **context** carries a stop signal and a deadline to the code that is waiting. When the context stops, the HTTP request stops with it. The same context can cross three functions, which is why it is passed as the first parameter.

An HTTP call has four parts you must handle: build the request, send it, read the status, and close the body. Miss the last one and the connection stays open.

This lab starts a small HTTP server inside the program, so it needs no network and prints the same line every time. The app's client is `internal/httpclient/client.go`, and every function there takes a context first.

## Type this

`http.NewRequestWithContext` builds a request and ties it to a **context**. A context carries a deadline and a stop signal through every function that takes it as the first parameter.

`context.WithTimeout` returns two values: the context and a cancel function. Call cancel when the work ends, even after success, so the timer stops and the memory is freed.

The status line is `resp.Status`, text such as `200 OK`. The number alone is `resp.StatusCode`, and code compares numbers, because the text can change.

`defer resp.Body.Close()` runs when `fetchStatus` returns. Without that line the connection stays open until the program exits, and a loop of requests runs out of connections.

Read the program in two halves. The top half is a function that fetches one URL. The bottom half builds a test server and calls that function with a five second deadline.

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

## Run this

```bash
cd ~/code/yomu
go run .
```

## See this

```text
local: 200 OK
```

The server listens on a random port on your machine for a moment. Nothing leaves your computer.

## How it works

### Step 1: a real server inside the program

```text
srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "ok")
}))
defer srv.Close()
```

`httptest.NewServer` starts a real HTTP server on a free local port and returns a value with its address in `srv.URL`. `http.HandlerFunc` turns a function into a handler: it takes the writer `w` and the request `r`.

The handler writes the reply body with `fmt.Fprintln(w, "ok")`. The status is `200 OK` because nothing set a different one.

`defer srv.Close()` stops the server when `main` returns. Without it, the program keeps the port open until the process exits.

### Step 2: a context with a deadline

```text
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()
```

`context.Background()` is the empty starting point. `WithTimeout` makes a child context that cancels itself after five seconds. It returns two values: the context and a `cancel` function.

`defer cancel()` frees the timer and tells every request using this context that the work is over. Call it even when the deadline passed. A context whose cancel is never called keeps its timer and its parent reference alive.

Remove the line and the program still prints the right answer, which is why the mistake survives review. The leak shows up later: a reader who opens forty chapters leaves forty timers running until each deadline expires. It breaks when this part is missing in Context and HTTP, so the check exists for a reason. ### Step 3: attach the context to the request

```text
req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
```

The context is the first argument. When `ctx` stops, this request stops, wherever it is. `http.MethodGet` is the string `"GET"`. The last argument is the request body, and `nil` means there is none.

`http.Get(url)` is shorter but takes no context. A screen that can close needs the longer form. For Context and HTTP, step Step 3: attach the context to the request matters because without it the value is wrong and the program fails. ### Step 4: send it and close the body

```text
resp, err := client.Do(req)
if err != nil { ... }
defer resp.Body.Close()
```

`Do` sends the request and waits for the reply headers. A network failure returns an error and no response. Always check `err` before you touch `resp`, because `resp` can be nil.

The body is a stream, not a string. It holds a connection from the transport pool. `defer resp.Body.Close()` returns the connection when the function ends, including on the error path after that line. A body that is never closed leaks a connection, and after enough of them the program waits forever.

The `client` is a parameter, so a test can pass `srv.Client()`. That client trusts the test server's certificate and needs no setup.

### Step 5: status text and status code

```text
return resp.Status, nil
```

`resp.Status` is the text `"200 OK"`. `resp.StatusCode` is the number `200`. Use the number in `if` statements and the text in messages.

Compare the text and the program breaks on a server that answers `404 Not Found` with different wording, or on HTTP/2 where the same code arrives with a different phrase. The number is part of the protocol; the text is a comment.

A `404` is a complete HTTP answer, not a Go error. `Do` returns `nil` for the error. If the code matters, compare `resp.StatusCode` yourself.

### Step 6: break the deadline

This step proves the deadline is real. Shrink the timeout to one millisecond and the call returns `context deadline exceeded` instead of the status line, so the code path that handles a slow server is the one you just ran.

Change the timeout to one nanosecond:

```text
ctx, cancel := context.WithTimeout(context.Background(), 1*time.Nanosecond)
```

Run it and you should see:

```text
error: get http://127.0.0.1:PORT: Get "http://127.0.0.1:PORT": context deadline exceeded
```

The port number changes on every run. The phrase `context deadline exceeded` is the part to remember. The program prints the error and returns; it does not crash or hang. Change the timeout back to `5*time.Second`.

### Step 7: keep the cause with `%w`

```text
fmt.Errorf("get %s: %w", url, err)
```

`%w` wraps the original error inside a new one. The message gains the URL, and the cause stays reachable. A caller can ask `errors.Is(err, context.DeadlineExceeded)` and get `true`.

`%v` would keep only the text. The message would look the same and the cause would be gone, so the caller could not tell a timeout from a refused connection.

## Your turn

1. Call `fetchStatus` a second time with the same context and the same URL. Print the two results with different labels. **Check:** the terminal shows `first: 200 OK` and `second: 200 OK`.
2. Call `cancel()` before the second call, and keep the first call before it. **Check:** the first line still prints `200 OK`, and the second prints an error containing `context canceled`.
3. Add `req.Header.Set("Accept", "application/json")` inside `fetchStatus` after the request is built. In the handler, reply with `http.Error(w, "no accept", http.StatusBadRequest)` when `r.Header.Get("Accept")` is empty. **Check:** the status prints `200 OK` with the header line and `400 Bad Request` without it.
4. Make the handler sleep for 50 ms with `time.Sleep`, and set the deadline to 10 ms. **Check:** the program prints `context deadline exceeded` and ends in well under a second.

## Check your work

- [ ] `go run .` prints `local: 200 OK` and exits on its own.
- [ ] The request is built with `http.NewRequestWithContext`, not `http.Get`.
- [ ] `defer resp.Body.Close()` runs after the error check on `Do`.
- [ ] A one nanosecond deadline prints `context deadline exceeded` and no panic.
- [ ] `cancel()` is deferred right after `WithTimeout` returns.

## If it fails

- **`undefined: httptest`:** the import is `net/http/httptest`, not `net/http`. Both lines are needed.
- **`context deadline exceeded` on a five second deadline:** the machine is overloaded or the deadline was edited. Check the number in `WithTimeout`.
- **`panic: runtime error: invalid memory address or nil pointer dereference`:** `resp` is nil because `err` was ignored. Check `err` before `resp.Body`.
- **The program never exits:** a server or a response body was left open. Both need `defer Close()`.
- **`cannot use ctx (variable of type context.Context) as ...`:** the context must be the first parameter of every function that uses it, and every caller must pass it down.

## Next

[Lesson 17 ,  Install Fyne and open a window](../book-2-fyne/17-install-and-window.md) starts with a real window. Keep your `yomu` folder. You add the window to it.


## Try it

Change one value in the example and re-run. Notice what changes.
