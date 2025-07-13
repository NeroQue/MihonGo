//go:build !js && !wasm
// +build !js,!wasm

package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"github.com/NeroQue/MihonGo/internal/library"
	"github.com/NeroQue/MihonGo/internal/sources"
)

// MainView represents the main content area of the application
type MainView struct {
	content    *container.AppTabs
	searchView *SearchView
	// Add other views here as needed
}

// NewMainView creates a new main view with search and other content areas
func NewMainView(window fyne.Window, sourceManager *sources.Manager, library *library.Library) *MainView {
	mv := &MainView{
		content: container.NewAppTabs(),
	}

	// Create search view
	mv.searchView = NewSearchView(window, sourceManager, library)

	// Add tabs
	mv.content.Append(container.NewTabItem("Search", mv.searchView.Content()))
	// Add more tabs as needed

	return mv
}

// Content returns the main view's content
func (mv *MainView) Content() fyne.CanvasObject {
	return mv.content
}
