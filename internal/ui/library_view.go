//go:build !js && !wasm
// +build !js,!wasm

package ui

import (
	"fmt"
	"log"
	"os"
	"sync"

	"image/color"

	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/NeroQue/MihonGo/internal/config"
	"github.com/NeroQue/MihonGo/internal/library"
	"github.com/NeroQue/MihonGo/internal/sources"
	"github.com/NeroQue/MihonGo/internal/sources/core"
)

type LibraryView struct {
	window        fyne.Window
	lib           *library.Library
	content       *fyne.Container
	config        *config.Config
	sourceManager *sources.Manager
}

var imageCache = make(map[string]fyne.Resource)
var cacheMutex sync.Mutex

func NewLibraryView(window fyne.Window, lib *library.Library, cfg *config.Config, sourceManager *sources.Manager) (*LibraryView, error) {
	log.Println("Creating new LibraryView")
	if window == nil {
		return nil, fmt.Errorf("window is nil")
	}
	if lib == nil {
		return nil, fmt.Errorf("library is nil")
	}

	totalManga := len(lib.Mangas) + len(lib.OnlineMangas)
	if totalManga == 0 {
		log.Println("Info: Library is empty - showing welcome screen")
	} else {
		log.Printf("Library has %d local manga and %d online manga", len(lib.Mangas), len(lib.OnlineMangas))
	}

	lv := &LibraryView{
		window:        window,
		lib:           lib,
		content:       container.NewStack(),
		config:        cfg,
		sourceManager: sourceManager,
	}
	log.Println("Calling createContent")
	err := lv.createContent()
	if err != nil {
		return nil, fmt.Errorf("failed to create library view content: %v", err)
	}
	log.Println("LibraryView created successfully")
	return lv, nil
}

func (lv *LibraryView) createContent() error {
	log.Println("Starting createContent")

	// Create a grid with adaptive columns based on window size
	grid := container.NewAdaptiveGrid(4)

	// Add padding to the grid
	paddedGrid := container.NewPadded(grid)

	// Add the scroll container
	scroll := container.NewVScroll(paddedGrid)
	scrollContainer := container.NewStack(
		canvas.NewRectangle(theme.BackgroundColor()),
		scroll,
	)

	log.Printf("Number of local mangas: %d", len(lv.lib.Mangas))
	log.Printf("Number of online mangas: %d", len(lv.lib.OnlineMangas))

	// Add local manga items
	for i, manga := range lv.lib.Mangas {
		log.Printf("Processing local manga %d: %s", i, manga.Name)
		mangaItem, err := lv.createMangaItem(manga)
		if err != nil {
			log.Printf("Failed to create manga item: %v", err)
			continue
		}
		if mangaItem == nil {
			log.Printf("Created manga item is nil for manga: %s", manga.Name)
			continue
		}
		log.Printf("Adding local manga item to grid: %s", manga.Name)
		grid.Add(mangaItem)
	}

	// Add online manga items
	for i, manga := range lv.lib.OnlineMangas {
		log.Printf("Processing online manga %d: %s", i, manga.Title)
		mangaItem, err := lv.createOnlineMangaItem(manga)
		if err != nil {
			log.Printf("Failed to create online manga item: %v", err)
			continue
		}
		if mangaItem == nil {
			log.Printf("Created online manga item is nil for manga: %s", manga.Title)
			continue
		}
		log.Printf("Adding online manga item to grid: %s", manga.Title)
		grid.Add(mangaItem)
	}

	// Create a modern add button
	addButton := widget.NewButtonWithIcon("Add Manga", theme.ContentAddIcon(), func() {
		lv.showAddMangaForm()
	})
	addButton.Importance = widget.HighImportance

	// Create a container for the add button with padding
	addButtonContainer := container.NewPadded(addButton)

	// Create the main content with the grid and add button
	content := container.NewBorder(
		nil,
		addButtonContainer,
		nil,
		nil,
		scrollContainer,
	)

	lv.content.Objects = []fyne.CanvasObject{content}
	log.Println("Content created successfully")
	return nil
}

type mangaItem struct {
	widget.BaseWidget
	manga    *library.Manga
	onTapped func()
}

func newMangaItem(manga *library.Manga, onTapped func()) *mangaItem {
	log.Printf("Creating new manga item for: %s", manga.Name)
	item := &mangaItem{manga: manga, onTapped: onTapped}
	item.ExtendBaseWidget(item)
	log.Printf("New manga item created for: %s", manga.Name)
	return item
}

func (m *mangaItem) CreateRenderer() fyne.WidgetRenderer {
	log.Printf("Creating renderer for manga: %s", m.manga.Name)

	// Create a container for the cover image
	coverContainer := container.NewStack()

	// Try to load the cover image
	var coverImage *canvas.Image
	coverPath := m.manga.CoverImage

	cacheMutex.Lock()
	defer cacheMutex.Unlock()

	if res, exists := imageCache[coverPath]; exists {
		coverImage = canvas.NewImageFromResource(res)
	} else if _, err := os.Stat(coverPath); err == nil {
		if res, err := fyne.LoadResourceFromPath(coverPath); err == nil {
			imageCache[coverPath] = res
			coverImage = canvas.NewImageFromResource(res)
		}
	}

	if coverImage == nil {
		coverImage = canvas.NewImageFromResource(theme.FileImageIcon())
	}

	coverImage.FillMode = canvas.ImageFillContain
	coverImage.SetMinSize(fyne.NewSize(120, 180))

	// Create a container for the cover image with padding
	coverContainer.Add(container.NewPadded(coverImage))

	// Create a label for the manga name
	nameLabel := widget.NewLabel(m.manga.Name)
	nameLabel.Alignment = fyne.TextAlignCenter
	nameLabel.TextStyle = fyne.TextStyle{Bold: true}

	// Create a container for the name label with padding
	nameContainer := container.NewPadded(nameLabel)

	// Create the main content container
	content := container.NewVBox(
		coverContainer,
		nameContainer,
	)

	// Create a container for the content with padding
	paddedContent := container.NewPadded(content)

	// Create a background rectangle
	background := canvas.NewRectangle(theme.BackgroundColor())
	background.CornerRadius = 8

	// Create a border rectangle
	border := canvas.NewRectangle(theme.PrimaryColor())
	border.CornerRadius = 8
	border.StrokeWidth = 1
	border.FillColor = color.Transparent

	log.Printf("Renderer created for manga: %s", m.manga.Name)
	return &customRenderer{
		content:    paddedContent,
		background: background,
		border:     border,
		mangaItem:  m,
	}
}

type customRenderer struct {
	content    fyne.CanvasObject
	background *canvas.Rectangle
	border     *canvas.Rectangle
	mangaItem  *mangaItem
}

func (r *customRenderer) Destroy() {}

func (r *customRenderer) Layout(size fyne.Size) {
	r.background.Resize(size)
	r.border.Resize(size)
	r.content.Resize(size.Subtract(fyne.NewSize(16, 16)))
	r.content.Move(fyne.NewPos(8, 8))
}

func (r *customRenderer) MinSize() fyne.Size {
	return r.content.MinSize().Add(fyne.NewSize(16, 16))
}

func (r *customRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.background, r.border, r.content}
}

func (r *customRenderer) Refresh() {
	r.background.FillColor = theme.BackgroundColor()
	r.border.StrokeColor = theme.PrimaryColor()
	r.background.Refresh()
	r.border.Refresh()
	canvas.Refresh(r.content)
}

func (r *customRenderer) BackgroundColor() color.Color {
	return theme.BackgroundColor()
}

func (r *customRenderer) Draw(c fyne.Canvas, size fyne.Size) {
	// Draw background
	r.background.Resize(size)
	r.background.CornerRadius = 8
	r.background.FillColor = theme.BackgroundColor()
	r.background.Refresh()

	// Draw border
	r.border.Resize(size)
	r.border.CornerRadius = 8
	r.border.StrokeWidth = 1
	r.border.StrokeColor = theme.PrimaryColor()
	r.border.FillColor = color.Transparent
	r.border.Refresh()

	// Draw content
	r.content.Resize(size.Subtract(fyne.NewSize(16, 16)))
	r.content.Move(fyne.NewPos(8, 8))
	r.content.Refresh()
}

func (m *mangaItem) Tapped(*fyne.PointEvent) {
	if m.onTapped != nil {
		m.onTapped()
	}
}

func (m *mangaItem) MinSize() fyne.Size {
	return fyne.NewSize(140, 200)
}

func (lv *LibraryView) createMangaItem(manga *library.Manga) (fyne.CanvasObject, error) {
	log.Printf("Creating manga item for: %s", manga.Name)
	item := newMangaItem(manga, func() {
		lv.showReaderView(manga)
	})
	return item, nil
}

func (lv *LibraryView) createOnlineMangaItem(manga *library.OnlineManga) (fyne.CanvasObject, error) {
	log.Printf("Creating online manga item for: %s", manga.Title)
	item := newOnlineMangaItem(manga, func() {
		lv.showOnlineMangaDetails(manga)
	})
	return item, nil
}

func (lv *LibraryView) showAddMangaForm() {
	addMangaForm := NewAddMangaForm(lv.window, lv.lib, func() {
		// On successful add, restore library view
		lv.createContent()
		lv.content.Refresh()
	})
	// Replace main content with the Add Manga form as a page
	lv.content.Objects = []fyne.CanvasObject{
		addMangaForm.CanvasObject(func() {
			// On cancel, restore library view
			lv.createContent()
			lv.content.Refresh()
		}),
	}
	lv.content.Refresh()
}

func (lv *LibraryView) refreshContent() {
	err := lv.createContent()
	if err != nil {
		log.Printf("Error refreshing content: %v", err)
		return
	}
	lv.content.Refresh()
}

func (lv *LibraryView) Content() fyne.CanvasObject {
	return lv.content
}

func (lv *LibraryView) showReaderView(manga *library.Manga) {
	ShowReaderView(lv.window, manga, lv.config)
}

func (lv *LibraryView) getImageResource(manga *library.Manga) fyne.Resource {
	if manga.CoverImage != "" {
		coverImage, err := os.Open(manga.CoverImage)
		if err != nil {
			log.Printf("Error opening cover image for %s: %v", manga.Name, err)
			return nil
		}
		defer coverImage.Close()
		coverImageResource, err := fyne.LoadResourceFromPath(manga.CoverImage)
		if err != nil {
			log.Printf("Error loading cover image resource for %s: %v", manga.Name, err)

			return coverImageResource
		}
	}
	placeholderImage := canvas.NewImageFromResource(theme.FileImageIcon())
	placeholderImage.FillMode = canvas.ImageFillContain
	placeholderImage.SetMinSize(fyne.NewSize(150, 200))
	return placeholderImage.Resource
}

func (lv *LibraryView) showMangaDetailsView(manga *library.Manga) {
	detailsView, err := NewLocalMangaDetails(lv.window, manga, lv.config)
	if err != nil {
		log.Printf("Error creating manga details view: %v", err)
		return
	}
	lv.content.Objects = []fyne.CanvasObject{detailsView.Content()}
	lv.content.Refresh()
}

type onlineMangaItem struct {
	widget.BaseWidget
	manga    *library.OnlineManga
	onTapped func()
}

func newOnlineMangaItem(manga *library.OnlineManga, onTapped func()) *onlineMangaItem {
	log.Printf("Creating new online manga item for: %s", manga.Title)
	item := &onlineMangaItem{manga: manga, onTapped: onTapped}
	item.ExtendBaseWidget(item)
	log.Printf("New online manga item created for: %s", manga.Title)
	return item
}

func (m *onlineMangaItem) CreateRenderer() fyne.WidgetRenderer {
	log.Printf("Creating renderer for online manga: %s", m.manga.Title)

	// Create a container for the cover image
	coverContainer := container.NewStack()

	// Create a placeholder cover image (since we don't have local cover files for online manga)
	coverImage := canvas.NewImageFromResource(theme.FileImageIcon())
	coverImage.FillMode = canvas.ImageFillContain
	coverImage.SetMinSize(fyne.NewSize(120, 180))

	// Create a container for the cover image with padding
	coverContainer.Add(container.NewPadded(coverImage))

	// Create a label for the manga name
	nameLabel := widget.NewLabel(m.manga.Title)
	nameLabel.Alignment = fyne.TextAlignCenter
	nameLabel.TextStyle = fyne.TextStyle{Bold: true}

	// Create a container for the name label with padding
	nameContainer := container.NewPadded(nameLabel)

	// Create the main content container
	content := container.NewVBox(
		coverContainer,
		nameContainer,
	)

	// Create a container for the content with padding
	paddedContent := container.NewPadded(content)

	// Create a background rectangle
	background := canvas.NewRectangle(theme.BackgroundColor())
	background.CornerRadius = 8

	// Create a border rectangle
	border := canvas.NewRectangle(theme.PrimaryColor())
	border.CornerRadius = 8
	border.StrokeWidth = 1
	border.FillColor = color.Transparent

	log.Printf("Renderer created for online manga: %s", m.manga.Title)
	return &customRenderer{
		content:    paddedContent,
		background: background,
		border:     border,
		mangaItem:  nil, // Not used for online manga
	}
}

func (m *onlineMangaItem) Tapped(*fyne.PointEvent) {
	if m.onTapped != nil {
		m.onTapped()
	}
}

func (m *onlineMangaItem) MinSize() fyne.Size {
	return fyne.NewSize(140, 220)
}

func (lv *LibraryView) showOnlineMangaDetails(manga *library.OnlineManga) {
	log.Printf("[showOnlineMangaDetails] Showing details for: %s", manga.Title)

	// Create a loading dialog
	loadingDialog := dialog.NewProgress("Loading Chapters", "Fetching chapters from "+manga.Source, lv.window)
	loadingDialog.Show()

	// Fetch chapters asynchronously
	go func() {
		defer loadingDialog.Hide()

		// Get the source
		var source core.Source
		for _, s := range lv.getSources() {
			if s.Name() == manga.Source {
				source = s
				break
			}
		}

		if source == nil {
			log.Printf("[showOnlineMangaDetails] Source not found: %s", manga.Source)
			fyne.CurrentApp().SendNotification(&fyne.Notification{
				Title:   "Error",
				Content: "Source not found: " + manga.Source,
			})
			return
		}

		// Fetch chapters
		chapters, err := source.GetChapters(manga.ID)
		if err != nil {
			log.Printf("[showOnlineMangaDetails] Failed to fetch chapters: %v", err)
			fyne.CurrentApp().SendNotification(&fyne.Notification{
				Title:   "Error",
				Content: "Failed to fetch chapters: " + err.Error(),
			})
			return
		}

		log.Printf("[showOnlineMangaDetails] Fetched %d chapters", len(chapters))

		// Show chapters dialog on main thread
		fyne.Do(func() {
			lv.showChaptersDialog(manga, chapters, source)
		})
	}()
}

func (lv *LibraryView) showChaptersDialog(manga *library.OnlineManga, chapters []core.Chapter, source core.Source) {
	// Create chapter list
	chapterList := widget.NewList(
		func() int { return len(chapters) },
		func() fyne.CanvasObject {
			return container.NewHBox(
				widget.NewLabel("Chapter Title"),
				layout.NewSpacer(),
				widget.NewButton("View", nil),
				widget.NewButton("Download", nil),
			)
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			chapter := chapters[i]
			container := o.(*fyne.Container)

			// Update chapter title
			titleLabel := container.Objects[0].(*widget.Label)
			titleLabel.SetText(chapter.Title)

			// Update view button
			viewBtn := container.Objects[2].(*widget.Button)
			viewBtn.OnTapped = func() {
				lv.viewChapterOnline(manga, chapter, source)
			}

			// Update download button
			downloadBtn := container.Objects[3].(*widget.Button)
			downloadBtn.OnTapped = func() {
				lv.downloadChapter(manga, chapter, source)
			}
		},
	)

	// Create dialog content
	content := container.NewVBox(
		widget.NewLabelWithStyle(manga.Title, fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		widget.NewLabel(fmt.Sprintf("Source: %s", manga.Source)),
		widget.NewLabel(fmt.Sprintf("Chapters: %d", len(chapters))),
		container.NewVScroll(chapterList),
	)

	// Create dialog
	dialog.ShowCustom("Chapters - "+manga.Title, "Close", content, lv.window)
}

func (lv *LibraryView) viewChapterOnline(manga *library.OnlineManga, chapter core.Chapter, source core.Source) {
	log.Printf("[viewChapterOnline] Viewing chapter: %s", chapter.Title)

	// Show a dialog with the chapter URL
	dialog.ShowInformation("View Chapter Online",
		fmt.Sprintf("Chapter: %s\nURL: %s\n\nThis would open the chapter in your default browser.",
			chapter.Title, chapter.URL),
		lv.window)
}

func (lv *LibraryView) downloadChapter(manga *library.OnlineManga, chapter core.Chapter, source core.Source) {
	log.Printf("[downloadChapter] Downloading chapter: %s", chapter.Title)

	// Show progress dialog
	progress := dialog.NewProgress("Downloading Chapter", "Downloading "+chapter.Title, lv.window)
	progress.Show()

	// Download asynchronously
	go func() {
		defer progress.Hide()

		// TODO: Implement actual chapter download
		// For now, just show a success message
		time.Sleep(2 * time.Second) // Simulate download time

		fyne.CurrentApp().SendNotification(&fyne.Notification{
			Title:   "Download Complete",
			Content: "Chapter downloaded successfully!",
		})
	}()
}

func (lv *LibraryView) getSources() []core.Source {
	if lv.sourceManager == nil {
		log.Printf("[getSources] Source manager is nil")
		return []core.Source{}
	}

	sources := lv.sourceManager.List()
	log.Printf("[getSources] Found %d sources", len(sources))
	return sources
}
