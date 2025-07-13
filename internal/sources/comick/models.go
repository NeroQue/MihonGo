package comick

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/NeroQue/MihonGo/internal/sources/core"
)

// Comick API response types

type mangaListResponse struct {
	Total int         `json:"total"`
	Data  []mangaData `json:"data"`
}

type mangaResponse struct {
	Manga mangaData `json:"manga"`
}

type chapterListResponse struct {
	Total int           `json:"total"`
	Data  []chapterData `json:"data"`
}

type chapterResponse struct {
	Chapter chapterData `json:"chapter"`
}

type mangaData struct {
	ID          int               `json:"id"`
	Title       string            `json:"title"`
	Description string            `json:"desc"`
	CoverURL    string            `json:"cover_url"`
	Slug        string            `json:"slug"`
	Status      int               `json:"status"`
	CreatedAt   string            `json:"created_at"`
	UpdatedAt   string            `json:"updated_at"`
	Genres      []string          `json:"genres"`
	Authors     []string          `json:"authors"`
	Artists     []string          `json:"artists"`
	Titles      map[string]string `json:"titles"`
}

type chapterData struct {
	ID         int       `json:"id"`
	Hid        string    `json:"hid"`
	Title      string    `json:"title"`
	Chapter    string    `json:"chap"`
	Volume     string    `json:"vol"`
	Lang       string    `json:"lang"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
	GroupName  string    `json:"group_name"`
	GroupID    int       `json:"group_id"`
	MangaID    int       `json:"manga_id"`
	MangaTitle string    `json:"manga_title"`
	MangaSlug  string    `json:"manga_slug"`
}

type chapterImagesResponse struct {
	Chapter struct {
		Images [][]string `json:"images"`
	} `json:"chapter"`
}

// Helper functions to convert Comick models to our domain models

func (m *mangaData) toManga() core.Manga {
	// Get the best available title
	title := m.Title
	if title == "" && len(m.Titles) > 0 {
		if enTitle, ok := m.Titles["en"]; ok {
			title = enTitle
		} else {
			// Get the first available title if English is not available
			for _, t := range m.Titles {
				title = t
				break
			}
		}
	}

	// Build cover URL
	coverURL := m.CoverURL
	if coverURL != "" && !strings.HasPrefix(coverURL, "http") {
		coverURL = "https://meo.comick.pictures/" + strings.TrimPrefix(coverURL, "/")
	}

	return core.Manga{
		ID:          fmt.Sprintf("%d", m.ID),
		Title:       title,
		Description: m.Description,
		CoverURL:    coverURL,
		URL:         fmt.Sprintf("https://comick.io/comic/%s", m.Slug),
		Authors:     m.Authors,
		Artists:     m.Artists,
		Genres:      m.Genres,
	}
}

func (c *chapterData) toChapter() core.Chapter {
	// Parse chapter number
	var chapterNum float64
	if c.Chapter != "" {
		chapterNum, _ = strconv.ParseFloat(c.Chapter, 64)
	}

	// Parse volume number
	var volumeNum int
	if c.Volume != "" {
		volumeNum, _ = strconv.Atoi(c.Volume)
	}

	// Create chapter title
	title := c.Title
	if title == "" {
		title = fmt.Sprintf("Chapter %s", c.Chapter)
	}

	return core.Chapter{
		ID:        c.Hid,
		MangaID:   fmt.Sprintf("%d", c.MangaID),
		Title:     title,
		Chapter:   chapterNum,
		Volume:    volumeNum,
		URL:       fmt.Sprintf("https://comick.io/comic/%s/%s", c.MangaSlug, c.Hid),
		Scanlator: c.GroupName,
		Date:      c.CreatedAt,
	}
}

// parseTime parses a time string from the Comick API
func parseTime(timeStr string) time.Time {
	if timeStr == "" {
		return time.Time{}
	}
	// Comick uses RFC3339 format: "2023-01-01T00:00:00Z"
	t, _ := time.Parse(time.RFC3339, timeStr)
	return t
}

// parseChapterNumber parses a chapter number string to float64
func parseChapterNumber(chapterStr string) float64 {
	if chapterStr == "" {
		return 0
	}
	var chapter float64
	_, err := fmt.Sscanf(chapterStr, "%f", &chapter)
	if err != nil {
		return 0
	}
	return chapter
}
