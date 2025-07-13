//go:build !js && !wasm
// +build !js,!wasm

package ui

import (
	"net/url"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type AboutView struct {
	window  fyne.Window
	content *fyne.Container
}

func NewAboutView(window fyne.Window) *AboutView {
	av := &AboutView{
		window:  window,
		content: container.NewVBox(),
	}
	av.createContent()
	return av
}

func (av *AboutView) createContent() {
	// Create a container for the logo with padding
	logo := canvas.NewImageFromResource(theme.FyneLogo())
	logo.SetMinSize(fyne.NewSize(128, 128))
	logo.FillMode = canvas.ImageFillContain
	logoContainer := container.NewPadded(logo)

	// Create a container for the title with custom styling
	title := widget.NewLabel("MihonGo")
	title.TextStyle = fyne.TextStyle{Bold: true}
	title.Alignment = fyne.TextAlignCenter
	titleContainer := container.NewPadded(title)

	// Create a container for the version with custom styling
	version := widget.NewLabel("Version 0.0.1")
	version.Alignment = fyne.TextAlignCenter
	versionContainer := container.NewPadded(version)

	// Create a container for the description with custom styling
	description := widget.NewLabel("MihonGo is an open-source manga and comic reader application built with Go and Fyne.")
	description.Wrapping = fyne.TextWrapWord
	description.Alignment = fyne.TextAlignCenter
	descriptionContainer := container.NewPadded(description)

	// Create a container for the GitHub link with custom styling
	githubLink := widget.NewHyperlink("GitHub Repository", parseURL("https://github.com/NeroQue/MihonGo"))
	githubLink.Alignment = fyne.TextAlignCenter
	githubContainer := container.NewPadded(githubLink)

	// Create a container for the credits with custom styling
	credits := widget.NewLabel("Created by NeroQue")
	credits.Alignment = fyne.TextAlignCenter
	creditsContainer := container.NewPadded(credits)

	// Create a container for the content with a background
	content := container.NewStack(
		canvas.NewRectangle(theme.BackgroundColor()),
		container.NewVBox(
			logoContainer,
			titleContainer,
			versionContainer,
			widget.NewSeparator(),
			descriptionContainer,
			widget.NewSeparator(),
			githubContainer,
			creditsContainer,
		),
	)

	av.content = content
}

func (av *AboutView) Content() fyne.CanvasObject {
	return av.content
}

func parseURL(urlStr string) *url.URL {
	url, _ := url.Parse(urlStr)
	return url
}
