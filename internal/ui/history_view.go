//go:build !js && !wasm
// +build !js,!wasm

package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

func NewHistoryView(window fyne.Window) fyne.CanvasObject {
	return widget.NewLabel("History MihonGo - To be implemented")
}
