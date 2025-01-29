package ui

import (
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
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
		window: window,
		config: cfg,
		Content: container.NewVBox(),
	}
	sv.createContent()
	return sv
}

func (sv *SettingsView) createContent() {
    // Theme Selection
    themeSelect := widget.NewSelect([]string{"Light", "Dark", "System"}, func(theme string) {
        sv.config.Theme = theme
        config.ApplyTheme(theme)
    })
    themeSelect.SetSelected(sv.config.Theme)

    // Library Directory
    libraryDirEntry := widget.NewEntry()
    libraryDirEntry.SetText(sv.config.LibraryDir)
    libraryDirButton := widget.NewButton("Change", func() {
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

    // Reading Direction
    directionSelect := widget.NewSelect([]string{"Left to Right", "Right to Left"}, func(direction string) {
        sv.config.SetReadingDirection(direction)
    })
    directionSelect.SetSelected(sv.config.ReadingDirection)

    // Image Quality
    qualitySelect := widget.NewSelect([]string{"Low", "Medium", "High"}, func(quality string) {
        sv.config.SetImageQuality(quality)
    })
    qualitySelect.SetSelected(sv.config.ImageQuality)

    // Create form
    form := &widget.Form{
        Items: []*widget.FormItem{
            {Text: "Theme", Widget: themeSelect},
            {Text: "Library Directory", Widget: container.NewBorder(nil, nil, nil, libraryDirButton, libraryDirEntry)},
            {Text: "Reading Direction", Widget: directionSelect},
            {Text: "Image Quality", Widget: qualitySelect},
        },
        OnSubmit:   sv.saveSettings,
        SubmitText: "Save",
    }

    sv.Content = container.NewVBox(
        form,
        layout.NewSpacer(),
    )
}

func (sv *SettingsView) saveSettings() {
    progress := dialog.NewProgress("Saving Settings", "Please wait while settings are being saved...", sv.window)
    progress.Show()

    go func() {
        err := sv.config.Save()
        progress.Hide()

        if err != nil {
            dialog.ShowError(err, sv.window)
            return
        }

        sv.config.ApplySettings()
        dialog.ShowInformation("Settings", "Settings saved successfully", sv.window)
    }()
}
