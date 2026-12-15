package formats

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

func writeFile(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestScanFolder(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "Chapter 1", "001.jpg"))
	writeFile(t, filepath.Join(root, "Chapter 1", "002.jpg"))
	writeFile(t, filepath.Join(root, "Chapter 2", "001.jpg"))
	s, chapters, err := ScanSeries(root)
	if err != nil {
		t.Fatal(err)
	}
	if s.Title == "" || len(chapters) != 2 {
		t.Fatalf("series = %+v, chapters = %+v", s, chapters)
	}
	if chapters[0].PageCount != 2 || chapters[0].SortKey != 1 {
		t.Fatalf("first chapter = %+v", chapters[0])
	}
}

func TestPagesCBZ(t *testing.T) {
	path := filepath.Join(t.TempDir(), "chapter.cbz")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	for _, name := range []string{"002.jpg", "001.jpg"} {
		w, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte("x")); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	pages, err := Pages(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(pages) != 2 || pages[0].Path != "001.jpg" {
		t.Fatalf("pages = %+v", pages)
	}
}
