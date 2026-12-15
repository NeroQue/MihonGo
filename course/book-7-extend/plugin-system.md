# 98. Plugin system

**Time:** 60 min
**Builds on:** [Lesson 53 ,  Settings draft](../book-5-product/53-settings-draft.md) and [Lesson 71 ,  The extension manifest](../book-7-extend/71-extension-manifest.md). You need: a settings file and a list of extensions.

A plugin is a feature you can turn on or off without recompiling. The reader ships with built-in plugins, and the user enables the ones they want. State lives on disk, so the choice survives a restart.

## What you build

![plugin-system](../images/plugin-system.png)

You build a registry that knows which plugins exist, lets you enable, disable and configure them, and persists the state to JSON. Plugins are registered in code; their enabled flag and config are stored on disk.

The app file is `internal/plugins/plugins.go`. It defines `Descriptor`, `Plugin` and `Registry`. Later lessons add a settings screen that calls `Enable` and `Disable`.

Three decisions matter. First, built-ins are declared in code, not loaded from disk: a missing file still lists every built-in, disabled. Second, state is merged with declarations: a new built-in appears on the next start. Third, a disabled plugin's Init is never called.

## Type this

Start with the descriptor and the plugin state.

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

type Descriptor struct {
	Name        string
	Version     string
	Description string
	Init        func(cfg map[string]any) error
}

type Plugin struct {
	Name        string         `json:"name"`
	Version     string         `json:"version"`
	Description string         `json:"description,omitempty"`
	Enabled     bool           `json:"enabled"`
	Config      map[string]any `json:"config,omitempty"`
}
```

The registry holds both. Built-ins go in a map; state goes in another map.

```go
type Registry struct {
	path     string
	builtins map[string]Descriptor
	state    map[string]Plugin
}
```

Creating the registry registers built-ins and loads state. A missing state file is fine.

```go
func New(path string, builtins []Descriptor) (*Registry, error) {
	if path == "" {
		return nil, errors.New("plugins: empty path")
	}
	os.MkdirAll(filepath.Dir(path), 0755)
	r := &Registry{path: path, builtins: map[string]Descriptor{}, state: map[string]Plugin{}}
	for _, d := range builtins {
		r.builtins[d.Name] = d
	}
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
			r.state[p.Name] = p
		}
	}
	for _, d := range builtins {
		if _, ok := r.state[d.Name]; !ok {
			r.state[d.Name] = Plugin{Name: d.Name, Version: d.Version, Description: d.Description, Enabled: false, Config: map[string]any{}}
		}
	}
	return r, nil
}
```

Enabling sets the flag and saves. An unknown name is an error.

```go
func (r *Registry) Enable(name string) error {
	p, ok := r.state[name]
	if !ok {
		return fmt.Errorf("plugins: unknown %s", name)
	}
	p.Enabled = true
	r.state[name] = p
	return r.save()
}
```

Configuring merges keys into the plugin's config map.

```go
func (r *Registry) Configure(name string, cfg map[string]any) error {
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
```

Running calls Init only when enabled. A disabled plugin does nothing.

```go
func (r *Registry) Run(name string) error {
	p, ok := r.state[name]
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
```

## See this

```
before: false
after reload: true
config: hi
```

## What you learned

- Built-ins are declared in code; state is stored on disk.
- A new built-in appears on the next start.
- Enable and disable at runtime without recompiling.
- Configure merges keys, so partial updates work.
- Run never calls a disabled plugin's Init.

## Your task

Create `internal/plugins/plugins.go` with `Descriptor`, `Plugin` and `Registry`. Implement `New`, `List`, `Get`, `Enable`, `Disable`, `Configure`, `Run` and `IsEnabled`. Write tests for: empty path rejected, missing file, round trip, enable and disable unknown, configure, run disabled and enabled, corrupt file, sorted list. Run `go test ./internal/plugins/`.
EOF
echo done