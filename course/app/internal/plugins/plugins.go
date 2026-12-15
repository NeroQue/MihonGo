package plugins

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
)

const Version = 1

// Descriptor describes a built-in plugin available to the registry.
type Descriptor struct {
	Name        string
	Version     string
	Description string
	Init        func(cfg map[string]any) error
}

// Plugin is the persisted state of one plugin.
type Plugin struct {
	Name        string         `json:"name"`
	Version     string         `json:"version"`
	Description string         `json:"description,omitempty"`
	Enabled     bool           `json:"enabled"`
	Config      map[string]any `json:"config,omitempty"`
}

type stateFile struct {
	Version int      `json:"version"`
	Plugins []Plugin `json:"plugins"`
}

// Registry holds built-in descriptors and persisted plugin state.
type Registry struct {
	path      string
	mu        sync.Mutex
	builtins  map[string]Descriptor
	state     map[string]Plugin
}

func New(path string, builtins []Descriptor) (*Registry, error) {
	if path == "" {
		return nil, errors.New("plugins: empty path")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, fmt.Errorf("plugins: mkdir: %w", err)
	}
	r := &Registry{path: path, builtins: map[string]Descriptor{}, state: map[string]Plugin{}}
	for _, d := range builtins {
		r.builtins[d.Name] = d
	}
	if err := r.load(); err != nil {
		return nil, err
	}
	// register any missing builtins as disabled
	for _, d := range builtins {
		if _, ok := r.state[d.Name]; !ok {
			r.state[d.Name] = Plugin{Name: d.Name, Version: d.Version, Description: d.Description, Enabled: false, Config: map[string]any{}}
		}
	}
	return r, nil
}

func (r *Registry) load() error {
	data, err := os.ReadFile(r.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("plugins: read: %w", err)
	}
	var f stateFile
	if err := json.Unmarshal(data, &f); err != nil {
		return fmt.Errorf("plugins: decode: %w", err)
	}
	for _, p := range f.Plugins {
		r.state[p.Name] = p
	}
	return nil
}

func (r *Registry) save() error {
	f := stateFile{Version: Version}
	for _, p := range r.state {
		f.Plugins = append(f.Plugins, p)
	}
	sort.Slice(f.Plugins, func(i, j int) bool { return f.Plugins[i].Name < f.Plugins[j].Name })
	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return fmt.Errorf("plugins: encode: %w", err)
	}
	tmp := r.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return fmt.Errorf("plugins: write: %w", err)
	}
	if err := os.Rename(tmp, r.path); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("plugins: rename: %w", err)
	}
	return nil
}

// List returns all plugins sorted by name.
func (r *Registry) List() []Plugin {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Plugin, 0, len(r.state))
	for _, p := range r.state {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Get returns one plugin.
func (r *Registry) Get(name string) (Plugin, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.state[name]
	return p, ok
}

// Enable turns a plugin on and persists.
func (r *Registry) Enable(name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.state[name]
	if !ok {
		return fmt.Errorf("plugins: unknown %s", name)
	}
	p.Enabled = true
	r.state[name] = p
	return r.save()
}

// Disable turns a plugin off and persists.
func (r *Registry) Disable(name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.state[name]
	if !ok {
		return fmt.Errorf("plugins: unknown %s", name)
	}
	p.Enabled = false
	r.state[name] = p
	return r.save()
}

// Configure sets config for a plugin and persists.
func (r *Registry) Configure(name string, cfg map[string]any) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.state[name]
	if !ok {
		return fmt.Errorf("plugins: unknown %s", name)
	}
	if p.Config == nil {
		p.Config = map[string]any{}
	}
	for k, v := range cfg {
		p.Config[k] = v
	}
	r.state[name] = p
	return r.save()
}

// Run calls the plugin's Init if enabled.
func (r *Registry) Run(name string) error {
	r.mu.Lock()
	p, ok := r.state[name]
	r.mu.Unlock()
	if !ok {
		return fmt.Errorf("plugins: unknown %s", name)
	}
	if !p.Enabled {
		return fmt.Errorf("plugins: disabled %s", name)
	}
	d, ok := r.builtins[name]
	if !ok || d.Init == nil {
		return nil
	}
	return d.Init(p.Config)
}

// IsEnabled reports whether a plugin is enabled.
func (r *Registry) IsEnabled(name string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.state[name]
	return ok && p.Enabled
}
