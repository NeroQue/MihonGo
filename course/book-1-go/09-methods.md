# 9. Methods

**Time:** 30 minutes.
**Builds on:** [Lesson 8 ,  Structs](08-structs.md). You need: the `Chapter` struct with `Number`, `Title` and `Pages`, the slice of three chapters, and the `for` loop that prints them.

## What you build

![09-methods](../images/09-methods.png)

Lesson 8 ended with `fmt.Printf("Chapter %d: %s (%d pages)\n", ...)` inside the loop in `main`. The type and the way it is printed lived in different places.

One print does not need a method. The reader will print a chapter in the library grid, on the series screen and in the reader. Then the same format string sits in three files, and a change to the label means finding all three.

A **method** is a function that belongs to a type. It has a **receiver**, which is the value it works on. The label code moves onto `Chapter`, and every caller asks the chapter for its text.

The app does this in `internal/ui/card.go`. `Card` holds one series in the grid, and `Card.Lines()` returns the text that card draws. The data and its display stay in one place.

## Type this

A **method** looks like a function with one extra part before the name: `(c Chapter)`. That part is the **receiver**, and it names the value the method works on. Inside the body you read the fields through the receiver, as `c.Title`.

`Label` returns a string, so it changes nothing. `IsLong` returns a bool and answers a question about the same value. At the call site the dot carries the value: `first.Label()`.

The receiver is a copy of the value, so a method cannot change the caller's chapter through it. A change that must stick needs a pointer receiver. This lesson shows you `SetPages` on a pointer so the difference is visible now, and Book 3 uses the same shape on the store.

Replace `main.go` with this program. The struct is the same as Lesson 8. The two new blocks are the methods.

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

## Run this

```bash
cd ~/code/yomu
go run .
```

## See this

```text
Chapter 1: Arrival (20 pages)
Chapter 2: The Long Road (18 pages)
Chapter 3: Home (22 pages)
true
false
```

## How it works

### Step 1: the part before the name

```text
func (c Chapter) Label() string {
```

A function from Lesson 5 began with its parameters: `func label(title string, pages int) string`. A method puts one parameter in brackets before the name and calls it the **receiver**.

`(c Chapter)` says three things. The method belongs to `Chapter`. The value arrives under the name `c`. The method is called with a dot on a chapter.

The name `c` is local to the method, like a parameter. You could call it `ch` or `chapter`. Short names are normal, because the receiver is used on every line.

### Step 2: the body reads the fields

```text
return fmt.Sprintf("Chapter %d: %s (%d pages)", c.Number, c.Title, c.Pages)
```

Inside the method, `c` is the chapter. Field access is the same dot from Lesson 8: `c.Number`, `c.Title`, `c.Pages`.

`fmt.Sprintf` builds a string and returns it instead of printing it. `%d` takes an integer and `%s` takes a string. The order of the values must match the order of the verbs.

A method with no print is easier to test and easier to reuse. The caller decides where the text goes.

### Step 3: the call site has a dot

```text
for _, ch := range chapters {
	fmt.Println(ch.Label())
}
```

`ch.Label()` calls the method on `ch`. Go copies `ch` into `c` and runs the body. The round brackets are empty because `Label` takes no parameters besides the receiver.

`chapters[2].IsLong()` is the same idea on a slice element. Go reads the third chapter, copies it into the receiver and returns a bool.

Call a method on the wrong type and the compiler names both: `c.Label undefined (type string has no field or method Label)`. The dot is checked, so a typo in the method name fails before the program runs.

### Step 4: a method that answers a question

```text
func (c Chapter) IsLong() bool {
	return c.Pages > 20
}
```

`>` means greater than. The result is a `bool`, so the method returns `true` or `false` and prints as such.

A name that starts with `Is`, `Has` or `Can` should return a bool. The reader can then read `if ch.IsLong()` as a sentence. Chapter 3 has 22 pages, so the first print is `true`. Chapter 1 has 20 pages, and 20 is not greater than 20, so the second print is `false`. That `>` against `>=` choice is a real decision: say which side a 20-page chapter belongs to before you write the line.

### Step 5: the receiver is a copy

`c` holds a copy of the chapter. Add `c.Pages = 99` inside `Label` and run the program: the slice still holds 20 pages. The copy is thrown away when the method returns.

Read-only methods want that. Nothing outside can change the data by accident.

A method that must change the original takes a **pointer** receiver:

```text
func (c *Chapter) SetPages(n int) {
	c.Pages = n
}
```

The star means "point at the original chapter, do not copy it". The call looks the same: `ch.SetPages(40)`. Lesson 31 uses a pointer receiver when a store changes a series in place.

That is the whole difference between the two receivers: one reads a copy, one writes the original. Use a pointer only where a change must stick. A reader of the code then sees which methods can change the value.

Use a value receiver on a method that must save a change and the caller keeps the old number. The program still runs, so the missing write fails silently and the old number stays.

### Step 6: why not a plain function

`label(ch)` works too, and for one type it is shorter. A method wins here for three reasons. The call site says what happens: `ch.Label()` reads as a sentence. The compiler refuses `"text".Label()`, so the label cannot be asked of the wrong type. And the code sits in the file that defines the type, where the next reader looks first. For Methods, step Step 6: why not a plain function matters because without it the value is wrong and the program fails. ## Your turn

1. Add a method `PagesLeft(read int) int` on `Chapter`. It returns `c.Pages - read`. **Check:** `go build` prints nothing, and `fmt.Println(chapters[1].PagesLeft(10))` prints `8`.
2. Call the method with a value larger than the page count. The result is negative. **Check:** reading 99 pages of chapter 3 prints `-77` before you fix it.
3. Fix the method so it never returns a number below zero. Use an `if` from Lesson 6. **Check:** reading 99 pages of chapter 3 prints `0`, and reading 10 pages still prints `8`.
4. Add `func (c Chapter) SameTitle(other Chapter) bool`, which returns `c.Title == other.Title`. Print the result for chapter 3 and a new `Chapter{Title: "Home"}`. **Check:** the line prints `true`, and a chapter with another title prints `false`.

## Check your work

- [ ] The three label lines print exactly as they did before the methods existed.
- [ ] `chapters[1].PagesLeft(10)` prints `8` and the 99-page case prints `0`.
- [ ] `SameTitle` takes a `Chapter` parameter and returns a bool.
- [ ] No `fmt.Printf` for a chapter label is left in `main`.

## If it fails

- **`ch.Label undefined (type Chapter has no field or method Label)`:** the receiver names another type, or the method name starts with a lowercase letter and you call it from a package that cannot see it.
- **`c.Number undefined (type Chapter has no field or method Number)`:** the receiver name in the signature and the name in the body differ. Rename one to match.
- **`chapters[1].PagesLeft undefined (type Chapter has no field or method PagesLeft)`:** the method is written as `func PagesLeft(...)` without the receiver brackets, so it is a function, not a method.
- **The label prints `Chapter 0:  (0 pages)`:** you called the method on a zero value, for example `var ch Chapter`, and never filled the fields.
- **`PagesLeft` still returns a negative number:** the clamp compares against the wrong value, or the `if` has no `return` inside it.

## Next

[Lesson 10 ,  Packages](10-packages.md)


## Try it

Change one value in the example and re-run. Notice what changes.
