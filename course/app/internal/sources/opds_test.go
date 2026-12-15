package sources

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/yomu/internal/domain"
)

const opdsFeedXML = `<?xml version="1.0" encoding="UTF-8"?>
<feed xmlns="http://www.w3.org/2005/Atom">
  <title>Catalog</title>
  <entry>
    <title>Blue Hour</title>
    <id>blue-hour</id>
    <summary>A story.</summary>
    <link rel="http://opds-spec.org/acquisition" href="http://example.com/blue-hour.cbz" type="application/x-cbz"/>
  </entry>
</feed>`

func TestOPDSSearch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/atom+xml")
		w.Write([]byte(opdsFeedXML))
	}))
	defer srv.Close()

	o := NewOPDS("opds", "OPDS", srv.URL)
	page, err := o.Search(context.Background(), "blue", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 1 || page.Items[0].Title != "Blue Hour" {
		t.Fatalf("got %+v", page.Items)
	}
}

func TestOPDSChaptersAndPages(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/atom+xml")
		w.Write([]byte(opdsFeedXML))
	}))
	defer srv.Close()

	o := NewOPDS("opds", "OPDS", srv.URL)
	series, err := o.Series(context.Background(), domain.RemoteSeriesID("opds", "blue-hour"))
	if err != nil {
		t.Fatal(err)
	}
	ch, err := o.Chapters(context.Background(), series.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(ch.Items) != 1 {
		t.Fatalf("chapters: %d", len(ch.Items))
	}
	pages, err := o.Pages(context.Background(), ch.Items[0])
	if err != nil {
		t.Fatal(err)
	}
	if len(pages) != 1 || !strings.Contains(pages[0].URL, "cbz") {
		t.Fatalf("pages: %+v", pages)
	}
}

func TestOPDSSeriesNotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/atom+xml")
		w.Write([]byte(opdsFeedXML))
	}))
	defer srv.Close()
	o := NewOPDS("opds", "OPDS", srv.URL)
	if _, err := o.Series(context.Background(), "nope"); err == nil {
		t.Fatal("expected error")
	}
}