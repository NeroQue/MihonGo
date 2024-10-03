package library

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/NeroQue/MihonGo/pkg/archive"
)

type Manga struct {
	Name       string
	Path       string
	CoverImage string
}

func NewManga(path string) (*Manga, error) {
	name := filepath.Base(path)
	coverImage := filepath.Join(path, "cover.png")
	if _, err := os.Stat(coverImage); os.IsNotExist(err) {
		coverImage = filepath.Join(path, "cover.jpg")
		if _, err := os.Stat(coverImage); os.IsNotExist(err) {
			coverImage = ""
		}
	}

	// Find the manga file
	var mangaFile string
	err := filepath.Walk(path, func(filePath string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			ext := strings.ToLower(filepath.Ext(filePath))
			if ext == ".cbz" || ext == ".zip" || ext == ".pdf" {
				mangaFile = filePath
				return filepath.SkipDir
			}
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	if mangaFile == "" {
		return nil, fmt.Errorf("no supported manga file found in %s", path)
	}

	return &Manga{
		Name:       name,
		Path:       mangaFile,
		CoverImage: coverImage,
	}, nil
}

func (m *Manga) ExtractPages() ([]string, error) {
	return archive.ExtractPages(m.Path)
}
