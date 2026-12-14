package extensions

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/yomu/internal/domain"
)

func sourceServer(t *testing.T) (*httptest.Server, *Manifest) {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/search", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"items":[{"id":"42","title":"Blue Hour","cover":"https://img.test/42.jpg","summary":"A story","author":["A"]}],"total":1,"hasNext":true}`)
	})
	mux.HandleFunc("/series/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/chapters") {
			fmt.Fprint(w, `{"items":[{"id":"c1","number":"1","title":"Arrival","pages":3,"publishedAt":"2024-01-02T00:00:00Z"},{"id":"c2","number":"2.5","pages":2}],"total":2,"hasNext":false}`)
			return
		}
		if strings.HasSuffix(r.URL.Path, "/bad") {
			http.Error(w, "no", http.StatusBadGateway)
			return
		}
		fmt.Fprint(w, `{"id":"42","title":"Blue Hour","summary":"A story","cover":"https://img.test/42.jpg","author":["A"]}`)
	})
	mux.HandleFunc("/chapters/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"items":[{"index":0,"url":"https://img.test/1.jpg"},{"index":1,"url":"https://img.test/2.jpg"}]}`)
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	m := validManifest()
	m.BaseURL = server.URL
	m.Language = "en"
	m.NSFW = false
	return server, &m
}

func TestSourceSearch(t *testing.T) {
	server, manifest := sourceServer(t)
	src := NewSource(*manifest, HTTPFetcher{Client: server.Client()})
	if info := src.Info(); info.ID != "example" || info.Name != "Example Source" || info.Language != "en" {
		t.Fatalf("Info() = %+v", info)
	}
	page, err := src.Search(context.Background(), "blue hour", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 1 {
		t.Fatalf("items = %+v", page.Items)
	}
	got := page.Items[0]
	if got.ID != "example:42" || got.Title != "Blue Hour" || got.Origin != domain.OriginRemote || got.SourceID != "example" {
		t.Fatalf("series = %+v", got)
	}
	if got.Cover.URL != "https://img.test/42.jpg" || len(got.Author) != 1 || got.Author[0] != "A" {
		t.Fatalf("series metadata = %+v", got)
	}
	if page.Total != 1 || !page.HasNext {
		t.Fatalf("page = %+v", page)
	}
	if _, err := src.Search(context.Background(), "a&b", 1); err != nil {
		t.Fatal(err)
	}
}

func TestSourceSeries(t *testing.T) {
	server, manifest := sourceServer(t)
	src := NewSource(*manifest, HTTPFetcher{Client: server.Client()})
	got, err := src.Series(context.Background(), "example:42")
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "example:42" || got.Title != "Blue Hour" || got.Cover.URL != "https://img.test/42.jpg" {
		t.Fatalf("Series() = %+v", got)
	}
	if _, err := src.Series(context.Background(), "42"); err != nil {
		t.Fatal(err)
	}
	if _, err := src.Series(context.Background(), "other:42"); err == nil {
		t.Fatal("wanted a source mismatch error")
	}
	if _, err := src.Series(context.Background(), "bad"); err == nil || !strings.Contains(err.Error(), "502") {
		t.Fatalf("Series() error = %v", err)
	}
}

func TestSourceChapters(t *testing.T) {
	server, manifest := sourceServer(t)
	src := NewSource(*manifest, HTTPFetcher{Client: server.Client()})
	page, err := src.Chapters(context.Background(), "example:42")
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 2 || page.Total != 2 || page.HasNext {
		t.Fatalf("page = %+v", page)
	}
	first := page.Items[0]
	if first.ID != "example:c1" || first.SeriesID != "example:42" || first.Number != "1" || first.PageCount != 3 || first.SortKey != 1 {
		t.Fatalf("chapter = %+v", first)
	}
	if page.Items[1].SortKey != 2.5 || page.Items[1].Title != "" {
		t.Fatalf("chapter = %+v", page.Items[1])
	}
	if _, err := src.Chapters(context.Background(), "42"); err != nil {
		t.Fatal(err)
	}
}

func TestSourcePages(t *testing.T) {
	server, manifest := sourceServer(t)
	src := NewSource(*manifest, HTTPFetcher{Client: server.Client()})
	refs, err := src.Pages(context.Background(), domain.Chapter{ID: "example:c1"})
	if err != nil {
		t.Fatal(err)
	}
	if len(refs) != 2 || refs[0].Index != 0 || refs[1].URL != "https://img.test/2.jpg" {
		t.Fatalf("Pages() = %+v", refs)
	}
	refs, err = src.Pages(context.Background(), domain.Chapter{ID: "c1"})
	if err != nil || len(refs) != 2 {
		t.Fatalf("Pages() raw = %+v, %v", refs, err)
	}
}

func TestSourceRejectsNonHTTPURLs(t *testing.T) {
	manifest := validManifest()
	manifest.BaseURL = "https://example.test"
	fetch := FetcherFunc(func(ctx context.Context, raw string) ([]byte, error) {
		if strings.Contains(raw, "/search") {
			return []byte(`{"items":[{"id":"1","title":"Bad","cover":"file:///etc/passwd"}],"total":1}`), nil
		}
		return []byte(`{"items":[{"index":0,"url":"file:///etc/passwd"}]}`), nil
	})
	src := NewSource(manifest, fetch)
	page, err := src.Search(context.Background(), "bad", 0)
	if err != nil {
		t.Fatal(err)
	}
	if page.Items[0].Cover.URL != "" {
		t.Fatalf("cover = %q, want empty", page.Items[0].Cover.URL)
	}
	if _, err := src.Pages(context.Background(), domain.Chapter{ID: "example:c1"}); err == nil {
		t.Fatal("wanted a bad page URL error")
	}
}

func TestSourceErrors(t *testing.T) {
	server, manifest := sourceServer(t)
	manifest.Name = ""
	src := NewSource(*manifest, HTTPFetcher{Client: server.Client()})
	if _, err := src.Search(context.Background(), "blue", 0); err == nil {
		t.Fatal("wanted a manifest error")
	}

	*manifest = validManifest()
	manifest.BaseURL = server.URL
	src = NewSource(*manifest, nil)
	if _, err := src.Search(context.Background(), "blue", 0); err == nil {
		t.Fatal("wanted a fetcher error")
	}
	if _, err := src.Series(context.Background(), ""); err == nil {
		t.Fatal("wanted an empty id error")
	}
}
