# 24. Background work and M0

**Time:** 45 minutes.
**Builds on:** [Lesson 23 — Theme and dialogs](23-theme-and-dialogs.md). You need: `yomuTheme`, the accent colour and the dialog parent rule.

## What you build

A window that freezes is worse than a slow window. A folder scan or a download takes time. While it runs, the window must still answer clicks and redraw.

Fyne draws and handles events on one goroutine. A button callback already runs on it, so it may touch widgets. A goroutine you start with `go` does not run there. It must hand its result back before it touches a widget.

This lesson adds a status bar and a background load to the shell from Lessons 19 to 23. The shell then becomes **M0**: a window with a sidebar, a scrolling cover grid, one accent colour and work that does not block the screen. The helper for that work lives in `internal/work/pool.go`, and the screens live in `internal/ui/`.

## Type this

This lesson uses the theme from Lesson 23. `yomuTheme` answers `Color`, `Font`, `Icon` and `Size`, and one of those answers is the accent. The grid draws one `cover` per series, and the sidebar is the same stack from Lesson 20.

Without the hand-back below, the slow load writes a label from another goroutine, and the window stops answering.

The rule is short. Slow work goes in a goroutine. Every widget update goes back through `fyne.Do`.

`fyne.Do` takes a function and sends it to the app goroutine. It returns at once, so the caller keeps going. `fyne.DoAndWait` sends too, but waits for the function to finish; you need it only when the next line reads the result.

This program is the whole M0 file. It has the theme from Lesson 23, the grid from Lesson 21, the screens from Lesson 20 and one background load. Type it, then compare it with your own pieces.

```go
package main

import (
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type yomuTheme struct{}

func (yomuTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	if name == theme.ColorNamePrimary {
		return color.NRGBA{R: 0xE8, G: 0x5D, B: 0x44, A: 0xFF}
	}
	return theme.DefaultTheme().Color(name, variant)
}

func (yomuTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}

func (yomuTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

func (yomuTheme) Size(name fyne.ThemeSizeName) float32 {
	return theme.DefaultTheme().Size(name)
}

type cover struct {
	title  string
	author string
	colour color.Color
}

var covers = []cover{
	{"Blue Hour", "A. Writer", color.NRGBA{R: 0x35, G: 0x5C, B: 0x8A, A: 0xFF}},
	{"Paper Moon", "B. Artist", color.NRGBA{R: 0x7A, G: 0x4E, B: 0x8C, A: 0xFF}},
	{"Green Road", "C. Poet", color.NRGBA{R: 0x3E, G: 0x7A, B: 0x5B, A: 0xFF}},
	{"Red Sky", "D. Maker", color.NRGBA{R: 0xA8, G: 0x4B, B: 0x3E, A: 0xFF}},
	{"Night Train", "E. Dreamer", color.NRGBA{R: 0x2F, G: 0x3A, B: 0x52, A: 0xFF}},
	{"Gold Field", "F. Farmer", color.NRGBA{R: 0xA9, G: 0x84, B: 0x3C, A: 0xFF}},
}

func coverCard(c cover) fyne.CanvasObject {
	art := canvas.NewRectangle(c.colour)
	art.SetMinSize(fyne.NewSize(150, 170))
	return widget.NewCard(c.title, c.author, art)
}

func libraryScreen() fyne.CanvasObject {
	tiles := make([]fyne.CanvasObject, 0, len(covers))
	for _, c := range covers {
		tiles = append(tiles, coverCard(c))
	}
	grid := container.NewGridWrap(fyne.NewSize(200, 260), tiles...)
	return container.NewVScroll(grid)
}

func placeholder(title, text string) fyne.CanvasObject {
	return container.NewCenter(container.NewVBox(
		widget.NewLabelWithStyle(title, fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		widget.NewLabel(text),
	))
}

func main() {
	a := app.NewWithID("com.example.yomu")
	a.Settings().SetTheme(yomuTheme{})
	w := a.NewWindow("Yomu")

	content := container.NewStack()
	show := func(screen fyne.CanvasObject) {
		content.RemoveAll()
		content.Add(screen)
		content.Refresh()
	}

	nav := container.NewVBox(
		widget.NewButton("Library", func() { show(libraryScreen()) }),
		widget.NewButton("Search", func() { show(placeholder("Search", "Sources arrive in Book 4.")) }),
		widget.NewButton("Settings", func() { show(placeholder("Settings", "Settings arrive in Book 5.")) }),
	)
	sideBG := canvas.NewRectangle(theme.Color(theme.ColorNameMenuBackground))
	sideBG.SetMinSize(fyne.NewSize(220, 0))
	sidebar := container.NewStack(sideBG, container.NewPadded(nav))

	status := widget.NewLabel("Ready")
	var load *widget.Button
	load = widget.NewButtonWithIcon("Load covers", theme.ViewRefreshIcon(), func() {
		load.Disable()
		status.SetText("Loading...")
		go func() {
			time.Sleep(800 * time.Millisecond)
			fyne.Do(func() {
				status.SetText("6 covers ready")
				load.Enable()
			})
		}()
	})

	title := widget.NewLabelWithStyle("Yomu", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	header := container.NewPadded(container.NewBorder(nil, nil, title, load, nil))

	show(libraryScreen())

	w.SetContent(container.NewBorder(header, status, sidebar, nil, content))
	w.Resize(fyne.NewSize(1200, 800))
	w.CenterOnScreen()
	w.ShowAndRun()
}
```

## Run this

```bash
go mod tidy
go run .
```

## See this

```text
a 1200 by 800 window titled Yomu, centred
header: Yomu on the left, Load covers on the right, orange-red
sidebar: Library, Search, Settings
centre: six cards in a grid that scrolls
bottom: a status bar that says Ready
click Load covers: Loading..., the button greys out
after a second: 6 covers ready, the button is usable again
```

## How it works

### Step 1: two containers that hold one screen

```go
content := container.NewStack()
show := func(screen fyne.CanvasObject) {
	content.RemoveAll()
	content.Add(screen)
	content.Refresh()
}
```

`NewStack` holds objects on top of each other. Here it holds one: the current screen. `show` is a closure that keeps `content` from the function around it. It removes the old screen, adds the new one and asks for a redraw. `RemoveAll` is the line that stops screens from piling up.

Skip `RemoveAll` and each click stacks another list on the first, so the window grows slower with every press until it appears frozen.

### Step 2: the sidebar has a background

```go
sideBG := canvas.NewRectangle(theme.Color(theme.ColorNameMenuBackground))
sideBG.SetMinSize(fyne.NewSize(220, 0))
sidebar := container.NewStack(sideBG, container.NewPadded(nav))
```

`theme.Color` asks the current theme for a named colour, so the sidebar follows dark mode. A minimum height of zero means "as tall as the space allows". `NewStack` puts the buttons over the rectangle, and the buttons are the top layer, so they take the clicks.

Give the sidebar a fixed minimum width. Without one, a long series title widens the buttons until the labels wrap and the narrow window loses its shape.

### Step 3: the header is a border with two cells

```go
header := container.NewPadded(container.NewBorder(nil, nil, title, load, nil))
```

`NewBorder` takes top, bottom, left, right and centre. The two `nil` values mean no top and no bottom. A border gives each child the full height of the row, which is why the label and the button line up. The outer `NewPadded` adds the margin.

Put the label in the centre cell and it drifts to the middle of the header. Put it in the left cell and long text pushes the button off the edge, which breaks the header on a narrow window. Two `nil` values keep the border one row tall.

### Step 4: the status label belongs to the window

```go
status := widget.NewLabel("Ready")
```

The label is built once, outside `show`. It is not part of any screen, so it keeps its text when you move to another screen. A label rebuilt inside `show` would reset to `Ready` on every click and lose the result of the load.

That reset is invisible until you load the covers and click `Search`: the status loses the work it just reported.

### Step 5: a goroutine, then the hand-back

```go
go func() {
	time.Sleep(800 * time.Millisecond)
	fyne.Do(func() {
		status.SetText("6 covers ready")
		load.Enable()
	})
}()
```

The callback runs on the app goroutine, so `load.Disable()` and `status.SetText` are safe. The `go` keyword starts a second goroutine. `time.Sleep` stands in for the scan that Book 3 will do, and that goroutine touches no widget.

`fyne.Do` sends a function back to the app goroutine, where `load` and `status` live. That is the only place allowed to write to them.

`var load *widget.Button` above the assignment looks odd. The closure needs the button, and the button needs the closure. The declaration breaks that circle. A short declaration inside the callback would make a second variable and fail to compile.

## Your turn

1. Change the startup status to `Ready: 6 series`. **Check:** the bottom bar shows that exact text before you click anything.
2. Make the slow work two seconds. **Check:** while the button reads `Loading...`, click `Search`; the centre changes at once and the status updates afterwards.
3. Add a `History` button between `Search` and `Settings`, with a placeholder. **Check:** the sidebar reads Library, Search, History, Settings, and each button changes the centre.
4. Give the title a larger text size from the theme. A widget asks for a named size by setting `SizeName`, and your theme's `Size` method answers that name. Set `title.SizeName = theme.SizeNameSubHeadingText`, call `title.Refresh()`, and make `Size` return a larger number than the default when it receives that name. **Check:** the header title is larger than the body text and still fits the header.

## Check your work

- [ ] The window opens at 1200 by 800, centred, titled `Yomu`.
- [ ] The sidebar is 220 pixels wide and does not collapse.
- [ ] Library, Search, History and Settings each change the centre.
- [ ] The grid holds six cards and scrolls when the window is short.
- [ ] `Load covers` disables itself, then enables again.
- [ ] The status goes `Ready: 6 series`, then `Loading...`, then `6 covers ready`.
- [ ] The window answers a click during the load.
- [ ] `go build ./...`, `go vet ./...` and `gofmt -l .` all pass.

## If it fails

- **The window freezes for two seconds:** a widget call runs inside the goroutine. Move every widget line into `fyne.Do`.
- **`undefined: load`:** the `var load *widget.Button` line is missing, so the closure cannot see the button.
- **The status resets on a screen change:** the label is created inside `show`. Create it once, outside.

## Next

[Lesson 25 — Build and run the original](../book-3-core/25-read-the-original.md) starts with the original app. You read it, then replace its data model with your own.
