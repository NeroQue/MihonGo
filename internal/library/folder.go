package library

import (
	"io"
	"log"
	"os"
	"path/filepath"
)

func CreateLibraryFolder() (string, error) {
	exePath, err := os.Executable()
	if err != nil {
		return "", err
	}
	
	libraryPath := filepath.Join(filepath.Dir(exePath), "library")

	if err := ensureLibraryFolder(libraryPath); err != nil {
		return "", err
	}

	return libraryPath, nil
}

func ensureLibraryFolder(path string) error {
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		log.Println("Library folder already exists at:", path)
		return nil
	}

	if err := os.MkdirAll(path, os.ModePerm); err != nil {
		return err
	}

	log.Println("Library folder created at:", path)
	return nil
}

func IsDirEmpty(path string) (bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer f.Close()

	_, err = f.Readdirnames(1)
	return err == io.EOF, nil
}
