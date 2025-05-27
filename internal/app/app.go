package app

import (
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"github.com/NeroQue/MihonGo/internal/config"
	"github.com/NeroQue/MihonGo/internal/library"
	"github.com/NeroQue/MihonGo/internal/ui"
)

type App struct {
	fyneApp    fyne.App
	mainWindow fyne.Window
	library    *library.Library
	sidebar    *fyne.Container
	content    *fyne.Container
}

func New() (*App, error) {
	fyneApp := app.New()
	mainWindow := fyneApp.NewWindow("MihonGo")

	cfg := config.NewConfig()
	cfg.ApplySettings()

	// Check if library directory is set
	if !cfg.HasLibraryDir() {
		// Create a temporary library instance without a path
		lib, err := library.New("")
		if err != nil {
			return nil, err
		}

		content := container.NewStack()
		sidebar := ui.NewSidebar(mainWindow, content, lib, cfg)

		// Show folder selection dialog
		dialog.ShowFolderOpen(func(uri fyne.ListableURI, err error) {
			if err != nil {
				dialog.ShowError(err, mainWindow)
				return
			}
			if uri != nil {
				err := cfg.SetLibraryDir(uri.Path())
				if err != nil {
					dialog.ShowError(err, mainWindow)
					return
				}
				// Initialize library with the selected directory
				lib, err := library.New(cfg.LibraryDir)
				if err != nil {
					dialog.ShowError(err, mainWindow)
					return
				}
				content := container.NewStack()
				sidebar := ui.NewSidebar(mainWindow, content, lib, cfg)
				mainWindow.SetContent(container.New(ui.NewFixedSplitLayout(ui.ExpandedWidth), sidebar, content))
				content.Add(ui.NewMainView())
			}
		}, mainWindow)

		return &App{
			fyneApp:    fyneApp,
			mainWindow: mainWindow,
			library:    lib,
			sidebar:    sidebar,
			content:    content,
		}, nil
	}

	lib, err := library.New(cfg.LibraryDir)
	if err != nil {
		return nil, err
	}

	content := container.NewStack()
	sidebar := ui.NewSidebar(mainWindow, content, lib, cfg)

	return &App{
		fyneApp:    fyneApp,
		mainWindow: mainWindow,
		library:    lib,
		sidebar:    sidebar,
		content:    content,
	}, nil
}

func (a *App) Run() error {
	log.Println("Starting MihonGo application")

	if a.library == nil {
		// If library is nil, we're waiting for user to select directory
		a.mainWindow.Resize(fyne.NewSize(800, 600))
		a.mainWindow.ShowAndRun()
		return nil
	}

	split := container.New(ui.NewFixedSplitLayout(ui.ExpandedWidth), a.sidebar, a.content)

	a.mainWindow.SetContent(split)
	a.mainWindow.Resize(fyne.NewSize(800, 600))

	a.content.Add(ui.NewMainView())

	a.mainWindow.ShowAndRun()
	return nil
}
