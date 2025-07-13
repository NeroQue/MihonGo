//go:build !js && !wasm
// +build !js,!wasm

package ui

import (
	"fyne.io/fyne/v2"
)

type FixedSplitLayout struct {
	LeftWidth float32
}

func NewFixedSplitLayout(leftWidth float32) *FixedSplitLayout {
	return &FixedSplitLayout{LeftWidth: leftWidth}
}

func (f *FixedSplitLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	if len(objects) != 2 {
		return
	}

	objects[0].Resize(fyne.NewSize(f.LeftWidth, size.Height))
	objects[0].Move(fyne.NewPos(0, 0))

	objects[1].Resize(fyne.NewSize(size.Width-f.LeftWidth, size.Height))
	objects[1].Move(fyne.NewPos(f.LeftWidth, 0))
}

func (f *FixedSplitLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	if len(objects) != 2 {
		return fyne.NewSize(0, 0)
	}

	leftMin := objects[0].MinSize()
	rightMin := objects[1].MinSize()

	return fyne.NewSize(f.LeftWidth+rightMin.Width,
		fyne.Max(leftMin.Height, rightMin.Height))
}
