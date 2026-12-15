# 40. MangaDex search

**Time:** 75 min

**Builds on:** [Lesson 39 ,  The Source [interface](../reference/glossary.md#interface)](39-source-interface.md). You need: `Source`, `Page[T]`, and `Series`.

## What you build

![40-mangadex-search](../images/40-mangadex-search.png)

Lesson 39 gave you the shape the search screen holds: one `Source` with a `Search` method. Now a real server has to fit that shape.

MangaDex answers with JSON that has its own names: `data`, `attributes`, `relationships`, and a title that is a map keyed by language. If that JSON reaches the screen, every screen learns MangaDex's names, and a second source brings a second set.

This lesson converts the answer at the edge. `internal/sources/mangadex.go` reads the API shape, then builds the app's `Series`. The screen sees `Series` and nothing else. The lab decodes a saved answer, so it needs no network and no key.

## Type this

A **DTO** (data transfer object) is a struct that matches the JSON on the wire. It is not the app's model. The DTO lives in the source package and never leaves it.

The outer shape is `response`, which holds a list of `item`. Each `item` has `attributes` and a list of `relationship`. Each of those is a small struct with its own tags. `Series` is the app's record, and `convert` builds one `Series` from one `item`.

`json.Unmarshal` fills a struct by matching JSON keys to field names. A tag such as `json:"attributes"` states the key when the field name differs, and it keeps the match exact. A key with no Go field is dropped without an error, and a Go field with no key keeps its zero value. That silence is why the tags must be right: a typo gives an empty field, not a failed decode.

Two details in this response need care:

- `title` is a `titleMap`, an object rather than a string, because MangaDex can send many languages. Pick one language at the edge.
- `relationships` is a list, because an item can name an author, an artist, a cover and more. Walk the list and take what you need.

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

## Run this

```bash
go run main.go
```

## See this

```text
id=m1 title=Blue Hour author=A. Writer status=ongoing
```

## How it works

### Step 1: the answer has its own names

```go
type response struct {
	Data []item `json:"data"`
}
```

The top level holds one key, `data`, and its value is a list. One item in that list is a series. The struct says the same thing in Go types: a `response` holds a slice of `item`.

The DTO names are lowercase because nothing outside this package uses them. A DTO that is exported invites other packages to depend on the API's shape, and then a MangaDex change reaches the whole app.

### Step 2: tags are the contract with the JSON

```go
type titleMap struct {
	En string `json:"en"`
}
```

`En` is the Go name, and `en` is the key in the JSON. The tag connects them. Without the tag, `encoding/json` would look for `En`, `EN` or `en`, because the match ignores case for letters. The tag removes the doubt, and it keeps working when a field name changes in Go.

`json.Unmarshal` is strict about types, not about extra keys. A field in the JSON with no matching Go field is ignored. A Go field with no matching JSON key keeps its zero value. That last rule is why a missing author becomes `""` instead of an error.

### Step 3: the title is a map, so pick a language here

`it.Attributes.Title.En` reads the English entry from the object. MangaDex may send `en`, `ja`, `es` and more in one answer.

The screen only needs one title. Choosing it in `convert` keeps that decision in one place, and a later preference for another language changes one line. Passing `titleMap` to the UI would put a map in every card and a language choice in every screen.

Leave the choice to the card and the title depends on map order. The reader then sees the wrong language on some runs and the right one on others, which is the hardest kind of bug to report.

### Step 4: relationships are a list

```go
for _, rel := range it.Relationships {
	if rel.Type == "author" {
		s.Author = rel.Attributes.Name
	}
}
```

The loop visits every relationship and keeps the one whose `type` is `author`. The comparison is lowercase because the API sends lowercase. `rel.Type == "Author"` never matches, and the author stays empty with no error.

A missing author is not a failure. Some entries have no author relationship, and the series still exists. The zero value `""` carries that fact.

### Step 5: convert is a pure function

`convert` takes a `response` and returns `[]Series`. It reads no file, no clock and no network. The same input gives the same output, every time.

That property is what makes the fixture useful: a saved answer becomes a test that runs in milliseconds, with no key and no rate limit. The real client does the HTTP call from Lesson 37, then hands the bytes to the same `convert`.

Give `convert` a clock, a cache or a global and the fixture stops being enough. The test then passes on your machine and fails on a build server, and the failure points at the test rather than at the change that broke it.

`make([]Series, 0, len(in.Data))` reserves room for the exact number of items. The length stays zero, so `append` still decides what is in the slice, and the capacity saves a few allocations on a 20-item page.

### Step 6: what the app keeps

`Series` here is a small copy of the app's record. The real one in `internal/domain` also carries the source name, the cover URL and the tags. The source fills the fields it knows, and the store adds the rest when the user saves the series.

The rule holds at every layer: the API shape stops at `convert`. Search results, the library and the reader all speak `Series`.

## Your turn

1. Add a second item to the fixture with status `completed` and no author relationship. **Check:** the program prints two lines, and the second line ends with `author= status=completed`.
2. In `convert`, skip an item whose English title is empty. **Check:** a third item with `"en": ""` produces no `Series` line.
3. Print a `skipped` count after the results. **Check:** the count equals the number of empty-title items you added.
4. Add a table test next to `internal/sources/mangadex.go`, with three cases: normal, empty title, empty author. **Check:** the empty title is skipped and counted; the empty author keeps the series.
5. Map the raw `status` to the app's own values, `ongoing`, `completed` and `unknown`, inside `convert`. **Check:** an unknown status string prints `unknown`, and the test fails if it prints the raw value.

## Check your work

- [ ] The completed item still appears.
- [ ] A missing author does not remove the item.
- [ ] An empty English title is skipped and counted.
- [ ] `convert` still returns the app's `Series` shape, with no DTO field in it.

## If it fails

- **`decode: unexpected end of JSON input`:** the fixture lost a closing brace or bracket when it was edited. Count the braces, or run it through `python3 -m json.tool`.
- **`author=` is empty for an item that has an author:** the comparison is `"Author"`. The API sends lowercase `"author"`.
- **`id=m1 title= author= status=`:** every tag is missing or misspelled, so `Unmarshal` matched nothing. Compare each tag with the JSON key character for character.
- **The skip count is always zero:** the counter is incremented after `continue`, which never runs. Increment before it.

## Next

[Lesson 41 ,  MangaDex chapters](41-mangadex-chapters.md)
