# 40. MangaDex search

**Time:** 75 min

**Builds on:** [Lesson 39 — The Source interface](39-source-interface.md). You need: `Source`, `Page[T]`, and `Series`.

MangaDex sends JSON with its own field names. Your app must not learn those names. Convert the API answer to `Series` at the edge.

## Type this

This is a complete program. It decodes a saved MangaDex answer and prints one `Series`. No network is used. In the app, this goes in `internal/sources/mangadex.go`.

```go
package main

import (
	"encoding/json"
	"fmt"
)

const fixture = `{
  "data": [
    {
      "id": "m1",
      "attributes": {
        "title": {"en": "Blue Hour"},
        "status": "ongoing"
      },
      "relationships": [
        {"type": "author", "attributes": {"name": "A. Writer"}}
      ]
    }
  ]
}`

type titleMap struct {
	En string `json:"en"`
}

type attributes struct {
	Title  titleMap `json:"title"`
	Status string   `json:"status"`
}

type relationship struct {
	Type       string `json:"type"`
	Attributes struct {
		Name string `json:"name"`
	} `json:"attributes"`
}

type item struct {
	ID            string         `json:"id"`
	Attributes    attributes     `json:"attributes"`
	Relationships []relationship `json:"relationships"`
}

type response struct {
	Data []item `json:"data"`
}

type Series struct {
	ID     string
	Title  string
	Author string
	Status string
}

func convert(in response) []Series {
	out := make([]Series, 0, len(in.Data))
	for _, it := range in.Data {
		s := Series{
			ID:     it.ID,
			Title:  it.Attributes.Title.En,
			Status: it.Attributes.Status,
		}
		for _, rel := range it.Relationships {
			if rel.Type == "author" {
				s.Author = rel.Attributes.Name
			}
		}
		out = append(out, s)
	}
	return out
}

func main() {
	var in response
	if err := json.Unmarshal([]byte(fixture), &in); err != nil {
		fmt.Println("decode:", err)
		return
	}
	for _, s := range convert(in) {
		fmt.Printf("id=%s title=%s author=%s status=%s\n", s.ID, s.Title, s.Author, s.Status)
	}
}
```

The DTOs are private to the source package. A **DTO** (data transfer object) is a struct that matches the API's JSON; it is not the app's `domain.Series`. The `convert` function does that translation. The `json` tags match the API, and the `Series` type is the app's shape.

`title.en` is a map because MangaDex can return many languages. Choose one language in the source; do not pass the map to the UI.

`relationships` is a list. Walk it and take the `author` entry. A missing author stays empty; it is not an error.

`convert` is a pure function. You can test it with the saved fixture, with no server and no key.

## Run this

```bash
go run main.go
```

## See this

```text
id=m1 title=Blue Hour author=A. Writer status=ongoing
```

## Your turn

Keep the first item as it is so you can compare the output.

1. Add a second fixture item with `completed` status and no author relationship. **Check:** the program prints two lines, and the second author is empty.
2. Change `convert` in `internal/sources/mangadex.go` to skip an item whose English title is empty. **Check:** a third fixture item with `"en": ""` produces no `Series`.
3. Print a `skipped` count next to the converted results. **Check:** the count equals the number of empty-title items you added.
4. Add one test with an empty title and one with an empty author. **Check:** the empty-title case is skipped; the empty-author case is kept.

## Check your work

- [ ] The completed item still appears.
- [ ] A missing author does not remove the item.
- [ ] An empty English title is skipped and counted.
- [ ] The converter still returns the app's `Series` shape.

## If it fails

- **The completed item disappears:** the skip checks the author as well; check only the English title.
- **The skip count is always zero:** increment it before `continue`, not after the loop.
- **The title becomes the ID:** do not use the ID as a fallback here; skip the item and count it.
