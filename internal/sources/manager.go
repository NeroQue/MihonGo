package sources

import (
	"fmt"
	"log"
	"sync"

	"github.com/NeroQue/MihonGo/internal/sources/core"
)

// sourceRegistry holds the registration functions for all sources
var sourceRegistry = make(map[string]func() (core.Source, error))

// RegisterSource registers a source with the given ID and constructor function
func RegisterSource(id string, constructor func() (core.Source, error)) {
	log.Printf("Registering source: %s", id)
	sourceRegistry[id] = constructor
}

// Manager handles registration and retrieval of sources
type Manager struct {
	sources map[string]core.Source
	mu      sync.RWMutex
}

// NewManager creates a new source manager with default sources
func NewManager() (*Manager, error) {
	m := &Manager{
		sources: make(map[string]core.Source),
	}

	// Register default sources
	if err := m.registerDefaultSources(); err != nil {
		return nil, fmt.Errorf("failed to register default sources: %w", err)
	}

	return m, nil
}

// registerDefaultSources registers all default sources
func (m *Manager) registerDefaultSources() error {
	log.Printf("Registering default sources...")
	for id, constructor := range sourceRegistry {
		log.Printf("Initializing source: %s", id)
		source, err := constructor()
		if err != nil {
			err = fmt.Errorf("failed to create source %s: %w", id, err)
			log.Printf("Error: %v", err)
			return err
		}
		m.sources[id] = source
		log.Printf("Successfully initialized source: %s", id)
	}
	log.Printf("Registered %d sources", len(m.sources))
	return nil
}

// Register adds a new source to the manager
func (m *Manager) Register(source core.Source) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.sources[source.ID()] = source
}

// Get returns a source by ID
func (m *Manager) Get(id string) (core.Source, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	source, exists := m.sources[id]
	return source, exists
}

// List returns all registered sources
func (m *Manager) List() []core.Source {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make([]core.Source, 0, len(m.sources))
	for _, source := range m.sources {
		result = append(result, source)
	}
	return result
}
