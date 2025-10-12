package image

import (
	"bytes"
	"fmt"
	"image/png"
	"io/ioutil"
	"os"
	"path/filepath"
	"sort"

	"github.com/mholt/archiver/v3"
	"github.com/nfnt/resize"
	"github.com/unidoc/unipdf/v3/model"
	"github.com/unidoc/unipdf/v3/render"
	"github.com/NeroQue/MihonGo/pkg/file"
)

func GetFirstPageImage(filePath string) ([]byte, error) {
	ext := filepath.Ext(filePath)
	switch ext {
	case ".pdf":
		return getFirstPDFPageAsImage(filePath)
	case ".cbz", ".zip":
		return getFirstArchiveImage(filePath)
	case ".jpg", ".jpeg", ".png", ".gif":
		return ioutil.ReadFile(filePath)
	default:
		return nil, fmt.Errorf("unsupported file type: %s", ext)
	}
}

func getFirstPDFPageAsImage(filePath string) ([]byte, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	reader, err := model.NewPdfReader(f)
	if err != nil {
		return nil, err
	}

	page, err := reader.GetPage(1)
	if err != nil {
		return nil, err
	}

	// Directly render the page to an image with higher resolution
	device := render.NewImageDevice()
	device.OutputWidth = 1200 // Increased resolution for better quality
	img, err := device.Render(page)
	if err != nil {
		return nil, err
	}

	// Resize the image to a larger thumbnail size
	thumbnail := resize.Resize(300, 0, img, resize.Lanczos3)

	var buf bytes.Buffer
	err = png.Encode(&buf, thumbnail)
	if err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

func getFirstArchiveImage(filePath string) ([]byte, error) {
	tempDir, err := ioutil.TempDir("", "archive_extract")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tempDir)

	err = archiver.Unarchive(filePath, tempDir)
	if err != nil {
		return nil, err
	}

	var imageFile string
	var files []string
	err = filepath.Walk(tempDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			files = append(files, path)
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	sort.Slice(files, func(i, j int) bool {
		return filepath.Base(files[i]) < filepath.Base(files[j])
	})

	for _, path := range files {
		if file.IsImageFile(path) {
			imageFile = path
			break
		}
	}

	if imageFile == "" {
		return nil, fmt.Errorf("no image found in archive")
	}

	return ioutil.ReadFile(imageFile)
}
