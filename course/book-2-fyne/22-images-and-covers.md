# 22. Images and covers

**Time:** 45 minutes.
**Builds on:** [Lesson 21 ,  Grids and scrolling](21-grids-and-scrolling.md). You need: `coverCard`, the `cover` struct and the grid inside `VScroll`.

## What you build

![22-images-and-covers](../images/22-images-and-covers.png)

Lesson 21 put a coloured rectangle in every card. The colour marks the spot where art belongs. It is not art.

A cover is an image. It comes from bytes. Those bytes arrive in one of two ways. They can be built into the program, or read from a file when the program starts. The first kind is a **resource**. The second kind is a file path, and it fails when the file is missing.

The lab shows one image inside one card. The same widget goes into `card.go` and `library.go`, where your real covers are drawn. That widget is `canvas.Image`.

## Type this

`canvas.NewImageFromResource` takes a `fyne.Resource` and returns a `*canvas.Image`. A resource is a name plus the bytes of a file. Fyne ships a few, and `theme.FyneLogo()` is one of them. Because the bytes are in the module, no file has to exist on disk.

An image also has a **fill mode**. The mode decides what happens when the space given to the image and the shape of the picture do not match. Stretch fills the space and may distort the picture. Contain fits the picture inside the space and keeps its shape. Original draws at the picture's own size.

A cover must keep its shape, so the lab uses Contain. Contain leaves empty space when the picture is narrower than the box. Stretch fills the box and distorts the art, which is the wrong result for a face.

Without `SetMinSize` the image reports a size of zero, and the card collapses to a strip before any art appears. The lab sets the size first, then builds the card. Replace `main.go` with this.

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

## Run this

```bash
go run .
```

## See this

```text
a 500 by 500 window titled Yomu
one card in the middle
title Yomu, subtitle M0 skeleton
the title and subtitle, with the Fyne logo below them, square, not stretched
resize the window: the card keeps its size and stays centred
```

## How it works

### Step 1: the resource

```go
image := canvas.NewImageFromResource(theme.FyneLogo())
```

`theme.FyneLogo()` returns a `fyne.Resource`. A resource is a small [interface](../reference/glossary.md#interface) with two methods: one returns the name, the other returns the bytes. The logo is compiled into the Fyne module, so the call always succeeds.

The name `image` is your variable, and it also names a standard package. Keep the two apart when you import one. In the app, the field is called `art` or `picture` to avoid confusion.

### Step 2: the fill mode

```go
image.FillMode = canvas.ImageFillContain
```

`FillMode` is a field on the image, and it is set after the image exists. The zero value of the field is Stretch, which distorts. That default is the reason this line is not optional.

| Mode | What it does | When to use it |
|---|---|---|
| `ImageFillStretch` | Fills the box, changes the aspect ratio | Background art that may be cropped |
| `ImageFillContain` | Fits inside the box, keeps the aspect ratio | Covers |
| `ImageFillOriginal` | Draws at the picture's own pixel size | Icons and small art |

Contain leaves empty space when the picture is narrower than the box. That space is visible, and it is the cost of keeping the shape.

Leave `FillMode` alone and the zero value is `ImageFillStretch`. A tall cover then comes out wide and flat. That default is the reason the assignment is not optional: forget it once and every cover in the grid is wrong.

### Step 3: the minimum size

```go
image.SetMinSize(fyne.NewSize(180, 180))
```

An image can report a size of zero when it has no pixels. A card asks its content for a minimum size, and a zero answer collapses the card to a thin strip. `SetMinSize` gives the layout a number to work with.

The number does not force the image to grow. It sets the smallest size the image accepts. The card still decides the rest.

Leave it out and the card shrinks to a strip the height of its title, which breaks the look of the grid rather than showing a small cover.

### Step 4: the card

```go
card := widget.NewCard("Yomu", "M0 skeleton", image)
```

`NewCard` takes a title, a subtitle and one content object. It draws the title above the content and the subtitle below it. Passing `nil` as the third argument gives a card with no content, which is useful while you build the rest.

That third argument is the only content. Put a label there by mistake and the card draws text where a picture belongs, which is the wrong widget for a cover.

### Step 5: the centre

```go
w.SetContent(container.NewCenter(card))
```

`NewCenter` puts one object in the middle of the space it is given. Without it the card would sit in the top left corner at its minimum size. The card does not fill the window, and that is correct: a single card is not a grid.

Resize the window and the card stays the same size, in the middle. The centre container moves it, and the card keeps the size its content asked for. That is the behaviour a grid needs too: fixed cells that move, not cells that stretch.

### When the image comes from a file

A real cover is a file, not a resource built into the program. The call is:

```go
art := canvas.NewImageFromFile("covers/blue-hour.jpg")
```

The path is relative to the folder where you run the program. If the file is missing, Fyne logs an error and draws nothing. The card still appears, with blank art. That silent blank is the reason Book 3 adds a cover loader with a cache and a fallback image.

Resources are the safer start. They travel with the binary, so moving the program to another folder does not break the picture.

## Your turn

1. Add a second card whose image is `theme.AccountIcon()`. **Check:** the window shows two cards, and the second one draws the account icon instead of the logo.
2. Put both cards in `container.NewHBox(...)`. **Check:** the cards sit in one row, the logo card on the left.
3. Set the account icon's minimum size to `180, 180` and keep Contain. **Check:** the icon sits inside a 180 by 180 box and its shape is unchanged.
4. Change the logo's fill mode to `ImageFillStretch` and resize the window to a wide, short shape. **Check:** the logo distorts, which shows why Contain is the default for covers. Set it back.

## Check your work

- [ ] Each card has a title, a subtitle and an image.
- [ ] Both images use `ImageFillContain`.
- [ ] Both images have a minimum size, so neither card collapses.
- [ ] The two cards sit in one horizontal row.

## If it fails

- **`undefined: canvas.ImageFillContain`:** the import of `fyne.io/fyne/v2/canvas` is missing.
- **The image is blank:** the resource or file does not exist. Start with `theme.FyneLogo()` to prove that the card and the layout work.
- **The image is stretched:** `FillMode` is still Stretch. Set it to `ImageFillContain` after the image is created.
- **The card is a thin strip:** the image has no minimum size. Call `SetMinSize` before you build the card.
- **The cards stack vertically:** the container is `NewVBox`. Use `NewHBox` for one row.

## Next

[Lesson 23 ,  Theme and dialogs](23-theme-and-dialogs.md)


## Try it

Change one value in the example and re-run. Notice what changes.
