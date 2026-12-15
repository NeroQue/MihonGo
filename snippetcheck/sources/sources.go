package sources

import (
	"context"

	"snippetcheck/domain"
)

type Source interface {
	Info() domain.SourceInfo
	Search(ctx context.Context, query string, page int) (domain.Page[domain.Series], error)
	Series(ctx context.Context, id domain.SeriesID) (domain.Series, error)
	Chapters(ctx context.Context, id domain.SeriesID) (domain.Page[domain.Chapter], error)
	Pages(ctx context.Context, ch domain.Chapter) ([]domain.PageRef, error)
}
