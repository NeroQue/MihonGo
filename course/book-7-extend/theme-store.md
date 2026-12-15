# 101. Theme store

**Time:** 60 min
**Builds on:** [Lesson 53 ,  Settings draft](../book-5-product/53-settings-draft.md) and [Lesson 20 ,  State and screens](../book-2-fyne/20-state-and-screens.md). You need: a settings screen.

A theme is more than a name: it is a full colour set. The user picks one, and the choice must survive a restart. Custom themes let the user build their own palette and share it.

## What you build

![theme-store](../images/theme-store.png)

You build a store that keeps the selected theme name and a list of custom themes. It persists to JSON, loads on start, and falls back to light when the selection is unknown.

The app file is `internal/themes/themes.go`. It defines `Theme` and `Store`. The UI file `internal/ui/settings.go` calls `SetSelected` and `Selected` through a `*themes.Store` field.

Three decisions matter. First, built-in themes (light, dark) are not stored; only the selection and custom themes are. Second, selecting an unknown theme falls back to light, so a bad file cannot leave the app unstyled. Third, removing a selected custom theme resets the selection to light.

## Type this

Start with the theme type. Colours are plain hex strings so the model can be tested without a display.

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
	Surface    string `json:"surface"`
	Ink        string `json:"ink"`
	Muted      string `json:"muted"`
	Accent     string `json:"accent"`
	Danger     string `json:"danger"`
	Radius     int    `json:"radius"`
	Gap        int    `json:"gap"`
}
```

The store keeps the selection and a map of custom themes.

```go
type Store struct {
	path     string
	mu       sync.Mutex
	selected string
	custom   map[string]Theme
}
```

Creating loads the file. A missing file means default selection and no custom themes.

```go
func New(path string) (*Store, error) {
	if path == "" {
		return nil, errors.New("themes: empty path")
	}
	os.MkdirAll(filepath.Dir(path), 0755)
	s := &Store{path: path, selected: "light", custom: map[string]Theme{}}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	var f struct {
		Selected string  `json:"selected"`
		Custom   []Theme `json:"custom"`
	}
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
```

Setting the selection validates and saves.

```go
func (s *Store) SetSelected(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("themes: empty name")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.selected = name
	return s.save()
}
```

Custom themes are added or replaced by name.

```go
func (s *Store) AddCustom(t Theme) error {
	if strings.TrimSpace(t.Name) == "" {
		return errors.New("themes: empty theme name")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.custom[t.Name] = t
	return s.save()
}
```

Removing a custom theme deletes it and resets the selection if needed.

```go
func (s *Store) RemoveCustom(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.custom[name]; !ok {
		return nil
	}
	delete(s.custom, name)
	if s.selected == name {
		s.selected = "light"
	}
	return s.save()
}
```

Looking up a theme checks custom first, then built-ins.

```go
func (s *Store) Get(name string) (Theme, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if t, ok := s.custom[name]; ok {
		return t, true
	}
	switch strings.ToLower(name) {
	case "light":
		return Theme{Name: "light", Background: "#F7F3EA", Surface: "#FFFFFF", Ink: "#1E1B16", Muted: "#6F6A61", Accent: "#2F6F62", Danger: "#A33A2A", Radius: 12, Gap: 16}, true
	case "dark":
		return Theme{Name: "dark", Background: "#14120F", Surface: "#1E1B17", Ink: "#F4EFE6", Muted: "#A8A094", Accent: "#7BC4B2", Danger: "#E07A66", Radius: 12, Gap: 16}, true
	}
	return Theme{}, false
}
```

## See this

```
default: light
reloaded: dark
custom: sepia #F5E9D3
```

## What you learned

- Built-ins live in code; the selection and custom themes live on disk.
- A missing file means defaults, not an error.
- An unknown selection falls back to light.
- Removing a selected custom theme resets to light.
- Custom themes override built-ins by name.

## Your task

Create `internal/themes/themes.go` with `Theme` and `Store`. Implement `New`, `Selected`, `SetSelected`, `AddCustom`, `RemoveCustom`, `Custom`, `Get` and `List`. Wire it into `ui/settings.go` via a `Themes *themes.Store` field used in `SetTheme` and `Theme`. Write tests for: empty path rejected, default selected, set selected, round trip, missing file, corrupt file, add and remove custom, get and list, remove missing. Run `go test ./internal/themes/ ./internal/ui/`.
EOF
echo done