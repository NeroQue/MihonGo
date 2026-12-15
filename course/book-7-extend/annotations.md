# 96. Annotations and bookmarks

**Time:** 60 min
**Builds on:** [Lesson 48 ,  Library state](../book-5-product/48-library-state.md) and [Lesson 74 ,  Pages](../book-7-extend/74-pages.md). You need: a chapter ID and a page number.

A reader who cannot mark a page is a reader who forgets. Notes, highlights and bookmarks are three ways to say "come back here", and they all share one shape: a piece of text tied to a page inside a chapter.

## What you build

![annotations](../images/annotations.png)

You build a store that keeps every annotation for one chapter in a single JSON file. The file holds two lists: notes and highlights. Each item has an ID, a page number, a body and a creation time. The store loads the file, appends to it, and saves it again.

The app file is `internal/annotations/annotations.go`. It defines `Note`, `Highlight`, `ChapterState` and `Store`. Later lessons add a UI screen that calls `AddNote` and `ListNotes`.

Three decisions matter. First, one file per chapter, not one file for the whole library. A chapter with no annotations has no file, and loading a chapter never reads another chapter's data. Second, IDs are generated from the items already stored, so deleting an item never reuses its ID. Third, highlights accept empty text because a highlight can be just a colour on a page.

## Type this

Start with the data types. `Note` and `Highlight` look alike but carry different fields, so keep them separate. `ChapterState` is the whole file.

```go
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type Kind string

const (
	NoteKind      Kind = "note"
	HighlightKind Kind = "highlight"
)

type Note struct {
	ID        string    `json:"id"`
	Page      int       `json:"page"`
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"createdAt"`
}

type Highlight struct {
	ID        string    `json:"id"`
	Page      int       `json:"page"`
	Text      string    `json:"text,omitempty"`
	Color     string    `json:"color,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

type ChapterState struct {
	Version    int         `json:"version"`
	ChapterID  string      `json:"chapterID"`
	Notes      []Note      `json:"notes"`
	Highlights []Highlight `json:"highlights"`
}
```

Now the store. It takes a directory, not a file, because it writes one file per chapter. The path for a chapter is the directory plus the chapter ID with unsafe characters replaced.

```go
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
```

Loading reads the file if it exists. A missing file is not an error: it means the chapter has no annotations yet. A corrupt file is an error, because silently dropping data is worse than stopping.

```go
func (s *Store) Load(chapterID string) (ChapterState, error) {
	data, err := os.ReadFile(s.pathFor(chapterID))
	if errors.Is(err, os.ErrNotExist) {
		return emptyState(chapterID), nil
	}
	if err != nil {
		return ChapterState{}, err
	}
	var st ChapterState
	if err := json.Unmarshal(data, &st); err != nil {
		return ChapterState{}, err
	}
	if st.Notes == nil {
		st.Notes = []Note{}
	}
	if st.Highlights == nil {
		st.Highlights = []Highlight{}
	}
	return st, nil
}
```

Adding a note validates the text first. Empty notes are useless, so reject them before touching the disk. Then load, append, and save. The ID comes from the items already stored, so a deleted note's ID is never reused.

```go
func (s *Store) AddNote(chapterID string, page int, text string) (Note, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return Note{}, errors.New("annotations: empty note")
	}
	if page < 0 {
		return Note{}, errors.New("annotations: negative page")
	}
	st, err := s.Load(chapterID)
	if err != nil {
		return Note{}, err
	}
	n := Note{
		ID:        newID("n", noteIDs(st.Notes)),
		Page:      page,
		Text:      text,
		CreatedAt: time.Now().UTC(),
	}
	st.Notes = append(st.Notes, n)
	if err := s.Save(chapterID, st); err != nil {
		return Note{}, err
	}
	return n, nil
}
```

Saving is atomic: write to a temporary file, then rename. Rename on the same filesystem is atomic, so a crash leaves either the old file or the new one, never a half-written file.

```go
func (s *Store) Save(chapterID string, st ChapterState) error {
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.pathFor(chapterID) + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, s.pathFor(chapterID))
}
```

The ID generator scans the existing IDs and picks the next number. This is the fix for the collision bug: after deleting note 2, the next note becomes 3, not 2.

```go
func newID(prefix string, existing []string) string {
	max := 0
	for _, id := range existing {
		if !strings.HasPrefix(id, prefix) {
			continue
		}
		n := 0
		fmt.Sscanf(id[len(prefix):], "%d", &n)
		if n > max {
			max = n
		}
	}
	return fmt.Sprintf("%s%d", prefix, max+1)
}
```

## See this

```
note: great page (p3)
highlight: key idea (p5)
count: 2
```

## What you learned

- One file per chapter keeps loads small and failures isolated.
- A missing file means "no data yet", not an error.
- Atomic writes protect against crashes mid-save.
- IDs derived from stored items never collide after deletes.
- Highlights may be colour-only, so empty text is allowed.

## Your task

Create `internal/annotations/annotations.go` with `Note`, `Highlight`, `ChapterState` and `Store`. Implement `New`, `Load`, `Save`, `AddNote`, `ListNotes`, `DeleteNote`, `AddHighlight`, `ListHighlights` and `DeleteHighlight`. Write tests for: empty dir rejected, round trip, missing file, corrupt file, empty note rejected, negative page rejected, delete missing, and ID reuse after delete. Run `go test ./internal/annotations/`.
EOF
echo done