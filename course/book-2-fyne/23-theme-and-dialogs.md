# 23. Theme and dialogs

**Time:** 40 minutes.
**Builds on:** [Lesson 22 ,  Images and covers](22-images-and-covers.md). You need: the two cards, and the import block that Fyne needs.

## What you build

![23-theme-and-dialogs](../images/23-theme-and-dialogs.png)

Every widget asks the same questions before it draws. What colour is the background here? What colour is the text? What font, what icon, what padding? The answers come from a **theme**.

Fyne's default theme is grey and blue. Yomu needs its own accent, one colour that marks the action you want the user to take. You will change that one colour and leave every other answer to the default theme.

The other half of the lesson is a **dialog**. A dialog is a small panel that opens over the window, shows a message and waits for the user to close it. It has to know which window to sit in front of, so it takes a parent.

Your app already has this shape: `internal/ui/theme.go` holds the accent and the sizes. `internal/ui/settings.go` holds the buttons and dialogs that use them.

## Type this

A theme in Fyne is an [interface](../reference/glossary.md#interface) named `fyne.Theme`. It has four methods: `Color`, `Font`, `Icon`, `Size`. Any type with those four methods is a theme, and Go does not ask for a declaration to prove it.

The lab defines `yomuTheme`, a struct with no fields. It answers one colour question itself and forwards the other three methods to `theme.DefaultTheme()`. Forwarding matters: the default theme already handles light and dark mode, and a theme that returns fixed colours loses one of the two. Without forwarding, dark mode breaks: the page stays light while the system asks for dark, and the text loses contrast.

`app.NewWithID` gives the app a stable name. Fyne stores window size and preferences under that name, so the same ID keeps your settings between runs.

```go
package main

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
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

func main() {
	a := app.NewWithID("com.example.yomu")
	a.Settings().SetTheme(yomuTheme{})
	w := a.NewWindow("Yomu")

	about := widget.NewButtonWithIcon("About", theme.InfoIcon(), func() {
		dialog.ShowInformation("About Yomu", "M0 skeleton", w)
	})
	add := widget.NewButtonWithIcon("Add series", theme.ContentAddIcon(), func() {})
	add.Importance = widget.HighImportance

	w.SetContent(container.NewCenter(container.NewVBox(about, add)))
	w.Resize(fyne.NewSize(400, 300))
	w.ShowAndRun()
}
```

## Run this

```bash
go run .
```

## See this

```text
a 400 by 300 window titled Yomu
two buttons in the middle: About, then Add series
Add series uses an orange-red fill
click About: a dialog titled About Yomu, text M0 skeleton
close the dialog: the window is usable again
switch the system to dark mode: text stays readable
```

## How it works

### Step 1: a type with the right methods

```go
type yomuTheme struct{}
```

The braces are empty. The type holds no data, because every answer is either a constant or a call to the default theme. A theme does not need fields to be useful.

Add a field the day a method reads it. A field on this type now would be dead weight, and a reader would look for the method that sets it.

### Step 2: the colour method

```go
func (yomuTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	if name == theme.ColorNamePrimary {
		return color.NRGBA{R: 0xE8, G: 0x5D, B: 0x44, A: 0xFF}
	}
	return theme.DefaultTheme().Color(name, variant)
}
```

The receiver is `(yomuTheme)` with no variable name, because the method never reads the value. That is legal and keeps the signature honest.

`name` says which colour Fyne wants: background, foreground, primary, error, disabled, and so on. `variant` says whether the app is in light or dark mode right now.

The `if` catches one name. Every other name goes to the default theme with the same two arguments. Passing `variant` through is what keeps dark mode working: the default theme has a dark answer for each name.

### Step 3: the three methods that only forward

```go
func (yomuTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}
```

`Font`, `Icon` and `Size` have to exist for the type to be a theme. They do nothing except ask the default theme. That is a complete answer, and it means the app has one place to change later when it needs a custom font.

`fyne.Resource`, `fyne.TextStyle`, `fyne.ThemeIconName` and `fyne.ThemeSizeName` are all names from the Fyne package. None of them needs your code to define it.

Return a fixed colour from any of the three and the app loses dark mode. A hard-coded font size also ignores the system text scale, so a person who set large text gets small text. Forwarding costs three short methods and keeps both.

### Step 4: set the theme before the widgets

```go
a.Settings().SetTheme(yomuTheme{})
```

`yomuTheme{}` builds a value of the empty struct. `SetTheme` stores it on the app settings. Every widget asks the settings for the current theme when it draws.

The order matters. A widget reads colours while it is created, so a theme set after the buttons exists leaves those buttons on the old colours until something refreshes them. Set the theme first, then build.

### Step 5: importance is a request, not a colour

```go
add.Importance = widget.HighImportance
```

A button does not know about orange. It has an importance level, and the theme decides what that level looks like. `HighImportance` maps to the primary colour. `MediumImportance` is the default. `DangerImportance` is for actions that remove something.

This is why one line in `Color` changes every highlighted button, focus ring and selected row at once.

Swap the two importances and the delete button becomes the loudest control on the screen, which sends the user to the wrong action.

### Step 6: the dialog needs a parent

```go
dialog.ShowInformation("About Yomu", "M0 skeleton", w)
```

The first two arguments are the title and the message. The third is the window that owns the dialog. `w` is that window.

A dialog with `nil` as its parent has no place to appear. Some platforms draw it anyway, behind the window, where the user cannot see it. Pass the window.

`ShowInformation` is one of four helpers: `ShowInformation`, `ShowError`, `ShowConfirm` and `ShowCustom`. The first two take a message. `ShowConfirm` takes a callback, because it has two buttons and one of them has to do something.

### One accent, one place

The hex value lives in `Color` and nowhere else. If a button needs the accent, it asks for `HighImportance`. If a border needs it, it asks for `ColorNamePrimary`. When the design changes, you edit one line and every use follows.

Hex codes copied into `canvas.NewRectangle` calls in the screens break that rule. They do not follow dark mode, and they drift from the theme.

## Your turn

1. Change the accent to green: `R: 0x3E, G: 0x7A, B: 0x5B`. **Check:** `Add series` and the focus ring turn green, while the window background and text keep the default colours.
2. Add a `Delete` button with `widget.DangerImportance`. Its callback calls `dialog.ShowError(errors.New("not yet"), w)`, and you add `"errors"` to the import block. **Check:** the button uses the danger colour, and clicking it opens an error dialog that says `not yet`.
3. Move the four theme methods into a new file `theme.go` in the same folder, and keep `main.go` for the widgets. **Check:** `go build ./...` still passes and `main.go` no longer contains `yomuTheme`.
4. Run the app in dark mode, then in light mode. **Check:** body text and background stay distinct in both, and the green accent is visible in both.

## Check your work

- [ ] Only `ColorNamePrimary` returns your own colour.
- [ ] `SetTheme` runs before the first widget is created.
- [ ] Every dialog receives `w` as its parent.
- [ ] `Delete` uses `DangerImportance`, not `HighImportance`.

## If it fails

- **Text vanishes in dark mode:** `Color` returns a fixed colour for every name. Return your own value for the primary name only, and pass the rest to the default theme.
- **`cannot use yomuTheme{} as fyne.Theme`:** one of the four methods is missing or has a different signature. Compare each line with the lab.
- **The dialog opens behind the window:** the parent is `nil`. Pass `w`.
- **The accent does not change:** `SetTheme` runs after the widgets are built. Move it above `NewWindow`, or call `Refresh` on the affected widgets.
- **`undefined: errors`:** the import block has no `"errors"`. Add it in the standard library group.

## Next

[Lesson 24 ,  Background work and M0](24-background-and-m0.md)


## Try it

Change one value in the example and re-run. Notice what changes.
