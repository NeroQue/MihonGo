package app

import (
	"log"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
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

	libraryPath, err := library.CreateLibraryFolder()
	if err != nil {
		return nil, err
	}

	lib, err := library.New(libraryPath)
	if err != nil {
		return nil, err
	}

	cfg := config.NewConfig()
	cfg.ApplySettings()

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

	split := container.New(ui.NewFixedSplitLayout(ui.ExpandedWidth), a.sidebar, a.content)

	a.mainWindow.SetContent(split)
	a.mainWindow.Resize(fyne.NewSize(800, 600))

	a.content.Add(ui.NewMainView())

	a.mainWindow.ShowAndRun()
	return nil
}
