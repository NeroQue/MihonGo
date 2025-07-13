//go:build !js && !wasm
// +build !js,!wasm

package ui

import (
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/NeroQue/MihonGo/internal/config"
)

type SettingsView struct {
	window  fyne.Window
	config  *config.Config
	Content *fyne.Container
}

func NewSettingsView(window fyne.Window, cfg *config.Config) *SettingsView {
	if window == nil {
		log.Println("Error: window is nil in NewSettingsView")
		return nil
	}
	if cfg == nil {
		log.Println("Error: config is nil in NewSettingsView")
		return nil
	}

	sv := &SettingsView{
		window:  window,
		config:  cfg,
		Content: container.NewVBox(),
	}
	sv.createContent()
	return sv
}

func (sv *SettingsView) createContent() {
	title := widget.NewLabel("Settings")
	title.TextStyle = fyne.TextStyle{Bold: true}
	title.Alignment = fyne.TextAlignCenter

	// Theme
	themeIcon := widget.NewIcon(theme.ColorPaletteIcon())
	themeSelect := widget.NewSelect([]string{"Light", "Dark"}, func(theme string) {
		sv.config.Theme = theme
		sv.config.ApplySettings()
		sv.config.Save()
	})
	themeSelect.SetSelected(sv.config.Theme)

	// Library Directory
	libraryIcon := widget.NewIcon(theme.FolderIcon())
	libraryDirEntry := widget.NewEntry()
	libraryDirEntry.SetText(sv.config.LibraryDir)
	libraryDirEntry.Wrapping = fyne.TextTruncate
	libraryDirEntry.SetPlaceHolder("Select your library folder...")
	libraryDirEntry.Disable()
	libraryDirButton := widget.NewButtonWithIcon("Change", theme.FolderOpenIcon(), func() {
		dialog.ShowFolderOpen(func(uri fyne.ListableURI, err error) {
			if err != nil {
				dialog.ShowError(err, sv.window)
				return
			}
			if uri != nil {
				err := sv.config.SetLibraryDir(uri.Path())
				if err != nil {
					dialog.ShowError(err, sv.window)
					return
				}
				libraryDirEntry.SetText(uri.Path())
			}
		}, sv.window)
	})
	libraryDirRow := container.NewBorder(nil, nil, nil, libraryDirButton, libraryDirEntry)

	// Reading Direction
	directionIcon := widget.NewIcon(theme.MediaSkipPreviousIcon())
	directionSelect := widget.NewSelect([]string{"Left to Right", "Right to Left"}, func(direction string) {
		sv.config.SetReadingDirection(direction)
		sv.config.Save()
	})
	directionSelect.SetSelected(sv.config.ReadingDirection)

	// Image Quality
	qualityIcon := widget.NewIcon(theme.MediaPhotoIcon())
	qualitySelect := widget.NewSelect([]string{"Low", "Medium", "High"}, func(quality string) {
		sv.config.SetImageQuality(quality)
		sv.config.Save()
	})
	qualitySelect.SetSelected(sv.config.ImageQuality)

	// Use a grid for label/icon and control alignment
	formGrid := container.NewGridWithRows(4,
		container.NewGridWithColumns(2, container.NewHBox(themeIcon, widget.NewLabel("Theme")), themeSelect),
		container.NewGridWithColumns(2, container.NewHBox(libraryIcon, widget.NewLabel("Library Directory")), libraryDirRow),
		container.NewGridWithColumns(2, container.NewHBox(directionIcon, widget.NewLabel("Reading Direction")), directionSelect),
		container.NewGridWithColumns(2, container.NewHBox(qualityIcon, widget.NewLabel("Image Quality")), qualitySelect),
	)

	// Final layout: title, separator, form
	sv.Content = container.NewPadded(
		container.NewVBox(
			title,
			widget.NewSeparator(),
			formGrid,
		),
	)
}
