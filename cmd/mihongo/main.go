//go:build windows
// +build windows

package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/NeroQue/MihonGo/internal/app"
)

func main() {
	// Set up logging first thing
	logFile, err := setupLogging()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to set up logging: %v\n", err)
		os.Exit(1)
	}
	if logFile != nil {
		defer func() {
			log.Printf("=== Application Exited Successfully ===")
			logFile.Sync()
			logFile.Close()
		}()
	}

	// Force a test log message to stderr first
	fmt.Fprintf(os.Stderr, "Starting MihonGo Application...\n")

	log.Println("=== Starting MihonGo Application ===")
	log.Printf("Start time: %s\n", time.Now().Format(time.RFC3339))

	if err := run(); err != nil {
		log.Printf("Fatal error: %v", err)
		os.Exit(1)
	}
}

func run() error {
	log.Println("Initializing application...")

	// Create a new application instance
	log.Println("Creating new application instance...")
	app, err := app.New()
	if err != nil {
		log.Printf("Failed to create application: %v", err)
		return fmt.Errorf("failed to create application: %w", err)
	}
	log.Println("Application instance created successfully")

	// Run the application
	log.Println("Starting application...")
	err = app.Run()
	if err != nil {
		log.Printf("Application error: %v", err)
		return fmt.Errorf("application error: %w", err)
	}

	log.Println("Application shutdown completed")
	return nil
}

func setupLogging() (*os.File, error) {
	// Create logs directory if it doesn't exist
	logDir := "logs"
	if err := os.MkdirAll(logDir, 0755); err != nil {
		// If we can't create the logs directory, try using a fallback location
		logDir = filepath.Join(os.TempDir(), "MihonGo")
		if err := os.MkdirAll(logDir, 0755); err != nil {
			// If we still can't create the directory, log to stderr only
			log.SetOutput(os.Stderr)
			log.SetFlags(log.LstdFlags | log.Lshortfile)
			log.Printf("Failed to create logs directory, logging to stderr only: %v", err)
			return nil, nil // Return nil, nil for stderr fallback
		}
	}

	// Create a log file with timestamp
	timestamp := time.Now().Format("20060102-150405")
	logPath := filepath.Join(logDir, fmt.Sprintf("mihongo_%s.log", timestamp))

	// Try to open the log file with appropriate permissions
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		// If we can't open the log file, log to stderr
		log.SetOutput(os.Stderr)
		log.SetFlags(log.LstdFlags | log.Lshortfile)
		log.Printf("Failed to open log file %s: %v", logPath, err)
		return nil, fmt.Errorf("failed to open log file: %w", err)
	}

	// For GUI applications, we want to log to file only, not console
	// Since there's no console window in GUI mode
	log.SetOutput(logFile)
	log.SetFlags(log.LstdFlags | log.Lmicroseconds | log.Lshortfile)

	// Log the log file location
	absPath, _ := filepath.Abs(logPath)

	// Write to stderr for console applications, but this won't show in GUI mode
	fmt.Fprintf(os.Stderr, "Log file created at: %s\n", absPath)

	// Write to the log file
	log.Printf("=== Logging started ===")
	log.Printf("Log file: %s", absPath)
	log.Printf("Process ID: %d", os.Getpid())
	log.Printf("Working directory: %s", getWorkingDir())
	log.Printf("Command line: %v", os.Args)

	// Log environment variables (truncated for readability)
	envVars := os.Environ()
	if len(envVars) > 0 {
		log.Printf("Environment variables: %v", envVars)
	}

	// Ensure the log file is closed on exit
	runtime.SetFinalizer(logFile, func(f *os.File) {
		if err := f.Sync(); err != nil {
			log.Printf("Failed to sync log file: %v", err)
		}
		if err := f.Close(); err != nil {
			log.Printf("Failed to close log file: %v", err)
		}
	})

	return logFile, nil
}

// getWorkingDir returns the current working directory, or an error message if it can't be determined
func getWorkingDir() string {
	wd, err := os.Getwd()
	if err != nil {
		return fmt.Sprintf("[error getting working directory: %v]", err)
	}
	return wd
}
