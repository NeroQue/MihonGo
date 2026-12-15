package annotations

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStoreRoundTrip(t *testing.T) {
	dir := t.TempDir()
	s, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	n, err := s.AddNote("ch1", 2, "hello")
	if err != nil {
		t.Fatal(err)
	}
	h, err := s.AddHighlight("ch1", 3, "quoted", "yellow")
	if err != nil {
		t.Fatal(err)
	}
	notes, err := s.ListNotes("ch1")
	if err != nil || len(notes) != 1 || notes[0].Text != "hello" {
		t.Fatalf("notes: %+v err=%v", notes, err)
	}
	hls, err := s.ListHighlights("ch1")
	if err != nil || len(hls) != 1 || hls[0].Color != "yellow" {
		t.Fatalf("highlights: %+v err=%v", hls, err)
	}
	// reload from disk
	s2, _ := New(dir)
	notes2, _ := s2.ListNotes("ch1")
	if len(notes2) != 1 {
		t.Fatalf("reload notes: %d", len(notes2))
	}
	// delete
	if err := s.DeleteNote("ch1", n.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteHighlight("ch1", h.ID); err != nil {
		t.Fatal(err)
	}
	notes3, _ := s.ListNotes("ch1")
	if len(notes3) != 0 {
		t.Fatalf("after delete: %d", len(notes3))
	}
}

func TestStoreMissingFileIsEmpty(t *testing.T) {
	dir := t.TempDir()
	s, _ := New(dir)
	notes, err := s.ListNotes("nope")
	if err != nil || len(notes) != 0 {
		t.Fatalf("notes: %+v err=%v", notes, err)
	}
	hls, err := s.ListHighlights("nope")
	if err != nil || len(hls) != 0 {
		t.Fatalf("highlights: %+v err=%v", hls, err)
	}
}

func TestStoreEmptyDirRejected(t *testing.T) {
	if _, err := New(""); err == nil {
		t.Fatal("expected error for empty dir")
	}
}

func TestStoreInvalidInput(t *testing.T) {
	dir := t.TempDir()
	s, _ := New(dir)
	if _, err := s.AddNote("ch1", 0, "   "); err == nil {
		t.Fatal("expected error for empty note")
	}
	if _, err := s.AddNote("ch1", -1, "x"); err == nil {
		t.Fatal("expected error for negative page")
	}
	if _, err := s.AddHighlight("ch1", -1, "x", "y"); err == nil {
		t.Fatal("expected error for negative page")
	}
	if err := s.DeleteNote("ch1", "nope"); err == nil {
		t.Fatal("expected error deleting missing note")
	}
	if err := s.DeleteHighlight("ch1", "nope"); err == nil {
		t.Fatal("expected error deleting missing highlight")
	}
}

func TestStoreSanitizesChapterID(t *testing.T) {
	dir := t.TempDir()
	s, _ := New(dir)
	if _, err := s.AddNote("a/b:c", 0, "x"); err != nil {
		t.Fatal(err)
	}
	// file should exist with sanitized name
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Fatalf("expected 1 file, got %d", len(entries))
	}
	if filepath.Ext(entries[0].Name()) != ".json" {
		t.Fatalf("bad ext: %s", entries[0].Name())
	}
}

func TestStoreCorruptFile(t *testing.T) {
	dir := t.TempDir()
	s, _ := New(dir)
	os.WriteFile(filepath.Join(dir, sanitizeForTest("ch1")+".json"), []byte("{bad"), 0644)
	if _, err := s.ListNotes("ch1"); err == nil {
		t.Fatal("expected decode error")
	}
}

func sanitizeForTest(id string) string {
	// mirror package sanitize by recomputing via exported? fallback: replicate minimal
	out := ""
	for _, r := range id {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '_' || r == '-' {
			out += string(r)
		} else {
			out += "_"
		}
	}
	if out == "" {
		out = "chapter"
	}
	return out
}