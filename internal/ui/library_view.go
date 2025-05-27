//go:build desktop
// +build desktop

package ui

import (
	"fmt"
	"log"
	"os"
	"sync"

	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/NeroQue/MihonGo/internal/config"
	"github.com/NeroQue/MihonGo/internal/library"
)

type LibraryView struct {
	window  fyne.Window
	lib     *library.Library
	content *fyne.Container
	config  *config.Config
}

var imageCache = make(map[string]fyne.Resource)
var cacheMutex sync.Mutex

func NewLibraryView(window fyne.Window, lib *library.Library, cfg *config.Config) (*LibraryView, error) {
	log.Println("Creating new LibraryView")
	if window == nil {
		return nil, fmt.Errorf("window is nil")
	}
	if lib == nil {
		return nil, fmt.Errorf("library is nil")
	}
	if len(lib.Mangas) == 0 {
		log.Println("Warning: Library has no mangas")
	}
	lv := &LibraryView{
		window:  window,
		lib:     lib,
		content: container.NewStack(),
		config:  cfg,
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
	grid := container.NewGridWithColumns(4)
	scroll := container.NewVScroll(grid)
	scroll.OnScrolled = func(pos fyne.Position) {
		// Load more items when scrolling near bottom
	}
	log.Printf("Number of mangas: %d", len(lv.lib.Mangas))

	for i, manga := range lv.lib.Mangas {
		log.Printf("Processing manga %d: %s", i, manga.Name)
		mangaItem, err := lv.createMangaItem(manga)
		if err != nil {
			log.Printf("Failed to create manga item: %v", err)
			continue
		}
		if mangaItem == nil {
			log.Printf("Created manga item is nil for manga: %s", manga.Name)
			continue
		}
		log.Printf("Adding manga item to grid: %s", manga.Name)
		paddedItem := container.NewPadded(mangaItem)
		grid.Add(paddedItem)
	}

	log.Println("Creating add button")
	addButton := widget.NewButton("Add Manga", func() {
		lv.showAddMangaForm()
	})

	log.Println("Creating content container")
	content := container.NewBorder(nil, addButton, nil, nil, scroll)
	lv.content.Objects = []fyne.CanvasObject{container.NewStack(content)}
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

	if _, err := os.Stat(coverPath); os.IsNotExist(err) {
		log.Printf("Cover image not found for %s, using default icon", m.manga.Name)
		coverImage = canvas.NewImageFromResource(theme.FileImageIcon())
	} else {
		log.Printf("Loading cover image for %s from: %s", m.manga.Name, coverPath)
		coverImage = canvas.NewImageFromFile(coverPath)
	}

	coverImage.FillMode = canvas.ImageFillContain
	coverImage.SetMinSize(fyne.NewSize(100, 150))

	nameLabel := widget.NewLabel(m.manga.Name)
	nameLabel.Alignment = fyne.TextAlignCenter

	content := container.NewVBox(
		container.NewCenter(coverImage),
		nameLabel,
		canvas.NewRectangle(color.Transparent),
	)

	paddedContent := container.NewPadded(content)
	paddedContent.Resize(fyne.NewSize(120, 180))

	log.Printf("Renderer created for manga: %s", m.manga.Name)
	return &customRenderer{
		content:    paddedContent,
		background: canvas.NewRectangle(color.Transparent),
		border:     canvas.NewRectangle(color.Transparent),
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
	r.content.Resize(size.Subtract(fyne.NewSize(10, 10)))
	r.content.Move(fyne.NewPos(5, 5))
}

func (r *customRenderer) MinSize() fyne.Size {
	return r.content.MinSize().Add(fyne.NewSize(10, 10))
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
	radius := float32(10)

	// Draw background
	r.background.Resize(size)
	r.background.CornerRadius = radius
	r.background.FillColor = theme.BackgroundColor()
	r.background.Refresh()

	// Draw border
	r.border.Resize(size)
	r.border.CornerRadius = radius
	r.border.StrokeWidth = 2
	r.border.StrokeColor = theme.PrimaryColor()
	r.border.FillColor = color.Transparent
	r.border.Refresh()

	// Draw content
	r.content.Resize(size.Subtract(fyne.NewSize(10, 10)))
	r.content.Move(fyne.NewPos(5, 5))
	r.content.Refresh()
}

func (m *mangaItem) Tapped(*fyne.PointEvent) {
	if m.onTapped != nil {
		m.onTapped()
	}
}

func (m *mangaItem) MinSize() fyne.Size {
	return fyne.NewSize(120, 180)
}

func (lv *LibraryView) createMangaItem(manga *library.Manga) (fyne.CanvasObject, error) {
	log.Printf("Creating manga item for: %s", manga.Name)
	if manga == nil {
		return nil, fmt.Errorf("manga is nil")
	}
	item := newMangaItem(manga, func() {
		lv.showMangaDetailsView(manga)
	})
	if item == nil {
		return nil, fmt.Errorf("failed to create manga item for %s", manga.Name)
	}
	log.Printf("Manga item created successfully for: %s", manga.Name)
	return item, nil
}

func (lv *LibraryView) showAddMangaForm() {
	addMangaWindow := fyne.CurrentApp().NewWindow("Add New Manga")
	addMangaWindow.Resize(fyne.NewSize(550, 350))
	addMangaWindow.CenterOnScreen()
	addMangaForm := NewAddMangaForm(addMangaWindow, lv.lib, lv.refreshContent)
	addMangaForm.Show()
	addMangaWindow.SetOnClosed(func() {
		lv.refreshContent()
	})
	addMangaWindow.Show()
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
	detailsView, err := NewMangaDetailsView(lv.window, manga, lv.config)
	if err != nil {
		log.Printf("Error creating manga details view: %v", err)
		return
	}
	lv.content.Objects = []fyne.CanvasObject{detailsView.Content()}
	lv.content.Refresh()
}
