# 13. Tests

**Time:** 45 minutes.

A **test** is code that checks other code. It calls a function with known input and compares the result with what you expect. Tests run in a second. They catch a change that breaks behaviour.

The app keeps tests beside the code, such as `internal/domain/domain_test.go`.

## Type this: the code

Your `library/library.go` from Lesson 10 has `Chapter` and `Label`. If you changed it, make it match this:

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

## Type this: the test

Make `library/library_test.go`:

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

Run it:

```bash
go test ./library/
```

You should see:

```text
ok  	example.com/yomu/library	0.002s
```

The time changes. `ok` is the important word.

## Why it works

Go finds test files by their name. A test file must:

- end in `_test.go`;
- use the same package as the code it tests (`package library`);
- contain functions that start with `Test` and take one parameter, `t *testing.T`.

```text
func TestChapterLabel(t *testing.T) {
```

`t` is the test tool. Go gives it to the function. You use it to report failures.

```text
got := ch.Label()
want := "Chapter 1: Arrival (20 pages)"
```

`got` is what the code returned. `want` is what you expect. Keep the names; every Go test uses them.

```text
if got != want {
	t.Errorf("Label() = %q, want %q", got, want)
}
```

`!=` means "not equal". When they differ, `t.Errorf` reports a failure and lets the test continue. `%q` puts quotes around a string, so you can see spaces and empty text.

`t.Fatalf` is the stronger version: it reports and stops the test. Use it when the next line cannot run.

## Make it fail on purpose

Change `want` to `"Chapter 1"`. Run `go test ./library/` again. You should see `FAIL` and a message like:

```text
Label() = "Chapter 1: Arrival (20 pages)", want "Chapter 1"
```

Read the message. It shows the real value and the expected value. Change `want` back. Run again. Green.

A test that has never failed is a test you have not checked.

## Test the whole module

```bash
go test ./...
```

The `./...` runs every package below the current folder. You should see `ok` for `library` and `?` for the root package. The `?` means "no test files"; it is not an error.

## Your turn

1. Add a second test, `TestChapterLabelSecondChapter`, for chapter 2. **Check:** `go test -v ./library/` lists that test and it passes.
2. Add a third test with a chapter that has 0 pages. Decide what `Label` should print and check it. **Check:** the test passes with your chosen label, and a wrong `want` shows `got` and `want`.
3. Run `go test -v ./library/`. **Check:** each test name appears once with `PASS`.

## Check

1. What three rules make a file a Go test file?
2. What is the difference between `t.Errorf` and `t.Fatalf`?
3. What does `%q` show that `%s` does not?

## Next

[Lesson 14 — Interfaces](14-interfaces.md)
