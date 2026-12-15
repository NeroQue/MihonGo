package search

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func newIdx(t *testing.T) *Index {
	t.Helper()
	idx, err := New(filepath.Join(t.TempDir(), "search.json"))
	if err != nil {
		t.Fatal(err)
	}
	return idx
}

func TestEmptyQueryReturnsAll(t *testing.T) {
	idx := newIdx(t)
	idx.Add(Document{ID: "1", Type: TypeBook, Title: "Alpha"})
	idx.Add(Document{ID: "2", Type: TypeBook, Title: "Beta"})
	p := idx.Search("", Filter{}, 1, 10)
	if p.Total != 2 {
		t.Fatalf("total: %d", p.Total)
	}
}

func TestNoMatches(t *testing.T) {
	idx := newIdx(t)
	idx.Add(Document{ID: "1", Type: TypeBook, Title: "Alpha"})
	p := idx.Search("zzz", Filter{}, 1, 10)
	if p.Total != 0 || len(p.Items) != 0 {
		t.Fatalf("total: %d items: %d", p.Total, len(p.Items))
	}
}

func TestMultiFieldMatch(t *testing.T) {
	idx := newIdx(t)
	idx.Add(Document{ID: "1", Type: TypeBook, Title: "Blue Hour", Author: "Mika", Body: "a story about rain"})
	p := idx.Search("rain", Filter{}, 1, 10)
	if p.Total != 1 {
		t.Fatalf("total: %d", p.Total)
	}
	// author match
	p2 := idx.Search("mika", Filter{}, 1, 10)
	if p2.Total != 1 {
		t.Fatalf("author total: %d", p2.Total)
	}
}

func TestCaseInsensitive(t *testing.T) {
	idx := newIdx(t)
	idx.Add(Document{ID: "1", Type: TypeBook, Title: "BLUE hour"})
	p := idx.Search("blue", Filter{}, 1, 10)
	if p.Total != 1 {
		t.Fatalf("total: %d", p.Total)
	}
}

func TestRankingTitleAboveBody(t *testing.T) {
	idx := newIdx(t)
	idx.Add(Document{ID: "body", Type: TypeBook, Title: "Other", Body: "needle in body"})
	idx.Add(Document{ID: "title", Type: TypeBook, Title: "needle", Body: "something"})
	p := idx.Search("needle", Filter{}, 1, 10)
	if len(p.Items) < 2 {
		t.Fatalf("items: %d", len(p.Items))
	}
	if p.Items[0].ID != "title" {
		t.Fatalf("first: %s", p.Items[0].ID)
	}
}

func TestFilterByType(t *testing.T) {
	idx := newIdx(t)
	idx.Add(Document{ID: "b1", Type: TypeBook, Title: "Alpha"})
	idx.Add(Document{ID: "n1", Type: TypeNote, Title: "Alpha note"})
	p := idx.Search("alpha", Filter{Types: []Type{TypeNote}}, 1, 10)
	if p.Total != 1 || p.Items[0].ID != "n1" {
		t.Fatalf("total: %d first: %v", p.Total, p.Items)
	}
}

func TestFilterByDateRange(t *testing.T) {
	idx := newIdx(t)
	d1 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	d2 := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	d3 := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	idx.Add(Document{ID: "a", Type: TypeBook, Title: "a", Date: d1})
	idx.Add(Document{ID: "b", Type: TypeBook, Title: "b", Date: d2})
	idx.Add(Document{ID: "c", Type: TypeBook, Title: "c", Date: d3})
	from := time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 2, 15, 0, 0, 0, 0, time.UTC)
	p := idx.Search("", Filter{From: from, To: to}, 1, 10)
	if p.Total != 1 || p.Items[0].ID != "b" {
		t.Fatalf("total: %d items: %+v", p.Total, p.Items)
	}
}

func TestPagination(t *testing.T) {
	idx := newIdx(t)
	for i := 0; i < 5; i++ {
		idx.Add(Document{ID: string(rune('a' + i)), Type: TypeBook, Title: "x"})
	}
	p1 := idx.Search("x", Filter{}, 1, 2)
	if len(p1.Items) != 2 || p1.Total != 5 {
		t.Fatalf("page1: items=%d total=%d", len(p1.Items), p1.Total)
	}
	p3 := idx.Search("x", Filter{}, 3, 2)
	if len(p3.Items) != 1 {
		t.Fatalf("page3: items=%d", len(p3.Items))
	}
	// out of range
	p10 := idx.Search("x", Filter{}, 10, 2)
	if len(p10.Items) != 0 {
		t.Fatalf("page10: items=%d", len(p10.Items))
	}
}

func TestUpsert(t *testing.T) {
	idx := newIdx(t)
	idx.Add(Document{ID: "1", Type: TypeBook, Title: "old"})
	idx.Add(Document{ID: "1", Type: TypeBook, Title: "new"})
	all := idx.All()
	if len(all) != 1 || all[0].Title != "new" {
		t.Fatalf("all: %+v", all)
	}
}

func TestRemove(t *testing.T) {
	idx := newIdx(t)
	idx.Add(Document{ID: "1", Type: TypeBook, Title: "a"})
	idx.Remove("1")
	if len(idx.All()) != 0 {
		t.Fatal("expected empty")
	}
	// remove missing is ok
	if err := idx.Remove("nope"); err != nil {
		t.Fatal(err)
	}
}

func TestRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "search.json")
	idx, _ := New(path)
	idx.Add(Document{ID: "1", Type: TypeBook, Title: "Alpha", Tags: []string{"t"}})
	idx2, err := New(path)
	if err != nil {
		t.Fatal(err)
	}
	all := idx2.All()
	if len(all) != 1 || all[0].Title != "Alpha" {
		t.Fatalf("reload: %+v", all)
	}
}

func TestMissingFileIsEmpty(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nope.json")
	idx, err := New(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(idx.All()) != 0 {
		t.Fatal("expected empty")
	}
}

func TestEmptyPathRejected(t *testing.T) {
	if _, err := New(""); err == nil {
		t.Fatal("expected error")
	}
}

func TestCorruptFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "search.json")
	os.WriteFile(path, []byte("{bad"), 0644)
	if _, err := New(path); err == nil {
		t.Fatal("expected decode error")
	}
}

func TestClear(t *testing.T) {
	idx := newIdx(t)
	idx.Add(Document{ID: "1", Type: TypeBook, Title: "a"})
	if err := idx.Clear(); err != nil {
		t.Fatal(err)
	}
	if len(idx.All()) != 0 {
		t.Fatal("expected empty")
	}
}
