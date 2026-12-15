package annotations

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

)

const Version = 1

// Note is a text note attached to a page.
type Note struct {
	ID        string    `json:"id"`
	Page      int       `json:"page"`
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"createdAt"`
}

// Highlight is a marked range on a page.
type Highlight struct {
	ID        string    `json:"id"`
	Page      int       `json:"page"`
	Text      string    `json:"text,omitempty"`
	Color     string    `json:"color,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

// ChapterState holds all annotations for one chapter.
type ChapterState struct {
	Version    int         `json:"version"`
	ChapterID  string      `json:"chapterID"`
	Notes      []Note      `json:"notes"`
	Highlights []Highlight `json:"highlights"`
}

func emptyState(chapterID string) ChapterState {
	return ChapterState{
		Version:    Version,
		ChapterID:  chapterID,
		Notes:      []Note{},
		Highlights: []Highlight{},
	}
}

// Store persists one JSON file per chapter under dir.
type Store struct {
	dir string
	mu  sync.Mutex
	now func() time.Time
}

func New(dir string) (*Store, error) {
	if dir == "" {
		return nil, errors.New("annotations: empty dir")
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("annotations: mkdir: %w", err)
	}
	return &Store{dir: dir, now: time.Now}, nil
}

func (s *Store) pathFor(chapterID string) string {
	safe := sanitize(chapterID)
	return filepath.Join(s.dir, safe+".json")
}

func sanitize(id string) string {
	var b strings.Builder
	for _, r := range id {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '_' || r == '-' {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	if b.Len() == 0 {
		return "chapter"
	}
	return b.String()
}

func (s *Store) Load(chapterID string) (ChapterState, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.loadLocked(chapterID)
}

func (s *Store) loadLocked(chapterID string) (ChapterState, error) {
	data, err := os.ReadFile(s.pathFor(chapterID))
	if errors.Is(err, os.ErrNotExist) {
		return emptyState(chapterID), nil
	}
	if err != nil {
		return ChapterState{}, fmt.Errorf("annotations: read: %w", err)
	}
	var st ChapterState
	if err := json.Unmarshal(data, &st); err != nil {
		return ChapterState{}, fmt.Errorf("annotations: decode: %w", err)
	}
	if st.ChapterID == "" {
		st.ChapterID = chapterID
	}
	if st.Notes == nil {
		st.Notes = []Note{}
	}
	if st.Highlights == nil {
		st.Highlights = []Highlight{}
	}
	return st, nil
}

func (s *Store) saveLocked(chapterID string, st ChapterState) error {
	st.Version = Version
	st.ChapterID = chapterID
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return fmt.Errorf("annotations: encode: %w", err)
	}
	tmp := s.pathFor(chapterID) + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return fmt.Errorf("annotations: write: %w", err)
	}
	if err := os.Rename(tmp, s.pathFor(chapterID)); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("annotations: rename: %w", err)
	}
	return nil
}

func (s *Store) AddNote(chapterID string, page int, text string) (Note, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return Note{}, errors.New("annotations: empty note")
	}
	if page < 0 {
		return Note{}, errors.New("annotations: negative page")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	st, err := s.loadLocked(chapterID)
	if err != nil {
		return Note{}, err
	}
	n := Note{ID: newID("n", noteIDs(st.Notes)), Page: page, Text: text, CreatedAt: s.now().UTC()}
	st.Notes = append(st.Notes, n)
	if err := s.saveLocked(chapterID, st); err != nil {
		return Note{}, err
	}
	return n, nil
}

func (s *Store) ListNotes(chapterID string) ([]Note, error) {
	st, err := s.Load(chapterID)
	if err != nil {
		return nil, err
	}
	out := append([]Note(nil), st.Notes...)
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out, nil
}

func (s *Store) DeleteNote(chapterID, noteID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	st, err := s.loadLocked(chapterID)
	if err != nil {
		return err
	}
	idx := -1
	for i, n := range st.Notes {
		if n.ID == noteID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return fmt.Errorf("annotations: note %q not found", noteID)
	}
	st.Notes = append(st.Notes[:idx], st.Notes[idx+1:]...)
	return s.saveLocked(chapterID, st)
}

func (s *Store) AddHighlight(chapterID string, page int, text, color string) (Highlight, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return Highlight{}, errors.New("annotations: empty highlight")
	}
	if page < 0 {
		return Highlight{}, errors.New("annotations: negative page")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	st, err := s.loadLocked(chapterID)
	if err != nil {
		return Highlight{}, err
	}
	h := Highlight{ID: newID("h", highlightIDs(st.Highlights)), Page: page, Text: text, Color: strings.TrimSpace(color), CreatedAt: s.now().UTC()}
	st.Highlights = append(st.Highlights, h)
	if err := s.saveLocked(chapterID, st); err != nil {
		return Highlight{}, err
	}
	return h, nil
}

func (s *Store) ListHighlights(chapterID string) ([]Highlight, error) {
	st, err := s.Load(chapterID)
	if err != nil {
		return nil, err
	}
	out := append([]Highlight(nil), st.Highlights...)
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out, nil
}

func (s *Store) DeleteHighlight(chapterID, highlightID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	st, err := s.loadLocked(chapterID)
	if err != nil {
		return err
	}
	idx := -1
	for i, h := range st.Highlights {
		if h.ID == highlightID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return fmt.Errorf("annotations: highlight %q not found", highlightID)
	}
	st.Highlights = append(st.Highlights[:idx], st.Highlights[idx+1:]...)
	return s.saveLocked(chapterID, st)
}

func (s *Store) All(chapterID string) (ChapterState, error) {
	return s.Load(chapterID)
}

func newID(prefix string, existing []string) string {
	max := 0
	for _, id := range existing {
		if !strings.HasPrefix(id, prefix) {
			continue
		}
		num := 0
		fmt.Sscanf(id[len(prefix):], "%d", &num)
		if num > max {
			max = num
		}
	}
	return fmt.Sprintf("%s%d", prefix, max+1)
}

func noteIDs(notes []Note) []string {
	out := make([]string, len(notes))
	for i, n := range notes {
		out[i] = n.ID
	}
	return out
}

func highlightIDs(highlights []Highlight) []string {
	out := make([]string, len(highlights))
	for i, h := range highlights {
		out[i] = h.ID
	}
	return out
}

