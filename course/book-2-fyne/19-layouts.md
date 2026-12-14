# 19. Layouts

**Time:** 45 minutes.

A **layout** gives children a size and a position. Fyne has built-in layouts for most screens. You will build the shell of the reader: a header, a sidebar and a content area.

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

1. Add a `Search` field to the header with `widget.NewEntry()`. Put it on the right side of the header Border.
2. Change the sidebar width from 220 to 180.
3. Run it and resize the window.

The header Border takes four edges: top, bottom, left, right. The title is left; the entry is right.

## Check

1. Which layout do you use for an app shell?
2. Why does the sidebar need `SetMinSize`?
3. What does a `nil` child in a Border mean?

## Next

[Lesson 20 — State and screens](20-state-and-screens.md)
