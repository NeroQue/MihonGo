# 21. Grids and scrolling

**Time:** 45 minutes.
**Builds on:** [Lesson 20 ,  State and screens](20-state-and-screens.md). You need: the `content` stack, the `show` closure and the three sidebar buttons.

## What you build

![21-grids-and-scrolling](../images/21-grids-and-scrolling.png)

Lesson 20 ended with a window that swaps the centre of the screen. The centre still shows one line: `Your series appear here.` A real library shows covers, many of them, side by side.

Covers do not fit every window. At 900 pixels wide you may fit four cards in a row. At 500 pixels you fit two. The row has to wrap when the window narrows. The window can also be shorter than the covers. Then the covers must scroll instead of being cut off at the bottom edge.

The lab builds that grid: six covers, a fixed card size, wrapping and a scroll bar. The same code goes into `internal/ui/library.go`, the file that supplies the rows your library draws.

Two Fyne containers do the work. `GridWrap` places cells of one fixed size and starts a new row when the next cell does not fit. `VScroll` gives a tall child a viewport and a vertical scroll bar.

## Type this

A **container** is an object that holds other objects and decides where they go. `container.NewVBox` from Lesson 20 is one. It stacks its children top to bottom and gives each its natural height.

`GridWrap` is a container too. It takes a cell size and a list of children. Each child gets exactly that cell, no more. The container fits as many cells in a row as the width allows, then moves to the next row. Nothing stretches.

The lab keeps one series in `cover`, a small record with a title, an author and a colour, and turns each record into a widget with `coverCard`. Six of those cards go into the grid, and the grid goes inside a scroll container.

Without `GridWrap`, `NewGrid` would share the width equally and stretch every card as the window moves. Without `VScroll`, the last row would be cut off with no way to reach it. Type it into `main.go` and replace what is there.

```go
package main

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

type cover struct {
	title  string
	author string
	colour color.Color
}

var covers = []cover{
	{"Blue Hour", "A. Writer", color.NRGBA{R: 0x35, G: 0x5C, B: 0x8A, A: 0xFF}},
	{"Paper Moon", "B. Artist", color.NRGBA{R: 0x7A, G: 0x4E, B: 0x8C, A: 0xFF}},
	{"Green Road", "C. Poet", color.NRGBA{R: 0x3E, G: 0x7A, B: 0x5B, A: 0xFF}},
	{"Red Sky", "D. Maker", color.NRGBA{R: 0xA8, G: 0x4B, B: 0x3E, A: 0xFF}},
	{"Night Train", "E. Dreamer", color.NRGBA{R: 0x2F, G: 0x3A, B: 0x52, A: 0xFF}},
	{"Gold Field", "F. Farmer", color.NRGBA{R: 0xA9, G: 0x84, B: 0x3C, A: 0xFF}},
}

func coverCard(c cover) fyne.CanvasObject {
	art := canvas.NewRectangle(c.colour)
	art.SetMinSize(fyne.NewSize(150, 170))
	return widget.NewCard(c.title, c.author, art)
}

func main() {
	a := app.New()
	w := a.NewWindow("Yomu")

	tiles := make([]fyne.CanvasObject, 0, len(covers))
	for _, c := range covers {
		tiles = append(tiles, coverCard(c))
	}
	grid := container.NewGridWrap(fyne.NewSize(200, 260), tiles...)
	scroll := container.NewVScroll(grid)

	w.SetContent(scroll)
	w.Resize(fyne.NewSize(900, 600))
	w.ShowAndRun()
}
```

## Run this

```bash
go run .
```

## See this

```text
a 900 by 600 window titled Yomu
six cards in a grid, four across at this width, then three and two as the window narrows
narrow the window: two across, then one
make it short: a scroll bar appears on the right
```

## How it works

### Step 1: one cover has four values

```go
type cover struct {
	title  string
	author string
	colour color.Color
}
```

`cover` is a struct, the record type from Lesson 8. It groups the three values that describe one series: the title, the author and a colour that stands in for the art.

The field names start with a lower-case letter, so they are private to this package. That is fine here. Nothing outside `main.go` reads them.

`color.Color` is an [interface](../reference/glossary.md#interface), so any colour type fits the field. `color.NRGBA` is one: four numbers for red, green, blue and alpha, where alpha is how solid the colour is. `A: 0xFF` is fully solid.

### Step 2: the list holds six of them

```go
var covers = []cover{
	{"Blue Hour", "A. Writer", color.NRGBA{...}},
	...
}
```

This is a slice literal. The type is `[]cover`, a list of `cover` values. Inside the braces, each line is one value. You can leave the field names out when you give every field in order, which is why each entry is a plain list of three values.

The list sits at package level, outside `main`. It is the stand-in for your real library. In Book 3 these six become the series folders on your disk.

Give each entry all three values in order. Drop one and the compiler stops at `too few values in cover{...}`. Add a fourth and it stops at `too many values in cover{...}`. A field left out by name is not an error: it keeps its zero value, and the card draws an empty title.

### Step 3: one function turns a cover into a card

```go
func coverCard(c cover) fyne.CanvasObject {
	art := canvas.NewRectangle(c.colour)
	art.SetMinSize(fyne.NewSize(150, 170))
	return widget.NewCard(c.title, c.author, art)
}
```

The function takes one `cover` and returns one `fyne.CanvasObject`. That return type means "anything Fyne can draw". The caller does not need to know it is a card.

`canvas.NewRectangle(c.colour)` makes a filled rectangle. It has no content of its own, so its size would be zero. `SetMinSize` sets the smallest size it may take. Without that line the card collapses around a blank shape.

`widget.NewCard` puts the title above the art and the subtitle below it. The third argument is the content.

The rectangle is a placeholder. Lesson 22 replaces it with a real image.

### Step 4: the loop builds the child list

```go
tiles := make([]fyne.CanvasObject, 0, len(covers))
for _, c := range covers {
	tiles = append(tiles, coverCard(c))
}
```

`make` creates an empty slice with room for six values, so `append` does not have to grow it. The capacity is a hint, not a limit.

The loop visits each cover. The blank identifier `_` throws away the index, because this loop uses only the value. `append` adds one card to the end of the list.

The result is a slice of six objects, ready for the grid.

### Step 5: the grid wraps by itself

```go
grid := container.NewGridWrap(fyne.NewSize(200, 260), tiles...)
```

The size is the size of one cell, not of the grid. `GridWrap` divides the available width by 200 and puts that many cells in each row. At 900 pixels wide with padding, that is three or four.

The `...` after `tiles` spreads the slice into separate arguments. `NewGridWrap` is variadic: it accepts any number of objects, but not a slice. The three dots are the difference between `one, two, three` and a list that holds them.

The last row may have fewer cells. Each cell stays 200 by 260, so a card never stretches to fill the gap.

### Step 6: the viewport gives it room

```go
scroll := container.NewVScroll(grid)
```

`VScroll` puts its child in a viewport. The viewport is the window onto the content. If the grid is taller than the viewport, a scroll bar appears and the wheel moves the content. If the grid is shorter, no bar appears.

The scroll container asks the grid for its minimum height and keeps it. The grid is not squashed to the window, so no row is lost.

Leave `VScroll` out and the bottom rows are drawn outside the visible area with no scroll bar, so those covers cannot be reached at all.

### What changes when you resize

Width decides the number of columns. Height decides whether the bar appears. Both decisions happen again on every resize, because `GridWrap` measures the space it was given and lays the cells out from scratch.

A `container.NewGrid` would behave differently. That one divides the width into equal columns and stretches each child to fill its column. Covers would change shape with the window, which is why this lesson uses `GridWrap`.

## Your turn

1. Add two more covers to the slice in `main.go`. **Check:** the grid shows eight cards, and the two new titles follow `Gold Field` in reading order.
2. Change the cell size to `240, 300`. **Check:** at the same 900 pixel width the grid shows fewer columns, and every card is the same larger size.
3. Move `tiles`, the grid and the scroll into a function `libraryScreen() fyne.CanvasObject` that returns the scroll, then call it from `main`. **Check:** the window looks the same, and `main` is shorter by six lines.
4. Narrow the window until one column is left, then make it 300 pixels tall. **Check:** one card per row, no card overlaps another, and a scroll bar appears while the wheel still moves the grid.

## Check your work

- [ ] The slice holds eight covers, each with a title, an author and a colour.
- [ ] The grid uses `GridWrap`, not `Grid`.
- [ ] The grid sits inside `VScroll`.
- [ ] Every card has the same size, at every window width.

## If it fails

- **`cannot use tiles (variable of type []fyne.CanvasObject) as fyne.CanvasObject`:** the three dots are missing after `tiles`.
- **`declared and not used: c`:** the loop body does not use the value. Use `coverCard(c)` or change the loop to use the index.
- **The last cards are cut off:** the grid is not inside `NewVScroll`.
- **All cards stretch to the window width:** you used `container.NewGrid`; switch to `NewGridWrap` with a fixed size.
- **Only one column appears in a wide window:** the cell width is larger than the space left after padding. Lower the width or the padding.

## Next

[Lesson 22 ,  Images and covers](22-images-and-covers.md)


## Try it

Change one value in the example and re-run. Notice what changes.
