//go:build !js && !wasm
// +build !js,!wasm

package ui

import (
	"fmt"
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
	"github.com/NeroQue/MihonGo/internal/config"
	"github.com/NeroQue/MihonGo/internal/library"
	"github.com/NeroQue/MihonGo/internal/reader"
)

var (
	scale    float32 = 1.0
	minScale float32 = 0.5
	maxScale float32 = 3.0
	scroll   *container.Scroll
)

// mouseableScroll is a custom widget that wraps a scrollable container and adds mouse event handling
type mouseableScroll struct {
	widget.BaseWidget
	content    fyne.CanvasObject
	Moved      func(ev *desktop.MouseEvent)
	Down       func(ev *desktop.MouseEvent)
	Up         func(ev *desktop.MouseEvent)
	isScrolled func(ev *fyne.ScrollEvent)
}

func newMouseableScroll(content fyne.CanvasObject) *mouseableScroll {
	m := &mouseableScroll{content: content}
	m.ExtendBaseWidget(m)
	return m
}

func (m *mouseableScroll) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(m.content)
}

func (m *mouseableScroll) MouseDown(ev *desktop.MouseEvent) {
	if m.Down != nil {
		m.Down(ev)
	}
}

func (m *mouseableScroll) MouseUp(ev *desktop.MouseEvent) {
	if m.Up != nil {
		m.Up(ev)
	}
}

func (m *mouseableScroll) MouseMoved(ev *desktop.MouseEvent) {
	if m.Moved != nil {
		m.Moved(ev)
	}
}

func (m *mouseableScroll) Scrolled(ev *fyne.ScrollEvent) {
	if m.isScrolled != nil {
		m.isScrolled(ev)
	}
}

func ShowReaderView(window fyne.Window, manga *library.Manga, cfg *config.Config) {
	readerWindow := fyne.CurrentApp().NewWindow("MihonGo - " + manga.Name)

	reader, err := reader.New(manga)
	if err != nil {
		dialog.ShowError(err, window)
		return
	}

	pageCounter := widget.NewLabel(fmt.Sprintf("%d/%d", reader.CurrentPageNumber(), reader.TotalPages()))

	updatePageCounter := func() {
		pageCounter.SetText(fmt.Sprintf("%d/%d", reader.CurrentPageNumber(), reader.TotalPages()))
	}

	image := canvas.NewImageFromFile(reader.CurrentPagePath())
	baseWidth := float32(800)  // Set a default width
	baseHeight := float32(600) // Set a default height
	if image.Size().Width > 0 && image.Size().Height > 0 {
		baseWidth = image.Size().Width
		baseHeight = image.Size().Height
	}
	image.FillMode = canvas.ImageFillContain
	image.ScaleMode = canvas.ImageScaleSmooth
	image.Resize(fyne.NewSize(baseWidth, baseHeight))

	updateImage := func() {
		image.File = reader.CurrentPagePath()
		image.Refresh()
		scroll.Offset = fyne.NewPos(0, 0)
		scroll.Refresh()
	}

	prevButton := widget.NewButton("Previous", func() {
		if reader.PreviousPage() {
			updateImage()
			updatePageCounter()
		}
	})

	nextButton := widget.NewButton("Next", func() {
		if reader.NextPage() {
			updateImage()
			updatePageCounter()
		}
	})

	var startPos fyne.Position
	var isDragging bool

	scroll = container.NewScroll(image)

	scrollWrapper := newMouseableScroll(scroll)
	scrollWrapper.Down = func(ev *desktop.MouseEvent) {
		startPos = ev.Position
		isDragging = true
	}
	scrollWrapper.Up = func(ev *desktop.MouseEvent) {
		isDragging = false
	}
	scrollWrapper.Moved = func(ev *desktop.MouseEvent) {
		if isDragging {
			deltaX := startPos.X - ev.Position.X
			deltaY := startPos.Y - ev.Position.Y
			scroll.Offset = fyne.NewPos(
				scroll.Offset.X+deltaX,
				scroll.Offset.Y+deltaY,
			)
			scroll.Refresh()
			startPos = ev.Position
		}
	}

	content := container.NewBorder(
		nil,
		container.NewCenter(pageCounter),
		container.NewCenter(prevButton),
		container.NewCenter(nextButton),
		scrollWrapper,
	)

	readerWindow.SetContent(content)
	readerWindow.Resize(fyne.NewSize(1000, 800))

	var lastMousePos fyne.Position

	scrollWrapper.Moved = func(ev *desktop.MouseEvent) {
		lastMousePos = ev.Position
		if isDragging {
			deltaX := startPos.X - ev.Position.X
			deltaY := startPos.Y - ev.Position.Y
			scroll.Offset = fyne.NewPos(
				scroll.Offset.X+deltaX,
				scroll.Offset.Y+deltaY,
			)
			scroll.Refresh()
			startPos = ev.Position
		}
	}

	zoom := func(factor float32, center fyne.Position) {
		log.Printf("Zoom called with factor: %f", factor)
		oldScale := scale
		scale *= factor
		if scale < minScale {
			scale = minScale
		} else if scale > maxScale {
			scale = maxScale
		}

		log.Printf("New scale: %f", scale)

		newWidth := baseWidth * scale
		newHeight := baseHeight * scale

		// Update both the minimum size and actual size
		image.Resize(fyne.NewSize(newWidth, newHeight))
		image.SetMinSize(fyne.NewSize(newWidth, newHeight))

		if oldScale != scale {
			zoomFactor := scale / oldScale
			centerX := center.X + scroll.Offset.X
			centerY := center.Y + scroll.Offset.Y
			newOffsetX := zoomFactor*centerX - center.X
			newOffsetY := zoomFactor*centerY - center.Y
			scroll.Offset = fyne.NewPos(newOffsetX, newOffsetY)
		}

		// Force refresh of both image and scroll container
		image.Refresh()
		scroll.Refresh()
		scrollWrapper.Refresh()
	}

	scrollWrapper.isScrolled = func(ev *fyne.ScrollEvent) {
		if ev.Scrolled.DY != 0 && !fyne.CurrentDevice().IsMobile() {
			if drv, ok := fyne.CurrentApp().Driver().(desktop.Driver); ok {
				mods := drv.CurrentKeyModifiers()
				if mods&fyne.KeyModifierControl != 0 {
					if ev.Scrolled.DY > 0 {
						zoom(1.25, lastMousePos)
					} else {
						zoom(0.75, lastMousePos)
					}
					return
				}
			}
		}
		scroll.Scrolled(ev)
	}

	navigatePage := func(direction int) {
		// For Right to Left reading:
		// - Left arrow should go to next page
		// - Right arrow should go to previous page
		// For Left to Right reading:
		// - Left arrow should go to previous page
		// - Right arrow should go to next page
		if cfg.ReadingDirection == "Right to Left" {
			if direction < 0 {
				// Left arrow in RTL = next page
				if reader.NextPage() {
					updateImage()
					updatePageCounter()
				}
			} else {
				// Right arrow in RTL = previous page
				if reader.PreviousPage() {
					updateImage()
					updatePageCounter()
				}
			}
		} else {
			// Left to Right reading (default)
			if direction < 0 {
				// Left arrow in LTR = previous page
				if reader.PreviousPage() {
					updateImage()
					updatePageCounter()
				}
			} else {
				// Right arrow in LTR = next page
				if reader.NextPage() {
					updateImage()
					updatePageCounter()
				}
			}
		}
	}

	readerWindow.Canvas().SetOnTypedKey(func(key *fyne.KeyEvent) {
		log.Printf("Key pressed: %v", key.Name)
		switch key.Name {
		case fyne.KeyLeft:
			navigatePage(-1)
		case fyne.KeyRight, fyne.KeySpace:
			navigatePage(1)
		case fyne.KeyUp, fyne.KeyEqual:
			log.Printf("Zoom in triggered")
			zoom(1.25, fyne.NewPos(scroll.Size().Width/2, scroll.Size().Height/2))
		case fyne.KeyDown, fyne.KeyMinus:
			log.Printf("Zoom out triggered")
			zoom(0.75, fyne.NewPos(scroll.Size().Width/2, scroll.Size().Height/2))
		case fyne.Key0:
			scale = 1.0
			image.SetMinSize(fyne.NewSize(baseWidth, baseHeight))
			image.Refresh()
			scroll.Refresh()
		}
	})

	readerWindow.SetOnClosed(func() {
		reader.Close()
	})

	readerWindow.Show()
}
