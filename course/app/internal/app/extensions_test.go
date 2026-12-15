package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/yomu/internal/engine"
	"example.com/yomu/internal/sources"
)

const pkgName = "eu.kanade.tachiyomi.extension.all.mangadex"

func fakeEngineServer(t *testing.T) *httptest.Server {
	t.Helper()
	installed := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Query string `json:"query"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		doc := req.Query
		switch {
		case containsText(doc, "fetchExtensions"):
			fmt.Fprint(w, `{"data":{"fetchExtensions":{"clientMutationId":null}}}`)
		case containsText(doc, "addExtensionStore"):
			fmt.Fprint(w, `{"data":{"addExtensionStore":{"extensionStore":{"indexUrl":"https://repo.test/index.min.json"}}}}`)
		case containsText(doc, "updateExtensions"):
			installed = containsText(doc, "install: true") && !containsText(doc, "uninstall: true")
			fmt.Fprintf(w, `{"data":{"updateExtensions":{"extensions":[{"pkgName":%q,"isInstalled":true}]}}}`, pkgName)
		case containsText(doc, "extensions {"):
			fmt.Fprintf(w, `{"data":{"extensions":{"nodes":[{"pkgName":%q,"name":"MangaDex","versionName":"1.4.207","lang":"all","isInstalled":%t}]}}}`, pkgName, installed)
		case containsText(doc, "sources {"):
			if !installed {
				fmt.Fprint(w, `{"data":{"sources":{"nodes":[]}}}`)
				return
			}
			fmt.Fprint(w, `{"data":{"sources":{"nodes":[{"id":"2499283573021220255","name":"MangaDex","lang":"all","contentWarning":"SAFE","extension":{"pkgName":"eu.kanade.tachiyomi.extension.all.mangadex","versionName":"1.4.207"}}]}}}`)
		default:
			http.Error(w, "unknown document", http.StatusBadRequest)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func containsText(text, part string) bool {
	for i := 0; i+len(part) <= len(text); i++ {
		if text[i:i+len(part)] == part {
			return true
		}
	}
	return false
}

func TestInstallMakesTheSourceAvailableWithoutRestart(t *testing.T) {
	srv := fakeEngineServer(t)
	client, err := engine.New(srv.URL, srv.Client())
	if err != nil {
		t.Fatalf("engine.New: %v", err)
	}
	manager, err := engine.NewManager(client)
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	registry := sources.NewRegistry()
	extensions, err := NewExtensions(manager, registry)
	if err != nil {
		t.Fatalf("NewExtensions: %v", err)
	}
	ctx := context.Background()

	if _, err := extensions.Install(ctx, "https://repo.test/index.min.json", pkgName); err != nil {
		t.Fatalf("Install: %v", err)
	}
	src, ok := registry.Get("2499283573021220255")
	if !ok {
		t.Fatal("installed source is not in the registry")
	}
	if src.Info().Name != "MangaDex" {
		t.Fatalf("source = %+v", src.Info())
	}
	installed, err := extensions.Installed(ctx)
	if err != nil || len(installed) != 1 {
		t.Fatalf("installed = %+v, err = %v", installed, err)
	}
	if err := extensions.Remove(ctx, pkgName); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if _, ok := registry.Get("2499283573021220255"); ok {
		t.Fatal("removed source is still in the registry")
	}
}

func TestNewExtensionsNeedsBothSides(t *testing.T) {
	if _, err := NewExtensions(nil, sources.NewRegistry()); err == nil {
		t.Fatal("accepted a nil manager")
	}
	if _, err := NewExtensions(&engine.Manager{}, nil); err == nil {
		t.Fatal("accepted a nil registry")
	}
}
