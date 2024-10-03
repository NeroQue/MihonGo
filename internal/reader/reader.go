package reader

import (
	"github.com/NeroQue/MihonGo/internal/library"
)

type Reader struct {
	Manga *library.Manga
	CurrentPage int
	Pages []string
}

func New(manga *library.Manga) (*Reader, error) {
	pages, err := manga.ExtractPages()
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
	return r.Pages[r.CurrentPage]
}
