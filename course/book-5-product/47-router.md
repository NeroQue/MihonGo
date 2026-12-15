# 47. The router

**Time:** 60 min
**Builds on:** [Lesson 24 ,  Background work and M0](../book-2-fyne/24-background-and-m0.md). You need: the window with a sidebar, and the idea that one screen is visible at a time.

## What you build

![47-router](../images/47-router.png)

By the end of Book 2 the window has a sidebar and three screens. Lesson 20 swapped them with a function call. That worked while there were three, and it stops working now. The reader opens a series from the library, then a chapter from the series, then presses Back twice and must land on the library with the same filter it had before.

One function per screen cannot remember that path. This lesson adds a **router**: a small value that holds the path and answers where the reader is now.

A router holds names, not widgets. It never touches `fyne` and it never builds a screen. That separation is the point: the router can be tested without a window, and the screen can be rebuilt without losing the path.

In the app, this is `internal/ui/router.go`.

## Type this

`Route` is one screen name plus an optional ID. The name is a string such as `library`, `series` or `reader`. The ID says which series or chapter, so the series screen can reload after the reader comes back from a chapter.

`Router` keeps a **stack**, a list where the last item added is the first item removed. `Go` pushes a route, `Back` pops one, and `Replace` swaps the top route so a tab click does not grow the stack. `Current` reads the top route and `Depth` reports how many routes are held.

Two rules make the stack safe. The first route is always `library` and never leaves. `Back` returns `false` when only that route is left. Drop that check and the next `Current` reads an empty slice and panics with `index out of range [-1]`, which is the failure the whole design is built to prevent.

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

func (r *Router) Replace(route Route) {
	r.stack[len(r.stack)-1] = route
}

func (r *Router) Current() Route {
	return r.stack[len(r.stack)-1]
}

func (r *Router) Depth() int {
	return len(r.stack)
}

func main() {
	r := NewRouter()
	r.Go(Route{Kind: "series", ID: "blue-hour"})
	r.Go(Route{Kind: "reader", ID: "ch-1"})

	fmt.Println("current:", r.Current().Kind, r.Current().ID)
	fmt.Println("back:", r.Back())
	fmt.Println("current:", r.Current().Kind, r.Current().ID)
	r.Replace(Route{Kind: "search"})
	fmt.Println("tab:", r.Current().Kind, "depth:", r.Depth())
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
tab: search depth: 2
back twice: true false
current: library
```

## How it works

### Step 1: the route is a value, not a screen

```go
type Route struct {
	Kind string
	ID   string
}
```

Two fields cover every screen in this app. The library needs no ID. The series screen needs a series ID. The reader needs a chapter ID. When a screen needs two IDs later, add a second field then, not now.

A `string` for `Kind` is a choice with a cost. A typo such as `"Serie"` compiles, produces a route that matches no screen, and leaves the window on the old one with no message. The compile succeeds and the screen is wrong. Book 5 keeps the strings and adds a test per route; Book 9 can replace them with constants if the typos become real.

### Step 2: the bottom of the stack is fixed

```go
return &Router{stack: []Route{{Kind: "library"}}}
```

`NewRouter` creates the stack with one route already inside. `{{Kind: "library"}}` is a slice literal with one struct literal in it. That inner route is the home screen, and every later screen sits above it.

Starting with one route means the stack is never empty. `Current` can read the last item without a length check, and `Back` has a floor to stop at.

### Step 3: push and pop

```go
r.stack = append(r.stack, route)
```

`append` adds to the end of the slice. The router does not copy the stack on push; it grows the same slice when there is room.

```go
r.stack = r.stack[:len(r.stack)-1]
```

Slicing to `len-1` drops the last item. The route is not erased from memory, only left outside the slice. The next push writes over it.

`Back` returns a `bool` because the caller needs to know what happened. A button handler can ignore `false`; a keyboard shortcut can beep on it.

### Step 4: replace, for tabs

```go
r.stack[len(r.stack)-1] = route
```

A tab is not a new screen in the path. Library, Search and Settings replace each other at the same level. `Replace` writes over the top route, so the depth stays the same.

Without `Replace`, every tab click pushes a route. Ten clicks later, the reader presses Back ten times to leave the tab bar. That bug is easy to ship and hard to explain.

`Replace` on the bottom route would also work, which is why the library route must stay at index 0: a tab click reaches it only when it is the top.

### Step 5: read the top, count the stack

```go
return r.stack[len(r.stack)-1]
```

`len-1` is the last index. In Go, indexes start at 0, so a stack of two items has indexes 0 and 1.

`Depth` returns the number of routes. The screen uses it to decide whether Back is possible: a depth of one means the reader is home. The lesson prints it after a tab click to show that the number did not change.

### Step 6: what the router does not do

The router does not build widgets, refresh the sidebar or load a chapter. The screen reads `Current()` after every change and decides what to show. One function, `refresh`, becomes the only place that maps a route to a widget tree.

That single point of contact is why the app can restore the last screen on start. Read the route from the saved settings, push it, call `refresh`. No widget has to remember anything.

Let the router build widgets and that stops being true. The path and the window become the same object, a test cannot read the path without a display, and restoring the last screen needs a window before it can know where to go.

## Your turn

Run the program after each step and use the check to see that the stack is right.

1. Add `Route` and `Router` to `internal/ui/router.go`. Start the stack with one `library` route. Add `Go`, `Back` and `Current`. **Check:** a new router reports `library`, and `Back` returns `false` without removing it.
2. Add `Replace` for the sidebar. Clicking Library, Search and Settings must replace the current tab route. **Check:** click the same tab three times and print `Depth()`; it stays at the value it had after the first click.
3. Connect a series card to `Go`. Open a series, then a chapter. **Check:** `Current` reports the chapter route, and one `Back` returns to the series with the same ID.
4. Press Back again. **Check:** the library returns. Press Back once more: the result is `false` and the screen does not change.
5. Write a test in `internal/ui/router.go` that pushes two routes, pops both and asserts the final route and the `false` from the last `Back`. **Check:** `go test ./internal/ui` passes, and the test fails if the floor check is removed.

## Check your work

- [ ] A new router starts on `library`.
- [ ] `Go` adds one route and `Back` removes one route.
- [ ] `Replace` changes a tab without growing the stack.
- [ ] Back at the bottom returns `false` and does not panic.
- [ ] The router file imports no Fyne package.

## If it fails

- **`Back` returns `true` on the first screen:** check the stack length before you remove anything. The bottom route must stay.
- **`panic: runtime error: index out of range [-1]`:** `Current` ran on an empty stack. `NewRouter` must start with one route, and `Back` must never remove the last one.
- **Every tab click makes Back slower:** tabs use `Go` instead of `Replace`. Use `Go` only for a screen the reader should return to.
- **The series ID is empty after Back:** the route stored no ID when it was pushed. Store the ID in the route; do not read it from a screen that has already closed.
- **`undefined: Route`:** `Route` and `Router` sit in different packages. Keep both in `internal/ui` and use the same package name.

## Next

[Lesson 48 ,  Library state and filter](48-library-state.md)
