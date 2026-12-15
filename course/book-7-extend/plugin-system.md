# Plugin system

**Time:** 30 min

This is an extra lesson. It shows how to enable and disable features at runtime using a manifest saved to disk.

## What you build

A small registry that knows which plugins exist, lets you turn them on or off, stores settings, and persists the state.

## Type this

```go
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

type Plugin struct {
	Name    string         `json:"name"`
	Version string         `json:"version"`
	Enabled bool           `json:"enabled"`
	Config  map[string]any `json:"config,omitempty"`
}

type Registry struct {
	path    string
	plugins map[string]Plugin
}

func New(path string) (*Registry, error) {
	if path == "" {
		return nil, errors.New("empty path")
	}
	os.MkdirAll(filepath.Dir(path), 0755)
	r := &Registry{path: path, plugins: map[string]Plugin{}}
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if err == nil {
		var f struct {
			Plugins []Plugin `json:"plugins"`
		}
		if err := json.Unmarshal(data, &f); err != nil {
			return nil, err
		}
		for _, p := range f.Plugins {
			r.plugins[p.Name] = p
		}
	}
	// register built-ins
	for _, name := range []string{"hello"} {
		if _, ok := r.plugins[name]; !ok {
			r.plugins[name] = Plugin{Name: name, Version: "1.0", Enabled: false, Config: map[string]any{}}
		}
	}
	return r, nil
}

func (r *Registry) save() error {
	type f struct {
		Plugins []Plugin `json:"plugins"`
	}
	out := f{}
	for _, p := range r.plugins {
		out.Plugins = append(out.Plugins, p)
	}
	sort.Slice(out.Plugins, func(i, j int) bool { return out.Plugins[i].Name < out.Plugins[j].Name })
	data, _ := json.MarshalIndent(out, "", "  ")
	tmp := r.path + ".tmp"
	os.WriteFile(tmp, data, 0644)
	return os.Rename(tmp, r.path)
}

func (r *Registry) Enable(name string) error {
	p, ok := r.plugins[name]
	if !ok {
		return fmt.Errorf("unknown %s", name)
	}
	p.Enabled = true
	r.plugins[name] = p
	return r.save()
}

func (r *Registry) Disable(name string) error {
	p, ok := r.plugins[name]
	if !ok {
		return fmt.Errorf("unknown %s", name)
	}
	p.Enabled = false
	r.plugins[name] = p
	return r.save()
}

func (r *Registry) Configure(name string, cfg map[string]any) error {
	p, ok := r.plugins[name]
	if !ok {
		return fmt.Errorf("unknown %s", name)
	}
	if p.Config == nil {
		p.Config = map[string]any{}
	}
	for k, v := range cfg {
		p.Config[k] = v
	}
	r.plugins[name] = p
	return r.save()
}

func (r *Registry) IsEnabled(name string) bool {
	p, ok := r.plugins[name]
	return ok && p.Enabled
}

func main() {
	dir, _ := os.MkdirTemp("", "plugins")
	path := filepath.Join(dir, "plugins.json")
	r, _ := New(path)
	fmt.Println("before:", r.IsEnabled("hello"))
	r.Enable("hello")
	r.Configure("hello", map[string]any{"greeting": "hi"})
	r2, _ := New(path)
	fmt.Println("after reload:", r2.IsEnabled("hello"))
	p, _ := r2.plugins["hello"]
	fmt.Printf("config: %v\n", p.Config["greeting"])
}
```

## See this

```
before: false
after reload: true
config: hi
```

## What you learned

- A plugin is a name plus enabled flag plus config.
- State persists to JSON and reloads on start.
- Enable and disable at runtime without recompiling.
- Built-ins are registered in code; their state lives on disk.
EOF
echo done