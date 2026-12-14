# 47. The router

**Time:** 60 min
**Builds on:** [Lesson 24 — Background work and M0](../book-2-fyne/24-background-and-m0.md). You need: the window with a sidebar, and the idea that one screen is visible at a time.

## Type this

A router keeps a stack of routes. A **stack** is a list where the last item added is the first one removed. A **route** is a screen name plus an optional ID. `Go` pushes a route. `Back` pops one. `Replace` swaps the top route, so a tab click does not grow the stack. `Current` returns the route at the top. The first route stays at the bottom.

In the app, this is `internal/ui/router.go`.

```go
package main

import "fmt"

type Route struct {
	Kind string
	ID   string
}

type Router struct {
	stack []Route
}

func NewRouter() *Router {
	return &Router{stack: []Route{{Kind: "library"}}}
}

func (r *Router) Go(route Route) {
	r.stack = append(r.stack, route)
}

func (r *Router) Back() bool {
	if len(r.stack) <= 1 {
		return false
	}
	r.stack = r.stack[:len(r.stack)-1]
	return true
}

func (r *Router) Current() Route {
	return r.stack[len(r.stack)-1]
}

func main() {
	r := NewRouter()
	r.Go(Route{Kind: "series", ID: "blue-hour"})
	r.Go(Route{Kind: "reader", ID: "ch-1"})

	fmt.Println("current:", r.Current().Kind, r.Current().ID)
	fmt.Println("back:", r.Back())
	fmt.Println("current:", r.Current().Kind, r.Current().ID)
	fmt.Println("back twice:", r.Back(), r.Back())
	fmt.Println("current:", r.Current().Kind)
}
```

## Run this

```bash
go run main.go
```

## See this

```text
current: reader ch-1
back: true
current: series blue-hour
back twice: true false
current: library
```

## Your turn

Run the program after each step and use the check to see that the stack is right.

1. Add `Route` and `Router` to `internal/ui/router.go`. Start the stack with one `library` route. Add `Go`, `Back` and `Current`. **Check:** a new router reports `library`, and `Back` returns `false` without removing it.
2. Add `Replace` for the sidebar. Clicking Library, Search and Settings must replace the current tab route, not push a new tab on every click. **Check:** click the same tab three times; the stack length does not grow.
3. Connect a series card to `Go`. Open a series, then a chapter. **Check:** `Current` reports the chapter route, and one `Back` returns to the series with the same ID.
4. Press Back again. **Check:** the library returns. Press Back once more; nothing changes and the result is `false`.

## Check your work

- [ ] A new router starts on `library`.
- [ ] `Go` pushes one route and `Back` removes one route.
- [ ] `Replace` changes a tab without growing the stack.
- [ ] Back at the bottom returns `false` and does not panic.

## If it fails

- **`Back` returns `true` on the first screen:** check the stack length before you remove anything. The bottom route must stay.
- **`Current` panics after too many Back presses:** never let the stack become empty. Keep the library route at index 0.
- **Every tab click makes Back slower:** use `Replace` for tabs and `Go` only for a new screen.
- **The series ID is empty after Back:** store the ID in the route when you push it; do not read it from the old screen after it closes.
