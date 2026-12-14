# 23. Theme and dialogs

**Time:** 40 minutes.

A **theme** is the set of colours, fonts, icons and sizes that every widget uses. In Fyne it is an interface with four methods: `Color`, `Font`, `Icon` and `Size`. You will change one colour and keep the rest of the default theme. A **dialog** is a small window that asks for attention or shows a message; it needs a parent window. You will open one too.

The reference app's theme values are in `internal/ui/theme.go`; your Fyne theme mirrors them.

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
   **Check:** the `Add series` button and the focus ring are green; other colours still match the default theme.
2. Add a `Delete` button with `widget.DangerImportance`. `DangerImportance` is the theme's warning colour, used for destructive actions. Its callback opens `dialog.ShowError(errors.New("not yet"), w)`. Add `"errors"` to the imports.
   **Check:** the Delete button uses the danger colour and opens an error dialog with the text `not yet`; closing it returns to the window.
3. Run it in light and dark mode.
   **Check:** body text and background stay distinct in both modes; the green accent remains visible.

## Check your work

- [ ] Only `ColorNamePrimary` is overridden.
- [ ] `SetTheme` runs before the widgets are built.
- [ ] The dialog receives `w` as its parent.
- [ ] The Delete button uses `DangerImportance`, not `HighImportance`.

## If it fails

- **The text disappears in dark mode:** `Color` returns a fixed colour for every name. Pass other names to the default theme with the same variant.
- **The dialog opens behind the window:** the parent is `nil` or the wrong window; pass `w`.
- **The accent does not change:** `SetTheme` runs after the widgets are drawn. Set it first, or refresh every affected widget.
- **`errors` is undefined:** add `"errors"` to the import block.

## Next

[Lesson 24 — Background work and M0](24-background-and-m0.md)
