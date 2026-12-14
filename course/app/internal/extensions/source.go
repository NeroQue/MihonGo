package extensions

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"example.com/yomu/internal/domain"
	"example.com/yomu/internal/sources"
)

var _ sources.Source = (*Source)(nil)

type Source struct {
	manifest Manifest
	fetch    Fetcher
}

func NewSource(manifest Manifest, fetch Fetcher) *Source {
	return &Source{manifest: manifest, fetch: fetch}
}

func (s *Source) Info() domain.SourceInfo {
	return domain.SourceInfo{
		ID:       s.manifest.ID,
		Name:     s.manifest.Name,
		Language: s.manifest.Language,
		Nsfw:     s.manifest.NSFW,
	}
}

type searchItem struct {
	ID      string   `json:"id"`
	Title   string   `json:"title"`
	Cover   string   `json:"cover"`
	Summary string   `json:"summary"`
	Author  []string `json:"author"`
}

type searchResponse struct {
	Items   []searchItem `json:"items"`
	Total   int          `json:"total"`
	HasNext bool         `json:"hasNext"`
}

func (s *Source) Search(ctx context.Context, query string, page int) (domain.Page[domain.Series], error) {
	if page < 0 {
		page = 0
	}
	rawURL, err := s.endpoint(s.manifest.Endpoints.Search, map[string]string{
		"query": url.QueryEscape(query),
		"page":  strconv.Itoa(page + 1),
	})
	if err != nil {
		return domain.Page[domain.Series]{}, err
	}
	var resp searchResponse
	if err := s.getJSON(ctx, rawURL, &resp); err != nil {
		return domain.Page[domain.Series]{}, err
	}
	items := make([]domain.Series, 0, len(resp.Items))
	for _, item := range resp.Items {
		if item.ID == "" {
			continue
		}
		title := strings.TrimSpace(item.Title)
		if title == "" {
			title = item.ID
		}
		cover := ""
		if httpURL(item.Cover) {
			cover = item.Cover
		}
		items = append(items, domain.Series{
			ID:       domain.RemoteSeriesID(s.manifest.ID, item.ID),
			Title:    title,
			Author:   item.Author,
			Summary:  item.Summary,
			Cover:    domain.CoverRef{URL: cover},
			SourceID: s.manifest.ID,
			Origin:   domain.OriginRemote,
		})
	}
	total := resp.Total
	if total == 0 {
		total = len(items)
	}
	return domain.Page[domain.Series]{Items: items, Total: total, HasNext: resp.HasNext}, nil
}

type seriesResponse struct {
	ID      string   `json:"id"`
	Title   string   `json:"title"`
	Summary string   `json:"summary"`
	Cover   string   `json:"cover"`
	Author  []string `json:"author"`
}

func (s *Source) Series(ctx context.Context, id domain.SeriesID) (domain.Series, error) {
	remote, err := s.remoteID(string(id))
	if err != nil {
		return domain.Series{}, err
	}
	rawURL, err := s.endpoint(s.manifest.Endpoints.Series, map[string]string{
		"id": url.PathEscape(remote),
	})
	if err != nil {
		return domain.Series{}, err
	}
	var resp seriesResponse
	if err := s.getJSON(ctx, rawURL, &resp); err != nil {
		return domain.Series{}, err
	}
	if resp.ID == "" {
		resp.ID = remote
	}
	title := strings.TrimSpace(resp.Title)
	if title == "" {
		title = resp.ID
	}
	cover := ""
	if httpURL(resp.Cover) {
		cover = resp.Cover
	}
	return domain.Series{
		ID:       domain.RemoteSeriesID(s.manifest.ID, resp.ID),
		Title:    title,
		Author:   resp.Author,
		Summary:  resp.Summary,
		Cover:    domain.CoverRef{URL: cover},
		SourceID: s.manifest.ID,
		Origin:   domain.OriginRemote,
	}, nil
}

type chapterItem struct {
	ID          string    `json:"id"`
	Number      string    `json:"number"`
	Title       string    `json:"title"`
	Pages       int       `json:"pages"`
	PublishedAt time.Time `json:"publishedAt"`
}

type chaptersResponse struct {
	Items   []chapterItem `json:"items"`
	Total   int           `json:"total"`
	HasNext bool          `json:"hasNext"`
}

func (s *Source) Chapters(ctx context.Context, id domain.SeriesID) (domain.Page[domain.Chapter], error) {
	remote, err := s.remoteID(string(id))
	if err != nil {
		return domain.Page[domain.Chapter]{}, err
	}
	rawURL, err := s.endpoint(s.manifest.Endpoints.Chapters, map[string]string{
		"id": url.PathEscape(remote),
	})
	if err != nil {
		return domain.Page[domain.Chapter]{}, err
	}
	var resp chaptersResponse
	if err := s.getJSON(ctx, rawURL, &resp); err != nil {
		return domain.Page[domain.Chapter]{}, err
	}
	items := make([]domain.Chapter, 0, len(resp.Items))
	for _, item := range resp.Items {
		if item.ID == "" {
			continue
		}
		sortKey := domain.ParseChapterNumber(item.Number)
		if sortKey < 0 {
			sortKey = 0
		}
		items = append(items, domain.Chapter{
			ID:          domain.ChapterID(s.manifest.ID + ":" + item.ID),
			SeriesID:    domain.RemoteSeriesID(s.manifest.ID, remote),
			Number:      item.Number,
			SortKey:     sortKey,
			Title:       item.Title,
			PublishedAt: item.PublishedAt,
			PageCount:   item.Pages,
			SourceID:    s.manifest.ID,
		})
	}
	total := resp.Total
	if total == 0 {
		total = len(items)
	}
	return domain.Page[domain.Chapter]{Items: items, Total: total, HasNext: resp.HasNext}, nil
}

type pageItem struct {
	Index int    `json:"index"`
	URL   string `json:"url"`
}

type pagesResponse struct {
	Items []pageItem `json:"items"`
}

func (s *Source) Pages(ctx context.Context, ch domain.Chapter) ([]domain.PageRef, error) {
	remote, err := s.remoteID(string(ch.ID))
	if err != nil {
		return nil, err
	}
	rawURL, err := s.endpoint(s.manifest.Endpoints.Pages, map[string]string{
		"id": url.PathEscape(remote),
	})
	if err != nil {
		return nil, err
	}
	var resp pagesResponse
	if err := s.getJSON(ctx, rawURL, &resp); err != nil {
		return nil, err
	}
	refs := make([]domain.PageRef, 0, len(resp.Items))
	for i, item := range resp.Items {
		if !httpURL(item.URL) {
			continue
		}
		index := item.Index
		if index == 0 {
			index = i
		}
		refs = append(refs, domain.PageRef{Index: index, URL: item.URL})
	}
	if len(refs) == 0 {
		return nil, fmt.Errorf("extension %s: chapter has no usable page URLs", s.manifest.ID)
	}
	return refs, nil
}

func (s *Source) endpoint(path string, values map[string]string) (string, error) {
	if s.fetch == nil {
		return "", fmt.Errorf("extension %s: no fetcher", s.manifest.ID)
	}
	if err := s.manifest.Validate(); err != nil {
		return "", err
	}
	raw := strings.TrimRight(s.manifest.BaseURL, "/") + path
	for key, value := range values {
		raw = strings.ReplaceAll(raw, "{"+key+"}", value)
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("extension %s: %w", s.manifest.ID, err)
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", fmt.Errorf("extension %s: invalid request URL", s.manifest.ID)
	}
	return u.String(), nil
}

func (s *Source) getJSON(ctx context.Context, rawURL string, out any) error {
	data, err := s.fetch.Get(ctx, rawURL)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("extension %s: decode %s: %w", s.manifest.ID, rawURL, err)
	}
	return nil
}

func httpURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

func (s *Source) remoteID(id string) (string, error) {
	if id == "" {
		return "", fmt.Errorf("extension %s: empty id", s.manifest.ID)
	}
	prefix := s.manifest.ID + ":"
	if strings.HasPrefix(id, prefix) {
		rest := strings.TrimPrefix(id, prefix)
		if rest == "" {
			return "", fmt.Errorf("extension %s: empty remote id", s.manifest.ID)
		}
		return rest, nil
	}
	if strings.Contains(id, ":") {
		return "", fmt.Errorf("extension %s: %s belongs to another source", s.manifest.ID, id)
	}
	return id, nil
}
