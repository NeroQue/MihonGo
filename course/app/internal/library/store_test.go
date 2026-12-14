package library

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"example.com/yomu/internal/domain"
)

func testSeries(id domain.SeriesID, title string) domain.Series {
	return domain.Series{ID: id, Title: title, Origin: domain.OriginLocal}
}

func testChapter(s domain.Series, id domain.ChapterID, n string) domain.Chapter {
	return domain.Chapter{ID: id, SeriesID: s.ID, Number: n, PageCount: 2}
}

func TestStoreRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "library.json")
	store, err := New(path)
	if err != nil {
		t.Fatal(err)
	}
	s := testSeries("s1", "Blue Hour")
	ch := testChapter(s, "c1", "1")
	if err := store.PutSeries(s); err != nil {
		t.Fatal(err)
	}
	if err := store.PutChapter(ch); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	if err := store.PutProgress(domain.Progress{SeriesID: s.ID, ChapterID: ch.ID, Page: 1, Total: 2, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if err := store.Save(); err != nil {
		t.Fatal(err)
	}

	again, err := New(path)
	if err != nil {
		t.Fatal(err)
	}
	list := again.Series()
	if len(list) != 1 || list[0].Title != "Blue Hour" {
		t.Fatalf("series = %+v", list)
	}
	chapters, err := again.Chapters(s.ID)
	if err != nil || len(chapters) != 1 || chapters[0].PageCount != 2 {
		t.Fatalf("chapters = %+v, %v", chapters, err)
	}
	if got := again.Series()[0].UnreadCount; got != 1 {
		t.Fatalf("unread = %d, want 1", got)
	}
	continueList, err := again.Continue(5)
	if err != nil || len(continueList) != 1 {
		t.Fatalf("continue = %+v, %v", continueList, err)
	}
}

func TestStoreRecoversBackup(t *testing.T) {
	path := filepath.Join(t.TempDir(), "library.json")
	store, err := New(path)
	if err != nil {
		t.Fatal(err)
	}
	first := testSeries("s1", "Blue Hour")
	if err := store.PutSeries(first); err != nil {
		t.Fatal(err)
	}
	if err := store.Save(); err != nil {
		t.Fatal(err)
	}
	if err := store.PutSeries(testSeries("s2", "Paper Moon")); err != nil {
		t.Fatal(err)
	}
	if err := store.Save(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("{broken"), 0o644); err != nil {
		t.Fatal(err)
	}
	again, err := New(path)
	if err != nil {
		t.Fatal(err)
	}
	list := again.Series()
	if len(list) != 1 || list[0].Title != "Blue Hour" {
		t.Fatalf("backup list = %+v", list)
	}
}

func TestStoreDelete(t *testing.T) {
	path := filepath.Join(t.TempDir(), "library.json")
	store, err := New(path)
	if err != nil {
		t.Fatal(err)
	}
	s := testSeries("s1", "Blue Hour")
	if err := store.PutSeries(s); err != nil {
		t.Fatal(err)
	}
	for i, n := range []string{"1", "2"} {
		ch := testChapter(s, domain.ChapterID("c"+n), n)
		if err := store.PutChapter(ch); err != nil {
			t.Fatal(err)
		}
		_ = i
	}
	if err := store.PutProgress(domain.Progress{SeriesID: s.ID, ChapterID: "c1", Page: 2, Total: 9}); err != nil {
		t.Fatal(err)
	}
	if err := store.Delete(s.ID); err != nil {
		t.Fatal(err)
	}
	if got := len(store.Series()); got != 0 {
		t.Fatalf("series = %d, want 0", got)
	}
	if got, err := store.Chapters(s.ID); err != nil || len(got) != 0 {
		t.Fatalf("chapters = %v, %v, want empty", len(got), err)
	}
	if got, err := store.Progress(s.ID); err != nil || got.Page != 0 {
		t.Fatalf("progress = %+v, %v, want zero", got, err)
	}
}
