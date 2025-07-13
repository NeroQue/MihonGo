package sources

import "github.com/NeroQue/MihonGo/internal/sources/core"

// Source is an alias for core.Source for backward compatibility
type Source = core.Source

// Manga is an alias for core.Manga for backward compatibility
type Manga = core.Manga

// Chapter is an alias for core.Chapter for backward compatibility
type Chapter = core.Chapter

// Page is an alias for core.Page for backward compatibility
type Page = core.Page

// BaseSource provides common functionality for all sources
type BaseSource struct {
	*core.BaseSource
}

// NewBaseSource creates a new BaseSource with the given ID and name
func NewBaseSource(id, name string) *BaseSource {
	return &BaseSource{
		BaseSource: &core.BaseSource{
			ID:   id,
			Name: name,
		},
	}
}
