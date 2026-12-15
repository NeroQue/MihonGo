# Annotations and bookmarks

**Time:** 30 min

This is an extra lesson. It shows how to store notes and highlights per chapter and look them up later.

## What you build

A small store that keeps annotations (notes, highlights, bookmarks) keyed by series and chapter, with add, list and delete.

## Type this

```go
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"
)

type Kind string

const (
	Note      Kind = "note"
	Highlight Kind = "highlight"
	Bookmark  Kind = "bookmark"
)

type Annotation struct {
	ID        string    `json:"id"`
	SeriesID  string    `json:"seriesId"`
	ChapterID string    `json:"chapterId"`
	Kind      Kind      `json:"kind"`
	Body      string    `json:"body"`
	Page      int       `json:"page"`
	CreatedAt time.Time `json:"createdAt"`
}

type Store struct {
	path  string
	items map[string]Annotation
}

func New(path string) (*Store, error) {
	if path == "" {
		return nil, errors.New("empty path")
	}
	os.MkdirAll(filepath.Dir(path), 0755)
	s := &Store{path: path, items: map[string]Annotation{}}
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if err == nil {
		var f struct {
			Items []Annotation `json:"items"`
		}
		if err := json.Unmarshal(data, &f); err != nil {
			return nil, err
		}
		for _, a := range f.Items {
			s.items[a.ID] = a
		}
	}
	return s, nil
}

func (s *Store) save() error {
	type f struct {
		Items []Annotation `json:"items"`
	}
	out := f{}
	for _, a := range s.items {
		out.Items = append(out.Items, a)
	}
	sort.Slice(out.Items, func(i, j int) bool { return out.Items[i].ID < out.Items[j].ID })
	data, _ := json.MarshalIndent(out, "", "  ")
	tmp := s.path + ".tmp"
	os.WriteFile(tmp, data, 0644)
	return os.Rename(tmp, s.path)
}

func (s *Store) Add(a Annotation) error {
	if a.ID == "" {
		return errors.New("empty id")
	}
	if a.CreatedAt.IsZero() {
		a.CreatedAt = time.Now().UTC()
	}
	s.items[a.ID] = a
	return s.save()
}

func (s *Store) ForChapter(seriesID, chapterID string) []Annotation {
	var out []Annotation
	for _, a := range s.items {
		if a.SeriesID == seriesID && a.ChapterID == chapterID {
			out = append(out, a)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out
}

func (s *Store) Delete(id string) error {
	delete(s.items, id)
	return s.save()
}

func main() {
	dir, _ := os.MkdirTemp("", "ann")
	s, _ := New(filepath.Join(dir, "ann.json"))
	s.Add(Annotation{ID: "1", SeriesID: "s1", ChapterID: "c1", Kind: Note, Body: "great page", Page: 3})
	s.Add(Annotation{ID: "2", SeriesID: "s1", ChapterID: "c1", Kind: Highlight, Body: "key idea", Page: 5})
	list := s.ForChapter("s1", "c1")
	fmt.Printf("count: %d\n", len(list))
	for _, a := range list {
		fmt.Printf("%s: %s (p%d)\n", a.Kind, a.Body, a.Page)
	}
}
```

## See this

```
count: 2
note: great page (p3)
highlight: key idea (p5)
```

## What you learned

- Key annotations by series and chapter, not just by book.
- Store a kind so notes, highlights and bookmarks share one table.
- Sort by creation time so the list reads in order.
- Delete by ID; missing IDs are not an error.
EOF
echo done