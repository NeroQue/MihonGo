package ui

import (
	"errors"
	"path/filepath"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"github.com/NeroQue/MihonGo/internal/library"
	"github.com/NeroQue/MihonGo/pkg/file"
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
	nameEntry := widget.NewEntry()
	nameEntry.SetPlaceHolder("Manga/Comic Name")
	nameEntry.Resize(fyne.NewSize(400, 40))

	coverEntry := widget.NewEntry()
	coverEntry.SetPlaceHolder("Cover Image Path (Optional)")
	coverEntry.Resize(fyne.NewSize(400, 40))

	fileEntry := widget.NewEntry()
	fileEntry.SetPlaceHolder("Manga/Comic File Path (Optional)")
	fileEntry.Resize(fyne.NewSize(400, 40))

	coverButton := widget.NewButton("Select Cover", func() {
		f.selectFile(coverEntry, isValidImageFile)
	})

	fileButton := widget.NewButton("Select File", func() {
		f.selectFile(fileEntry, isValidMangaFile)
	})

	form := &widget.Form{
		Items: []*widget.FormItem{
			{Text: "Name", Widget: nameEntry},
			{Text: "Cover", Widget: container.NewBorder(nil, nil, nil, coverButton, coverEntry)},
			{Text: "File", Widget: container.NewBorder(nil, nil, nil, fileButton, fileEntry)},
		},
		OnSubmit: func() {
			f.handleSubmit(nameEntry.Text, coverEntry.Text, fileEntry.Text)
		},
	}

	content := container.NewVBox(
		widget.NewLabel("Add New Manga"),
		form,
	)

	content.Resize(fyne.NewSize(500, 300))

	CustomDialog := dialog.NewCustom("Add New Manga", "Cancel", content, f.window)
	    CustomDialog.SetOnClosed(func() {
        f.window.Close()
    })
	CustomDialog.Resize(fyne.NewSize(550, 350))
	CustomDialog.Show()
}

func (f *AddMangaForm) selectFile(entry *widget.Entry, validator func(string) bool) {
	dialog.ShowFileOpen(func(reader fyne.URIReadCloser, err error) {
		if err == nil && reader != nil {
			filePath := reader.URI().Path()
			if validator(filePath) {
				entry.SetText(filePath)
			} else {
				dialog.ShowError(errors.New("Invalid file type"), f.window)
			}
		}
	}, f.window)
}

func (f *AddMangaForm) handleSubmit(name, coverPath, filePath string) {
	if name == "" {
		dialog.ShowError(errors.New("Manga name is required"), f.window)
		return
	}

	mangaExists := f.lib.MangaExists(name)
	if mangaExists {
		if coverPath == "" && filePath == "" {
			dialog.ShowInformation("Manga Exists", "The manga already exists in the library.", f.window)
			return
		}
		message := "The manga already exists. "
		if coverPath != "" {
			message += "The cover image will be added. "
		}
		if filePath != "" {
			message += "The new chapter will be added."
		}
		dialog.ShowInformation("Adding to Existing Manga", message, f.window)
	}

	if coverPath != "" && !isValidImageFile(coverPath) {
		dialog.ShowError(errors.New("Invalid cover file type"), f.window)
		return
	}

	if filePath != "" && !isValidMangaFile(filePath) {
		dialog.ShowError(errors.New("Invalid manga file type"), f.window)
		return
	}

	mangaPath := filepath.Join(f.lib.Path, name)
	if err := file.EnsureDir(mangaPath); err != nil {
		dialog.ShowError(err, f.window)
		return
	}

	if filePath != "" {
		destPath := filepath.Join(mangaPath, filepath.Base(filePath))
		if err := file.Copy(filePath, destPath); err != nil {
			dialog.ShowError(err, f.window)
			return
		}
	}

	if coverPath != "" {
		destCoverPath := filepath.Join(mangaPath, filepath.Base(coverPath))
		if err := file.Copy(coverPath, destCoverPath); err != nil {
			dialog.ShowError(err, f.window)
			return
		}
	}

	manga, err := library.CreateManga(mangaPath)
	if err != nil {
		dialog.ShowError(err, f.window)
		return
	}

	f.lib.Mangas = append(f.lib.Mangas, manga)

	dialog.ShowInformation("Success", "Manga added successfully", f.window)
	
	// Close only the add manga form window, not the main window
	f.window.Close()
	
	if f.onAdd != nil {
		f.onAdd()
	}
}

func isValidImageFile(filePath string) bool {
	ext := strings.ToLower(filepath.Ext(filePath))
	return ext == ".png" || ext == ".jpg" || ext == ".jpeg"
}

func isValidMangaFile(filePath string) bool {
	ext := strings.ToLower(filepath.Ext(filePath))
	return ext == ".zip" || ext == ".cbz" || ext == ".pdf"
}
