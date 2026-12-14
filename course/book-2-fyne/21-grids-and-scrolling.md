# 21. Grids and scrolling

**Time:** 45 minutes.

A library is a grid of covers. The grid must wrap when the window is narrow, and scroll when it is short. Fyne has two containers for that: `GridWrap` and `VScroll`.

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
2. Change the cell size to `240, 300`.
3. Run it. Does the grid still fit two columns at 900 px? Try three.

The cell size is a choice. A cover is usually taller than it is wide. Keep the ratio close to 3:4.

## Check

1. What does `GridWrap` do when the window gets narrow?
2. Why does the grid need `VScroll`?
3. Why does the rectangle need `SetMinSize`?

## Next

[Lesson 22 — Images and covers](22-images-and-covers.md)
