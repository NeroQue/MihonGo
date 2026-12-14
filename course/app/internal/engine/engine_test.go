package engine

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// fakeEngine answers one GraphQL document with a fixed data object. It also
// records the request so a test can prove what the client sent.
type fakeEngine struct {
	data  string
	query string
	vars  map[string]any
	calls int
}

func (f *fakeEngine) handler(t *testing.T) http.HandlerFunc {
	t.Helper()
	return func(w http.ResponseWriter, r *http.Request) {
		f.calls++
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/api/graphql" {
			t.Errorf("path = %s, want /api/graphql", r.URL.Path)
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		var req struct {
			Query     string         `json:"query"`
			Variables map[string]any `json:"variables"`
		}
		if err := json.Unmarshal(body, &req); err != nil {
			t.Fatalf("request is not JSON: %v", err)
		}
		f.query, f.vars = req.Query, req.Variables
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, f.data)
	}
}

func newClient(t *testing.T, f *fakeEngine) *Client {
	t.Helper()
	srv := httptest.NewServer(f.handler(t))
	t.Cleanup(srv.Close)
	c, err := New(srv.URL, srv.Client())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return c
}

func TestNewRejectsBadAddress(t *testing.T) {
	for _, raw := range []string{"", "127.0.0.1:4567", "file:///tmp/engine", "http://user:pw@host"} {
		if _, err := New(raw, nil); err == nil {
			t.Errorf("New(%q) accepted a bad address", raw)
		}
	}
}

func TestEndpointKeepsPathPrefix(t *testing.T) {
	c, err := New("http://127.0.0.1:4567/suwayomi/", nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if got, want := c.Endpoint(), "http://127.0.0.1:4567/suwayomi/api/graphql"; got != want {
		t.Errorf("Endpoint() = %q, want %q", got, want)
	}
}

func TestSourcesReadsNodes(t *testing.T) {
	f := &fakeEngine{data: `{"data":{"sources":{"nodes":[
		{"id":"2499283573021220255","name":"MangaDex","lang":"en","iconUrl":"https://x/i.png","contentWarning":"SAFE"},
		{"id":"2","name":"Adult","lang":"ja","iconUrl":"","contentWarning":"NSFW"}
	]}}}`}
	c := newClient(t, f)
	list, err := c.Sources(context.Background())
	if err != nil {
		t.Fatalf("Sources: %v", err)
	}
	if len(list) != 2 || list[0].Name != "MangaDex" || list[0].NSFW || !list[1].NSFW {
		t.Fatalf("Sources = %+v", list)
	}
	if !strings.Contains(f.query, "sources") {
		t.Errorf("query does not ask for sources: %q", f.query)
	}
}

func TestGraphQLErrorIsAnError(t *testing.T) {
	f := &fakeEngine{data: `{"errors":[{"message":"Source not installed"}]}`}
	c := newClient(t, f)
	_, err := c.Sources(context.Background())
	if err == nil || !strings.Contains(err.Error(), "Source not installed") {
		t.Fatalf("err = %v, want the GraphQL message", err)
	}
}

func TestInstallSendsThePackage(t *testing.T) {
	f := &fakeEngine{data: `{"data":{"updateExtensions":{"extensions":[{"pkgName":"eu.kanade.tachiyomi.extension.en.mangadex"}]}}}`}
	c := newClient(t, f)
	if err := c.Install(context.Background(), "eu.kanade.tachiyomi.extension.en.mangadex"); err != nil {
		t.Fatalf("Install: %v", err)
	}
	ids, ok := f.vars["ids"].([]any)
	if !ok || len(ids) != 1 || ids[0] != "eu.kanade.tachiyomi.extension.en.mangadex" {
		t.Fatalf("ids = %#v", f.vars["ids"])
	}
	if !strings.Contains(f.query, "patch: {install: true}") {
		t.Errorf("install flag missing: %q", f.query)
	}
	if err := c.Install(context.Background(), "  "); err == nil {
		t.Error("Install accepted an empty package")
	}
}

func TestSearchKeepsSourceAndPage(t *testing.T) {
	f := &fakeEngine{data: `{"data":{"fetchSourceManga":{"mangas":[
		{"id":12,"title":"Blue Hour","thumbnailUrl":"https://x/12.jpg","author":"A. Writer","description":"A story"},
		{"id":0,"title":"no id"}
	],"hasNextPage":true}}}`}
	c := newClient(t, f)
	list, next, err := c.Search(context.Background(), "s1", "blue", 0)
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(list) != 1 || list[0].Title != "Blue Hour" || list[0].SourceID != "s1" || !next {
		t.Fatalf("Search = %+v next=%v", list, next)
	}
	if f.vars["page"] != float64(1) {
		t.Errorf("page = %v, want 1 for a page below the first", f.vars["page"])
	}
	if f.vars["source"] != "s1" {
		t.Errorf("source = %v", f.vars["source"])
	}
}

func TestChaptersReadRows(t *testing.T) {
	f := &fakeEngine{data: `{"data":{"fetchMangaAndChapters":{"chapters":[
		{"id":7,"name":"Arrival","chapterNumber":1,"pageCount":3,"uploadDate":1704153600000}
	]}}}`}
	c := newClient(t, f)
	list, err := c.Chapters(context.Background(), 12)
	if err != nil {
		t.Fatalf("Chapters: %v", err)
	}
	if len(list) != 1 || list[0].ID != 7 || list[0].Pages != 3 {
		t.Fatalf("Chapters = %+v", list)
	}
	if _, err := c.Chapters(context.Background(), 0); err == nil {
		t.Error("Chapters accepted id 0")
	}
}

func TestPagesResolveRelativeURLs(t *testing.T) {
	f := &fakeEngine{data: `{"data":{"fetchChapterPages":{"pages":["/api/v1/page/1","https://cdn.test/2.jpg"]}}}`}
	c := newClient(t, f)
	list, err := c.Pages(context.Background(), 7)
	if err != nil {
		t.Fatalf("Pages: %v", err)
	}
	if len(list) != 2 || list[0].Index != 0 || !strings.HasPrefix(list[0].URL, "http://") ||
		!strings.HasSuffix(list[0].URL, "/api/v1/page/1") {
		t.Fatalf("Pages = %+v", list)
	}
	if list[1].URL != "https://cdn.test/2.jpg" {
		t.Fatalf("absolute URL changed: %q", list[1].URL)
	}
}

func TestPagesRejectEmptyAndForeignSchemes(t *testing.T) {
	c := newClient(t, &fakeEngine{data: `{"data":{"fetchChapterPages":{"pages":[]}}}`})
	if _, err := c.Pages(context.Background(), 7); err == nil {
		t.Error("Pages accepted an empty list")
	}
	c = newClient(t, &fakeEngine{data: `{"data":{"fetchChapterPages":{"pages":["file:///etc/passwd"]}}}`})
	if _, err := c.Pages(context.Background(), 7); err == nil {
		t.Error("Pages accepted a file URL")
	}
}

func TestHTTPErrorNamesTheStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusBadGateway)
	}))
	defer srv.Close()
	c, err := New(srv.URL, srv.Client())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if _, err := c.Extensions(context.Background()); err == nil || !strings.Contains(err.Error(), "502") {
		t.Fatalf("err = %v, want HTTP 502", err)
	}
}

func TestAddStoreRejectsPlainWords(t *testing.T) {
	c, err := New("http://127.0.0.1:4567", nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := c.AddStore(context.Background(), "keiyoushi/extensions"); err == nil {
		t.Error("AddStore accepted a bare path")
	}
}
