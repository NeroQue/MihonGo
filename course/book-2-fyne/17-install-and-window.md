# 17. Install Fyne and open a window

**Time:** 45 minutes.

Fyne is a GUI toolkit for Go. It draws real windows on Windows, macOS and Linux. It uses **CGO** to talk to the system graphics driver, so you need a C compiler and the graphics headers.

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

Replace `main.go` with this:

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

## Your turn

1. Change the greeting to `"Yomu — M0"`.
2. Change the size to `900, 600`.
3. Add a second label below the first. Put both labels in `container.NewVBox(...)` and wrap that in `container.NewCenter(...)`.

## Check

1. What does `app.New()` make?
2. What does `ShowAndRun` do, and why does it block?
3. Which command shows whether CGO is on?

## Next

[Lesson 18 — Widgets and events](18-widgets-and-events.md)
