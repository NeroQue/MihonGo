# 39. The Source interface

**Time:** 60 min

**Builds on:** [Lesson 29 — Ports: Repository and Scanner](../book-3-core/29-ports.md) and [Lesson 27 — Series and Chapter](../book-3-core/27-series-and-chapter.md). You need: an interface at the consumer and the `Series` record.

A source is a place with series and chapters. The app should not know if it is a folder, MangaDex or Comick. One small interface gives all of them the same shape.

## Type this

This is a complete program. It defines one `Source`, one fake source and a loop that reads two pages. In the app, this goes in `internal/sources/source.go`.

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

`Page[T]` is generic. The `[T any]` part is a type parameter: the caller fills `T` with `Series`, and a chapter list uses the same type with `Chapter`.

The app's `internal/sources/source.go` has five methods: `Info`, `Search`, `Series`, `Chapters` and `Pages`. This lesson adds `Chapters` to the small lab; the other methods follow the same pattern.

`ctx` is the first parameter. If the user leaves the search screen, the call can stop.

`page` is an input, not a filter the UI applies after the call. A source with 900 chapters can return the first 100.

`HasNext` is a boolean. The caller asks for `page+1`; it does not receive a secret page number.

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

## Your turn

The fake source is enough; do not add a network call.

1. Add a `Chapter` type and the `Chapters` method signature to `Source`. **Check:** the package builds, and every type assigned to `Source` has the new method.
2. Give `fakeSource` two chapters on page 0 and an empty page on page 1. Set `HasNext` to `true` and then `false`. **Check:** page 0 prints two chapters, page 1 prints none, and the loop stops.
3. Print the chapter ID and number inside the loop. **Check:** the output names both chapters once.
4. Run the original search path again. **Check:** the search output is unchanged; `Search` was not edited.

## Check your work

- [ ] The interface has one new method and one new return type.
- [ ] The loop asks for page 1 exactly once.
- [ ] The last page has `HasNext` false.
- [ ] Search still returns two pages and the same IDs.

## If it fails

- **The loop never ends:** the second page still has `HasNext: true`; set it to `false`.
- **Only one chapter prints:** the fake returns one item; append both to the page-0 slice.
- **The package will not compile:** a fake source is missing `Chapters`; add the method instead of removing the interface method.
