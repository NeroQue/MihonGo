package archive

import (
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/mholt/archiver/v3"
	"github.com/NeroQue/MihonGo/pkg/file"
)

func ExtractPages(filePath string) ([]string, error) {
	ext := strings.ToLower(filepath.Ext(filePath))
	switch ext {
	case ".cbz", ".zip":
		return extractArchivePages(filePath)
	case ".pdf":
		return extractPDFPages(filePath)
	default:
		return nil, fmt.Errorf("unsupported file type: %s", ext)
	}
}

func extractArchivePages(filePath string) ([]string, error) {
	tempDir, err := ioutil.TempDir("", "comic_extract")
	if err != nil {
		return nil, err
	}

	err = archiver.Unarchive(filePath, tempDir)
	if err != nil {
		os.RemoveAll(tempDir)
		return nil, err
	}

	var pages []string
	err = filepath.Walk(tempDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && file.IsImageFile(path) {
			pages = append(pages, path)
		}
		return nil
	})

	if err != nil {
		os.RemoveAll(tempDir)
		return nil, err
	}

	sort.Strings(pages)
	return pages, nil
}

func extractPDFPages(filePath string) ([]string, error) {
	// TODO: Implement PDF page extraction
	// For now, we'll return a placeholder
	return []string{filePath}, nil
}
