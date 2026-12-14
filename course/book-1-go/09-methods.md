# 9. Methods

**Time:** 30 minutes.

A **method** is a function that belongs to a type. It has a **receiver**: the value it works on. `ch.Label()` reads like a sentence, and the label code stays with the chapter.

The app's `Card` methods, such as `Lines`, live in `internal/ui/card.go`.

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

func (c Chapter) Label() string {
	return fmt.Sprintf("Chapter %d: %s (%d pages)", c.Number, c.Title, c.Pages)
}

func (c Chapter) IsLong() bool {
	return c.Pages > 20
}

func main() {
	chapters := []Chapter{
		{Number: 1, Title: "Arrival", Pages: 20},
		{Number: 2, Title: "The Long Road", Pages: 18},
		{Number: 3, Title: "Home", Pages: 22},
	}

	for _, ch := range chapters {
		fmt.Println(ch.Label())
	}
	fmt.Println(chapters[2].IsLong())
	fmt.Println(chapters[0].IsLong())
}
```

Run it:

```bash
go run .
```

You should see:

```text
Chapter 1: Arrival (20 pages)
Chapter 2: The Long Road (18 pages)
Chapter 3: Home (22 pages)
true
false
```

## Why it works

```text
func (c Chapter) Label() string {
```

Compare this with Lesson 5:

```text
func label(title string, pages int) string
```

The method has a **receiver** before the name: `(c Chapter)`. It says: "this method belongs to `Chapter`, and inside the method the value is called `c`."

You call it with a dot: `ch.Label()`. The chapter goes into `c` automatically.

```text
return fmt.Sprintf(..., c.Number, c.Title, c.Pages)
```

Inside the method, `c` is the chapter. You read its fields with dots.

```text
func (c Chapter) IsLong() bool {
	return c.Pages > 20
}
```

`>` means "greater than". The method returns a bool. `IsLong` is a question, so the name starts with `Is` and the result is true or false.

`chapters[2].IsLong()` is true because 22 is greater than 20. `chapters[0]` has 20 pages, so it is false.

## The receiver is a copy

`c` is a **copy** of the chapter. If you change `c.Pages` inside `Label`, the chapter in the slice does not change. That is safe for a read-only method.

When a method must change the original, the receiver becomes a pointer: `func (c *Chapter) SetPages(n int)`. You will use that when the chapter is updated. For now, every method here only reads.

## Why a method and not a function?

A function `label(ch)` also works. The method is better here because the label is behaviour of a chapter. The call site says what it does: `ch.Label()`. The compiler also helps: you cannot call `Label` on a string.

## Your turn

1. Add a method `PagesLeft(read int) int` that returns `c.Pages - read`. **Check:** `go build` succeeds and the method has a `Chapter` receiver.
2. Call it for the second chapter with `read = 10` and print the result. **Check:** the output includes `8`.
3. Add `Read bool` to the struct and a method `IsRead() bool` that returns it. **Check:** a chapter with `Read: true` prints `true`, and an unset chapter prints `false`.

## Check

1. What is a receiver?
2. Where does the chapter value go when you call `ch.Label()`?
3. Why does `Label` not change the chapter?

## Next

[Lesson 10 — Packages](10-packages.md)
