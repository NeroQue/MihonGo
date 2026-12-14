# 5. Functions

**Time:** 30 minutes.

A **function** is a named block of code. You give it values, it does a job, and it can give a value back. Functions stop you from writing the same lines again and again.

The app's `New` function in `internal/library/store.go` is another function with inputs and a result.

## Type this

Replace `main.go` with this:

```go
package main

import "fmt"

func label(title string, pages int) string {
	return fmt.Sprintf("Chapter: %s (%d pages)", title, pages)
}

func main() {
	first := label("Arrival", 20)
	second := label("The Long Road", 18)
	fmt.Println(first)
	fmt.Println(second)
}
```

Run it:

```bash
go run .
```

You should see:

```text
Chapter: Arrival (20 pages)
Chapter: The Long Road (18 pages)
```

## Why it works

```text
func label(title string, pages int) string {
```

Read it from left to right:

- `func` starts a function.
- `label` is its name.
- `(title string, pages int)` is the **parameter list**. The function needs two values: text called `title`, and a whole number called `pages`.
- The last `string` is the **return type**. The function gives back text.

```text
	return fmt.Sprintf("Chapter: %s (%d pages)", title, pages)
```

`return` ends the function and sends a value back. `fmt.Sprintf` builds a string and returns it. It does not print. `Println` prints; `Sprintf` formats.

```text
first := label("Arrival", 20)
```

This calls the function. `"Arrival"` goes into `title`, `20` goes into `pages`. The result goes into `first`.

The two calls use the same code but different values. If you need to change the label format, you change one line, not every call.

## A function with no return

`main` is a function too. It takes no parameters and returns nothing. You have used it since Lesson 3.

A function can also return more than one value. You will see that in Lesson 6.

## Your turn

1. Add a function called `summary` that takes a title and a page count and returns text like `Arrival is 20 pages long`. **Check:** `go build` succeeds; the function has two parameters and one string result.
2. Call `summary("Arrival", 20)` in `main` and print the result. **Check:** the output has a third line: `Arrival is 20 pages long`.
3. Call `summary("The Long Road", 18)` and print it too. **Check:** the output has a fourth line: `The Long Road is 18 pages long`.

Do not change `label`. You now have two functions with different jobs.

## Check

1. What is a parameter?
2. What does `return` do?
3. Why use `Sprintf` inside `label` instead of `Println`?

## Next

[Lesson 6 — If and errors](06-if-and-errors.md)
