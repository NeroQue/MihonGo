# 4. Variables and types

**Time:** 30 minutes.

A **variable** is a name for a value. A **type** says what kind of value it is. Go checks types before the program runs, so a number cannot hide in a text variable.

The app's `Series` and `Chapter` fields in `internal/domain/domain.go` use these same basic types.

## Type this

Replace `main.go` with this:

```go
package main

import "fmt"

func main() {
	title := "Arrival"
	pages := 20
	read := false
	rating := 8.5

	fmt.Println(title, pages, read, rating)
	fmt.Printf("%s has %d pages\n", title, pages)
	fmt.Printf("read: %t, rating: %.1f\n", read, rating)

	var empty string
	var count int
	var done bool
	fmt.Println(empty == "", count, done)
}
```

Run it:

```bash
go run .
```

You should see:

```text
Arrival 20 false 8.5
Arrival has 20 pages
read: false, rating: 8.5
true 0 false
```

## Why it works

```text
title := "Arrival"
```

`:=` makes a variable and lets Go find its type. The quotes make `"Arrival"` a **string**: text.

```text
pages := 20
read := false
rating := 8.5
```

- `20` has no decimal point, so it is an `int`: a whole number.
- `false` is a `bool`: true or false.
- `8.5` has a decimal point, so it is a `float64`: a decimal number.

`:=` only works inside a function. Outside a function you must use `var`.

```text
fmt.Println(title, pages, read, rating)
```

`Println` prints every value with a space between them.

```text
fmt.Printf("%s has %d pages\n", title, pages)
```

`Printf` prints a format string. The `%` parts are **verbs**. They are replaced by the values after the string, in order.

| Verb | Prints | Example |
|---|---|---|
| `%s` | a string | `Arrival` |
| `%d` | a whole number | `20` |
| `%t` | a bool | `false` |
| `%.1f` | a decimal with one place | `8.5` |
| `\n` | a new line | — |

`Printf` does not add a new line by itself. That is why the format string ends in `\n`.

```text
var empty string
var count int
var done bool
```

`var` declares a variable and states its type. You did not set a value, so each one gets its **zero value**:

- string: `""` (empty text)
- int: `0`
- bool: `false`
- float64: `0`

The last line prints `true 0 false`. `empty == ""` is true because the empty string really is empty.

## Type errors are normal

This experiment is meant to fail. Change the `pages` line for one run:

```text
pages := "twenty"
```

Go will say `cannot use "twenty" (untyped string constant) as int value`. **Check:** the error names `string` and `int`; change the line back to `20`.

## Your turn

1. Add `author := "A. Writer"`. **Check:** the file declares `author` next to the other variables.
2. Print it with `Println`. **Check:** the output includes `A. Writer`.
3. Add a line with `Printf` that prints the title and the author together. **Check:** a new line reads `Arrival by A. Writer`. Use `%s` twice.

## Check

1. What is the type of `42`? What about `42.0`?
2. What is the zero value of an `int`?
3. What does `%d` do?

## Next

[Lesson 5 — Functions](05-functions.md)
