package ui

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
	"github.com/NeroQue/MihonGo/internal/library"
)

type MangaDetailsView struct {
	window fyne.Window
	manga  *library.Manga
	content *fyne.Container
}

func NewMangaDetailsView(window fyne.Window, manga *library.Manga) (*MangaDetailsView, error) {
	if window == nil {
		log.Printf("window is nil")
		return nil, fmt.Errorf("window is nil")
	}
	if manga == nil {
		log.Printf("manga is nil")
		return nil, fmt.Errorf("manga is nil")
	}

	mdv := &MangaDetailsView{
		window:  window,
		manga:   manga,
		content: container.NewStack(),
	}

	err := mdv.createContent()
	if err != nil {
		log.Printf("failed to create manga details view content: %v", err)
		return nil, fmt.Errorf("failed to create manga details view content: %v", err)
	}

	return mdv, nil
}

func (mdv *MangaDetailsView) createContent() error {
	titleLabel := widget.NewLabel(mdv.manga.Name)
	titleLabel.TextStyle = fyne.TextStyle{Bold: true}

	chaptersGrid := container.NewGridWithRows(4)

	chapters, err := mdv.getChapters()
	if err != nil {
		return fmt.Errorf("failed to get chapters: %v", err)
	}

	for _, chapter := range chapters {
		chapterButton := widget.NewButton(chapter, func() {
			mdv.openReader(chapter)
		})
		chaptersGrid.Add(chapterButton)
	}

	header := container.NewVBox(
		titleLabel,
		widget.NewLabel("Chapters:"),
	)

	content := container.New(layout.NewBorderLayout(
		header, nil, nil, nil),
		header,
		container.NewVScroll(chaptersGrid),
	)

	mdv.content.Objects = []fyne.CanvasObject{content}
	return nil
}

func (mdv *MangaDetailsView) getChapters() ([]string, error) {
	mangaDir := mdv.manga.Path
	var chapters []string

	if mdv.manga.Type == library.MangaTypeArchive {
		// If it's an archive, just return the archive file name
		chapters = append(chapters, filepath.Base(mangaDir))
	} else {
		// Look for archive files and folders
		files, err := os.ReadDir(mangaDir)
		if err != nil {
			log.Printf("failed to read manga directory: %v", err)
			return nil, fmt.Errorf("failed to read manga directory: %v", err)
		}

		for _, file := range files {
			fileName := file.Name()
			if file.IsDir() || strings.HasSuffix(fileName, ".cbz") || strings.HasSuffix(fileName, ".zip") || strings.HasSuffix(fileName, ".pdf") {
				chapters = append(chapters, fileName)
			}
		}
	}
	log.Printf("chapters: %v", chapters)

	// Sort chapters
	sort.Strings(chapters)

	return chapters, nil
}

func (mdv *MangaDetailsView) openReader(chapter string) {
	var chapterPath string
	if mdv.manga.Type == library.MangaTypeArchive {
		chapterPath = mdv.manga.Path
	} else {
		chapterPath = filepath.Join(mdv.manga.Path, chapter)
	}
	log.Printf("MangaPath: %s", mdv.manga.Path)
	log.Printf("Chapter: %s", chapter)
	log.Printf("ChapterPath: %s", chapterPath)

	// Check if the chapter is a file or a directory
	fileInfo, err := os.Stat(chapterPath)
	if err != nil {
		log.Printf("Error getting file info: %v", err)
		return
	}

	var chapterManga *library.Manga
	if fileInfo.IsDir() {
		log.Printf("Chapter is a directory")
		// For directories, we need to find the image files inside
		imageFiles, err := findImageFiles(chapterPath)
		if err != nil {
			log.Printf("Error finding image files: %v", err)
			return
		}
		chapterManga = &library.Manga{
			Name: mdv.manga.Name,
			Path: chapterPath,
			Type: library.MangaTypeFolder,
			Pages: imageFiles,
		}
	} else {
		log.Printf("Chapter is a file")
		chapterManga = &library.Manga{
			Name: mdv.manga.Name,
			Path: chapterPath,
			Type: library.MangaTypeArchive,
		}
	}

	log.Printf("Opening reader with chapterManga: %+v", chapterManga)
	ShowReaderView(mdv.window, chapterManga)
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

func (mdv *MangaDetailsView) Content() fyne.CanvasObject {
	return mdv.content
}
