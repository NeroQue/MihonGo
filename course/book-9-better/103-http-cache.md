# 103. HTTP cache

**Time:** 75 min
**Builds on:** [Lesson 37 ,  One HTTP client: retry](../book-4-sources/37-http-retry.md) and [Lesson 45 ,  Cancellation and caches](../book-4-sources/45-cancel-and-cache.md). You need: the HTTP client, a response body and an injected clock.

A cache saves a response so the next request can be cheaper. A **time to live** (TTL) says how long the saved copy is fresh. Before the TTL ends, return the copy and make no request. After it ends, the copy is stale.

A stale copy is not useless. The server may reply `304 Not Modified`. That means the copy is still correct. The request sends a **validator**: `If-None-Match` with the saved ETag, or `If-Modified-Since` with the saved Last-Modified time. A 304 has no body, so keep the saved body and start a new TTL.

If the network fails while the copy is stale, **stale-if-error** can show the old body with a warning. Use this only for temporary failures: a timeout, a connection error or a 5xx. A 404 or a 401 is an answer; do not hide it behind old data.


## What you build


![103-http-cache](../images/103-http-cache.png)

A source answers the same search many times a day. A **cache** stores the response, and a **time to live** (TTL) says how long the stored copy is fresh. Inside the TTL the app answers from memory and sends nothing.

A stale copy is still useful. The server can answer `304 Not Modified` when the client sends the `ETag` or `Last-Modified` value it already has. The body does not travel, and the copy becomes fresh again for another TTL.

The app files are `internal/httpclient/client.go` and the client from Lesson 37. The lab loads one URL three times with a fixed clock and prints whether each call used the network.


## Type this

Four names carry the cache. `Response` is one reply: the body and the two validator headers. `Validators` holds those headers on their own, so the fetch function receives them and can send them back. `Entry` is one stored copy: body, validators, the time it was stored and its expiry. `Cache` owns the entries and decides when to fetch.

`Cache` holds the clock, and `Load` takes a URL, a TTL and a fetch function, so the test controls time and no request leaves the process. It returns the body, a source string and an error.

Without the stored expiry, every load refetches and the rate limit is spent on pages that never changed. Without the validators, a stale entry costs a full download instead of a `304`, and a chapter read twice can hit the rate limit twice.

```go
package main

import (
	"errors"
	"fmt"
	"time"
)

type Response struct {
	Status       int
	Body         []byte
	ETag         string
	LastModified string
}

type Validators struct {
	ETag         string
	LastModified string
}

type Entry struct {
	Body         []byte
	ETag         string
	LastModified string
	StoredAt     time.Time
	ExpiresAt    time.Time
}

type Cache struct {
	Entries map[string]Entry
	Now     func() time.Time
}

func (c *Cache) Load(url string, ttl time.Duration, fetch func(Validators) (Response, error)) ([]byte, string, error) {
	now := c.Now()
	entry, ok := c.Entries[url]
	if ok && now.Before(entry.ExpiresAt) {
		return entry.Body, "fresh", nil
	}

response, err := fetch(Validators{ETag: entry.ETag, LastModified: entry.LastModified})
	if err != nil {
		if ok {
			return entry.Body, "stale-if-error", nil
		}
		return nil, "error", err
	}

switch response.Status {
	case 304:
		if !ok || len(entry.Body) == 0 {
			return nil, "error", errors.New("cache: 304 without a saved body")
		}
		entry.StoredAt = now
		entry.ExpiresAt = now.Add(ttl)
		if response.ETag != "" {
			entry.ETag = response.ETag
		}
		if response.LastModified != "" {
			entry.LastModified = response.LastModified
		}
		c.Entries[url] = entry
		return entry.Body, "revalidated", nil
	case 200:
		entry = Entry{
			Body:         response.Body,
			ETag:         response.ETag,
			LastModified: response.LastModified,
			StoredAt:     now,
			ExpiresAt:    now.Add(ttl),
		}
		c.Entries[url] = entry
		if ok {
			return entry.Body, "updated", nil
		}
		return entry.Body, "fetched", nil
	default:
		return nil, "error", fmt.Errorf("cache: status %d", response.Status)
	}
}

func stamp(t time.Time) string {
	return t.UTC().Format("15:04")
}

func main() {
	base := time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)
	now := base
	cache := &Cache{Entries: make(map[string]Entry), Now: func() time.Time { return now }}
	fetches := 0
	fetch := func(v Validators) (Response, error) {
		fetches++
		switch fetches {
		case 1:
			return Response{Status: 200, Body: []byte("v1"), ETag: `"one"`}, nil
		case 2:
			if v.ETag != `"one"` {
				return Response{}, errors.New("missing etag")
			}
			return Response{Status: 304}, nil
		case 3:
			return Response{}, errors.New("temporary network error")
		default:
			return Response{Status: 200, Body: []byte("v2"), ETag: `"two"`}, nil
		}
	}

load := func(label string) {
		body, state, err := cache.Load("https://example.test/chapters", time.Minute, fetch)
		if err != nil {
			fmt.Printf("%s %s %v\n", label, state, err)
			return
		}
		fmt.Printf("%s %s %s\n", label, state, body)
	}

load(stamp(now))
	now = base.Add(30 * time.Second)
	load(stamp(now))
	now = base.Add(90 * time.Second)
	load(stamp(now))
	now = base.Add(2*time.Minute + 30*time.Second)
	load(stamp(now))
	now = base.Add(3 * time.Minute)
	load(stamp(now))
	fmt.Printf("fetches=%d\n", fetches)
}
```

The cache key is the full URL. A query string is part of the key; a different query is a different resource. Do not include a password or a token in the key or in a log line. If a request needs an authorization header, the cached response belongs to that identity, not to everyone.

The TTL starts when the body is stored or when a 304 confirms it. It does not start when the request was sent. A slow request must not get a longer life by accident.

The fetch function returns an error for a temporary failure. A production client decides which status codes count as temporary. Keep that decision in one function and test it.


## Run this


```bash
go run main.go
```


## See this


```text
12:00 fetched v1
12:00 fresh v1
12:01 revalidated v1
12:02 stale-if-error v1
12:03 updated v2
fetches=4
```


## How it works


### Step 1: the clock is injected

`Now func() time.Time` is a field. The lab advances it by hand, so `fresh` and `stale` are exact. A cache that calls `time.Now` cannot be tested without sleeping, and a sleeping test is slow and flaky.

The clock also makes the TTL visible in one place. A second `time.Now` call inside `Load` would read a different moment, and the expiry would disagree with the freshness check by a few milliseconds.

### Step 2: `ExpiresAt` is stored, not computed

`StoredAt` plus the TTL is written at store time. Computing it on read means a TTL change applies to entries that were stored under the old rule, and the reader cannot predict when a page expires. `Entry` keeps the rule it was stored with.

A stored expiry also survives a restart. A computed one starts again from zero on the next run, and a page cached for an hour is fetched again on every launch.

### Step 3: fresh means no request at all

`now.Before(entry.ExpiresAt)` returns the body and a source string. The caller can log `cache` or `network` and see the difference. A fresh hit that still sends a request saves nothing and doubles the rate-limit cost. Without this branch the cache cannot save a single call, and the rate limit is spent on pages that did not change.

The source string is part of the answer, not a log line written later. A screen that shows a small `cached` mark needs to know which path ran, and the value is already there when the body arrives.

### Step 4: the validators travel with the request

`ETag` and `LastModified` go out on the conditional request. A `304` means the cached body is still correct, so `Entry` keeps its bytes and gets a new `ExpiresAt`. Replacing the body on a `304` would store an empty response.

A `304` is not an error and not a miss. Treating it as either sends the caller down a path that fetches again, and the saved bytes are lost. It breaks when this part is missing in HTTP cache, so the check exists for a reason. ### Step 5: a miss is a normal path, not an error

No entry, an expired entry with a `200`, and a `304` all end with a usable body. The only error is a failed request with no usable copy. Treating a miss as an error fills the logs with ordinary first requests.

`Cache` keeps the stale body when the fetch fails, so the reader sees the page with a warning instead of an empty screen. Deleting the old entry on a failed fetch turns a short network problem into a missing chapter.


## Your turn

Add the cache without changing the public source behavior.

1. `internal/httpclient/client.go`: add an `Entry` with body, ETag, Last-Modified, stored time and expiry. Add a cache map and a clock function to `Client`. **Check:** `go build ./internal/httpclient` passes and a zero value with a nil cache still sends the request.
2. In `Get`, return a fresh entry before building a request. **Check:** two calls inside the TTL make one fake request, and both return the same body.
3. Add `If-None-Match` from the ETag and `If-Modified-Since` from the stored time. On 304, return the saved body and refresh the expiry. **Check:** the fake transport sees the validator header and the call returns the first body.
4. Add stale-if-error for a transport error and for 5xx. Do not use it for 404 or 401. **Check:** a timeout with a cached body returns the body plus a stale state; a 404 returns the 404 error.
5. Normalize the cache key: lower-case the host, keep the path and query, drop the fragment. Do not cache two different users under one key. **Check:** `https://EXAMPLE.test/a?q=1` and a different query are separate entries.
6. Add tests with a fake `RoundTripper`: fresh hit, 304, expired body, 500 with stale, 404 without stale and a cache miss. **Check:** `go test ./internal/httpclient` passes with no live network.
7. Add a small cap and eviction rule. A cache that grows without a limit is a memory leak. **Check:** an entry beyond the cap is removed and a later request fetches again.
8. `internal/sources/source.go`: give the source a small client [interface](../reference/glossary.md#interface) that exposes the cached `Get`, then call it from `Pages` or `Search`. The interface lets a test pass a fake client and lets the app pass the real one; the source does not depend on cache internals. Do not build a second cache in the source; the source names the URL and the client owns the saved response. **Check:** two source calls inside the TTL make one fake HTTP request and return the same page list.


## Check your work

- [ ] A fresh entry makes no request.
- [ ] A 304 keeps the saved body and renews the TTL.
- [ ] A temporary failure can return a stale body.
- [ ] A 404 is not hidden by stale data.
- [ ] A different query is a different cache entry.
- [ ] The cache has a size limit.
- [ ] Tests use a fake transport, not a live site.


## If it fails

- **Every request still goes out:** the cache is checked after `Do`, or the entry key is built differently on read and write. Check before the request and use one key function. - **A 304 returns an empty page:** you replaced the body with the 304 body. A 304 has no body; keep the old entry and update only the time and validators.

- **The cache never expires:** `ExpiresAt` is zero or is set from the wrong clock. Use the injected clock and add the TTL to the stored time. - **A 404 shows an old chapter list:** stale-if-error is too broad. Return the error for every 4xx except the cases you explicitly allow.

- **Two users see each other's data:** the key ignores the account or the authorization scope. Include the identity in the key, or disable the cache for that request. - **Memory keeps growing:** no maximum and no eviction. Add a cap and remove the least recently used entry. - **The test sleeps for a minute:** the test uses the real clock.

Inject `Now` and move it forward.


## Next

[Lesson 104 ,  Update feed](104-update-feed.md)

## Try it

Change one input or value in the example and re-run. Watch what changes and what stays the same.


## What can go wrong

- A typo in the code stops the build. Read the error message from top to bottom.
- A wrong file path makes the program read nothing. Print the path before you use it.
- A missing check leaves a bug hidden. Add a test for the edge case.
