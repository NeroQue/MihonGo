package library

import (
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/NeroQue/MihonGo/pkg/file"
)

type Library struct {
	Path   string
	Mangas []*Manga
}

func New(path string) (*Library, error) {
	// Only create directory if a path is provided
	if path != "" {
		if err := file.EnsureDir(path); err != nil {
			return nil, err
		}
	}

	lib := &Library{
		Path: path,
	}

	// Only load mangas if we have a path
	if path != "" {
		if err := lib.LoadMangas(); err != nil {
			return nil, err
		}
	}

	return lib, nil
}

func (l *Library) LoadMangas() error {
	files, err := ioutil.ReadDir(l.Path)
	if err != nil {
		return err
	}

	var wg sync.WaitGroup
	mangaChan := make(chan *Manga, len(files))
	errChan := make(chan error, len(files))

	for _, f := range files {
		if f.IsDir() {
			wg.Add(1)
			go func(f os.FileInfo) {
				defer wg.Done()
				mangaPath := filepath.Join(l.Path, f.Name())
				manga, err := CreateManga(mangaPath)
				if err != nil {
					errChan <- fmt.Errorf("error loading manga from %s: %v", mangaPath, err)
					return
				}
				mangaChan <- manga
			}(f)
		}
	}

	go func() {
		wg.Wait()
		close(mangaChan)
		close(errChan)
	}()

	for manga := range mangaChan {
		l.Mangas = append(l.Mangas, manga)
	}

	for err := range errChan {
		log.Println(err)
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

	manga, err := CreateManga(mangaPath)
	if err != nil {
		return err
	}

	l.Mangas = append(l.Mangas, manga)
	return nil
}

func (l *Library) MangaExists(name string) bool {
	for _, manga := range l.Mangas {
		if manga.Name == name {
			return true
		}
	}
	return false
}

func MangaTypeFromPath(path string) MangaType {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".zip", ".cbz":
		return MangaTypeArchive
	case ".pdf":
		return MangaTypePDF
	default:
		return MangaTypeFolder
	}
}
