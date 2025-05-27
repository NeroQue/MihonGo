//go:build desktop
// +build desktop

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
	logo := canvas.NewImageFromResource(theme.FyneLogo())
	logo.SetMinSize(fyne.NewSize(128, 128))
	logo.FillMode = canvas.ImageFillContain

	title := widget.NewLabel("MihonGo")
	title.TextStyle = fyne.TextStyle{Bold: true}
	title.Alignment = fyne.TextAlignCenter

	version := widget.NewLabel("Version 0.0.1")
	version.Alignment = fyne.TextAlignCenter

	description := widget.NewLabel("MihonGo is an open-source manga and comic reader application built with Go and Fyne.")
	description.Wrapping = fyne.TextWrapWord

	githubLink := widget.NewHyperlink("GitHub Repository", parseURL("https://github.com/NeroQue/MihonGo"))
	githubLink.Alignment = fyne.TextAlignCenter

	credits := widget.NewLabel("Created by NeroQue")
	credits.Alignment = fyne.TextAlignCenter

	av.content = container.NewVBox(
		logo,
		title,
		version,
		widget.NewSeparator(),
		description,
		widget.NewSeparator(),
		githubLink,
		credits,
	)
}

func (av *AboutView) Content() fyne.CanvasObject {
	return av.content
}

func parseURL(urlStr string) *url.URL {
	url, _ := url.Parse(urlStr)
	return url
}
