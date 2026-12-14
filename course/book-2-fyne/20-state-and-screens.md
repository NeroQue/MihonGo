# 20. State and screens

**Time:** 40 minutes.

An app has more than one screen. You need a place to keep the current screen and a function that swaps it. You do not need a router library for three screens.

## Type this

Replace `main.go` with this:

```go
package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func placeholder(title, text string) fyne.CanvasObject {
	return container.NewCenter(container.NewVBox(
		widget.NewLabelWithStyle(title, fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		widget.NewLabel(text),
	))
}

func main() {
	a := app.New()
	w := a.NewWindow("Yomu")

	content := container.NewStack()
	show := func(screen fyne.CanvasObject) {
		content.RemoveAll()
		content.Add(screen)
		content.Refresh()
	}

	nav := container.NewVBox(
		widget.NewButton("Library", func() {
			show(placeholder("Library", "Your series appear here."))
		}),
		widget.NewButton("Search", func() {
			show(placeholder("Search", "Sources arrive in Book 4."))
		}),
		widget.NewButton("Settings", func() {
			show(placeholder("Settings", "Settings arrive in Book 5."))
		}),
	)

	show(placeholder("Library", "Your series appear here."))
	w.SetContent(container.NewBorder(nil, nil, nav, nil, content))
	w.Resize(fyne.NewSize(900, 600))
	w.ShowAndRun()
}
```

Run it:

```bash
go run .
```

Click `Search` and `Settings`. The centre text changes. Click `Library` to go back.

## Why it works

```go
content := container.NewStack()
```

`content` is an empty container. It is the one object in the centre of the Border. The screen inside it will change; the container stays.

```go
show := func(screen fyne.CanvasObject) {
	content.RemoveAll()
	content.Add(screen)
	content.Refresh()
}
```

`show` is a closure. It captures `content`. It does three things:

1. Remove the old screen.
2. Add the new one.
3. Tell Fyne to redraw.

`Refresh` is the important line. Adding an object does not always repaint it; `Refresh` asks the canvas to do it.

```go
widget.NewButton("Library", func() { show(placeholder(...)) })
```

The callback runs on the Fyne goroutine, so changing the container is safe. Each click builds a new placeholder. That is fine for a small screen. Later, you will keep screens in variables so their state survives.

## A screen is a function

`placeholder` returns a `fyne.CanvasObject`. A screen is just a function that builds a tree. When you need a real library screen, you write a function `libraryScreen() fyne.CanvasObject` and call it from the button.

This keeps the layout code out of `main`. In Book 3, each screen gets its own file.

## Your turn

1. Add a fourth button, `History`, between Search and Settings.
2. Its placeholder says `History arrives in Book 5.`
3. Run it and click all four buttons.

## Check

1. Why keep `content` outside the `show` function?
2. What does `Refresh` do?
3. Where does the button callback run?

## Next

[Lesson 21 — Grids and scrolling](21-grids-and-scrolling.md)
