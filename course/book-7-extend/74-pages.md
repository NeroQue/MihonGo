# 74. Pages from an extension

**Time:** 45 min
**Builds on:** [Lesson 73 ,  Search and chapters](73-use-an-extension.md) and [Lesson 41 ,  MangaDex chapters](../book-4-sources/41-mangadex-chapters.md). You need: the chapter call and the download queue.

Pages are the last step before an image appears. The engine asks the extension for one URL per page, and the app downloads those URLs through the queue from Lesson 58. The reply is a list of strings, not a list of objects, so the position in the list is the index when the source sends no number.

Two engine habits make this call different from the last one. Some extensions build page paths in their own code, so the engine can return a path such as `/api/v1/page/1` instead of a full address. Others return a CDN address. The lab writes one `Client` with `call` and `Pages`, decodes the list into `Page` values, resolves a relative address against the engine, and refuses a scheme that is not HTTP. Without the resolution step the downloader gets a URL with no host, and every page fails with the same message.

## What you build

![74-pages](../images/74-pages.png)

The reader needs an ordered list of addresses, and the download queue needs to know how many pages to expect. Both come from one mutation, `fetchChapterPages`, which returns a string list.

`internal/engine/queries.go` holds `Pages` for the app, and `internal/domain/domain.go` holds the page reference the queue accepts. The lesson builds the decode and the address rules, because a bad page list breaks the reader on its first screen.

## Type this

The program starts a fake engine, calls `Pages` for one chapter, and prints three short lines. `Client` is the same small shape as Lesson 73: an address and an HTTP client. `call` posts the document and returns the decoded data.

The fake reply has three entries. The first two are paths, and the last is a full CDN address. `Pages` resolves the paths with `ResolveReference` and leaves the absolute one alone. `main` prints the count, the path of the first page and the full address of the last one, so the output does not depend on the port the test server picked. A test that printed the whole first address would pass on one run and fail on the next.

```go
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
)

type Page struct {
	Index int
	URL   string
}

type Client struct {
	URL  string
	HTTP *http.Client
}

func (c *Client) call(ctx context.Context, doc string, vars map[string]any, out any) error {
	body, err := json.Marshal(map[string]any{"query": doc, "variables": vars})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.URL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	var reply struct {
		Data   json.RawMessage `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&reply); err != nil {
		return err
	}
	if len(reply.Errors) > 0 {
		return fmt.Errorf("engine: %s", reply.Errors[0].Message)
	}
	return json.Unmarshal(reply.Data, out)
}

const pagesDoc = `mutation($id: Int!) {
  fetchChapterPages(input: {chapterId: $id}) { pages }
}`

func (c *Client) Pages(ctx context.Context, chapterID int) ([]Page, error) {
	var out struct {
		FetchChapterPages struct {
			Pages []string `json:"pages"`
		} `json:"fetchChapterPages"`
	}
	if err := c.call(ctx, pagesDoc, map[string]any{"id": chapterID}, &out); err != nil {
		return nil, err
	}
	base, err := url.Parse(c.URL)
	if err != nil {
		return nil, fmt.Errorf("engine: bad address")
	}
	list := make([]Page, 0, len(out.FetchChapterPages.Pages))
	for i, raw := range out.FetchChapterPages.Pages {
		ref, err := url.Parse(strings.TrimSpace(raw))
		if err != nil {
			return nil, fmt.Errorf("page %d: bad URL", i)
		}
		if !ref.IsAbs() {
			ref = base.ResolveReference(ref)
		}
		if ref.Scheme != "http" && ref.Scheme != "https" {
			return nil, fmt.Errorf("page %d: %q is not an http URL", i, ref.Scheme)
		}
		if ref.Host == "" {
			return nil, fmt.Errorf("page %d: no host", i)
		}
		list = append(list, Page{Index: i, URL: ref.String()})
	}
	if len(list) == 0 {
		return nil, fmt.Errorf("chapter %d: no pages", chapterID)
	}
	return list, nil
}

func main() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"data":{"fetchChapterPages":{"pages":[
			"/api/v1/page/1","/api/v1/page/2","https://cdn.test/003.jpg"]}}}`)
	}))
	defer srv.Close()

	c := &Client{URL: srv.URL, HTTP: srv.Client()}
	pages, err := c.Pages(context.Background(), 7)
	if err != nil {
		fmt.Println("pages:", err)
		return
	}
	first, _ := url.Parse(pages[0].URL)
	fmt.Printf("pages: %d\n", len(pages))
	fmt.Printf("first path: %s\n", first.Path)
	fmt.Printf("last: %s\n", pages[len(pages)-1].URL)
}
```

The count comes from the decoded list after the loop, not from the reply length, because the loop can skip an empty string. The first page keeps the index `0`, which is a real position and not a missing value.

## Run this

```bash
go run main.go
```

## See this

```text
pages: 3
first path: /api/v1/page/1
last: https://cdn.test/003.jpg
```

## How it works

### Step 1: the page call is a mutation

`pagesDoc` uses `mutation`, because asking a source for pages can hit the network and can change the source's state. A reader that treats it as a query caches the reply and never sees a new chapter file. The engine also returns `chapter` beside `pages`, so one reply can update the stored page count. A query also fails on engines that mark source calls as mutations, and the error names the field rather than the missing data.

### Step 2: a path resolves against the engine

`base.ResolveReference(ref)` turns `/api/v1/page/1` into a full address with the engine's host and port. Without this step the downloader receives a URL with an empty host, and `http.Get` fails with "unsupported protocol scheme". The same page then fails on every retry, and the reader shows one broken image per page. The queue has no way to repair the address, because the missing part is the engine host, and only the client knows it.

### Step 3: the scheme check comes after resolution

`if ref.Scheme != "http" && ref.Scheme != "https"` runs on the resolved value, so a reply of `file:///etc/passwd` stops before the queue. A downloader that trusts the source would read a local file and store it as an image. The check costs one comparison and keeps the app's file reads on the list the user chose. A page URL that points at a local path also bypasses the download queue's size and type checks, so the reader draws a file that was never a page.

### Step 4: the position is the index

`Page{Index: i}` uses the loop counter, because the reply is a plain string list. The reader builds its progress bar from this number, and the download queue names its files with it. A list with a skipped empty string keeps the original counters, so pages do not renumber and the last page still matches the count the source reported. A counter that restarts after a skip shows two pages with the same number, and the reader jumps back to the first of them.

### Step 5: an empty list is an error

`len(list) == 0` returns an error with the chapter number in the text. A `nil` slice with a `nil` error opens a reader on a blank screen, and the user cannot tell a slow source from a broken one. The series screen can show the message and offer a retry, and the download queue never starts with nothing to fetch. A message with the number also tells the app which row to mark, so the user can pick another chapter instead of reopening the series. The screen keeps the other rows tappable, and the failed one carries the reason.

## Your turn

Pages are addresses, not bytes, and the app keeps that boundary.

1. Add `Pages` to `internal/engine/queries.go`. **Check:** a three-item reply returns three page references in order.
2. Resolve a relative page path against the engine address. **Check:** the returned URL starts with the engine's scheme and host.
3. Reject a scheme that is not HTTP or HTTPS. **Check:** a `file:` entry returns an error and no list.
4. Return an error for an empty list. **Check:** the caller gets a message with the chapter ID, not an empty slice.
5. Run `cd course/app && go test ./internal/ui -run EngineReadEndToEnd`. That folder is the course's reference copy, not your app; your work stays in `~/code/yomu`. Read the test to see the order it proves: store, install, source list, search, chapters, pages. Then write the same check in your app with your own fake engine. **Check:** the reference test passes, and your test passes against your client.
6. Run the live tests against your running engine: `cd course/app && YOMU_ENGINE_URL=http://127.0.0.1:4567 go test ./internal/engine ./internal/app -run TestLiveEngine -v`. **Check:** they print source, search, chapter and page counts, all above zero. Then write the same check in your app.

## Check your work

- [ ] A relative path becomes a full address.
- [ ] An absolute CDN address is unchanged.
- [ ] A `file:` entry is rejected before the queue.
- [ ] An empty list returns an error with the chapter ID.

## If it fails

- **Every page has an empty host:** resolve against the engine base before the scheme check.
- **The first page is missing:** index `0` is a real page, so do not treat zero as "unset".
- **The reader shows one page short:** the count comes from the decoded list; check the skip rule for empty strings.
- **A `file:` URL reaches the downloader:** the check runs on the resolved URL, not on the raw string.

## Next

[Lesson 75 ,  A design pass](75-design-pass.md)
