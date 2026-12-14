# 10. Packages

**Time:** 45 minutes.

A **package** is a folder of Go files that are compiled together. Your program is growing. `main.go` should not hold every type. You will move the chapter code into a `library` package and import it.

## Make the folder

In `~/code/yomu`:

```bash
mkdir library
```

The app's `cmd/yomu/main.go` imports its packages; `internal/library/store.go` is one of them.

## Type this: the library package

Make `library/library.go`:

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

The first line is `package library`, not `package main`. A folder has one package name, and every file in it must use that name.

## Type this: main

Replace `main.go` with this:

```go
package main

import (
    "fmt"

    "example.com/yomu/library"
)

func main() {
    ch := library.Chapter{Number: 1, Title: "Arrival", Pages: 20}
    fmt.Println(ch.Label())
}
```

If your module in `go.mod` is not `example.com/yomu`, use your own path. The import is **module path + folder name**.

Run it:

```bash
go run .
```

You should see:

```text
Chapter 1: Arrival (20 pages)
```

## Why it works

The **import path** has two parts:

- `example.com/yomu` is the module path from `go.mod`.
- `/library` is the folder inside the module.

So the full path is `example.com/yomu/library`.

In `main`, you write `library.Chapter`. The package name is the folder name. The capital `C` is what lets `main` use the type. If the type were `chapter`, the compiler would say `undefined: library.chapter`. That is the **export** rule: a capital name is public, a lowercase name is private to its package.

The same rule applies to `Label`. The capital `L` makes it callable from `main`.

## Two packages, one program

List them:

```bash
go list ./...
```

You should see:

```text
example.com/yomu
example.com/yomu/library
```

The root package is `main`; it makes the executable. The library package is compiled and linked into it.

Format and build everything:

```bash
gofmt -w .
go build ./...
```

`./...` means "this folder and every folder below it". A silent `go build` means success.

## Why split?

- `main.go` stays small. It wires the program together.
- The `library` package can be tested without a `main` function.
- A future UI package can import `library` without importing `main`.
- Imports show the direction of the code. `main` imports `library`; `library` must not import `main`.

If `library` imports `main`, Go stops with `import cycle not allowed`. That is a design error, not a syntax error.

## Your turn

1. Add a `Series` struct to `library/library.go` with `Title string` and `Chapters []Chapter`. **Check:** `go build ./...` succeeds.
2. Add a method `Count() int` that returns the number of chapters. **Check:** `go build ./...` succeeds and `Count` returns `len(s.Chapters)`.
3. In `main`, make a `library.Series` with two chapters and print its `Count`. **Check:** `go run .` prints `2` after the chapter label.

You now have a package with two types and two methods.

## Check

1. What is the import path of a folder inside a module?
2. Why does `library.Chapter` work but `library.chapter` does not?
3. What does `go list ./...` show?

## Next

[Lesson 11 — Files](11-files.md)
