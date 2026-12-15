package domain

import "time"

type SeriesID string
type ChapterID string
type Status string
type Origin int

const (
	OriginLocal Origin = iota
	OriginRemote
)

type CoverRef struct {
	Path string
	URL  string
}

type Series struct {
	ID         SeriesID
	Title      string
	AltTitle   string
	Author     []string
	Artist     []string
	Genres     []string
	Status     Status
	Summary    string
	Cover      CoverRef
	SourceID   string
	Origin     Origin
	AddedAt    time.Time
	UpdatedAt  time.Time
	DownloadOf SeriesID
}

type Chapter struct {
	ID          ChapterID
	SeriesID    SeriesID
	Number      string
	SortKey     float64
	Title       string
	Volume      string
	Language    string
	Scanlator   string
	PublishedAt time.Time
	PageCount   int
	SourceID    string
	LocalPath   string
}

type PageRef struct {
	Index  int
	URL    string
	Path   string
	Width  int
	Height int
}

type Progress struct {
	SeriesID  SeriesID
	ChapterID ChapterID
	Page      int
	Total     int
	Finished  bool
	UpdatedAt time.Time
}

type Page[T any] struct {
	Items   []T
	Total   int
	HasNext bool
}

type SourceInfo struct {
	ID       string
	Name     string
	Language string
	Nsfw     bool
}

type Event struct {
	Kind     string
	SeriesID SeriesID
}

func ParseChapterNumber(s string) float64 { return 0 }
