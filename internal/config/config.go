package config

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

type Config struct {
	Theme            string `json:"theme"`
	LibraryDir       string `json:"libraryDir"`
	ReadingDirection string `json:"readingDirection"`
	ImageQuality     string `json:"imageQuality"`
}

const (
	defaultTheme            = "Light"
	defaultReadingDirection = "Left to Right"
	defaultImageQuality     = "Medium"
)

func NewConfig() *Config {
	return &Config{
		Theme:            defaultTheme,
		LibraryDir:       "",
		ReadingDirection: defaultReadingDirection,
		ImageQuality:     defaultImageQuality,
	}
}

func (c *Config) Load() error {
	configPath := getConfigPath()
	configDir := filepath.Dir(configPath)

	if err := os.MkdirAll(configDir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %v", err)
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			// For new config file, save with empty library directory
			return c.Save()
		}
		log.Printf("Failed to read config file: %v", err)
		// On error, return a new config with empty library directory
		*c = *NewConfig()
		return nil
	}

	// Load the config from file
	if err := json.Unmarshal(data, c); err != nil {
		log.Printf("Failed to parse config file: %v", err)
		*c = *NewConfig()
		return nil
	}

	// Ensure library directory is empty if not explicitly set
	if c.LibraryDir == "" {
		return nil
	}

	// If library directory exists in config, verify it exists
	if _, err := os.Stat(c.LibraryDir); os.IsNotExist(err) {
		// If directory doesn't exist, reset to empty
		c.LibraryDir = ""
		return c.Save()
	}

	return nil
}

func (c *Config) Save() error {
	configPath := getConfigPath()
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(configPath, data, 0644)
}

func getConfigPath() string {
	configDir, err := os.UserConfigDir()
	if err != nil {
		configDir = "."
	}
	return filepath.Join(configDir, "mihongo", "config.json")
}

func (c *Config) EnsureLibraryDir() error {
	return os.MkdirAll(c.LibraryDir, 0755)
}

func ApplyTheme(themeName string) {
	switch themeName {
	case "Dark":
		fyne.CurrentApp().Settings().SetTheme(theme.DarkTheme())
	default:
		fyne.CurrentApp().Settings().SetTheme(theme.LightTheme())
	}
}

func (c *Config) SetLibraryDir(dir string) error {
	// Create the directory if it doesn't exist
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create library directory: %v", err)
	}

	// Update the library directory path
	c.LibraryDir = dir

	// Save the updated configuration
	return c.Save()
}

func (c *Config) SetReadingDirection(direction string) {
	c.ReadingDirection = direction
}

func (c *Config) SetImageQuality(quality string) {
	c.ImageQuality = quality
}

func (c *Config) ApplySettings() {
	switch c.Theme {
	case "Dark":
		fyne.CurrentApp().Settings().SetTheme(theme.DarkTheme())
	default:
		fyne.CurrentApp().Settings().SetTheme(theme.LightTheme())
	}

	// Add other setting applications as needed
}

// HasLibraryDir returns true if a library directory is set
func (c *Config) HasLibraryDir() bool {
	return c.LibraryDir != ""
}
