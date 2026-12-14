package extensions

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"sync"
)

const (
	indexVersion = 1
	storeVersion = 1
	maxBody      = 2 << 20
)

type Fetcher interface {
	Get(ctx context.Context, url string) ([]byte, error)
}

type FetcherFunc func(ctx context.Context, url string) ([]byte, error)

func (f FetcherFunc) Get(ctx context.Context, url string) ([]byte, error) {
	return f(ctx, url)
}

type HTTPFetcher struct {
	Client *http.Client
}

func (f HTTPFetcher) Get(ctx context.Context, rawURL string) ([]byte, error) {
	client := f.Client
	if client == nil {
		client = http.DefaultClient
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "yomu-extensions/1")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("extensions: GET %s: %s", rawURL, resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxBody {
		return nil, fmt.Errorf("extensions: GET %s: body is larger than 2 MiB", rawURL)
	}
	return data, nil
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
	if i.Version != indexVersion {
		return fmt.Errorf("extensions: index version %d, want %d", i.Version, indexVersion)
	}
	seen := make(map[string]bool, len(i.Extensions))
	for _, entry := range i.Extensions {
		if !idPattern.MatchString(entry.ID) {
			return fmt.Errorf("extensions: index has invalid id %q", entry.ID)
		}
		if seen[entry.ID] {
			return fmt.Errorf("extensions: index repeats id %q", entry.ID)
		}
		seen[entry.ID] = true
		if entry.Name == "" {
			return fmt.Errorf("extensions: index entry %s has no name", entry.ID)
		}
		if !versionPattern.MatchString(entry.Version) {
			return fmt.Errorf("extensions: index entry %s has invalid version %q", entry.ID, entry.Version)
		}
		if err := checkFetchURL(entry.ManifestURL); err != nil {
			return fmt.Errorf("extensions: index entry %s: %w", entry.ID, err)
		}
	}
	return nil
}

type Repository struct {
	Fetch Fetcher
}

func (r Repository) Index(ctx context.Context, indexURL string) (Index, error) {
	if r.Fetch == nil {
		return Index{}, fmt.Errorf("extensions: repository has no fetcher")
	}
	if err := checkFetchURL(indexURL); err != nil {
		return Index{}, fmt.Errorf("extensions: index URL: %w", err)
	}
	data, err := r.Fetch.Get(ctx, indexURL)
	if err != nil {
		return Index{}, err
	}
	var index Index
	if err := json.Unmarshal(data, &index); err != nil {
		return Index{}, fmt.Errorf("extensions: index: %w", err)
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
	found := false
	for _, candidate := range index.Extensions {
		if candidate.ID == id {
			entry = candidate
			found = true
			break
		}
	}
	if !found {
		return Manifest{}, fmt.Errorf("extensions: %q is not in the index", id)
	}
	data, err := r.Fetch.Get(ctx, entry.ManifestURL)
	if err != nil {
		return Manifest{}, err
	}
	var manifest Manifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return Manifest{}, fmt.Errorf("extensions: manifest for %s: %w", id, err)
	}
	if err := manifest.Validate(); err != nil {
		return Manifest{}, err
	}
	if manifest.ID != entry.ID {
		return Manifest{}, fmt.Errorf("extensions: manifest id %q, index says %q", manifest.ID, entry.ID)
	}
	if manifest.Version != entry.Version {
		return Manifest{}, fmt.Errorf("extensions: manifest version %q, index says %q", manifest.Version, entry.Version)
	}
	return manifest, nil
}

type storeFile struct {
	Version   int        `json:"version"`
	Manifests []Manifest `json:"manifests"`
}

type Store struct {
	mu   sync.RWMutex
	path string
	data storeFile
}

func NewStore(path string) (*Store, error) {
	if path == "" {
		return nil, fmt.Errorf("extensions: empty store path")
	}
	s := &Store{
		path: path,
		data: storeFile{Version: storeVersion, Manifests: []Manifest{}},
	}
	if err := s.load(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) load() error {
	data, err := os.ReadFile(s.path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	var file storeFile
	if err := json.Unmarshal(data, &file); err != nil {
		return fmt.Errorf("extensions: store: %w", err)
	}
	if file.Version != storeVersion {
		return fmt.Errorf("extensions: store version %d, want %d", file.Version, storeVersion)
	}
	seen := make(map[string]bool, len(file.Manifests))
	for _, manifest := range file.Manifests {
		if err := manifest.Validate(); err != nil {
			return err
		}
		if seen[manifest.ID] {
			return fmt.Errorf("extensions: store repeats id %q", manifest.ID)
		}
		seen[manifest.ID] = true
	}
	if file.Manifests == nil {
		file.Manifests = []Manifest{}
	}
	s.data = file
	return nil
}

func (s *Store) List() []Manifest {
	s.mu.RLock()
	out := make([]Manifest, len(s.data.Manifests))
	copy(out, s.data.Manifests)
	s.mu.RUnlock()
	slices.SortFunc(out, func(a, b Manifest) int {
		if a.ID < b.ID {
			return -1
		}
		if a.ID > b.ID {
			return 1
		}
		return 0
	})
	return out
}

func (s *Store) Add(manifest Manifest) error {
	if err := manifest.Validate(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.data.Manifests {
		if s.data.Manifests[i].ID == manifest.ID {
			s.data.Manifests[i] = manifest
			return nil
		}
	}
	s.data.Manifests = append(s.data.Manifests, manifest)
	return nil
}

func (s *Store) Remove(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	index := slices.IndexFunc(s.data.Manifests, func(m Manifest) bool {
		return m.ID == id
	})
	if index < 0 {
		return fmt.Errorf("extensions: %q is not installed", id)
	}
	s.data.Manifests = slices.Delete(s.data.Manifests, index, index+1)
	return nil
}

func (s *Store) Save() error {
	s.mu.RLock()
	data, err := json.MarshalIndent(s.data, "", "  ")
	s.mu.RUnlock()
	if err != nil {
		return err
	}
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".extensions-*")
	if err != nil {
		return err
	}
	name := f.Name()
	defer os.Remove(name)
	if err := f.Chmod(0o644); err != nil {
		f.Close()
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(name, s.path)
}
