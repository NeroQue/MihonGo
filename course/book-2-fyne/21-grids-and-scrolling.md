# 21. Grids and scrolling

**Time:** 45 minutes.

A library is a grid of covers. The grid must wrap when the window is narrow, and scroll when it is short. `GridWrap` places fixed-size cells and starts a new row when the next cell does not fit. `VScroll` gives a tall child a viewport and a vertical scroll bar. Fyne has both containers built in.

The reference app supplies rows from `internal/ui/library.go`; the Fyne grid draws them.

## Type this

Replace `main.go` with this:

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

Run it:

```bash
go run .
```

You should see six cards in a grid. Make the window narrower: the grid uses fewer columns. Make it shorter: a scroll bar appears.

## Why it works

```go
container.NewGridWrap(fyne.NewSize(200, 260), tiles...)
```

`GridWrap` uses a fixed cell size. It puts as many 200×260 cells in a row as fit, then wraps to the next row. The cards do not stretch; every cover keeps the same size.

`tiles...` passes a slice to a variadic function. It is the same as typing every tile as a separate argument.

```go
container.NewVScroll(grid)
```

`VScroll` gives the grid a viewport. If the grid is taller than the window, the user can scroll. The grid keeps its natural height; the scroll container does not squash it.

```go
art := canvas.NewRectangle(c.colour)
art.SetMinSize(fyne.NewSize(150, 170))
return widget.NewCard(c.title, c.author, art)
```

The rectangle is the cover art for now. It has no content, so `SetMinSize` gives it a size. `NewCard` adds the title and author around it.

A real cover is an image. Lesson 22 replaces the rectangle with one.

## Your turn

1. Add two more covers to the slice.
   **Check:** the grid shows eight cards, and the two new titles are the last two in reading order.
2. Change the cell size to `240, 300`.
   **Check:** each card is wider and taller, and the grid shows fewer columns at the same 900 px window width.
3. Run it and make the window narrow and short.
   **Check:** when three cells no longer fit, the third card moves to the next row; when the grid is taller than the window, a scroll bar appears.

## Check your work

- [ ] The slice has eight covers.
- [ ] The cell size is `240, 300`.
- [ ] The grid wraps instead of clipping at the right edge.
- [ ] The vertical scroll bar appears only when the grid is taller than the window.

## If it fails

- **The last cards are cut off:** the grid is not inside `NewVScroll`.
- **The grid stretches the cards:** you used a layout that expands children; `GridWrap` keeps the cell size fixed.
- **Only one column appears:** the window is narrower than one cell plus its padding. Widen it or reduce the cell width.
- **The scroll bar never appears:** the grid is being squeezed to the viewport height instead of keeping its natural height.

## Next

[Lesson 22 — Images and covers](22-images-and-covers.md)
