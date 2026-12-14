# 19. Layouts

**Time:** 45 minutes.

A **layout** gives children a size and a position. Fyne has built-in layouts for most screens. `Border` pins objects to the edges and gives the rest to the centre. `Stack` layers objects in the same space. `Padded` adds the theme margin. You will build the shell of the reader: a header, a sidebar and a content area.

The reference app builds rows in `internal/ui/library.go`; your layout decides where those rows sit.

## Type this

Replace `main.go` with this:

```go
package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func main() {
	a := app.New()
	w := a.NewWindow("Yomu")

	title := widget.NewLabelWithStyle("Yomu", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	header := container.NewPadded(container.NewBorder(nil, nil, title, nil, nil))

	nav := container.NewVBox(
		widget.NewButton("Library", func() {}),
		widget.NewButton("Search", func() {}),
		widget.NewButton("Settings", func() {}),
	)
	sideBG := canvas.NewRectangle(theme.Color(theme.ColorNameMenuBackground))
	sideBG.SetMinSize(fyne.NewSize(220, 0))
	sidebar := container.NewStack(sideBG, container.NewPadded(nav))

	content := container.NewCenter(widget.NewLabel("Your library appears here."))

	w.SetContent(container.NewBorder(header, nil, sidebar, nil, content))
	w.Resize(fyne.NewSize(1200, 800))
	w.ShowAndRun()
}
```

Run it:

```bash
go run .
```

You should see a 1200×800 window with:

- a header across the top, with `Yomu` on the left;
- a 220 px sidebar on the left, with three buttons;
- the text `Your library appears here.` in the centre.

Resize the window. The sidebar keeps its width. The header spans the top. The centre gets the rest.

## Why it works

```go
container.NewBorder(top, bottom, left, right, centre)
```

`Border` gives each edge its **minimum size**. The centre gets what is left. Here the header is the top edge, the sidebar is the left edge, and the content is the centre.

A `nil` edge is allowed. It takes no space.

```go
sideBG := canvas.NewRectangle(theme.Color(theme.ColorNameMenuBackground))
sideBG.SetMinSize(fyne.NewSize(220, 0))
```

A rectangle has no content, so its natural minimum size is zero. `SetMinSize` gives it a width of 220. The height of `0` means "no minimum"; the Border stretches it to the full window height.

If you forget `SetMinSize`, the sidebar collapses to the width of its buttons. That is the most common layout surprise.

```go
container.NewStack(sideBG, container.NewPadded(nav))
```

`Stack` puts both children in the same space. The background is first, so it is behind. The padded nav is on top. `Padded` adds the theme's standard margin.

```go
container.NewPadded(container.NewBorder(nil, nil, title, nil, nil))
```

The header is a Border with only a left child. The `nil` centre is allowed. `Padded` gives it a margin. Without it, the title touches the window edge.

## The layout table

| Container | Behaviour | Use for |
|---|---|---|
| `NewBorder` | edges keep their minimum size; centre fills | app shell |
| `NewVBox` | stacked top to bottom | sidebar, forms |
| `NewHBox` | side by side | toolbars |
| `NewStack` | same space, last on top | background + content |
| `NewCenter` | one object in the middle | placeholders |
| `NewGridWrap` | fixed cells that wrap | covers |
| `NewVScroll` | scrolls a tall child | long grids |
| `NewPadded` | theme margin | spacing |

## Your turn

1. Add a `Search` field to the header with `widget.NewEntry()`. An entry is a one-line text field. Put it on the right side of the header Border.
   **Check:** `Yomu` is on the left and the search field is on the right; at 600 px and 1200 px they do not overlap.
2. Change the sidebar width from 220 to 180.
   **Check:** the sidebar is narrower, the three buttons still fit without clipping, and the centre area grows.
3. Run it and resize the window.
   **Check:** the sidebar stays 180 px wide, the header spans the top, and only the centre changes width.

## Check your work

- [ ] The header has a left title and a right search field.
- [ ] The sidebar has an explicit 180 px minimum width.
- [ ] The centre takes the remaining space at both sizes.
- [ ] No `nil` edge is used where you meant to place a widget.

## If it fails

- **The sidebar collapses:** the rectangle has no `SetMinSize`, so the Border uses the buttons' width.
- **The search field covers the title:** both are on the same edge. Put the title on the left edge and the entry on the right edge.
- **The centre disappears:** you put the content in an edge slot with a `nil` centre. Pass content as the fifth argument.
- **The header has no margin:** wrap it in `container.NewPadded`.

## Next

[Lesson 20 — State and screens](20-state-and-screens.md)
