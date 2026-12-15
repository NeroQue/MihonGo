# 82. Metadata editor

**Time:** 75 min
**Builds on:** [Lesson 81 ,  Series metadata](81-series-metadata.md) and [Lesson 53 ,  Settings drafts](../book-5-product/53-settings-draft.md). You need: validated `SeriesMeta` and the draft pattern from settings.

An editor must not write to the store on every key press. Keep two values: the saved metadata and the draft the reader is changing. The difference between them is the dirty state. Cancel copies the saved value back. Save validates first, writes once, and only then replaces the saved value.

Use a map for field errors, not one error string. A form with an empty title and an unknown status should mark both fields. A single message makes the reader fix one problem, save, and discover the next. A map lets the form put the message beside each input.

The draft owns three small rules. It is dirty when the current value differs from the saved value. It is valid when every field passes its own check. It saves only when the map is empty. The store can still fail after validation; on that error the draft stays dirty and the saved value stays unchanged.

The lab models these rules without a window. The map is sorted before printing because Go map order is random. The same sorted order belongs in the form so the first error does not jump around.

The lab stops at the border between the draft and the store. A real save has two failure points: validation can reject the draft, and the store can reject the write. The draft must stay dirty after either one. Keep the store behind a small [interface](../reference/glossary.md#interface) so a test can return an error without touching the library file.


## What you build


![82-metadata-editor](../images/82-metadata-editor.png)

Editing metadata is the same problem as editing settings, with one addition: several fields can be wrong at once, and the reader must see all of them.

So the editor keeps three things. `saved` is what the store has. `current` is what the form shows. `errors` is a map from field name to message. Save validates `current`, writes once, and only then copies it into `saved`. Cancel copies `saved` back.

The app file is `internal/ui/series.go`. The lab edits a title, an author and a status, shows the dirty flag and collects two errors in one pass.


## Type this

The lab is the draft, not the window. `Draft` holds `saved`, `current` and `errors`. Every `Set` method changes `current` and clears the error for that field. `Validate` returns a map, so the printed list shows two problems at once. You have the draft pattern from Lesson 53 and the validated `SeriesMeta` from Lesson 81.

`Meta` is the record being edited. `Draft` holds a saved copy and a working copy, and `NewDraft` starts from the saved one. `SetTitle`, `SetAuthor` and `SetStatus` change one field each, `Dirty` compares the copies, `Validate` returns a map of messages, `ErrorList` sorts them, `Save` writes, and `Cancel` restores.

Watch three moments in `main`. After one edit, `Dirty` turns true. A save with an empty title and no status returns two errors and writes nothing. Cancel restores `saved` and clears the dirty flag. Read `Save` last: it validates, writes once, and copies the value only when the map is empty.

```go
package main

import (
	"fmt"
	"sort"
	"strings"
)

type Meta struct {
	Title  string
	Author string
	Status string
}

type Draft struct {
	saved   Meta
	current Meta
	errors  map[string]string
}

func NewDraft(saved Meta) *Draft {
	return &Draft{
		saved:   saved,
		current: saved,
		errors:  map[string]string{},
	}
}

func (d *Draft) SetTitle(value string) {
	d.current.Title = value
	delete(d.errors, "title")
}

func (d *Draft) SetAuthor(value string) {
	d.current.Author = value
	delete(d.errors, "author")
}

func (d *Draft) SetStatus(value string) {
	d.current.Status = value
	delete(d.errors, "status")
}

func (d *Draft) Dirty() bool {
	return d.current != d.saved
}

func (d *Draft) Validate() map[string]string {
	errors := map[string]string{}
	title := strings.TrimSpace(d.current.Title)
	author := strings.TrimSpace(d.current.Author)
	if title == "" {
		errors["title"] = "title is required"
	}
	if len([]rune(author)) > 80 {
		errors["author"] = "author is longer than 80 characters"
	}
	switch d.current.Status {
	case "ongoing", "completed", "paused", "dropped", "planned":
	default:
		errors["status"] = "choose a status"
	}
	d.errors = errors
	return errors
}

func (d *Draft) ErrorList() []string {
	keys := make([]string, 0, len(d.errors))
	for key := range d.errors {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	list := make([]string, 0, len(keys))
	for _, key := range keys {
		list = append(list, key+": "+d.errors[key])
	}
	return list
}

func (d *Draft) Save() (Meta, map[string]string) {
	errors := d.Validate()
	if len(errors) > 0 {
		return d.saved, errors
	}
	d.saved = d.current
	return d.saved, nil
}

func (d *Draft) Cancel() {
	d.current = d.saved
	d.errors = map[string]string{}
}

func main() {
	draft := NewDraft(Meta{Title: "Blue Hour", Author: "R. Vale", Status: "ongoing"})

draft.SetTitle("")
	draft.SetStatus("reading")
	fmt.Println("dirty after edit:", draft.Dirty())
	draft.Validate()
	fmt.Println("errors:", strings.Join(draft.ErrorList(), "; "))

saved, errors := draft.Save()
	fmt.Println("save blocked:", len(errors) > 0)
	fmt.Println("saved title:", saved.Title)

draft.SetTitle("Blue Hour")
	draft.SetStatus("ongoing")
	saved, errors = draft.Save()
	if len(errors) > 0 {
		panic("valid draft did not save")
	}
	fmt.Println("saved:", saved.Title, "|", saved.Status)
	draft.SetTitle("Temporary")
	draft.Cancel()
	fmt.Println("dirty after cancel:", draft.Dirty())
}
```

`Draft.Save` returns the old saved value when validation fails. That makes the failure visible and prevents a caller from using a half-updated value. The real save handler still has one more step: call the store. If the store returns an error, do not assign the draft to the saved value.

`Cancel` does not call the store. It only copies the saved value back. A cancel that writes is a save with a different button label.


## Run this


```bash
go run main.go
```


## See this


```text
dirty after edit: true
errors: status: choose a status; title: title is required
save blocked: true
saved title: Blue Hour
saved: Blue Hour | ongoing
dirty after cancel: false
```


## How it works


### Step 1: `Dirty` is a comparison, not a flag

`d.current != d.saved` compares two structs, and Go compares every field inside them, including the strings and slices. A separate `dirty bool` has to be set in every setter and cleared in every save, and one missed setter leaves a Save button enabled on an unchanged form. The comparison cannot drift from the data, because it is the data.

The cost is that the field must be fully comparable, which is why the editor works on values and not on pointers.

### Step 2: a setter clears its own error

`delete(d.errors, "title")` runs when the title changes. The message disappears as soon as the reader acts on it. A form that keeps the old message until the next Save tells the reader the field is still wrong after a fix, and the reader stops trusting the red text. One delete per setter is a small rule with a large effect on how the form feels.

### Step 3: validation returns every error at once

`Validate` builds a fresh map and checks each rule independently, so two bad fields give two entries. A function that returns at the first error makes the reader fix, save, read and fix again, which is three round trips for one form. A map keyed by field name also lets the screen place each message beside its input, instead of showing one line at the bottom.

### Step 4: rune count, not byte count

`len([]rune(author)) > 80` counts characters. `len(author)` counts bytes, and a name with an accent costs two bytes per letter. A limit of 80 bytes rejects a 41-letter name, and the message then says the wrong thing about a name that fits the screen. Convert once in the check, not in the stored value, so the saved record keeps its original text.

For Metadata editor, step Step 4: rune count, not byte count matters because without it the value is wrong and the program fails. ### Step 5: save writes once

`Save` validates, then writes the whole record. A save per field writes the file three times for one edit, and a crash between two writes leaves a record with a new title and an old author, which is wrong in a way no later test notices. One write also gives one place to handle a failure: if the write returns an error, the map gains an entry and `current` stays different from `saved`.

### Step 6: cancel restores the copy

`Cancel` sets `current` back to `saved` and clears the errors. The editor then looks exactly as it did before the first keystroke. Copying the values works because the draft holds a snapshot, not a pointer into the store. With a pointer, Cancel would undo nothing: both names would point at the same edited record. For Metadata editor, step Step 6: cancel restores the copy matters because without it the value is wrong and the program fails. ## Your turn

Build the model first. Then bind it to the form. Do not connect a key press directly to the store.

1. Add a draft type beside the series screen in `internal/ui/series.go`. It holds the saved `SeriesMeta`, the current `SeriesMeta`, and a `map[string]string` of field errors. **Check:** `go build ./internal/ui` passes and a zero screen does not panic when its draft is read.
2. Add setters for title, author and status. A setter changes only its field and clears that field's old error. It must not save. **Check:** edit each field in turn; the store write count stays at zero.
3. Add `Dirty`, `Validate`, `Save` and `Cancel`. `Dirty` compares the current and saved values. `Validate` fills the error map for every bad field. **Check:** two bad fields produce two map entries, not one.
4. Make `Save` return an error and leave the draft dirty when validation fails. The lab returns the error map; your app method must also return an `error` for the store. On success, call the store once, then replace the saved value. **Check:** a failed validation causes zero store calls; a successful save causes exactly one.
5. Make a store error keep the draft dirty and keep the saved value unchanged. Put the save call in `internal/library/store.go`; show the store error in the form. **Check:** a fake store that returns an error leaves the old title in the saved value and the new title in the draft.
6. In `internal/ui/series.go`, add form state to `SeriesScreen`: the three field values and the field-error map. A window can bind this state to its entries. Show each error beside its field after a save attempt, and do not clear a typed value when validation fails. **Check:** an empty title sets the title error and the status keeps its chosen value.
7. Add a cancel action to the screen model. Cancel restores every field, clears the error map and leaves the store untouched. **Check:** change two fields, cancel, and read back the original values with zero store calls.
8. Run the metadata tests, then the full app tests and the demo diff. **Check:** validation, store failure and cancel tests pass; the full suite exits 0; the demo is unchanged.


## Check your work

- [ ] Typing changes the draft, not the saved value.
- [ ] Every invalid field gets its own message.
- [ ] A failed save keeps the draft dirty and the store unchanged.
- [ ] Cancel restores all fields and clears all errors.
- [ ] A successful save writes once and updates the saved value.


## If it fails

- **The store saves on every key press:** the entry callback calls `Save` directly. Point it at a setter that only changes the draft. - **Only one error appears:** `Validate` returns on its first bad field. Fill the map for every field, then return it. - **The typed value disappears after a failed save:** the handler reloads the form from the saved value.

Keep the draft on failure and show the errors. - **Cancel leaves one field changed:** `Cancel` copies field by field and misses one. Assign the whole saved struct, then replace the error map. - **A valid draft still reports an error:** trim only for validation, but compare the original current value when checking dirty state.

Do not trim the reader's input in place.


## Next

[Lesson 83 ,  Custom covers](83-custom-covers.md)

## Try it

Change one input or value in the example and re-run. Watch what changes and what stays the same.


## What can go wrong

- A typo in the code stops the build. Read the error message from top to bottom.
- A wrong file path makes the program read nothing. Print the path before you use it.
- A missing check leaves a bug hidden. Add a test for the edge case.
