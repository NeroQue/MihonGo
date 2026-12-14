# 8. Structs

**Time:** 40 minutes.

A list of titles is not enough. A chapter has a number, a title and a page count. A **struct** groups named values into one record.

The app's `Series` and `Chapter` structs live in `internal/domain/domain.go`.

## Type this

Replace `main.go` with this:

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

Run it:

```bash
go run .
```

You should see:

```text
Arrival
The Long Road
Chapter 1: Arrival (20 pages)
Chapter 2: The Long Road (18 pages)
Chapter 3: Home (22 pages)
```

## Why it works

```text
type Chapter struct {
	Number int
	Title  string
	Pages  int
}
```

`type` declares a new type. `struct` says it is a record. Inside the braces are **fields**: a name and a type.

The field names start with a capital letter. That is not required inside `package main`, but it matters in Lesson 10: a capital name is exported, so another package can read it.

```text
first := Chapter{Number: 1, Title: "Arrival", Pages: 20}
```

This makes a `Chapter` value. `Number: 1` sets the field called `Number`. The field order does not matter when you use the names.

The names are optional, but then you must give every field in order:

```text
first := Chapter{1, "Arrival", 20}
```

That is shorter, but easy to break when you add a field. Use the names.

```text
chapters := []Chapter{first, second, third}
```

A slice can hold structs. `[]Chapter` means "a slice of Chapter values".

```text
first.Title
```

A dot reads a field. `chapters[1].Title` reads the title of the second chapter.

```text
for _, ch := range chapters {
```

`ch` is a copy of the current chapter. Changing `ch` inside the loop does not change the slice. That is fine for printing. Lesson 9 gives the chapter behaviour.

## The zero value

```text
var empty Chapter
fmt.Println(empty.Number, empty.Title == "", empty.Pages)
```

This prints `0 true 0`. Every field gets its zero value. That is useful, but an empty chapter is not valid data for a reader. Lesson 10 and the app book add checks.

## Your turn

1. Add a field called `Read` of type `bool` to `Chapter`. **Check:** `go build` succeeds with the new field.
2. Set `Read: false` on the first chapter and `Read: true` on the third, then print `first.Read` and `third.Read`. **Check:** the output is `false true`.
3. Print each chapter's read state in the loop. **Check:** the first printed line contains `false` and the third contains `true`.

The field order in the loop output is your choice.

## Check

1. What is a field?
2. What does `Chapter{Number: 1, Title: "Arrival", Pages: 20}` make?
3. What is the zero value of a `Chapter`?

## Next

[Lesson 9 — Methods](09-methods.md)
