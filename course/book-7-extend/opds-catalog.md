# OPDS catalog source

**Time:** 30 min

This is an extra lesson. It shows how to read a book list from an OPDS feed and turn it into series entries.

## What you build

A small parser that reads an OPDS XML feed and extracts title, author and download links.

## Type this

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

type Entry struct {
	Title   string `xml:"title"`
	Author  struct {
		Name string `xml:"name"`
	} `xml:"author"`
	Links []Link `xml:"link"`
}

type Feed struct {
	Entries []Entry `xml:"entry"`
}

func parse(feed string) Feed {
	var f Feed
	xml.Unmarshal([]byte(feed), &f)
	return f
}

func downloadLink(e Entry) string {
	for _, l := range e.Links {
		if strings.Contains(l.Rel, "acquisition") {
			return l.Href
		}
	}
	return ""
}

func main() {
	feed := `<?xml version="1.0"?>
<feed xmlns="http://www.w3.org/2005/Atom">
  <entry>
    <title>Blue Hour</title>
    <author><name>Mika</name></author>
    <link rel="http://opds-spec.org/acquisition" href="/books/blue-hour.cbz" type="application/x-cbz"/>
  </entry>
  <entry>
    <title>Rain Notes</title>
    <author><name>Sam</name></author>
    <link rel="http://opds-spec.org/acquisition" href="/books/rain-notes.epub" type="application/epub+zip"/>
  </entry>
</feed>`
	f := parse(feed)
	for _, e := range f.Entries {
		fmt.Printf("%s by %s -> %s\n", e.Title, e.Author.Name, downloadLink(e))
	}
}
```

## See this

```
Blue Hour by Mika -> /books/blue-hour.cbz
Rain Notes by Sam -> /books/rain-notes.epub
```

## What you learned

- OPDS is an Atom feed with book entries.
- Each entry has a title, an author and acquisition links.
- The acquisition link is the download URL.
- Parse with encoding/xml, the same way as RSS.
EOF
echo done