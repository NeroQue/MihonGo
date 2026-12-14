# 41. MangaDex chapters

**Time:** 75 min
**Builds on:** [Lesson 40 — MangaDex search](40-mangadex-search.md). You need: the DTO-to-domain rule and the saved-fixture test.

## What you build

Lesson 40 turned one MangaDex search answer into a list of `Series`. A series
page needs a second call: the chapter list for one series ID. That answer has
the same outer shape, so you already know how to read it.

A chapter feed is one page of results. The answer carries `limit`, `offset` and
`total`. `offset + len(data)` is where the next page starts. When that number
reaches `total`, there is no next page.

The lab stays offline. It decodes a saved feed and prints the chapters and the
next offset. Nothing depends on the network or on MangaDex staying up. In the
app, the same decode lives in `internal/sources/mangadex.go`, in `Chapters`.

## Type this

Read the JSON first. `data` is a list. Each item has an `id` and an
`attributes` object. The chapter number is a string in the API, because some
chapters are `12.5`. Keep it a string.

The Go side has two shapes. `chapterData` and `chapterFeed` copy the JSON field
by field. `Chapter` is the type the rest of the app uses. `convert` is the only
function that knows both, and it is the only place a JSON field name appears
next to an app field name.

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

Three details in `convert` carry the lesson:

- `make([]Chapter, 0, len(in.Data))` reserves room for the whole page. The
  length is zero, so `append` writes the first item into the first slot.
- The loop copies four fields and drops the rest of `attributes`. A DTO may
  carry more than the app uses. The app decides what matters.
- `convert` returns no error. Nothing in it can fail, because the JSON is
  already decoded by the time it runs.

The next offset is a small rule with a large effect. `offset + len(data)` moves
past the items just read. When it reaches `total`, the lab sets `0`, which means
"no more pages". MangaDex uses a different sign for the end of a list: a missing
`next` cursor in some endpoints, an offset past the total in others. The app
keeps the rule in one function so a change stays local.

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

## How it works

### Step 1: the feed is one page, not the series

The response says `"limit": 2` and `"offset": 0`. Two chapters came back, and
they are the first two. A series with eighty chapters needs forty calls at this
size. The caller asks again while `next` is not zero.

### Step 2: the DTO has an object inside it

`chapterData` contains a field with no name:

```go
Attributes struct {
	Chapter string `json:"chapter"`
	Title   string `json:"title"`
	Pages   int    `json:"pages"`
} `json:"attributes"`
```

This is an anonymous struct. It is a type written where the field is declared,
with no name of its own. That is enough here: only `chapterData` reads it. The
backtick after the closing brace is the JSON tag for the whole object, so Go
looks under `attributes` before it looks for `chapter`.

### Step 3: convert reads one direction only

`convert` takes a `chapterFeed` and returns `[]Chapter`. It never fills a DTO
from a `Chapter`, because the app does not send this data back. One direction
is half the code and half the tests. The app does the same: `Chapters` decodes,
`convert` maps, the UI reads `[]domain.Chapter`.

### Step 4: the empty list is a real answer

A series with no chapters decodes to an empty `Data` slice. The loop body never
runs, `out` stays empty, and `next` is `offset + 0`. The function does not
return an error. "No chapters" is a fact about the series, not a failure of the
call.

### Step 5: a chapter can report zero pages

`pages` is `0` for a chapter that is not uploaded yet. Keep the zero. The
reader shows the chapter and lets a click fail with a clear message. Hiding the
chapter would make the list disagree with the source.

## Your turn

Stay offline. The URLs below are text the app builds, not requests.

1. Add `Pages(ctx context.Context, ch domain.Chapter) ([]domain.PageRef, error)`
   to `MangaDex` in `internal/sources/mangadex.go`. Loop from page 1 to
   `ch.PageCount` and build one reference per page.
   **Check:** a chapter with `PageCount: 3` returns three references and no error.
2. Build each URL as `https://uploads.example/<chapterID>/<page>.jpg`, with the
   page number padded to three digits by `fmt.Sprintf` and `%03d`.
   **Check:** the three URLs end in `001.jpg`, `002.jpg` and `003.jpg`.
3. Set `Index` to the zero-based position of each page, not the URL number.
   **Check:** the first reference has `Index: 0` and the last has
   `Index: len(refs)-1`.
4. Give `Pages` a chapter with `PageCount: 0`. Decide whether that is an empty
   list or an error, write the choice in a comment, and keep it.
   **Check:** the call does not panic and its result matches the comment.
5. Add a table test next to `mangadex_test.go`. Use one three-page chapter and
   one zero-page chapter.
   **Check:** `go test ./internal/sources/` prints `ok` and the two cases carry
   their own names.

## Check your work

- [ ] `Pages` returns references, not image bytes.
- [ ] The page number in the URL starts at 1 and uses three digits.
- [ ] The slice order matches the page order in the chapter.
- [ ] The chapter list makes no image request.

## If it fails

- **Every URL is the same:** the loop uses the chapter ID but not the page
  number. Format both into the string.
- **The first URL ends in `000.jpg`:** the code uses `i`; use `i+1` with `%03d`.
- **`index out of range` when a chapter has no pages:** the loop reads
  `refs[0]` before it checks the length; guard the empty case first.
- **The chapter list is slow:** `Pages` is fetching images. Return URLs and let
  the reader fetch bytes.

## Next

[Lesson 42 — Comick and the registry](42-comick-registry.md)
