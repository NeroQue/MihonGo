# 6. If and errors

**Time:** 40 minutes.

A program gets bad input: an empty title, a chapter number of zero, a missing file. A good program does not crash. It returns an **error** and lets the caller decide what to do.

The app's `Validate` methods in `internal/domain/domain.go` return errors in the same way.

## Type this

Replace `main.go` with this:

```go
package main

import (
	"errors"
	"fmt"
)

func newChapter(number int, title string, pages int) (string, error) {
	if number < 1 {
		return "", errors.New("chapter number must be 1 or more")
	}
	if title == "" {
		return "", errors.New("chapter title is empty")
	}
	if pages < 1 {
		return "", errors.New("chapter needs at least one page")
	}
	return fmt.Sprintf("Chapter %d: %s (%d pages)", number, title, pages), nil
}

func main() {
	good, err := newChapter(1, "Arrival", 20)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(good)

	bad, err := newChapter(0, "No Number", 10)
	if err != nil {
		fmt.Println("error:", err)
	} else {
		fmt.Println(bad)
	}
}
```

Run it:

```bash
go run .
```

You should see:

```text
Chapter 1: Arrival (20 pages)
error: chapter number must be 1 or more
```

## Why it works

```text
if number < 1 {
	return "", errors.New("chapter number must be 1 or more")
}
```

`if` runs the block only when the condition is true. `<` means "less than". When the number is bad, the function returns an empty string and an error. The caller never gets a bad label.

`errors.New` makes a simple error with a message. The message starts with a lowercase letter and has no period. That is the Go style.

```text
func newChapter(number int, title string, pages int) (string, error) {
```

The function returns **two values**: a string and an error. This is the normal Go pattern. The error is the last result.

```text
return fmt.Sprintf(...), nil
```

`nil` means "no error". It is the zero value for an error. A good result returns the text and `nil`.

```text
good, err := newChapter(1, "Arrival", 20)
if err != nil {
```

Two variables receive the two results. Always check `err` before you use the other value. If `err` is not `nil`, the first value is not safe to use.

`return` inside `main` stops the program. Here it is correct: there is no label to print.

```text
} else {
	fmt.Println(bad)
}
```

`else` runs when the `if` condition is false. In the bad call, `err` is not `nil`, so the program prints the error and skips `bad`.

### The empty title check

`title == ""` compares the text with the empty string. Two equals signs mean "is equal to". One equals sign assigns a value. Mixing them up is a common error.

## Do not panic

You may see `panic` in other Go code. A panic stops the whole program and prints a stack trace. Do not use it for bad input. An error lets the caller show a message, try another file, or ask the user again.

## Your turn

1. Call `newChapter(2, "", 18)`. **Check:** the output includes `error: chapter title is empty`.
2. Add a check for a number above 999. Return an error that says `chapter number is too large`, then call it with `1000`. **Check:** the output includes `error: chapter number is too large`.
3. Remove both bad calls when you are done. **Check:** the final output has only `Chapter 1: Arrival (20 pages)`.

## Check

1. What does `nil` mean for an error?
2. Why must you check `err` before using the other result?
3. What is the difference between `=` and `==`?

## Next

[Lesson 7 — Slices and loops](07-slices-and-loops.md)
