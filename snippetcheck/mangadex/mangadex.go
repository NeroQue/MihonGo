package mangadex

import (
	"context"

	"snippetcheck/domain"
	"snippetcheck/httpclient"
)

type Source struct{ base string }

func New(c *httpclient.Client, base ...string) *Source { return &Source{} }

func (s *Source) Info() domain.SourceInfo { return domain.SourceInfo{ID: "mangadex"} }
func (s *Source) Search(ctx context.Context, q string, page int) (domain.Page[domain.Series], error) {
	return domain.Page[domain.Series]{}, nil
}
func (s *Source) Series(ctx context.Context, id domain.SeriesID) (domain.Series, error) {
	return domain.Series{}, nil
}
func (s *Source) Chapters(ctx context.Context, id domain.SeriesID) (domain.Page[domain.Chapter], error) {
	return domain.Page[domain.Chapter]{}, nil
}
func (s *Source) Pages(ctx context.Context, ch domain.Chapter) ([]domain.PageRef, error) {
	return nil, nil
}
