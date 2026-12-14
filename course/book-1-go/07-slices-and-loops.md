# 7. Slices and loops

**Time:** 40 minutes.

A **slice** is an ordered list of values of one type. A **loop** visits every item in the list. A reader needs both: a chapter list, a page list, a list of search results.

The app's `internal/library/store.go` returns slices of series, chapters and progress.

## Type this

Replace `main.go` with this:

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

Run it:

```bash
go run .
```

You should see:

```text
3
1. Arrival
2. The Long Road
3. Home
[First Light Night Train]
```

## Why it works

```text
chapters := []string{"Arrival", "The Long Road", "Home"}
```

`[]string` is a slice of strings. The values go between braces. The order is the order you type.

`len(chapters)` returns the number of items. Here it is `3`.

```text
for i, title := range chapters {
```

`for ... range` visits each item. On each pass:

- `i` is the **index**: `0` for the first item, `1` for the second, and so on.
- `title` is the value at that index.

`i+1` is printed because people count from 1, but Go counts from 0.

```text
titles := []string{}
titles = append(titles, "First Light")
```

`[]string{}` makes an empty slice. `append` adds one item and returns the new slice. You must assign the result back to the variable. This is a common mistake:

```text
append(titles, "First Light") // wrong: the result is thrown away
```

`fmt.Println(titles)` prints the whole slice in square brackets: `[First Light Night Train]`.

## A range without the index

If you do not need the index, use `_`:

```text
for _, title := range chapters {
	fmt.Println(title)
}
```

`_` is the **blank identifier**. It means "I must put a value here, but I do not want it." Go refuses an unused variable, so `_` is the way to ignore one.

## Your turn

1. Add a fourth chapter called `Afterword` to `chapters`. **Check:** `len(chapters)` prints `4`.
2. Print the last chapter with `chapters[len(chapters)-1]`. **Check:** the output includes `Afterword`.
3. Change the loop to print only the title, without the number. **Check:** the loop prints four titles and no `1.` or `2.` prefix.

The last item is at `len-1` because the first index is `0`.

## Check

1. What is the index of the first item in a slice?
2. What does `append` return?
3. Why does Go need `_` in a range loop?

## Next

[Lesson 8 — Structs](08-structs.md)
