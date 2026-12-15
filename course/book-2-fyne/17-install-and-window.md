# 17. Install Fyne and open a window

**Time:** 45 min
**Builds on:** [Lesson 16 ,  Context and HTTP](../book-1-go/16-context-and-http.md). You need: a Go module in `~/code/yomu`, a `main.go` that runs, and `go run .` working from that folder.

## What you build

![17-install-and-window](../images/17-install-and-window.png)

Every program so far printed text to the terminal. A manga reader needs a window with a sidebar, a grid of covers and a reader page. Text alone cannot show a cover.

A window like that is a **graphical user [interface](../reference/glossary.md#interface)**, or GUI. A **toolkit** is a library that owns the window, the drawing and the mouse and keyboard for you. Fyne is a GUI toolkit for Go. The same code draws on Windows, macOS and Linux.

Fyne reaches the system graphics driver through **CGO**. CGO is the bridge that lets Go call C code during a build. The driver is C, so your machine needs a C compiler and a few graphics headers before Fyne can compile.

At the end you have a 1200 by 800 window titled `Yomu` with one label in the middle. This is the shell the rest of Book 2 fills. The same code lives in `cmd/yomu/main.go`.

## Type this

The program has four objects and one call that ties them together. A missing call in this list leaves a blank window with no message, so read each name before you type. `app.New` creates the application, the value that owns the event loop and the clipboard. `NewWindow` creates a window with a title.

A **widget** is a ready-made piece of interface. `widget.NewLabel` makes one line of text you can place. A **container** holds other objects and decides where they sit. `container.NewCenter` keeps its one child in the middle of the space it is given.

`w.SetContent` says what fills the window. `w.ShowAndRun` draws the window and starts the loop that handles clicks and keys until you close it. The `defer a.Quit()` line runs after the loop ends.

Three setup commands come first, then one short program. Check the answer of each command before you start the next.

Without a window there is nothing to hand a reader. Every later lesson draws inside this one, so a broken toolkit setup stops the whole book, and the three setup steps exist to make that failure happen now, with a message you can read, instead of inside a build of the real app.

### Setup: check that CGO is on

```bash
go env CGO_ENABLED
```

Fyne draws with the C libraries of the operating system, so it needs **CGO**, the bridge that lets Go call C code. The command asks Go whether the bridge is switched on.

The answer must be `1`. If it is `0`, turn CGO on and open a new terminal so the change is read. Without CGO the build stops with `build constraints exclude all Go files`, which points at Fyne's files rather than at your code:

```bash
go env -w CGO_ENABLED=1
```

### Setup: install a C compiler

Pick the block for your system.

Windows: install [MSYS2](https://www.msys2.org/), open **MSYS2 MinGW 64-bit**, and run:

```bash
pacman -Syu
pacman -S mingw-w64-x86_64-toolchain
```

If `pacman` asks you to close the window, close it, open **MSYS2 MinGW 64-bit** again, and run both commands once more. Then add `C:\msys64\mingw64\bin` to your `PATH`.

macOS:

```bash
xcode-select --install
```

Ubuntu or Debian:

```bash
sudo apt update
sudo apt install gcc libgl1-mesa-dev xorg-dev
```

Fedora:

```bash
sudo dnf install gcc mesa-libGL-devel libX11-devel libXcursor-devel libXrandr-devel libXinerama-devel libXi-devel libXxf86vm-devel
```

Now check the compiler. On Windows use PowerShell:

```bash
gcc --version
```

On macOS and Linux:

```bash
cc --version
```

A version line means the compiler is on your `PATH`. If the shell answers `command not found`, the install did not finish, or the folder is not on `PATH`.

### Setup: add Fyne to the module

`go get` writes the version into `go.mod` and downloads the source. Skip it and the next build stops with `no required module provides package fyne.io/fyne/v2`, which names the import and not the missing command.

```bash
go get fyne.io/fyne/v2@latest
```

This downloads Fyne and everything it needs. It can take a few minutes on a slow connection.

### The program

Five calls build the window. `app.New` makes the application. `NewWindow` makes one window with a title. `widget.NewLabel` makes a text widget. `SetContent` gives the window a widget tree, and `ShowAndRun` starts the loop that keeps the window alive.

Replace all of `main.go` with this:

```go
package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func main() {
	a := app.New()
	w := a.NewWindow("Yomu")

	label := widget.NewLabel("Hello, Yomu")
	w.SetContent(container.NewCenter(label))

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
window size:   1200 x 800
centre text:   Hello, Yomu
```

The terminal prints no text. The window is the output. Close the window and your prompt returns.

## How it works

Read the program from the top. Each call depends on the one before it.

### 1. The application object

`app.New()` returns the value that owns the event loop, the clipboard and every window. One call is enough for the whole program, and the app keeps running until `Quit` or until the last window closes.

```go
a := app.New()
```

`app.New` returns an `fyne.App`. It owns the graphics driver, the theme, the clipboard and the list of open windows. One app per process. Create a second one and the first may stop drawing.

### 2. The window and its canvas

Build a widget before `app.New()` and Fyne panics with `Fyne application has not been initialised`. The order in this file is not style: the application, then the window, then the widgets that go inside it.

```go
w := a.NewWindow("Yomu")
```

A **window** is the frame the operating system draws, with a title bar and a close button. Inside it sits a **canvas**, the flat surface Fyne paints on. You do not draw on the canvas by hand. You give the window a tree of objects and Fyne paints that tree.

The string `"Yomu"` is the title bar text. It is not a label inside the window.

### 3. The widget tree

A widget that appears in two places is moved, not copied, so the first place loses it. Keep one owner per widget and build a new one when you need a second.

```go
label := widget.NewLabel("Hello, Yomu")
w.SetContent(container.NewCenter(label))
```

`widget.NewLabel` returns a `*widget.Label`, a text widget. The pointer matters later: a method like `SetText` changes the widget that is already on screen. A copy would change nothing.

`container.NewCenter` is a layout with one child, placed in the middle. `SetContent` takes that layout and makes it the root of the window. Only one root is allowed. To show two things, wrap them in a container first.

### 4. Size before you show

Call `ShowAndRun` first and the window opens at its default size, so the resize is either ignored or seen as a jump on the first frame.

```go
w.Resize(fyne.NewSize(1200, 800))
```

`fyne.NewSize` takes a width and a height in pixels. `Resize` asks the window manager for that size. The screen may override it: a 1200 pixel window does not fit on a 1024 pixel display.

Call `Resize` before `ShowAndRun`. A size change after the window is visible still works, but the window jumps.

### 5. The event loop

```go
w.ShowAndRun()
```

`ShowAndRun` shows the window and then blocks. It runs the **event loop**: a loop that waits for a click, a key or a resize, hands the event to the right widget, and redraws what changed. The loop ends when the last window closes, and then `main` returns.

All setup goes before this line. Code after it runs only when the window closes.

## Your turn

1. Change the greeting to `Yomu 0.1`. **Check:** the centre of the window shows `Yomu 0.1` and nothing else.
2. Change the size to `900, 600`. **Check:** the window is narrower and shorter than before, and the label stays in the middle.
3. Add a second label with your name. `container.NewVBox` stacks its children from top to bottom, so put both labels in one and wrap the box in `NewCenter`. **Check:** two lines appear, one above the other, both centred at 900 pixels wide and still centred after you resize the window.
4. Change the window title to `Yomu - Library`. **Check:** the title bar changes and the labels inside the window do not.

## Check your work

- [ ] `go env CGO_ENABLED` prints `1` and `cc --version` prints a version.
- [ ] `go run .` opens one window and no second one.
- [ ] The title bar text and the centre text are different strings.
- [ ] The window stays open until you close it, and the prompt returns after that.

## If it fails

- **`cannot open display`:** the terminal has no desktop session. Log in to the desktop and run the command there, not over SSH.
- **The build stops inside C code:** the first C error names the missing compiler or header. Repeat the compiler step for your system, then run `go clean -cache` and build again.
- **`package fyne.io/fyne/v2 is not in std`:** `go get` did not run in the module folder. Run `pwd`, confirm it ends in `yomu`, then run `go get` again.
- **The window appears and closes at once:** `ShowAndRun` is not the last call in `main`. Remove anything after it.
- **The label is missing at 900 by 600:** the label is in the root slot without `NewCenter`, so it sits at the top left. Wrap it.

## Next

[Lesson 18 ,  Widgets and events](18-widgets-and-events.md)


## Try it

Change one value in the example and re-run. Notice what changes.
