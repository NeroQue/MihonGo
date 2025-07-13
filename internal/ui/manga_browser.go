package ui

import (
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/NeroQue/MihonGo/internal/sources/core"
)

type MangaBrowser struct {
	app        *UI
	content    *fyne.Container
	sourceList *widget.Select
	searchBar  *widget.Entry
	results    *fyne.Container
}

func NewMangaBrowser(app *UI) *MangaBrowser {
	browser := &MangaBrowser{
		app:     app,
		content: container.NewVBox(),
	}

	browser.setupUI()
	return browser
}

func (b *MangaBrowser) setupUI() {
	// Create source selection
	b.createSourceSelector()

	// Create search bar
	b.createSearchBar()

	// Create results grid
	b.results = container.NewVBox()
	scroll := container.NewVScroll(b.results)
	scroll.SetMinSize(fyne.NewSize(800, 600))

	// Add all components to content
	b.content.Add(container.NewVBox(
		b.sourceList,
		b.searchBar,
		widget.NewSeparator(),
		scroll,
	))
}

func (b *MangaBrowser) createSourceSelector() {
	// Get available sources
	sources := b.app.SourceMgr.List()
	sourceNames := make([]string, len(sources))
	sourceMap := make(map[string]core.Source)

	for i, source := range sources {
		sourceNames[i] = source.Name()
		sourceMap[source.Name()] = source
	}

	b.sourceList = widget.NewSelect(sourceNames, func(selected string) {
		if source, ok := sourceMap[selected]; ok {
			b.app.currentSource = source
			// Trigger search when source changes
			b.performSearch()
		}
	})

	// Select first source by default
	if len(sourceNames) > 0 {
		b.sourceList.SetSelected(sourceNames[0])
	}
}

func (b *MangaBrowser) createSearchBar() {
	b.searchBar = widget.NewEntry()
	b.searchBar.SetPlaceHolder("Search manga...")
	b.searchBar.OnChanged = func(query string) {
		// TODO: Add debounce
		b.performSearch()
	}

	// Add search button
	searchButton := widget.NewButtonWithIcon("", theme.SearchIcon(), func() {
		b.performSearch()
	})

	// Container for search bar and button
	searchContainer := container.NewBorder(nil, nil, nil, searchButton, b.searchBar)
	b.content.Add(searchContainer)
}

func (b *MangaBrowser) performSearch() {
	if b.app.currentSource == nil {
		return
	}

	query := b.searchBar.Text

	// Clear previous results
	b.results.Objects = nil

	// Show loading indicator
	loading := widget.NewProgressBarInfinite()
	b.results.Add(loading)

	// Perform search in a goroutine
	go func() {
		mangaList, err := b.app.currentSource.Search(query)
		if err != nil {
			log.Printf("Search failed: %v", err)
			// Queue UI update on the main thread
			b.app.Window().Content().Refresh()
			return
		}

		// Update results on the main thread
		b.app.Window().Content().Refresh()
		b.updateResults(mangaList)
	}()
}

func (b *MangaBrowser) updateResults(mangaList []core.Manga) {
	// Clear loading indicator
	b.results.Objects = nil

	// Create a grid layout for results
	grid := container.NewGridWithColumns(3)

	for _, manga := range mangaList {
		mangaCard := b.createMangaCard(manga)
		grid.Add(mangaCard)
	}

	b.results.Add(grid)
}

func (b *MangaBrowser) createMangaCard(manga core.Manga) fyne.CanvasObject {
	// Create a card for each manga
	_ = widget.NewCard(
		manga.Title,
		"",
		// TODO: Add cover image
		widget.NewLabel(manga.Description),
	)

	// Make the card clickable
	return container.NewPadded(
		widget.NewButton("", func() {
			b.showMangaDetails(manga)
		}),
	)
}

func (b *MangaBrowser) showMangaDetails(manga core.Manga) {
	// Create a new window or dialog to show manga details
	details, err := NewOnlineMangaDetails(b.app.Window(), b.app, manga)
	if err != nil {
		log.Printf("Error creating manga details: %v", err)
		return
	}

	// Show in a new window or replace current content
	// For now, we'll replace the current content
	b.content.Objects = []fyne.CanvasObject{details.Content()}
}

func (b *MangaBrowser) showError(err error) {
	dialog.ShowError(err, b.app.Window())
}

// Render returns the root container of the manga browser
func (b *MangaBrowser) Render() fyne.CanvasObject {
	return b.content
}
