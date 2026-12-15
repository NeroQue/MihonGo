# 14. Interfaces

**Time:** 40 minutes.
**Builds on:** [Lesson 10 ,  Packages](10-packages.md) and [Lesson 13 ,  Tests](13-tests.md). You need: the `library` package with `Chapter` and `Label`, and one passing test.

## What you build

![14-interfaces](../images/14-interfaces.png)

Right now `main` holds a chapter in a variable. The next version loads it from a file. After that it comes from a web server. Each new place needs its own branch in `main`, and every branch needs a test.

An **[interface](../reference/glossary.md#interface)** is a list of methods that a type must have. `main` asks for the list, not for one type. A memory store, a file store and a test store can all answer it. `main` keeps working when the storage changes.

You add `library/store.go` with one interface and one type that answers it. Then you change `main.go` to use the interface and nothing else. The app uses this shape in `internal/downloads/manager.go`: the `PageSource` interface asks for a page count and one page, and a folder, a [CBZ](../reference/glossary.md#cbz) file and a PDF all answer.

## Type this

`Store` promises two things: it can save a chapter and it can load one. A type satisfies `Store` when it has both methods. Go checks this while it compiles, so a missing method is a build error, not a crash at run time.

An interface declares method names and their signatures. It holds no code and no data. `MemoryStore` has the two methods with the right names and the right parameter types, so it fits.

The line `var s Store = &MemoryStore{}` is the whole idea in one place. After it, `main` calls `s.Save` and `s.Load` without knowing which type sits behind the name.

Delete one method from `MemoryStore` and the build fails on that line. The message names the method that is missing. That early report is the value of the interface: the compiler checks the promise before anything runs.

Make `library/store.go`:

```go
package library

type Store interface {
	Save(Chapter) error
	Load() (Chapter, error)
}

type MemoryStore struct {
	chapter Chapter
}

func (m *MemoryStore) Save(ch Chapter) error {
	m.chapter = ch
	return nil
}

func (m *MemoryStore) Load() (Chapter, error) {
	return m.chapter, nil
}

var _ Store = (*MemoryStore)(nil)
```

Replace `main.go` with this:

```go
package main

import (
	"fmt"

	"example.com/yomu/library"
)

func main() {
	var store library.Store = &library.MemoryStore{}

	ch := library.Chapter{Number: 1, Title: "Arrival", Pages: 20}
	if err := store.Save(ch); err != nil {
		fmt.Println("save:", err)
		return
	}

	loaded, err := store.Load()
	if err != nil {
		fmt.Println("load:", err)
		return
	}
	fmt.Println("loaded:", loaded.Label())
}
```

## Run this

```bash
cd ~/code/yomu
go run .
```

## See this

```text
loaded: Chapter 1: Arrival (20 pages)
```

## How it works

### Step 1: the list of methods

```text
type Store interface {
	Save(Chapter) error
	Load() (Chapter, error)
}
```

An interface holds method signatures and no bodies. `Save(Chapter) error` reads as "takes a chapter, returns an error". `Load() (Chapter, error)` reads as "takes nothing, returns a chapter and an error".

The interface describes what a caller needs. It does not describe a struct. Any type with exactly these two methods, in this form, satisfies it. For Interfaces, step Step 1: the list of methods matters because without it the value is wrong and the program fails. ### Step 2: a type that answers

```text
func (m *MemoryStore) Save(ch Chapter) error
```

`MemoryStore` has one field, `chapter`. `Save` writes the argument into that field, so the receiver is a pointer, `*MemoryStore`. A value receiver would copy the struct and change the copy. The store would stay empty and `Load` would return a zero chapter.

`Save` returns `nil` because nothing failed. It still has the `error` return, because the interface says so and a file store will have a real failure to report.

### Step 3: the assignment

```text
var store library.Store = &library.MemoryStore{}
```

Read this from the left. `store` has type `library.Store`, the interface. The value on the right is a pointer to a new `MemoryStore`. The pointer has both methods, so the assignment is allowed.

`&` gives the address of the new value. Without it, the right side would be a `MemoryStore` value, and its `Save` method would work on a copy. The program would print `Chapter 0:  (0 pages)`.

After this line, `main` names only `Store`. A file store can replace `MemoryStore` on that one line and nothing else in `main` changes.

### Step 4: the compile-time check

```text
var _ Store = (*MemoryStore)(nil)
```

`_` is the blank identifier, a name you do not use. This line says: a pointer to `MemoryStore` must satisfy `Store`.

The line produces no code. Its whole job is to make the compiler stop at a clear place when the types drift apart. `nil` is a typed nil pointer here; it is never read.

Delete `Save` from `MemoryStore` and this line stops the build with `*MemoryStore does not implement Store (missing method Save)`. That message names the type and the method, at the line you wrote, before any caller fails.

### Step 5: break the promise

Delete the `Load` method from `store.go` and run `go build ./...`. You should see:

```text
library/store.go:18:15: cannot use (*MemoryStore)(nil) (value of type *MemoryStore) as Store value in variable declaration: *MemoryStore does not implement Store (missing method Load)
```

The error comes from the check line, not from `main`. It names the type, the interface and the missing method. Put `Load` back.

Now change the return type of `Load` to `Chapter` only and build again:

```text
library/store.go:21:15: cannot use (*MemoryStore)(nil) (value of type *MemoryStore) as Store value in variable declaration: *MemoryStore does not implement Store (wrong type for method Load)
		have Load() Chapter
		want Load() (Chapter, error)
```

The compiler compares the full signature, not only the name. Restore `(Chapter, error)`.

### Step 6: keep the list short

`Store` has two methods because `main` needs two. A `Count` or a `Delete` in the interface would force every store to write them now, including the ones that never use them.

Add a method to an interface when a caller needs it. Never because a future caller might. The interface in `internal/downloads/manager.go` follows the same rule: `PageSource` asks for `PageCount` and `Page`, and nothing else.

## Your turn

1. In `library/store.go`, add a second type, `FixedStore`, with the same two methods. `Load` always returns chapter 3, `"Home"`, 22 pages. `Save` does nothing and returns `nil`. Add `var _ Store = (*FixedStore)(nil)` under it. **Check:** `go build ./...` succeeds.
2. In `main.go`, change the one assignment line to `&library.FixedStore{}`. Leave the rest alone. **Check:** `go run .` prints `loaded: Chapter 3: Home (22 pages)`.
3. Import `errors` in `store.go` and make `FixedStore.Save` return `errors.New("save disabled")`. **Check:** `go run .` prints `save: save disabled` and no `loaded:` line. Then restore `nil`.
4. Give `FixedStore` an extra method, `Count() int`, that returns `1`. Do not add `Count` to `Store`. **Check:** `go build ./...` still succeeds, because an interface needs only the methods it lists.

## Check your work

- [ ] `go build ./...` succeeds with `var _ Store = (*MemoryStore)(nil)` in `store.go`.
- [ ] `go run .` prints `loaded: Chapter 1: Arrival (20 pages)`.
- [ ] `main` mentions `MemoryStore` on one line only, the assignment.
- [ ] Removing `Load` produces a build error that names the missing method.

## If it fails

- **`*MemoryStore does not implement Store (missing method Load)`:** the method name or its signature differs. The full line also names the file and the variable; the stable part is this sentence. `Load` takes no arguments and returns `(Chapter, error)`.
- **`wrong type for method Save`:** the parameter is `*Chapter` or `Chapter` by value, but the interface says `Chapter`. Signatures must match exactly.
- **`cannot use library.MemoryStore{} ... (method Load has pointer receiver)`:** the `&` is missing. A pointer receiver belongs to `*MemoryStore`, not to `MemoryStore`.
- **`loaded: Chapter 0:  (0 pages)`:** `Save` changed a copy. Make the receiver a pointer: `func (m *MemoryStore) Save`.
- **`undefined: errors`:** add `import "errors"` to the import block at the top of the file.

## Next

[Lesson 15 ,  Goroutines and channels](15-goroutines-and-channels.md)


## Try it

Change one value in the example and re-run. Notice what changes.
