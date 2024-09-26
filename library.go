package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
)

func ShowLibrary() fyne.CanvasObject {
	// Create a grid layout for manga covers
	grid := container.NewGridWithColumns(4)

	// TODO: Load manga covers from your library
	// For now, we'll use placeholders
	for i := 0; i < 12; i++ {
		coverImage := canvas.NewImageFromFile("path/to/placeholder.png")
		coverImage.FillMode = canvas.ImageFillOriginal
		grid.Add(coverImage)
	}

	// Create a scroll container for the grid
	scroll := container.NewScroll(grid)
	// Optionally, add padding and spacing
	scroll.Content = container.NewPadded(grid)

	return scroll
}
