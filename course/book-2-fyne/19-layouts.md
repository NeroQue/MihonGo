# 19. Layouts

**Time:** 45 min
**Builds on:** [Lesson 18 ,  Widgets and events](18-widgets-and-events.md). You need: a button that changes a label, and two containers, `NewVBox` and `NewCenter`.

## What you build

![19-layouts](../images/19-layouts.png)

A window with one label in the middle is not a reader. A reader has a bar across the top, a list of places down the left side, and the current screen in the rest of the space.

A **layout** is a container that gives its children a size and a position. You do not set `x` and `y` on widgets. You pick a layout, pass the children in a known order, and the layout arranges them every time the window changes size.

Fyne gives you a small set of layouts, and they cover most screens. `Border` pins objects to the edges and gives what is left to the centre. `Stack` layers objects in the same space. `Padded` adds the theme margin.

You build the shell of the app: header, sidebar, content area. The app builds its library rows in `internal/ui/library.go`. This lesson decides where those rows sit.

## Type this

The whole shell is one `Border`. Think of it as five slots: top, bottom, left, right and centre. An edge keeps the smallest size its child needs. The centre takes all the space that remains.

Two children have no natural size. The header is a title with no box around it, and the sidebar is a coloured rectangle. A widget with no content asks for almost nothing, so you give it a minimum size by hand.

Without a layout the widgets keep their smallest size and sit where they are put, so the sidebar covers the centre as soon as the window shrinks. A layout is the rule that answers "where does this go when the window changes?"

Replace all of `main.go` with this:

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
	background := canvas.NewRectangle(theme.Color(theme.ColorNameMenuBackground))
	background.SetMinSize(fyne.NewSize(220, 0))
	sidebar := container.NewStack(background, container.NewPadded(nav))

	content := container.NewCenter(widget.NewLabel("Your library appears here."))

	w.SetContent(container.NewBorder(header, nil, sidebar, nil, content))
	w.Resize(fyne.NewSize(1200, 800))
	w.ShowAndRun()
}
```

## Run this

```bash
go run .
```

## See this

```text
window title:  Yomu
header:        Yomu, left edge, bold
sidebar:       220 px wide, three buttons stacked
centre:        Your library appears here.
```

Resize the window. The sidebar keeps its width, the header spans the top, and the centre changes width.

## How it works

### 1. `Border` is five slots

Put two objects in the same slot and only the last one is drawn; the other vanishes silently, with no build error and no message in the terminal. One object per slot is the rule that makes the result predictable.

```go
container.NewBorder(top, bottom, left, right, centre)
```

`Border` gives each edge slot the **minimum size** of its child. The centre gets everything that is left, in both directions. A `nil` slot takes no space.

In this program the top is the header, the left is the sidebar, and the centre is the content. Bottom and right are `nil`. It breaks when this part is missing in Layouts, so the check exists for a reason. ### 2. The header needs a margin

```go
container.NewPadded(container.NewBorder(nil, nil, title, nil, nil))
```

The header is a `Border` with only a left child, the title. That inner `Border` has no centre, which is allowed. Without the outer `Padded`, the title sits against the window edge and looks like a mistake.

`Padded` adds the theme's standard margin on all four sides. The margin is small now and follows the theme later, so do not replace it with a fixed number.

### 3. The sidebar needs a width

```go
background := canvas.NewRectangle(theme.Color(theme.ColorNameMenuBackground))
background.SetMinSize(fyne.NewSize(220, 0))
sidebar := container.NewStack(background, container.NewPadded(nav))
```

A rectangle has no text and no icon, so its minimum size is zero. `SetMinSize` gives it a width of 220 pixels. The height of `0` means no minimum: the `Border` stretches the left slot to the full window height.

`theme.Color(theme.ColorNameMenuBackground)` asks the current theme for its menu colour. Hard-code a colour here and the app breaks in the dark theme.

`Stack` puts both children in the same space. The rectangle is first, so it sits behind. The padded button list is second, so it sits on top.

### 4. The centre takes the rest

The centre gets every pixel the other four slots leave, which is why the grid must live there and not in a fixed container. Give the centre a minimum width larger than the window and `Border` stops shrinking it, so part of the grid sits outside the visible area with no scroll bar to reach it.

```go
content := container.NewCenter(widget.NewLabel("Your library appears here."))
```

`NewCenter` is a layout with one child, placed in the middle of the space it is given. In Book 3 that child becomes the cover grid.

The label is a placeholder. It proves the slot exists and has the right size before there is real content to put in it.

### 5. Resize changes one slot

Put `sidebar` in the centre slot and it shares the growth with the centre, so the placeholder label gets narrower every time the window gets wider. The layout does what it is told, and no error marks the mistake.

Drag the window edge. The top slot keeps the header's height, the left slot keeps 220 pixels, and the centre grows or shrinks. No widget moves by hand; the layouts run again with a new size.

This is why layout code is short. You describe the slots once, and Fyne recomputes them on every resize.

### 6. The layouts you will use

Read the table as a set of decisions, not a menu. The app shell is `NewBorder`, because only a border layout knows which edge stays fixed when the window shrinks. A column of buttons is `NewVBox`, and a stack of pages is `NewStack`.

Use `NewVBox` for the whole shell and the sidebar scrolls away with the content, because a box gives every child its minimum height and then divides the rest. Nothing errors, because the layout does what it is told, which is why the choice is worth a minute here.

| Call | How it places children | Typical use |
|---|---|---|
| `NewBorder` | edges keep their minimum, centre fills | app shell |
| `NewVBox` | top to bottom | sidebar, forms |
| `NewHBox` | side by side | toolbars |
| `NewStack` | same space, later child on top | background and content |
| `NewCenter` | one child in the middle | placeholders |
| `NewGridWrap` | fixed cells that wrap | covers |
| `NewVScroll` | a scrolling viewport | long grids |
| `Padded` | theme margin | spacing |

## Your turn

1. Add a search field to the header with `widget.NewEntry()`. Pass it as the right slot of the header `Border`. **Check:** `Yomu` sits on the left and the field on the right at both 600 and 1200 pixels wide, and they never overlap.
2. Change the sidebar width from 220 to 180. **Check:** the sidebar is narrower, all three buttons still show their full text, and the centre is wider.
3. Add a status bar at the bottom: a label reading `Ready` wrapped in `NewPadded`. **Check:** the bar spans the full width, sits below the content, and stays at the bottom when the window grows taller.
4. Give the entry a placeholder text with `SetPlaceHolder("Search titles")`. **Check:** the field shows grey `Search titles` before you type, and the text disappears on the first key press.

## Check your work

- [ ] The header has a left title and a right field, not two children on one edge.
- [ ] The sidebar has an explicit minimum width.
- [ ] The centre is the fifth argument of the outer `Border`, not an edge.
- [ ] The sidebar background colour comes from the theme, not a hex value.

## If it fails

- **The sidebar collapses to the width of the buttons:** `SetMinSize` is missing on the rectangle, or it runs after `NewStack`.
- **The search field covers the title:** both are in the same edge slot. Put the title in the left slot and the entry in the right slot.
- **The centre is empty:** the content went into an edge slot and the centre is `nil`. Pass it as the fifth argument.
- **The header touches the window edge:** the outer `NewPadded` is missing.
- **The entry is one character wide:** an entry in an edge slot keeps its minimum width. Give it a minimum size, or put it in the centre of a small `Border`.
- **The window shows nothing at all:** `SetContent` was given a `nil` root. Check that the outer `Border` is the value you pass.

## Next

[Lesson 20 ,  State and screens](20-state-and-screens.md)


## Try it

Change one value in the example and re-run. Notice what changes.
