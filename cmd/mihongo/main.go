package main

import (
	"log"
	"os"

	"github.com/NeroQue/MihonGo/internal/app"
)

func main() {
	// Set up logging to a file
	logFile, err := os.OpenFile("mihongo.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Fatalf("Failed to open log file: %v", err)
	}
	defer logFile.Close()
	log.SetOutput(logFile)

	app, err := app.New()
	if err != nil {
		log.Fatalf("Failed to create app: %v", err)
	}

	if err := app.Run(); err != nil {
		log.Fatalf("Error running app: %v", err)
	}
}