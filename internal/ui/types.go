package ui

import (
	"fyne.io/fyne/v2"
	"github.com/NeroQue/MihonGo/internal/sources/core"
)

// AppInterface defines the common interface for the application UI components
type AppInterface interface {
	// Window returns the main application window
	Window() fyne.Window
	
	// CurrentSource returns the currently selected source
	CurrentSource() core.Source
	
	// SetContent sets the content of the main window
	SetContent(content fyne.CanvasObject)
	
	// ShowError displays an error message to the user
	ShowError(err error)
}

// BaseApp provides common functionality for UI components
type BaseApp struct {
	window       fyne.Window
	currentSource core.Source
}

// NewBaseApp creates a new BaseApp instance
func NewBaseApp(window fyne.Window) *BaseApp {
	return &BaseApp{
		window: window,
	}
}

// Window returns the main application window
func (a *BaseApp) Window() fyne.Window {
	return a.window
}

// CurrentSource returns the currently selected source
func (a *BaseApp) CurrentSource() core.Source {
	return a.currentSource
}

// SetCurrentSource sets the current source
func (a *BaseApp) SetCurrentSource(source core.Source) {
	a.currentSource = source
}

// SetContent sets the content of the main window
func (a *BaseApp) SetContent(content fyne.CanvasObject) {
	a.window.SetContent(content)
}

// ShowError displays an error message to the user
func (a *BaseApp) ShowError(err error) {
	// TODO: Implement proper error dialog
	fyne.LogError("Application error", err)
}
