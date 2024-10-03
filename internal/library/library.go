package library

import (
	// "os"
	"io"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"

	"github.com/NeroQue/MihonGo/pkg/file"
)

type Library struct {
	Path string
	Mangas []*Manga
}

func New(path string) (*Library, error) {
	if err := file.EnsureDir(path); err != nil {
		return nil, err
	}

	lib := &Library{
		Path: path,
	}

	if err := lib.LoadMangas(); err != nil {
		return nil, err
	}

	return lib, nil
}

func (l *Library) LoadMangas() error {
	files, err := ioutil.ReadDir(l.Path)
	if err != nil {
		return err
	}

	for _, f := range files {
		if f.IsDir() {
			mangaPath := filepath.Join(l.Path, f.Name())
			// Check if the directory is empty
			if isEmpty, _ := isDirEmpty(mangaPath); !isEmpty {
				manga, err := NewManga(mangaPath)
				if err != nil {
					log.Printf("Error loading manga from %s: %v", mangaPath, err)
					continue
				}
				l.Mangas = append(l.Mangas, manga)
			} else {
				log.Printf("Skipping empty directory: %s", mangaPath)
			}
		}
	}

	return nil
}

func (l *Library) AddManga(name string, filePath string) error {
	mangaPath := filepath.Join(l.Path, name)
	if err := file.EnsureDir(mangaPath); err != nil {
		return err
	}

	destPath := filepath.Join(mangaPath, filepath.Base(filePath))
	if err := file.Copy(filePath, destPath); err != nil {
		return err
	}

	manga, err := NewManga(mangaPath)
	if err != nil {
		return err
	}

	l.Mangas = append(l.Mangas, manga)
	return nil
}

func isDirEmpty(path string) (bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer f.Close()

	_, err = f.Readdirnames(1)
	if err == io.EOF {
		return true, nil
	}
	return false, err
}