package config

import (
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"path/filepath"
)

type Config struct {
	LibraryDir    string `json:"libraryDir"`
	DownloadsDir  string `json:"downloadsDir"`
	Theme         string `json:"theme"`
	Workers       int    `json:"workers"`
	EngineURL     string `json:"engineURL,omitempty"`
	RepositoryURL string `json:"repositoryURL,omitempty"`
}

func Default() Config {
	home, _ := os.UserHomeDir()
	lib := filepath.Join(home, "Yomu")
	return Config{
		LibraryDir:   lib,
		DownloadsDir: filepath.Join(lib, "downloads"),
		Theme:        "dark",
		Workers:      3,
		EngineURL:    "http://127.0.0.1:4567",
	}
}

func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "yomu", "config.json"), nil
}

func Load(path string) (Config, error) {
	cfg := Default()
	if path == "" {
		var err error
		path, err = Path()
		if err != nil {
			return cfg, err
		}
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return cfg, err
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return cfg, err
	}
	if cfg.LibraryDir == "" {
		cfg.LibraryDir = Default().LibraryDir
	}
	if cfg.DownloadsDir == "" {
		cfg.DownloadsDir = filepath.Join(cfg.LibraryDir, "downloads")
	}
	if cfg.Theme == "" {
		cfg.Theme = "dark"
	}
	if cfg.Workers < 1 {
		cfg.Workers = 1
	}
	return cfg, cfg.Validate()
}

func (c Config) Validate() error {
	if c.LibraryDir == "" {
		return errors.New("config: empty library directory")
	}
	if c.Workers < 1 {
		return errors.New("config: workers must be at least 1")
	}
	if c.EngineURL != "" {
		u, err := url.Parse(c.EngineURL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return errors.New("config: engine URL must use http or https and have a host")
		}
	}
	if c.RepositoryURL != "" {
		u, err := url.Parse(c.RepositoryURL)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return errors.New("config: repository URL must use http or https and have a host")
		}
	}
	return nil
}

func (c Config) Save(path string) error {
	if path == "" {
		var err error
		path, err = Path()
		if err != nil {
			return err
		}
	}
	if err := c.Validate(); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
