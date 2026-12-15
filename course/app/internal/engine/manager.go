package engine

import (
	"context"
	"fmt"
	"strings"
)

// Manager owns the engine side of extensions: the store list, the install and
// the sources that the registry uses.
type Manager struct {
	Client *Client
}

func NewManager(c *Client) (*Manager, error) {
	if c == nil {
		return nil, fmt.Errorf("engine: manager needs a client")
	}
	return &Manager{Client: c}, nil
}

// Install adds the store, then installs one package from it. It returns the
// row the engine reports after the install.
func (m *Manager) Install(ctx context.Context, storeURL, pkg string) (Extension, error) {
	if strings.TrimSpace(pkg) == "" {
		return Extension{}, fmt.Errorf("engine: install needs a package name")
	}
	if strings.TrimSpace(storeURL) != "" {
		if err := m.Client.AddStore(ctx, storeURL); err != nil {
			return Extension{}, err
		}
	}
	if err := m.Client.FetchExtensions(ctx); err != nil {
		return Extension{}, err
	}
	if err := m.Client.Install(ctx, pkg); err != nil {
		return Extension{}, err
	}
	list, err := m.Client.Extensions(ctx)
	if err != nil {
		return Extension{}, err
	}
	for _, e := range list {
		if e.PkgName == pkg {
			return e, nil
		}
	}
	return Extension{}, fmt.Errorf("engine: %q is not in the store list", pkg)
}

// Remove uninstalls one package. The library and the downloads stay.
func (m *Manager) Remove(ctx context.Context, pkg string) error {
	return m.Client.Uninstall(ctx, pkg)
}

// Installed lists every extension the engine knows, installed or not.
func (m *Manager) Installed(ctx context.Context) ([]Extension, error) {
	list, err := m.Client.Extensions(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Extension, 0, len(list))
	for _, e := range list {
		if e.Installed {
			out = append(out, e)
		}
	}
	return out, nil
}

// Sources lists the catalogues of the installed extensions.
func (m *Manager) Sources(ctx context.Context) ([]Source, error) {
	return m.Client.Sources(ctx)
}
