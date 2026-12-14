# 22. Images and covers

**Time:** 45 minutes.

A cover is an image. Fyne can show an image from a resource or from a file. A **resource** is bytes that are built into the program. A file is read at runtime. A canvas image is a drawable box that holds the picture and a fill rule.

You will put an image in a card.

The reference app's cover data is in `internal/cover/cover.go`; the image widget is the Fyne side.

## Type this

Replace `main.go` with this:

```go
package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func main() {
	a := app.New()
	w := a.NewWindow("Yomu")

	image := canvas.NewImageFromResource(theme.FyneLogo())
	image.FillMode = canvas.ImageFillContain
	image.SetMinSize(fyne.NewSize(180, 180))

	card := widget.NewCard("Yomu", "M0 skeleton", image)

	w.SetContent(container.NewCenter(card))
	w.Resize(fyne.NewSize(500, 500))
	w.ShowAndRun()
}
```

Run it:

```bash
go run .
```

You should see the Fyne logo inside a card, with the title `Yomu` and the subtitle `M0 skeleton`. Resize the window. The image keeps its shape and stays inside the card.

## Why it works

```go
canvas.NewImageFromResource(theme.FyneLogo())
```

`theme.FyneLogo()` returns a `fyne.Resource`: a name and some bytes. The logo is part of the Fyne module, so you do not need a file. `NewImageFromResource` makes a canvas image from it.

```go
image.FillMode = canvas.ImageFillContain
```

An image has a fill mode:

| Mode | What it does |
|---|---|
| `ImageFillStretch` | fills the space, may distort |
| `ImageFillContain` | fits inside, keeps the shape |
| `ImageFillOriginal` | uses the image's own size |

A cover should not distort. `Contain` is the safe default. It may leave empty space around the image.

```go
image.SetMinSize(fyne.NewSize(180, 180))
```

The card asks its content for a minimum size. The image needs one, or the card can collapse. Set a size close to the cover shape.

```go
widget.NewCard("Yomu", "M0 skeleton", image)
```

The card adds the title and subtitle above the content. The content is the image.

## From a file

A real cover comes from a file. The call is:

```text
image := canvas.NewImageFromFile("covers/blue-hour.jpg")
```

The path is relative to the folder where you run the program. If the file is missing, the image is blank and Fyne logs an error. Book 3 adds a cover loader with a cache.

For now, resources are enough. They also work when the program is moved to another folder.

## Your turn

1. Add a second card with `theme.AccountIcon()` as its image.
   **Check:** the window shows two cards: the Fyne logo card and the account-icon card.
2. Put both cards in `container.NewHBox(...)`.
   **Check:** the two cards sit in one row, with the first card on the left.
3. Run it. The icon is small; set its minimum size to `180, 180` and keep `ImageFillContain`.
   **Check:** the account icon fills the 180×180 box without stretching into a different shape.

## Check your work

- [ ] Both cards have a title, a subtitle and an image.
- [ ] The two cards are in one horizontal row.
- [ ] Both images use `ImageFillContain`.
- [ ] Each image has a minimum size, so neither card collapses.

## If it fails

- **The image is blank:** the named resource or file does not exist. Use `theme.FyneLogo()` first to prove the card works.
- **The image is stretched:** `FillMode` is `ImageFillStretch`; set it to `ImageFillContain`.
- **The card collapses:** the image has no minimum size. Call `SetMinSize`.
- **The cards stack vertically:** wrap them in `NewHBox`, not `NewVBox`.

## Next

[Lesson 23 — Theme and dialogs](23-theme-and-dialogs.md)
