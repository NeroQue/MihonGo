package reader

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"os"
	"strings"

	"github.com/NeroQue/MihonGo/internal/library"
	"github.com/NeroQue/MihonGo/pkg/archive"
)

type Reader struct {
	Manga       *library.Manga
	CurrentPage int
	Pages       []string    // For non-PDF content
	PDFContent  []byte      // For PDFs (in-memory)
	PDFPageCount int
	tempDir     string
	tempDirs    []string // Track temp directories for cleanup
}

func New(manga *library.Manga) (*Reader, error) {
	if strings.HasSuffix(manga.Path, ".pdf") {
		// Read PDF into memory
		pdfData, err := os.ReadFile(manga.Path)
		if err != nil {
			return nil, err
		}
		
		// Simple page count estimation (not 100% accurate)
		pageCount := bytes.Count(pdfData, []byte("/Type /Page"))
		
		return &Reader{
			Manga: manga,
			PDFContent: pdfData,
			PDFPageCount: pageCount,
		}, nil
	}

	if strings.HasSuffix(manga.Path, ".zip") || strings.HasSuffix(manga.Path, ".cbz") {
		pages, tempDir, err := archive.ExtractPages(manga.Path)
		if err != nil {
			return nil, err
		}
		return &Reader{
			Manga:    manga,
			Pages:    pages,
			tempDirs: []string{tempDir},
		}, nil
	}

	pages, err := manga.GetPages()
	if err != nil {
		return nil, err
	}

	return &Reader{
		Manga:       manga,
		CurrentPage: 0,
		Pages:       pages,
	}, nil
}

func (r *Reader) NextPage() bool {
	if r.CurrentPage < len(r.Pages)-1 {
		r.CurrentPage++
		return true
	}
	return false
}

func (r *Reader) PreviousPage() bool {
	if r.CurrentPage > 0 {
		r.CurrentPage--
		return true
	}
	return false
}

func (r *Reader) CurrentPagePath() string {
	if r.PDFContent != nil {
		// Use data URI scheme for in-memory PDF with page parameter
		return fmt.Sprintf("data:application/pdf;base64,%s#page=%d", 
			base64.StdEncoding.EncodeToString(r.PDFContent),
			r.CurrentPage+1)
	}
	return r.Pages[r.CurrentPage]
}

func (r *Reader) CurrentPageNumber() int {
	return r.CurrentPage + 1
}

func (r *Reader) TotalPages() int {
	return len(r.Pages)
}

func (r *Reader) Close() {
	for _, dir := range r.tempDirs {
		os.RemoveAll(dir)
	}
}
