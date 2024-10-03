package library

import (
    "log"
    "os"
    "path/filepath"
)

func CreateLibraryFolder() (string, error) {
    exePath, err := os.Executable()
    if err != nil {
        return "", err
    }
    exePath = filepath.Dir(exePath)
    libraryPath := filepath.Join(exePath, "library")

    // Check if the library folder already exists
    if _, err := os.Stat(libraryPath); !os.IsNotExist(err) {
        // Library folder exists, return it
        log.Println("Library folder already exists at:", libraryPath)
        return libraryPath, nil
    }

    // Library folder doesn't exist, create it
    err = os.MkdirAll(libraryPath, os.ModePerm)
    log.Println("Library folder created at:", libraryPath)
    if err != nil {
        return "", err
    }
    return libraryPath, nil
}
