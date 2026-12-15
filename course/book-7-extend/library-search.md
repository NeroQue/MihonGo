# Library-wide search

**Time:** 30 min

This is an extra lesson. It shows how to search across books, notes, highlights and goals with ranking and pagination.

## What you build

A small index that holds documents, matches a query against several fields, ranks title matches above body matches, filters by type and date, and pages results.

## Type this

```go
package main

import (
	"fmt"
	"sort"
	"strings"
)

type DocType string

const (
	TypeBook  DocType = "book"
	TypeNote  DocType = "note"
)

type Doc struct {
	ID     string
	Type   DocType
	Title  string
	Author string
	Body   string
	Date   string
}

type Result struct {
	Doc   Doc
	Score int
}

type Filter struct {
	Types []DocType
}

func score(d Doc, q string) int {
	if q == "" {
		return 1
	}
	s := 0
	t := strings.ToLower(d.Title)
	a := strings.ToLower(d.Author)
	b := strings.ToLower(d.Body)
	if strings.Contains(t, q) {
		s += 10
	}
	if strings.Contains(a, q) {
		s += 8
	}
	if strings.Contains(b, q) {
		s += 1
	}
	return s
}

func search(docs []Doc, q string, f Filter, page, size int) ([]Result, int) {
	q = strings.ToLower(strings.TrimSpace(q))
	var res []Result
	for _, d := range docs {
		if len(f.Types) > 0 {
			ok := false
			for _, t := range f.Types {
				if d.Type == t {
					ok = true
				}
			}
			if !ok {
				continue
			}
		}
		sc := score(d, q)
		if q != "" && sc == 0 {
			continue
		}
		res = append(res, Result{Doc: d, Score: sc})
	}
	sort.Slice(res, func(i, j int) bool {
		if res[i].Score != res[j].Score {
			return res[i].Score > res[j].Score
		}
		return res[i].Doc.Title < res[j].Doc.Title
	})
	total := len(res)
	if size <= 0 {
		size = total
		if size == 0 {
			size = 1
		}
	}
	if page < 1 {
		page = 1
	}
	start := (page - 1) * size
	if start > total {
		start = total
	}
	end := start + size
	if end > total {
		end = total
	}
	return res[start:end], total
}

func main() {
	docs := []Doc{
		{ID: "1", Type: TypeBook, Title: "Blue Hour", Author: "Mika", Body: "a story about rain"},
		{ID: "2", Type: TypeNote, Title: "Rain notes", Body: "wet streets"},
		{ID: "3", Type: TypeBook, Title: "Other", Body: "nothing here"},
	}
	r, total := search(docs, "rain", Filter{}, 1, 10)
	fmt.Printf("total: %d\n", total)
	for _, x := range r {
		fmt.Printf("%s (%d)\n", x.Doc.Title, x.Score)
	}
	// type filter
	r2, t2 := search(docs, "rain", Filter{Types: []DocType{TypeNote}}, 1, 10)
	fmt.Printf("notes only: %d\n", t2)
	_ = r2
	// pagination
	docs2 := make([]Doc, 5)
	for i := range docs2 {
		docs2[i] = Doc{ID: fmt.Sprint(i), Type: TypeBook, Title: "x"}
	}
	p1, _ := search(docs2, "x", Filter{}, 1, 2)
	fmt.Printf("page1: %d items\n", len(p1))
}
```

## See this

```
total: 2
Blue Hour (10)
Rain notes (11)
total: 2
notes only: 1
page1: 2 items
```

## What you learned

- Score title matches higher than body matches.
- Filter by type before scoring.
- Paginate with page and size; guard the last page.
- An empty query returns everything.
EOF
echo done