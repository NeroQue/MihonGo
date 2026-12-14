# 73. Search and chapters

**Time:** 75 min
**Builds on:** [Lesson 72 — The repository index](72-repository-index.md), [Lesson 39 — The Source interface](../book-4-sources/39-source-interface.md) and [Lesson 41 — MangaDex chapters](../book-4-sources/41-mangadex-chapters.md). You need: an installed manifest, the source contract and the chapter feed.

An installed extension is one more source. The app does not care that a manifest described it. It calls `Search` and `Chapters` through the same interface as MangaDex. This lesson turns the endpoint strings into those calls and uses fixed JSON, so it needs no network. The page URLs are next.

In the app, this adapter is `internal/extensions/source.go`. It satisfies the same `sources.Source` contract as `internal/sources/source.go`, and `internal/extensions/manager.go` registers it at startup.

## Type this

```go
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

type Fetcher interface {
	Get(ctx context.Context, url string) ([]byte, error)
}

type FetcherFunc func(ctx context.Context, url string) ([]byte, error)

func (f FetcherFunc) Get(ctx context.Context, url string) ([]byte, error) {
	return f(ctx, url)
}

type Endpoints struct {
	Search   string `json:"search"`
	Series   string `json:"series"`
	Chapters string `json:"chapters"`
	Pages    string `json:"pages"`
}

type Manifest struct {
	ID        string    `json:"id"`
	BaseURL   string    `json:"baseURL"`
	Endpoints Endpoints `json:"endpoints"`
}

type Series struct {
	ID     string
	Title  string
	Author []string
}

type Chapter struct {
	ID     string
	Number string
	Title  string
	Pages  int
}

type SeriesPage struct {
	Items   []Series
	Total   int
	HasNext bool
}

type ChapterPage struct {
	Items   []Chapter
	Total   int
	HasNext bool
}

type Source struct {
	Manifest Manifest
	Fetch    Fetcher
}

func (s Source) Search(ctx context.Context, query string, page int) (SeriesPage, error) {
	raw, err := s.endpoint(s.Manifest.Endpoints.Search, map[string]string{
		"query": url.QueryEscape(query),
		"page":  strconv.Itoa(page + 1),
	})
	if err != nil {
		return SeriesPage{}, err
	}
	var resp struct {
		Items []struct {
			ID     string   `json:"id"`
			Title  string   `json:"title"`
			Author []string `json:"author"`
		} `json:"items"`
		Total   int  `json:"total"`
		HasNext bool `json:"hasNext"`
	}
	if err := s.getJSON(ctx, raw, &resp); err != nil {
		return SeriesPage{}, err
	}
	out := make([]Series, 0, len(resp.Items))
	for _, item := range resp.Items {
		out = append(out, Series{
			ID:     s.Manifest.ID + ":" + item.ID,
			Title:  item.Title,
			Author: item.Author,
		})
	}
	return SeriesPage{Items: out, Total: resp.Total, HasNext: resp.HasNext}, nil
}

func (s Source) Chapters(ctx context.Context, seriesID string) (ChapterPage, error) {
	remote, err := s.remote(seriesID)
	if err != nil {
		return ChapterPage{}, err
	}
	raw, err := s.endpoint(s.Manifest.Endpoints.Chapters, map[string]string{
		"id": url.PathEscape(remote),
	})
	if err != nil {
		return ChapterPage{}, err
	}
	var resp struct {
		Items []struct {
			ID     string `json:"id"`
			Number string `json:"number"`
			Title  string `json:"title"`
			Pages  int    `json:"pages"`
		} `json:"items"`
		Total   int  `json:"total"`
		HasNext bool `json:"hasNext"`
	}
	if err := s.getJSON(ctx, raw, &resp); err != nil {
		return ChapterPage{}, err
	}
	out := make([]Chapter, 0, len(resp.Items))
	for _, item := range resp.Items {
		out = append(out, Chapter{
			ID:     s.Manifest.ID + ":" + item.ID,
			Number: item.Number,
			Title:  item.Title,
			Pages:  item.Pages,
		})
	}
	return ChapterPage{Items: out, Total: resp.Total, HasNext: resp.HasNext}, nil
}

func (s Source) endpoint(path string, values map[string]string) (string, error) {
	raw := strings.TrimRight(s.Manifest.BaseURL, "/") + path
	for key, value := range values {
		raw = strings.ReplaceAll(raw, "{"+key+"}", value)
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return "", fmt.Errorf("bad URL for %s", s.Manifest.ID)
	}
	return u.String(), nil
}

func (s Source) getJSON(ctx context.Context, raw string, out any) error {
	data, err := s.Fetch.Get(ctx, raw)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, out)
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

const searchJSON = `{"items":[{"id":"blue","title":"Blue Hour","author":["A. Writer"]}],"total":1,"hasNext":false}`
const chaptersJSON = `{"items":[{"id":"c1","number":"1","title":"Arrival","pages":3},
  {"id":"c2","number":"2","title":"Signal","pages":2}],"total":2,"hasNext":false}`

func main() {
	ctx := context.Background()
	fetch := FetcherFunc(func(ctx context.Context, raw string) ([]byte, error) {
		switch {
		case strings.Contains(raw, "/search"):
			return []byte(searchJSON), nil
		case strings.Contains(raw, "/series/") && strings.HasSuffix(raw, "/chapters"):
			return []byte(chaptersJSON), nil
		default:
			return nil, fmt.Errorf("no fixture for %s", raw)
		}
	})
	src := Source{
		Manifest: Manifest{
			ID:      "example",
			BaseURL: "https://example.test",
			Endpoints: Endpoints{
				Search:   "/search?q={query}&page={page}",
				Series:   "/series/{id}",
				Chapters: "/series/{id}/chapters",
				Pages:    "/chapters/{id}/pages",
			},
		},
		Fetch: fetch,
	}

	results, err := src.Search(ctx, "blue", 0)
	if err != nil {
		fmt.Println("search:", err)
		return
	}
	series := results.Items[0]
	fmt.Printf("search: %s %s\n", series.ID, series.Title)

	chapters, err := src.Chapters(ctx, series.ID)
	if err != nil {
		fmt.Println("chapters:", err)
		return
	}
	fmt.Printf("chapters: %d\n", len(chapters.Items))
}
```

The manifest uses `{query}`, `{page}` and `{id}`. The source fills them. `url.QueryEscape` makes a search value safe for a query string; `url.PathEscape` makes one value safe as a path segment. The app owns the names of the JSON fields; the extension only supplies the URLs. That is why a manifest is safe to install from a repository: it cannot run code.

## Run this

```bash
go run main.go
```

## See this

```text
search: example:blue Blue Hour
chapters: 2
```

## Your turn

Test the adapter before you put it in the registry. `Series` fetches one record by ID with the same helpers; `Search` and `Chapters` return pages.

1. Implement `Search`, `Series` and `Chapters` on the extension source. **Check:** one happy-path `httptest` server returns the expected series title and chapter numbers.
2. Prefix every remote ID with the extension ID. Reject an ID that belongs to another source. **Check:** the returned ID is `example:42`, and a foreign ID returns an error.
3. Add a 500-response test for each endpoint. **Check:** each call returns an error and no partial result.
4. Register every installed extension at startup, and keep writes in the app. **Check:** an installed source appears once, and the adapter returns only data and URLs.

## Check your work

- [ ] Search results use prefixed IDs.
- [ ] A foreign ID is rejected.
- [ ] A 500 returns an error, not an empty success.

## If it fails

- **An ID has two prefixes:** strip the source prefix once, then add it back in one place.
- **A query with a space returns 404:** URL-escape the query before you place it in the endpoint.
- **A 500 is decoded as data:** check the response status before `json.Decoder`.
