# 14. Interfaces

**Time:** 40 minutes.

Your `main` should not care whether a chapter comes from memory, a file or a network. It needs one promise: "I can save a chapter and load one." In Go, that promise is an **interface**.

## Type this: the store

Use `library/library.go` from Lesson 10. It defines `Chapter` and `Label`; the store below uses both. If you skipped Lesson 10, add that file before this one.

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

## Type this: main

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

Run it:

```bash
go run .
```

You should see:

```text
loaded: Chapter 1: Arrival (20 pages)
```

## Why it works

```text
type Store interface {
	Save(Chapter) error
	Load() (Chapter, error)
}
```

An interface is a list of method signatures. It says what a type can do, not what it is. Any type with these two methods satisfies `Store`. There is no `implements` keyword.

```text
func (m *MemoryStore) Save(ch Chapter) error
```

`MemoryStore` has both methods, so it satisfies the interface. The receiver is a **pointer** (`*MemoryStore`) because `Save` changes the store. A value receiver would change a copy.

```text
var store library.Store = &library.MemoryStore{}
```

This line says: "`store` is a `Store`; the real value is a pointer to a `MemoryStore`." The `&` gives the address of the new value. The pointer has the two methods, so the assignment is allowed.

Now `main` only knows `Store`. It does not mention `MemoryStore` after this line. A file store, a network store or a test store can take its place without changing the rest of `main`.

```text
var _ Store = (*MemoryStore)(nil)
```

This is a compile-time check. `_` means "I do not need a name". The line says: a pointer to `MemoryStore` must satisfy `Store`. If you rename a method or change a signature, the compiler stops here with a clear message. The `nil` is never used at runtime; the line only checks types.

## Why the interface is small

`Store` has two methods because `main` needs two things. Do not add `Count`, `Delete` or `List` until a caller needs them. A small interface is easy to implement and easy to replace.

This is the same idea as the `PageSource` interface in `internal/downloads/manager.go` in the reference app. The reader asks for a page count and a page; a folder, a CBZ and a PDF can all answer.

## Your turn

1. Make a second type, `FixedStore`, with the same two methods. `Load` always returns chapter 3, `"Home"`, with 22 pages. `Save` does nothing and returns `nil`. **Check:** `go build ./...` succeeds with `var _ Store = (*FixedStore)(nil)`.
2. Use `&library.FixedStore{}` in `main` instead of `MemoryStore`. **Check:** `go run .` prints `loaded: Chapter 3: Home (22 pages)`.
3. Add `import "errors"` to `store.go`, make `FixedStore.Save` return `errors.New("save disabled")`, run again, then restore it. **Check:** the program prints `save: save disabled` and no `loaded:` line.

You just replaced the storage without touching the caller. That is the interface doing its job.

## Check

1. What is an interface?
2. Why does `MemoryStore` use a pointer receiver?
3. What does `var _ Store = (*MemoryStore)(nil)` check?

## Next

[Lesson 15 — Goroutines and channels](15-goroutines-and-channels.md)
