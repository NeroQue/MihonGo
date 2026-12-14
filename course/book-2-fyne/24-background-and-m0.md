# 24. Background work and M0

**Time:** 45 minutes.
**Builds on:** [Lesson 23 — Theme and dialogs](23-theme-and-dialogs.md). You need: `yomuTheme`, the accent colour and the dialog parent rule.

## What you build

A window that freezes is worse than a slow window. A folder scan or a download takes time. While it runs, the window must still answer clicks and redraw.

Fyne draws and handles events on one goroutine. A button callback already runs on it, so it may touch widgets. A goroutine you start with `go` does not run there. It must hand its result back before it touches a widget.

This lesson adds a status bar and a background load to the shell from Lessons 19 to 23. The shell then becomes **M0**: a window with a sidebar, a scrolling cover grid, one accent colour and work that does not block the screen. In Book 2 every screen lives in `main.go`. Book 3 moves the screens into `internal/ui/` and the work helper into `internal/work/`, so keep this file whole for now.

## Type this

This lesson uses the theme from Lesson 23. `yomuTheme` answers `Color`, `Font`, `Icon` and `Size`, and one of those answers is the accent. The grid draws one `cover` per series, and the sidebar is the same stack from Lesson 20.

Without the hand-back below, the slow load writes a label from another goroutine, and the window stops answering.

The rule is short. Slow work goes in a goroutine. Every widget update goes back through `fyne.Do`.

`fyne.Do` takes a function and sends it to the app goroutine. It returns at once, so the caller keeps going. `fyne.DoAndWait` sends too, but waits for the function to finish; you need it only when the next line reads the result.

Do not paste a finished file. Start from the file you had at the end of Lesson 23 and add M0 in three build passes, then check it. After each pass, run the app and check the one thing the pass names. If the window does not show it, stop and fix that pass before you add the next.

### Pass 1: the data and the cards

Add `fyne.io/fyne/v2/canvas`, `container` and `widget` to the imports. Theme 23 already added `image/color`; add it only if your block is missing it. Do not add `theme` or `time` yet: pass 2 and pass 3 use them, and Go rejects an import that nothing uses.

Below your theme, add a `cover` struct with three fields: `title string`, `author string` and `colour color.Color`. Add a package-level `covers` slice with six entries. Use the six titles and authors from Lesson 21 and the same colours if you kept them; each colour is a `color.NRGBA` with red, green, blue and alpha bytes.

Add `coverCard(c cover) fyne.CanvasObject`. It makes a rectangle in `c.colour`, sets its minimum size to 150 by 170, and returns `widget.NewCard(c.title, c.author, art)`.

Add `libraryScreen() fyne.CanvasObject`. Make a tile slice with room for `len(covers)`, loop over `covers`, append `coverCard(c)` for each, put the tiles in `container.NewGridWrap(fyne.NewSize(200, 260), tiles...)`, and return that grid inside `container.NewVScroll(...)`.

**Run:** `go build ./` then `go run .`. **See:** the Lesson 23 window still opens. Nothing calls the new functions yet; the build proves they compile.

### Pass 2: the shell, status and header

In `main`, before the window content, add `content := container.NewStack()` and a `show` function. `show` takes one `fyne.CanvasObject`, calls `content.RemoveAll()`, adds the screen, then calls `content.Refresh()`. This is the closure from Lesson 20; `RemoveAll` is what stops screens stacking.

Add `placeholder(title, text string) fyne.CanvasObject`: a centred vertical box with a bold centred title label and a body label.

Add `nav := container.NewVBox(...)` with three buttons. **Library** calls `show(libraryScreen())`. **Search** calls `show(placeholder("Search", "Sources arrive in Book 4."))`. **Settings** calls `show(placeholder("Settings", "Settings arrive in Book 5."))`.

Add `theme` to the imports now; this pass uses it. Add `sideBG := canvas.NewRectangle(theme.Color(theme.ColorNameMenuBackground))`, set its minimum size to 220 by 0, and make `sidebar := container.NewStack(sideBG, container.NewPadded(nav))`. The buttons sit over the rectangle.

Add `status := widget.NewLabel("Ready")`. This lives outside `show`, so it keeps its text when the screen changes.

Add `var load *widget.Button` and then `load = widget.NewButtonWithIcon("Load covers", theme.ViewRefreshIcon(), func() { load.Disable() })`. The separate declaration lets the callback see the button it belongs to. Do not start the goroutine yet.

Add `title := widget.NewLabelWithStyle("Yomu", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})` and `header := container.NewPadded(container.NewBorder(nil, nil, title, load, nil))`. A border takes top, bottom, left, right, centre; two `nil` values mean no top and no bottom, so the row stays one line tall.

Call `show(libraryScreen())`, then set the window content to `container.NewBorder(header, status, sidebar, nil, content)`. Keep the 1200 by 800 resize, the centring and `ShowAndRun` from Lesson 19.

**Run:** `go run .`. **See:** the header has Yomu on the left and Load covers on the right. The sidebar has three buttons, each changes the centre, and the status bar says Ready. Click Load covers: it greys out and stays grey. That is pass 2 working; pass 3 adds the way back.

### Pass 3: slow work, then the hand-back

Add `time` to the imports now. Inside the Load covers callback, after `load.Disable()`, add `status.SetText("Loading...")`. Then start a goroutine with `go func() { ... }()`. Inside it, call `time.Sleep(800 * time.Millisecond)`, then call `fyne.Do` with a function that sets the status to `6 covers ready` and calls `load.Enable()`. The goroutine touches no widget itself; every widget line is inside `fyne.Do`.

**Run:** `go run .`. **See:** Loading... appears, the button greys out, and after about a second the status reads 6 covers ready and the button works again. Click Search during the wait: the centre changes at once, then the status updates. That proves the window never blocked.

### Final check: the whole shell

Compare your file against the checks below and against the three passes. If a line is missing, add it; if your version differs but passes every check, keep yours.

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

### Step 1: one goroutine owns the widgets

Fyne runs one event loop. That loop draws the window, reads clicks and runs every button callback. A callback is therefore allowed to touch widgets: it is already on the loop's goroutine. This is the rule behind the whole lesson.

The `go` keyword starts a second goroutine. That goroutine runs beside the loop, not on it. If it calls `status.SetText` directly, two goroutines write the same widget state with no lock, and the window can freeze, draw half a frame or crash. The compiler cannot see the mistake, because both calls look correct.

### Step 2: the hand-back

`fyne.Do` is the bridge. It takes a function, puts it in the loop's queue and returns at once, so the slow goroutine keeps going. The loop runs the function later, on the one goroutine that may touch widgets. `fyne.DoAndWait` does the same but waits for the function to finish; use it only when the next line needs the result. A sleep or a scan does not need it.

### Step 3: state that outlives a screen

The status label lives outside `show` because it belongs to the window, not to one screen. A label made inside `show` is a new widget on every click, so its text starts at `Ready` again and the load result disappears. The same idea keeps `content` outside the screens: it is the one stack that survives a screen change.

`var load *widget.Button` breaks a loop in the code. The callback needs the button, and the button needs the callback. One short declaration cannot name itself. Declaring the variable first gives the closure something to capture, and the assignment fills it before any click can run.

A useful habit is to ask one question about every line in a `go` block: does it touch a widget? If the answer is yes, that line belongs inside `fyne.Do`. Lines that read files, wait on a network or compute values stay outside. That one question catches the mistake before the race appears, because a race can pass every test you run on a quiet machine and fail on a reader's laptop.

The passes follow the data: first the covers and their cards, then the shell that holds them, then the slow work and its hand-back. Each pass builds on a screen you can already see, so a mistake shows up in the pass that caused it.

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
