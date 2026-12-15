# 56. Reader input and zoom

**Time:** 60 min
**Builds on:** [Lesson 55 ,  Fit, spreads and webtoon](55-reader-fit-and-spread.md). You need: the reader state and the page size.

## What you build

![56-reader-input-zoom](../images/56-reader-input-zoom.png)

The reader has a page index. This lesson gives it actions: turn the page, zoom in, pan sideways. The goal is that every input in the app becomes one of a few named actions, and the state function is the only place that changes.

That split is what keeps a keyboard and a touch screen consistent. A right arrow key and a tap on the right edge both send `NextPage`. A test can then prove the behaviour of a page turn without a window, and a new input device only needs a new mapping.

The lab applies four actions to one state and clamps a pan that goes too far. The app files are `internal/reader/input.go` and `internal/reader/state.go`.

## Type this

The reader has a page index. This lesson gives it actions: turn the page, zoom in, pan sideways. Every input in the app becomes one of a few named actions, and one function is the only place that changes the state.

`Action` is one named thing the reading screen can do: `NextPage`, `PrevPage`, `ZoomIn` or `PanRight`. `State` is what the screen shows right now: the page `Index`, the page count `Total`, the `Zoom` factor and the sideways offset `X`.

`Apply` takes a state, an action and two widths, and returns the new state. `clamp` keeps a number inside a range. `maxX` answers one question: how far right may the page move at this zoom level?

A key press, a mouse wheel and a drag arrive as three different events. If each event changes the page itself, the window holds three copies of the page-turn rule, and the copies drift apart. A touch screen then turns the page twice, once for the key and once for the drag that followed it.

Every action also has a legal range. Zoom stops at four times the page size, the page index stops at the last page, and the offset stops at the right edge. The lab applies four actions to one state, then clamps a pan that goes too far.

The app files are `internal/reader/input.go` and `internal/reader/state.go`.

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

## How it works

### Step 1: actions are a closed set

`NextPage`, `PrevPage`, `ZoomIn` and `PanRight` are constants of one type. A string such as `"next"` accepts any typo and fails at run time. A constant fails at compile time, and the `switch` in `Apply` shows every action the reader supports.

That list is also the answer to a design question: what can a reader do here? Four verbs, no more. A new input device maps onto these four and does not invent a fifth.

### Step 2: `Apply` takes a state and returns a state

`Apply(s, a, pageWidth, viewWidth) State` copies the value, changes one field, and returns it. Nothing is stored in a global, so two readers or two tests cannot interfere. The cost is a struct copy of four words.

A method with a pointer receiver would change the screen's state in place, and a test that called it twice would need a reset between calls. The value form makes each call independent.

### Step 3: `clamp` turns an unbounded number into a legal one

`clamp(v, lo, hi)` returns `lo` below the range and `hi` above it. The horizontal offset has a real range: zero at the left edge, and the scaled page width minus the view width at the right.

`max` guards the case where the page is narrower than the view, where the range would be negative. Without that guard, `clamp` receives `lo > hi` and returns the wrong end.

### Step 4: zoom keeps its own bounds

`min(s.Zoom*1.25, 4)` stops at four times the original size, and task 1 adds a lower bound of `1`. Bounds belong in `Apply` and not in the widget, because a pinch gesture and a `+` key must stop at the same place.

A bound in the widget is a bound for one input. Add a second input and the two limits disagree, and the page size jumps when the reader switches from keys to the trackpad.

### Step 5: the pan limit depends on the zoom

`maxX` multiplies the page width by `s.Zoom` before it subtracts the view width. At zoom 1 with a 1000-wide page and an 800-wide view, the limit is 200. The lab prints `450` because the pan follows a zoom of 1.25.

A limit that used the unscaled width would stop the page early at high zoom, and the right side of the page would never come into view.

### Step 6: the two ends do not wrap

`NextPage` checks `s.Index < s.Total-1` and `PrevPage` checks `s.Index > 0`. Neither wraps to the other end.

A chapter that jumps from the last page to the first looks like a lost position, and the reader cannot tell whether the tap was late or the app was wrong. Lesson 54 made the same choice in `Next` and `Prev`, and this lesson keeps it. For Reader input and zoom, step Step 6: the two ends do not wrap matters because without it the value is wrong and the program fails. 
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

## Next

[Lesson 57 ,  Progress and history](57-progress-history.md)
