//go:build desktop
// +build desktop

package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
)

func NewMainView() fyne.CanvasObject {
	// For now, we'll use a placeholder image
	image := canvas.NewImageFromResource(theme.FyneLogo())
	image.FillMode = canvas.ImageFillOriginal
	image.SetMinSize(fyne.NewSize(200, 200))

	return image
}
