package ui

import (
	"errors"
	"path/filepath"
	"testing"

	"example.com/yomu/internal/domain"
	"example.com/yomu/internal/library"
)

func TestLibraryCardsFromStore(t *testing.T) {
	store, err := library.New(filepath.Join(t.TempDir(), "library.json"))
	if err != nil {
		t.Fatal(err)
	}
	series := domain.Series{ID: "local:blue", Title: "Blue Hour", Origin: domain.OriginLocal}
	if err := store.PutSeries(series); err != nil {
		t.Fatal(err)
	}
	chapter := domain.Chapter{ID: "local:blue#1", SeriesID: series.ID, Number: "1", PageCount: 2}
	if err := store.PutChapter(chapter); err != nil {
		t.Fatal(err)
	}
	if err := store.PutProgress(domain.Progress{SeriesID: series.ID, ChapterID: chapter.ID, Page: 1, Total: 2}); err != nil {
		t.Fatal(err)
	}
	screen := &LibraryScreen{Repo: store}
	screen.SetTheme("dark")
	if err := screen.Load(); err != nil {
		t.Fatal(err)
	}
	if screen.Theme.Name != "dark" {
		t.Fatalf("theme = %q, want dark", screen.Theme.Name)
	}
	cards := screen.Cards()
	if len(cards) != 1 {
		t.Fatalf("cards = %+v", cards)
	}
	if cards[0].Title != "Blue Hour" || cards[0].Subtitle != "1 chapter · 50%" {
		t.Fatalf("card = %+v", cards[0])
	}
	if screen.CardErr != nil {
		t.Fatalf("unexpected card error: %v", screen.CardErr)
	}
}

type brokenCards struct{ *library.Store }

func (brokenCards) Chapters(domain.SeriesID) ([]domain.Chapter, error) {
	return nil, errors.New("broken chapter index")
}

func TestLibraryCardsKeepReadError(t *testing.T) {
	store, err := library.New(filepath.Join(t.TempDir(), "library.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := store.PutSeries(domain.Series{ID: "local:blue", Title: "Blue Hour", Origin: domain.OriginLocal}); err != nil {
		t.Fatal(err)
	}
	screen := &LibraryScreen{Repo: brokenCards{store}}
	if err := screen.Load(); err != nil {
		t.Fatal(err)
	}
	if cards := screen.Cards(); len(cards) != 1 {
		t.Fatalf("cards = %+v", cards)
	}
	if screen.CardErr == nil {
		t.Fatal("wanted the chapter read error")
	}
}
