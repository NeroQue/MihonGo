package search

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

const Version = 1

type Type string

const (
	TypeBook       Type = "book"
	TypeNote       Type = "note"
	TypeHighlight  Type = "highlight"
	TypeGoal       Type = "goal"
	TypeChapter    Type = "chapter"
)

// Document is one searchable item.
type Document struct {
	ID     string    `json:"id"`
	Type   Type      `json:"type"`
	Title  string    `json:"title,omitempty"`
	Author string    `json:"author,omitempty"`
	Body   string    `json:"body,omitempty"`
	Tags   []string  `json:"tags,omitempty"`
	Date   time.Time `json:"date,omitempty"`
}

// Result wraps a document with its match score.
type Result struct {
	Document
	Score int `json:"score"`
}

// Filter narrows a search.
type Filter struct {
	Types []Type
	From  time.Time
	To    time.Time
}

// Page is one page of results.
type Page struct {
	Items    []Result `json:"items"`
	Total    int      `json:"total"`
	Page     int      `json:"page"`
	PageSize int      `json:"pageSize"`
}

type stored struct {
	Version int        `json:"version"`
	Docs    []Document `json:"docs"`
}

// Index holds searchable documents and persists them to JSON.
type Index struct {
	path string
	mu   sync.Mutex
	now  func() time.Time
	docs []Document
}

func New(path string) (*Index, error) {
	if path == "" {
		return nil, errors.New("search: empty path")
	}
	idx := &Index{path: path, now: time.Now}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, fmt.Errorf("search: mkdir: %w", err)
	}
	if err := idx.load(); err != nil {
		return nil, err
	}
	return idx, nil
}

func (i *Index) load() error {
	data, err := os.ReadFile(i.path)
	if errors.Is(err, os.ErrNotExist) {
		i.docs = []Document{}
		return nil
	}
	if err != nil {
		return fmt.Errorf("search: read: %w", err)
	}
	var s stored
	if err := json.Unmarshal(data, &s); err != nil {
		return fmt.Errorf("search: decode: %w", err)
	}
	if s.Docs == nil {
		s.Docs = []Document{}
	}
	i.docs = s.Docs
	return nil
}

func (i *Index) save() error {
	s := stored{Version: Version, Docs: i.docs}
	if s.Docs == nil {
		s.Docs = []Document{}
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("search: encode: %w", err)
	}
	tmp := i.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return fmt.Errorf("search: write: %w", err)
	}
	if err := os.Rename(tmp, i.path); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("search: rename: %w", err)
	}
	return nil
}

// Add inserts or replaces a document by ID.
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

// Remove deletes a document by ID.
func (i *Index) Remove(id string) error {
	i.mu.Lock()
	defer i.mu.Unlock()
	out := i.docs[:0]
	found := false
	for _, d := range i.docs {
		if d.ID == id {
			found = true
			continue
		}
		out = append(out, d)
	}
	i.docs = out
	if !found {
		return nil
	}
	return i.save()
}

// Clear removes all documents.
func (i *Index) Clear() error {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.docs = []Document{}
	return i.save()
}

// All returns a copy of all documents.
func (i *Index) All() []Document {
	i.mu.Lock()
	defer i.mu.Unlock()
	out := make([]Document, len(i.docs))
	copy(out, i.docs)
	return out
}

// Search runs a query with optional filter and pagination.
// page is 1-based; pageSize <= 0 means all.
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
	// sort: score desc, then title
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
	// multi-word: each word contributes
	words := strings.Fields(q)
	if len(words) > 1 {
		for _, w := range words {
			if strings.Contains(title, w) {
				score += 3
			}
			if strings.Contains(body, w) {
				score += 1
			}
		}
	}
	return score
}
