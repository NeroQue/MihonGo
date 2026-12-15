# 20. State and screens

**Time:** 40 min
**Builds on:** [Lesson 19 ,  Layouts](19-layouts.md). You need: a `Border` shell with a sidebar, and a centre slot that holds one placeholder label.

## What you build

![20-state-and-screens](../images/20-state-and-screens.png)

The shell from Lesson 19 has three buttons that do nothing. A reader clicks `Search` and expects a search screen, not the library.

A **screen** is one view the user can be on: the library, the search page, the settings page. Only one is visible at a time. You need two things to switch between them. A place that holds the current screen, and a function that puts another screen there.

That place is **state**: a value that changes while the program runs and decides what you see. You do not need a routing library for three screens. A container and a closure are enough, and you can read every line of them.

The app keeps the current route in `internal/ui/router.go`. This lesson builds the same idea in a small window first.

## Type this

The window content is a `Border` with the sidebar on the left. If you call `w.SetContent` on each click, you rebuild the whole shell, and the sidebar loses its scroll position and focus. Instead, keep one container in the centre slot and change what is inside it.

`content := container.NewStack()` makes an empty container. `show` takes a screen, clears the container, adds the new screen, and asks Fyne to redraw.

Without this switch every screen would be built at startup and the sidebar would have to know the name of each one. A container that is emptied and filled again keeps the window in one piece while the contents change, and the sidebar stays where it is.

Replace all of `main.go` with this:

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

## Run this

```bash
go run .
```

## See this

```text
window title:  Yomu
sidebar:       Library, Search, Settings
centre:        Library
               Your series appear here.
```

Click `Search`. The centre becomes `Search` with `Sources arrive in Book 4.`. Click `Library` to go back.

## How it works

### 1. One container stays put

```go
content := container.NewStack()
```

`content` is created once, before the buttons. It is the centre child of the outer `Border`, so it keeps the slot the layout gave it. Screens come and go inside it; the slot does not move.

An empty `Stack` has no children and asks for no size. The `Border` still gives it the centre space, so the first screen fills it.

### 2. `show` is a closure

Call `show` before the variable is assigned and the program panics on the first click, because a function value that has not been set is `nil`. Assign it in `main`, before any button is wired.

```go
show := func(screen fyne.CanvasObject) {
	content.RemoveAll()
	content.Add(screen)
	content.Refresh()
}
```

`show` is a function value stored in a variable. It uses `content` from `main`, so it is a closure. `fyne.CanvasObject` is the [interface](../reference/glossary.md#interface) every drawable thing satisfies: a label, a button, a container.

The parameter is a `fyne.CanvasObject`, so `show` accepts any screen you can build. That one line is why the same function serves three buttons.

### 3. Remove, add, refresh

`RemoveAll` drops the old screen. `Add` puts the new one in. `Refresh` tells the canvas that the container changed and needs a repaint.

Each call matters. Skip `RemoveAll` and the old screen stays underneath; you see the new text on top of the old. Skip `Refresh` and the centre can stay blank until the next resize.

The order is fixed: remove, add, refresh. A refresh between remove and add paints an empty container, and the window flickers. It breaks when this part is missing in State and screens, so the check exists for a reason. ### 4. A screen is a function

A screen function runs inside a button callback, so a panic in it takes the window down and Fyne does not recover it for you. Build the widgets, return the container, and keep the slow work outside the function.

```go
func placeholder(title, text string) fyne.CanvasObject
```

This function takes two strings and returns a tree. Nothing in it knows about the sidebar, the window or `show`. That is what makes it a screen: build the tree, return it.

When the library screen needs real content, you write `libraryScreen() fyne.CanvasObject` and call it from the button. In Book 3 each screen gets its own file under `internal/ui`.

### 5. The buttons carry their screen

Each button holds the screen it opens, so a new screen needs no lookup table and no name string. Store a screen name instead and a typo in that string opens nothing, with no error until someone clicks it.

```go
widget.NewButton("Search", func() {
	show(placeholder("Search", "Sources arrive in Book 4."))
})
```

Each callback builds its own screen and passes it to `show`. The closure captures `show`, which captures `content`. Three buttons, one path.

A common beginner mistake is to capture the loop variable of a `for` loop here. There is no loop, so each callback has its own strings.

### 6. The starting screen is state

```go
show(placeholder("Library", "Your series appear here."))
```

This line runs before `SetContent`, so the window opens on the library instead of an empty centre. The current screen is now a fact about the running program, not a fact about the layout.

Later, when a download finishes and the app must jump to a screen, that code calls the same `show`. In the reference app that seam is `internal/ui/router.go`.

One thing to notice: this `show` lives inside `main`, so only code inside `main` can call it. The moment a second file needs to change the screen, the function moves into a small type with a field for the current screen. That move happens in Book 3, when a real screen has state worth keeping.

## Your turn

1. Add a `History` button between `Search` and `Settings`. **Check:** the sidebar order is `Library`, `Search`, `History`, `Settings`, top to bottom.
2. Give it the placeholder text `History arrives in Book 5.`. **Check:** clicking `History` shows that exact line in the centre.
3. Make the `Search` screen hold a `Back to library` button that calls `show` with the library screen. Build that screen inline in the callback instead of through `placeholder`. **Check:** from `Search`, one click on the button returns to `Your series appear here.`.
4. Click all four sidebar buttons in a mixed order. **Check:** the centre always shows one title, never two, and no older text stays below the new one.

## Check your work

- [ ] `content` is created once, outside `show`.
- [ ] `show` removes the old screen before it adds the new one.
- [ ] Every sidebar button calls the same `show`.
- [ ] The window opens on the library screen, not on an empty centre.

## If it fails

- **The centre goes blank after a click:** `Refresh` is missing after `Add`.
- **Two screens show at once:** `RemoveAll` is missing, so the new screen sits on top of the old one.
- **The sidebar disappears:** `SetContent` was called again with only the screen. The shell must stay the root.
- **The order is wrong:** `NewVBox` places children top to bottom in argument order. Move the `History` button to the third position.
- **The back button does nothing:** its callback captured a different `show`, or it builds a screen but never passes it to `show`.

## Next

[Lesson 21 ,  Grids and scrolling](21-grids-and-scrolling.md)


## Try it

Change one value in the example and re-run. Notice what changes.
