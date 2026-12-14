package sources

import (
	"context"
	"fmt"
	"strings"

	"example.com/yomu/internal/domain"
)

type MangaDex struct {
	SeriesData   []domain.Series
	ChaptersData map[domain.SeriesID][]domain.Chapter
}

func NewMangaDex() *MangaDex {
	s := domain.Series{
		ID:       domain.RemoteSeriesID("mangadex", "blue-hour"),
		Title:    "Blue Hour",
		Author:   []string{"Mika Sato"},
		Status:   domain.StatusOngoing,
		SourceID: "mangadex",
		Origin:   domain.OriginRemote,
	}
	return &MangaDex{
		SeriesData: []domain.Series{s},
		ChaptersData: map[domain.SeriesID][]domain.Chapter{
			s.ID: {
				{ID: "mangadex:blue-hour:1", SeriesID: s.ID, Number: "1", SortKey: 1, Title: "Arrival", PageCount: 3, SourceID: "mangadex"},
				{ID: "mangadex:blue-hour:2", SeriesID: s.ID, Number: "2", SortKey: 2, Title: "The Roof", PageCount: 2, SourceID: "mangadex"},
			},
		},
	}
}

func (m *MangaDex) Info() domain.SourceInfo {
	return domain.SourceInfo{ID: "mangadex", Name: "MangaDex", Language: "en"}
}

func (m *MangaDex) Search(ctx context.Context, query string, page int) (domain.Page[domain.Series], error) {
	if err := ctx.Err(); err != nil {
		return domain.Page[domain.Series]{}, err
	}
	q := strings.ToLower(strings.TrimSpace(query))
	var items []domain.Series
	for _, s := range m.SeriesData {
		if q == "" || strings.Contains(strings.ToLower(s.Title), q) {
			items = append(items, s)
		}
	}
	return domain.Page[domain.Series]{Items: items, Total: len(items)}, nil
}

func (m *MangaDex) Series(ctx context.Context, id domain.SeriesID) (domain.Series, error) {
	if err := ctx.Err(); err != nil {
		return domain.Series{}, err
	}
	for _, s := range m.SeriesData {
		if s.ID == id {
			return s, nil
		}
	}
	return domain.Series{}, fmt.Errorf("mangadex: series %q not found", id)
}

func (m *MangaDex) Chapters(ctx context.Context, id domain.SeriesID) (domain.Page[domain.Chapter], error) {
	if err := ctx.Err(); err != nil {
		return domain.Page[domain.Chapter]{}, err
	}
	ch := m.ChaptersData[id]
	return domain.Page[domain.Chapter]{Items: ch, Total: len(ch)}, nil
}

func (m *MangaDex) Pages(ctx context.Context, ch domain.Chapter) ([]domain.PageRef, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	out := make([]domain.PageRef, ch.PageCount)
	for i := range out {
		out[i] = domain.PageRef{Index: i, URL: fmt.Sprintf("https://mangadex.invalid/%s/%03d.jpg", ch.ID, i+1)}
	}
	return out, nil
}
