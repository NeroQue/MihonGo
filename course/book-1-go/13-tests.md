# 13. Tests

**Time:** 45 minutes.
**Builds on:** [Lesson 12 ,  JSON](12-json.md). You need: the `library` package with `Chapter` and `Label`, and a program that starts with `go run .`.

## What you build

![13-tests](../images/13-tests.png)

`Chapter.Label` takes three values and returns one string. You check it by running the program and reading the line. That works for one chapter. It stops working when a change touches a value you forgot about: a title with a comma, a chapter with zero pages, a number that arrives as text.

A **test** is a program that calls your code and compares the result with the answer you wrote down. Go runs every test with one command. When a test fails, it prints the function name, the line and both values, so you know what broke before you open the file.

You add `library/library_test.go` beside `library/library.go`. The file stays in your `yomu` folder. Later, in Book 3, the same shape goes into the app as `internal/domain/domain_test.go`.

A test is not extra work you do after the code. It is the answer to "how do I know this still works?" Keep that question while you read, because near the end you break this test on purpose and read the failure.

This lesson has two files. `library/library.go` holds `Chapter` and its `Label` method, which you wrote in Lesson 10. `library/library_test.go` holds `TestChapterLabel`, the new shape. Read both before you type. Without a test, the only way to know `Label` still works is to run the app and read the screen, and a wrong label on a screen nobody opens goes unnoticed.

## Type this

Go only runs a function as a test when three things are true. The file name ends in `_test.go`. The file declares the same package as the code it tests. The function name starts with `Test` and takes one parameter of type `*testing.T`.

The lab uses two names you already wrote: `Chapter`, the struct from Lesson 10, and `Label`, its method. `TestChapterLabel` calls `Label` and compares the answer. Without it, a wrong label reaches the screen and nobody notices.

A test file sits beside the code it tests, uses the same package, and runs with `go test ./...`. The program itself does not change, and the test never ships with the app.

Open `library/library.go` from Lesson 10 and check that it matches this:

```go
package library

import "fmt"

type Chapter struct {
	Number int
	Title  string
	Pages  int
}

func (c Chapter) Label() string {
	return fmt.Sprintf("Chapter %d: %s (%d pages)", c.Number, c.Title, c.Pages)
}
```

The second file is new. Make `library/library_test.go`:

```go
package library

import "testing"

func TestChapterLabel(t *testing.T) {
	ch := Chapter{Number: 1, Title: "Arrival", Pages: 20}
	got := ch.Label()
	want := "Chapter 1: Arrival (20 pages)"
	if got != want {
		t.Errorf("Label() = %q, want %q", got, want)
	}
}
```

## Run this

```bash
cd ~/code/yomu
go test ./library/
```

## See this

```text
ok  	example.com/yomu/library	0.003s
```

The number at the end is how long the test took. It changes on every run, and it is not a speed score. `ok` is the part that matters.

## How it works

### Step 1: the file name

`library_test.go` ends in `_test.go`. The build ignores such files, so a test never ships inside your program. `go test` looks for them and runs the functions inside.

The file sits in the same folder as the code, so both use `package library`. This is why the test can call `Chapter` and `Label` without an import. It is inside the package, not beside it.

### Step 2: the function Go looks for

```text
func TestChapterLabel(t *testing.T) {
```

Go finds this function by its name. `Test` is required. The name after it is yours, and it should say what is checked: `TestChapterLabel` reads as "test the label of a chapter".

`t *testing.T` is the test's handle. Go creates it and passes it in. You never call `TestChapterLabel` yourself.

Write the name in lower case, `testChapterLabel`, and `go test` reports `ok` with no tests run. The capital `T` is the whole switch, and nothing warns you when it is missing.

### Step 3: got and want

```text
got := ch.Label()
want := "Chapter 1: Arrival (20 pages)"
```

`got` is what the code returned. `want` is the answer you expect. Use these two names every time. A reader who opens any Go test in the world knows what they mean.

Write `want` by hand from the input. If you build `want` by calling `Label` again, the test compares the function with itself and passes when the function is wrong.

### Step 4: the comparison

```text
if got != want {
	t.Errorf("Label() = %q, want %q", got, want)
}
```

`!=` means "not equal". When the two strings differ, the test records a failure.

`%q` prints a string inside quotes. That matters more than it looks. With `%s`, a missing space at the end of `want` prints as if nothing is wrong. With `%q`, the quotes show the exact bounds: `"Chapter 1: Arrival (20 pages) "`.

`t.Errorf` records the failure and lets the test continue, so one run shows every broken case. `t.Fatalf` records the failure and stops the test at that line. Use `Fatalf` when the next line would crash on a wrong value, such as a nil pointer.

### Step 5: make it fail on purpose

Change the expected string by one character and the test fails on purpose. `go test` prints the file, the line, the value it got and the value it wanted, then exits non-zero.

A test that has never failed has not been checked. Change one character in `want`, from `"Chapter 1: Arrival (20 pages)"` to `"Chapter 1"`. Run `go test ./library/` again. You should see:

```text
--- FAIL: TestChapterLabel (0.00s)
    library_test.go:10: Label() = "Chapter 1: Arrival (20 pages)", want "Chapter 1"
FAIL
FAIL	example.com/yomu/library	0.004s
```

Read it in this order: the test name, the file and line, the real value, the expected value. That is the report you will read a thousand times. Change `want` back and run again. Green.

### Step 6: the whole module

```bash
go test ./...
```

`./...` means this folder and every folder below it. You should see `ok` for `library` and a line with `?` for the root package. `?` means "no test files here", which is not a failure.

Run this from `~/code/yomu`, the folder with `go.mod`. The tests run with the code, so the folder that holds the module is the folder you run commands in.

## Your turn

1. Add a second test, `TestChapterLabelSecondChapter`, for chapter 2, `"Home"`, 22 pages. **Check:** `go test -v ./library/` lists both tests and each line ends in `PASS`.
2. Add a third case with `Pages: 0`. Decide what `Label` should print for an empty chapter and write that answer into `want`. **Check:** the test passes, and if you change `want` by one space, the failure shows both values with `%q`.
3. Break the function instead of the test: in `Label`, change `%d pages` to `%d page`. **Check:** all three tests fail, and each report shows the real text against your expected text, for example `Label() = "Chapter 1: Arrival (20 page)", want "Chapter 1: Arrival (20 pages)"`.
4. Run only one test by name with `go test -v -run SecondChapter ./library/`. **Check:** the output shows `=== RUN` lines for that test only, and the other test does not appear.

## Check your work

- [ ] `go test ./library/` prints `ok` and no `FAIL`.
- [ ] `go test -v ./library/` prints one `--- PASS:` line for each test.
- [ ] A wrong `want` produces a report with the real value and the expected value.
- [ ] `library_test.go` is in the same folder as `library.go` and starts with `package library`.

## If it fails

- **`testing: warning: no tests to run`:** the function name does not start with `Test`, or the file name does not end in `_test.go`. Both must be true.
- **`undefined: Chapter`:** the test file has a different package line. It must say `package library`, matching the folder.
- **`go: cannot find main module`:** you are in the wrong folder. Run `pwd` and `ls`, then `cd ~/code/yomu`.
- **`FAIL` with two identical strings:** `%s` is hiding a trailing space in `want`. Switch the message to `%q` and read the quotes.
- **`Label() = ""`:** the struct literal is missing a field name, so `Number` got the title. Name every field.

## Next

[Lesson 14 ,  Interfaces](14-interfaces.md)


## Try it

Change one value in the example and re-run. Notice what changes.
