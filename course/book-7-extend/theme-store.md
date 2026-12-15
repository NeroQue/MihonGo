# Theme store

**Time:** 30 min

This is an extra lesson. It shows how to remember the user's chosen theme after the app closes. The idea is the same as the settings file: read a JSON file on start, write it when the choice changes.

## What you build

A small store that keeps two things: the name of the selected theme, and a list of custom themes the user made. It loads from disk, saves atomically, and treats a missing file as "use the default."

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
	"strings"
)

type Theme struct {
	Name       string `json:"name"`
	Background string `json:"background"`
	Accent     string `json:"accent"`
}

type storeFile struct {
	Selected string  `json:"selected"`
	Custom   []Theme `json:"custom,omitempty"`
}

type Store struct {
	path     string
	selected string
	custom   map[string]Theme
}

func New(path string) (*Store, error) {
	if path == "" {
		return nil, errors.New("empty path")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, err
	}
	s := &Store{path: path, selected: "light", custom: map[string]Theme{}}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	var f storeFile
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, err
	}
	if f.Selected != "" {
		s.selected = f.Selected
	}
	for _, t := range f.Custom {
		s.custom[t.Name] = t
	}
	return s, nil
}

func (s *Store) save() error {
	f := storeFile{Selected: s.selected}
	for _, t := range s.custom {
		f.Custom = append(f.Custom, t)
	}
	sort.Slice(f.Custom, func(i, j int) bool { return f.Custom[i].Name < f.Custom[j].Name })
	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func (s *Store) Selected() string {
	if s.selected == "" {
		return "light"
	}
	return s.selected
}

func (s *Store) SetSelected(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("empty name")
	}
	s.selected = name
	return s.save()
}

func (s *Store) AddCustom(t Theme) error {
	if strings.TrimSpace(t.Name) == "" {
		return errors.New("empty theme name")
	}
	s.custom[t.Name] = t
	return s.save()
}

func main() {
	dir, _ := os.MkdirTemp("", "themes")
	path := filepath.Join(dir, "themes.json")
	s, _ := New(path)
	fmt.Println("default:", s.Selected())
	s.SetSelected("dark")
	s.AddCustom(Theme{Name: "sepia", Background: "#F5E9D3", Accent: "#8B5A2B"})
	s2, _ := New(path)
	fmt.Println("reloaded:", s2.Selected())
	t, _ := s2.custom["sepia"]
	fmt.Println("custom:", t.Name, t.Background)
}
```

## See this

```
default: light
reloaded: dark
custom: sepia #F5E9D3
```

## What you learned

- A store is just a struct plus a file path.
- Missing file means "use defaults", not an error.
- Atomic write: write to `.tmp`, then rename.
- Custom themes live next to the selection in the same file.
EOF
echo done