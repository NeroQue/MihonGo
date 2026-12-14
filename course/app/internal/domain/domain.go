package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type SeriesID string
type ChapterID string

type Origin int

const (
	OriginLocal Origin = iota
	OriginRemote
)

type Status string

const (
	StatusOngoing   Status = "ongoing"
	StatusCompleted Status = "completed"
	StatusHiatus    Status = "hiatus"
	StatusCancelled Status = "cancelled"
)

type CoverRef struct {
	Path string `json:"path,omitempty"`
	URL  string `json:"url,omitempty"`
}

type Series struct {
	ID        SeriesID  `json:"id"`
	Title     string    `json:"title"`
	AltTitle  string    `json:"altTitle,omitempty"`
	Author    []string  `json:"author,omitempty"`
	Artist    []string  `json:"artist,omitempty"`
	Genres    []string  `json:"genres,omitempty"`
	Status    Status    `json:"status,omitempty"`
	Summary   string    `json:"summary,omitempty"`
	Cover     CoverRef  `json:"cover,omitempty"`
	SourceID  string    `json:"sourceID,omitempty"`
	Origin    Origin    `json:"origin"`
	AddedAt   time.Time `json:"addedAt"`
	UpdatedAt time.Time `json:"updatedAt,omitempty"`
	LocalPath string    `json:"localPath,omitempty"`

	Downloaded  int       `json:"-"`
	UnreadCount int       `json:"-"`
	LastReadAt  time.Time `json:"-"`
}

func (s Series) Validate() error {
	if s.ID == "" {
		return errors.New("series: empty ID")
	}
	if strings.TrimSpace(s.Title) == "" {
		return errors.New("series: empty title")
	}
	return nil
}

type Chapter struct {
	ID          ChapterID `json:"id"`
	SeriesID    SeriesID  `json:"seriesID"`
	Number      string    `json:"number"`
	SortKey     float64   `json:"sortKey"`
	Title       string    `json:"title,omitempty"`
	Volume      string    `json:"volume,omitempty"`
	Language    string    `json:"language,omitempty"`
	Scanlator   string    `json:"scanlator,omitempty"`
	PublishedAt time.Time `json:"publishedAt,omitempty"`
	PageCount   int       `json:"pageCount"`
	SourceID    string    `json:"sourceID,omitempty"`
	LocalPath   string    `json:"localPath,omitempty"`
}

func (c Chapter) Validate() error {
	if c.ID == "" {
		return errors.New("chapter: empty ID")
	}
	if c.SeriesID == "" {
		return errors.New("chapter: empty series ID")
	}
	if c.PageCount < 0 {
		return errors.New("chapter: negative page count")
	}
	return nil
}

type PageRef struct {
	Index  int    `json:"index"`
	URL    string `json:"url,omitempty"`
	Path   string `json:"path,omitempty"`
	Width  int    `json:"width,omitempty"`
	Height int    `json:"height,omitempty"`
}

type Page[T any] struct {
	Items   []T  `json:"items"`
	Total   int  `json:"total"`
	HasNext bool `json:"hasNext"`
}

type SourceInfo struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Language string `json:"language"`
	Nsfw     bool   `json:"nsfw"`
}

type Progress struct {
	SeriesID  SeriesID  `json:"seriesID"`
	ChapterID ChapterID `json:"chapterID"`
	Page      int       `json:"page"`
	Total     int       `json:"total"`
	Finished  bool      `json:"finished"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type ReadingEvent struct {
	SeriesID  SeriesID  `json:"seriesID"`
	ChapterID ChapterID `json:"chapterID"`
	Pages     int       `json:"pages"`
	Seconds   int       `json:"seconds"`
	At        time.Time `json:"at"`
}

func (e ReadingEvent) Validate() error {
	if e.SeriesID == "" {
		return errors.New("reading event: empty series ID")
	}
	if e.ChapterID == "" {
		return errors.New("reading event: empty chapter ID")
	}
	if e.Pages < 0 || e.Seconds < 0 {
		return errors.New("reading event: negative pages or seconds")
	}
	if e.At.IsZero() {
		return errors.New("reading event: zero time")
	}
	return nil
}

func LocalSeriesID(abs string) SeriesID {
	sum := sha256.Sum256([]byte(filepath.Clean(abs)))
	return SeriesID("local:" + hex.EncodeToString(sum[:8]))
}

func RemoteSeriesID(sourceID, remoteID string) SeriesID {
	return SeriesID(sourceID + ":" + remoteID)
}

func LocalChapterID(seriesID SeriesID, rel string) ChapterID {
	return ChapterID(string(seriesID) + "#" + filepath.ToSlash(filepath.Clean(rel)))
}

// ParseChapterNumber returns -1 when the text is not a simple number.
// "12" and "10.5" are numbers; "Extra" and "12.5.1" are not.
func ParseChapterNumber(text string) float64 {
	text = strings.TrimSpace(text)
	if len(text) >= 7 && strings.EqualFold(text[:7], "chapter") {
		text = strings.TrimSpace(text[7:])
	}
	if strings.Count(text, ".") > 1 {
		return -1
	}
	n, err := strconv.ParseFloat(text, 64)
	if err != nil || n < 0 {
		return -1
	}
	return n
}

func (s Status) String() string { return string(s) }

func (o Origin) String() string {
	if o == OriginRemote {
		return "remote"
	}
	return "local"
}

func (c Chapter) Label() string {
	number := strings.TrimSpace(c.Number)
	if !strings.HasPrefix(strings.ToLower(number), "chapter") {
		number = "Chapter " + number
	}
	if c.Title == "" {
		return number
	}
	return number + ": " + c.Title
}
