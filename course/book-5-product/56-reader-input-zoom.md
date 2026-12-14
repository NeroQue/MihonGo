# 56. Reader input and zoom

**Time:** 60 min
**Builds on:** [Lesson 55 — Fit, spreads and webtoon](55-reader-fit-and-spread.md). You need: the reader state and the page size.

## Type this

Every input becomes one action. One function applies the action and clamps the result. **Clamp** means keep a value inside a minimum and a maximum.

In the app, this is `internal/reader/input.go`.

```go
package main

import "fmt"

type Action int

const (
	NextPage Action = iota
	PrevPage
	ZoomIn
	PanRight
)

type State struct {
	Index int
	Total int
	Zoom  float64
	X     int
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func maxX(state State, pageWidth, viewWidth int) int {
	return max(0, int(float64(pageWidth)*state.Zoom)-viewWidth)
}

func Apply(s State, a Action, pageWidth, viewWidth int) State {
	switch a {
	case NextPage:
		if s.Index < s.Total-1 {
			s.Index++
		}
	case PrevPage:
		if s.Index > 0 {
			s.Index--
		}
	case ZoomIn:
		s.Zoom = min(s.Zoom*1.25, 4)
	case PanRight:
		s.X = clamp(s.X+40, 0, maxX(s, pageWidth, viewWidth))
	}
	return s
}

func main() {
	s := State{Index: 0, Total: 5, Zoom: 1}
	s = Apply(s, NextPage, 1000, 800)
	fmt.Println("index:", s.Index)
	s = Apply(s, PrevPage, 1000, 800)
	fmt.Println("index:", s.Index)
	s = Apply(s, ZoomIn, 1000, 800)
	fmt.Println("zoom:", s.Zoom)
	s = Apply(s, PanRight, 1000, 800)
	fmt.Println("pan:", s.X)
	s.X = 999
	s.X = clamp(s.X, 0, maxX(s, 1000, 800))
	fmt.Println("clamp:", s.X)
}
```

## Run this

```bash
go run main.go
```

## See this

```text
index: 1
index: 0
zoom: 1.25
pan: 40
clamp: 450
```

## Your turn

Test the state function before you connect a key or a mouse.

1. Add `ZoomOut` and a lower bound to `Apply`. Run the lab and then call `ZoomOut` at zoom `1`. **Check:** zoom never goes below `1` or above `4`.
2. Add a key table that maps Left to `PrevPage`, Right to `NextPage`, `+` to `ZoomIn` and `-` to `ZoomOut`. Run `go test ./internal/reader`. An unknown key returns the same state. **Check:** a table test shows each key produces the named action.
3. Add a drag action that changes the horizontal offset and run `go test ./internal/reader`. Clamp the offset between `0` and the scaled page width minus the view width. **Check:** a drag at zoom `1` stays at `0`, and a large drag stops at the right edge.
4. Test `NextPage` at the last index and `PrevPage` at the first with `go test ./internal/reader`. **Check:** both return the same index; neither wraps.

## Check your work

- [ ] Zoom is clamped after every zoom action, not only in the UI.
- [ ] Left and Right do not move past the first and last page.
- [ ] The drag offset never becomes negative.
- [ ] An unknown key changes nothing.

## If it fails

- **Zoom reaches 0.8:** clamp after the multiply; do not trust the key handler to do it.
- **Next wraps to page 0:** check `Index < Total-1` before you add one.
- **Drag moves the page off the left edge:** clamp the new offset with `0` as the lower bound.
- **The page shakes at the right edge:** the maximum offset uses the scaled width, not the original width.
