# 41. MangaDex chapters

**Time:** 75 min

**Builds on:** [Lesson 40 — MangaDex search](40-mangadex-search.md). You need: the DTO-to-domain rule and the saved-fixture test.

A chapter feed is a page of results. You ask for one offset, and the feed says whether another page exists. This lab converts a saved feed and computes the next offset, so it runs offline.

## Type this

This is a complete program. It reads a saved chapter feed, prints the chapters, and prints the next offset. In the app, this goes in `internal/sources/mangadex.go`.

```go
package main

import (
	"encoding/json"
	"fmt"
	"strconv"
)

const feed = `{
  "data": [
    {"id": "c1", "attributes": {"chapter": "1", "title": "Arrival", "pages": 3}},
    {"id": "c2", "attributes": {"chapter": "2", "title": "Signal", "pages": 2}}
  ],
  "limit": 2,
  "offset": 0,
  "total": 2
}`

type chapterData struct {
	ID         string `json:"id"`
	Attributes struct {
		Chapter string `json:"chapter"`
		Title   string `json:"title"`
		Pages   int    `json:"pages"`
	} `json:"attributes"`
}

type chapterFeed struct {
	Data   []chapterData `json:"data"`
	Limit  int           `json:"limit"`
	Offset int           `json:"offset"`
	Total  int           `json:"total"`
}

type Chapter struct {
	ID     string
	Number string
	Title  string
	Pages  int
}

func convert(in chapterFeed) []Chapter {
	out := make([]Chapter, 0, len(in.Data))
	for _, d := range in.Data {
		out = append(out, Chapter{
			ID:     d.ID,
			Number: d.Attributes.Chapter,
			Title:  d.Attributes.Title,
			Pages:  d.Attributes.Pages,
		})
	}
	return out
}

func main() {
	var in chapterFeed
	if err := json.Unmarshal([]byte(feed), &in); err != nil {
		fmt.Println("decode:", err)
		return
	}
	chapters := convert(in)
	for _, ch := range chapters {
		fmt.Printf("chapter %s pages=%d\n", ch.Number, ch.Pages)
	}
	next := in.Offset + len(in.Data)
	if next >= in.Total {
		next = 0
	}
	fmt.Println("next=" + strconv.Itoa(next))
}
```

`offset + len(data)` is the next feed offset. When it reaches `total`, use `0` for "no more". The API's `total` is the number of chapters, not the number of pages in this response.

`pages` can be zero for a chapter that is not ready. Keep it as data; the reader decides what to show.

## Run this

```bash
go run main.go
```

## See this

```text
chapter 1 pages=3
chapter 2 pages=2
next=0
```

## Your turn

Stay offline; the URLs are data, not requests.

1. Add a `Pages(ctx, chapter) ([]domain.PageRef, error)` method to the MangaDex source. **Check:** it returns one reference per page count, and the package builds.
2. Build each URL as `https://uploads.example/<chapterID>/<page>.jpg`, starting at `001`. **Check:** a three-page chapter ends in `001.jpg`, `002.jpg` and `003.jpg`.
3. Set each reference `Index` to the zero-based position. **Check:** the first index is `0`, and the last is `len(pages)-1`.
4. Add a test with a three-page chapter and a zero-page chapter. **Check:** the first returns three refs; the second returns an empty list or a clear error.

## Check your work

- [ ] The method returns references, not image bytes.
- [ ] The page number in the URL starts at 1 and uses three digits.
- [ ] The list order matches the page order.
- [ ] The chapter list does not make an image request.

## If it fails

- **Every URL is the same:** the loop uses the chapter ID but not the page number; format both.
- **The first URL ends in `000.jpg`:** the code uses `i`; use `i+1` and `%03d`.
- **The chapter list is slow:** `Pages` is fetching images; return URLs and let the reader fetch bytes.
