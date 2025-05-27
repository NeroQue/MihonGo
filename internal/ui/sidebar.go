//go:build desktop
// +build desktop

package ui

import (
	"errors"
	"fmt"
	"log"
	"runtime/debug"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/NeroQue/MihonGo/internal/config"
	"github.com/NeroQue/MihonGo/internal/library"
)

const (
	ExpandedWidth  = 200
	CollapsedWidth = 50
)

type SidebarButton struct {
	Icon       fyne.Resource
	Text       string
	OnTap      func()
	Importance widget.Importance
}

type Sidebar struct {
	window         fyne.Window
	content        *fyne.Container
	sidebarContent *fyne.Container
	buttons        []SidebarButton
	sidebarButtons []*widget.Button
	isExpanded     bool
	selectedView   string
	library        *library.Library
	toggleButton   *widget.Button
	config         *config.Config
}

func NewSidebar(window fyne.Window, content *fyne.Container, lib *library.Library, cfg *config.Config) *fyne.Container {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("Recovered in NewSidebar: %v", r)
		}
	}()

	s := &Sidebar{
		window:         window,
		content:        content,
		sidebarContent: container.NewVBox(),
		isExpanded:     true,
		selectedView:   "None",
		library:        lib,
		config:         cfg,
	}
	s.initButtons()
	s.createSidebarButtons()
	return s.Build()
}

func (s *Sidebar) initButtons() {
	s.buttons = []SidebarButton{
		{Icon: theme.HomeIcon(), Text: "Library", OnTap: s.showLibraryView},
		{Icon: theme.SettingsIcon(), Text: "Settings", OnTap: s.showSettingsView},
		{Icon: theme.InfoIcon(), Text: "About", OnTap: s.showAboutView},
		{Icon: theme.HistoryIcon(), Text: "History", OnTap: s.showHistoryView},
	}
}

func (s *Sidebar) showLibraryView() {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("Recovered in showLibraryView: %v", r)
			debug.PrintStack()
			dialog.ShowError(fmt.Errorf("An error occurred: %v", r), s.window)
		}
	}()

	log.Println("Creating new library view")
	libraryView, err := NewLibraryView(s.window, s.library, s.config)
	if err != nil {
		log.Printf("Error creating library view: %v", err)
		dialog.ShowError(err, s.window)
		return
	}
	log.Println("Library view created successfully")

	if libraryView == nil {
		log.Println("NewLibraryView returned nil")
		dialog.ShowError(errors.New("Failed to create library view"), s.window)
		return
	}

	log.Println("Getting content from library view")
	content := libraryView.Content()
	if content == nil {
		log.Println("libraryView.Content() returned nil")
		dialog.ShowError(errors.New("Failed to get library view content"), s.window)
		return
	}
	log.Println("Content retrieved successfully")

	log.Println("Updating content and refreshing")
	s.content.Objects = []fyne.CanvasObject{content}
	s.content.Refresh()
	s.selectedView = "Library"
	s.updateButtonStates()
	log.Println("Library view displayed successfully")
}

func (s *Sidebar) showSettingsView() {
	log.Println("Entering showSettingsView")
	if s.window == nil {
		log.Println("Error: window is nil in showSettingsView")
		return
	}
	if s.config == nil {
		log.Println("Error: config is nil in showSettingsView")
		return
	}

	log.Printf("Config: %+v", s.config)
	settingsView := NewSettingsView(s.window, s.config)
	if settingsView == nil {
		log.Println("Error: failed to create settings view")
		return
	}

	s.content.Objects = []fyne.CanvasObject{settingsView.Content}
	s.content.Refresh()
	s.selectedView = "Settings"
	s.updateButtonStates()
	s.config.ApplySettings()
	log.Println("Exiting showSettingsView")
}

func (s *Sidebar) showAboutView() {
	aboutView := NewAboutView(s.window)
	s.content.Objects = []fyne.CanvasObject{aboutView.Content()}
	s.content.Refresh()
	s.selectedView = "About"
	s.updateButtonStates()
}

func (s *Sidebar) showHistoryView() {
	historyView := NewHistoryView(s.window)
	s.content.Objects = []fyne.CanvasObject{historyView}
	s.content.Refresh()
	s.selectedView = "History"
	s.updateButtonStates()
}

func (s *Sidebar) updateButtonStates() {
	for i, btn := range s.sidebarButtons {
		if s.isExpanded {
			btn.SetText(s.buttons[i].Text)
		} else {
			btn.SetText("")
		}
		btn.Importance = widget.MediumImportance
		if s.buttons[i].Text == s.selectedView {
			btn.Importance = widget.HighImportance
		}
		btn.Refresh()
	}

	if s.isExpanded {
		s.toggleButton.SetIcon(theme.MenuIcon())
	} else {
		s.toggleButton.SetIcon(theme.MenuIcon())
	}
	s.toggleButton.Refresh()
}

func (s *Sidebar) toggleExpand() {
	s.isExpanded = !s.isExpanded
	width := ExpandedWidth
	if !s.isExpanded {
		width = CollapsedWidth
	}
	s.sidebarContent.Resize(fyne.NewSize(float32(width), s.sidebarContent.Size().Height))
	s.updateButtonStates()

	// Update the layout
	if container, ok := s.window.Content().(*fyne.Container); ok {
		if layout, ok := container.Layout.(*FixedSplitLayout); ok {
			layout.LeftWidth = float32(width)
			container.Refresh()
		}
	}
}

func (s *Sidebar) createSidebarButtons() {
	for _, btn := range s.buttons {
		button := widget.NewButton("", btn.OnTap)
		button.Icon = btn.Icon
		button.Importance = widget.MediumImportance
		if btn.Text == s.selectedView {
			button.Importance = widget.HighImportance
		}
		if s.isExpanded {
			button.SetText(btn.Text)
		}
		s.sidebarButtons = append(s.sidebarButtons, button)
		s.sidebarContent.Add(button)
	}
}

func (s *Sidebar) Build() *fyne.Container {
	s.toggleButton = widget.NewButtonWithIcon("", theme.MenuIcon(), s.toggleExpand)
	sidebar := container.NewBorder(s.toggleButton, nil, nil, nil, s.sidebarContent)
	sidebar.Resize(fyne.NewSize(ExpandedWidth, 0))
	s.updateButtonStates()
	return sidebar
}
