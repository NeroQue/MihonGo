package main

import (
	"fmt"
	"time"

	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func main() {
    myApp := app.New()
    myWindow := myApp.NewWindow("Manga Reader")

    hello := widget.NewLabel("Welcome to your Manga Reader!")
    myWindow.SetContent(container.NewVBox(hello))

    button := widget.NewButton("Click Me!", func ()  {
        fmt.Println(time.Now())
    })
    myWindow.SetContent(container.NewVBox(button))

    myWindow.ShowAndRun()
}

