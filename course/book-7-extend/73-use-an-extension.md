# 73. Search and chapters

**Time:** 75 min
**Builds on:** [Lesson 72 — The repository index](72-repository-index.md), [Lesson 39 — The Source interface](../book-4-sources/39-source-interface.md) and [Lesson 41 — MangaDex chapters](../book-4-sources/41-mangadex-chapters.md). You need: the installed store, the source contract and a chapter list.

Search and chapters are the two calls that turn a catalogue into something a reader can open. The engine speaks GraphQL: the app sends one POST with a `query` text and a `variables` map, and the answer holds `data` or `errors`. A `mutation` is a GraphQL request that may change something on the engine, and each source call is one. [The extension reference](../reference/extensions.md) lists every call and its fields. The engine does the scraping, but the answer is JSON with its own field names, and the app has to decode it. A `Series` here is one search hit with an integer ID, while the app's own series IDs are text, so the source string travels with the hit and the two together name a series.

The failure that hurts most is a silent one: a field name that does not match gives an empty title or an ID of zero, and the card shows a blank row that looks like a network problem. The lab writes a `Client` with a `call` method, then `Search` and `Chapters`, and runs them against a fake engine that answers in the real shapes. `Series` and `Chapter` come back filled, and the program prints one hit and one chapter list.

## What you build

The search screen needs a list of hits, and the series screen needs the chapters of one hit. The engine returns both from mutations, not queries, because each call can touch the network on the source side.

`internal/engine/queries.go` holds the two calls the app uses, and `internal/domain/domain.go` holds the text IDs that the rest of the app already understands. The file you made in Lesson 71 is where `Search` and `Chapters` go. This lesson builds the client shape that makes those two calls possible, with one place for the request and the error.

## Type this

The program starts a small HTTP server, points `Client` at it, and calls the engine twice. `Series` and `Chapter` are the two rows the screens draw. `Client` carries the address and one HTTP client, and it keeps both in one value that the screens share. `call` posts one GraphQL document and fills the reply, so `Search` and `Chapters` only hold their own variables and their own result types.

The fake engine answers `fetchSourceManga` with one hit and `fetchMangaAndChapters` with two chapters, and it inspects the document to choose which reply to send. A real engine returns the same shapes, so the decode code does not change. `main` prints the hit and the chapters, and the count comes from the decoded slice, not from a number in the reply.

```go
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
)

type Series struct {
	ID     int
	Title  string
	Author string
}

type Chapter struct {
	ID     int
	Name   string
	Number float64
	Pages  int
}

type Client struct {
	URL  string
	HTTP *http.Client
}

// call posts one GraphQL document and fills out from the data field.
func (c *Client) call(ctx context.Context, doc string, vars map[string]any, out any) error {
	body, err := json.Marshal(map[string]any{"query": doc, "variables": vars})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.URL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	var reply struct {
		Data   json.RawMessage `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&reply); err != nil {
		return err
	}
	if len(reply.Errors) > 0 {
		return fmt.Errorf("engine: %s", reply.Errors[0].Message)
	}
	return json.Unmarshal(reply.Data, out)
}

const searchDoc = `mutation($source: LongString!, $query: String!, $page: Int!) {
  fetchSourceManga(input: {source: $source, type: SEARCH, page: $page, query: $query}) {
    mangas { id title author }
    hasNextPage
  }
}`

func (c *Client) Search(ctx context.Context, source, query string) ([]Series, error) {
	var out struct {
		FetchSourceManga struct {
			Mangas []struct {
				ID     int    `json:"id"`
				Title  string `json:"title"`
				Author string `json:"author"`
			} `json:"mangas"`
		} `json:"fetchSourceManga"`
	}
	vars := map[string]any{"source": source, "query": query, "page": 1}
	if err := c.call(ctx, searchDoc, vars, &out); err != nil {
		return nil, err
	}
	list := make([]Series, 0, len(out.FetchSourceManga.Mangas))
	for _, m := range out.FetchSourceManga.Mangas {
		if m.ID == 0 || strings.TrimSpace(m.Title) == "" {
			continue
		}
		list = append(list, Series{ID: m.ID, Title: m.Title, Author: m.Author})
	}
	return list, nil
}

const chaptersDoc = `mutation($id: Int!) {
  fetchMangaAndChapters(input: {id: $id, fetchManga: false, fetchChapters: true}) {
    chapters { id name chapterNumber pageCount }
  }
}`

func (c *Client) Chapters(ctx context.Context, mangaID int) ([]Chapter, error) {
	var out struct {
		FetchMangaAndChapters struct {
			Chapters []struct {
				ID     int     `json:"id"`
				Name   string  `json:"name"`
				Number float64 `json:"chapterNumber"`
				Pages  int     `json:"pageCount"`
			} `json:"chapters"`
		} `json:"fetchMangaAndChapters"`
	}
	if err := c.call(ctx, chaptersDoc, map[string]any{"id": mangaID}, &out); err != nil {
		return nil, err
	}
	list := make([]Chapter, 0, len(out.FetchMangaAndChapters.Chapters))
	for _, ch := range out.FetchMangaAndChapters.Chapters {
		list = append(list, Chapter{ID: ch.ID, Name: ch.Name, Number: ch.Number, Pages: ch.Pages})
	}
	return list, nil
}

func main() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Query string `json:"query"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		switch {
		case strings.Contains(req.Query, "fetchSourceManga"):
			fmt.Fprint(w, `{"data":{"fetchSourceManga":{"mangas":[{"id":12,"title":"Blue Hour","author":"A. Writer"}]}}}`)
		default:
			fmt.Fprint(w, `{"data":{"fetchMangaAndChapters":{"chapters":[
				{"id":7,"name":"Arrival","chapterNumber":1,"pageCount":3},
				{"id":8,"name":"Departure","chapterNumber":2,"pageCount":4}]}}}`)
		}
	}))
	defer srv.Close()

	c := &Client{URL: srv.URL, HTTP: srv.Client()}
	ctx := context.Background()
	hits, err := c.Search(ctx, "2499283573021220255", "blue")
	if err != nil {
		fmt.Println("search:", err)
		return
	}
	if len(hits) == 0 {
		fmt.Println("no hits")
		return
	}
	fmt.Printf("hit: %s (id %d)\n", hits[0].Title, hits[0].ID)
	chapters, err := c.Chapters(ctx, hits[0].ID)
	if err != nil {
		fmt.Println("chapters:", err)
		return
	}
	fmt.Printf("chapters: %d\n", len(chapters))
	for _, ch := range chapters {
		fmt.Printf("%s %.0f, %d pages\n", ch.Name, ch.Number, ch.Pages)
	}
}
```

The two calls share `call`, and that is the point: the GraphQL envelope, the `errors` array and the decode live in one place. A source that fails returns a message in `errors` with HTTP 200, so a client that checks only the status code reports success and then reads empty data.

## Run this

```bash
go run main.go
```

## See this

```text
hit: Blue Hour (id 12)
chapters: 2
Arrival 1, 3 pages
Departure 2, 4 pages
```

## How it works

### Step 1: one envelope for every call

`call` marshals `{"query": ..., "variables": ...}` and posts it as JSON. GraphQL has one endpoint and one method, so the app does not build a URL per operation. A client that sends a GET with the document in a query string loses the variables on a long search, and the engine answers with a parse error that points at the URL, not at the code. The app then shows a failed search for every source, and the message names the endpoint while the fault sits in the request builder.

### Step 2: a GraphQL error is an error

The reply has `data` or `errors`, and `len(reply.Errors) > 0` returns the first message. The engine reports a source failure this way with HTTP 200, so a status check alone passes and the decode then fails on an empty `data`. The user sees "no hits" for a source that is down, and the log says nothing.

### Step 3: the hit carries an integer ID

`Series.ID` is `int`, because `fetchSourceManga` returns the engine's manga row number, and `Chapters` needs that same number. The app's own IDs are text with a source prefix, so `internal/domain/domain.go` turns `(source, 12)` into one stable string. Passing the title or the URL to `Chapters` fails at the engine, because the input field is `Int!`. A string that looks numeric, such as the prefixed ID, still fails the type check, so the app converts once and keeps the number.

### Step 4: search page one is a choice

`vars` sets `page: 1`, and the schema requires a page, so the client always sends one. The reply also has `hasNextPage`, which the app reads when the user scrolls. Sending `page: 0` fails the `Int!` range check in some engines, and sending no page fails the request before the source runs. A search that always asks for page one also loses the second page of a large catalogue, so keep the number in one variable and pass it on.

### Step 5: a row without an ID or a title is dropped

The loop in `Search` skips `m.ID == 0` and an empty title. A blank card cannot be opened, and a tap sends ID `0` to `Chapters`. The filter keeps the list tappable, and the count on the screen matches the rows the user can see. A row that survives this check but has no cover still draws, because a card can live without an image.

### Step 6: one field arrives as text

The app's `Chapter` also carries `Uploaded`, the upload time. Suwayomi sends `uploadDate` as a quoted string of digits, while the lab's fake engine sends a number, so a plain `int64` field fails the decode with `json: cannot unmarshal string into ... int64`. A small named type with `UnmarshalJSON` reads the quotes and parses the digits, and the same type accepts a plain number. Keep the field on `Chapter` as `int64`, decode through the helper, and convert once.


## Your turn

The engine's field names are fixed, so a wrong tag is a bug that no test catches until a real source answers.

1. Add `Search` to `internal/engine/queries.go` with the real field names. **Check:** a fixture with `thumbnailUrl` fills the cover, and a fixture without it leaves the field empty.
2. Add `Chapters` with the `fetchMangaAndChapters` document. **Check:** two chapters in the reply produce two rows in order.
3. Return the GraphQL `errors` message as the error. **Check:** an HTTP 200 reply with one error is not treated as success.
4. Skip a hit with ID zero or an empty title. **Check:** a two-hit fixture with one bad row returns one card.

## Check your work

- [ ] One `call` method posts every document.
- [ ] A GraphQL error reaches the caller as an error.
- [ ] The search hit keeps the engine's integer ID.
- [ ] A hit without an ID or a title is not shown.

## If it fails

- **Every title is empty:** the JSON tag is `title`, and the field is nested under `mangas`; check the outer key too.
- **`Chapters` fails with a type error:** the input is `Int!`; send the number, not the prefixed text ID.
- **A failed source looks like no results:** read `errors` before `data`, and return the first message.
- **The chapter order is reversed:** the engine returns the source order; sort in the app if the screen needs another.

## Next

[Lesson 74 — Pages from an extension](74-pages.md)
