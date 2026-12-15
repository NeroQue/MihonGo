# 5. Functions

**Time:** 30 minutes.
**Builds on:** [Lesson 4 ,  Variables and types](04-variables-and-types.md). You need: `:=`, `string`, `int` and `fmt.Printf`.

## What you build

![05-functions](../images/05-functions.png)

Lesson 4 ended with one `main` that printed one chapter. A library has many chapters. Every chapter needs the same line of text, so the same print code repeats.

Copy that code ten times and one change becomes ten edits. You will miss a line.

A **function** is a named block of code. You give it values. It does one job. It can hand a value back. Write the job once, then call it wherever you need it.

This lesson adds `label`. It takes a title and a page count, and it returns one line of text. `main` calls `label` twice with different values.

The app's `New` function in `internal/library/store.go` has the same job: it takes no input and returns a ready store.

## Type this

The line `func label(title string, pages int) string` has four parts. The name is `label`. The brackets hold two **parameters**, each with a name and a type. The word after the closing bracket is the **return type**, the kind of value the function hands back to the caller.

Inside the body, `return` ends the function and sends a value out. `fmt.Sprintf` builds that text and returns it without printing. `fmt.Println` does the printing, in `main`.

`main` calls `label` twice with different arguments. On the first call `title` holds `"Arrival"` and on the second it holds `"The Long Road"`. Each call gets its own copy, so the two values never mix.

Read the first line of the program before you type the rest:

`func label(title string, pages int) string`

That line is the **signature**. It states the name (`label`), the two inputs (`title string` and `pages int`) and the result (`string`). A person can call a function from its signature alone. The body is the part between the braces.

Type the program:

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

## Run this

```bash
go run .
```

## See this

```text
Chapter: Arrival (20 pages)
Chapter: The Long Road (18 pages)
```

## How it works

### Step 1: the signature is a promise

```go
func label(title string, pages int) string
```

Read it in four pieces. `func` starts a function. `label` is the name. The brackets hold the **parameters**, which are the values the function needs. The `string` after the closing bracket is the **result type**.

The parameters have names too. Inside the body, `title` and `pages` are variables. They are filled at the moment of the call, not when you write the code.

Leave the result type off and `first := label("Arrival", 20)` stops with `label(...) used as value`. The compiler checks the signature before it reads the body, so a wrong promise is caught at the call.

### Step 2: `return` hands one value back

```go
return fmt.Sprintf("Chapter: %s (%d pages)", title, pages)
```

`return` ends the function at once. The value after it goes back to the caller. Nothing after `return` in that block runs.

Every path through a function with a result must return one. If you delete the `return`, the compiler says `missing return`.

Leave out `return` and the compiler stops with `missing return`. The error points at the closing brace, because that is where the function ends without a value.

### Step 3: `Sprintf` builds text, `Println` prints it

`fmt.Sprintf` works like `fmt.Printf`: it fills `%s` with the title and `%d` with the page count. The difference is the result. `Sprintf` returns a string. `Printf` writes to the screen.

`label` does not print. That is the point. A function that returns text can be printed, saved to a file, or put in a window later. A function that prints can only print.

A function that prints cannot be tested on its own. You can only read what appeared on the screen, so a wrong format inside `label` has to be checked by eye at every call.

### Step 4: the call fills the parameters

```go
first := label("Arrival", 20)
```

Go matches values to parameters by position. `"Arrival"` goes into `title`. `20` goes into `pages`. The order matters: `label(20, "Arrival")` does not compile, because `20` is not a string.

The returned string lands in `first`. The second call runs the same body with `"The Long Road"` and `18`.

Two calls, one body. Change the format inside `label` and both lines change.

### Step 5: `main` is a function too

`main` takes no parameters and returns nothing. Go calls it when the program starts. You have used it since Lesson 3.

`label` is different: nobody calls it for you. Your code has to call it, or it never runs.

A function nobody calls is not an error in Go. The program compiles, prints nothing and exits with no message. When the output is empty, count the calls in `main` before you change the function.

Rename `main` and the program builds as a library. `go run .` then fails with `function main is undeclared in the main package`.

### Step 6: parameters are copies

When you call `label("Arrival", 20)`, the body gets its own `title` and
`pages`. Assigning `title = "Other"` inside the body changes the copy. The
caller's text is untouched.

That is why a function needs a result. A copy that is never returned is work
that is thrown away. Lesson 9 shows how a pointer lets a function change the
caller's value instead of a copy.

### Step 7: name a function after its job

Go function names are short and lower case in this book: `label`, `summary`,
`newChapter`. A capital first letter is for names that other packages may call,
which starts in Lesson 10.

Pick a verb for the name and let the parameters say the rest. `label` is good.
`doLabelForChapterWithPages` says the same thing with more noise. A reader
should be able to guess what the function returns from its signature alone.

A name that hides the job costs every reader a trip to the body. A wrong guess about the result turns into a bug at the call.

## Your turn

1. Add a function called `summary` that takes a title and a page count and returns text like `Arrival is 20 pages long`. **Check:** `go build` prints nothing, and the output shows `Arrival is 20 pages long` once you call it.
2. Call `summary("Arrival", 20)` in `main` and print the result. **Check:** the output has a third line, `Arrival is 20 pages long`.
3. Call `summary("The Long Road", 18)` and print it too. **Check:** the output has a fourth line, `The Long Road is 18 pages long`.
4. Swap two arguments in one call, for example `label(20, "Arrival")`. **Check:** the compiler stops with `cannot use 20 (untyped int constant) as string value`. Put the call back after you see it.

Do not change `label`. You now have two functions with two different jobs.

## Check your work

- [ ] `go run .` prints the two `Chapter:` lines and nothing else.
- [ ] `label` has three parts in its signature: name, parameters, result type.
- [ ] Both calls use the same function and different values.
- [ ] The file is still `main.go` inside `~/code/yomu`.

## If it fails

- **`undefined: label`:** the function is below `main`? Order does not matter in Go, so the real cause is a typo in the name or a function missing from the file.
- **`label declared and not used`:** this error is for variables. A function that is never called is allowed, so look for an unused variable named `label` instead.
- **`missing return`:** the body has no `return`, or the `return` sits inside an `if` that may not run. Return on every path.
- **`too many arguments in call to label`:** the call has more values than the signature has parameters. Count them.
- **The text prints but the numbers are wrong:** the format verbs and the arguments are out of order. `%s` needs a string first, `%d` an integer second.

## Next

[Lesson 6 ,  If and errors](06-if-and-errors.md)


## Try it

Change one value in the example and re-run. Notice what changes.
