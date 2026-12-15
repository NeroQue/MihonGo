# 89. Bookmarks and notes

**Time:** 75 min
**Builds on:** [Lesson 54 ,  Reader state and paging](../book-5-product/54-reader-state.md). You need: a series ID, a chapter ID, the current page and the page count.


## What you build


![89-bookmarks-and-notes](../images/89-bookmarks-and-notes.png)

Progress remembers one page. A bookmark remembers a page the reader wants to find again, and a note remembers why. They are different records with different lifetimes: progress changes on every page turn, and a bookmark stays until the reader removes it.

A bookmark is a strong reference to one page: series, chapter and page. A page number alone is useless across chapters, and a chapter alone cannot reopen the exact page. A chapter can also be replaced or shortened, so the reference needs a check against the current length.

`Ref` is that reference. `Bookmark` pairs it with a note. `Store` keeps the bookmarks in a map keyed by `Ref.Key()`. `Validate` refuses an empty ID or page zero, `Set` trims and caps the note, `Get` reads one bookmark back, `Len` counts them, and `Cleanup` removes the orphans.

A note is plain text. Trim it, cap it, and show it as text. Rendering HTML from a note is a hole the reader never asked for.

Orphans are not errors. A chapter that shrank leaves a bookmark on a page that no longer exists. The cleanup removes it and reports the keys, so the screen can say what went.

The app files are `internal/domain/domain.go` and `internal/reader/state.go`. The lab adds three bookmarks, rejects one bad page, reads one back, then cleans up an orphan.


## Type this

The lab saves three bookmarks: two on the same page, so the second must update the first, and one on a chapter that will disappear. `Ref` carries the series, chapter and page, `Bookmark` pairs a `Ref` with the note, and `Store` keeps them in a map. `Validate` refuses a missing ID, a page below one, and a page past `maxPage`.

`Key` turns the reference into one string, and `Set` stores under it. That is why a second save on the same page updates the note instead of adding a row. `Set` validates first, then trims the note and counts its runes before storing, so a rejected note never lands in the map.

`Get` returns a bookmark and a boolean, which is the difference between "no bookmark" and "a bookmark with an empty note". `Len` counts the entries, and `Cleanup` deletes the orphans and returns their keys.

Read `saved=2` and then `updated=2`. The second save to page 2 must update the note, not add a row. A count of 3 means the key changed between the two saves, and `Get` would then miss the page the reader just marked.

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


### Step 1: `Validate` refuses a page that cannot exist

`Validate` checks three things in order: both IDs are present, the page is at least one, and the page fits `maxPage` when the caller knows the length. Page zero is not a page, and a bookmark on it opens an empty screen.

The `maxPage > 0` guard lets a caller validate before a chapter is open. Without it, a caller with no length would have to pass a fake number, and a real chapter of ten pages would reject page two.

### Step 2: `Key` gives the map one identity

`Key` joins series, chapter and page with a slash, so one page in one chapter has one string. `Set` stores under that string, and `Get` looks up the same string. A key built from a different order in the two methods returns false forever, and the bug looks like a lost bookmark.

The separator has to be a character that cannot appear in an ID. The app uses IDs like `local:blue-hour`, which contain no slash, so the key cannot be ambiguous.

### Step 3: `Set` validates and trims before it writes

`Set` calls `b.Ref.Validate` first, then `strings.TrimSpace`, then counts runes with `len([]rune(...))`, and only then assigns into the map. A write before validation leaves a bookmark that the next load cannot explain.

The rune count matters. A note of 80 emoji is 80 characters to the reader and about 320 bytes to `len`, so a byte limit would reject notes the counter calls legal.

### Step 4: `Len` and `Get` keep callers honest

`Len` returns `len(s.items)`, and `Get` returns a `Bookmark` and a `bool`. The boolean is the part that callers forget: `ok == false` means no bookmark, while a bookmark with an empty note is a real record that the reader made.

Returning a zero `Bookmark` without the flag would make "not saved" and "saved with no note" look the same, and the screen would then draw an empty note row for a page that was never bookmarked.

### Step 5: `Cleanup` deletes while it ranges

`Cleanup` walks the map and calls `delete` on the current key. Go allows a delete during `range`, and the deleted entry is not visited again. Collecting the keys first and deleting afterwards would work too, at the cost of a second slice.

The `valid` map is the source of truth for which chapters still exist. A chapter missing from it is removed, and a page past its count is removed, so a replaced chapter does not leave a bookmark that opens nothing.

### Step 6: a bookmark is not progress

`Reader` writes progress on every turn and writes a bookmark only when the reader asks. Code that treated a bookmark as a page save would move the Continue row whenever the reader marked a page to return to.

The two records also save at different times. Progress may be written on a timer; a bookmark is written on the click, because losing it is visible immediately.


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

- **The same page creates two rows:** the key must include all three fields; do not key on page alone. - **Page 12 still appears after the chapter shrinks to 10:** run cleanup with the new page count and save the result. - **The note contains HTML:** set the label's text directly; do not parse the note as markup.

- **A bookmark opens the wrong page:** the UI may use zero-based indexes. Convert once at the boundary and keep the model one-based. - **Old files fail to load:** add the bookmark field with a zero value and initialize its map after decoding. - **The bookmark button shows the old state:** refresh it from the store after the save, not from a local boolean.


## Next

[Lesson 90 ,  Reading queue](90-reading-queue.md)

## Try it

Change one input or value in the example and re-run. Watch what changes and what stays the same.


## What can go wrong

- A typo in the code stops the build. Read the error message from top to bottom.
- A wrong file path makes the program read nothing. Print the path before you use it.
- A missing check leaves a bug hidden. Add a test for the edge case.
