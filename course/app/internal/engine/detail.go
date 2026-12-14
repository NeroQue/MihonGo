package engine

import (
	"context"
	"fmt"
	"strings"
)

// Manga is the detail row for one series. The search hit is enough for a card;
// this call fills the series screen.
type Manga struct {
	ID       int
	SourceID string
	Title    string
	Cover    string
	Summary  string
	Author   string
	Artist   string
	Genres   []string
	Status   string
}

const mangaQuery = `query Manga($id: Int!) {
  manga(id: $id) {
    id title thumbnailUrl author artist description genre status
    source { id }
  }
}`

// Manga reads one series from the engine's cache.
func (c *Client) Manga(ctx context.Context, mangaID int) (Manga, error) {
	if mangaID <= 0 {
		return Manga{}, fmt.Errorf("engine: manga needs a series id")
	}
	var out struct {
		Manga struct {
			ID        int      `json:"id"`
			Title     string   `json:"title"`
			Thumbnail string   `json:"thumbnailUrl"`
			Author    string   `json:"author"`
			Artist    string   `json:"artist"`
			Summary   string   `json:"description"`
			Genre     []string `json:"genre"`
			Status    string   `json:"status"`
			Source    struct {
				ID string `json:"id"`
			} `json:"source"`
		} `json:"manga"`
	}
	if err := c.do(ctx, mangaQuery, map[string]any{"id": mangaID}, &out); err != nil {
		return Manga{}, err
	}
	m := out.Manga
	if m.ID == 0 || strings.TrimSpace(m.Title) == "" {
		return Manga{}, fmt.Errorf("engine: series %d has no title", mangaID)
	}
	return Manga{
		ID: m.ID, SourceID: m.Source.ID, Title: m.Title, Cover: m.Thumbnail,
		Summary: m.Summary, Author: m.Author, Artist: m.Artist,
		Genres: m.Genre, Status: m.Status,
	}, nil
}
