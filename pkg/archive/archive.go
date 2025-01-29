package archive

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/NeroQue/MihonGo/pkg/file"
	"github.com/mholt/archiver/v3"
	"github.com/unidoc/unipdf/v3/model"
	"github.com/unidoc/unipdf/v3/render"
)

func ExtractPages(filePath string) ([]string, string, error) {
	ext := strings.ToLower(filepath.Ext(filePath))
	switch ext {
	case ".cbz", ".zip":
		return extractArchivePages(filePath)
	case ".pdf":
		pages, err := extractPDFPages(filePath)
		return pages, "", err
	default:
		return nil, "", fmt.Errorf("unsupported file type: %s", ext)
	}
}

func extractArchivePages(filePath string) ([]string, string, error) {
	tempDir, err := os.MkdirTemp("", "mihongo-extract-")
	if err != nil {
		return nil, "", err
	}

	err = archiver.Unarchive(filePath, tempDir)
	if err != nil {
		return nil, "", err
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
		return nil, "", err
	}

	sort.Strings(pages)
	return pages, tempDir, nil
}

func extractPDFPages(filePath string) ([]string, error) {
	tempDir, err := os.MkdirTemp("", "mihongo-pdf-")
	if err != nil {
		return nil, err
	}

	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	pdfReader, err := model.NewPdfReader(file)
	if err != nil {
		return nil, err
	}

	numPages, err := pdfReader.GetNumPages()
	if err != nil {
		return nil, err
	}

	var pages []string
	for i := 1; i <= numPages; i++ {
		page, err := pdfReader.GetPage(i)
		if err != nil {
			return nil, fmt.Errorf("failed to get page %d: %v", i, err)
		}

		device := render.NewImageDevice()
		device.OutputWidth = 1600
		img, err := device.Render(page)
		if err != nil {
			return nil, fmt.Errorf("failed to render page %d: %v", i, err)
		}

		imgPath := filepath.Join(tempDir, fmt.Sprintf("page_%d.png", i))
		f, err := os.Create(imgPath)
		if err != nil {
			return nil, fmt.Errorf("failed to create image file for page %d: %v", i, err)
		}
		defer f.Close()

		err = png.Encode(f, img)
		if err != nil {
			return nil, fmt.Errorf("failed to encode image for page %d: %v", i, err)
		}

		pages = append(pages, imgPath)
	}
	
	return pages, nil
}