package app

import (
	"context"
	"fmt"

	"example.com/yomu/internal/engine"
	"example.com/yomu/internal/sources"
)

// Extensions joins the engine manager to the source registry. An install is
// not finished until the new source is in the registry, so the search screen
// sees it without a restart.
type Extensions struct {
	manager  *engine.Manager
	registry *sources.Registry
	known    map[string]bool
}

func NewExtensions(manager *engine.Manager, registry *sources.Registry) (*Extensions, error) {
	if manager == nil {
		return nil, fmt.Errorf("app: extensions need an engine manager")
	}
	if registry == nil {
		return nil, fmt.Errorf("app: extensions need a source registry")
	}
	return &Extensions{manager: manager, registry: registry, known: map[string]bool{}}, nil
}

// Install adds the store, installs the package, then syncs the registry.
func (e *Extensions) Install(ctx context.Context, storeURL, pkg string) (engine.Extension, error) {
	ext, err := e.manager.Install(ctx, storeURL, pkg)
	if err != nil {
		return engine.Extension{}, err
	}
	if err := e.Sync(ctx); err != nil {
		return ext, err
	}
	return ext, nil
}

// Remove uninstalls the package and drops the sources that left the engine.
func (e *Extensions) Remove(ctx context.Context, pkg string) error {
	if err := e.manager.Remove(ctx, pkg); err != nil {
		return err
	}
	return e.Sync(ctx)
}

// Installed lists the extensions the engine reports as installed.
func (e *Extensions) Installed(ctx context.Context) ([]engine.Extension, error) {
	return e.manager.Installed(ctx)
}

// Sync reads the engine's sources and brings the registry in line. Only the
// sources this type added are removed, so the built-in sources stay.
func (e *Extensions) Sync(ctx context.Context) error {
	list, err := e.manager.Sources(ctx)
	if err != nil {
		return err
	}
	want := make(map[string]bool, len(list))
	for _, src := range list {
		want[src.ID] = true
		if err := e.registry.Put(engine.NewSource(e.manager.Client, src)); err != nil {
			return err
		}
		e.known[src.ID] = true
	}
	for id := range e.known {
		if !want[id] {
			e.registry.Remove(id)
			delete(e.known, id)
		}
	}
	return nil
}
