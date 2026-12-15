# 18. Widgets and events

**Time:** 40 min
**Builds on:** [Lesson 17 ,  Install Fyne and open a window](17-install-and-window.md). You need: a window that opens with a label in the middle, and `widget.NewLabel` working in your `main.go`.

## What you build

![18-widgets-and-events](../images/18-widgets-and-events.png)

The window from Lesson 17 shows text and does nothing else. A reader needs buttons that answer a click.

A **widget** is a canvas object with behaviour. A label is a widget. A button is a widget. An **event** is something the user does: a click, a key press, a resize. A function that runs because of an event is a **callback**.

You build a counter. One label, one button, one number. Each click adds a cover. Small, but it is the shape of every screen in the app: a value, a view of that value, and an event that changes it.

The app keeps values that do not depend on Fyne in `internal/ui/library.go`. A Fyne view reads those values and draws them. Here the value sits in a local variable so you can watch it change.

## Type this

The button needs a function that runs later, when the user clicks it. That function must reach the `count` variable, which lives in `main`. A function that keeps a variable from the function around it is a **closure**. The closure is how the callback changes a value that `main` created.

The label must be one object, not one string. You create it once, then call `SetText` on it. Fyne redraws that object.

Without the closure the count would have to live in a package-level variable, so a second counter on the same screen would share it. The closure keeps each count beside the button that owns it, which is the shape every later screen uses.

Replace all of `main.go` with this:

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

	add := widget.NewButton("Add cover", func() {
		count++
		label.SetText(fmt.Sprintf("Covers: %d", count))
	})

	w.SetContent(container.NewCenter(container.NewVBox(label, add)))
	w.Resize(fyne.NewSize(420, 300))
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
label:         Covers: 0
button:        Add cover
```

Click the button. The label reads `Covers: 1`, then `Covers: 2`, and so on. The terminal prints no text while the window is open.

## How it works

### 1. The number lives in `main`

```go
count := 0
```

`count` is an ordinary `int`. It is created once, before the window is shown, and it survives because `main` does not return until the window closes.

The number is not stored inside the label. A label holds text. If you read the text back and parsed it, you would lose the number as soon as the text format changed.

### 2. The label is an object

```go
label := widget.NewLabel("Covers: 0")
```

`NewLabel` returns a `*widget.Label`. The `*` means pointer: `label` holds the address of the widget, not a copy of it. `label.SetText(...)` changes that widget on the canvas.

The pointer is the reason the callback can change what you see. A copied label would change and be thrown away.

A label you never store is still drawn, but no variable points at it, so there is nothing to call `SetText` on. The text on the screen then never changes and no error appears.

### 3. The button takes a function

```go
add := widget.NewButton("Add cover", func() {
	count++
	label.SetText(fmt.Sprintf("Covers: %d", count))
})
```

`NewButton` takes two arguments: the text on the button, and a function with no parameters and no return value. Fyne stores that function and calls it on each click. You do not call it yourself, and you cannot call it before `ShowAndRun`.

`fmt.Sprintf("Covers: %d", count)` builds a new string from a format and a number. `%d` means decimal integer. The old string is replaced; strings in Go never change in place.

### 4. The closure keeps `count` alive

Write the callback as a separate function and `count` is no longer in scope, so the build stops with `undefined: count`. The closure is what keeps the variable reachable after `main` has moved on.

The function inside `NewButton` uses `count` and `label`, both declared in `main`. Go keeps those two variables alive for as long as the closure exists, which is as long as the button exists.

This is why `count++` works on the second click. The closure does not get a fresh copy of `count` each time. It sees the same variable, already increased.

### 5. The layout decides the order

The order inside the container is the order on the screen. Swap the two arguments and the button sits above the label, and no error is printed because the program did what it was told.

```go
container.NewCenter(container.NewVBox(label, add))
```

`NewVBox` stacks children from top to bottom, in the order you pass them. `label` comes first, so it sits above the button. `NewCenter` puts the box in the middle of the window.

If you pass `add, label`, the button sits above the label. The arguments are the layout.

### 6. One goroutine draws everything

Fyne 2.6 and newer run all events and all drawing on one [goroutine](../reference/glossary.md#goroutine). Your callback runs on that goroutine, so `SetText` inside it is safe.

If you start your own goroutine, do not touch a widget from it. Wrap the UI part in `fyne.Do`, which hands the function back to the drawing goroutine:

```go
go func() {
	value := compute()
	fyne.Do(func() {
		label.SetText(value)
	})
}()
```

You meet this rule again in Lesson 24, where a download runs in the background. Every change here starts from a click, so you are already on the right goroutine.

## Your turn

1. Add a `Reset` button that sets `count` to `0` and the label to `Covers: 0`. **Check:** two clicks on `Add cover` show `Covers: 2`, then one click on `Reset` shows `Covers: 0`.
2. Put `Add cover` and `Reset` side by side in `container.NewHBox`, below the label. **Check:** at 420 pixels wide the two buttons share one row and the label stays above them.
3. Click in a mixed order: add, add, reset, add. **Check:** the label reads `Covers: 1` at the end, not `Covers: 3`.
4. Add a second counter for pages. Use a `pages` variable and a `Pages: 0` label. **Check:** `Add cover` changes only the cover label and the new button changes only the page label.

## Check your work

- [ ] The label object is created once and changed with `SetText`.
- [ ] `Reset` changes both the variable and the label.
- [ ] The two buttons sit side by side under the label.
- [ ] Clicks update the window; the terminal stays empty.

## If it fails

- **The label stays at zero:** `Reset` or the callback changed a copy of the string, or it called `widget.NewLabel` instead of `SetText` on the existing label.
- **The count jumps by two:** you attached two callbacks, or you call the callback by hand as well as on click. Give each button one function.
- **The buttons stack vertically:** the container is `NewVBox`. Use `NewHBox` for a row.
- **`declared and not used`:** a variable in the lab has no reader. Remove it or print it; Go refuses to build.
- **A goroutine warning appears in the log:** a widget was touched outside the Fyne goroutine. Move that code into the click callback or into `fyne.Do`.

## Next

[Lesson 19 ,  Layouts](19-layouts.md)


## Try it

Change one value in the example and re-run. Notice what changes.
