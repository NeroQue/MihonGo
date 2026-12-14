# 18. Widgets and events

**Time:** 40 minutes.

A **widget** is a canvas object with behaviour. A button is a widget. An **event** is a user action: a click, a key, a resize. You connect an event to a function.

You will make a button change a label. The button callback is a **closure**: it keeps the `count` variable from `main`, so it can change that value after `main` has finished setting up the window.

The reference app keeps widget-independent state in `internal/ui/library.go`; a Fyne view would render it.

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
   **Check:** after two `Add cover` clicks the label says `Covers: 2`; one `Reset` click returns it to `Covers: 0`.
2. Put both buttons in a horizontal box below the label. `NewHBox` places children side by side.
   **Check:** the label is above the two buttons, and the buttons share one row at 400 px wide.
3. Run it and click both buttons in different orders.
   **Check:** `Add cover` after `Reset` says `Covers: 1`, not `Covers: 3`.

## Check your work

- [ ] `Reset` changes both the variable and the label.
- [ ] The buttons are side by side below the label.
- [ ] A click updates the existing label; it does not print to the terminal.
- [ ] The callback still runs on the Fyne goroutine, so no `fyne.Do` is needed.

## If it fails

- **The label stays at zero:** `Reset` changed a copy of `count`, or it called `NewLabel` instead of `SetText` on the existing label.
- **`count` jumps by two:** you added two callbacks to the same button. Give each button one function.
- **The buttons stack vertically:** wrap them in `NewHBox`, not `NewVBox`.
- **A goroutine warning appears:** you started a goroutine and touched a widget. Keep this lab in the button callback.

## Next

[Lesson 19 — Layouts](19-layouts.md)
