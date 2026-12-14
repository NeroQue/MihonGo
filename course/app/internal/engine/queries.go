package engine

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// Source is one catalogue the engine exposes. ID is the engine's own string,
// not an Android package name.
type Source struct {
	ID      string
	Name    string
	Lang    string
	IconURL string
	NSFW    bool
	PkgName string
	Version string
}

// Extension is one installed or installable APK as the engine describes it.
type Extension struct {
	PkgName     string
	Name        string
	VersionName string
	Lang        string
	APKName     string
	IconURL     string
	Installed   bool
}

// Series is one search hit. ID is the engine's integer, and SourceID is the
// catalogue it came from, so two sources can both call a series "blue".
type Series struct {
	ID       int
	SourceID string
	Title    string
	Cover    string
	Summary  string
	Author   []string
}

// Chapter is one chapter row. Pages is the count the source reported, and it
// can be zero until the source is asked for the page list.
type Chapter struct {
	ID       int
	Name     string
	Number   float64
	Pages    int
	Uploaded int64
}

// longString reads a number that the engine sends as a JSON string, which is
// how Suwayomi sends uploadDate. A plain number is accepted too.
type longString int64

func (l *longString) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), `"`)
	if s == "" || s == "null" {
		*l = 0
		return nil
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return fmt.Errorf("engine: long string %q: %w", s, err)
	}
	*l = longString(n)
	return nil
}

// Page is one page URL in reading order.
type Page struct {
	Index int
	URL   string
}

const sourcesQuery = `query Sources {
  sources { nodes { id name lang iconUrl contentWarning extension { pkgName versionName } } }
}`

// Sources lists the catalogues of every installed extension.
func (c *Client) Sources(ctx context.Context) ([]Source, error) {
	var out struct {
		Sources struct {
			Nodes []struct {
				ID             string `json:"id"`
				Name           string `json:"name"`
				Lang           string `json:"lang"`
				IconURL        string `json:"iconUrl"`
				ContentWarning string `json:"contentWarning"`
				Extension      struct {
					PkgName string `json:"pkgName"`
					Version string `json:"versionName"`
				} `json:"extension"`
			} `json:"nodes"`
		} `json:"sources"`
	}
	if err := c.do(ctx, sourcesQuery, nil, &out); err != nil {
		return nil, err
	}
	list := make([]Source, 0, len(out.Sources.Nodes))
	for _, n := range out.Sources.Nodes {
		if n.ID == "" {
			continue
		}
		list = append(list, Source{
			ID: n.ID, Name: n.Name, Lang: n.Lang, IconURL: n.IconURL,
			NSFW:    n.ContentWarning != "" && n.ContentWarning != "SAFE",
			PkgName: n.Extension.PkgName, Version: n.Extension.Version,
		})
	}
	return list, nil
}

const extensionsQuery = `query Extensions {
  extensions { nodes { pkgName name versionName lang isInstalled apkName iconUrl } }
}`

// Extensions lists what the engine knows about, installed or not.
func (c *Client) Extensions(ctx context.Context) ([]Extension, error) {
	var out struct {
		Extensions struct {
			Nodes []struct {
				PkgName     string `json:"pkgName"`
				Name        string `json:"name"`
				VersionName string `json:"versionName"`
				Lang        string `json:"lang"`
				Installed   bool   `json:"isInstalled"`
				APKName     string `json:"apkName"`
				IconURL     string `json:"iconUrl"`
			} `json:"nodes"`
		} `json:"extensions"`
	}
	if err := c.do(ctx, extensionsQuery, nil, &out); err != nil {
		return nil, err
	}
	list := make([]Extension, 0, len(out.Extensions.Nodes))
	for _, n := range out.Extensions.Nodes {
		list = append(list, Extension{
			PkgName: n.PkgName, Name: n.Name, VersionName: n.VersionName,
			Lang: n.Lang, APKName: n.APKName, IconURL: n.IconURL,
			Installed: n.Installed,
		})
	}
	return list, nil
}

const addStoreMutation = `mutation AddStore($indexUrl: String!) {
  addExtensionStore(input: {indexUrl: $indexUrl}) { extensionStore { indexUrl } }
}`

// AddStore registers a repository. The address is the index.min.json of a
// Mihon repository, or its repo.json.
func (c *Client) AddStore(ctx context.Context, indexURL string) error {
	u, err := url.Parse(strings.TrimSpace(indexURL))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("engine: index URL must be an http or https address")
	}
	return c.do(ctx, addStoreMutation, map[string]any{"indexUrl": u.String()}, &struct{}{})
}

const fetchExtensionsMutation = `mutation FetchExtensions {
  fetchExtensions(input: {}) { clientMutationId }
}`

// FetchExtensions refreshes the store list. A newly added store is empty until
// the engine reads its index, and a real engine often answers the add before
// the index is parsed.
func (c *Client) FetchExtensions(ctx context.Context) error {
	return c.do(ctx, fetchExtensionsMutation, nil, &struct{}{})
}

const installMutation = `mutation Install($ids: [String!]!) {
  updateExtensions(input: {ids: $ids, patch: {install: true}}) {
    extensions { pkgName name versionName isInstalled }
  }
}`

// Install asks the engine to download and install one extension APK.
func (c *Client) Install(ctx context.Context, pkg string) error {
	if strings.TrimSpace(pkg) == "" {
		return fmt.Errorf("engine: install needs a package name")
	}
	return c.do(ctx, installMutation, map[string]any{"ids": []string{pkg}}, &struct{}{})
}

const uninstallMutation = `mutation Uninstall($ids: [String!]!) {
  updateExtensions(input: {ids: $ids, patch: {uninstall: true}}) { extensions { pkgName } }
}`

// Uninstall removes one extension. The engine keeps the library.
func (c *Client) Uninstall(ctx context.Context, pkg string) error {
	if strings.TrimSpace(pkg) == "" {
		return fmt.Errorf("engine: uninstall needs a package name")
	}
	return c.do(ctx, uninstallMutation, map[string]any{"ids": []string{pkg}}, &struct{}{})
}

const searchMutation = `mutation Search($source: LongString!, $query: String!, $page: Int!) {
  fetchSourceManga(input: {source: $source, type: SEARCH, page: $page, query: $query}) {
    mangas { id title thumbnailUrl author description }
    hasNextPage
  }
}`

// Search runs the source's own search. Page starts at 1.
func (c *Client) Search(ctx context.Context, sourceID, query string, page int) ([]Series, bool, error) {
	if strings.TrimSpace(sourceID) == "" {
		return nil, false, fmt.Errorf("engine: search needs a source")
	}
	if page < 1 {
		page = 1
	}
	var out struct {
		FetchSourceManga struct {
			Mangas []struct {
				ID          int    `json:"id"`
				Title       string `json:"title"`
				Thumbnail   string `json:"thumbnailUrl"`
				Author      string `json:"author"`
				Description string `json:"description"`
			} `json:"mangas"`
			HasNext bool `json:"hasNextPage"`
		} `json:"fetchSourceManga"`
	}
	vars := map[string]any{"source": sourceID, "query": query, "page": page}
	if err := c.do(ctx, searchMutation, vars, &out); err != nil {
		return nil, false, err
	}
	list := make([]Series, 0, len(out.FetchSourceManga.Mangas))
	for _, m := range out.FetchSourceManga.Mangas {
		if m.ID == 0 || strings.TrimSpace(m.Title) == "" {
			continue
		}
		s := Series{ID: m.ID, SourceID: sourceID, Title: m.Title, Cover: m.Thumbnail, Summary: m.Description}
		if a := strings.TrimSpace(m.Author); a != "" {
			s.Author = []string{a}
		}
		list = append(list, s)
	}
	return list, out.FetchSourceManga.HasNext, nil
}

const chaptersMutation = `mutation Chapters($id: Int!) {
  fetchMangaAndChapters(input: {id: $id, fetchManga: false, fetchChapters: true}) {
    chapters { id name chapterNumber pageCount uploadDate }
  }
}`

// Chapters fetches the chapter list of one series from its source. The engine
// caches the series, so a second call is cheap.
func (c *Client) Chapters(ctx context.Context, mangaID int) ([]Chapter, error) {
	if mangaID <= 0 {
		return nil, fmt.Errorf("engine: chapters need a series id")
	}
	var out struct {
		FetchMangaAndChapters struct {
			Chapters []struct {
				ID       int        `json:"id"`
				Name     string     `json:"name"`
				Number   float64    `json:"chapterNumber"`
				Pages    int        `json:"pageCount"`
				Uploaded longString `json:"uploadDate"`
			} `json:"chapters"`
		} `json:"fetchMangaAndChapters"`
	}
	if err := c.do(ctx, chaptersMutation, map[string]any{"id": mangaID}, &out); err != nil {
		return nil, err
	}
	list := make([]Chapter, 0, len(out.FetchMangaAndChapters.Chapters))
	for _, ch := range out.FetchMangaAndChapters.Chapters {
		if ch.ID == 0 {
			continue
		}
		list = append(list, Chapter{ID: ch.ID, Name: ch.Name, Number: ch.Number,
			Pages: ch.Pages, Uploaded: int64(ch.Uploaded)})
	}
	return list, nil
}

const pagesMutation = `mutation Pages($id: Int!) {
  fetchChapterPages(input: {chapterId: $id}) { pages }
}`

// Pages asks the source for one URL per page. A relative URL is resolved
// against the engine, because some sources build their paths that way.
func (c *Client) Pages(ctx context.Context, chapterID int) ([]Page, error) {
	if chapterID <= 0 {
		return nil, fmt.Errorf("engine: pages need a chapter id")
	}
	var out struct {
		FetchChapterPages struct {
			Pages []string `json:"pages"`
		} `json:"fetchChapterPages"`
	}
	if err := c.do(ctx, pagesMutation, map[string]any{"id": chapterID}, &out); err != nil {
		return nil, err
	}
	raw := out.FetchChapterPages.Pages
	if len(raw) == 0 {
		return nil, fmt.Errorf("engine: chapter %d has no pages", chapterID)
	}
	list := make([]Page, 0, len(raw))
	for i, p := range raw {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		ref, err := url.Parse(p)
		if err != nil {
			return nil, fmt.Errorf("engine: page %d has a bad URL", i)
		}
		if !ref.IsAbs() {
			ref = c.Base.ResolveReference(ref)
		}
		if ref.Scheme != "http" && ref.Scheme != "https" {
			return nil, fmt.Errorf("engine: page %d is not an http URL", i)
		}
		if ref.Host == "" {
			return nil, fmt.Errorf("engine: page %d has no host", i)
		}
		list = append(list, Page{Index: i, URL: ref.String()})
	}
	if len(list) == 0 {
		return nil, fmt.Errorf("engine: chapter %d has no usable pages", chapterID)
	}
	return list, nil
}
