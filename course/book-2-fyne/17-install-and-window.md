# 17. Install Fyne and open a window

**Time:** 45 minutes.

Fyne is a GUI toolkit for Go. It draws real windows on Windows, macOS and Linux. It uses **CGO**, a bridge that lets Go call C code, to talk to the system graphics driver. You need a C compiler and the graphics headers.

## Check CGO

```bash
go env CGO_ENABLED
```

You must see:

```text
1
```

If you see `0`, turn it on and open a new terminal:

```bash
go env -w CGO_ENABLED=1
```

## Install the build tools

**Windows.** Install [MSYS2](https://www.msys2.org/). Open **MSYS2 MinGW 64-bit** and run:

```bash
pacman -Syu
pacman -S mingw-w64-x86_64-toolchain
```

If the first command asks you to close the terminal, close it, open **MSYS2 MinGW 64-bit** again, and run both commands once more. Add `C:\msys64\mingw64\bin` to your `PATH`. Open PowerShell and run `gcc --version`.

**macOS.** Install the command line tools:

```bash
xcode-select --install
```

**Linux (Ubuntu or Debian).**

```bash
sudo apt update
sudo apt install gcc libgl1-mesa-dev xorg-dev
```

**Linux (Fedora).**

```bash
sudo dnf install gcc mesa-libGL-devel libX11-devel libXcursor-devel libXrandr-devel libXinerama-devel libXi-devel libXxf86vm-devel
```

Check the compiler:

```bash
cc --version
```

On Windows, use `gcc --version` in PowerShell.

## Add Fyne

In `~/code/yomu`:

```bash
go get fyne.io/fyne/v2@latest
```

This downloads Fyne and its dependencies. It can take a few minutes.

## Your first window

Before you type, read the four calls: `app.New()` creates the application, `NewWindow` creates one window, `SetContent` gives it a widget tree, and `ShowAndRun` starts the event loop. Replace `main.go` with this:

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
	w.SetContent(container.NewCenter(widget.NewLabel("Hello, Yomu")))
	w.Resize(fyne.NewSize(1200, 800))
	w.ShowAndRun()
}
```

Run it:

```bash
go mod tidy
go run .
```

A window opens with the title `Yomu`, a size of 1200×800, and the text `Hello, Yomu` in the centre. Close it to stop the program.

## Why it works

```go
a := app.New()
```

`app.New()` makes the application object. It owns the driver, settings and lifecycle. One app per process.

```go
w := a.NewWindow("Yomu")
```

A **window** is a top-level OS window. It holds a **canvas**. The canvas holds everything you draw.

```go
w.SetContent(container.NewCenter(widget.NewLabel("Hello, Yomu")))
```

`widget.NewLabel` makes a text widget. `container.NewCenter` puts it in the middle. `SetContent` puts that tree on the window canvas.

```go
w.Resize(fyne.NewSize(1200, 800))
```

`fyne.NewSize` takes width and height in pixels. The OS may adjust the size to fit the screen.

```go
w.ShowAndRun()
```

`ShowAndRun` shows the window and starts the event loop. It blocks until the last window closes. All setup must happen **before** this line.

If the terminal says `cannot open display`, you are in a session with no desktop. Log in to the desktop and run the command there.

If the build stops in C code, go back to the tool install. The first C error names the missing header or compiler.

The reference app is headless: `cmd/yomu/main.go` prints the demo. The Fyne window you build here is your desktop shell.

## Your turn

1. Change the greeting to `"Yomu — M0"`.
   **Check:** the centre text reads `Yomu — M0` after `go run .`.
2. Change the window size to `900, 600`.
   **Check:** the window is narrower and shorter than the 1200×800 window, and the text stays centred.
3. Add a second label below the first. `container.NewVBox` stacks its children from top to bottom; wrap the `VBox` in `NewCenter`.
   **Check:** two labels appear, one above the other, and both stay centred when you resize the window.

## Check your work

- [ ] The title bar says `Yomu`.
- [ ] The greeting and the size match your two edits.
- [ ] The second label is below the first, not beside it.
- [ ] `go run .` reaches the window; the terminal is still busy until you close it.

## If it fails

- **`cannot open display`:** you are in a terminal with no desktop. Log in to the desktop session and run the command there.
- **The build stops in C code:** the first C error names the missing compiler or header. Repeat the build-tools step for your system.
- **The window opens and closes at once:** `ShowAndRun` must be the last line of `main`; do not call `os.Exit` after it.
- **The labels sit side by side:** you used `NewHBox`. Use `NewVBox` for a vertical stack.

## Next

[Lesson 18 — Widgets and events](18-widgets-and-events.md)
