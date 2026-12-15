# 41. MangaDex chapters

**Time:** 75 min
**Builds on:** [Lesson 40 ,  MangaDex search](40-mangadex-search.md). You need: the DTO-to-domain rule and the saved-fixture test.

## What you build

![41-mangadex-chapters](../images/41-mangadex-chapters.png)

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

Lesson 40 turned one MangaDex search answer into a list of `Series`. A series page needs a second call: the chapter list for one series ID. The answer has the same outer shape as the search, so you already know how to read it.

The program has five names. `chapterData` and `chapterFeed` copy the JSON field by field. `Chapter` is the shape the rest of the app uses. `convert` is the only function that knows both, so a JSON field name never appears next to an app field name anywhere else. `main` decodes a saved `feed` and prints the two rows and the next offset.

One trap is worth naming before you type. The API sends the chapter number as a string. Turning it into a float looks helpful until `12.5` and `12.50` become one number, or `12.10` becomes `12.1` and sorts before `12.2`. Keep the string. The reader compares chapters as text today, and a later lesson can parse it once, in one place, when it needs to.

The lab stays offline. It decodes a saved feed, so nothing depends on MangaDex staying up. In the app the same decode lives in `internal/sources/mangadex.go`, in `Chapters`. A wrong decode there shows a series with no chapters at all, and the reader has no way to tell a broken source from an empty one.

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

### Step 1: one call returns one page

The answer says `"limit": 2` and `"offset": 0`. Two chapters came back, and they are the first two of the series. A series with eighty chapters needs forty calls at this size.

The next position is `in.Offset + len(in.Data)`. `len` counts what arrived, not what was requested: the last page is usually short, and `offset + limit` would step past the end. Get that sum wrong and the loop asks for the same page twice, or stops one page early. When the next position reaches `in.Total`, the lab prints `0`, which means "no more pages". Keep that rule in one function. MangaDex ends some lists with a missing cursor and others with an offset past the total, and only one place should know that.

### Step 2: the DTO has an object inside it

`chapterData` holds a field with no name:

```go
Attributes struct {
	Chapter string `json:"chapter"`
	Title   string `json:"title"`
	Pages   int    `json:"pages"`
} `json:"attributes"`
```

This is an anonymous struct: a type written where the field is declared, with no name of its own. Only `chapterData` reads it, so a name would add a line and no meaning. The backtick after the closing brace is the JSON tag for the whole object. Put it on the inner fields only and Go looks for `chapter` at the top level, finds nothing, and fills empty strings. The output would be `chapter  pages=0` twice, and the feed would look valid.

### Step 3: convert reads one direction

`convert` takes a `chapterFeed` and returns `[]Chapter`. It never fills a DTO from a `Chapter`, because the app never sends this data back. One direction is half the code and half the tests.

`make([]Chapter, 0, len(in.Data))` reserves room for the whole page. The length stays zero, so the first `append` writes into the first slot. Leave the capacity out and the slice grows two or three times, copying every row each time. `convert` returns no error because nothing in it can fail: the bytes were decoded before it ran. Wrapping it in an error return would force every caller to check a failure that cannot happen.

### Step 4: the empty list is a real answer

A series with no chapters decodes to an empty `Data` slice. The loop body never runs, `out` stays empty, and the next position is `offset + 0`. The function does not return an error.

That is the correct shape. "No chapters" is a fact about the series, not a failure of the call. If the code returned an error for an empty page, the series screen would show a red message where it should show the chapter list, empty, with the series title and cover still on screen. The reader would think the source was broken. It breaks when this part is missing in MangaDex chapters, so the check exists for a reason. ### Step 5: a chapter can report zero pages

`pages` is `0` for a chapter that is not uploaded yet, and for a chapter whose pages are listed under a different endpoint. Keep the zero. Show the chapter, and let the click fail with a clear message. Hiding zero-page chapters makes the list disagree with the source: the reader sees chapter 40, chapter 42, and no explanation for the gap.

The page URLs come later, in `Pages`. When they do, the number is padded with `%03d`, so page 7 is `007.jpg`. Without the padding, a plain sort of the URL strings puts `10.jpg` before `2.jpg` and the reader shows pages out of order.

## Your turn

Stay offline. The URLs below are text the app builds, not requests.

1. Add `Pages(ctx context.Context, ch domain.Chapter) ([]domain.PageRef, error)`
   to `MangaDex` in `internal/sources/mangadex.go`. Loop from page 1 to
   `ch.PageCount` and build one reference per page.
   **Check:** a chapter with `PageCount: 3` returns three references and no error.
2. Build each URL as `https://uploads.example/<chapterID>/<page>.jpg`. This is a placeholder address: it proves the shape and cannot load a real page. Book 7's engine supplies real page lists. Pad the page number to three digits with `fmt.Sprintf` and `%03d`.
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

[Lesson 42 ,  Comick and the registry](42-comick-registry.md)
