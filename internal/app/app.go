package app

import (
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"github.com/NeroQue/MihonGo/internal/library"
	"github.com/NeroQue/MihonGo/internal/ui"
)

type App struct {
	fyneApp    fyne.App
	mainWindow fyne.Window
	library    *library.Library
}

func New() (*App, error) {
	fyneApp := app.New()
	mainWindow := fyneApp.NewWindow("MihonGo")

	libraryPath, err := library.CreateLibraryFolder()
	if err != nil {
		return nil, err
	}

	lib, err := library.New(libraryPath)
	if err != nil {
		return nil, err
	}

	return &App{
		fyneApp:    fyneApp,
		mainWindow: mainWindow,
		library:    lib,
	}, nil
}

func (a *App) Run() error {
	log.Println("Starting MihonGo application")
	content := container.NewMax()
	log.Println("Creating sidebar")
	sidebar := ui.NewSidebar(a.mainWindow, content, a.library)
	log.Println("Sidebar created")

	split := container.New(ui.NewFixedSplitLayout(ui.ExpandedWidth), sidebar, content)

	a.mainWindow.SetContent(split)
	a.mainWindow.Resize(fyne.NewSize(800, 600))

	log.Println("Setting initial view")
	content.Objects = []fyne.CanvasObject{ui.NewMainView()}
	log.Println("Initial view set")

	log.Println("Showing main window")
	a.mainWindow.ShowAndRun()
	return nil
}
