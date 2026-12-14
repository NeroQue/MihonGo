package extensions

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func manifestWithID(id string) Manifest {
	m := validManifest()
	m.ID = id
	m.Name = "Source " + id
	return m
}

func TestRepositoryInstall(t *testing.T) {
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
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(index); err != nil {
			t.Error(err)
		}
	})
	mux.HandleFunc("/manifest.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(manifest); err != nil {
			t.Error(err)
		}
	})
	server = httptest.NewServer(mux)
	defer server.Close()
	manifest.BaseURL = server.URL

	repo := Repository{Fetch: HTTPFetcher{Client: server.Client()}}
	index, err := repo.Index(context.Background(), server.URL+"/index.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(index.Extensions) != 1 || index.Extensions[0].ID != "example" {
		t.Fatalf("index = %+v", index)
	}
	got, err := repo.Install(context.Background(), server.URL+"/index.json", "example")
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "example" || got.BaseURL != server.URL || got.Endpoints.Pages != "/chapters/{id}/pages" {
		t.Fatalf("manifest = %+v", got)
	}
}

func TestRepositoryErrors(t *testing.T) {
	manifest := validManifest()
	var server *httptest.Server
	mux := http.NewServeMux()
	mux.HandleFunc("/index.json", func(w http.ResponseWriter, r *http.Request) {
		index := Index{Version: 1, Extensions: []Entry{{
			ID: "example", Name: "Example", Version: "1.2.3", ManifestURL: server.URL + "/manifest.json",
		}}}
		json.NewEncoder(w).Encode(index)
	})
	mux.HandleFunc("/manifest.json", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(manifest)
	})
	mux.HandleFunc("/bad-index.json", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"version":2,"extensions":[]}`)
	})
	server = httptest.NewServer(mux)
	defer server.Close()
	manifest.BaseURL = server.URL

	repo := Repository{Fetch: HTTPFetcher{Client: server.Client()}}
	if _, err := repo.Install(context.Background(), server.URL+"/index.json", "missing"); err == nil {
		t.Fatal("wanted a missing id error")
	}
	if _, err := repo.Index(context.Background(), server.URL+"/bad-index.json"); err == nil {
		t.Fatal("wanted a bad index version error")
	}
	if _, err := repo.Index(context.Background(), "file:///tmp/index.json"); err == nil {
		t.Fatal("wanted a bad URL error")
	}
	if _, err := (Repository{}).Index(context.Background(), server.URL); err == nil {
		t.Fatal("wanted a missing fetcher error")
	}

	manifest.ID = "other"
	if _, err := repo.Install(context.Background(), server.URL+"/index.json", "example"); err == nil {
		t.Fatal("wanted a manifest id error")
	}
	manifest = validManifest()
	manifest.BaseURL = server.URL
	manifest.Version = "9.9.9"
	if _, err := repo.Install(context.Background(), server.URL+"/index.json", "example"); err == nil {
		t.Fatal("wanted a manifest version error")
	}
}

func TestHTTPFetcher(t *testing.T) {
	large := strings.Repeat("x", maxBody+1)
	mux := http.NewServeMux()
	mux.HandleFunc("/large", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, large)
	})
	mux.HandleFunc("/fail", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "no", http.StatusBadGateway)
	})
	mux.HandleFunc("/ok", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "hello")
	})
	server := httptest.NewServer(mux)
	defer server.Close()
	fetch := HTTPFetcher{Client: server.Client()}
	if got, err := fetch.Get(context.Background(), server.URL+"/ok"); err != nil || string(got) != "hello" {
		t.Fatalf("Get() = %q, %v", got, err)
	}
	if _, err := fetch.Get(context.Background(), server.URL+"/fail"); err == nil || !strings.Contains(err.Error(), "502") {
		t.Fatalf("Get() error = %v", err)
	}
	if _, err := fetch.Get(context.Background(), server.URL+"/large"); err == nil || !strings.Contains(err.Error(), "2 MiB") {
		t.Fatalf("Get() error = %v", err)
	}
}

func TestFetcherFunc(t *testing.T) {
	fetch := FetcherFunc(func(ctx context.Context, url string) ([]byte, error) {
		return []byte(url), nil
	})
	data, err := fetch.Get(context.Background(), "https://example.test/a")
	if err != nil || string(data) != "https://example.test/a" {
		t.Fatalf("Get() = %q, %v", data, err)
	}
}

func TestStoreLifecycle(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "extensions.json")
	store, err := NewStore(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Add(manifestWithID("b")); err != nil {
		t.Fatal(err)
	}
	if err := store.Add(manifestWithID("a")); err != nil {
		t.Fatal(err)
	}
	if got := store.List(); len(got) != 2 || got[0].ID != "a" || got[1].ID != "b" {
		t.Fatalf("List() = %+v", got)
	}
	updated := manifestWithID("a")
	updated.Name = "Updated"
	if err := store.Add(updated); err != nil {
		t.Fatal(err)
	}
	if got := store.List(); len(got) != 2 || got[0].Name != "Updated" {
		t.Fatalf("List() after update = %+v", got)
	}
	if err := store.Save(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
	reloaded, err := NewStore(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := reloaded.List(); len(got) != 2 || got[0].Name != "Updated" {
		t.Fatalf("reloaded List() = %+v", got)
	}
	if err := reloaded.Remove("a"); err != nil {
		t.Fatal(err)
	}
	if err := reloaded.Remove("a"); err == nil {
		t.Fatal("wanted a remove error")
	}
	if err := reloaded.Save(); err != nil {
		t.Fatal(err)
	}
	last, err := NewStore(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := last.List(); len(got) != 1 || got[0].ID != "b" {
		t.Fatalf("last List() = %+v", got)
	}
	if err := store.Add(Manifest{ID: "bad"}); err == nil {
		t.Fatal("wanted a validation error")
	}
}

func TestStoreErrors(t *testing.T) {
	if _, err := NewStore(""); err == nil {
		t.Fatal("wanted an empty path error")
	}
	path := filepath.Join(t.TempDir(), "extensions.json")
	if err := os.WriteFile(path, []byte(`{"version":2,"manifests":[]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := NewStore(path); err == nil {
		t.Fatal("wanted a version error")
	}
	if err := os.WriteFile(path, []byte(`{"version":1,"manifests":[{"id":"x"}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := NewStore(path); err == nil {
		t.Fatal("wanted a manifest validation error")
	}
}
