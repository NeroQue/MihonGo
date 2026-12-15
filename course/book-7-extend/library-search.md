# 97. Library-wide search

**Time:** 60 min
**Builds on:** [Lesson 49 ,  Library screen](../book-5-product/49-library-screen.md) and [Lesson 96 ,  Annotations and bookmarks](annotations.md). You need: a list of books and notes to search.

A library with fifty books is fine. A library with five hundred is useless without search. Search must look across books, notes, highlights and goals at once, rank the best matches first, and page through long result lists.

## What you build

![search ranking](../images/search-ranking.png)

You build an index that holds documents. Each document has a type, a title, an author, a body, tags and a date. The index matches a query against every field, ranks title matches above body matches, filters by type and date range, and paginates.

The app file is `internal/search/search.go`. It defines `Document`, `Result`, `Filter`, `Page` and `Index`. Later lessons add a search box to the library screen that calls `Index.Search`.

Three decisions matter. First, case-insensitive matching on every field. Second, a score: title ten, author eight, tags five, body one. Third, pagination with a one-based page number and a page size; the last page may be short.

## Type this

Start with the document and the result.

```go
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type Type string

const (
	TypeBook      Type = "book"
	TypeNote      Type = "note"
	TypeHighlight Type = "highlight"
	TypeGoal      Type = "goal"
)

type Document struct {
	ID     string    `json:"id"`
	Type   Type      `json:"type"`
	Title  string    `json:"title,omitempty"`
	Author string    `json:"author,omitempty"`
	Body   string    `json:"body,omitempty"`
	Tags   []string  `json:"tags,omitempty"`
	Date   time.Time `json:"date,omitempty"`
}

type Result struct {
	Document
	Score int `json:"score"`
}

type Filter struct {
	Types []Type
	From  time.Time
	To    time.Time
}

type Page struct {
	Items    []Result `json:"items"`
	Total    int      `json:"total"`
	Page     int      `json:"page"`
	PageSize int      `json:"pageSize"`
}
```

The index persists to one JSON file. Loading a missing file gives an empty index.

```go
type Index struct {
	path string
	mu   sync.Mutex
	docs []Document
}

func New(path string) (*Index, error) {
	if path == "" {
		return nil, errors.New("search: empty path")
	}
	os.MkdirAll(filepath.Dir(path), 0755)
	idx := &Index{path: path}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		idx.docs = []Document{}
		return idx, nil
	}
	if err != nil {
		return nil, err
	}
	var s struct {
		Docs []Document `json:"docs"`
	}
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, err
	}
	if s.Docs == nil {
		s.Docs = []Document{}
	}
	idx.docs = s.Docs
	return idx, nil
}
```

Adding inserts or replaces by ID. Saving is atomic.

```go
func (i *Index) Add(d Document) error {
	if d.ID == "" {
		return errors.New("search: empty id")
	}
	i.mu.Lock()
	defer i.mu.Unlock()
	for idx, existing := range i.docs {
		if existing.ID == d.ID {
			i.docs[idx] = d
			return i.save()
		}
	}
	i.docs = append(i.docs, d)
	return i.save()
}

func (i *Index) save() error {
	s := struct {
		Docs []Document `json:"docs"`
	}{Docs: i.docs}
	if s.Docs == nil {
		s.Docs = []Document{}
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := i.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, i.path)
}
```

Searching filters first, then scores, then sorts, then paginates. An empty query returns every document with score one.

```go
func (i *Index) Search(query string, f Filter, page, pageSize int) Page {
	i.mu.Lock()
	defer i.mu.Unlock()
	q := strings.ToLower(strings.TrimSpace(query))
	var results []Result
	for _, d := range i.docs {
		if !matchFilter(d, f) {
			continue
		}
		score := scoreDoc(d, q)
		if q != "" && score == 0 {
			continue
		}
		results = append(results, Result{Document: d, Score: score})
	}
	sort.Slice(results, func(a, b int) bool {
		if results[a].Score != results[b].Score {
			return results[a].Score > results[b].Score
		}
		return strings.ToLower(results[a].Title) < strings.ToLower(results[b].Title)
	})
	total := len(results)
	if pageSize <= 0 {
		pageSize = total
		if pageSize == 0 {
			pageSize = 1
		}
	}
	if page < 1 {
		page = 1
	}
	start := (page - 1) * pageSize
	if start > total {
		start = total
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	items := results[start:end]
	if items == nil {
		items = []Result{}
	}
	return Page{Items: items, Total: total, Page: page, PageSize: pageSize}
}
```

The filter checks type and date range.

```go
func matchFilter(d Document, f Filter) bool {
	if len(f.Types) > 0 {
		ok := false
		for _, t := range f.Types {
			if d.Type == t {
				ok = true
				break
			}
		}
		if !ok {
			return false
		}
	}
	if !f.From.IsZero() && d.Date.Before(f.From) {
		return false
	}
	if !f.To.IsZero() && d.Date.After(f.To) {
		return false
	}
	return true
}
```

Scoring weighs title above body.

```go
func scoreDoc(d Document, q string) int {
	if q == "" {
		return 1
	}
	score := 0
	title := strings.ToLower(d.Title)
	author := strings.ToLower(d.Author)
	body := strings.ToLower(d.Body)
	tags := strings.ToLower(strings.Join(d.Tags, " "))
	if strings.Contains(title, q) {
		score += 10
	}
	if strings.Contains(author, q) {
		score += 8
	}
	if strings.Contains(tags, q) {
		score += 5
	}
	if strings.Contains(body, q) {
		score += 1
	}
	for _, w := range strings.Fields(q) {
		if strings.Contains(title, w) {
			score += 3
		}
		if strings.Contains(body, w) {
			score += 1
		}
	}
	return score
}
```

## See this

```
total: 2
Blue Hour (10)
Rain notes (11)
notes only: 1
page1: 2 items
```

## What you learned

- Score title matches higher than body matches.
- Filter by type and date before scoring.
- Paginate with page and size; guard the last page.
- An empty query returns everything.
- Upsert by ID keeps the index consistent.

## Your task

Create `internal/search/search.go` with `Document`, `Result`, `Filter`, `Page` and `Index`. Implement `New`, `Add`, `Remove`, `Clear`, `All` and `Search`. Write tests for: empty query, no matches, multi-field match, case-insensitivity, ranking, type filter, date range, pagination boundaries, upsert, round trip, missing file, corrupt file, empty path. Run `go test ./internal/search/`.
EOF
echo done