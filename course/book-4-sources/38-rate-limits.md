# 38. Rate limits and errors

**Time:** 60 min

**Builds on:** [Lesson 37 ,  One HTTP client: retry](37-http-retry.md). You need: the retry loop and the `429` rule.

## What you build

![38-rate-limits](../images/38-rate-limits.png)

Lesson 37 gave you one loop that retries `429` and `5xx`. Two questions are still open. Which failures deserve a retry? And what happens when the app itself sends requests too fast?

A `404` is permanent: the URL is wrong, and a second request wastes a round trip. A `429` is temporary. A `503` is temporary. The client must tell them apart, and it must wait before it sends, not after a server complains.

You add two pieces to `internal/httpclient/client.go`: an error that keeps the status code, and a small limiter that spends one permit per request. The lab prints the decision for three status codes, then shows a one-token limiter refusing the second request.

## Type this

Go has a built-in `error` [interface](../reference/glossary.md#interface). Any type with an `Error() string` method can be an error. A plain string loses the status code, so the caller cannot ask "was this a `429`?". A struct keeps the parts.

`HTTPError` holds the method, the URL and the status, and its `Error` method turns them into one line of text. `retryable` holds the policy: one function, one question, one answer for the whole app. The limiter is `limiter`, and its `take` method either spends a permit or reports how long to wait.

Both types live next to the client so every source gets the same answer. A caller that prints only the status code loses the URL, and the log then says `429` without saying which request hit the limit. That is why the error keeps all three fields.

The limiter is deliberately small: one token and one wait. A **token bucket** holds a few permits. Each request spends one permit, and the bucket refills over time. When the bucket is empty, the caller waits.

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

## How it works

### Step 1: an error that carries the status

```go
type HTTPError struct {
	Method string
	URL    string
	Status int
}
```

Three fields, all of them things a caller needs later. The URL says which request failed. The status says whether the server refused or broke. The method tells a `HEAD` from a `GET` in a log.

The method name `Error` with a capital `E` is what makes this type an error:

```go
func (e *HTTPError) Error() string {
	return fmt.Sprintf("%s %s: %d %s", e.Method, e.URL, e.Status, http.StatusText(e.Status))
}
```

The receiver is a pointer, `*HTTPError`, so `errors.As` can fill a `*HTTPError` variable in the caller. `errors.As` takes an error and a pointer to a variable, and fills that variable when the error's type matches; the pointer receiver is what makes the fill possible. `http.StatusText` turns `503` into `Service Unavailable`; the number stays in the text because it is the part a log search uses.

Printing an error calls `Error()` for you. `fmt.Println(err)` and `%s` with `err` both produce the same line.

### Step 2: the policy sits in one function

```go
func retryable(status int) bool {
	return status == http.StatusTooManyRequests || status >= 500
}
```

One line decides for the whole app. `404`, `401`, `403` and `400` return `false`. `429` and every `500` to `599` return `true`.

The function takes an `int` and returns a `bool`. It reads no state, so a test can call it with three numbers and no server. When a new source wants a different rule, the change happens here, and every caller gets it.

### Step 3: the limiter spends a permit

```go
type limiter struct {
	tokens int
	wait   time.Duration
}
```

`tokens` is the number of requests allowed right now. `wait` is what the caller must wait when the bucket is empty.

```go
func (l *limiter) take() (bool, time.Duration) {
	if l.tokens > 0 {
		l.tokens--
		return true, 0
	}
	return false, l.wait
}
```

Two return values: may I send, and how long must I wait. The receiver is a pointer because `take` changes `l.tokens`. A value receiver would decrement a copy, and the bucket would never empty.

`0` is a valid `time.Duration`, so `true, 0` needs no special case in the caller. The caller reads `ok` first and waits only when `ok` is false.

### Step 4: wait before you send

A client that sends and then reads `429` has already spent the request. A client that checks its own bucket first never sends the request at all. The server sees fewer requests, and the app keeps its allowance for the calls that matter.

Checking after the send is the mistake this design prevents. The limit exists to stop traffic, and a request already sent is traffic. Blocked for a minute, the app then retries at once, and the block is extended.

The reference client in `internal/httpclient/client.go` records the last request time per host in a map, then sleeps until the gap is long enough. The map is behind a mutex because two screens can search at the same time. The principle is the one in this lab: decide before you send.

### Step 5: read the three lines

```text
404 retry=false error=GET https://example.test: 404 Not Found
```

`retry=false` comes from `retryable`. The error text comes from `Error()`. Both read the same status, so they cannot disagree.

```text
request 2: false 1s
```

The second `take` returns `false` and the wait. A caller that ignores `ok` and sends anyway has no rate limit at all.

Read the status from the error and the decision from `retryable` and the two can never disagree, because both came from one response. Compare the printed status with a copy stored elsewhere and a refactor can change one and leave the other.

## Your turn

1. Add `RetryAfter time.Duration` to `HTTPError` and print it only when it is greater than zero. **Check:** the three status lines are unchanged, and a fourth error with `2*time.Second` prints the wait at the end of its line.
2. Change the limiter to two tokens and a `250ms` wait, and make three calls. **Check:** the first two print `true 0s`; the third prints `false 250ms`.
3. In `internal/httpclient/client.go`, use `retryable` in place of the inline status test in `Get`. **Check:** `go test ./internal/httpclient` passes, and a `404` server still sees one request.
4. Make the client refill its bucket. Record the time of the last request per host and allow the next request only after `Rate` has passed. **Check:** two searches in a row print a gap of at least `Rate` between their request times.

## Check your work

- [ ] The third `take` call returns the `250ms` wait.
- [ ] A zero `RetryAfter` adds nothing to the error text.
- [ ] The policy retries `429` and `5xx`, and nothing else.
- [ ] `HTTPError` still carries the method, the URL and the status.

## If it fails

- **The third call still waits one second:** the `wait` field is still `time.Second`. Change it to `250*time.Millisecond` in the literal.
- **`Error()` prints `retry after 0s`:** the new text is printed without a guard. Wrap it in `if e.RetryAfter > 0`.
- **A `404` is retried:** the status rule was widened to `>= 400`. Keep `429`, or `>= 500`.
- **`cannot use err (variable of type error) as *HTTPError`:** assign the concrete pointer first, `e := &HTTPError{...}`, then use `e` where an `error` is expected.

## Next

[Lesson 39 ,  The Source interface](39-source-interface.md)
