//go:build !js && !wasm
// +build !js,!wasm

package ui

import (
	"errors"
	"path/filepath"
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
	"github.com/NeroQue/MihonGo/pkg/image"
)

type AddMangaForm struct {
	window fyne.Window
	lib    *library.Library
	onAdd  func()
}

func NewAddMangaForm(window fyne.Window, lib *library.Library, onAdd func()) *AddMangaForm {
	return &AddMangaForm{
		window: window,
		lib:    lib,
		onAdd:  onAdd,
	}
}

func (f *AddMangaForm) Show() {
	// Basic manga information
	nameEntry := widget.NewEntry()
	nameEntry.SetPlaceHolder("Manga/Comic Name")

	// Advanced information fields - store as notes or tags since these fields
	// aren't in the Manga struct yet
	authorEntry := widget.NewEntry()
	authorEntry.SetPlaceHolder("Author (Optional)")

	// Genre selection with multi-select
	genreSelect := widget.NewSelect([]string{
		"Action", "Adventure", "Comedy", "Drama", "Fantasy",
		"Horror", "Mystery", "Romance", "Sci-Fi", "Slice of Life",
		"Sports", "Thriller", "Other",
	}, nil)
	genreSelect.PlaceHolder = "Select Genre (Optional)"

	// Year of publication with default current year
	currentYear := time.Now().Year()
	yearOptions := make([]string, 100)
	for i := 0; i < 100; i++ {
		yearOptions[i] = string(rune(currentYear - i))
	}
	yearSelect := widget.NewSelect(yearOptions, nil)
	yearSelect.PlaceHolder = "Publication Year (Optional)"

	// File paths
	coverEntry := widget.NewEntry()
	coverEntry.SetPlaceHolder("Cover Image Path (Optional)")

	fileEntry := widget.NewEntry()
	fileEntry.SetPlaceHolder("Manga/Comic File Path (Optional)")
	fileEntryContainer := container.NewMax(fileEntry)
	fileEntryContainer.Resize(fyne.NewSize(240, 0)) // Set min width for the container

	// Auto-extract checkbox
	autoExtractCheck := widget.NewCheck("Auto-extract cover from file", nil)
	autoExtractCheck.SetChecked(true)

	// Cover preview image
	coverPreview := canvas.NewImageFromResource(theme.FileImageIcon())
	coverPreview.FillMode = canvas.ImageFillContain
	coverPreview.SetMinSize(fyne.NewSize(140, 200))
	coverPreview.Hide()

	// Update cover preview when path changes
	updateCoverPreview := func(path string) {
		if isValidImageFile(path) {
			img, err := image.GetFirstPageImage(path)
			if err == nil && img != nil {
				coverPreview.Resource = fyne.NewStaticResource("cover", img)
				coverPreview.Show()
				coverPreview.Refresh()
				return
			}
		}
		coverPreview.Resource = theme.FileImageIcon()
		coverPreview.Hide()
		coverPreview.Refresh()
	}
	coverEntry.OnChanged = updateCoverPreview

	// Try to extract cover from manga file
	tryExtractCover := func(mangaPath string) {
		if !autoExtractCheck.Checked || mangaPath == "" {
			return
		}
		if coverEntry.Text != "" {
			return
		}
		img, err := image.GetFirstPageImage(mangaPath)
		if err == nil && img != nil {
			coverPreview.Resource = fyne.NewStaticResource("cover", img)
			coverPreview.Show()
			coverPreview.Refresh()
			coverEntry.SetText("") // Not saving to file, just preview
		}
	}

	fileEntry.OnChanged = func(path string) {
		if path != "" && nameEntry.Text == "" {
			baseName := filepath.Base(path)
			ext := filepath.Ext(baseName)
			name := strings.TrimSuffix(baseName, ext)
			name = strings.ReplaceAll(name, "_", " ")
			name = strings.ReplaceAll(name, ".", " ")
			nameEntry.SetText(name)
			tryExtractCover(path)
		}
	}

	coverButton := widget.NewButtonWithIcon("Select Cover", theme.FileImageIcon(), func() {
		dialog.ShowFileOpen(func(reader fyne.URIReadCloser, err error) {
			if err == nil && reader != nil {
				filePath := reader.URI().Path()
				if isValidImageFile(filePath) {
					coverEntry.SetText(filePath)
					updateCoverPreview(filePath)
				} else {
					dialog.ShowError(errors.New("invalid file type. Please select a PNG, JPG, or JPEG image"), f.window)
				}
			}
		}, f.window)
	})

	fileButton := widget.NewButtonWithIcon("Select File", theme.FolderOpenIcon(), func() {
		f.selectFile(fileEntry, isValidMangaFile)
	})

	folderScanButton := widget.NewButtonWithIcon("Scan Folder", theme.FolderIcon(), func() {
		dialog.ShowFolderOpen(func(list fyne.ListableURI, err error) {
			if err != nil || list == nil {
				return
			}
			progress := dialog.NewProgress("Scanning", "Scanning folder for manga files...", f.window)
			progress.Show()
			go func() {
				mangaFiles := []string{}
				children, err := list.List()
				if err == nil {
					for _, child := range children {
						if isValidMangaFile(child.Path()) {
							mangaFiles = append(mangaFiles, child.Path())
						}
					}
				}
				progress.Hide()
				if len(mangaFiles) > 1 {
					fileOptions := widget.NewList(
						func() int { return len(mangaFiles) },
						func() fyne.CanvasObject { return widget.NewLabel("Template") },
						func(id widget.ListItemID, obj fyne.CanvasObject) {
							obj.(*widget.Label).SetText(filepath.Base(mangaFiles[id]))
						},
					)
					var fileOptionsDialog dialog.Dialog
					fileOptions.OnSelected = func(id widget.ListItemID) {
						fileEntry.SetText(mangaFiles[id])
						fileOptionsDialog.Hide()
					}
					fileOptionsDialog = dialog.NewCustom(
						"Select Manga File",
						"Cancel",
						container.NewBorder(
							widget.NewLabel("Found multiple manga files. Select one:"),
							nil, nil, nil,
							container.NewScroll(fileOptions),
						),
						f.window,
					)
					fileOptionsDialog.Resize(fyne.NewSize(400, 300))
					fileOptionsDialog.Show()
				} else if len(mangaFiles) == 1 {
					fileEntry.SetText(mangaFiles[0])
				} else {
					dialog.ShowInformation("No Files Found", "No valid manga files found in the selected directory.", f.window)
				}
			}()
		}, f.window)
	})

	headerTitle := widget.NewLabelWithStyle("Add New Manga", fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	headerSubtitle := widget.NewLabelWithStyle("Fill in the details below to add a new manga/comic to your library.", fyne.TextAlignCenter, fyne.TextStyle{})
	header := container.NewVBox(headerTitle, headerSubtitle)

	basicInfoBg := canvas.NewRectangle(theme.BackgroundColor())
	basicInfoBg.StrokeColor = theme.ShadowColor()
	basicInfoBg.StrokeWidth = 1
	basicInfoBg.CornerRadius = 8
	basicInfoTitle := widget.NewLabelWithStyle("Basic Information", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	basicInfoForm := container.NewVBox(
		container.NewGridWithColumns(2,
			widget.NewLabelWithStyle("Name", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			nameEntry,
		),
		container.NewGridWithColumns(2,
			widget.NewLabelWithStyle("Author", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			authorEntry,
		),
		container.NewGridWithColumns(2,
			widget.NewLabelWithStyle("Genre", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			genreSelect,
		),
		container.NewGridWithColumns(2,
			widget.NewLabelWithStyle("Year", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			yearSelect,
		),
	)
	basicInfoSection := container.NewBorder(basicInfoTitle, nil, nil, nil, basicInfoForm)
	basicInfoCard := container.NewMax(basicInfoBg, container.NewPadded(basicInfoSection))

	fileInfoBg := canvas.NewRectangle(theme.BackgroundColor())
	fileInfoBg.StrokeColor = theme.ShadowColor()
	fileInfoBg.StrokeWidth = 1
	fileInfoBg.CornerRadius = 8
	fileInfoTitle := widget.NewLabelWithStyle("File Information", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	fileButtons := container.NewHBox(fileButton, folderScanButton)
	fileInfoForm := container.NewVBox(
		container.NewGridWithColumns(2,
			widget.NewLabelWithStyle("Cover", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			container.NewBorder(nil, nil, nil, coverButton, coverEntry),
		),
		container.NewGridWithColumns(2,
			widget.NewLabelWithStyle("File", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			container.NewBorder(nil, nil, nil, fileButtons, fileEntryContainer),
		),
		container.NewPadded(autoExtractCheck),
	)
	fileInfoSection := container.NewBorder(fileInfoTitle, nil, nil, nil, fileInfoForm)
	fileInfoCard := container.NewMax(fileInfoBg, container.NewPadded(fileInfoSection))

	formItems := container.NewVBox(basicInfoCard, widget.NewSeparator(), fileInfoCard)

	submitBtn := widget.NewButtonWithIcon("Add to Library", theme.ConfirmIcon(), func() {
		f.handleSubmit(nameEntry.Text, coverEntry.Text, fileEntry.Text, authorEntry.Text, genreSelect.Selected, yearSelect.Selected)
	})
	submitBtn.Importance = widget.HighImportance

	cancelBtn := widget.NewButtonWithIcon("Cancel", theme.CancelIcon(), func() {
		if f.window != nil {
			f.window.Close()
		}
	})

	buttonRow := container.NewHBox(layout.NewSpacer(), submitBtn, cancelBtn)
	formColumn := container.NewVBox(formItems, layout.NewSpacer(), buttonRow)

	previewBg := canvas.NewRectangle(theme.BackgroundColor())
	previewBg.StrokeColor = theme.PrimaryColor()
	previewBg.StrokeWidth = 2
	previewBg.CornerRadius = 12
	previewTitle := widget.NewLabelWithStyle("Cover Preview", fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	coverPreview.SetMinSize(fyne.NewSize(220, 320))
	previewContent := container.NewVBox(coverPreview, widget.NewLabelWithStyle("Image will appear here", fyne.TextAlignCenter, fyne.TextStyle{Italic: true}))
	previewColumn := container.NewBorder(previewTitle, nil, nil, nil, previewContent)
	previewCard := container.NewMax(previewBg, container.NewPadded(previewColumn))

	// Use a grid so both columns expand equally
	mainRow := container.NewGridWithColumns(2,
		container.NewMax(formColumn),
		container.NewMax(previewCard),
	)

	cardBg := canvas.NewRectangle(theme.BackgroundColor())
	cardBg.CornerRadius = 16
	cardBg.StrokeWidth = 2
	cardBg.StrokeColor = theme.PrimaryColor()
	mainContent := container.NewVBox(header, widget.NewSeparator(), mainRow)
	card := container.NewMax(cardBg, container.NewPadded(mainContent))

	// Create a larger dialog with no title (title is already in the header)
	customDialog := dialog.NewCustom("", "", card, f.window)
	customDialog.SetOnClosed(func() {
		if f.window != nil {
			f.window.Close()
		}
	})

	// Set a size that works well for the form content
	mainWinSize := f.window.Canvas().Size()

	// Calculate a good size based on the main window size
	// Use 85% of main window width and height, with minimums to ensure readability
	width := mainWinSize.Width * 0.85
	height := mainWinSize.Height * 0.85

	// Set minimum dimensions
	if width < 800 {
		width = 800
	}
	if height < 600 {
		height = 600
	}

	// Make sure size is reasonable for the screen
	if width > 1200 {
		width = 1200
	}
	if height > 900 {
		height = 900
	}

	customDialog.Resize(fyne.NewSize(width, height))

	customDialog.Show()
}

func (f *AddMangaForm) selectFile(entry *widget.Entry, validator func(string) bool) {

	dialog.ShowFileOpen(func(reader fyne.URIReadCloser, err error) {
		if err == nil && reader != nil {
			filePath := reader.URI().Path()
			if validator(filePath) {
				entry.SetText(filePath)
			} else {
				dialog.ShowError(errors.New("Invalid file type. Please select a ZIP, CBZ, or PDF file."), f.window)
			}
		}
	}, f.window)
}

func (f *AddMangaForm) handleSubmit(name, coverPath, filePath, author, genre, year string) {
	if name == "" {
		dialog.ShowError(errors.New("Manga name is required"), f.window)
		return
	}

	existingIdx := -1
	for i, m := range f.lib.Mangas {
		if strings.EqualFold(m.Name, name) {
			existingIdx = i
			break
		}
	}

	// Store additional metadata as a notes field
	notes := ""
	if author != "" {
		notes += "Author: " + author + "\n"
	}
	if genre != "" {
		notes += "Genre: " + genre + "\n"
	}
	if year != "" {
		notes += "Year: " + year + "\n"
	}
	notes += "Added: " + time.Now().Format("2006-01-02") + "\n"

	// Create manga with available fields
	manga := &library.Manga{
		Name:       name,
		Path:       filePath,
		CoverImage: coverPath,
		Type:       library.MangaTypeFromPath(filePath),
	}

	if existingIdx > -1 {
		// Confirm update of existing entry
		dialog.ShowConfirm(
			"Update Existing Entry",
			"A manga with this name already exists. Do you want to update it?",
			func(update bool) {
				if update {
					// Update existing entry
					f.lib.Mangas[existingIdx] = manga

					dialog.ShowInformation("Success", "Manga updated successfully", f.window)
					f.window.Close()

					if f.onAdd != nil {
						f.onAdd()
					}
				}
			},
			f.window,
		)
	} else {
		// Add new entry
		f.lib.Mangas = append(f.lib.Mangas, manga)

		dialog.ShowInformation("Success", "Manga added successfully", f.window)
		f.window.Close()

		if f.onAdd != nil {
			f.onAdd()
		}
	}
}

func isValidImageFile(filePath string) bool {
	ext := strings.ToLower(filepath.Ext(filePath))
	return ext == ".png" || ext == ".jpg" || ext == ".jpeg" || ext == ".webp"
}

func isValidMangaFile(filePath string) bool {
	ext := strings.ToLower(filepath.Ext(filePath))
	return ext == ".zip" || ext == ".cbz" || ext == ".pdf" || ext == ".epub"
}

// Add a method to return the form as a fyne.CanvasObject for embedding as a page
func (f *AddMangaForm) CanvasObject(onCancel func()) fyne.CanvasObject {
	// Basic manga information
	nameEntry := widget.NewEntry()
	nameEntry.SetPlaceHolder("Manga/Comic Name")

	// Advanced information fields - store as notes or tags since these fields
	// aren't in the Manga struct yet
	authorEntry := widget.NewEntry()
	authorEntry.SetPlaceHolder("Author (Optional)")

	// Genre selection with multi-select
	genreSelect := widget.NewSelect([]string{
		"Action", "Adventure", "Comedy", "Drama", "Fantasy",
		"Horror", "Mystery", "Romance", "Sci-Fi", "Slice of Life",
		"Sports", "Thriller", "Other",
	}, nil)
	genreSelect.PlaceHolder = "Select Genre (Optional)"

	// Year of publication with default current year
	currentYear := time.Now().Year()
	yearOptions := make([]string, 100)
	for i := 0; i < 100; i++ {
		yearOptions[i] = string(rune(currentYear - i))
	}
	yearSelect := widget.NewSelect(yearOptions, nil)
	yearSelect.PlaceHolder = "Publication Year (Optional)"

	// File paths
	coverEntry := widget.NewEntry()
	coverEntry.SetPlaceHolder("Cover Image Path (Optional)")

	fileEntry := widget.NewEntry()
	fileEntry.SetPlaceHolder("Manga/Comic File Path (Optional)")
	fileEntryContainer := container.NewMax(fileEntry)
	fileEntryContainer.Resize(fyne.NewSize(240, 0)) // Set min width for the container

	// Auto-extract checkbox
	autoExtractCheck := widget.NewCheck("Auto-extract cover from file", nil)
	autoExtractCheck.SetChecked(true)

	// Cover preview image
	coverPreview := canvas.NewImageFromResource(theme.FileImageIcon())
	coverPreview.FillMode = canvas.ImageFillContain
	coverPreview.SetMinSize(fyne.NewSize(140, 200))
	coverPreview.Hide()

	// Update cover preview when path changes
	updateCoverPreview := func(path string) {
		if isValidImageFile(path) {
			img, err := image.GetFirstPageImage(path)
			if err == nil && img != nil {
				coverPreview.Resource = fyne.NewStaticResource("cover", img)
				coverPreview.Show()
				coverPreview.Refresh()
				return
			}
		}
		coverPreview.Resource = theme.FileImageIcon()
		coverPreview.Hide()
		coverPreview.Refresh()
	}
	coverEntry.OnChanged = updateCoverPreview

	// Try to extract cover from manga file
	tryExtractCover := func(mangaPath string) {
		if !autoExtractCheck.Checked || mangaPath == "" {
			return
		}
		if coverEntry.Text != "" {
			return
		}
		img, err := image.GetFirstPageImage(mangaPath)
		if err == nil && img != nil {
			coverPreview.Resource = fyne.NewStaticResource("cover", img)
			coverPreview.Show()
			coverPreview.Refresh()
			coverEntry.SetText("") // Not saving to file, just preview
		}
	}

	fileEntry.OnChanged = func(path string) {
		if path != "" && nameEntry.Text == "" {
			baseName := filepath.Base(path)
			ext := filepath.Ext(baseName)
			name := strings.TrimSuffix(baseName, ext)
			name = strings.ReplaceAll(name, "_", " ")
			name = strings.ReplaceAll(name, ".", " ")
			nameEntry.SetText(name)
			tryExtractCover(path)
		}
	}

	coverButton := widget.NewButtonWithIcon("Select Cover", theme.FileImageIcon(), func() {
		dialog.ShowFileOpen(func(reader fyne.URIReadCloser, err error) {
			if err == nil && reader != nil {
				filePath := reader.URI().Path()
				if isValidImageFile(filePath) {
					coverEntry.SetText(filePath)
					updateCoverPreview(filePath)
				} else {
					dialog.ShowError(errors.New("invalid file type. Please select a PNG, JPG, or JPEG image"), f.window)
				}
			}
		}, f.window)
	})

	fileButton := widget.NewButtonWithIcon("Select File", theme.FolderOpenIcon(), func() {
		f.selectFile(fileEntry, isValidMangaFile)
	})

	folderScanButton := widget.NewButtonWithIcon("Scan Folder", theme.FolderIcon(), func() {
		dialog.ShowFolderOpen(func(list fyne.ListableURI, err error) {
			if err != nil || list == nil {
				return
			}
			progress := dialog.NewProgress("Scanning", "Scanning folder for manga files...", f.window)
			progress.Show()
			go func() {
				mangaFiles := []string{}
				children, err := list.List()
				if err == nil {
					for _, child := range children {
						if isValidMangaFile(child.Path()) {
							mangaFiles = append(mangaFiles, child.Path())
						}
					}
				}
				progress.Hide()
				if len(mangaFiles) > 1 {
					fileOptions := widget.NewList(
						func() int { return len(mangaFiles) },
						func() fyne.CanvasObject { return widget.NewLabel("Template") },
						func(id widget.ListItemID, obj fyne.CanvasObject) {
							obj.(*widget.Label).SetText(filepath.Base(mangaFiles[id]))
						},
					)
					var fileOptionsDialog dialog.Dialog
					fileOptions.OnSelected = func(id widget.ListItemID) {
						fileEntry.SetText(mangaFiles[id])
						fileOptionsDialog.Hide()
					}
					fileOptionsDialog = dialog.NewCustom(
						"Select Manga File",
						"Cancel",
						container.NewBorder(
							widget.NewLabel("Found multiple manga files. Select one:"),
							nil, nil, nil,
							container.NewScroll(fileOptions),
						),
						f.window,
					)
					fileOptionsDialog.Resize(fyne.NewSize(400, 300))
					fileOptionsDialog.Show()
				} else if len(mangaFiles) == 1 {
					fileEntry.SetText(mangaFiles[0])
				} else {
					dialog.ShowInformation("No Files Found", "No valid manga files found in the selected directory.", f.window)
				}
			}()
		}, f.window)
	})

	headerTitle := widget.NewLabelWithStyle("Add New Manga", fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	headerSubtitle := widget.NewLabelWithStyle("Fill in the details below to add a new manga/comic to your library.", fyne.TextAlignCenter, fyne.TextStyle{})
	header := container.NewVBox(headerTitle, headerSubtitle)

	basicInfoBg := canvas.NewRectangle(theme.BackgroundColor())
	basicInfoBg.StrokeColor = theme.ShadowColor()
	basicInfoBg.StrokeWidth = 1
	basicInfoBg.CornerRadius = 8
	basicInfoTitle := widget.NewLabelWithStyle("Basic Information", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	basicInfoForm := container.NewVBox(
		container.NewGridWithColumns(2,
			widget.NewLabelWithStyle("Name", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			nameEntry,
		),
		container.NewGridWithColumns(2,
			widget.NewLabelWithStyle("Author", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			authorEntry,
		),
		container.NewGridWithColumns(2,
			widget.NewLabelWithStyle("Genre", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			genreSelect,
		),
		container.NewGridWithColumns(2,
			widget.NewLabelWithStyle("Year", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			yearSelect,
		),
	)
	basicInfoSection := container.NewBorder(basicInfoTitle, nil, nil, nil, basicInfoForm)
	basicInfoCard := container.NewMax(basicInfoBg, container.NewPadded(basicInfoSection))

	fileInfoBg := canvas.NewRectangle(theme.BackgroundColor())
	fileInfoBg.StrokeColor = theme.ShadowColor()
	fileInfoBg.StrokeWidth = 1
	fileInfoBg.CornerRadius = 8
	fileInfoTitle := widget.NewLabelWithStyle("File Information", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	fileButtons := container.NewHBox(fileButton, folderScanButton)
	fileInfoForm := container.NewVBox(
		container.NewGridWithColumns(2,
			widget.NewLabelWithStyle("Cover", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			container.NewBorder(nil, nil, nil, coverButton, coverEntry),
		),
		container.NewGridWithColumns(2,
			widget.NewLabelWithStyle("File", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			container.NewBorder(nil, nil, nil, fileButtons, fileEntryContainer),
		),
		container.NewPadded(autoExtractCheck),
	)
	fileInfoSection := container.NewBorder(fileInfoTitle, nil, nil, nil, fileInfoForm)
	fileInfoCard := container.NewMax(fileInfoBg, container.NewPadded(fileInfoSection))

	formItems := container.NewVBox(basicInfoCard, widget.NewSeparator(), fileInfoCard)

	submitBtn := widget.NewButtonWithIcon("Add to Library", theme.ConfirmIcon(), func() {
		f.handleSubmit(nameEntry.Text, coverEntry.Text, fileEntry.Text, authorEntry.Text, genreSelect.Selected, yearSelect.Selected)
	})
	submitBtn.Importance = widget.HighImportance

	cancelBtn := widget.NewButtonWithIcon("Cancel", theme.CancelIcon(), func() {
		if onCancel != nil {
			onCancel()
		}
	})

	buttonRow := container.NewHBox(layout.NewSpacer(), submitBtn, cancelBtn)
	formColumn := container.NewVBox(formItems, layout.NewSpacer(), buttonRow)

	previewBg := canvas.NewRectangle(theme.BackgroundColor())
	previewBg.StrokeColor = theme.PrimaryColor()
	previewBg.StrokeWidth = 2
	previewBg.CornerRadius = 12
	previewTitle := widget.NewLabelWithStyle("Cover Preview", fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	coverPreview.SetMinSize(fyne.NewSize(220, 320))
	previewContent := container.NewVBox(coverPreview, widget.NewLabelWithStyle("Image will appear here", fyne.TextAlignCenter, fyne.TextStyle{Italic: true}))
	previewColumn := container.NewBorder(previewTitle, nil, nil, nil, previewContent)
	previewCard := container.NewMax(previewBg, container.NewPadded(previewColumn))

	// Use a grid so both columns expand equally
	mainRow := container.NewGridWithColumns(2,
		container.NewMax(formColumn),
		container.NewMax(previewCard),
	)

	cardBg := canvas.NewRectangle(theme.BackgroundColor())
	cardBg.CornerRadius = 16
	cardBg.StrokeWidth = 2
	cardBg.StrokeColor = theme.PrimaryColor()
	mainContent := container.NewVBox(header, widget.NewSeparator(), mainRow)
	card := container.NewMax(cardBg, container.NewPadded(mainContent))

	// Make the whole card scrollable for small window sizes
	return container.NewVScroll(card)
}
