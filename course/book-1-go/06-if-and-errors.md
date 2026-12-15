# 6. If and errors

**Time:** 40 minutes.
**Builds on:** [Lesson 5 ,  Functions](05-functions.md). You need: a function with parameters and one result, and `fmt.Sprintf`.

## What you build

![06-if-and-errors](../images/06-if-and-errors.png)

Lesson 5 gave you a function that always works. Real input is not so kind. A title can be empty. A chapter can have zero pages. A chapter number can be `0` or `-3`.

A program that crashes on bad input loses the reader's work, so Go gives functions a second result for failure. The type is `error`. The caller decides what to do with it: print a message, ask again, or skip that chapter.

This lesson adds `newChapter`. It checks three rules. It returns either the finished line or an error, never both.

The app's `Validate` methods in `internal/domain/domain.go` return errors in this same way, and the store refuses a chapter that fails them.

## Type this

The result of this function is written as `(string, error)`. Two values, in one pair of brackets. The error comes last. That order is a Go convention, and every library you meet follows it.

`if` runs a block only when a condition is true. Each condition in this program checks one rule before the text is built, so a bad chapter never reaches the code that formats it.

`errors.New` makes a value that carries a message. The message is lowercase and has no full stop, because a caller often wraps it inside a longer sentence.

The caller gets both results and checks `err != nil` first. Swap that order and a failed call hands you an empty string that looks like a real chapter title.

Notice the two signs. `=` puts a value into a name. `==` compares two values and answers true or false. Mixing them up is the most common typo in a beginner's first week.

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

## Run this

```bash
go run .
```

## See this

```text
Chapter 1: Arrival (20 pages)
error: chapter number must be 1 or more
```

## How it works

### Step 1: two results, the error last

```go
func newChapter(number int, title string, pages int) (string, error)
```

The brackets after the parameters list the results. This function returns a string and an error. A caller must receive both: `good, err := newChapter(...)`.

The error is the last result because that is where a Go reader looks first. Put it in any other position and the code still compiles, but other Go code will confuse you. Step Step 1: two results, the error last ### Step 2: check the rules before you build

```go
if number < 1 {
	return "", errors.New("chapter number must be 1 or more")
}
```

`if` runs its block only when the condition is true. `<` means "less than". When the number is bad, the function stops and returns two values: an empty string and an error.

The empty string is the zero value for a string. The caller must ignore it, because the error says the result is not usable.

These early exits are called **guard clauses**. Each rule sits at the top, so a reader can see all the rules in one place. The happy path comes last, with no `else` around it.

### Step 3: `errors.New` and the message style

`errors.New` makes an error that holds one message. Go error messages start with a lowercase letter and have no full stop, because the caller often adds them to another sentence: `error: chapter title is empty`.

The message says what is wrong, not what to do. The caller knows the context. A message like `bad input` is useless. `chapter title is empty` names the field and the problem. Step Step 3: `errors.New` and the message style ### Step 4: `nil` means no error

```go
return fmt.Sprintf("Chapter %d: %s (%d pages)", number, title, pages), nil
```

`nil` means "no value". For an error, `nil` means the call succeeded. A good result returns the text and `nil` together.

If you return `nil` as the string by mistake, the caller gets an empty line and no error. Nothing crashes, and the bug hides. A caller that trusts that empty text prints a wrong chapter line and never learns why. That is why the happy path returns `fmt.Sprintf(...)`, never `""`.

### Step 5: check the error before you use the value

```go
good, err := newChapter(1, "Arrival", 20)
if err != nil {
	fmt.Println("error:", err)
	return
}
fmt.Println(good)
```

`err != nil` means "there is an error". The `!=` operator is "not equal".

The rule is simple: if `err` is not `nil`, the other result is not safe. Do not print it, store it or compare it. Print the error and move on.

`return` inside `main` ends the program. Here that is correct: there is no label to print.

Print `good` before you check `err` and a failed call prints an empty line. The empty line looks like a real result, so the reader ships the bug and finds it on a user's screen.

### Step 6: `else` runs when the `if` does not

```go
bad, err := newChapter(0, "No Number", 10)
if err != nil {
	fmt.Println("error:", err)
} else {
	fmt.Println(bad)
}
```

In the second call the number is `0`, so the first guard fires. `err` is not `nil`. The program prints the error and skips `bad`.

Note the `:=` on the second call. `bad` is a new variable, so `:=` is allowed even though `err` already exists. Go reuses the old `err` and creates the new one. Step Step 6: `else` runs when the `if` does not ### Step 7: `=` and `==` are not the same

`title == ""` asks a question: is the title equal to the empty string? The answer is `true` or `false`.

`title = ""` gives the title a new value. It is a statement, not a question, and it does not belong in an `if`.

Mixing the two is the most common beginner error here. The compiler usually
catches it: `cannot use title = "" as value`. Step Step 7: `=` and `==` are not the same ### Why not `panic`

You will see `panic` in other Go code. A panic stops the whole program and prints a stack trace. It cannot be caught by a caller who wants to try another file.

Bad input is not a crash. It is a normal event. Return an `error` and let the caller decide. Save `panic` for a bug that makes the program unable to continue at all.

## Your turn

1. Call `newChapter(2, "", 18)` in `main` and print the error. **Check:** `error: chapter title is empty` is printed.
2. Call `newChapter(2, "Home", 0)`. **Check:** the terminal prints `error: chapter needs at least one page`.
3. Add a rule after the others: a number above `999` returns `chapter number is too large`. Call it with `1000`. **Check:** the last line printed is `error: chapter number is too large`.
4. Move the good call into its own function so `main` stays short. **Check:** the output is unchanged, and `main` has one call that prints.
5. Remove the bad calls when you are done. **Check:** `go run .` prints only `Chapter 1: Arrival (20 pages)`.

## Check your work

- [ ] The good call prints one line and no error.
- [ ] Each bad call prints `error:` and the message you expect.
- [ ] Every guard returns `""` first and the error second.
- [ ] `main` checks `err` before it prints the other result.

## If it fails

- **`multiple-value newChapter() in single-value context`:** the call uses one variable for two results. Write `text, err := newChapter(...)`.
- **`undefined: errors`:** the import block has no `"errors"` line.
- **The error prints and a label prints too:** the `if err != nil` block has no `return`, so the code below it still runs.
- **`cannot use 0 (untyped int constant) as string value`:** the arguments are in the wrong order. The signature says number, title, pages.
- **An `if` that never fires:** the condition uses `=` where it needs `==`, or it compares against the wrong value.

## Next

[Lesson 7 ,  Slices and loops](07-slices-and-loops.md)


## Try it

Change one value in the example and re-run. Notice what changes.


## What can go wrong

- A wrong value gives a wrong result. Print the value before you use it.
- A missing check hides a bug. Add a test for the edge case.
- A typo stops the build. Read the error message top to bottom.
