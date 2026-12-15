package extensions

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"example.com/yomu/internal/sources"
)

func TestManagerInstallSearchRemove(t *testing.T) {
	manifest := validManifest()
	var server *httptest.Server
	mux := http.NewServeMux()
	mux.HandleFunc("/index.json", func(w http.ResponseWriter, r *http.Request) {
		index := Index{Version: 1, Extensions: []Entry{{
			ID:          manifest.ID,
			Name:        manifest.Name,
			Version:     manifest.Version,
			ManifestURL: server.URL + "/manifest.json",
		}}}
		json.NewEncoder(w).Encode(index)
	})
	mux.HandleFunc("/manifest.json", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(manifest)
	})
	mux.HandleFunc("/search", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"items": []map[string]any{{
				"id": "42", "title": "Blue Hour", "cover": "https://img.test/42.jpg",
			}},
			"total": 1, "hasNext": false,
		})
	})
	server = httptest.NewServer(mux)
	defer server.Close()
	manifest.BaseURL = server.URL

	store, err := NewStore(filepath.Join(t.TempDir(), "extensions.json"))
	if err != nil {
		t.Fatal(err)
	}
	registry := sources.NewRegistry()
	manager, err := NewManager(Repository{Fetch: HTTPFetcher{Client: server.Client()}}, store, registry)
	if err != nil {
		t.Fatal(err)
	}

	got, err := manager.Install(context.Background(), server.URL+"/index.json", "example")
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "example" || len(manager.Installed()) != 1 {
		t.Fatalf("installed = %+v, list = %+v", got, manager.Installed())
	}
	if _, ok := registry.Get("example"); !ok {
		t.Fatal("installed source is not in the registry")
	}
	found, errs := registry.Search(context.Background(), "blue")
	if len(errs) != 0 || len(found) != 1 || found[0].ID != "example:42" {
		t.Fatalf("registry search = %+v, errors = %v", found, errs)
	}

	// A new process loads the same store and registers the installed source.
	reloaded := sources.NewRegistry()
	manager2, err := NewManager(Repository{Fetch: HTTPFetcher{Client: server.Client()}}, store, reloaded)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := reloaded.Get("example"); !ok {
		t.Fatal("reloaded manager did not register the installed source")
	}
	if err := manager2.Remove("example"); err != nil {
		t.Fatal(err)
	}
	if len(manager2.Installed()) != 0 {
		t.Fatalf("installed after remove = %+v", manager2.Installed())
	}
	if _, ok := reloaded.Get("example"); ok {
		t.Fatal("removed source is still registered")
	}
}

func TestManagerErrors(t *testing.T) {
	if _, err := NewManager(Repository{}, nil, nil); err == nil {
		t.Fatal("wanted a missing fetcher error")
	}
	store, err := NewStore(filepath.Join(t.TempDir(), "extensions.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewManager(Repository{Fetch: FetcherFunc(func(context.Context, string) ([]byte, error) {
		return nil, nil
	})}, store, nil); err == nil {
		t.Fatal("wanted a missing registry error")
	}
}
