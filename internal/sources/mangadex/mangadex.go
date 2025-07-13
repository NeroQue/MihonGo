package mangadex

import (
	"context"
	"fmt"
	"sort"

	"github.com/NeroQue/MihonGo/internal/sources/core"
)

// MangaDexSource implements the Source interface for MangaDex
type MangaDexSource struct {
	*core.BaseSource
	client *Client
}

// New creates a new MangaDex source
func New() (*MangaDexSource, error) {
	return &MangaDexSource{
		BaseSource: &core.BaseSource{
			ID:   "mangadex",
			Name: "MangaDex",
		},
		client: NewClient(),
	}, nil
}

// ID returns the source's unique identifier
func (m *MangaDexSource) ID() string {
	return m.BaseSource.ID
}

// Name returns the source's display name
func (m *MangaDexSource) Name() string {
	return m.BaseSource.Name
}

// Search searches for manga on MangaDex
func (m *MangaDexSource) Search(query string) ([]core.Manga, error) {
	ctx := context.Background()

	// Prepare request parameters
	params := map[string]string{
		"title":            query,
		"limit":            "20",
		"contentRating[]":  "safe",
		"order[relevance]": "desc",
	}

	// Make API request
	var response mangaListResponse
	err := m.client.get(ctx, "/manga", params, &response)
	if err != nil {
		return nil, fmt.Errorf("failed to search manga: %w", err)
	}

	// Convert to our domain model
	var results []core.Manga
	for _, mangaData := range response.Data {
		results = append(results, m.toManga(mangaData))
	}

	return results, nil
}

// GetMangaDetails gets detailed information about a manga
func (m *MangaDexSource) GetMangaDetails(mangaID string) (core.Manga, error) {
	ctx := context.Background()

	// Include relationships for authors, artists, and cover art
	params := map[string]string{
		"includes[]": "author,artist,cover_art",
	}

	// Make API request
	var response mangaResponse
	err := m.client.get(ctx, "/manga/"+mangaID, params, &response)
	if err != nil {
		return core.Manga{}, fmt.Errorf("failed to get manga details: %w", err)
	}

	if response.Data.Type != "manga" {
		return core.Manga{}, fmt.Errorf("unexpected response type: %s", response.Data.Type)
	}

	return response.Data.toManga(), nil
}

// GetChapters gets all chapters for a manga
func (m *MangaDexSource) GetChapters(mangaID string) ([]core.Chapter, error) {
	ctx := context.Background()

	// Prepare request parameters
	params := map[string]string{
		"manga":                mangaID,
		"limit":                "100", // Max allowed by API for non-feed
		"translatedLanguage[]": "en",
		"order[chapter]":       "asc",
		"order[volume]":        "asc",
	}

	// TODO: Implement pagination if there are more than 100 chapters

	// Make API request
	var response chapterListResponse
	err := m.client.get(ctx, "/chapter", params, &response)
	if err != nil {
		return nil, fmt.Errorf("failed to get chapters: %w", err)
	}

	// Convert to our domain model and filter only chapters
	var chapters []core.Chapter
	for _, chapterData := range response.Data {
		if chapterData.Type != "chapter" {
			continue
		}
		chapters = append(chapters, chapterData.toChapter(mangaID))
	}

	// Sort chapters by volume and chapter number
	sort.Slice(chapters, func(i, j int) bool {
		if chapters[i].Volume != chapters[j].Volume {
			return chapters[i].Volume < chapters[j].Volume
		}
		return chapters[i].Chapter < chapters[j].Chapter
	})

	return chapters, nil
}

// GetPages gets all pages for a chapter
func (m *MangaDexSource) GetPages(chapterID string) ([]core.Page, error) {
	ctx := context.Background()

	// First, get the chapter data to get the hash
	var chapterResp struct {
		Chapter struct {
			Hash      string   `json:"hash"`
			Data      []string `json:"data"`
			DataSaver []string `json:"dataSaver"`
		} `json:"chapter"`
	}

	err := m.client.get(ctx, "/at-home/server/"+chapterID, nil, &chapterResp)
	if err != nil {
		return nil, fmt.Errorf("failed to get chapter pages: %w", err)
	}

	// Build page URLs
	var pages []core.Page
	for i, page := range chapterResp.Chapter.Data {
		pageURL := fmt.Sprintf("https://uploads.mangadex.org/data/%s/%s",
			chapterResp.Chapter.Hash, page)

		pages = append(pages, core.Page{
			URL:      pageURL,
			PageNum:  i + 1,
			ImageURL: pageURL,
		})
	}

	return pages, nil
}

// toManga converts a MangaDex manga to our core Manga type
func (m *MangaDexSource) toManga(mdManga mangaData) core.Manga {
	manga := core.Manga{
		ID:          mdManga.ID,
		Title:       mdManga.Attributes.Title["en"],
		Description: mdManga.Attributes.Description["en"],
		Status:      mdManga.Attributes.Status,
	}

	// Get cover URL from relationships
	for _, rel := range mdManga.Relationships {
		if rel.Type == "cover_art" {
			manga.CoverURL = fmt.Sprintf("https://mangadex.org/covers/%s/%s.jpg", mdManga.ID, rel.ID)
			break
		}
	}

	// Get author and artist from relationships
	for _, rel := range mdManga.Relationships {
		switch rel.Type {
		case "author":
			manga.Authors = append(manga.Authors, rel.ID)
		case "artist":
			manga.Artists = append(manga.Artists, rel.ID)
		}
	}

	return manga
}

// Ensure MangaDexSource implements Source interface
var _ core.Source = (*MangaDexSource)(nil)
