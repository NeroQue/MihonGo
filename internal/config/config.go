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
	cfg := &Config{
		Theme:            defaultTheme,
		LibraryDir:       getDefaultLibraryDir(),
		ReadingDirection: defaultReadingDirection,
		ImageQuality:     defaultImageQuality,
	}
	err := cfg.Load()
	if err != nil {
		log.Printf("Failed to load config: %v. Using default config.", err)
	}
	return cfg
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
			return c.Save()
		}
		log.Printf("Failed to read config file: %v", err)
		return NewConfig().Save()
	}

	return json.Unmarshal(data, c)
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

func getDefaultLibraryDir() string {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "."
	}
	return filepath.Join(homeDir, "MihonGo Library")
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
    c.LibraryDir = dir
    return os.MkdirAll(dir, 0755)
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
