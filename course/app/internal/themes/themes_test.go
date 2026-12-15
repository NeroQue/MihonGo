package themes

import (
	"os"
	"path/filepath"
	"testing"
)

func newStore(t *testing.T) *Store {
	t.Helper()
	s, err := New(filepath.Join(t.TempDir(), "themes.json"))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestEmptyPathRejected(t *testing.T) {
	if _, err := New(""); err == nil {
		t.Fatal("expected error")
	}
}

func TestDefaultSelected(t *testing.T) {
	s := newStore(t)
	if s.Selected() != "light" {
		t.Fatalf("selected: %s", s.Selected())
	}
}

func TestSetSelected(t *testing.T) {
	s := newStore(t)
	if err := s.SetSelected("dark"); err != nil {
		t.Fatal(err)
	}
	if s.Selected() != "dark" {
		t.Fatalf("selected: %s", s.Selected())
	}
	if err := s.SetSelected(""); err == nil {
		t.Fatal("expected error")
	}
}

func TestRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "themes.json")
	s, _ := New(path)
	s.SetSelected("dark")
	s.AddCustom(Theme{Name: "sepia", Background: "#F5E9D3"})
	s2, err := New(path)
	if err != nil {
		t.Fatal(err)
	}
	if s2.Selected() != "dark" {
		t.Fatalf("selected: %s", s2.Selected())
	}
	if len(s2.Custom()) != 1 {
		t.Fatalf("custom: %d", len(s2.Custom()))
	}
}

func TestMissingFileEmpty(t *testing.T) {
	s, err := New(filepath.Join(t.TempDir(), "x", "themes.json"))
	if err != nil {
		t.Fatal(err)
	}
	if s.Selected() != "light" {
		t.Fatalf("selected: %s", s.Selected())
	}
}

func TestCorruptFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "themes.json")
	os.WriteFile(path, []byte("{bad"), 0644)
	if _, err := New(path); err == nil {
		t.Fatal("expected decode error")
	}
}

func TestAddRemoveCustom(t *testing.T) {
	s := newStore(t)
	if err := s.AddCustom(Theme{Name: ""}); err == nil {
		t.Fatal("expected error")
	}
	s.AddCustom(Theme{Name: "sepia"})
	if len(s.Custom()) != 1 {
		t.Fatal("expected 1 custom")
	}
	// replace
	s.AddCustom(Theme{Name: "sepia", Background: "#000"})
	g, _ := s.Get("sepia")
	if g.Background != "#000" {
		t.Fatalf("bg: %s", g.Background)
	}
	// removing selected resets to light
	s.SetSelected("sepia")
	s.RemoveCustom("sepia")
	if s.Selected() != "light" {
		t.Fatalf("selected: %s", s.Selected())
	}
	if len(s.Custom()) != 0 {
		t.Fatal("expected 0 custom")
	}
}

func TestGetAndList(t *testing.T) {
	s := newStore(t)
	s.AddCustom(Theme{Name: "sepia"})
	if _, ok := s.Get("light"); !ok {
		t.Fatal("light should exist")
	}
	if _, ok := s.Get("nope"); ok {
		t.Fatal("nope should not exist")
	}
	list := s.List()
	if len(list) < 3 {
		t.Fatalf("list: %v", list)
	}
}

func TestRemoveMissingCustom(t *testing.T) {
	s := newStore(t)
	if err := s.RemoveCustom("nope"); err != nil {
		t.Fatal(err)
	}
}