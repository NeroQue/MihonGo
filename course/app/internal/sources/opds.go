package sources

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"example.com/yomu/internal/domain"
)

// OPDS implements Source against an OPDS 1.2 catalog. It fetches Atom feeds
// over HTTP and turns entries into series and chapters.
type OPDS struct {
	ID     string
	Name   string
	Base   string
	Client *http.Client
}

func NewOPDS(id, name, base string) *OPDS {
	return &OPDS{ID: id, Name: name, Base: base, Client: http.DefaultClient}
}

func (o *OPDS) client() *http.Client {
	if o.Client != nil {
		return o.Client
	}
	return http.DefaultClient
}

func (o *OPDS) Info() domain.SourceInfo {
	return domain.SourceInfo{ID: o.ID, Name: o.Name, Language: "en"}
}

type opdsFeed struct {
	XMLName xml.Name    `xml:"feed"`
	Title   string      `xml:"title"`
	Entries []opdsEntry `xml:"entry"`
	Links   []opdsLink  `xml:"link"`
}

type opdsEntry struct {
	Title    string     `xml:"title"`
	ID       string     `xml:"id"`
	Summary  string     `xml:"summary"`
	Updated  string     `xml:"updated"`
	Links    []opdsLink `xml:"link"`
	Content  string     `xml:"content"`
}

type opdsLink struct {
	Rel  string `xml:"rel,attr"`
	Href string `xml:"href,attr"`
	Type string `xml:"type,attr"`
}

func (o *OPDS) fetch(ctx context.Context, raw string) (*opdsFeed, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return nil, err
	}
	if !u.IsAbs() {
		base, err := url.Parse(o.Base)
		if err != nil {
			return nil, err
		}
		u = base.ResolveReference(u)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	resp, err := o.client().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("opds: %s returned %d", u, resp.StatusCode)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var feed opdsFeed
	if err := xml.Unmarshal(body, &feed); err != nil {
		return nil, err
	}
	return &feed, nil
}

func (o *OPDS) isAcquisition(e opdsEntry) bool {
	for _, l := range e.Links {
		if strings.Contains(l.Rel, "acquisition") {
			return true
		}
	}
	return false
}

func (o *OPDS) entryToSeries(e opdsEntry) domain.Series {
	id := domain.RemoteSeriesID(o.ID, e.ID)
	if id == "" {
		id = domain.RemoteSeriesID(o.ID, e.Title)
	}
	return domain.Series{
		ID:       id,
		Title:    strings.TrimSpace(e.Title),
		Summary:  strings.TrimSpace(e.Summary),
		SourceID: o.ID,
		Origin:   domain.OriginRemote,
	}
}

func (o *OPDS) Search(ctx context.Context, query string, page int) (domain.Page[domain.Series], error) {
	if err := ctx.Err(); err != nil {
		return domain.Page[domain.Series]{}, err
	}
	feed, err := o.fetch(ctx, o.Base)
	if err != nil {
		return domain.Page[domain.Series]{}, err
	}
	q := strings.ToLower(strings.TrimSpace(query))
	var items []domain.Series
	for _, e := range feed.Entries {
		if !o.isAcquisition(e) {
			continue
		}
		s := o.entryToSeries(e)
		if q == "" || strings.Contains(strings.ToLower(s.Title), q) {
			items = append(items, s)
		}
	}
	return domain.Page[domain.Series]{Items: items, Total: len(items)}, nil
}

func (o *OPDS) Series(ctx context.Context, id domain.SeriesID) (domain.Series, error) {
	if err := ctx.Err(); err != nil {
		return domain.Series{}, err
	}
	feed, err := o.fetch(ctx, o.Base)
	if err != nil {
		return domain.Series{}, err
	}
	for _, e := range feed.Entries {
		if domain.RemoteSeriesID(o.ID, e.ID) == id || domain.RemoteSeriesID(o.ID, e.Title) == id {
			return o.entryToSeries(e), nil
		}
	}
	return domain.Series{}, fmt.Errorf("opds: series %q not found", id)
}

func (o *OPDS) Chapters(ctx context.Context, id domain.SeriesID) (domain.Page[domain.Chapter], error) {
	if err := ctx.Err(); err != nil {
		return domain.Page[domain.Chapter]{}, err
	}
	// In a flat OPDS catalog each acquisition entry is one chapter.
	feed, err := o.fetch(ctx, o.Base)
	if err != nil {
		return domain.Page[domain.Chapter]{}, err
	}
	var items []domain.Chapter
	for i, e := range feed.Entries {
		if !o.isAcquisition(e) {
			continue
		}
		if domain.RemoteSeriesID(o.ID, e.ID) != id && domain.RemoteSeriesID(o.ID, e.Title) != id {
			continue
		}
		ch := domain.Chapter{
			ID:        domain.ChapterID(fmt.Sprintf("%s:%d", id, i)),
			SeriesID:  id,
			Number:    fmt.Sprintf("%d", i+1),
			SortKey:   float64(i + 1),
			Title:     strings.TrimSpace(e.Title),
			PageCount: 0,
			SourceID:  o.ID,
		}
		items = append(items, ch)
	}
	return domain.Page[domain.Chapter]{Items: items, Total: len(items)}, nil
}

func (o *OPDS) Pages(ctx context.Context, ch domain.Chapter) ([]domain.PageRef, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	// Pages are resolved from the acquisition link in the original entry; for the
	// flat model we expose the link itself as a single downloadable page.
	feed, err := o.fetch(ctx, o.Base)
	if err != nil {
		return nil, err
	}
	for i, e := range feed.Entries {
		if domain.ChapterID(fmt.Sprintf("%s:%d", ch.SeriesID, i)) == ch.ID {
			for _, l := range e.Links {
				if strings.Contains(l.Rel, "acquisition") {
					return []domain.PageRef{{Index: 0, URL: l.Href}}, nil
				}
			}
		}
	}
	return nil, fmt.Errorf("opds: no acquisition link for %s", ch.ID)
}
