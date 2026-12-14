# 24. Background work and M0

**Time:** 45 minutes.

A window that freezes is worse than a slow window. A disk scan or a download must run off the UI goroutine. When it finishes, it must return to the UI goroutine before it touches a widget.

You will add a status bar and a background load. Then you have M0.

## The rule

Fyne 2.6 and newer use one goroutine for events and drawing. Your button callbacks already run on it. A goroutine you start does **not**.

Use `fyne.Do` to run UI code on the right goroutine:

```text
go func() {
    data := load() // no widgets here
    fyne.Do(func() {
        status.SetText(data)
    })
}()
```

`fyne.Do` sends the function to the app goroutine and returns at once. `fyne.DoAndWait` waits for it. Use `Do` for a small update; use `DoAndWait` when the next line needs the result.

The reference app's background work is in `internal/work/pool.go`; keep Fyne updates on the UI goroutine.

## Type this: the whole M0 file

This is the shell from Lessons 19–21 with a theme, a status bar and a background load. Compare it with your pieces. Type it; do not paste.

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

Run it:

```bash
go mod tidy
go run .
```

You should see:

- a 1200×800 window titled `Yomu`, centred;
- a header with `Yomu` and an orange-red `Load covers` button;
- a 220 px sidebar with `Library`, `Search` and `Settings`;
- six cover cards in a scrolling grid;
- a status bar at the bottom that says `Ready`.

Click `Load covers`. The status changes to `Loading...`, the button disables, and after about a second it says `6 covers ready` and the button enables again. The window keeps responding during the wait. Click `Search` and `Settings` while it loads. The status updates when the load finishes, even on another screen.

## Why it works

```go
load.Disable()
status.SetText("Loading...")
```

Both calls run in the button callback, on the UI goroutine. They are safe.

```go
go func() {
	time.Sleep(800 * time.Millisecond)
	fyne.Do(func() { ... })
}()
```

The goroutine does the slow work. Here the slow work is a sleep. In Book 3 it will be a folder scan. The goroutine does **not** touch a widget. It sends the update through `fyne.Do`.

```go
w.SetContent(container.NewBorder(header, status, sidebar, nil, content))
```

The Border has four edges here: header on top, status on the bottom, sidebar on the left, content in the centre. The status bar is a label with the theme padding? It sits at the bottom; the label's minimum height is small. You can wrap it in `container.NewPadded(status)` if you want a margin.

## What M0 is

M0 is not a reader yet. It is proof that you can build and run a real window with:

- a layout that survives resizing;
- working navigation;
- a grid that scrolls;
- a theme with one accent;
- background work that does not freeze the UI.

That is the foundation for Book 3, where the hard-coded covers become your folders.

## Your turn

1. Change the status text at startup to `Ready — 6 series`.
   **Check:** the bottom bar shows that exact text before you click anything.
2. Make the slow work two seconds.
   **Check:** while the button says `Loading...`, click `Search`; the centre changes before the status returns to `6 covers ready`.
3. Add a `History` nav button with a placeholder. Run it.
   **Check:** `History` appears in the sidebar, opens its placeholder, and the status bar keeps working after you leave the library.

## Check your work

- [ ] The startup status is `Ready — 6 series`.
- [ ] The load takes about two seconds and the window responds during it.
- [ ] `History` changes the centre content.
- [ ] The status update still uses `fyne.Do`.

## If it fails

- **The window freezes for two seconds:** a widget call runs inside the goroutine. Move it into `fyne.Do`.
- **The button stays disabled:** the `Enable` call is missing or never reached after an error.
- **The status updates on the wrong screen:** that is allowed; the label belongs to the window, not the library screen. Check that you did not rebuild the status label on each screen change.
- **`History` has no effect:** its callback calls `show` with a placeholder, just like `Search` and `Settings`.


## Checkpoint — M0

Tick every box:

- [ ] The window opens at 1200×800, centred, titled `Yomu`.
- [ ] The sidebar is 220 px and does not collapse.
- [ ] `Library`, `Search`, `History` and `Settings` change the centre.
- [ ] The grid has six cards and scrolls.
- [ ] `Load covers` disables, then enables.
- [ ] The status starts at `Ready — 6 series`, then shows `Loading...`, then `6 covers ready`.
- [ ] The window stays responsive during the load.
- [ ] The accent colour appears on the load button.
- [ ] `go build ./...` succeeds, `go vet ./...` prints nothing and `gofmt -l .` prints nothing.
- [ ] No Fyne warning appears in the terminal.

If every box is ticked, Book 2 is finished. Book 3 turns the hard-coded covers into a real library.

## Next

[Book 3 — The reader's core](../book-3-core/README.md) starts with the original app. You will read it, not copy its code into Yomu. Then you will replace its data model with your own.
