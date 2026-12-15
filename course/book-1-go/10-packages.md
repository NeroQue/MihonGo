# 10. Packages

**Time:** 45 minutes.
**Builds on:** [Lesson 9 ,  Methods](09-methods.md). You need: the `Chapter` type with `Label` and `IsLong`, and the loop in `main` that prints three labels.

## What you build

![10-packages](../images/10-packages.png)

One `main.go` holds the type, two methods and the loop. That was fine at ten lines.

Book 2 adds a window with a grid of cards. The window code needs `Chapter` as well. If `Chapter` stays inside `main.go`, the window cannot use it without copying the type.

A **package** is a folder of Go files compiled together under one name. You move `Chapter` and its methods into a folder called `library`, give that folder its own package name, and import it from `main.go`.

The app is split the same way. `cmd/yomu/main.go` starts the program. `internal/library/store.go` holds the library types. The entry point imports the library package. The library package never imports the entry point.

Go calls a package private when its folder is under `internal`. Code outside the module cannot import an `internal` package, which keeps the API small.

## Type this

The same type now lives in a folder called `library`, and that folder has its own package name. Go treats every file in one folder as one package, so the folder name and the package name usually match.

`main.go` imports the folder by module path plus folder: `example.com/yomu/library`. The last part of that path is the name you type before a dot, so the call reads `library.NewChapter(...)`.

Only names that start with a capital letter cross a package border. `Chapter` and `Label` are exported, so `main` can use them. A lowercase name stays inside its package.

Imports point one way. `main` imports `library`, and `library` never imports `main`. A circle between two packages is a compile error, not a warning.

Two files this time, both under `~/code/yomu`. Make the folder first:

```bash
mkdir library
```

Then create `library/library.go`:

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

The import path `example.com/yomu/library` must match your module. Open `go.mod` and read the `module` line. If it says `module example.com/yomu/manga`, your import is `example.com/yomu/manga/library`.

## Run this

```bash
cd ~/code/yomu
go run .
```

## See this

```text
Chapter 1: Arrival (20 pages)
```

## How it works

### Step 1: two package names

`library/library.go` starts with `package library`. `main.go` starts with `package main`.

Every file in a folder uses the same package name, and the name usually matches the folder. The exception is `main`: a package called `main` builds an executable, and only that package may hold `func main`.

Put `package library` in `main.go` by mistake and Go answers `function main is undeclared in the main package`. Put `package main` in a second file inside `library/` and the build fails with `found packages main (extra.go) and library (library.go) in .../library`. Both errors name the file that disagrees.

### Step 2: the import path is module plus folder

The import has two parts. `example.com/yomu` is the module path from `go.mod`. `/library` is the folder inside the module.

The module path does not have to be a real website. It is a name that must be unique, because other people will import your package by it. Lesson 2 ran `go mod init example.com/yomu`, and that line is where the path comes from.

The last part of the path is the default package name, so you write `library.Chapter`. If the folder were `db`, you would write `db.Chapter`.

### Step 3: the capital letter is the door

`Chapter` starts with a capital letter, so `main` can use it. A name that starts with a lowercase letter stays inside its package.

This is the **export** rule. Try it once: rename the type to `chapter` in both files and build. The compiler says `undefined: library.chapter`, because `main` cannot see a lowercase name. Rename it back.

The same rule covers `Label`. A method called `label` would be invisible to `main`, and the error would be `ch.Label undefined (cannot refer to unexported field or method label)`.

Fields follow the rule too. `Number`, `Title` and `Pages` are exported because they are capitalised. A field called `pages` could be read inside the library package and nowhere else.

### Step 4: two packages, one program

```bash
go list ./...
```

```text
example.com/yomu
example.com/yomu/library
```

`./...` means "this folder and every folder below it", the same pattern you used with `go build`. The first line is the `main` package and the second is the library.

```bash
go build ./...
```

A silent build means success. Run `go build ./...` after every move of a file: it compiles all packages, while `go build` alone compiles only the current one.

When a package fails, the error starts with the folder path, as in `library/chapter.go:7:2: undefined: Chapter`. Without the `./...` you would keep building `main` alone, and the broken package would surface only when something imported it.

### Step 5: imports point one way

`main` imports `library`. The arrow points one way, and nothing points back.

A package that imports `main` fails at once: `import "example.com/yomu" is a program, not an importable package`. The entry point is not a library. And when two ordinary packages import each other, Go stops with `import cycle not allowed` and prints the chain that closes the loop. Both errors describe the same design fault: two packages that need each other cannot be compiled in any order.

The direction of the arrow shows the design. The entry point knows about the library. The library knows nothing about the window that draws it. Lesson 39 adds a sources package, and `main` imports both, while neither knows about the other.

## Your turn

1. Add `Series` to `library/library.go` with `Title string` and `Chapters []Chapter`. **Check:** `go build ./...` prints nothing.
2. Add `func (s Series) Count() int` that returns `len(s.Chapters)`. **Check:** `go build ./...` prints nothing and the method name starts with a capital letter.
3. In `main`, build a `library.Series` with two chapters and print its count after the label. **Check:** `go run .` prints the label line, then `2`.
4. Run `go run .` from inside the `library` folder. **Check:** it fails with `package example.com/yomu/library is not a main package`, which shows that only `package main` can start a program.

## Check your work

- [ ] `go list ./...` prints two lines: the module root and the library folder.
- [ ] `go build ./...` is silent, and `go run .` prints the old label line plus the new count.
- [ ] `Chapter` and `Label` both start with a capital letter.
- [ ] `library/library.go` imports only `fmt`.

## If it fails

- **`no required module provides package example.com/yomu/library`:** the import path does not match `go.mod`. Run `go list -m` and copy that line, then add `/library`.
- **`imported and not used: "example.com/yomu/library"`:** the import is there but no name from the package is used. Call `library.Chapter` or remove the import.
- **`undefined: library.chapter`:** the type is lowercase. Give it a capital `C` in the file and at the call site.
- **`found packages main (main.go) and library (library.go)`:** both files are in one folder with different package lines. Move `library.go` into `library/`.
- **`import cycle not allowed`:** `library` imports `main`. Delete that import and pass the values that `library` needs as parameters.

## Next

[Lesson 11 ,  Files](11-files.md)


## Try it

Change one value in the example and re-run. Notice what changes.
