//go:build !js && !wasm
// +build !js,!wasm

package ui

import (
	"fmt"
	"image/color"
	"log"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/NeroQue/MihonGo/internal/library"
	"github.com/NeroQue/MihonGo/internal/sources"
	"github.com/NeroQue/MihonGo/internal/sources/core"
)

// SearchView handles the manga search functionality
type SearchView struct {
	window        fyne.Window
	content       *fyne.Container
	sourceManager *sources.Manager
	library       *library.Library
	sourceSelect  *widget.Select
	searchEntry   *widget.Entry
	searchBtn     *widget.Button
	resultsList   *widget.List
	statusLabel   *widget.Label

	searchResults []core.Manga
	searchDone    chan struct{} // Channel to signal when search is complete
}

// NewSearchView creates a new search view
func NewSearchView(window fyne.Window, sourceManager *sources.Manager, library *library.Library) *SearchView {
	sv := &SearchView{
		window:        window,
		sourceManager: sourceManager,
		library:       library,
		content:       container.NewVBox(),
		searchDone:    make(chan struct{}, 1),
	}

	sv.setupUI()
	return sv
}

// Content returns the search view's content
func (sv *SearchView) Content() fyne.CanvasObject {
	return sv.content
}

func (sv *SearchView) setupUI() {
	// Source selection
	sourcesList := sv.sourceManager.List()
	var validSourceNames []string
	sourceMap := make(map[string]core.Source)

	for _, source := range sourcesList {
		name := source.Name()
		if name != "" {
			validSourceNames = append(validSourceNames, name)
			sourceMap[name] = source
		}
	}

	if len(validSourceNames) == 0 {
		sv.statusLabel = widget.NewLabel("No sources available. Please check your internet connection or source configuration.")
		sv.statusLabel.Wrapping = fyne.TextWrapWord
		sv.content.Add(widget.NewLabelWithStyle("Search Manga", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}))
		sv.content.Add(sv.statusLabel)
		return
	}

	sv.sourceSelect = widget.NewSelect(validSourceNames, func(selected string) {
		// Source changed, clear results
		sv.searchResults = nil
		if sv.resultsList != nil {
			sv.resultsList.Refresh()
		}
		if sv.statusLabel != nil {
			sv.statusLabel.SetText("Source changed. Enter a search term to search.")
		}
	})

	// Set the first valid source as selected
	if len(validSourceNames) > 0 {
		sv.sourceSelect.SetSelected(validSourceNames[0])
	}

	// Search bar
	sv.searchEntry = widget.NewEntry()
	sv.searchEntry.SetPlaceHolder("Search for manga...")
	sv.searchEntry.OnSubmitted = func(query string) {
		sv.performSearch(query)
	}

	// Search button
	sv.searchBtn = widget.NewButtonWithIcon("Search", theme.SearchIcon(), func() {
		sv.performSearch(sv.searchEntry.Text)
	})

	// Status label
	sv.statusLabel = widget.NewLabel("Select a source and enter a search term")
	sv.statusLabel.Wrapping = fyne.TextWrapWord

	// Search results list with improved layout
	sv.resultsList = widget.NewList(
		func() int {
			return len(sv.searchResults)
		},
		func() fyne.CanvasObject {
			return container.NewHBox(
				widget.NewIcon(theme.DocumentIcon()),
				container.NewVBox(
					widget.NewLabel("Manga title"),
					widget.NewLabel("Description..."),
				),
				layout.NewSpacer(),
				widget.NewButton("Add", nil),
			)
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			if i >= len(sv.searchResults) {
				return
			}

			manga := sv.searchResults[i]
			container := o.(*fyne.Container)

			// Update the icon with async cover loading
			icon := container.Objects[0].(*widget.Icon)
			if manga.CoverURL != "" {
				// Load cover image asynchronously
				go func(coverURL string, iconWidget *widget.Icon) {
					// TODO: Add proper image caching and error handling
					// For now, keep using placeholder
					fyne.Do(func() {
						iconWidget.SetResource(theme.DocumentIcon())
					})
				}(manga.CoverURL, icon)
			} else {
				icon.SetResource(theme.DocumentIcon())
			}

			// Update the title and description
			titleLabel := container.Objects[1].(*fyne.Container).Objects[0].(*widget.Label)
			titleLabel.SetText(manga.Title)
			titleLabel.TextStyle = fyne.TextStyle{Bold: true}

			descLabel := container.Objects[1].(*fyne.Container).Objects[1].(*widget.Label)
			if manga.Description != "" {
				descLabel.SetText(manga.Description)
			} else {
				descLabel.SetText("No description available")
			}
			descLabel.TextStyle = fyne.TextStyle{Italic: true}

			// Update the add button
			addBtn := container.Objects[3].(*widget.Button)
			addBtn.OnTapped = func() {
				sv.onAddManga(manga)
			}
		},
	)

	// Create source selection row
	sourceRow := container.NewHBox(
		widget.NewLabel("Source:"),
		sv.sourceSelect,
	)

	// Create search bar row
	searchBar := container.NewBorder(nil, nil, nil, sv.searchBtn, sv.searchEntry)

	// Assemble the UI
	header := container.NewVBox(
		widget.NewLabelWithStyle("Search Manga", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		sourceRow,
		searchBar,
	)

	// Wrap the results list in a scrollable container and make it expand
	resultsScroll := container.NewVScroll(sv.resultsList)
	resultsScroll.SetMinSize(fyne.NewSize(0, 400)) // Set a reasonable minimum height

	sv.content.Objects = nil
	sv.content.Add(header)
	sv.content.Add(sv.statusLabel)
	sv.content.Add(resultsScroll)
}

func (sv *SearchView) performSearch(query string) {
	if strings.TrimSpace(query) == "" {
		sv.statusLabel.SetText("Please enter a search term")
		return
	}

	selectedSource := sv.getSelectedSource()
	if selectedSource == nil {
		sv.statusLabel.SetText("Please select a source")
		return
	}

	sv.statusLabel.SetText("Searching...")
	sv.searchBtn.Disable()

	// Clear previous search results
	sv.searchResults = nil
	sv.resultsList.Refresh()

	go func() {
		log.Printf("Searching for '%s' on source '%s'", query, selectedSource.Name())
		results, err := selectedSource.Search(query)

		// Update the UI with the search results on the main thread
		fyne.Do(func() {
			if err != nil {
				log.Printf("Search error: %v", err)
				if sv.statusLabel != nil {
					sv.statusLabel.SetText(fmt.Sprintf("Error: %v", err))
				}
			} else {
				sv.searchResults = results
				if sv.resultsList != nil {
					sv.resultsList.Refresh()
				}

				if len(results) == 0 {
					if sv.statusLabel != nil {
						sv.statusLabel.SetText("No results found")
					}
				} else {
					if sv.statusLabel != nil {
						sv.statusLabel.SetText(fmt.Sprintf("Found %d results", len(results)))
					}
				}
			}

			if sv.searchBtn != nil {
				sv.searchBtn.Enable()
			}
		})

		sv.searchDone <- struct{}{}
	}()
}

func (sv *SearchView) getSelectedSource() core.Source {
	selectedName := sv.sourceSelect.Selected
	if selectedName == "" {
		return nil
	}

	sourcesList := sv.sourceManager.List()
	for _, source := range sourcesList {
		if source.Name() == selectedName {
			return source
		}
	}
	return nil
}

func (sv *SearchView) onAddManga(manga core.Manga) {
	log.Printf("[onAddManga] Adding manga to library: %s", manga.Title)

	// Create an online manga entry
	onlineManga := &library.OnlineManga{
		ID:          manga.ID,
		Title:       manga.Title,
		Description: manga.Description,
		CoverURL:    manga.CoverURL,
		URL:         manga.URL,
		Status:      manga.Status,
		Authors:     manga.Authors,
		Artists:     manga.Artists,
		Genres:      manga.Genres,
		Source:      sv.getSelectedSource().Name(),
		AddedAt:     time.Now(),
	}

	log.Printf("[onAddManga] Created OnlineManga struct: %+v", onlineManga)

	// Add to library
	err := sv.library.AddOnlineManga(onlineManga)
	if err != nil {
		log.Printf("[onAddManga] Failed to add manga to library: %v", err)
		dialog.ShowError(fmt.Errorf("Failed to add manga to library: %v", err), sv.window)
		return
	}

	log.Printf("[onAddManga] Successfully added manga to library: %s", manga.Title)

	// Save the library asynchronously to avoid UI freeze
	go func() {
		log.Printf("[onAddManga] Saving library state...")
		err := sv.library.Save()
		if err != nil {
			log.Printf("[onAddManga] Failed to save library: %v", err)
			fyne.CurrentApp().SendNotification(&fyne.Notification{
				Title:   "Save Error",
				Content: fmt.Sprintf("Failed to save library: %v", err),
			})
		} else {
			log.Printf("[onAddManga] Library state saved successfully.")
		}
	}()

	dialog.ShowInformation("Success",
		fmt.Sprintf("Added '%s' to your library!", manga.Title),
		sv.window)
}

// AddMangaDialog is a dialog for adding a manga to the library
type AddMangaDialog struct {
	dialog    *widget.PopUp
	manga     core.Manga
	onAddFunc func()
}

// NewAddMangaDialog creates a new add manga dialog
func NewAddMangaDialog(parent fyne.Window, manga core.Manga, onAddFunc func()) *AddMangaDialog {
	d := &AddMangaDialog{
		manga:     manga,
		onAddFunc: onAddFunc,
	}

	// Create dialog content
	titleLabel := widget.NewLabelWithStyle(manga.Title, fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	descLabel := widget.NewLabel(manga.Description)
	descLabel.Wrapping = fyne.TextWrapWord

	// Cover image (placeholder for now)
	cover := canvas.NewRectangle(color.NRGBA{200, 200, 200, 255})
	cover.SetMinSize(fyne.NewSize(120, 180))

	// Form fields
	downloadChapters := widget.NewCheck("Download available chapters", nil)
	downloadChapters.SetChecked(true)

	addButton := widget.NewButton("Add to Library", func() {
		// TODO: Implement adding to library
		d.dialog.Hide()
		if d.onAddFunc != nil {
			d.onAddFunc()
		}
	})

	cancelButton := widget.NewButton("Cancel", func() {
		d.dialog.Hide()
	})

	buttons := container.NewHBox(layout.NewSpacer(), cancelButton, addButton)

	content := container.NewVBox(
		titleLabel,
		container.NewHBox(
			container.NewVBox(cover),
			container.NewVScroll(descLabel),
		),
		downloadChapters,
		buttons,
	)

	d.dialog = widget.NewModalPopUp(
		container.NewVBox(
			content,
		),
		parent.Canvas(),
	)

	return d
}

// Show displays the dialog
func (d *AddMangaDialog) Show() {
	d.dialog.Show()
}

// Hide hides the dialog
func (d *AddMangaDialog) Hide() {
	d.dialog.Hide()
}
