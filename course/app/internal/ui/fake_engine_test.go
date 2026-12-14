package ui

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"example.com/yomu/internal/engine"
)

// fakeEngine is a Mihon engine with just enough state for the settings screen
// and a full read. It records each GraphQL document so a test can prove the
// order: store, then install, then read.
type fakeEngine struct {
	mu        sync.Mutex
	installed map[string]bool
	stores    []string
	calls     []string
}

func newFakeEngine() *fakeEngine {
	return &fakeEngine{installed: map[string]bool{}}
}

func (f *fakeEngine) docs() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.calls...)
}

func (f *fakeEngine) handler(t *testing.T) http.HandlerFunc {
	t.Helper()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Query     string         `json:"query"`
			Variables map[string]any `json:"variables"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("request is not JSON: %v", err)
			return
		}
		f.mu.Lock()
		defer f.mu.Unlock()
		doc := req.Query
		switch {
		case contains(doc, "fetchExtensions"):
			f.calls = append(f.calls, "fetchExtensions")
			fmt.Fprint(w, `{"data":{"fetchExtensions":{"clientMutationId":null}}}`)
		case contains(doc, "addExtensionStore"):
			f.calls = append(f.calls, "addExtensionStore")
			if v, ok := req.Variables["indexUrl"].(string); ok {
				f.stores = append(f.stores, v)
			}
			fmt.Fprint(w, `{"data":{"addExtensionStore":{"extensionStore":{"indexUrl":"https://repo.test/index.min.json"}}}}`)
		case contains(doc, "updateExtensions"):
			f.calls = append(f.calls, "updateExtensions")
			if ids, ok := req.Variables["ids"].([]any); ok && len(ids) == 1 {
				if pkg, ok := ids[0].(string); ok {
					f.installed[pkg] = contains(doc, "install: true")
				}
			}
			fmt.Fprint(w, `{"data":{"updateExtensions":{"extensions":[{"pkgName":"eu.kanade.tachiyomi.extension.all.mangadex","isInstalled":true}]}}}`)
		case contains(doc, "extensions {"):
			f.calls = append(f.calls, "extensions")
			on := false
			for _, v := range f.installed {
				on = on || v
			}
			fmt.Fprintf(w, `{"data":{"extensions":{"nodes":[{"pkgName":"eu.kanade.tachiyomi.extension.all.mangadex","name":"MangaDex","versionName":"1.4.207","lang":"all","isInstalled":%t,"apkName":"tachiyomi-all.mangadex-v1.4.207.apk","iconUrl":""}]}}}`, on)
		case contains(doc, "sources {"):
			f.calls = append(f.calls, "sources")
			fmt.Fprint(w, `{"data":{"sources":{"nodes":[{"id":"2499283573021220255","name":"MangaDex","lang":"all","iconUrl":"","contentWarning":"SAFE","extension":{"pkgName":"eu.kanade.tachiyomi.extension.all.mangadex","versionName":"1.4.207"}}]}}}`)
		case contains(doc, "fetchSourceManga"):
			f.calls = append(f.calls, "fetchSourceManga")
			fmt.Fprint(w, `{"data":{"fetchSourceManga":{"mangas":[{"id":12,"title":"Blue Hour","thumbnailUrl":"https://cdn.test/12.jpg","author":"A. Writer","description":"A story"}],"hasNextPage":false}}}`)
		case contains(doc, "manga(id"):
			f.calls = append(f.calls, "manga")
			fmt.Fprint(w, `{"data":{"manga":{"id":12,"title":"Blue Hour","thumbnailUrl":"https://cdn.test/12.jpg","author":"A. Writer","artist":"","description":"A story","genre":["Drama"],"status":"ONGOING","source":{"id":"2499283573021220255"}}}}`)
		case contains(doc, "fetchMangaAndChapters"):
			f.calls = append(f.calls, "fetchMangaAndChapters")
			fmt.Fprint(w, `{"data":{"fetchMangaAndChapters":{"chapters":[{"id":7,"name":"Arrival","chapterNumber":1,"pageCount":3,"uploadDate":0}]}}}`)
		case contains(doc, "fetchChapterPages"):
			f.calls = append(f.calls, "fetchChapterPages")
			fmt.Fprint(w, `{"data":{"fetchChapterPages":{"pages":["/api/v1/page/1","https://cdn.test/002.jpg"]}}}`)
		default:
			t.Errorf("fake engine got an unknown document: %s", doc)
			http.Error(w, "unknown document", http.StatusBadRequest)
		}
	})
}

func contains(text, part string) bool {
	for i := 0; i+len(part) <= len(text); i++ {
		if text[i:i+len(part)] == part {
			return true
		}
	}
	return false
}

// serve starts the fake and returns a client that talks to it.
func (f *fakeEngine) serve(t *testing.T) (*engine.Client, *httptest.Server) {
	t.Helper()
	srv := httptest.NewServer(f.handler(t))
	t.Cleanup(srv.Close)
	client, err := engine.New(srv.URL, srv.Client())
	if err != nil {
		t.Fatalf("engine.New: %v", err)
	}
	return client, srv
}
