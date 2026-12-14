# 23. Theme and dialogs

**Time:** 40 minutes.

A **theme** is the set of colours, fonts, icons and sizes that every widget uses. You will change one colour and keep the rest of the default theme. You will also open a dialog.

## Type this

Replace `main.go` with this:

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

Run it:

```bash
go run .
```

You should see two buttons. `Add series` uses the orange-red accent. Click `About`: a dialog opens with the text `M0 skeleton`. Close it.

## Why it works

```go
type yomuTheme struct{}
```

A theme is a type with four methods. `yomuTheme` has all four, so it satisfies `fyne.Theme`. No `implements` keyword.

```go
func (yomuTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color
```

The receiver has no name because the method does not use the value. `Color` gets a colour name and the current variant (light or dark).

```go
if name == theme.ColorNamePrimary { ... }
return theme.DefaultTheme().Color(name, variant)
```

Only the primary colour changes. Every other colour goes to the default theme, with the same name and variant. That keeps light and dark mode correct.

```go
a.Settings().SetTheme(yomuTheme{})
```

Set the theme before you build widgets. A widget asks the theme for colours when it draws. If you set the theme later, call `Refresh` on the widgets.

```go
add.Importance = widget.HighImportance
```

`HighImportance` uses the primary colour. `DangerImportance` is for destructive actions. The theme decides what "high" looks like.

```go
dialog.ShowInformation("About Yomu", "M0 skeleton", w)
```

A dialog needs a parent window. `w` is the parent. The dialog appears in front of it and blocks input to it until the user closes it.

## One colour, one place

The accent is defined once. Every `HighImportance` button, focus ring and selected item uses it. If you later add a second accent, add one constant or one theme field. Do not scatter hex codes through the widgets.

## Your turn

1. Change the accent to a green: `0x3E, 0x7A, 0x5B`.
2. Add a `Delete` button with `widget.DangerImportance`. Its callback opens `dialog.ShowError(errors.New("not yet"), w)`. Add `"errors"` to the imports.
3. Run it in light and dark mode. Check that the text is readable.

## Check

1. How many methods does `fyne.Theme` have?
2. Why does `Color` pass every other name to the default theme?
3. Why does a dialog need a window?

## Next

[Lesson 24 — Background work and M0](24-background-and-m0.md)
