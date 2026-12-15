# 12. JSON

**Time:** 45 minutes.
**Builds on:** [Lesson 11 ,  Files](11-files.md). You need: `os.WriteFile`, `os.ReadFile`, and the difference between a string and a `[]byte`.

## What you build

![12-json](../images/12-json.png)

Lesson 11 saved one line of text. To load it back, the program would have to split the line, count the fields and turn `"20"` into a number. That works until a title contains a colon, and then the split breaks.

**JSON** is a text format for structured data. A value has named keys, so nothing depends on the position of a field or on a separator that a title might contain.

Go can turn a struct into JSON and JSON back into a struct. The lab declares `Chapter` with a tag on each field, writes it to `chapter.json`, and reads it back into a second value. The app keeps its boundary in `internal/library/store.go`: the file record type, the runtime type, and the conversion between them.

## Type this

The program declares `Chapter` with three tagged fields, then prints the JSON and reads it back.

A **struct tag** is the text in backticks after a field. `json:"number"` tells the encoder which key to write. Without a tag the key would be the field name `Number`, with a capital letter, and the file would not match the one in Book 3.

Only exported fields travel. A lowercase field stays out of the JSON with no error and no warning, which is a silent way to lose data.

`json.MarshalIndent` returns bytes and an error. You print those bytes with `%s`, because they are text already. `json.Marshal` gives the same value on one line, which is smaller but hard to read.

`json.Unmarshal` needs a pointer, `&loaded`, so that it can write into your variable. Pass the value itself and it fills a copy you never see: the call compiles, returns no error, and leaves your struct empty.

Replace `main.go` with this program:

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

## Run this

```bash
cd ~/code/yomu
go run .
```

## See this

```text
{
  "number": 1,
  "title": "Arrival",
  "pages": 20
}
loaded: Arrival (20 pages)
```

The file `chapter.json` holds the same JSON text. Open it beside the program and compare.

## How it works

### Step 1: the tag names the key

```text
Number int    `json:"number"`
```

The backtick text is a **struct tag**. It is a note to `encoding/json` that says which key this field uses.

Without a tag, the key is the field name: `"Number"`, `"Title"`, `"Pages"`. Capital letters in a file that other programs and humans read look out of place, and every rename of the Go field would change the file format. The tag keeps the file style separate from the Go name.

A typo in the tag is silent. `json:"titel"` writes a key called `titel`, the decoder looks for `title`, and the field loads as empty. Read the file to check a tag, not the Go code.

### Step 2: only exported fields travel

The three fields start with a capital letter, so `encoding/json` can see them. A field called `pages` would be skipped with no error, and the key would be missing from the file.

This is the export rule from Lesson 10, applied inside one package. `encoding/json` lives in another package, and it can only read fields that start with a capital letter.

The tag does not export anything. It only renames a field that is already exported. It breaks when this part is missing in JSON, so the check exists for a reason. ### Step 3: MarshalIndent makes the bytes

```text
data, err := json.MarshalIndent(ch, "", "  ")
```

The three arguments are the value, a prefix for every line (empty), and the indent (two spaces). The result is a `[]byte` of JSON.

`json.Marshal` is the compact version and returns one long line. Use `MarshalIndent` for a file a person may open. Both return an error, because a value can contain something JSON cannot represent, such as a channel.

The order of keys follows the order of the fields in the struct. That is why the output in `## See this` is stable and can be compared by eye.

### Step 4: the file step is Lesson 11 again

```text
if err := os.WriteFile("chapter.json", data, 0o644); err != nil {
```

JSON is text, so the bytes go to disk with the same call as last lesson. The short `if err := ...; err != nil` keeps `err` inside the `if`, which is a common Go style when the error is checked once.

The write can still fail on a read-only folder. The program prints `write:` and stops. For JSON, step Step 4: the file step is Lesson 11 again matters because without it the value is wrong and the program fails. ### Step 5: Unmarshal needs a pointer

```text
var loaded Chapter
if err := json.Unmarshal(raw, &loaded); err != nil {
```

`Unmarshal` reads the bytes and fills a value. It needs the address of `loaded`, which is what `&` gives. Without the `&`, the decoder would fill a copy and `loaded` would stay empty.

The decoder matches keys to fields by the tag, then by name. A key in the file with no matching field is skipped, which is how old files stay readable after a newer version adds a field.

The type must match. `"pages": 20` fills an `int`, and `"pages": "20"` fails with a message that names the field and the two types.

### Step 6: break it on purpose

Open `chapter.json` and delete the last `}`. Run `go run .` again:

```text
decode: unexpected end of JSON input
```

The decoder says what is wrong and the program reports it without crashing. Put the brace back.

Then change `"pages": 20` to `"pages": "twenty"` and run again:

```text
decode: json: cannot unmarshal string into Go struct field Chapter.pages of type int
```

The message names the field, the JSON type and the Go type. Half of all JSON bugs end at this line, so read it instead of guessing.

## Your turn

1. Add `Author string` with the tag `json:"author"`. **Check:** `cat chapter.json` shows the key `author` with an empty value.
2. Set the author to `"A. Writer"` and print `loaded.Author` after the load. **Check:** the last line is `A. Writer`.
3. Add `"pagesRead": 5` to `chapter.json` by hand and run the program. **Check:** the program still prints `loaded: Arrival (20 pages)`, because the decoder skips the unknown key.
4. Save a `[]Chapter` with two chapters instead of one value. **Check:** the file starts with `[` and printing `len(loaded)` shows `2`.

## Check your work

- [ ] `chapter.json` shows lowercase keys only, and every key has a matching tag.
- [ ] The decoded values equal the values you wrote, and the loaded line proves it.
- [ ] `Unmarshal` is given `&loaded`, not `loaded`.
- [ ] Deleting a brace produces a decode error, not a crash.

## If it fails

- **`json: cannot unmarshal string into Go struct field Chapter.pages of type int`:** the file holds `"20"` and the field is an `int`. Fix the file or change the field type, and pick one on purpose.
- **`decode: unexpected end of JSON input`:** the file is cut short. Check the closing braces and run `cat chapter.json`.
- **`decode: invalid character '\'' looking for beginning of object key string`:** a key uses single quotes. JSON needs double quotes for every key and string.
- **Every loaded field is empty:** the address is missing. `json.Unmarshal(raw, loaded)` fails, and `json.Unmarshal(raw, &loaded)` works.
- **A key is absent from the file:** its field starts with a lowercase letter, so the encoder skipped it.

## Next

[Lesson 13 ,  Tests](13-tests.md)


## Try it

Change one value in the example and re-run. Notice what changes.
