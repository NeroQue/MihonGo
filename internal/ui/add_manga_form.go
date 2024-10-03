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
	onAdd  func() // New callback function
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

	coverEntry := widget.NewEntry()
	coverEntry.SetPlaceHolder("Cover Image Path")

	fileEntry := widget.NewEntry()
	fileEntry.SetPlaceHolder("Manga/Comic File Path")

	coverButton := widget.NewButton("Select Cover", func() {
		dialog.ShowFileOpen(func(reader fyne.URIReadCloser, err error) {
			if err == nil && reader != nil {
				filePath := reader.URI().Path()
				if isValidImageFile(filePath) {
					coverEntry.SetText(filePath)
				} else {
					dialog.ShowError(errors.New("Invalid file type. Please select a .png or .jpg/.jpeg file."), f.window)
				}
			}
		}, f.window)
	})

	fileButton := widget.NewButton("Select File", func() {
		dialog.ShowFileOpen(func(reader fyne.URIReadCloser, err error) {
			if err == nil && reader != nil {
				filePath := reader.URI().Path()
				if isValidMangaFile(filePath) {
					fileEntry.SetText(filePath)
				} else {
					dialog.ShowError(errors.New("Invalid file type. Please select a .zip file."), f.window)
				}
			}
		}, f.window)
	})

	form := &widget.Form{
		Items: []*widget.FormItem{
			{Text: "Name", Widget: nameEntry},
			{Text: "Cover", Widget: container.NewBorder(nil, nil, nil, coverButton, coverEntry)},
			{Text: "File", Widget: container.NewBorder(nil, nil, nil, fileButton, fileEntry)},
		},
		OnSubmit: func() {
			name := nameEntry.Text
			coverPath := coverEntry.Text
			filePath := fileEntry.Text

			if name == "" || coverPath == "" || filePath == "" {
				dialog.ShowError(errors.New("All fields are required"), f.window)
				return
			}

			if !isValidImageFile(coverPath) {
				dialog.ShowError(errors.New("Invalid cover file type. Please select a .png or .jpg/.jpeg file."), f.window)
				return
			}

			if !isValidMangaFile(filePath) {
				dialog.ShowError(errors.New("Invalid manga file type. Please select a .zip file."), f.window)
				return
			}

			err := f.lib.AddManga(name, filePath)
			if err != nil {
				dialog.ShowError(err, f.window)
				return
			}

			// Copy cover image to manga folder
			mangaPath := filepath.Join(f.lib.Path, name)
			destCoverPath := filepath.Join(mangaPath, filepath.Base(coverPath))
			err = file.Copy(coverPath, destCoverPath)
			if err != nil {
				dialog.ShowError(err, f.window)
				return
			}

			dialog.ShowInformation("Success", "Manga added successfully", f.window)
			f.window.Close()
			
			// Call the onAdd callback to refresh the library view
			if f.onAdd != nil {
				f.onAdd()
			}
		},
	}

	dialog.ShowCustom("Add New Manga", "Cancel", form, f.window)
}

func isValidImageFile(filePath string) bool {
	ext := strings.ToLower(filepath.Ext(filePath))
	return ext == ".png" || ext == ".jpg" || ext == ".jpeg"
}

func isValidMangaFile(filePath string) bool {
	ext := strings.ToLower(filepath.Ext(filePath))
	return ext == ".zip" || ext == ".cbz" || ext == ".pdf"
}
