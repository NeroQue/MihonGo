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

func TestPagesEPUB(t *testing.T) {
	path := filepath.Join(t.TempDir(), "book.epub")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	files := map[string]string{
		"META-INF/container.xml": `<?xml version="1.0"?><container version="1.0" xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="OEBPS/content.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`,
		"OEBPS/content.opf": `<?xml version="1.0"?><package xmlns="http://www.idpf.org/2007/opf" version="2.0"><manifest><item id="c1" href="ch1.xhtml" media-type="application/xhtml+xml"/><item id="c2" href="ch2.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="c1"/><itemref idref="c2"/></spine></package>`,
		"OEBPS/ch1.xhtml": "<html/>",
		"OEBPS/ch2.xhtml": "<html/>",
	}
	for name, body := range files {
		w, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	kind, err := Detect(path)
	if err != nil || kind != KindEPUB {
		t.Fatalf("detect: %v %v", kind, err)
	}
	pages, err := Pages(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(pages) != 2 {
		t.Fatalf("pages: %d", len(pages))
	}
	n, err := countPages(path)
	if err != nil || n != 2 {
		t.Fatalf("count: %d %v", n, err)
	}
}

func TestDetectEPUBByZip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "book.zip")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	w, _ := z.Create("META-INF/container.xml")
	w.Write([]byte("x"))
	z.Close()
	f.Close()
	kind, err := Detect(path)
	if err != nil {
		t.Fatal(err)
	}
	if kind != KindEPUB {
		t.Fatalf("expected EPUB, got %v", kind)
	}
}
