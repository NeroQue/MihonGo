package themes

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

const Version = 1

// Theme is a visual theme. Colors are plain hex strings so the model can be
// tested without a display.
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

// Store persists the selected theme name and any custom themes.
type Store struct {
	path     string
	mu       sync.Mutex
	selected string
	custom   map[string]Theme
}

type stateFile struct {
	Version  int     `json:"version"`
	Selected string  `json:"selected"`
	Custom   []Theme `json:"custom,omitempty"`
}

func New(path string) (*Store, error) {
	if path == "" {
		return nil, errors.New("themes: empty path")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, fmt.Errorf("themes: mkdir: %w", err)
	}
	s := &Store{path: path, custom: map[string]Theme{}}
	if err := s.load(); err != nil {
		return nil, err
	}
	if s.selected == "" {
		s.selected = "light"
	}
	return s, nil
}

func (s *Store) load() error {
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("themes: read: %w", err)
	}
	var f stateFile
	if err := json.Unmarshal(data, &f); err != nil {
		return fmt.Errorf("themes: decode: %w", err)
	}
	s.selected = f.Selected
	for _, t := range f.Custom {
		s.custom[t.Name] = t
	}
	return nil
}

func (s *Store) save() error {
	f := stateFile{Version: Version, Selected: s.selected}
	for _, t := range s.custom {
		f.Custom = append(f.Custom, t)
	}
	sort.Slice(f.Custom, func(i, j int) bool { return f.Custom[i].Name < f.Custom[j].Name })
	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return fmt.Errorf("themes: encode: %w", err)
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return fmt.Errorf("themes: write: %w", err)
	}
	if err := os.Rename(tmp, s.path); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("themes: rename: %w", err)
	}
	return nil
}

// Selected returns the selected theme name.
func (s *Store) Selected() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.selected == "" {
		return "light"
	}
	return s.selected
}

// SetSelected sets and persists the selected theme name.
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

// AddCustom registers (or replaces) a custom theme and persists.
func (s *Store) AddCustom(t Theme) error {
	if strings.TrimSpace(t.Name) == "" {
		return errors.New("themes: empty theme name")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.custom[t.Name] = t
	return s.save()
}

// RemoveCustom deletes a custom theme.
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

// Custom returns a copy of custom themes sorted by name.
func (s *Store) Custom() []Theme {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Theme, 0, len(s.custom))
	for _, t := range s.custom {
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Get returns a theme by name (custom first, then built-ins light/dark).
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

// List returns all theme names (built-ins + custom) sorted.
func (s *Store) List() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	seen := map[string]bool{"light": true, "dark": true}
	out := []string{"light", "dark"}
	for name := range s.custom {
		if !seen[name] {
			seen[name] = true
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out
}