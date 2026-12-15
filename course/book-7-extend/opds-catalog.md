# 99. OPDS catalog source

**Time:** 60 min
**Builds on:** [Lesson 39 ,  The Source [[interface](../reference/glossary.md#interface)](../reference/glossary.md#interface)](../book-4-sources/39-source-interface.md) and [Lesson 72 ,  Repository index](../book-7-extend/72-repository-index.md). You need: a Source implementation.

An OPDS server publishes a catalog of books as an Atom feed. The reader fetches the feed, lists the books, and downloads the one the user picks. No scraping, no API key: just XML.

## What you build

![opds-catalog](../images/opds-catalog.png)

You build a source that fetches an OPDS feed, parses the entries, and returns a list of series. Each entry becomes a series with a title, an author and a download URL.

The app file is `internal/sources/opds.go`. It defines `OPDSSource` and implements the `Source` interface. Later lessons add a screen that shows the catalog and downloads a book.

Three decisions matter. First, parse with `encoding/xml`, not a third-party library. Second, the acquisition link has a specific relation string; other links are ignored. Third, a feed may be paged, so follow the `next` link when present.

## Type this

Start with the XML types. An entry has a title, an author and a list of links.

```go
package main

import (
	"encoding/xml"
	"fmt"
	"strings"
)

type Link struct {
	Rel  string `xml:"rel,attr"`
	Href string `xml:"href,attr"`
	Type string `xml:"type,attr"`
}

type Author struct {
	Name string `xml:"name"`
}

type Entry struct {
	Title  string `xml:"title"`
	Author Author `xml:"author"`
	Links  []Link `xml:"link"`
}

type Feed struct {
	Entries []Entry `xml:"entry"`
	Links   []Link  `xml:"link"`
}
```

Parsing unmarshals the feed and collects entries.

```go
func parseFeed(data []byte) (Feed, error) {
	var f Feed
	if err := xml.Unmarshal(data, &f); err != nil {
		return Feed{}, err
	}
	return f, nil
}
```

The download URL is the link whose relation contains "acquisition". Other links point at covers or navigation.

```go
func downloadLink(e Entry) string {
	for _, l := range e.Links {
		if strings.Contains(l.Rel, "acquisition") {
			return l.Href
		}
	}
	return ""
}
```

Each entry becomes a series. The title and author come from the entry; the download URL comes from the link.

```go
type Series struct {
	Title  string
	Author string
	URL    string
}

func toSeries(f Feed) []Series {
	out := make([]Series, 0, len(f.Entries))
	for _, e := range f.Entries {
		out = append(out, Series{
			Title:  strings.TrimSpace(e.Title),
			Author: strings.TrimSpace(e.Author.Name),
			URL:    downloadLink(e),
		})
	}
	return out
}
```

The source fetches the feed over HTTP, parses it, and returns the series. A `next` link means more pages; follow it until none remain.

```go
func fetchAll(start string) ([]Series, error) {
	var all []Series
	url := start
	for url != "" {
		data, err := httpGet(url)
		if err != nil {
			return nil, err
		}
		f, err := parseFeed(data)
		if err != nil {
			return nil, err
		}
		all = append(all, toSeries(f)...)
		url = nextPage(f)
	}
	return all, nil
}

func nextPage(f Feed) string {
	for _, l := range f.Links {
		if strings.Contains(l.Rel, "next") {
			return l.Href
		}
	}
	return ""
}
```

## See this

```
Blue Hour by Mika -> /books/blue-hour.cbz
Rain Notes by Sam -> /books/rain-notes.epub
```

## What you learned

- OPDS is an Atom feed with book entries.
- Parse with encoding/xml, no third-party library.
- The acquisition link carries the download URL.
- Other links are covers or navigation.
- Follow the next link for paged feeds.

## Your task

Create `internal/sources/opds.go` with `OPDSSource` implementing `Source`. Implement fetch, parse and conversion. Write tests for: parse entry, download link, empty feed, missing acquisition link, next link. Run `go test ./internal/sources/`.
EOF
echo done