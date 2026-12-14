package library

import "fmt"

type Chapter struct {
	Number int
	Title  string
	Pages  int
}

func (c Chapter) Label() string {
	return fmt.Sprintf("Chapter %d: %s (%d pages)", c.Number, c.Title, c.Pages)
}

type Store interface {
	Save(Chapter) error
	Load() (Chapter, error)
}

type MemoryStore struct {
	chapter Chapter
}

func (m *MemoryStore) Save(ch Chapter) error {
	m.chapter = ch
	return nil
}

func (m *MemoryStore) Load() (Chapter, error) {
	return m.chapter, nil
}

var _ Store = (*MemoryStore)(nil)
