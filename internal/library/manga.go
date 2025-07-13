package library

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/NeroQue/MihonGo/pkg/archive"
)

type MangaType int

const (
	MangaTypeArchive MangaType = iota
	MangaTypePDF
	MangaTypeFolder
	MangaTypeOnline
)

// Manga struct to store manga information
type Manga struct {
	Name       string
	Path       string
	CoverImage string
	Type       MangaType
	Pages      []string
}

// OnlineManga struct to store online manga information
type OnlineManga struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	CoverURL    string    `json:"cover_url"`
	URL         string    `json:"url"`
	Status      string    `json:"status"`
	Authors     []string  `json:"authors"`
	Artists     []string  `json:"artists"`
	Genres      []string  `json:"genres"`
	Source      string    `json:"source"`
	AddedAt     time.Time `json:"added_at"`
}

// Function to create a new Manga
func CreateManga(path string) (*Manga, error) {
	log.Printf("Creating manga from path: %s", path)
	mangaName := filepath.Base(path)

	coverImagePath := ""
	if _, err := os.Stat(filepath.Join(path, "cover.png")); err == nil {
		coverImagePath = filepath.Join(path, "cover.png")
	} else if _, err := os.Stat(filepath.Join(path, "cover.jpg")); err == nil {
		coverImagePath = filepath.Join(path, "cover.jpg")
	}

	files, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}

	var mangaType MangaType
	var mangaFilePath string
	var pages []string

	for _, file := range files {
		fileName := file.Name()
		if file.IsDir() {
			mangaType = MangaTypeFolder
			mangaFilePath = path
			// Populate pages for folder type
			pages, err = findImageFiles(path)
			if err != nil {
				log.Printf("Error finding image files: %v", err)
				return nil, err
			}
			break
		} else if strings.HasSuffix(fileName, ".cbz") || strings.HasSuffix(fileName, ".zip") || strings.HasSuffix(fileName, ".pdf") {
			mangaType = MangaTypeArchive
			mangaFilePath = filepath.Join(path, fileName)
			break
		}
	}

	if mangaFilePath == "" {
		mangaFilePath = path
		mangaType = MangaTypeFolder
		// Populate pages for folder type
		pages, err = findImageFiles(path)
		if err != nil {
			log.Printf("Error finding image files: %v", err)
			return nil, err
		}
	}

	log.Printf("Manga created with Name: %s, Path: %s, CoverImage: %s, Type: %v, Pages: %v", mangaName, mangaFilePath, coverImagePath, mangaType, pages)
	return &Manga{
		Name:       mangaName,
		Path:       mangaFilePath,
		CoverImage: coverImagePath,
		Type:       mangaType,
		Pages:      pages,
	}, nil
}

// Function to extract pages from the manga
func (m *Manga) GetPages() ([]string, error) {
	if m.Type == MangaTypeFolder {
		return m.Pages, nil
	}
	pages, _, err := archive.ExtractPages(m.Path)
	if err != nil {
		log.Printf("Error extracting pages: %v", err)
		return nil, err
	}
	return pages, nil
}

// Function to print manga information
func (m *Manga) PrintInfo() {
	fmt.Println("Manga Name:", m.Name)
	fmt.Println("Manga File:", m.Path)
	if m.CoverImage != "" {
		fmt.Println("Cover Image:", m.CoverImage)
	} else {
		fmt.Println("No cover image found")
	}
}

func findImageFiles(dirPath string) ([]string, error) {
	var imageFiles []string
	err := filepath.Walk(dirPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			ext := strings.ToLower(filepath.Ext(path))
			if ext == ".jpg" || ext == ".jpeg" || ext == ".png" || ext == ".gif" {
				imageFiles = append(imageFiles, path)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(imageFiles)
	return imageFiles, nil
}
