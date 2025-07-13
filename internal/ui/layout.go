package ui

import (
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/NeroQue/MihonGo/internal/sources"
	"github.com/NeroQue/MihonGo/internal/sources/core"
)

// UI holds the UI state and components
type UI struct {
	*BaseApp
	SourceMgr *sources.Manager
	CurrentUI *fyne.Container

	// State
	searchQuery  string
	currentManga *sources.Manga
	currentPages []sources.Page

	// UI Components
	mainContent *fyne.Container
}

var (
	instance *UI
	once     sync.Once
)

// NewUI creates and returns a new UI instance
func NewUI(window fyne.Window, sourceMgr *sources.Manager) *UI {
	once.Do(func() {
		baseApp := NewBaseApp(window)
		instance = &UI{
			BaseApp:   baseApp,
			SourceMgr: sourceMgr,
		}

		instance.setupUI()
	})

	return instance
}

// CurrentSource returns the currently selected source
func (u *UI) CurrentSource() core.Source {
	return u.currentSource
}

// SetCurrentSource sets the current source
func (u *UI) SetCurrentSource(source core.Source) {
	u.currentSource = source
}

// setupUI initializes the main UI components
func (u *UI) setupUI() {
	u.mainContent = u.createMainContent()
	u.SetContent(u.mainContent)
}

// createMainContent creates the main application layout
func (u *UI) createMainContent() *fyne.Container {
	// Create the main container with border layout
	mainContainer := container.New(
		newBorderLayout(nil, nil, nil, nil, 10),
		u.createHeader(),
		u.createMainTabs(),
	)

	return mainContainer
}

// createMainTabs creates the main tab container
func (u *UI) createMainTabs() *fyne.Container {
	// Create a container with a label for the Library tab
	libraryContent := container.NewVBox(
		widget.NewLabel("Library content"),
	)

	tabs := container.NewAppTabs(
		container.NewTabItem("Browse", u.createBrowserTab()),
		container.NewTabItem("Library", libraryContent),
	)

	tabs.SetTabLocation(container.TabLocationTop)

	return container.NewPadded(tabs)
}

// createHeader creates the header with source selection and search
func (u *UI) createHeader() *fyne.Container {
	header := container.NewHBox(
		u.createSourceSelect(),
		layout.NewSpacer(),
		u.createSearchBar(),
	)

	return container.NewPadded(header)
}

// createSourceSelect creates the source selection dropdown
func (u *UI) createSourceSelect() *fyne.Container {
	sources := u.SourceMgr.List()
	sourceNames := make([]string, len(sources))
	for i, source := range sources {
		sourceNames[i] = source.Name()
	}

	sourceSelect := widget.NewSelect(sourceNames, func(selected string) {
		// Update current source when selection changes
		for _, source := range sources {
			if source.Name() == selected {
				u.SetCurrentSource(source)
				break
			}
		}
	})

	if len(sourceNames) > 0 {
		sourceSelect.SetSelectedIndex(0)
	}

	return container.NewHBox(
		widget.NewLabel("Source:"),
		sourceSelect,
	)
}

// createSearchBar creates the search bar
func (u *UI) createSearchBar() *fyne.Container {
	searchEntry := widget.NewEntry()
	searchEntry.SetPlaceHolder("Search...")

	searchButton := widget.NewButtonWithIcon("", theme.SearchIcon(), func() {
		u.searchQuery = searchEntry.Text
		// Trigger search
	})

	return container.NewHBox(
		searchEntry,
		searchButton,
	)
}

// createBrowserTab creates the browser tab content
func (u *UI) createBrowserTab() *fyne.Container {
	// This will be implemented with the manga browser
	return container.NewCenter(
		widget.NewLabel("Manga browser will be here"),
	)
}

// borderLayout is a custom layout that positions items at the borders of a container
type borderLayout struct {
	top, bottom, left, right fyne.CanvasObject
	padding                  float32
}

func newBorderLayout(top, bottom, left, right fyne.CanvasObject, padding float32) fyne.Layout {
	return &borderLayout{
		top:     top,
		bottom:  bottom,
		left:    left,
		right:   right,
		padding: padding,
	}
}

func (b *borderLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	// Implement layout logic here
}

func (b *borderLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	// Calculate minimum size
	return fyne.NewSize(0, 0)
}
