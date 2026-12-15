# 39. The Source interface

**Time:** 60 min

**Builds on:** [Lesson 29 ,  Ports: Repository and Scanner](../book-3-core/29-ports.md) and [Lesson 27 ,  Series and Chapter](../book-3-core/27-series-and-chapter.md). You need: an [interface](../reference/glossary.md#interface) declared at the consumer, and the `Series` record.

## What you build

![39-source-interface](../images/39-source-interface.png)

Lesson 38 left you with an HTTP client that retries and waits. The app can now fetch a page. The next question is who asks for it.

Three places can give you series: a folder on this machine, MangaDex, and Comick. Each one answers with its own JSON, its own IDs and its own idea of a page. If the search screen knows all three, it needs three branches and a fourth when a new source arrives. Every branch is a place for a bug.

`internal/sources/source.go` declares one small interface. The screen holds that interface and calls one method. This lesson builds the shape with one fake source, so you can see the seam before real JSON arrives.

## Type this

An **interface** is a list of method signatures. It says what a value can do, not what it is. A type satisfies the interface when it has every method with the exact same signature. There is no `implements` keyword in Go.

`Source` has one method in the lab: `Search`. The real app interface has five, and the other four follow the same rule.

The finished app has two sources, so the search screen needs one shape for both. Without `Source`, every screen that searches carries a branch per source, and a third source means editing every screen. `fakeSource` is the second implementation. It proves the interface is real, and it tests the screen with no network.

`Page[T]` is a generic type: one declaration that works for more than one element type. The `[T any]` part is a type parameter. `T` is a placeholder the compiler replaces with a real type, and `any` means the placeholder accepts every type. The caller fills `T` with `Series`, and a chapter list fills the same struct with `Chapter`. One shape serves both lists.

```go
package main

import (
	"context"
	"fmt"
)

type Page[T any] struct {
	Items   []T
	Total   int
	HasNext bool
}

type Series struct {
	ID    string
	Title string
}

type Source interface {
	Search(ctx context.Context, query string, page int) (Page[Series], error)
}

type fakeSource struct{}

func (fakeSource) Search(ctx context.Context, query string, page int) (Page[Series], error) {
	if err := ctx.Err(); err != nil {
		return Page[Series]{}, err
	}
	switch page {
	case 0:
		return Page[Series]{
			Items:   []Series{{ID: "m1", Title: query + " One"}},
			Total:   2,
			HasNext: true,
		}, nil
	case 1:
		return Page[Series]{
			Items:   []Series{{ID: "m2", Title: query + " Two"}},
			Total:   2,
			HasNext: false,
		}, nil
	default:
		return Page[Series]{}, nil
	}
}

func main() {
	var src Source = fakeSource{}
	page := 0
	for {
		p, err := src.Search(context.Background(), "blue", page)
		if err != nil {
			fmt.Println("error:", err)
			return
		}
		fmt.Printf("page %d: %d of %d\n", page, len(p.Items), p.Total)
		for _, s := range p.Items {
			fmt.Println(" ", s.ID, s.Title)
		}
		if !p.HasNext {
			break
		}
		page++
	}
}
```

## Run this

```bash
go run main.go
```

## See this

```text
page 0: 1 of 2
  m1 blue One
page 1: 1 of 2
  m2 blue Two
```

## How it works

### Step 1: one answer shape for every list

```go
type Page[T any] struct {
	Items   []T
	Total   int
	HasNext bool
}
```

A search answer and a chapter answer have the same three parts: some items, a total, and a flag that says another page exists. The items differ. The rest does not.

`Page[Series]` and `Page[Chapter]` are two different concrete types built from one declaration. The compiler checks the element type at each use, so a `Page[Chapter]` cannot be passed where `Page[Series]` is expected. A `Page[any]` would compile everywhere and check nothing.

`Total` is the number of results the source claims, not `len(Items)`. Page 0 holds one item and reports two, because the second item is on page 1.

### Step 2: an interface names methods

```go
type Source interface {
	Search(ctx context.Context, query string, page int) (Page[Series], error)
}
```

Read it as a contract: anything called a `Source` must have a `Search` method that takes these three parameters and returns these two values.

The signature must match exactly. Same parameter types, same order, same results. A method that returns `([]Series, error)` does not satisfy it, even though it looks like the same idea.

Get one parameter type wrong and the error appears at the assignment, not at the method. That is the useful place for it: the message names the method that does not match and stops the build before the screen runs.

### Step 3: a type satisfies the interface by having the method

```go
type fakeSource struct{}

func (fakeSource) Search(ctx context.Context, query string, page int) (Page[Series], error) {
```

`fakeSource` has no fields. The empty braces say so. The receiver has no name because the method reads nothing from the value. `func (fakeSource) Search` and `func (f fakeSource) Search` both work; the second one makes the compiler ask why `f` is unused, so the first is shorter.

Nothing declares that `fakeSource` is a `Source`. The assignment in `main` does the check:

```go
var src Source = fakeSource{}
```

If the method were missing, this line would not compile. The error names the method and the mismatch. That is the whole mechanism.

### Step 4: the context is the first parameter

`ctx context.Context` comes first by convention, before the values the caller supplies. A search can run for seconds. When the user leaves the search screen, the screen cancels the context, and the source stops at the next network read.

`fakeSource` checks `ctx.Err()` at the top. A real source passes the context down to the HTTP client, where Lesson 37's request carries it. A fake that ignores the context cannot test the cancel path.

### Step 5: page and HasNext, not a secret cursor

`page` is an input. The caller asks for page 0, then page 1. The source decides what a page holds: 20 results, 100 chapters, or one item in this lab.

`HasNext` is the answer to "should I ask again?". The caller never guesses a page count from `Total`. A source can return fewer items than `Total` says, and a chapter list can change between two calls. The flag comes from the source that just answered, so it is the only value that knows.

The loop in `main` shows the contract in use: ask, print, stop when `HasNext` is false. Page 2 would return an empty page, and the loop never asks for it. It breaks when this part is missing in The Source interface, so the check exists for a reason. ### Step 6: the caller holds the interface

`main` declares `var src Source`. The variable holds the interface, not the concrete type. Swap `fakeSource{}` for a MangaDex source and this loop does not change.

The app has the same line in the search screen. `internal/sources/source.go` defines the interface with five methods: `Info`, `Search`, `Series`, `Chapters` and `Pages`. The finished app has two implementations, `mangadex.go` from Lesson 40 and `comick.go` from Lesson 42, and a folder source can join them without touching the screen. The interface lives next to those implementations because they are what it describes.

One warning: an interface with one implementation and no second caller is a guess. This one has two real implementations and one screen, which is why it earns its place.

## Your turn

1. Add a `Chapter` type with `ID`, `Number` and `Title`, and add a `Chapters(ctx context.Context, seriesID string, page int) (Page[Chapter], error)` method to `Source`. **Check:** the package builds, and the compiler names any type that is missing the method.
2. Add a loop in `main` that calls `Chapters` and prints each row. Give `fakeSource` two chapters on page 0 and an empty page on page 1, with `HasNext` true then false. **Check:** page 0 prints two chapters, page 1 prints none, and the loop stops after page 1.
3. Add a second fake that returns an error from `Search`, and assign it to `Source` in a test. **Check:** the search loop prints `error:` and exits without printing a page.
4. In `internal/sources/mangadex.go`, confirm the `Search` method matches the interface signature character for character. **Check:** `go build ./...` passes with `var _ Source = (*MangaDex)(nil)` added above the type.
5. Print the chapter number and title inside the chapter loop. **Check:** both chapters appear once, in ascending number order.

## Check your work

- [ ] The interface has the new method and the new return type.
- [ ] The loop asks for page 1 exactly once and stops on `HasNext` false.
- [ ] A type that misses one method fails to compile with that method named.
- [ ] `Search` still returns the same two IDs in the same order.

## If it fails

- **`cannot use fakeSource{} (variable of type fakeSource) as Source value: fakeSource does not implement Source (wrong type for method Search)`:** the signature differs. Compare parameter order and the result types, not only the names.
- **`cannot use generic type Page without instantiation`:** write `Page[Series]` or `Page[Chapter]`, not `Page`.
- **The loop never ends:** page 1 still has `HasNext: true`. Set it to `false` on the last page.
- **Only one chapter prints:** the fake returns one item. Append both to the page-0 slice.

## Next

[Lesson 40 ,  MangaDex search](40-mangadex-search.md)
