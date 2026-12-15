# 7. Slices and loops

**Time:** 40 minutes.
**Builds on:** [Lesson 6 ,  If and errors](06-if-and-errors.md). You need: a function that returns a value, and a loop-free `main` that prints.

## What you build

![07-slices-and-loops](../images/07-slices-and-loops.png)

Until now every value had its own name: `title`, `pages`, `first`. That works for one chapter. A series has fifty.

A **slice** is an ordered list of values of one type. A **loop** visits each item in the list. Together they replace the copy and paste that a list of fifty chapters would need.

This lesson adds three things: a slice of chapter titles, a loop that numbers them, and an empty slice that grows with `append`.

The app's `internal/library/store.go` returns slices of series, chapters and reading progress. Its screens loop over those slices to draw rows.

## Type this

The square brackets come before the type: `[]string` is a slice of strings, `[]int` a slice of numbers.

`len` answers how many items a slice holds, so it is the number you see first in the output. `range` walks the slice from the first item to the last and gives two values on each pass: the index and the item. Indexes start at zero, so the program prints `i+1` to number chapters the way a reader counts them.

`append` adds an item at the end and returns the result. Assign that result back to the same name. Drop the assignment and the new item is gone, often without a warning from the compiler.

The last slice starts empty and grows by two appends. An empty slice is a normal value in Go, not a broken one, and the program still prints it.

```go
package main

import "fmt"

func main() {
	chapters := []string{"Arrival", "The Long Road", "Home"}
	fmt.Println(len(chapters))

	for i, title := range chapters {
		fmt.Printf("%d. %s\n", i+1, title)
	}

	titles := []string{}
	titles = append(titles, "First Light")
	titles = append(titles, "Night Train")
	fmt.Println(titles)
}
```

## Run this

```bash
go run .
```

## See this

```text
3
1. Arrival
2. The Long Road
3. Home
[First Light Night Train]
```

## How it works

### Step 1: a slice keeps the order

```go
chapters := []string{"Arrival", "The Long Road", "Home"}
```

The values sit between braces, separated by commas. The slice keeps them in the order you typed. Ask for the first item and you get `"Arrival"`, not `"Home"`.

A slice is not a struct. It has no field names. Position is the only thing that identifies an item, so order is part of the data.

Ask for `chapters[3]` on a three-item slice and the program stops with `panic: runtime error: index out of range [3] with length 3`. The last valid index is the length minus one, and a loop that counts by hand must stop before `len(chapters)`.

### Step 2: `len` counts the items

```go
fmt.Println(len(chapters))
```

`len` is a built-in function. It returns the number of items, here `3`. You will use it again to test for an empty list: `if len(chapters) == 0`.

Counting from the outside is safer than remembering a number. Add a chapter and `len` follows.

`len` counts what is there, not what you planned. Hard-code `3` and add a fourth chapter, and the loop silently skips it: the program compiles and the output is wrong.

### Step 3: `range` gives two values per pass

```go
for i, title := range chapters {
	fmt.Printf("%d. %s\n", i+1, title)
}
```

`for ... range` visits every item, in order. On each pass it gives two values:

- `i`, the **index**, which is the position of the item;
- `title`, the value at that position.

The loop body runs three times here, once per chapter. When the slice ends, the loop stops by itself. There is no counter to update and no condition to get wrong.

### Step 4: people count from 1, Go counts from 0

The first index is `0`. The second is `1`. That is why the printed number is `i+1`: the reader wants chapter 1, not chapter 0.

Two consequences follow. The last item is at `len(chapters)-1`. And a slice with three items has valid indexes `0`, `1` and `2`. Asking for `chapters[3]` is an error, and Go stops the program with `index out of range [3] with length 3`.

### Step 5: `append` returns a new slice

```go
titles := []string{}
titles = append(titles, "First Light")
```

`[]string{}` makes an empty slice. It is not `nil`, but both have length zero and both can be appended to.

`append` does not change `titles` in place. It returns a slice that includes the new item, and you must store that result. This line throws the result away:

```go
append(titles, "First Light")
```

The compiler does not complain, because the call is legal. The slice stays empty and the bug is silent. Always write `titles = append(titles, ...)`.

### Step 6: the blank identifier throws a value away

Sometimes you want only the title, not the index:

```go
for _, title := range chapters {
	fmt.Println(title)
}
```

`_` is the **blank identifier**. It tells Go "a value arrives here and I do not want it". Go refuses an unused variable, so a plain name would fail to compile. `_` is the one name Go lets you ignore.

Use `_` instead of a name you never read. Write `for i, title := range` and leave `i` unused, and the compiler stops with `declared and not used`.

### Step 7: printing a slice shows its insides

`fmt.Println(titles)` prints `[First Light Night Train]`. The brackets are not part of the data. They are how `Println` shows a slice, with a space between items.

That format is fine for a quick look. A real screen prints one line per item, with `for ... range`.

The brackets come from `Println`, not from the slice, so text you copy from the output keeps them. When you need one item per line, write the loop instead of printing the slice.

### Step 8: an empty slice is a normal state

A search that finds nothing returns an empty slice, not an error. `len` is `0`.
The loop runs zero times and prints nothing.

That silence is a problem on screen. The reader sees a blank panel and cannot
tell whether the app is broken. Check the length and print one line:

```go
if len(chapters) == 0 {
	fmt.Println("No chapters.")
}
```

This is the guard style from Lesson 6, with a slice instead of a single value.

### Step 9: a slice can show a window

`chapters[1:]` starts at index 1 and runs to the end. `chapters[:2]` holds the
first two items. The number before the colon is included. The number after it
is not.

```go
middle := chapters[1:3]
```

`middle` holds items 1 and 2, not item 3. A window does not copy the items. It
points at the same data, so a write through the window changes the original.
Read a window and print it. Leave writes for a later lesson.

## Your turn

1. Add a fourth chapter called `Afterword` to `chapters`. **Check:** `len(chapters)` prints `4`.
2. Print the last chapter with `chapters[len(chapters)-1]`. **Check:** the output includes `Afterword`.
3. Change the loop to print only the title, with no number. **Check:** the loop prints four titles and no `1.` or `2.` prefix.
4. Print `len(titles)` after the two `append` calls. **Check:** the output includes `2` above the bracketed list.
5. Ask for `chapters[4]` once. **Check:** the program stops with `index out of range [4] with length 4`. Remove that line after you see it.

## Check your work

- [ ] `len(chapters)` prints the same number as the items you see.
- [ ] The numbered loop starts at `1`, not `0`.
- [ ] Both `append` calls store their result back in `titles`.
- [ ] Nothing in the file uses a plain index to walk the slice when `range` would do.

## If it fails

- **`index out of range [3] with length 3`:** the index equals the length. The last valid index is `len-1`.
- **`append(titles, "x") (value of type []string) is not used`:** you wrote `append` without assigning it. Use `titles = append(titles, "x")`.
- **`declared and not used: i`:** the loop names the index but never reads it. Replace `i` with `_`.
- **The list prints as one line:** you printed the slice, not the items. Loop over it and print each item.
- **The numbers start at 0:** the format uses `i`, not `i+1`.

## Next

[Lesson 8 ,  Structs](08-structs.md)


## Try it

Change one value in the example and re-run. Notice what changes.
