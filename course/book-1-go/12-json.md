# 12. JSON

**Time:** 45 minutes.

A text file with a label is easy to read but hard to load back into a struct. **JSON** is a text format for data. Go can turn a struct into JSON and JSON back into a struct.

The app's JSON boundary is in `internal/library/store.go`; it converts file records to domain values there.

## Type this

Replace `main.go` with this:

```go
package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Chapter struct {
	Number int    `json:"number"`
	Title  string `json:"title"`
	Pages  int    `json:"pages"`
}

func main() {
	ch := Chapter{Number: 1, Title: "Arrival", Pages: 20}

	data, err := json.MarshalIndent(ch, "", "  ")
	if err != nil {
		fmt.Println("encode:", err)
		return
	}
	if err := os.WriteFile("chapter.json", data, 0o644); err != nil {
		fmt.Println("write:", err)
		return
	}
	fmt.Println(string(data))

	raw, err := os.ReadFile("chapter.json")
	if err != nil {
		fmt.Println("read:", err)
		return
	}

	var loaded Chapter
	if err := json.Unmarshal(raw, &loaded); err != nil {
		fmt.Println("decode:", err)
		return
	}
	fmt.Printf("loaded: %s (%d pages)\n", loaded.Title, loaded.Pages)
}
```

Run it:

```bash
go run .
```

You should see:

```text
{
  "number": 1,
  "title": "Arrival",
  "pages": 20
}
loaded: Arrival (20 pages)
```

The file `chapter.json` holds the same JSON text.

## Why it works

```text
Number int    `json:"number"`
```

The backtick text is a **struct tag**. It tells `encoding/json` the key to use. Without a tag, the key would be `"Number"` with a capital letter. Tags keep the file style separate from the Go field names.

Only **exported** fields (capital letters) go into JSON. A lowercase field is invisible to the `encoding/json` package.

```text
data, err := json.MarshalIndent(ch, "", "  ")
```

`MarshalIndent` turns a value into JSON bytes. The second argument is a prefix (empty). The third is the indent: two spaces. The output is readable by a person.

`Marshal` is the compact version. Use `MarshalIndent` for files a user may open.

```text
json.Unmarshal(raw, &loaded)
```

`Unmarshal` fills a value from bytes. It needs a **pointer** (`&loaded`), because it must change the value you pass. Without the `&`, it would fill a copy and your variable would stay empty.

## Break it on purpose

Change the file by hand. Remove the last `}` from `chapter.json`. Run `go run .` again. You should see:

```text
decode: unexpected end of JSON input
```

The program reports the problem. It does not crash. Put the brace back.

A wrong field type also fails. Change `"pages": 20` to `"pages": "twenty"`. The message names the field and the type. That is the decoder protecting your data.

## Your turn

1. Add an `Author string` field with the tag `json:"author"`. **Check:** `go build` succeeds and the tag is on the field.
2. Set it to `"A. Writer"` and print `ch.Author`. **Check:** the program prints `A. Writer`.
3. Write and load the file again. **Check:** the loaded line still prints `Arrival (20 pages)`.
4. Check that the new key appears in `chapter.json`. **Check:** `cat chapter.json` shows the `author` key and its value.

## Check

1. What does a struct tag do?
2. Why does `Unmarshal` need a pointer?
3. Which fields go into JSON?

## Next

[Lesson 13 — Tests](13-tests.md)
