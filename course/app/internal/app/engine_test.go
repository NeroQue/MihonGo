package app

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"example.com/yomu/internal/config"
)

func TestStartEngineWithoutAddress(t *testing.T) {
	cfg := config.Default()
	cfg.EngineURL = ""
	state := StartEngine(context.Background(), cfg, nil)
	if state.Client != nil {
		t.Fatal("a client was built with no address")
	}
	if !strings.Contains(state.Message, "no address") {
		t.Fatalf("message = %q", state.Message)
	}
	if state.Line() != "engine: unreachable, 0 source" {
		t.Fatalf("line = %q", state.Line())
	}
}

func TestStartEngineUnreachable(t *testing.T) {
	cfg := config.Default()
	cfg.EngineURL = "http://127.0.0.1:1"
	state := StartEngine(context.Background(), cfg, nil)
	if state.Status.Reachable {
		t.Fatal("a dead port reported reachable")
	}
	if state.Message == "" || !strings.Contains(state.Message, "unreachable") {
		t.Fatalf("message = %q", state.Message)
	}
	if state.Line() != "engine: unreachable, 0 source" {
		t.Fatalf("line = %q", state.Line())
	}
}

func TestStartEngineReady(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"data":{"sources":{"nodes":[{"id":"1","name":"MangaDex","lang":"en","contentWarning":"SAFE"}]}}}`)
	}))
	defer srv.Close()
	cfg := config.Default()
	cfg.EngineURL = srv.URL
	state := StartEngine(context.Background(), cfg, srv.Client())
	if !state.Status.Reachable || len(state.Status.Sources) != 1 {
		t.Fatalf("status = %+v", state.Status)
	}
	if state.Line() != "engine: ok, 1 source" {
		t.Fatalf("line = %q", state.Line())
	}
	if !strings.Contains(state.Message, srv.URL) {
		t.Fatalf("message does not name the engine: %q", state.Message)
	}
}

func TestStartEngineBadAddress(t *testing.T) {
	cfg := config.Default()
	cfg.EngineURL = "localhost:4567"
	state := StartEngine(context.Background(), cfg, nil)
	if state.Client != nil || !strings.Contains(state.Message, "bad address") {
		t.Fatalf("state = %+v", state)
	}
}

// TestSavedAddressIsUsedAtStartup proves the address survives a save and a
// reload, and that startup builds the client from the loaded value.
func TestSavedAddressIsUsedAtStartup(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		fmt.Fprint(w, `{"data":{"sources":{"nodes":[{"id":"1","name":"MangaDex","lang":"en","contentWarning":"SAFE"}]}}}`)
	}))
	defer srv.Close()

	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	cfg := config.Default()
	cfg.LibraryDir = dir
	cfg.DownloadsDir = filepath.Join(dir, "downloads")
	cfg.EngineURL = srv.URL
	if err := cfg.Save(path); err != nil {
		t.Fatalf("Save: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("config file: %v", err)
	}
	loaded, err := config.Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if loaded.EngineURL != srv.URL {
		t.Fatalf("loaded engine = %q", loaded.EngineURL)
	}

	state := StartEngine(context.Background(), loaded, srv.Client())
	if !state.Status.Reachable || len(state.Status.Sources) != 1 {
		t.Fatalf("status = %+v", state.Status)
	}
	if hits == 0 {
		t.Fatal("startup never called the saved engine")
	}
	if !strings.Contains(state.Message, srv.URL) {
		t.Fatalf("message does not name the saved address: %q", state.Message)
	}
}
