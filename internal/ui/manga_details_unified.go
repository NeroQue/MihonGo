package ui

import (
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"errors"

	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/NeroQue/MihonGo/internal/config"
	"github.com/NeroQue/MihonGo/internal/library"
	"github.com/NeroQue/MihonGo/internal/sources/core"
	"github.com/NeroQue/MihonGo/pkg/file"
)

// MangaData represents either local or online manga data
type MangaData struct {
	// Common fields
	Title       string
	Description string
	CoverImage  string

	// Local manga fields
	LocalManga *library.Manga
	Config     *config.Config

	// Online manga fields
	OnlineManga core.Manga
	App         *UI
	Chapters    []core.Chapter
	Loading     bool
	Error       error
}

// UnifiedMangaDetails handles both local and online manga details
type UnifiedMangaDetails struct {
	window    fyne.Window
	mangaData *MangaData
	content   *fyne.Container
}

// NewUnifiedMangaDetails creates a unified manga details view
func NewUnifiedMangaDetails(window fyne.Window, mangaData *MangaData) (*UnifiedMangaDetails, error) {
	if window == nil {
		return nil, fmt.Errorf("window is nil")
	}
	if mangaData == nil {
		return nil, fmt.Errorf("manga data is nil")
	}

	details := &UnifiedMangaDetails{
		window:    window,
		mangaData: mangaData,
		content:   container.NewStack(),
	}

	// If it's online manga, start loading chapters
	if mangaData.OnlineManga.ID != "" {
		go details.loadOnlineChapters()
		details.renderLoading()
	} else {
		// Local manga - render immediately
		err := details.createContent()
		if err != nil {
			return nil, fmt.Errorf("failed to create content: %v", err)
		}
	}

	return details, nil
}

// NewLocalMangaDetails creates details for local library manga
func NewLocalMangaDetails(window fyne.Window, manga *library.Manga, cfg *config.Config) (*UnifiedMangaDetails, error) {
	if manga == nil {
		return nil, fmt.Errorf("manga is nil")
	}

	mangaData := &MangaData{
		Title:       manga.Name,
		Description: "", // Local manga don't have descriptions
		LocalManga:  manga,
		Config:      cfg,
	}

	return NewUnifiedMangaDetails(window, mangaData)
}

// NewOnlineMangaDetails creates details for online manga
func NewOnlineMangaDetails(window fyne.Window, app *UI, manga core.Manga) (*UnifiedMangaDetails, error) {
	mangaData := &MangaData{
		Title:       manga.Title,
		Description: manga.Description,
		CoverImage:  manga.CoverURL,
		OnlineManga: manga,
		App:         app,
	}

	return NewUnifiedMangaDetails(window, mangaData)
}

func (d *UnifiedMangaDetails) loadOnlineChapters() {
	source := d.mangaData.App.CurrentSource()
	if source == nil {
		log.Printf("No source selected")
		return
	}

	chapters, err := source.GetChapters(d.mangaData.OnlineManga.ID)
	if err != nil {
		log.Printf("Failed to load chapters: %v", err)
		d.mangaData.Error = err
	} else {
		d.mangaData.Chapters = chapters
	}

	// Update UI on main thread
	fyne.CurrentApp().Driver().(interface{ RunOnMain(func()) }).RunOnMain(func() {
		d.createContent()
		d.content.Refresh()
	})
}

func (d *UnifiedMangaDetails) renderLoading() {
	d.content.Objects = []fyne.CanvasObject{
		widget.NewLabel("Loading..."),
		widget.NewProgressBarInfinite(),
	}
}

func (d *UnifiedMangaDetails) createContent() error {
	// Create header
	header := d.createHeader()

	// Create chapter list
	chapterList := d.createChapterList()

	// Add back button
	backButton := widget.NewButtonWithIcon("Back", theme.NavigateBackIcon(), func() {
		// TODO: Navigate back
	})

	// Combine all elements
	d.content.Objects = []fyne.CanvasObject{
		backButton,
		header,
		widget.NewSeparator(),
		widget.NewLabel("Chapters:"),
		chapterList,
	}

	return nil
}

func (d *UnifiedMangaDetails) createHeader() fyne.CanvasObject {
	header := container.NewVBox()

	// Add title
	title := widget.NewLabel(d.mangaData.Title)
	title.TextStyle = fyne.TextStyle{Bold: true, Monospace: false}
	title.Resize(fyne.NewSize(400, 40))

	// Add cover image
	var cover fyne.CanvasObject
	if d.mangaData.LocalManga != nil {
		// Local manga - use file icon or actual cover
		coverRect := canvas.NewRectangle(color.Gray{200})
		coverRect.SetMinSize(fyne.NewSize(150, 200))
		cover = coverRect
	} else {
		// Online manga - placeholder for now
		coverRect := canvas.NewRectangle(color.Gray{200})
		coverRect.SetMinSize(fyne.NewSize(150, 200))
		cover = coverRect
	}

	// Add metadata
	var metadata fyne.CanvasObject
	if d.mangaData.LocalManga != nil {
		// Local manga metadata
		metadata = container.NewVBox(
			widget.NewLabel("Type: Local Library"),
			widget.NewLabel("Path: "+d.mangaData.LocalManga.Path),
		)
	} else {
		// Online manga metadata
		metadata = container.NewVBox(
			widget.NewLabel("Author: "+joinStrings(d.mangaData.OnlineManga.Authors...)),
			widget.NewLabel("Artist: "+joinStrings(d.mangaData.OnlineManga.Artists...)),
			widget.NewLabel("Status: "+d.mangaData.OnlineManga.Status),
			widget.NewLabel("Genres: "+joinStrings(d.mangaData.OnlineManga.Genres...)),
		)
	}

	// Layout for cover and metadata
	headerContent := container.NewHBox(
		container.NewPadded(cover),
		container.NewPadded(metadata),
	)

	header.Add(title)
	header.Add(headerContent)

	// Add description for online manga
	if d.mangaData.Description != "" {
		desc := widget.NewLabel(d.mangaData.Description)
		desc.Wrapping = fyne.TextWrapWord
		header.Add(widget.NewCard("Description", "", desc))
	}

	return header
}

func (d *UnifiedMangaDetails) createChapterList() fyne.CanvasObject {
	if d.mangaData.LocalManga != nil {
		return d.createLocalChapterList()
	} else {
		return d.createOnlineChapterList()
	}
}

func (d *UnifiedMangaDetails) createLocalChapterList() fyne.CanvasObject {
	chapters, err := d.getLocalChapters()
	if err != nil {
		return widget.NewLabel("Error loading chapters: " + err.Error())
	}

	if len(chapters) == 0 {
		return widget.NewLabel("No chapters available")
	}

	// Create grid layout for local chapters
	grid := container.NewGridWithRows(4)
	for _, chapter := range chapters {
		chapter := chapter // Create local copy
		chapterButton := widget.NewButton(chapter, func() {
			d.openLocalReader(chapter)
		})
		grid.Add(chapterButton)
	}

	// Add "Add Chapter" button for local manga
	addChapterButton := widget.NewButton("Add a Chapter", func() {
		d.showAddChapterForm()
	})

	return container.NewVBox(
		container.NewVScroll(grid),
		addChapterButton,
	)
}

func (d *UnifiedMangaDetails) createOnlineChapterList() fyne.CanvasObject {
	if d.mangaData.Loading {
		return widget.NewProgressBarInfinite()
	}

	if d.mangaData.Error != nil {
		return widget.NewLabel("Error: " + d.mangaData.Error.Error())
	}

	if len(d.mangaData.Chapters) == 0 {
		return widget.NewLabel("No chapters available")
	}

	// Create a list widget for online chapters
	list := widget.NewList(
		func() int {
			return len(d.mangaData.Chapters)
		},
		func() fyne.CanvasObject {
			return container.NewHBox(
				widget.NewLabel("Chapter X"),
				layout.NewSpacer(),
				widget.NewLabel("Date"),
			)
		},
		func(id widget.ListItemID, item fyne.CanvasObject) {
			chapter := d.mangaData.Chapters[id]
			container := item.(*fyne.Container)

			// Format chapter title
			title := chapter.Title
			if title == "" {
				title = fmt.Sprintf("Chapter %s", chapter.ID)
			}

			container.Objects[0].(*widget.Label).SetText(title)

			// Update date
			dateStr := chapter.Date.Format("Jan 02, 2006")
			container.Objects[2].(*widget.Label).SetText(dateStr)
		},
	)

	// Handle chapter selection
	list.OnSelected = func(id widget.ListItemID) {
		chapter := d.mangaData.Chapters[id]
		d.openOnlineChapter(chapter)
	}

	return list
}

func (d *UnifiedMangaDetails) getLocalChapters() ([]string, error) {
	mangaDir := d.mangaData.LocalManga.Path
	var chapters []string

	if d.mangaData.LocalManga.Type == library.MangaTypeArchive {
		chapters = append(chapters, filepath.Base(mangaDir))
	} else {
		files, err := os.ReadDir(mangaDir)
		if err != nil {
			return nil, fmt.Errorf("failed to read manga directory: %v", err)
		}

		for _, file := range files {
			fileName := file.Name()
			if file.IsDir() || strings.HasSuffix(fileName, ".cbz") || strings.HasSuffix(fileName, ".zip") || strings.HasSuffix(fileName, ".pdf") {
				chapters = append(chapters, fileName)
			}
		}
	}

	sort.Strings(chapters)
	return chapters, nil
}

func (d *UnifiedMangaDetails) openLocalReader(chapter string) {
	var chapterPath string
	if d.mangaData.LocalManga.Type == library.MangaTypeArchive {
		chapterPath = d.mangaData.LocalManga.Path
	} else {
		chapterPath = filepath.Join(d.mangaData.LocalManga.Path, chapter)
	}

	fileInfo, err := os.Stat(chapterPath)
	if err != nil {
		log.Printf("Error getting file info: %v", err)
		return
	}

	var chapterManga *library.Manga
	if fileInfo.IsDir() {
		imageFiles, err := findImageFiles(chapterPath)
		if err != nil {
			log.Printf("Error finding image files: %v", err)
			return
		}
		chapterManga = &library.Manga{
			Name:  d.mangaData.LocalManga.Name,
			Path:  chapterPath,
			Type:  library.MangaTypeFolder,
			Pages: imageFiles,
		}
	} else {
		chapterManga = &library.Manga{
			Name: d.mangaData.LocalManga.Name,
			Path: chapterPath,
			Type: library.MangaTypeArchive,
		}
	}

	ShowReaderView(d.window, chapterManga, d.mangaData.Config)
}

func (d *UnifiedMangaDetails) openOnlineChapter(chapter core.Chapter) {
	log.Printf("Opening chapter: %s", chapter.Title)

	dialog.ShowCustom(
		"Chapter",
		"Close",
		container.NewVBox(
			widget.NewLabel(fmt.Sprintf("Chapter: %s", chapter.Title)),
			widget.NewButton("Read", func() {
				dialog.ShowInformation("Coming Soon", "Online chapter reader will be implemented soon!", d.window)
			}),
		),
		d.window,
	)
}

func (d *UnifiedMangaDetails) showAddChapterForm() {
	addChapterWindow := fyne.CurrentApp().NewWindow("Add New Chapter")
	addChapterWindow.Resize(fyne.NewSize(500, 400))
	addChapterWindow.CenterOnScreen()

	chapterNameEntry := widget.NewEntry()
	chapterNameEntry.SetPlaceHolder("Chapter Name (Optional)")

	pathEntry := widget.NewEntry()
	pathEntry.SetPlaceHolder("Chapter File/Folder Path")

	selectFileButton := widget.NewButton("Select File", func() {
		dialog.ShowFileOpen(func(reader fyne.URIReadCloser, err error) {
			if err == nil && reader != nil {
				path := reader.URI().Path()
				pathEntry.SetText(path)
				if chapterNameEntry.Text == "" {
					chapterNameEntry.SetText(filepath.Base(path))
				}
			}
		}, addChapterWindow)
	})

	selectFolderButton := widget.NewButton("Select Folder", func() {
		dialog.ShowFolderOpen(func(listableURI fyne.ListableURI, err error) {
			if err == nil && listableURI != nil {
				path := listableURI.Path()
				pathEntry.SetText(path)
				if chapterNameEntry.Text == "" {
					chapterNameEntry.SetText(filepath.Base(path))
				}
			}
		}, addChapterWindow)
	})

	selectButtons := container.NewHBox(selectFileButton, selectFolderButton)

	form := &widget.Form{
		Items: []*widget.FormItem{
			{Text: "Chapter Name", Widget: chapterNameEntry},
			{Text: "Path", Widget: container.NewBorder(nil, nil, nil, selectButtons, pathEntry)},
		},
		OnSubmit: func() {
			d.handleAddChapter(chapterNameEntry.Text, pathEntry.Text)
			addChapterWindow.Close()
		},
	}

	content := container.NewVBox(
		widget.NewLabel("Add New Chapter"),
		form,
	)

	addChapterWindow.SetContent(content)
	addChapterWindow.Show()
}

func (d *UnifiedMangaDetails) handleAddChapter(chapterName, path string) {
	if path == "" {
		dialog.ShowError(errors.New("File or folder path is required"), d.window)
		return
	}

	if chapterName == "" {
		chapterName = filepath.Base(path)
	}

	destPath := filepath.Join(d.mangaData.LocalManga.Path, chapterName)

	fileInfo, err := os.Stat(path)
	if err != nil {
		dialog.ShowError(err, d.window)
		return
	}

	if fileInfo.IsDir() {
		err = file.CopyDir(path, destPath)
	} else {
		err = file.Copy(path, destPath)
	}

	if err != nil {
		dialog.ShowError(err, d.window)
		return
	}

	dialog.ShowInformation("Success", "Chapter added successfully", d.window)
	d.refreshContent()
}

func (d *UnifiedMangaDetails) refreshContent() {
	err := d.createContent()
	if err != nil {
		log.Printf("Error refreshing content: %v", err)
		return
	}
	d.content.Refresh()
}

func (d *UnifiedMangaDetails) Content() fyne.CanvasObject {
	return d.content
}

// Helper functions
func findImageFiles(dirPath string) ([]string, error) {
	var imageFiles []string
	err := filepath.Walk(dirPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			ext := strings.ToLower(filepath.Ext(path))
			if ext == ".jpg" || ext == ".jpeg" || ext == ".png" || ext == ".gif" {
				imageFiles = append(imageFiles, path)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(imageFiles)
	return imageFiles, nil
}

func joinStrings(strs ...string) string {
	if len(strs) == 0 {
		return "N/A"
	}
	return strings.Join(strs, ", ")
}
