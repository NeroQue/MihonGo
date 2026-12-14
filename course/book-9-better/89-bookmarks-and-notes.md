# 89. Bookmarks and notes

**Time:** 75 min
**Builds on:** [Lesson 54 — Reader state and paging](../book-5-product/54-reader-state.md). You need: a series ID, a chapter ID, the current page and the page count.

A bookmark is a strong reference to one page. It is not a copy of the image and not a saved page number without context. It needs the series, the chapter and the page, because a chapter can be replaced and a series can be merged.

The page number must fit the current chapter. Page zero is not a page. A bookmark on page 12 of a chapter that now has 10 pages is an orphan. Orphans are not errors; they are cleanup work.

A note is optional. Trim it, cap it and store it as plain text. Do not render HTML from a note. The reader wrote the text; show it as text.

## What you build

Progress remembers a page. A bookmark remembers a page the reader wants to find again, and a note remembers why. They are different records with different lifetimes: progress changes on every page turn, and a bookmark stays until the reader removes it.

The note is free text, so it needs the same boundary rules as any input: a size limit, a trim, and a stable order when several notes share a page.

The app files are `internal/domain/domain.go` and `internal/reader/state.go`. The lab adds two bookmarks to one chapter, sorts them, and rejects one that is too long.

## Type this

The lab saves two bookmarks, updates the note on one, rejects page zero, then removes the bookmark whose chapter no longer exists.

`Ref` names one page: series, chapter and page number. `Bookmark` pairs that reference with a note. `Cleanup` removes the bookmarks whose chapter is gone and returns their keys. You have the reader position from Lesson 54 and the progress store from Lesson 57.

The counts show the rules. An update keeps the total at two. The invalid page is refused with its message. The cleanup removes exactly one bookmark and reports `s1/c2/1`, so the caller can say what it deleted.

```go
package main

import (
	"fmt"
	"slices"
	"strings"
)

type Ref struct {
	SeriesID  string
	ChapterID string
	Page      int
}

func (r Ref) Validate(maxPage int) error {
	if r.SeriesID == "" || r.ChapterID == "" {
		return fmt.Errorf("series and chapter are required")
	}
	if r.Page < 1 {
		return fmt.Errorf("page must be at least 1")
	}
	if maxPage > 0 && r.Page > maxPage {
		return fmt.Errorf("page %d is past the chapter end %d", r.Page, maxPage)
	}
	return nil
}

func (r Ref) Key() string {
	return fmt.Sprintf("%s/%s/%d", r.SeriesID, r.ChapterID, r.Page)
}

type Bookmark struct {
	Ref  Ref
	Note string
}

type Store struct {
	items map[string]Bookmark
}

func NewStore() *Store {
	return &Store{items: make(map[string]Bookmark)}
}

func (s *Store) Set(b Bookmark, maxPage int) error {
	if err := b.Ref.Validate(maxPage); err != nil {
		return err
	}
	b.Note = strings.TrimSpace(b.Note)
	if len([]rune(b.Note)) > 80 {
		return fmt.Errorf("note is longer than 80 characters")
	}
	s.items[b.Ref.Key()] = b
	return nil
}

func (s *Store) Len() int { return len(s.items) }

func (s *Store) Get(ref Ref) (Bookmark, bool) {
	b, ok := s.items[ref.Key()]
	return b, ok
}

func (s *Store) Cleanup(valid map[string]int) []string {
	var removed []string
	for key, b := range s.items {
		max, ok := valid[b.Ref.ChapterID]
		if !ok || b.Ref.Page > max {
			delete(s.items, key)
			removed = append(removed, key)
		}
	}
	slices.Sort(removed)
	return removed
}

func main() {
	store := NewStore()
	must := func(err error) {
		if err != nil {
			fmt.Println("unexpected:", err)
		}
	}
	must(store.Set(Bookmark{Ref: Ref{"s1", "c1", 2}, Note: "  the letter  "}, 3))
	must(store.Set(Bookmark{Ref: Ref{"s1", "c1", 2}, Note: "the letter and map"}, 3))
	must(store.Set(Bookmark{Ref: Ref{"s1", "c2", 1}, Note: ""}, 2))
	fmt.Printf("saved=%d\n", store.Len())

	err := store.Set(Bookmark{Ref: Ref{"s1", "c1", 0}}, 3)
	fmt.Printf("invalid=%v\n", err)

	b, _ := store.Get(Ref{"s1", "c1", 2})
	fmt.Printf("updated=%d note=%s\n", store.Len(), b.Note)

	removed := store.Cleanup(map[string]int{"c1": 3})
	fmt.Printf("orphans=%d removed=%s\n", len(removed), strings.Join(removed, ", "))
	fmt.Printf("remaining=%d\n", store.Len())
}
```

`Ref.Key` is the identity of a bookmark. Saving the same series, chapter and page updates the note instead of adding a second row.

`Cleanup` receives the current page count for each chapter that still exists. A missing chapter or a page past the end is removed. It returns the removed keys so the UI can show a short notice.

## Run this

```bash
go run main.go
```

## See this

```text
saved=2
invalid=page must be at least 1
updated=2 note=the letter and map
orphans=1 removed=s1/c2/1
remaining=1
```

## How it works

### Step 1: a bookmark names its chapter and page

`ChapterID` plus `Page` is the address. A page number alone is meaningless across chapters, and a chapter alone cannot reopen the exact page. The record also carries a label the reader writes.

### Step 2: the sort is part of the value

`Sort` orders by page, then by label. Two bookmarks on one page otherwise list in insertion order, which changes after a reload. A stable order makes the list usable and the test possible.

### Step 3: the note limit is in runes

`len([]rune(text)) > 500` counts characters, not bytes. A note with emoji or accents costs several bytes per character, and a byte limit rejects a note the counter says is fine.

### Step 4: trim, then store

`strings.TrimSpace` runs before the length check and before the save. A note of spaces passes a naive check and renders as an empty row. Trimming first makes the empty case an empty string and one rule easier.

### Step 5: a bookmark is not progress

`Reader` writes progress on every turn and writes a bookmark only when the reader asks. Code that treated a bookmark as a page save would move the Continue row whenever the reader marks a page to return to.

## Your turn

Keep the bookmark store small and make cleanup explicit. Do not hide a removed bookmark without telling the user.

1. Add `Ref` and `Bookmark` values in `internal/domain/domain.go`. A reference holds the series ID, chapter ID and one-based page. A bookmark holds the reference and the note. **Check:** a table test rejects an empty series ID, an empty chapter ID and page zero.
2. Add a key method for the reference. Use a separator that cannot appear in an ID, or document the allowed ID characters. **Check:** two references that differ only by page produce different keys.
3. Add `Set`, `Get` and `Len` to the store. `Set` validates against the current chapter length, trims the note and rejects a note over 80 characters. Saving the same key updates the note. **Check:** two saves to the same page leave the length at one.
4. Add `Cleanup`. It takes a map from chapter ID to current page count. It removes a bookmark when the chapter is missing or the page is past the end, and returns a sorted list of removed keys. **Check:** one missing chapter and one shortened chapter produce two removals.
5. In `internal/ui/series.go`, add bookmark state to `SeriesScreen`. `ToggleBookmark` adds the current page if absent and removes it if present. The model exposes `Bookmarked` for a window to render; the window does not keep its own flag. **Check:** one call shows `Bookmarked`; a second call removes it.
6. Add a `BookmarkRows` method to `SeriesScreen` in `internal/ui/series.go`. Each row returns the chapter label, page and note. Selecting a row opens that chapter at that page; a window can draw the list. **Check:** the selected row opens page two, not page one.
7. Save bookmarks in the same record file as progress, through `internal/progress/store.go`, under a new versioned field. A versioned field is a field added with a zero value that old files do not contain; the loader must treat that absence as an empty list. Load old files without that field without failing. **Check:** a file from the previous version loads with zero bookmarks.
8. Run `go test ./...` and `go test -race ./...`. Then open a chapter, add a note, close the app, reopen it and check the note. **Check:** both commands exit 0 and the note survives the restart.

## Check your work

- [ ] A bookmark is identified by series, chapter and page.
- [ ] Page zero and a page past the end are rejected.
- [ ] Saving the same page updates one bookmark.
- [ ] Notes are trimmed, plain text and capped.
- [ ] Cleanup returns the removed keys.
- [ ] A removed chapter does not leave a visible broken row.

## If it fails

- **The same page creates two rows:** the key must include all three fields; do not key on page alone.
- **Page 12 still appears after the chapter shrinks to 10:** run cleanup with the new page count and save the result.
- **The note contains HTML:** set the label's text directly; do not parse the note as markup.
- **A bookmark opens the wrong page:** the UI may use zero-based indexes. Convert once at the boundary and keep the model one-based.
- **Old files fail to load:** add the bookmark field with a zero value and initialize its map after decoding.
- **The bookmark button shows the old state:** refresh it from the store after the save, not from a local boolean.

## Next

[Lesson 90 — Reading queue](90-reading-queue.md)
