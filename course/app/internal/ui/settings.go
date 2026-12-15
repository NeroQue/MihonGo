package ui

import (
	"context"
	"errors"
	"fmt"

	"example.com/yomu/internal/config"
	"example.com/yomu/internal/engine"
	"example.com/yomu/internal/themes"
)

// ExtensionManager is the engine side of the settings screen. Every call can
// touch the network, so each one takes a context.
type ExtensionManager interface {
	Install(ctx context.Context, storeURL, pkg string) (engine.Extension, error)
	Remove(ctx context.Context, pkg string) error
	Installed(ctx context.Context) ([]engine.Extension, error)
}

type SettingsScreen struct {
	Current    config.Config
	Draft      config.Config
	Themes     *themes.Store
	Apply      func(config.Config) error
	Extensions ExtensionManager
	Health     engine.Probe
}

func (s *SettingsScreen) SetTheme(theme string) {
	s.Draft.Theme = ThemeByName(theme).Name
	if s.Themes != nil {
		_ = s.Themes.SetSelected(ThemeByName(theme).Name)
	}
}

func (s *SettingsScreen) Theme() Theme {
	if s.Themes != nil {
		if t, ok := s.Themes.Get(s.Themes.Selected()); ok {
			// convert stored theme to ui.Theme shape
			return Theme{
				Name:       t.Name,
				Background: t.Background,
				Surface:    t.Surface,
				Ink:        t.Ink,
				Muted:      t.Muted,
				Accent:     t.Accent,
				Danger:     t.Danger,
				Radius:     t.Radius,
				Gap:        t.Gap,
			}
		}
	}
	return ThemeByName(s.Draft.Theme)
}

// SetEngine stores the address in the draft. Save writes it to disk.
func (s *SettingsScreen) SetEngine(url string) {
	s.Draft.EngineURL = url
}

func (s *SettingsScreen) EngineAddress() string {
	return s.Draft.EngineURL
}

func (s *SettingsScreen) SetRepository(url string) {
	s.Draft.RepositoryURL = url
}

// InstallExtension adds the store, then installs one package. The store comes
// from the draft, so a user can paste a repository address and install in one
// action.
func (s *SettingsScreen) InstallExtension(ctx context.Context, pkg string) (engine.Extension, error) {
	if s.Extensions == nil {
		return engine.Extension{}, errors.New("settings: no extension manager")
	}
	if s.Draft.EngineURL == "" {
		return engine.Extension{}, errors.New("settings: set an engine address first")
	}
	return s.Extensions.Install(ctx, s.Draft.RepositoryURL, pkg)
}

func (s *SettingsScreen) RemoveExtension(ctx context.Context, pkg string) error {
	if s.Extensions == nil {
		return errors.New("settings: no extension manager")
	}
	return s.Extensions.Remove(ctx, pkg)
}

func (s *SettingsScreen) InstalledExtensions(ctx context.Context) ([]engine.Extension, error) {
	if s.Extensions == nil {
		return nil, errors.New("settings: no extension manager")
	}
	list, err := s.Extensions.Installed(ctx)
	if err != nil {
		return nil, err
	}
	if list == nil {
		return nil, fmt.Errorf("settings: installed list is nil")
	}
	return list, nil
}

// EngineStatus asks the engine for its sources and keeps the answer as a
// value. A down engine is reported, not raised.
func (s *SettingsScreen) EngineStatus(ctx context.Context) engine.Status {
	status := s.Health.Check(ctx)
	if status.Err == "" && !status.Reachable {
		status.Err = "engine is not running"
	}
	return status
}

// Sources joins the engine's catalogues with one probe. A source stays in the
// list when the probe fails, so the user can see which extension is broken.
func (s *SettingsScreen) Sources(ctx context.Context) []SourceHealth {
	status := s.EngineStatus(ctx)
	out := make([]SourceHealth, 0, len(status.Sources))
	for _, src := range status.Sources {
		out = append(out, SourceHealth{
			ID:        src.ID,
			Name:      src.Name,
			Version:   src.Version,
			Installed: true,
			OK:        status.Reachable,
			CheckedAt: status.CheckedAt,
			Err:       status.Err,
		})
	}
	return out
}

func (s *SettingsScreen) Save() error {
	if s.Apply == nil {
		return errors.New("settings: no apply function")
	}
	if err := s.Draft.Validate(); err != nil {
		return err
	}
	if err := s.Apply(s.Draft); err != nil {
		return err
	}
	s.Current = s.Draft
	return nil
}
