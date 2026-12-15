package sources

import (
	"context"
	"fmt"
	"strings"

	"example.com/yomu/internal/domain"
)

type Comick struct {
	Blocked      bool
	SeriesData   []domain.Series
	ChaptersData map[domain.SeriesID][]domain.Chapter
}

func NewComick() *Comick {
	s := domain.Series{
		ID:       domain.RemoteSeriesID("comick", "paper-moon"),
		Title:    "Paper Moon",
		Author:   []string{"Ari Tan"},
		Status:   domain.StatusCompleted,
		SourceID: "comick",
		Origin:   domain.OriginRemote,
	}
	return &Comick{
		SeriesData: []domain.Series{s},
		ChaptersData: map[domain.SeriesID][]domain.Chapter{
			s.ID: {
				{ID: "comick:paper-moon:1", SeriesID: s.ID, Number: "1", SortKey: 1, Title: "The Letter", PageCount: 2, SourceID: "comick"},
			},
		},
	}
}

func (c *Comick) Info() domain.SourceInfo {
	return domain.SourceInfo{ID: "comick", Name: "Comick", Language: "en"}
}

func (c *Comick) Search(ctx context.Context, query string, page int) (domain.Page[domain.Series], error) {
	if c.Blocked {
		return domain.Page[domain.Series]{}, ErrBlocked
	}
	if err := ctx.Err(); err != nil {
		return domain.Page[domain.Series]{}, err
	}
	q := strings.ToLower(strings.TrimSpace(query))
	var items []domain.Series
	for _, s := range c.SeriesData {
		if q == "" || strings.Contains(strings.ToLower(s.Title), q) {
			items = append(items, s)
		}
	}
	return domain.Page[domain.Series]{Items: items, Total: len(items)}, nil
}

func (c *Comick) Series(ctx context.Context, id domain.SeriesID) (domain.Series, error) {
	if err := ctx.Err(); err != nil {
		return domain.Series{}, err
	}
	for _, s := range c.SeriesData {
		if s.ID == id {
			return s, nil
		}
	}
	return domain.Series{}, fmt.Errorf("comick: series %q not found", id)
}

func (c *Comick) Chapters(ctx context.Context, id domain.SeriesID) (domain.Page[domain.Chapter], error) {
	if err := ctx.Err(); err != nil {
		return domain.Page[domain.Chapter]{}, err
	}
	ch := c.ChaptersData[id]
	return domain.Page[domain.Chapter]{Items: ch, Total: len(ch)}, nil
}

func (c *Comick) Pages(ctx context.Context, ch domain.Chapter) ([]domain.PageRef, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	out := make([]domain.PageRef, ch.PageCount)
	for i := range out {
		out[i] = domain.PageRef{Index: i, URL: fmt.Sprintf("https://comick.invalid/%s/%03d.jpg", ch.ID, i+1)}
	}
	return out, nil
}
