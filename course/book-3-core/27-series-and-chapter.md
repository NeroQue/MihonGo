# 27. Series and Chapter

**Time:** 60 min
**Builds on:** [Lesson 26 ,  Map the original and write findings](26-map-and-findings.md). You need: the package map and your audit notes.

## What you build

![27-series-and-chapter](../images/27-series-and-chapter.png)

Your notes from Lesson 26 show one type doing too much. The original stores a series, a chapter and a page list in a single value, so every screen has to know which fields matter today. A type with three jobs is hard to change and easy to misuse. The lab separates them into `Series`, `Chapter` and `PageRef`, plus two ID types from Lesson 28's pattern.

`PageRef` is the small one: it names a page by index and path and never holds the image bytes. Without these types, every screen invents its own record, and the store cannot check one screen's record against another's.

You replace it with three small types. A **series** is the work: one title, one author. A **chapter** is one unit of reading inside that series. A **page reference** says where one page lives. It does not hold the image bytes.

The app file that grows is `internal/domain/domain.go`. The word **domain** means the data the app is about, with no window and no network in it. A package with no window code can be tested from a terminal, which is why the model comes first.

The lab prints four lines from these types. Each line proves one relationship: a series has an author, a chapter belongs to a series, a chapter has pages, and a page has a path.

### Where each package lives

Book 3 moves your practice code into packages under `internal/`. These are all the packages this book touches. Each package starts in the lesson named below, and later lessons only extend it. Create a folder only when its lesson says to; that task names the file, the package line and the lab code to copy.

| Package | It owns | Filled in |
|---|---|---|
| `internal/domain` | The data types: `Series`, `Chapter`, the two IDs and `PageRef`. No window, no disk. | Lesson 27 |
| `internal/app` | The ports (interfaces) and the use cases that call them. | Lesson 29 |
| `internal/library` | The store: the schema, loading, saving and the query methods. | Lessons 30 to 32 |
| `internal/config` | The config and data folders, and the settings file. | Lesson 33 |
| `internal/formats` | Reading a folder or a [CBZ](../reference/glossary.md#cbz) into page references. | Lesson 34 |
| `internal/work` | Background helpers, including the cover cache. | Lesson 35 |
| `internal/ui` | The Fyne screens and the library grid. | Lesson 36 |

Until its lesson arrives, a package does not exist. Your Book 2 app keeps its shell in `main.go`, and `internal/domain` is the first package you make.

## Type this

The lab defines `Series`, `Chapter`, `PageRef` and the two ID types. `Series` holds a title and an author. `Chapter` holds a number and a `SeriesID`. `PageRef` names one page by index and path, never the bytes.

Without these three, each screen keeps its own copy of the record, and the store cannot check one against another.

`SeriesID` and `ChapterID` are separate types, both built on `string`. Go lets you define a new named type on an existing one, and the compiler then refuses to mix them: a `ChapterID` cannot be passed where a `SeriesID` is needed.

`Origin` is a small number with two named values. `iota` is a counter the compiler fills in: it is 0 on the first line of a constant block, 1 on the next, and one more on each line after. Use it with a typed constant, so the zero value means local and the second means remote. A string such as `"local"` would accept any typo. This type cannot.

```go
package main

import (
	"fmt"
	"time"
)

type SeriesID string
type ChapterID string

type Origin int

const (
	OriginLocal Origin = iota
	OriginRemote
)

type Series struct {
	ID      SeriesID
	Title   string
	Author  []string
	Origin  Origin
	AddedAt time.Time
}

type Chapter struct {
	ID        ChapterID
	SeriesID  SeriesID
	Number    string
	Title     string
	PageCount int
}

type PageRef struct {
	Index int
	Path  string
}

func main() {
	s := Series{
		ID:      "local:blue-hour",
		Title:   "Blue Hour",
		Author:  []string{"Mika Sato"},
		Origin:  OriginLocal,
		AddedAt: time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC),
	}
	ch := Chapter{
		ID:        "local:blue-hour#1",
		SeriesID:  s.ID,
		Number:    "1",
		Title:     "Arrival",
		PageCount: 2,
	}
	pages := []PageRef{
		{Index: 0, Path: "001.jpg"},
		{Index: 1, Path: "002.jpg"},
	}

	fmt.Println(s.Title, "by", s.Author[0])
	fmt.Println("chapter", ch.Number+":", ch.Title)
	fmt.Println("pages", len(pages))
	fmt.Println("first page", pages[0].Path)
}
```

## Run this

```bash
go run main.go
```

## See this

```text
Blue Hour by Mika Sato
chapter 1: Arrival
pages 2
first page 001.jpg
```

## How it works

### Step 1: two ID types, not one string

`type SeriesID string` makes a new type. It has the same memory layout as `string` and none of its freedom: a function that wants a `SeriesID` will not accept a plain string, so a title can never arrive where an ID belongs. Lesson 28 fills these IDs from a hash.

Keep the two ID types apart from the start. Write one helper that takes a `string` and returns a `SeriesID` when the bytes are a series ID. A cast in the middle of a screen is the first place a `ChapterID` reaches a series slot, and the compiler cannot help once the cast is there.

### Step 2: `Origin` answers one question

`OriginLocal` and `OriginRemote` say where the series came from. The zero value is local, which is the safe default: a series built without an origin is a folder on this disk, not something fetched from a server.

Order the values once and never insert in the middle. A stored number is the value, so inserting a new origin at the top turns every saved remote series into a local one at the next load, with no error.

### Step 3: a chapter points back to its series

`Chapter.SeriesID` is the link. The `Series` struct does not hold a chapter slice, because two owners of one list drift apart. The series keeps an old copy, the real list changes, and a screen shows a chapter that no longer exists. One owner, one list.

Store the chapters next to the series in one place and ask that place for them by series ID. The chapter carries the ID; the series stays small enough to copy.

### Step 4: `PageRef` is a pointer, not a picture

A page is an image of a few hundred kilobytes. `PageRef` stores an index and a path, so a chapter with 200 pages costs a few kilobytes in memory. The reader loads the page it shows and drops the rest.

Keep the bytes out of the record. A `[]byte` field here costs one copy per screen that touches the chapter, and the copies are what make the window slow on a large library.

### Step 5: the output proves the links

`ch.SeriesID` equals `s.ID`. Change the series ID and forget the chapter, and the lab still prints the old link. That is the bug you will meet in the chapter list later, where a chapter shows under the wrong series. `pages[0].Path` proves the index starts at zero, not one. Print the last path as well: a separator that is wrong for the other system opens here and fails there.

## Your turn

1. Add `Status string` to `Series` and `Language string` to `Chapter`. **Check:** `go run main.go` compiles, and the two new fields start empty.
2. Set `Status: "ongoing"` on the series and `Language: "en"` on the chapter, then print both on one new line. **Check:** the new line ends with `ongoing en`.
3. Start the app's domain package. In `~/code/yomu`, make `internal/domain` and a file `domain.go` with `package domain`. Copy the whole type block from your lab file, including `Origin` and its constants, and add the two fields. Leaving `Origin` out stops at `undefined: Origin`; keep the lab file for task 5. The file holds data types only: no `main`, no widget and no disk call. **Check:** `cd ~/code/yomu && go test ./internal/domain` compiles and passes; with no test file it prints `?   .../internal/domain   [no test files]` and exits 0.
4. Keep pages out of `Series`. **Check:** the `Series` struct has no `Pages` field.
5. Add a second author to the lab series and print the count. **Check:** the count line prints `2`, and the first line still prints only the first author.

## Check your work

- [ ] The lab prints the status and language on one line.
- [ ] The new fields are exported, with a capital first letter.
- [ ] The app domain package compiles with the new fields.
- [ ] `Series` still has no page list.

## If it fails

- **`unknown field Status`:** add the field to the `Series` struct, not to `main`.
- **The new line prints two empty strings:** set the values in the struct literals before printing.
- **`duplicate field`:** a field with that name already exists. Remove the old one. Go does not allow two fields with one name.
- **`cannot use s.ID (SeriesID) as ChapterID`:** the two ID types are separate on purpose. Convert with `ChapterID(s.ID)` only when you mean it.
- **You added `Pages []string` to `Series`:** remove it. A series holds chapters, and pages belong to one chapter.

## Next

[Lesson 28 ,  IDs, validation and dates](28-ids-and-validation.md)
