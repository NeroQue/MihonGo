package mangadex

import (
	"fmt"
	"time"

	"github.com/NeroQue/MihonGo/internal/sources/core"
)

// MangaDex API response types

type response struct {
	Result string `json:"result"`
}

type mangaListResponse struct {
	response
	Data []mangaData `json:"data"`
}

type mangaResponse struct {
	response
	Data mangaData `json:"data"`
}

type chapterListResponse struct {
	response
	Data []chapterData `json:"data"`
}

type mangaData struct {
	ID            string          `json:"id"`
	Type          string          `json:"type"`
	Attributes    mangaAttributes `json:"attributes"`
	Relationships []relationship  `json:"relationships"`
}

type mangaAttributes struct {
	Title         map[string]string   `json:"title"`
	AltTitles     []map[string]string `json:"altTitles"`
	Description   map[string]string   `json:"description"`
	Status        string              `json:"status"`
	Year          int                 `json:"year"`
	ContentRating string              `json:"contentRating"`
	Tags          []tag               `json:"tags"`
}

type tag struct {
	ID         string        `json:"id"`
	Type       string        `json:"type"`
	Attributes tagAttributes `json:"attributes"`
}

type tagAttributes struct {
	Name struct {
		En string `json:"en"`
	} `json:"name"`
	Group string `json:"group"`
}

type relationship struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Related string `json:"related"`
}

type chapterData struct {
	ID         string            `json:"id"`
	Type       string            `json:"type"`
	Attributes chapterAttributes `json:"attributes"`
}

type chapterAttributes struct {
	Volume             string    `json:"volume"`
	Chapter            string    `json:"chapter"`
	Title              string    `json:"title"`
	TranslatedLanguage string    `json:"translatedLanguage"`
	ExternalURL        string    `json:"externalUrl"`
	PublishAt          time.Time `json:"publishAt"`
}

// Helper functions to convert MangaDex models to our domain models

func (m *mangaData) toManga() core.Manga {
	manga := core.Manga{
		ID:          m.ID,
		Title:       m.Attributes.Title["en"],
		Description: m.Attributes.Description["en"],
		Status:      m.Attributes.Status,
	}

	// Get cover URL from relationships
	for _, rel := range m.Relationships {
		if rel.Type == "cover_art" {
			manga.CoverURL = fmt.Sprintf("https://mangadex.org/covers/%s/%s.jpg", m.ID, rel.ID)
			break
		}
	}

	// Get author and artist from relationships
	for _, rel := range m.Relationships {
		switch rel.Type {
		case "author":
			manga.Authors = append(manga.Authors, rel.ID)
		case "artist":
			manga.Artists = append(manga.Artists, rel.ID)
		}
	}

	// Get genres from tags
	for _, tag := range m.Attributes.Tags {
		if tag.Attributes.Group == "genre" {
			manga.Genres = append(manga.Genres, tag.Attributes.Name.En)
		}
	}

	return manga
}

func (c *chapterData) toChapter(mangaID string) core.Chapter {
	return core.Chapter{
		ID:        c.ID,
		MangaID:   mangaID,
		Title:     c.Attributes.Title,
		Chapter:   parseChapterNumber(c.Attributes.Chapter),
		Volume:    parseVolumeNumber(c.Attributes.Volume),
		URL:       fmt.Sprintf("https://mangadex.org/chapter/%s", c.ID),
		Scanlator: "MangaDex",
		Date:      c.Attributes.PublishAt,
	}
}

// Helper functions to parse chapter and volume numbers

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

func parseVolumeNumber(volumeStr string) int {
	if volumeStr == "" {
		return 0
	}
	var volume int
	_, err := fmt.Sscanf(volumeStr, "%d", &volume)
	if err != nil {
		return 0
	}
	return volume
}
