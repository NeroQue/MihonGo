# 4. Variables and types

**Time:** 30 minutes.
**Builds on:** [Lesson 3 ,  Your first program](03-first-program.md). You need: `main.go`, `fmt.Println` and `go run .`.

## What you build

![04-variables-and-types](../images/04-variables-and-types.png)

A **variable** is a name for a value. A **type** says what kind of value it is: text, a whole number, a true or false value, a decimal.

Go checks types before the program starts. A number cannot hide inside a text variable, and the compiler says so before anything runs. That check catches a large share of beginner mistakes.

You replace the one-line program with five variables, print them in two ways, and then break one on purpose to read the error. The app you build later keeps the same four types in `internal/domain/domain.go`, where a series has a title, a page count and a read flag.

## Type this

Five names appear here, and each holds one kind of value. The short form `:=` declares a variable and takes its type from the value on the right, so `title := "Arrival"` makes a `string`. The word `var` declares a name before you have something to put in it, and Go fills the zero value for that type.

Two printing styles are in the program. `Println` puts a space between values and a newline at the end. `Printf` uses a **verb**, a letter with a percent sign that says how to print one value: `%s` for text, `%d` for a whole number, `%t` for true or false, and `%.1f` for a decimal with one place.

The last line of output comes from a variable that the program never sets. Find it before you run the program.

Names save work and prevent a class of bug. Without `pages` you would retype `20` at every print, and a change from 20 to 22 would need an edit in each place. One name, one edit.

Replace the contents of `main.go` with this program:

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

## Run this

```bash
cd ~/code/yomu
go run .
```

## See this

```text
Arrival 20 false 8.5
Arrival has 20 pages
read: false, rating: 8.5
true 0 false
```

## How it works

### Step 1: `:=` makes a variable

```go
title := "Arrival"
```

The two characters `:=` mean "make a new variable and let Go work out its type". The name is on the left, the value on the right.

The name is yours to choose. It must start with a letter, may contain digits and the underscore, and may not contain a space.

A name that does not exist fails at compile time: `undefined: titel` names the line and the missing word. That error is cheaper than a wrong number, which compiles and runs.

### Step 2: the four basic types

```go
pages := 20
read := false
rating := 8.5
```

Go reads the value and picks the type from its shape:

| Value | Type | What it holds |
|---|---|---|
| `"Arrival"` | `string` | text |
| `20` | `int` | a whole number, positive or negative |
| `false` | `bool` | `true` or `false`, nothing else |
| `8.5` | `float64` | a number with a decimal point |

`20` and `20.0` are different types. The first is an `int`, the second a `float64`. Go will not mix them without a conversion, because the conversion can lose data.

Each type has a fixed set of values, and Go never guesses which one you meant. Put `20` in quotes and it becomes a string: printing still works, but `pages + 1` fails with `invalid operation: pages + 1 (mismatched types string and int)`. The type is decided once, when the variable is made.

### Step 3: print several values on one line

```go
fmt.Println(title, pages, read, rating)
```

`Println` takes any number of values and prints them with one space between each. It ends with a new line, so the next print starts below.

The output starts with `Arrival 20 false 8.5`. The values keep their order.

Give it a slice and the brackets come along: `[Arrival The Long Road]`. `Println` prints each value in its basic form, so a list shows its raw shape. `Printf`, below, gives you control over that.

### Step 4: `Printf` with verbs

```go
fmt.Printf("%s has %d pages\n", title, pages)
```

`Printf` prints a **format string**. The parts that start with `%` are **verbs**. Each verb takes the next value after the string and prints it in its own way.

| Verb | Prints | Here |
|---|---|---|
| `%s` | a string | `Arrival` |
| `%d` | a whole number | `20` |
| `%t` | a bool | `false` |
| `%.1f` | a decimal with one place | `8.5` |

`Printf` does not add a new line. The `\n` at the end of the string is the new line. Without it, the next output would continue on the same line.

`\n` is an **escape sequence**: two characters in the source that stand for one character in the output.

### Step 5: `var` and the zero value

```go
var empty string
var count int
var done bool
```

`var` declares a variable and states its type. No value is given, so Go fills in the **zero value** for that type:

- `string` gives `""`, the empty string.
- `int` gives `0`.
- `bool` gives `false`.
- `float64` gives `0`.

`:=` cannot do this, because it needs a value to copy the type from. Use `var` when the value arrives later.

The last print shows the result: `true 0 false`. The comparison `empty == ""` is true because an empty string equals an empty string.

### Step 6: read a type error

Types become visible when you break one. Keep `pages := 20` and add this line under it:

```go
pages = "twenty"
```

Go stops before running anything:

```text
./main.go:8:10: cannot use "twenty" (untyped string constant) as int value in assignment
```

The message names the file, the line, the column, the text's real type and the type the name already has. `pages` is an `int` from its `:=` line, and `=` cannot change a type. Only a new name with `:=` can hold a string now. Delete the line you added.

## Your turn

1. Add `author := "A. Writer"` next to the other variables, then run the program. **Check:** the build stops with `declared and not used: author`, because Go rejects a name that nothing reads.
2. Print the author with `Println` in the first print line. **Check:** the first output line now ends with `A. Writer`.
3. Add a `Printf` line that prints the title and the author together. **Check:** a new line reads exactly `Arrival by A. Writer`, and you used `%s` twice.
4. Add `var year int` without a value and print it. **Check:** the new line prints `0`, which is the zero value of an `int`.
5. Add `pages = 20.5` on its own line under `pages := 20`. **Check:** the build fails with `cannot use 20.5 (untyped float constant) as int value`; delete the line.

## Check your work

- [ ] The program prints four lines and the first one still starts with `Arrival 20 false 8.5`.
- [ ] Each `Printf` line ends in `\n`, so nothing runs together.
- [ ] `author` is a `string` and prints inside the title line.
- [ ] You can say the type of `42`, of `42.0` and of `"42"`.

## If it fails

- **`undefined: author`:** the name is spelled differently on the two lines, or the declaration sits outside `main`. Go is case sensitive: `author` and `Author` are two names.
- **`no new variables on left side of :=`:** that name already exists in the same function. Use `=` to give it a new value, or choose another name.
- **`cannot use "twenty" (untyped string constant) as int value`:** the variable is an `int` from an earlier line. Give it a number, or declare a new string variable.
- **`%!d(string=Arrival)` in the output:** the verb and the value do not match. `%d` prints numbers and `%s` prints text. Swap the verb on that line.
- **`declared and not used: count`:** Go rejects unused variables. Print it or delete the line.
- **Output all on one line:** the format string is missing `\n` at the end.

## Next

[Lesson 5 ,  Functions](05-functions.md)


## Try it

Change one value in the example and re-run. Notice what changes.
