# 74. Pages from an extension

**Time:** 45 min
**Builds on:** [Lesson 73 — Search and chapters](73-use-an-extension.md) and [Lesson 41 — MangaDex chapters](../book-4-sources/41-mangadex-chapters.md). You need: the source adapter and the chapter ID prefix.

A chapter is metadata. The pages are URLs. The extension returns one URL per page. The app downloads those URLs and keeps the files.

This is the last method in the source contract. It is small, but a wrong page count breaks the reader, so check the index. In the app, `internal/extensions/source.go` returns these page references, and `internal/domain/domain.go` defines the `PageRef` value they use.

## Type this

```go
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

type Fetcher interface {
	Get(ctx context.Context, url string) ([]byte, error)
}

type FetcherFunc func(ctx context.Context, url string) ([]byte, error)

func (f FetcherFunc) Get(ctx context.Context, url string) ([]byte, error) {
	return f(ctx, url)
}

type Manifest struct {
	ID        string `json:"id"`
	BaseURL   string `json:"baseURL"`
	Endpoints struct {
		Pages string `json:"pages"`
	} `json:"endpoints"`
}

type PageRef struct {
	Index int
	URL   string
}

type Source struct {
	Manifest Manifest
	Fetch    Fetcher
}

func (s Source) Pages(ctx context.Context, chapterID string) ([]PageRef, error) {
	remote, err := s.remote(chapterID)
	if err != nil {
		return nil, err
	}
	raw := strings.TrimRight(s.Manifest.BaseURL, "/") + s.Manifest.Endpoints.Pages
	raw = strings.ReplaceAll(raw, "{id}", url.PathEscape(remote))
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return nil, fmt.Errorf("bad page URL for %s", s.Manifest.ID)
	}
	data, err := s.Fetch.Get(ctx, u.String())
	if err != nil {
		return nil, err
	}
	var resp struct {
		Items []struct {
			Index int    `json:"index"`
			URL   string `json:"url"`
		} `json:"items"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}
	out := make([]PageRef, 0, len(resp.Items))
	for i, item := range resp.Items {
		if item.URL == "" {
			continue
		}
		index := item.Index
		if index == 0 && i > 0 {
			index = i
		}
		out = append(out, PageRef{Index: index, URL: item.URL})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("extension %s: chapter has no pages", s.Manifest.ID)
	}
	return out, nil
}

func (s Source) remote(id string) (string, error) {
	prefix := s.Manifest.ID + ":"
	if strings.HasPrefix(id, prefix) && len(id) > len(prefix) {
		return strings.TrimPrefix(id, prefix), nil
	}
	if strings.Contains(id, ":") {
		return "", fmt.Errorf("%s belongs to another source", id)
	}
	if id == "" {
		return "", fmt.Errorf("empty id")
	}
	return id, nil
}

const pagesJSON = `{"items":[{"index":0,"url":"https://example.test/blue/001.jpg"},
  {"index":1,"url":"https://example.test/blue/002.jpg"},
  {"index":2,"url":"https://example.test/blue/003.jpg"}]}`

func main() {
	ctx := context.Background()
	fetch := FetcherFunc(func(ctx context.Context, raw string) ([]byte, error) {
		return []byte(pagesJSON), nil
	})
	src := Source{
		Manifest: Manifest{
			ID:      "example",
			BaseURL: "https://example.test",
			Endpoints: struct {
				Pages string `json:"pages"`
			}{Pages: "/chapters/{id}/pages"},
		},
		Fetch: fetch,
	}
	pages, err := src.Pages(ctx, "example:c1")
	if err != nil {
		fmt.Println("pages:", err)
		return
	}
	fmt.Printf("pages: %d\n", len(pages))
	fmt.Println(pages[0].URL)
	fmt.Println(pages[len(pages)-1].URL)
}
```

The reader gets a URL list, not image bytes. The download manager decides when to fetch them. An index of `0` is valid for the first page, so do not treat zero as "missing" when it is the first item.

## Run this

```bash
go run main.go
```

## See this

```text
pages: 3
https://example.test/blue/001.jpg
https://example.test/blue/003.jpg
```

## Your turn

Pages are references; do not download them here.

1. Add `Pages` to the extension source. Return one `domain.PageRef` per item. **Check:** a three-item fixture returns three refs.
2. Keep the JSON index. If it is missing, use the item position. **Check:** a fixture without indexes still returns pages in order.
3. Reject an empty URL list. **Check:** the call returns a clear error, not an empty slice with `nil`.
4. Open a chapter from an installed extension in the reader. **Check:** the chapter page count equals the number of page URLs.

## Check your work

- [ ] Every ref has a usable URL.
- [ ] Missing indexes fall back to position.
- [ ] An empty list returns an error.
- [ ] The reader page count matches the URL count.

## If it fails

- **The chapter list downloads images:** remove the image request; return URLs only.
- **Every page has index 0:** preserve a real index or use `i` when the field is absent.
- **The reader opens one page short:** check whether page counts use `len(refs)` or the last index plus one.
- **A `file:` URL reaches the reader:** reject it with the same http/https rule as the other URLs.
