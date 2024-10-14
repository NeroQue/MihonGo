//go:build windows
// +build windows

package main

import (
	"log"
	"os"

	"github.com/NeroQue/MihonGo/internal/app"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("Error running application: %v", err)
	}
}

func run() error {
	if err := setupLogging(); err != nil {
		return err
	}

	app, err := app.New()
	if err != nil {
		return err
	}

	return app.Run()
}

func setupLogging() error {
	logFile, err := os.OpenFile("mihongo.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		return err
	}
	log.SetOutput(logFile)
	return nil
}
