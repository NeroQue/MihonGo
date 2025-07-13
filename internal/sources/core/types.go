package core

import "time"

// Source represents a manga source that can be used to search and fetch manga
// from various online providers.
type Source interface {
    // ID returns a unique identifier for this source
    ID() string
    
    // Name returns the display name of the source
    Name() string
    
    // Search searches for manga matching the given query
    Search(query string) ([]Manga, error)
    
    // GetMangaDetails returns detailed information about a manga
    GetMangaDetails(mangaID string) (Manga, error)
    
    // GetChapters returns the list of chapters for a manga
    GetChapters(mangaID string) ([]Chapter, error)
    
    // GetPages returns the list of pages for a chapter
    GetPages(chapterID string) ([]Page, error)
}

// Manga represents a manga series
type Manga struct {
    ID          string
    Title       string
    Description string
    CoverURL    string
    URL         string
    Status      string
    Authors     []string
    Artists     []string
    Genres      []string
    // Add more fields as needed
}

// Chapter represents a single chapter of a manga
type Chapter struct {
    ID          string
    MangaID     string
    Title       string
    Chapter     float64
    Volume      int
    URL         string
    Scanlator   string
    Date        time.Time
}

// Page represents a single page in a chapter
type Page struct {
    URL      string
    PageNum  int
    ImageURL string
}

// BaseSource provides common functionality for all sources
type BaseSource struct {
    ID   string
    Name string
}

// GetID returns the source's unique identifier
func (s *BaseSource) GetID() string {
    return s.ID
}

// GetName returns the source's display name
func (s *BaseSource) GetName() string {
    return s.Name
}
