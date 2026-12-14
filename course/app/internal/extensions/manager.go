package extensions

import (
	"context"
	"fmt"
	"sync"

	"example.com/yomu/internal/sources"
)

// Manager owns installed extensions. It composes the repository, the on-disk
// store and the source registry, so callers do not have to remember the order.
type Manager struct {
	mu       sync.Mutex
	repo     Repository
	store    *Store
	registry *sources.Registry
}

func NewManager(repo Repository, store *Store, registry *sources.Registry) (*Manager, error) {
	if repo.Fetch == nil {
		return nil, fmt.Errorf("extensions: manager has no fetcher")
	}
	if store == nil {
		return nil, fmt.Errorf("extensions: manager has no store")
	}
	if registry == nil {
		return nil, fmt.Errorf("extensions: manager has no registry")
	}
	m := &Manager{repo: repo, store: store, registry: registry}
	for _, manifest := range store.List() {
		if err := registry.Add(NewSource(manifest, repo.Fetch)); err != nil {
			return nil, fmt.Errorf("extensions: installed %s: %w", manifest.ID, err)
		}
	}
	return m, nil
}

func (m *Manager) Install(ctx context.Context, indexURL, id string) (Manifest, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	manifest, err := m.repo.Install(ctx, indexURL, id)
	if err != nil {
		return Manifest{}, err
	}
	if err := m.store.Add(manifest); err != nil {
		return Manifest{}, err
	}
	if err := m.store.Save(); err != nil {
		_ = m.store.Remove(manifest.ID)
		return Manifest{}, err
	}
	if err := m.registry.Put(NewSource(manifest, m.repo.Fetch)); err != nil {
		_ = m.store.Remove(manifest.ID)
		_ = m.store.Save()
		return Manifest{}, err
	}
	return manifest, nil
}

func (m *Manager) Remove(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	var removed Manifest
	found := false
	for _, manifest := range m.store.List() {
		if manifest.ID == id {
			removed = manifest
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("extensions: %q is not installed", id)
	}
	if err := m.store.Remove(id); err != nil {
		return err
	}
	if err := m.store.Save(); err != nil {
		// The registry still has the source, so keep the in-memory store in
		// step with it. The caller can retry the remove.
		_ = m.store.Add(removed)
		return err
	}
	m.registry.Remove(id)
	return nil
}

func (m *Manager) Installed() []Manifest {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.store.List()
}
