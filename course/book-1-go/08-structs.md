# 8. Structs

**Time:** 40 minutes.
**Builds on:** [Lesson 7 ,  Slices and loops](07-slices-and-loops.md). You need: `[]string`, `len`, and a `for ... range` loop.

## What you build

![08-structs](../images/08-structs.png)

Lesson 7 built a list of titles. A title is one fact about a chapter. The reader also needs the chapter number and the page count.

You could keep three slices: one for numbers, one for titles, one for pages. That works until one item is added to two of them and not the third. The lists drift apart and the screen shows the wrong page count.

A **struct** groups named values into one record. A `Chapter` becomes one value that holds its number, its title and its pages. A slice of chapters keeps them together.

The app's `Series` and `Chapter` structs live in `internal/domain/domain.go`. Every screen, store and source passes those two types around.

## Type this

The `type` line creates a new type. It is not a variable and it holds no data. It is a shape that later values follow.

`Chapter` is the name of that shape, and the three lines inside the braces are its **fields**. Each field has a name and a type. The names start with a capital letter so that other packages can read them in Book 3.

A **composite literal** fills the shape: `Chapter{Number: 1, Title: "Arrival", Pages: 20}`. Name every field you set, because an unnamed literal breaks when a field is added later.

The slice holds the records in order, and `range` visits them one at a time. The dot reaches inside a record: `c.Title` reads that field, and `c.Pages` reads the other one.

A record can own a list, and that list belongs to that record alone. In the app, `Series` is the second shape and holds a slice of `Chapter` values. The lab keeps one record type so the fields stay visible; the slice of records arrives in the step where the app's type needs it.

```go
package main

import "fmt"

type Chapter struct {
	Number int
	Title  string
	Pages  int
}

func main() {
	first := Chapter{Number: 1, Title: "Arrival", Pages: 20}
	second := Chapter{Number: 2, Title: "The Long Road", Pages: 18}
	third := Chapter{Number: 3, Title: "Home", Pages: 22}
	chapters := []Chapter{first, second, third}

	fmt.Println(first.Title)
	fmt.Println(chapters[1].Title)

	for _, ch := range chapters {
		fmt.Printf("Chapter %d: %s (%d pages)\n", ch.Number, ch.Title, ch.Pages)
	}
}
```

## Run this

```bash
go run .
```

## See this

```text
Arrival
The Long Road
Chapter 1: Arrival (20 pages)
Chapter 2: The Long Road (18 pages)
Chapter 3: Home (22 pages)
```

## How it works

### Step 1: the type line describes the shape

```go
type Chapter struct {
	Number int
	Title  string
	Pages  int
}
```

`type` declares a new name. `struct` says the new name is a record. Inside the braces are the **fields**: a name and a type for each part of the record.

The field names start with a capital letter. Inside one package that is a style choice. From Lesson 10 it becomes a rule: a capital name is exported, so other packages can read it.

Misspell a field in the literal and the compiler names it: `unknown field Pages in struct literal`. It also catches a missing value when you name the fields, which is why the lesson writes `Chapter{Number: 1, ...}` instead of bare values.

### Step 2: a literal fills the fields by name

```go
first := Chapter{Number: 1, Title: "Arrival", Pages: 20}
```

This makes one `Chapter` value. `Number: 1` sets the field called `Number`. The order of the named fields does not matter, and a missing field gets its zero value.

You can also drop the names and give every value in order:

```go
first := Chapter{1, "Arrival", 20}
```

That is shorter, and it breaks the moment a field is added or reordered. Use the names. The compiler will then tell you when a field you set no longer exists.

### Step 3: a dot reads a field

`first.Title` reads the `Title` field of `first`. `chapters[1].Title` reads the title of the second chapter: the slice gives the value, then the dot takes one field.

A dot cannot create a field. `first.Author` is a compile error, and that is useful: a typo in a field name stops the build instead of printing an empty line. For Structs, step Step 3: a dot reads a field matters because without it the value is wrong and the program fails. ### Step 4: a slice of structs is still one list

```go
chapters := []Chapter{first, second, third}
```

`[]Chapter` means "a slice of `Chapter`". Every item is a whole record. The loop visits one record per pass, so `ch.Number`, `ch.Title` and `ch.Pages` always belong to the same chapter.

Compare that with three slices. There, item 2 of the titles and item 2 of the pages are only related because you remember to keep them in step.

### Step 5: the zero value is a real value

```go
var empty Chapter
fmt.Println(empty.Number, empty.Title == "", empty.Pages)
```

This prints `0 true 0`. Every field gets the zero value for its type: `0` for a number, `""` for a string, `false` for a bool.

The compiler is happy, but an empty chapter is not valid data. A chapter with number `0` cannot be shown. Lesson 6's guards are how you reject it, and the app does that in `internal/domain/domain.go`.

### Step 6: `range` hands you a copy

`ch` is a copy of the current chapter. Changing `ch.Pages` inside the loop changes the copy, not the slice. Printing is safe. Editing needs the index:

```go
for i := range chapters {
	chapters[i].Pages = 30
}
```

Change the copy and the slice keeps the old value, so a page count edited inside `range` is lost without an error. Lesson 9 adds a method that changes a chapter in place, which is when the index form matters.

A change to that copy is thrown away. Set `c.Pages = 99` inside the loop and the slice still holds the old number, which is the bug Lesson 9 fixes with a pointer.

### Step 7: the app's type holds a slice

The app's `Series` has a title and a list of chapters, which the lab does not declare. A field can be a slice of another struct:

```go
type Series struct {
	Title    string
	Chapters []Chapter
}

series := Series{
	Title:    "Blue Hour",
	Chapters: []Chapter{first, second},
}
fmt.Println(series.Title, len(series.Chapters))
```

That prints `Blue Hour 2`. The series holds whole records, so each title and
page count travels with its chapter. The app's `Series` in
`internal/domain/domain.go` has this shape, with an ID and an added date as
well.

Leave `Chapters` out of the literal and the series still exists, with `len` equal to `0`. The window then shows a series with no chapters, and nothing fails or reports the gap.

### Step 8: one record beats three lists

Three slices need a rule that nobody writes down: item 2 in each list is the
same chapter. One struct makes that rule part of the type. You cannot add a
chapter to the titles and forget the pages, because a chapter is one value.

The cost is size. A struct is bigger than a string, and a copy copies every
field. For a library of a few thousand chapters the cost does not matter.
Correct first, then small.

A copy is the cost that bites. Pass one `Chapter` and every field travels; pass a `[]Chapter` and three words travel. Change a field on the copy and the original keeps the old value, which is the wrong data in two places at once.

## Your turn

1. Add a field called `Read` of type `bool` to `Chapter`. **Check:** `go build` succeeds and the loop still prints three lines.
2. Set `Read: false` on the first chapter and `Read: true` on the third. Print `first.Read` and `third.Read`. **Check:** the output is `false` then `true`.
3. Print the read state inside the loop as a fourth format verb. **Check:** the first printed chapter line ends with `false` and the third ends with `true`.
4. Build a second slice with two chapters and print its length. **Check:** the new `len` line prints `2`, and the first slice still prints `3`.

The field order in the loop output is your choice, as long as every line has all four values.

## Check your work

- [ ] `Chapter` has four fields after your edit, each with a type.
- [ ] Every literal uses field names, not bare values.
- [ ] The loop prints one line per chapter and no extra blank line.
- [ ] `go vet .` prints nothing.

## If it fails

- **`unknown field Author in struct literal`:** the field name is misspelled or does not exist on the type. Compare with the `type Chapter struct` block.
- **`cannot use 1 (untyped int constant) as string value`:** the literal uses positional values in the wrong order. Switch to named fields.
- **`ch.Pages = 30` seems to do nothing:** `ch` is a copy from `range`. Use the index form, or wait for Lesson 9.
- **The read state prints the wrong way round:** the field is set on the wrong literal. Check which variable each line comes from.
- **The output has an empty line:** one field is unset, so it prints its zero value. Set every field you display.

## Next

[Lesson 9 ,  Methods](09-methods.md)


## Try it

Change one value in the example and re-run. Notice what changes.
