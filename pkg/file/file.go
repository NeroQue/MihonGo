package file

import (
	"io"
	"os"
	"path/filepath"
)

// EnsureDir creates a directory if it doesn't exist
func EnsureDir(path string) error {
	return os.MkdirAll(path, os.ModePerm)
}

// Copy copies a file from src to dst
func Copy(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	return err
}

// IsImageFile checks if a file is an image based on its extension
func IsImageFile(path string) bool {
	ext := filepath.Ext(path)
	switch ext {
	case ".jpg", ".jpeg", ".png", ".gif":
		return true
	default:
		return false
	}
}

// CopyDir copies the contents of src directory to dst directory
func CopyDir(src, dst string) error {
    return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
        if err != nil {
            return err
        }

        relPath, err := filepath.Rel(src, path)
        if err != nil {
            return err
        }

        dstPath := filepath.Join(dst, relPath)

        if info.IsDir() {
            return os.MkdirAll(dstPath, info.Mode())
        }

        return Copy(path, dstPath)
    })
}

// CopyDirContents copies the contents of src directory to dst directory
// This is similar to CopyDir but doesn't create the src directory in dst
func CopyDirContents(src, dst string) error {
    entries, err := os.ReadDir(src)
    if err != nil {
        return err
    }

    for _, entry := range entries {
        srcPath := filepath.Join(src, entry.Name())
        dstPath := filepath.Join(dst, entry.Name())

        if entry.IsDir() {
            if err := os.MkdirAll(dstPath, 0755); err != nil {
                return err
            }
            if err := CopyDir(srcPath, dstPath); err != nil {
                return err
            }
        } else {
            if err := Copy(srcPath, dstPath); err != nil {
                return err
            }
        }
    }
    
    return nil
}
