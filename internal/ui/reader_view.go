package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"github.com/NeroQue/MihonGo/internal/library"
	"github.com/NeroQue/MihonGo/internal/reader"
)

func ShowReaderView(window fyne.Window, manga *library.Manga) {
	readerWindow := fyne.CurrentApp().NewWindow("MihonGo - " + manga.Name)

	reader, err := reader.New(manga)
	if err != nil {
		dialog.ShowError(err, window)
		return
	}

	image := canvas.NewImageFromFile(reader.CurrentPagePath())
	image.FillMode = canvas.ImageFillContain

	updateImage := func() {
		image.File = reader.CurrentPagePath()
		image.Refresh()
	}

	prevButton := widget.NewButton("Previous", func() {
		if reader.PreviousPage() {
			updateImage()
		}
	})

	nextButton := widget.NewButton("Next", func() {
		if reader.NextPage() {
			updateImage()
		}
	})

	controls := container.NewHBox(prevButton, nextButton)
	
	content := container.NewBorder(nil, controls, nil, nil, image)

	readerWindow.SetContent(content)
	readerWindow.Resize(fyne.NewSize(800, 600))

	readerWindow.Canvas().SetOnTypedKey(func(key *fyne.KeyEvent) {
		switch key.Name {
		case fyne.KeyLeft:
			if reader.PreviousPage() {
				updateImage()
			}
		case fyne.KeyRight:
			if reader.NextPage() {
				updateImage()
			}
		}
	})

	readerWindow.Show()
}
