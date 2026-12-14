# 73. Search and chapters

**Time:** 75 min
**Builds on:** [Lesson 72 — The repository index](72-repository-index.md), [Lesson 39 — The Source interface](../book-4-sources/39-source-interface.md) and [Lesson 41 — MangaDex chapters](../book-4-sources/41-mangadex-chapters.md). You need: an installed manifest, the source contract and the chapter feed.

## What you build

Lesson 72 installed a manifest and stored it. An installed manifest is a source, and the app has one contract for sources from Lesson 39. The extension gets no new type. It gets an adapter that satisfies that contract, and the adapter turns four endpoint paths into `Search`, `Series` and `Chapters`. Every ID it returns carries the extension ID as a prefix, so `example:42` names one record in one source. The app files are `internal/extensions/source.go` and the registry.

## Type this

The program turns one installed manifest into a source. `Source` holds a `Manifest` and a `Fetcher`. `Manifest` carries the ID, the base URL and its `Endpoints`, which are the four path templates. `Fetcher` has one method, `Get`, and `FetcherFunc` is a function that satisfies it, so `main` answers with a map and the lab needs no server.

`Source` has five methods. `Search` sends the query and decodes a `SeriesPage`. `Chapters` sends a series ID and decodes a `ChapterPage`. `Series` and `Chapter` are the rows inside those two pages. `endpoint` builds a URL from a template and a map of values, `getJSON` fetches and decodes in one step, and `remote` handles the `example:` prefix.

Without the prefix, a chapter ID from one source can reach another source and open the wrong series. Without `getJSON`, each method repeats the same three error checks and one of them forgets. Lesson 71 wrote the manifest rules; this lesson turns the manifest into the contract from Lesson 39.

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
const chaptersJSON = `{"items":[{"id":"c1","number":"1","title":"Arrival","pages":3},{"id":"c2","number":"2","title":"Signal","pages":2}],"total":2,"hasNext":false}`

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
		Manifest: Manifest{ID: "example", BaseURL: "https://example.test", Endpoints: Endpoints{
			Search: "/search?q={query}&page={page}", Series: "/series/{id}", Chapters: "/series/{id}/chapters", Pages: "/chapters/{id}/pages"}},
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

## Run this

```bash
go run main.go
```

## See this

```text
search: example:blue Blue Hour
chapters: 2
```

## How it works

### Step 1: the prefix and the endpoint stay inside the source

Results carry `example:42`, and `remote` strips the prefix before a request and rejects an ID from another source. The prefix names the source that owns the record, because two sources can both have a chapter called `42`. A wrong ID fails before any request leaves the app. Without the prefix the series screen opens a chapter from the first source that answers, and the reader shows pages from a different series. The prefix is added once, at the edge, so the rest of the app treats every ID as opaque text.

`endpoint` trims a trailing slash from the base URL, replaces each `{key}` with its escaped value, and parses the result. `url.QueryEscape` makes a search term safe inside a query string, and `url.PathEscape` makes one value safe as a path segment. A URL with no host is an error, so a manifest cannot send a request into nowhere. A term with a space that is not escaped returns a 404, and the app reports a missing source instead of a bad query. The same builder serves all four endpoints, so one escaping rule covers search, series, chapters and pages.

### Step 2: a failed fetch is an error

`getJSON` returns the fetch error and the decode error unchanged, and both callers pass them up. The screen then shows an error state instead of an empty list, and a user can tell a server failure from a source with no results. A decoder that ignores the status code turns a 500 page into an empty list, and the user retries a search that will never work. Both callers return the error unchanged, so the screen shows the reason the source gave, not a message invented by the UI.

### Step 3: the adapter stays small because the manifest is data

The app owns the names of the JSON fields, and the extension supplies only URLs. That is why a manifest cannot run code, and why this adapter is one file. `Search` and `Chapters` each have one fetch and one decode, and the shape of the answer lives in `SeriesPage` and `ChapterPage`. A new source means a new manifest, not a new Go file, which is the whole reason for Lesson 71. When an endpoint changes, one string in the manifest moves and no Go code needs a review.

## Your turn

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

## Next

[Lesson 74 — Pages from an extension](74-pages.md)
