package ui

import (
	"context"
	"errors"
	"fmt"

	"example.com/yomu/internal/config"
	"example.com/yomu/internal/extensions"
)

type ExtensionManager interface {
	Install(ctx context.Context, indexURL, id string) (extensions.Manifest, error)
	Remove(id string) error
	Installed() []extensions.Manifest
}

type SettingsScreen struct {
	Current    config.Config
	Draft      config.Config
	Apply      func(config.Config) error
	Extensions ExtensionManager
	Health     extensions.HealthChecker
}

func (s *SettingsScreen) SetTheme(theme string) {
	s.Draft.Theme = ThemeByName(theme).Name
}

func (s *SettingsScreen) Theme() Theme {
	return ThemeByName(s.Draft.Theme)
}

func (s *SettingsScreen) SetRepository(url string) {
	s.Draft.RepositoryURL = url
}

func (s *SettingsScreen) InstallExtension(ctx context.Context, id string) (extensions.Manifest, error) {
	if s.Extensions == nil {
		return extensions.Manifest{}, errors.New("settings: no extension manager")
	}
	if s.Draft.RepositoryURL == "" {
		return extensions.Manifest{}, errors.New("settings: set a repository URL first")
	}
	return s.Extensions.Install(ctx, s.Draft.RepositoryURL, id)
}

func (s *SettingsScreen) RemoveExtension(id string) error {
	if s.Extensions == nil {
		return errors.New("settings: no extension manager")
	}
	return s.Extensions.Remove(id)
}

func (s *SettingsScreen) InstalledExtensions() ([]extensions.Manifest, error) {
	if s.Extensions == nil {
		return nil, errors.New("settings: no extension manager")
	}
	list := s.Extensions.Installed()
	if list == nil {
		return nil, fmt.Errorf("settings: installed list is nil")
	}
	return list, nil
}

// Sources joins the installed manifests with one health probe. A source that
// is installed but whose probe failed stays in the list as "failed". If no
// fetcher is configured, the sources stay visible as "not checked" instead of
// hiding or panicking. The probe can do network work, so a window must call
// this method off its UI goroutine and apply the rows with fyne.Do.
func (s *SettingsScreen) Sources(ctx context.Context) []SourceHealth {
	if s.Extensions == nil {
		return nil
	}
	manifests := s.Extensions.Installed()
	byID := make(map[string]extensions.Health, len(manifests))
	if s.Health.Fetch != nil {
		checks := s.Health.Check(ctx, manifests)
		for _, check := range checks {
			byID[check.ID] = check
		}
	}
	out := make([]SourceHealth, 0, len(manifests))
	for _, manifest := range manifests {
		check := byID[manifest.ID]
		out = append(out, SourceHealth{
			ID:        manifest.ID,
			Name:      manifest.Name,
			Version:   manifest.Version,
			Installed: true,
			OK:        check.OK,
			CheckedAt: check.CheckedAt,
			Err:       check.Error,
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
