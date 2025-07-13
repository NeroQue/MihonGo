package comick

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/NeroQue/MihonGo/internal/sources/core"
)

// ComickSource implements the Source interface for Comick
type ComickSource struct {
	*core.BaseSource
	client *Client
}

// New creates a new Comick source
func New() (*ComickSource, error) {
	return &ComickSource{
		BaseSource: &core.BaseSource{
			ID:   "comick",
			Name: "Comick",
		},
		client: NewClient(),
	}, nil
}

// ID returns the source's unique identifier
func (s *ComickSource) ID() string {
	return s.BaseSource.ID
}

// Name returns the source's display name
func (s *ComickSource) Name() string {
	return s.BaseSource.Name
}

// Search searches for manga on Comick
func (s *ComickSource) Search(query string) ([]core.Manga, error) {
	ctx := context.Background()

	// Prepare request parameters - simplified to avoid Cloudflare issues
	params := map[string]string{
		"q":     query,
		"limit": "20",
	}

	// Make API request
	var response mangaListResponse
	err := s.client.get(ctx, "/search", params, &response)
	if err != nil {
		return nil, fmt.Errorf("failed to search manga: %w", err)
	}

	// Convert to our domain model
	var results []core.Manga
	for _, mangaData := range response.Data {
		results = append(results, mangaData.toManga())
	}

	return results, nil
}

// GetMangaDetails gets detailed information about a manga
func (s *ComickSource) GetMangaDetails(mangaID string) (core.Manga, error) {
	// Parse manga ID to int
	id, err := strconv.Atoi(mangaID)
	if err != nil {
		return core.Manga{}, fmt.Errorf("invalid manga ID: %w", err)
	}

	ctx := context.Background()

	// Make API request
	var response mangaResponse
	err = s.client.get(ctx, fmt.Sprintf("/manga/%d", id), nil, &response)
	if err != nil {
		return core.Manga{}, fmt.Errorf("failed to get manga details: %w", err)
	}

	return response.Manga.toManga(), nil
}

// GetChapters gets all chapters for a manga
func (s *ComickSource) GetChapters(mangaID string) ([]core.Chapter, error) {
	// Parse manga ID to int
	id, err := strconv.Atoi(mangaID)
	if err != nil {
		return nil, fmt.Errorf("invalid manga ID: %w", err)
	}

	ctx := context.Background()

	// Prepare request parameters
	params := map[string]string{
		"manga": mangaID,
		"limit": "500", // Max allowed by API
	}

	// Make API request
	var response chapterListResponse
	err = s.client.get(ctx, fmt.Sprintf("/manga/%d/chapters", id), params, &response)
	if err != nil {
		return nil, fmt.Errorf("failed to get chapters: %w", err)
	}

	// Convert to our domain model
	var chapters []core.Chapter
	for _, chapterData := range response.Data {
		// Only include English chapters for now
		if strings.ToLower(chapterData.Lang) == "en" {
			chapters = append(chapters, chapterData.toChapter())
		}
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
func (s *ComickSource) GetPages(chapterID string) ([]core.Page, error) {
	ctx := context.Background()

	// Make API request to get chapter images
	var response chapterImagesResponse
	err := s.client.get(ctx, fmt.Sprintf("/chapter/%s", chapterID), nil, &response)
	if err != nil {
		return nil, fmt.Errorf("failed to get chapter pages: %w", err)
	}

	// Build page URLs
	var pages []core.Page
	for i, image := range response.Chapter.Images {
		if len(image) == 0 {
			continue
		}

		// Use the first URL in the image array (there might be multiple qualities)
		imageURL := image[0]

		// Ensure the URL has a protocol
		if !strings.HasPrefix(imageURL, "http") {
			imageURL = "https://meo.comick.pictures/" + strings.TrimPrefix(imageURL, "/")
		}

		pages = append(pages, core.Page{
			URL:      imageURL,
			PageNum:  i + 1,
			ImageURL: imageURL,
		})
	}

	return pages, nil
}

// Ensure ComickSource implements Source interface
var _ core.Source = (*ComickSource)(nil)
