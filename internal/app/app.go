//go:build !js && !wasm
// +build !js,!wasm

package app

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/NeroQue/MihonGo/internal/config"
	"github.com/NeroQue/MihonGo/internal/library"
	"github.com/NeroQue/MihonGo/internal/sources"
	_ "github.com/NeroQue/MihonGo/internal/sources/comick"
	_ "github.com/NeroQue/MihonGo/internal/sources/mangadex"
	"github.com/NeroQue/MihonGo/internal/ui"
)

// App represents the main application
type App struct {
	fyneApp       fyne.App
	mainWindow    fyne.Window
	library       *library.Library
	sourceManager *sources.Manager
	config        *config.Config
	ui            *ui.UI
}

// New creates a new instance of the application
func New() (*App, error) {
	log.Println("=== Initializing MihonGo Application ===")
	log.Printf("Starting application initialization at %s", time.Now().Format(time.RFC3339))

	var errMsg string

	// Initialize configuration first
	log.Println("Loading application configuration...")
	cfg := config.NewConfig()
	if cfg == nil {
		errMsg = "failed to create application configuration"
		log.Println("Error:", errMsg)
		return nil, fmt.Errorf(errMsg)
	}

	// Load configuration from file
	if err := cfg.Load(); err != nil {
		log.Printf("Warning: Failed to load configuration: %v", err)
		// Continue with default config
	}
	cfg.ThemeApplyCallback = func(themeName string) {
		// Create MihonTheme with the appropriate variant
		var variant fyne.ThemeVariant
		if themeName == "Dark" {
			variant = theme.VariantDark
		} else {
			variant = theme.VariantLight
		}

		// Create a custom theme that always uses the specified variant
		customTheme := ui.NewMihonThemeWithVariant(variant)
		fyne.CurrentApp().Settings().SetTheme(customTheme)
	}
	log.Printf("Configuration loaded - Theme: %s, LibraryDir: %s", cfg.Theme, cfg.LibraryDir)
	log.Println("Application configuration loaded successfully")

	// Create Fyne application with a unique ID for preferences
	log.Println("Initializing Fyne application...")
	fyneApp := app.NewWithID("com.neroque.mihongo")
	if fyneApp == nil {
		errMsg = "failed to create Fyne application"
		log.Println("Error:", errMsg)
		return nil, fmt.Errorf(errMsg)
	}
	log.Println("Fyne application initialized successfully")

	// Prompt for library folder if not set
	if cfg.LibraryDir == "" {
		// Set a default library directory first to prevent hanging
		homeDir, err := os.UserHomeDir()
		if err != nil {
			log.Printf("Warning: Failed to get user home directory: %v", err)
			homeDir = "."
		}
		defaultLibPath := filepath.Join(homeDir, "MihonGo")
		cfg.LibraryDir = defaultLibPath
		cfg.Save()
		log.Printf("Set default library folder: %s", cfg.LibraryDir)

		// Show a non-blocking dialog to let user change it if desired
		go func() {
			// Use fyne.DoAndWait to ensure UI operations are on the main thread
			fyne.DoAndWait(func() {
				mainWindow := fyneApp.NewWindow("Select Library Folder")
				mainWindow.Resize(fyne.NewSize(600, 400))
				mainWindow.CenterOnScreen()

				content := container.NewVBox(
					widget.NewLabel("MihonGo has been set up with a default library folder:"),
					widget.NewLabel(cfg.LibraryDir),
					widget.NewSeparator(),
					widget.NewLabel("You can change this location if desired, or click 'Use Default' to continue."),
				)

				useDefaultBtn := widget.NewButton("Use Default", func() {
					mainWindow.Close()
				})

				changeFolderBtn := widget.NewButton("Change Folder", func() {
					dialog.ShowFolderOpen(func(uri fyne.ListableURI, err error) {
						if err != nil {
							dialog.ShowError(err, mainWindow)
							return
						}
						if uri != nil {
							cfg.LibraryDir = uri.Path()
							cfg.Save()
							log.Printf("User selected new library folder: %s", cfg.LibraryDir)
						}
						mainWindow.Close()
					}, mainWindow)
				})

				buttons := container.NewHBox(useDefaultBtn, changeFolderBtn)
				content.Add(buttons)

				mainWindow.SetContent(content)
				mainWindow.Show()
			})
		}()
	}

	// Apply configuration settings (after Fyne app is initialized)
	log.Println("Applying configuration settings...")
	cfg.ApplySettings()
	log.Println("Configuration settings applied successfully")

	// Initialize sources manager
	log.Println("Initializing sources manager...")
	sourceManager, err := sources.NewManager()
	if err != nil {
		errMsg = fmt.Sprintf("failed to initialize sources manager: %v", err)
		log.Println("Error:", errMsg)
		return nil, fmt.Errorf(errMsg)
	}
	log.Println("Sources manager initialized successfully")

	// Get available sources
	sourcesList := sourceManager.List()
	if len(sourcesList) == 0 {
		errMsg = "no manga sources available"
		log.Println("Error:", errMsg)
		return nil, fmt.Errorf(errMsg)
	}

	// Initialize library
	log.Println("Initializing library...")
	libPath := cfg.LibraryDir
	if libPath == "" {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			log.Printf("Warning: Failed to get user home directory: %v", err)
			homeDir = "."
		}
		libPath = filepath.Join(homeDir, "MihonGo")
	}

	// Create library directory if it doesn't exist
	if err := os.MkdirAll(libPath, 0755); err != nil {
		errMsg = fmt.Sprintf("failed to create library directory: %v", err)
		log.Println("Error:", errMsg)
		return nil, fmt.Errorf(errMsg)
	}

	lib, err := library.New(libPath)
	if err != nil {
		errMsg = fmt.Sprintf("failed to initialize library: %v", err)
		log.Println("Error:", errMsg)
		return nil, fmt.Errorf(errMsg)
	}

	// Load existing mangas
	log.Println("Loading manga collection...")
	if err := lib.Load(); err != nil {
		log.Printf("Warning: Failed to load existing mangas: %v", err)
	}

	log.Printf("Library initialized with %d manga(s)", len(lib.Mangas))

	// Create main window
	log.Println("Creating main window...")
	mainWindow := fyneApp.NewWindow("MihonGo")
	if mainWindow == nil {
		errMsg = "failed to create main window"
		log.Println("Error:", errMsg)
		return nil, fmt.Errorf(errMsg)
	}

	// Set window size and position
	mainWindow.Resize(fyne.NewSize(1024, 768))
	mainWindow.CenterOnScreen()

	// Restore old UI: sidebar + main content
	log.Println("Initializing UI...")

	// Main content area (stack for library/search/reader)
	mainContent := container.NewStack()

	// Library view
	libraryView, err := ui.NewLibraryView(mainWindow, lib, cfg, sourceManager)
	if err != nil {
		errMsg = "failed to initialize library view: " + err.Error()
		log.Println("Error:", errMsg)
		return nil, fmt.Errorf(errMsg)
	}
	mainContent.Add(libraryView.Content())

	// Sidebar
	sidebar := ui.NewSidebar(mainWindow, mainContent, lib, cfg, sourceManager)

	// Compose split layout
	split := container.New(
		ui.NewFixedSplitLayout(ui.ExpandedWidth),
		sidebar,
		mainContent,
	)

	mainWindow.SetContent(split)

	// Set up window close handler
	mainWindow.SetCloseIntercept(func() {
		log.Println("Window close requested")
		mainWindow.Hide() // Hide window instead of closing immediately
		// The actual shutdown will be handled by the application's Run method
	})

	// Set up theme based on configuration
	log.Println("Initializing theme...")
	// Theme is already applied in cfg.ApplySettings() above, no need to override

	// Set up the application
	return &App{
		fyneApp:       fyneApp,
		mainWindow:    mainWindow,
		library:       lib,
		sourceManager: sourceManager,
		config:        cfg,
	}, nil
}

// shutdown performs cleanup tasks before the application exits
// shutdown performs cleanup tasks before the application exits
func (a *App) shutdown() {
	log.Println("Shutting down application...")

	// Save any pending changes
	if a.library != nil {
		log.Println("Saving library state...")
		if err := a.library.Save(); err != nil {
			log.Printf("Error saving library: %v", err)
		}
	}

	// Save configuration
	if a.config != nil {
		log.Println("Saving configuration...")
		if err := a.config.Save(); err != nil {
			log.Printf("Error saving configuration: %v", err)
		}
	}

	// Close the main window
	if a.mainWindow != nil {
		a.mainWindow.Close()
	}

	log.Println("Application shutdown complete")
}

// Run starts the application main loop
func (a *App) Run() error {
	log.Println("Starting application main loop...")

	// Show the main window
	a.mainWindow.Show()

	// Get available sources
	log.Println("Fetching available manga sources...")
	sourcesList := a.sourceManager.List()
	log.Printf("Found %d available sources", len(sourcesList))

	if len(sourcesList) == 0 {
		errMsg := "no manga sources available"
		log.Println("Error:", errMsg)
		return fmt.Errorf(errMsg)
	}

	// Set window title and size
	a.mainWindow.SetTitle("MihonGo - Manga Reader")
	a.mainWindow.Resize(fyne.NewSize(1200, 800))

	// Set up window close handler
	a.mainWindow.SetCloseIntercept(func() {
		log.Println("Window close requested")
		a.shutdown()
	})

	// Show the main window
	log.Println("Showing main window")
	a.mainWindow.Show()

	// Start the main loop
	log.Println("Starting main loop")
	a.fyneApp.Run()

	log.Println("Main loop exited")
	return nil
}
