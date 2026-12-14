# 72. The repository index

**Time:** 75 min
**Builds on:** [Lesson 71 — The extension manifest](71-extension-manifest.md). You need: the manifest fields and the validation rules.

An index is not a plugin loader. It lists offers. The app checks each manifest and decides what to trust. The exact index and manifest fields are in [the extension format reference](../reference/extensions.md).

## What you build

An **index** is a JSON file with a version and a list of entries. Each entry names an extension and the URL of its manifest. The app fetches the index, validates it, and shows the entries. Installing one fetches the manifest and checks that its ID and version match.

## Type this

The program reads an index, installs one entry, and prints what it got. `indexJSON` and `manifestJSON` are fixed strings, and `FetcherFunc` answers by URL, so the program runs with no network. `Repository.Index` decodes the list. `Repository.Install` fetches one manifest by ID and returns it.

Read the two `Validate` methods. The index checks its version and rejects a repeated ID. The manifest checks its own fields. Both run before the app trusts the data, so a bad file fails at the boundary instead of inside a screen.

`Entry` and `Manifest` are separate types for a reason. The index lists offers; a manifest describes one source. Keeping them apart means a change to the list does not change the installed record.

```go
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

var (
	idPattern      = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,63}$`)
	versionPattern = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)
)

type Fetcher interface {
	Get(ctx context.Context, url string) ([]byte, error)
}

type FetcherFunc func(ctx context.Context, url string) ([]byte, error)

func (f FetcherFunc) Get(ctx context.Context, url string) ([]byte, error) {
	return f(ctx, url)
}

type Entry struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Version     string `json:"version"`
	ManifestURL string `json:"manifestURL"`
}

type Index struct {
	Version    int     `json:"version"`
	Extensions []Entry `json:"extensions"`
}

func (i Index) Validate() error {
	if i.Version != 1 {
		return fmt.Errorf("index version %d, want 1", i.Version)
	}
	seen := map[string]bool{}
	for _, e := range i.Extensions {
		if e.ID == "" || seen[e.ID] {
			return fmt.Errorf("bad or repeated id %q", e.ID)
		}
		seen[e.ID] = true
		if e.Name == "" || !versionPattern.MatchString(e.Version) {
			return fmt.Errorf("entry %s is incomplete", e.ID)
		}
		u, err := url.Parse(e.ManifestURL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return fmt.Errorf("entry %s has a bad manifest URL", e.ID)
		}
	}
	return nil
}

type Manifest struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Version   string `json:"version"`
	BaseURL   string `json:"baseURL"`
	Endpoints struct {
		Search   string `json:"search"`
		Series   string `json:"series"`
		Chapters string `json:"chapters"`
		Pages    string `json:"pages"`
	} `json:"endpoints"`
}

func (m Manifest) Validate() error {
	if !idPattern.MatchString(m.ID) {
		return fmt.Errorf("manifest has an invalid id")
	}
	if strings.TrimSpace(m.Name) == "" || !versionPattern.MatchString(m.Version) {
		return fmt.Errorf("manifest has an invalid name or version")
	}
	u, err := url.Parse(m.BaseURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("manifest base URL is not http")
	}
	for name, endpoint := range map[string]string{
		"search":   m.Endpoints.Search,
		"series":   m.Endpoints.Series,
		"chapters": m.Endpoints.Chapters,
		"pages":    m.Endpoints.Pages,
	} {
		if !strings.HasPrefix(endpoint, "/") {
			return fmt.Errorf("manifest has a bad %s endpoint", name)
		}
	}
	return nil
}

type Repository struct {
	Fetch Fetcher
}

func (r Repository) Index(ctx context.Context, indexURL string) (Index, error) {
	data, err := r.Fetch.Get(ctx, indexURL)
	if err != nil {
		return Index{}, err
	}
	var index Index
	if err := json.Unmarshal(data, &index); err != nil {
		return Index{}, fmt.Errorf("index: %w", err)
	}
	if err := index.Validate(); err != nil {
		return Index{}, err
	}
	return index, nil
}

func (r Repository) Install(ctx context.Context, indexURL, id string) (Manifest, error) {
	index, err := r.Index(ctx, indexURL)
	if err != nil {
		return Manifest{}, err
	}
	var entry Entry
	for _, e := range index.Extensions {
		if e.ID == id {
			entry = e
			break
		}
	}
	if entry.ID == "" {
		return Manifest{}, fmt.Errorf("%q is not in the index", id)
	}
	data, err := r.Fetch.Get(ctx, entry.ManifestURL)
	if err != nil {
		return Manifest{}, err
	}
	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return Manifest{}, fmt.Errorf("manifest: %w", err)
	}
	if err := m.Validate(); err != nil {
		return Manifest{}, err
	}
	if m.ID != entry.ID || m.Version != entry.Version {
		return Manifest{}, fmt.Errorf("manifest does not match the index")
	}
	return m, nil
}

const indexJSON = `{"version":1,"extensions":[
  {"id":"example","name":"Example Source","version":"1.0.0","manifestURL":"https://repo.test/example.json"}
]}`

const manifestJSON = `{"id":"example","name":"Example Source","version":"1.0.0",
  "baseURL":"https://example.test",
  "endpoints":{"search":"/search","series":"/series/{id}","chapters":"/series/{id}/chapters","pages":"/chapters/{id}/pages"}}`

func main() {
	ctx := context.Background()
	fetch := FetcherFunc(func(ctx context.Context, raw string) ([]byte, error) {
		switch raw {
		case "https://repo.test/index.json":
			return []byte(indexJSON), nil
		case "https://repo.test/example.json":
			return []byte(manifestJSON), nil
		default:
			return nil, fmt.Errorf("no fixture for %s", raw)
		}
	})
	repo := Repository{Fetch: fetch}
	index, err := repo.Index(ctx, "https://repo.test/index.json")
	if err != nil {
		fmt.Println("index:", err)
		return
	}
	fmt.Printf("index: %d extension\n", len(index.Extensions))
	m, err := repo.Install(ctx, "https://repo.test/index.json", "example")
	if err != nil {
		fmt.Println("install:", err)
		return
	}
	fmt.Printf("installed: %s %s\n", m.ID, m.Version)
	fmt.Printf("source: %s\n", m.Name)
}
```

## Run this

```bash
go run main.go
```

## See this

```text
index: 1 extension
installed: example 1.0.0
source: Example Source
```

## How it works

### Step 1: the index carries its own version

`Index.Version` must be `1`. The first field a reader checks is the format it is reading.

### Step 2: a repeated ID is an error

`seen[e.ID]` catches two entries for one extension. The app cannot tell which manifest is newer, so the file is refused. The URL check is the one from Lesson 71: http or https, with a host.

### Step 3: the fetcher and the store stay small

`FetcherFunc` lets a test pass a closure, and the real fetcher caps the body at two MiB. `Add`, `Remove`, `List` and `Save` use the temp file and rename from Lesson 32. The index carries the manifest URL; the manifest carries the source URL, so a repository can move a manifest without changing the extension ID.

## Your turn

One layer, one test. `httptest` is a Go package that starts a small local HTTP server for a test. The server returns the body you choose, and `defer srv.Close()` stops it. An **atomic** save writes a temporary file in the same folder, flushes it, then renames it over the old file; a reader never sees a half-written store.

1. Add a fetcher with a 2 MiB body cap and a non-200 error. Test both with `httptest`. **Check:** the oversized and failed responses return errors before JSON decoding.
2. Fetch and validate the index: version 1, unique IDs, names, three-part versions and http/https manifest URLs. **Check:** a repeated ID, a missing version part and a `file:` URL all fail.
3. Fetch one manifest. Validate it, then compare its ID and version with the index entry. **Check:** a mismatch fails before the store changes.
4. Add a store with `Add`, `Remove`, `List` and atomic `Save`. **Check:** a reload keeps the installed list and a duplicate ID does not appear twice.
5. Put the repository, store and registry behind `Manager`, then wire the index and installed list into `internal/ui/settings.go`. **Check:** install and remove survive a reopen, and the buttons call the manager, not the store.

## Check your work

- [ ] The body cap stops at 2 MiB.
- [ ] A repeated index ID is rejected.
- [ ] A manifest mismatch touches no store file.
- [ ] A remove survives a restart.

## If it fails

- **The index installs a different source:** compare the manifest ID and version with the entry before saving.
- **A failed install leaves a source behind:** save first, then register; roll the store back if registration fails.
- **A removed source returns after restart:** save the removal, not only the in-memory list.
- **The settings screen freezes:** fetch off the UI goroutine and apply the rows with `fyne.Do`.

## Next

[Lesson 73 — Search and chapters](73-use-an-extension.md)
