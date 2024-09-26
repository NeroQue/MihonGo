package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

var split *container.Split
var selectedTab *widget.Button

type viewStack struct {
	views []fyne.CanvasObject
}

func (vs *viewStack) push(view fyne.CanvasObject) {
	vs.views = append(vs.views, view)
}

func (vs *viewStack) pop() fyne.CanvasObject {
	if len(vs.views) < 2 {
		return nil
	}
	lastIndex := len(vs.views) - 1
	view := vs.views[lastIndex]
	vs.views = vs.views[:lastIndex]
	return view
}

func (vs *viewStack) current() fyne.CanvasObject {
	if len(vs.views) == 0 {
		return nil
	}
	return vs.views[len(vs.views)-1]
}

func createMainLayout(window fyne.Window) fyne.CanvasObject {
	stack := &viewStack{}
	mainContent := container.NewMax()

	updateMainContent := func(view fyne.CanvasObject) {
		stack.push(view)
		mainContent.Objects = []fyne.CanvasObject{view}
		mainContent.Refresh()
	}

	// Create vertical tabs
	verticalTabs := createVerticalTabs(updateMainContent)

	backButton := widget.NewButtonWithIcon("", theme.NavigateBackIcon(), func() {
		if prev := stack.pop(); prev != nil {
			mainContent.Objects = []fyne.CanvasObject{prev}
			mainContent.Refresh()
		}
	})

	topBar := container.NewBorder(nil, nil, backButton, nil, widget.NewLabel("Manga Reader"))

	split = container.NewHSplit(verticalTabs, mainContent)
	split.Offset = 0.2

	return container.NewBorder(topBar, nil, nil, nil, split)
}

func createVerticalTabs(updateMainContent func(fyne.CanvasObject)) fyne.CanvasObject {
	// Create buttons for each tab
	var libraryButton *widget.Button
	libraryButton = widget.NewButton("Library", func() {
		updateMainContent(createLibraryView())
		highlightTab(libraryButton)
	})
	var currentlyReadingButton *widget.Button
	currentlyReadingButton = widget.NewButton("Currently Reading", func() {
		updateMainContent(createCurrentlyReadingView())
		highlightTab(currentlyReadingButton)
	})
	var settingsButton *widget.Button
	settingsButton = widget.NewButton("Settings", func() {
		updateMainContent(createSettingsView())
		highlightTab(settingsButton)
	})

	// Arrange buttons vertically
	tabs := container.NewVBox(libraryButton, currentlyReadingButton, settingsButton)

	// Initialize by highlighting the first tab
	highlightTab(libraryButton)

	return tabs
}

func highlightTab(btn *widget.Button) {
	if selectedTab != nil {
		// Reset style of previously selected tab
		selectedTab.Importance = widget.LowImportance
		selectedTab.Refresh()
	}
	// Set new selected tab
	selectedTab = btn
	selectedTab.Importance = widget.HighImportance
	selectedTab.Refresh()
}

func toggleSidebar() {
	// Sidebar toggling is no longer needed as we're using tabs
	// This function can be removed or repurposed
}

func createLibraryView() fyne.CanvasObject {
	return ShowLibrary()
}

func createCurrentlyReadingView() fyne.CanvasObject {
	return widget.NewLabel("Currently Reading View")
}

func createSettingsView() fyne.CanvasObject {
	return widget.NewLabel("Settings View")
}

func main() {
	myApp := app.New()
	myWindow := myApp.NewWindow("Manga Reader")

	mainLayout := createMainLayout(myWindow)
	myWindow.SetContent(mainLayout)

	myWindow.Resize(fyne.NewSize(800, 600))
	myWindow.ShowAndRun()
}
