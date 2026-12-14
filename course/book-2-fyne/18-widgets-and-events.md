# 18. Widgets and events

**Time:** 40 minutes.

A **widget** is a canvas object with behaviour. A button is a widget. An **event** is a user action: a click, a key, a resize. You connect an event to a function.

You will make a button change a label.

## Type this

Replace `main.go` with this:

```go
package main

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func main() {
	a := app.New()
	w := a.NewWindow("Yomu")

	count := 0
	label := widget.NewLabel("Covers: 0")
	button := widget.NewButton("Add cover", func() {
		count++
		label.SetText(fmt.Sprintf("Covers: %d", count))
	})

	w.SetContent(container.NewCenter(container.NewVBox(label, button)))
	w.Resize(fyne.NewSize(400, 300))
	w.ShowAndRun()
}
```

Run it:

```bash
go run .
```

A window opens with `Covers: 0` and a button. Click the button. The label changes to `Covers: 1`, then `Covers: 2`, and so on.

## Why it works

```go
count := 0
```

`count` is a normal Go variable. It lives in `main` and the button function closes over it. A function that uses a variable from outside is a **closure**.

```go
label := widget.NewLabel("Covers: 0")
```

`NewLabel` returns a `*widget.Label`. The pointer matters: `SetText` changes the widget that is already on screen. A copy would change nothing.

```go
button := widget.NewButton("Add cover", func() { ... })
```

The second argument is a callback. Fyne calls it when the user clicks. The callback takes no parameters and returns nothing.

```go
count++
label.SetText(fmt.Sprintf("Covers: %d", count))
```

`count++` adds one. `SetText` replaces the label text. The window redraws itself.

```go
container.NewVBox(label, button)
```

`VBox` stacks the label above the button. `NewCenter` puts the stack in the middle of the window.

## The threading rule

Fyne 2.6 and newer run all events and drawing on one goroutine. Your button callback already runs on that goroutine, so `SetText` is safe here.

If you start your own goroutine, do **not** call a widget method from it. Wrap the UI part in `fyne.Do`:

```text
go func() {
    data := load() // no widget calls here
    fyne.Do(func() {
        label.SetText(data)
    })
}()
```

You will use this in Lesson 24. For now, every change comes from a button callback, so you are on the right goroutine.

## Your turn

1. Add a second button, `Reset`, that sets `count` to `0` and the label to `Covers: 0`.
2. Put both buttons in a horizontal box below the label.
3. Run it and click both buttons.

## Check

1. What is a widget?
2. What is a callback?
3. Why must a goroutine use `fyne.Do` before it changes a widget?

## Next

[Lesson 19 — Layouts](19-layouts.md)
