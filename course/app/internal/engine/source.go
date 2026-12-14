package engine

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"example.com/yomu/internal/domain"
	"example.com/yomu/internal/sources"
)

var _ sources.Source = (*SourceAdapter)(nil)

// SourceAdapter turns one engine catalogue into a sources.Source, so the
// search screen, the series screen and the download queue use it with no
// special case.
type SourceAdapter struct {
	Client    *Client
	Catalogue Source
}

// NewSource builds an adapter for one catalogue.
func NewSource(c *Client, info Source) *SourceAdapter {
	return &SourceAdapter{Client: c, Catalogue: info}
}

// Info returns the row the source picker shows.
func (a *SourceAdapter) Info() domain.SourceInfo {
	return domain.SourceInfo{
		ID:       a.Catalogue.ID,
		Name:     a.Catalogue.Name,
		Language: a.Catalogue.Lang,
		Nsfw:     a.Catalogue.NSFW,
	}
}

func (a *SourceAdapter) remoteID(id domain.SeriesID) (int, error) {
	prefix := a.Catalogue.ID + ":"
	text := string(id)
	if !strings.HasPrefix(text, prefix) {
		return 0, fmt.Errorf("engine: %q belongs to another source", id)
	}
	n, err := strconv.Atoi(strings.TrimPrefix(text, prefix))
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("engine: %q is not an engine id", id)
	}
	return n, nil
}

func (a *SourceAdapter) Search(ctx context.Context, query string, page int) (domain.Page[domain.Series], error) {
	list, next, err := a.Client.Search(ctx, a.Catalogue.ID, query, page+1)
	if err != nil {
		return domain.Page[domain.Series]{}, err
	}
	items := make([]domain.Series, 0, len(list))
	for _, hit := range list {
		s := domain.Series{
			ID:       domain.RemoteSeriesID(a.Catalogue.ID, strconv.Itoa(hit.ID)),
			Title:    hit.Title,
			Summary:  hit.Summary,
			SourceID: a.Catalogue.ID,
			Origin:   domain.OriginRemote,
		}
		if hit.Cover != "" {
			s.Cover = domain.CoverRef{URL: hit.Cover}
		}
		if len(hit.Author) > 0 {
			s.Author = hit.Author
		}
		items = append(items, s)
	}
	return domain.Page[domain.Series]{Items: items, Total: len(items), HasNext: next}, nil
}

func (a *SourceAdapter) Series(ctx context.Context, id domain.SeriesID) (domain.Series, error) {
	n, err := a.remoteID(id)
	if err != nil {
		return domain.Series{}, err
	}
	m, err := a.Client.Manga(ctx, n)
	if err != nil {
		return domain.Series{}, err
	}
	s := domain.Series{
		ID: id, Title: m.Title, Summary: m.Summary,
		Genres: m.Genres, SourceID: a.Catalogue.ID, Origin: domain.OriginRemote,
	}
	if m.Cover != "" {
		s.Cover = domain.CoverRef{URL: m.Cover}
	}
	for _, name := range []string{m.Author, m.Artist} {
		name = strings.TrimSpace(name)
		if name != "" {
			s.Author = append(s.Author, name)
		}
	}
	return s, nil
}

func (a *SourceAdapter) Chapters(ctx context.Context, id domain.SeriesID) (domain.Page[domain.Chapter], error) {
	n, err := a.remoteID(id)
	if err != nil {
		return domain.Page[domain.Chapter]{}, err
	}
	list, err := a.Client.Chapters(ctx, n)
	if err != nil {
		return domain.Page[domain.Chapter]{}, err
	}
	items := make([]domain.Chapter, 0, len(list))
	for _, ch := range list {
		number := strconv.FormatFloat(ch.Number, 'f', -1, 64)
		items = append(items, domain.Chapter{
			ID:        domain.ChapterID(a.Catalogue.ID + ":" + strconv.Itoa(ch.ID)),
			SeriesID:  id,
			Number:    number,
			SortKey:   ch.Number,
			Title:     ch.Name,
			PageCount: ch.Pages,
			SourceID:  a.Catalogue.ID,
		})
	}
	return domain.Page[domain.Chapter]{Items: items, Total: len(items)}, nil
}

func (a *SourceAdapter) Pages(ctx context.Context, ch domain.Chapter) ([]domain.PageRef, error) {
	prefix := a.Catalogue.ID + ":"
	text := string(ch.ID)
	if !strings.HasPrefix(text, prefix) {
		return nil, fmt.Errorf("engine: %q belongs to another source", ch.ID)
	}
	n, err := strconv.Atoi(strings.TrimPrefix(text, prefix))
	if err != nil || n <= 0 {
		return nil, fmt.Errorf("engine: %q is not an engine chapter id", ch.ID)
	}
	list, err := a.Client.Pages(ctx, n)
	if err != nil {
		return nil, err
	}
	refs := make([]domain.PageRef, 0, len(list))
	for _, p := range list {
		refs = append(refs, domain.PageRef{Index: p.Index, URL: p.URL})
	}
	return refs, nil
}
