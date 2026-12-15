# 81. Series metadata

**Time:** 75 min
**Builds on:** [Lesson 80 ,  Wire the screens](../book-8-measure/80-wire-screens.md) and [Lesson 30 ,  The store schema and load](../book-3-core/30-store-schema.md). You need: the saved series record and the series screen.

A series is more than a title and a list of chapters. You also want to know whether you are still reading it, which tags describe it, what you noted about it, and when you started or finished it. Keep those facts in one `SeriesMeta` value. Do not scatter them through the UI.

The value needs a version. A save file written by an older build may not have the new fields. A version number lets the loader tell an old record from a new one, fill safe defaults, and continue. That is a migration. It is not a rewrite of the reader's library; it is a small, repeatable upgrade.

Dates use the layout `2006-01-02`. Store a date as text, not a timestamp. A reading date is a calendar fact; a time zone should not move it to the previous day. Empty text means "not set". The validator rejects a finish date that is earlier than the start date, an unknown status, too many tags, a blank tag, or a long note. Return one clear error so the caller can show it.

The lab below keeps the data in memory. It marshals the series to JSON, unmarshals it, and compares the important fields. That is the same round trip the store performs. The real store still owns the file, the atomic write, and the backup.


## What you build


![81-series-metadata](../images/81-series-metadata.png)

The library knows a title and a chapter list. It does not know whether you finished the series, what you thought of it, or when you started. Those facts are small, personal, and edited by hand, so they belong in one value beside the series.

`SeriesMeta` holds a status, a list of tags, a note and two dates. Every series gets one, even if all the fields are empty. The value carries a `Version`, and that number is what makes an old save file readable by a new build.

The app files are `internal/domain/domain.go` and `internal/library/store.go`. The lab migrates a record with no version, validates a good one and rejects a bad status.


## Type this

The lab is the record on its own, with no window and no file. `SeriesMeta` holds the personal facts. `Migrate` fills the fields that an old record does not have. `Validate` is the gate before a save. You have `Series` and its chapter list from Lesson 27, and the store from Lesson 30.

`Status` is the small set of named values a series can be in. `SeriesMeta` is the saved record for one series, and `Series` is the title and author list the card shows. `parseDate` reads the `2006-01-02` layout, `Migrate` fills what an old record is missing, and `Validate` refuses a record that cannot be saved.

Read `main` last. It writes a record with no version, migrates it, marshals it to JSON, unmarshals it back, and compares the fields you care about. Then it gives `Validate` a finish date that comes before the start date. The two printed lines are the whole contract: a valid record survives the round trip, and a broken one is named.

```go
package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type Status string

const (
	StatusOngoing   Status = "ongoing"
	StatusCompleted Status = "completed"
	StatusPaused    Status = "paused"
	StatusDropped   Status = "dropped"
	StatusPlanned   Status = "planned"
)

type SeriesMeta struct {
	Version  int      `json:"version"`
	Status   Status   `json:"status"`
	Tags     []string `json:"tags"`
	Notes    string   `json:"notes"`
	Started  string   `json:"started,omitempty"`
	Finished string   `json:"finished,omitempty"`
}

type Series struct {
	ID    string     `json:"id"`
	Title string     `json:"title"`
	Meta  SeriesMeta `json:"meta"`
}

func (m *SeriesMeta) Migrate() {
	if m.Version == 0 {
		m.Version = 1
	}
	if m.Status == "" {
		m.Status = StatusOngoing
	}
	if m.Tags == nil {
		m.Tags = []string{}
	}
}

func parseDate(value string) (time.Time, error) {
	return time.Parse("2006-01-02", value)
}

func (m SeriesMeta) Validate() error {
	if m.Version < 1 {
		return fmt.Errorf("version %d needs migration", m.Version)
	}
	switch m.Status {
	case StatusOngoing, StatusCompleted, StatusPaused, StatusDropped, StatusPlanned:
	default:
		return fmt.Errorf("unknown status %q", m.Status)
	}
	if len([]rune(m.Notes)) > 500 {
		return fmt.Errorf("notes are longer than 500 characters")
	}
	if len(m.Tags) > 10 {
		return fmt.Errorf("more than 10 tags")
	}
	for _, tag := range m.Tags {
		if strings.TrimSpace(tag) == "" {
			return fmt.Errorf("a tag is empty")
		}
	}
	var start, finish time.Time
	var err error
	if m.Started != "" {
		start, err = parseDate(m.Started)
		if err != nil {
			return fmt.Errorf("start date must be YYYY-MM-DD")
		}
	}
	if m.Finished != "" {
		finish, err = parseDate(m.Finished)
		if err != nil {
			return fmt.Errorf("finish date must be YYYY-MM-DD")
		}
	}
	if !start.IsZero() && !finish.IsZero() && finish.Before(start) {
		return fmt.Errorf("finished before start")
	}
	return nil
}

func main() {
	meta := SeriesMeta{
		Status:  StatusOngoing,
		Tags:    []string{"mystery", "drama"},
		Notes:   "A quiet fantasy with a slow mystery.",
		Started: "2026-01-04",
	}
	meta.Migrate()
	fmt.Println("valid:", meta.Validate() == nil)

series := Series{ID: "blue-hour", Title: "Blue Hour", Meta: meta}
	data, err := json.Marshal(series)
	if err != nil {
		panic(err)
	}
	var loaded Series
	if err := json.Unmarshal(data, &loaded); err != nil {
		panic(err)
	}
	loaded.Meta.Migrate()
	fmt.Printf("round trip: %s | %s | %d tags | v%d\n",
		loaded.Title, loaded.Meta.Status, len(loaded.Meta.Tags), loaded.Meta.Version)

bad := SeriesMeta{Version: 1, Status: StatusCompleted,
		Started: "2026-02-10", Finished: "2026-01-01"}
	fmt.Println("bad:", bad.Validate())
}
```

`omitempty` removes an empty date from the JSON. It does not remove an empty slice, so an old record can load `tags` as `nil`. `Migrate` turns that into an empty slice. A nil slice and an empty slice behave differently in some checks; keep one shape after loading.

`Validate` runs after `Migrate`. If it ran first, every old record would fail because its version is still zero. That order matters in the store too: decode, migrate, validate, then keep or reject.


## Run this


```bash
go run main.go
```


## See this


```text
valid: true
round trip: Blue Hour | ongoing | 2 tags | v1
bad: finished before start
```


## How it works


### Step 1: the version is a promise about the shape

`Version int` is written into every record. A zero means the record was written before the field existed. `Migrate` turns a zero into one and fills the defaults. Without that step the loader cannot tell an old record from a corrupt one, and a record with no status fails validation for a reason that is not the reader's fault. One number at the top of the file is enough, because every later change compares against it.

### Step 2: a default status is a decision

`StatusOngoing` is the default because most series a reader adds are still being published. An empty status would appear as a blank chip on the card and fail validation at the same time. One named default removes a whole class of empty-string checks, and the three values are compared as `Status` values, so a typo in a comparison fails to build instead of matching a string.

### Step 3: tags start as an empty slice

`m.Tags = []string{}` keeps the JSON as `[]` instead of `null`. A `null` decodes to a nil slice, and appending to a nil slice works, so the bug hides until code ranges over it and prints nothing. The difference also shows in the file: a diff from `null` to `[]` is noise in every commit. Migrate sets the empty slice once, and every later save keeps the shape.

### Step 4: dates are text in a fixed layout

`parseDate` calls `time.Parse("2006-01-02", value)`, which accepts `2026-01-15` and rejects an instant with a time zone. A reading date is a day, not a moment. Storing it as text keeps the file readable, and a fixed layout stops a time-zone shift from moving the date by one day. The layout is a reference time, so `01` is the month and `02` is the day, in that order.

### Step 5: `Validate` names the field

`version %d needs migration` and the status switch give two different errors for two different fixes. The screen can show the first beside the version and the second beside the status picker. A single message such as `invalid record` breaks that link: the reader hunts through every field and edits the wrong one. Naming the field is the difference between an error and a hint.

### Step 6: the round trip is the test

`main` marshals the record, unmarshals it back and compares the fields. That is the cheapest proof that the struct tags, the dates and the empty slices survive a save. A test that only builds a record in memory never touches the tags, so a wrong tag passes every check and loses the field on the next load.

For Series metadata, step Step 6: the round trip is the test matters because without it the value is wrong and the program fails. ## Your turn

Add the model first, then connect it to the store and screen. Keep each task small and run the named check before you start the next one.

1. Add the status type, its five constants, and `SeriesMeta` to `internal/domain/domain.go`. Give every exported field a JSON tag and keep the version field. **Check:** `go test ./internal/domain` compiles and a zero `SeriesMeta` can be created without a panic.
2. Add a `Meta` field to the persisted series record in `internal/library/store.go`. Old records without that field must decode to a zero value, not an error. **Check:** load a saved file from before this change and the series count is unchanged.
3. Call the migration after every decode and before validation. A zero version becomes version 1; an empty status becomes `ongoing`; nil tags become an empty slice. **Check:** a fixture with no `meta` object loads with version 1 and status `ongoing`.
4. Call validation before every save. Return the error to the caller instead of logging it and continuing. **Check:** a series with status `reading` is refused, and the store file is not replaced.
5. Check both dates with the `2006-01-02` layout and reject a finish date before the start date. Allow a finish date with no start date. **Check:** `2026-02-30` is refused; `2026-01-04` is accepted; a reversed pair is refused.
6. In `internal/ui/series.go`, show the status, tags, notes and dates from the loaded metadata. Do not show `0001-01-01`; show nothing when a date is empty. **Check:** one series with no dates shows no date row, and one with a date shows it unchanged.
7. Save a series, restart the store, and read it again. Check the title, status, tags and dates. Also check that the chapter list did not change. **Check:** the round trip preserves every field and the same chapter count.
8. Run `go test ./...` and `go test -race ./...` in `course/app`. Then run the demo and compare it with `demo.txt`. **Check:** both test commands exit 0 and the diff is empty.


## Check your work

- [ ] An old record loads as version 1 without losing its chapters.
- [ ] An unknown status, a bad date and a reversed date are refused before save.
- [ ] Tags and notes survive a save and a reload.
- [ ] Empty dates are not shown as year one.
- [ ] The screen reads metadata from the store, not from a second copy.


## If it fails

- **Every old record says `version 0 needs migration`:** the loader validates before it migrates. Decode, migrate, then validate. - **A valid date is rejected:** the layout is probably `02/01/2006` or `2006/01/02`. Use the exact reference layout `2006-01-02`. - **Tags become nil after a reload:** JSON omitted an empty slice.

Run `Migrate` after unmarshal and set an empty slice. - **The finish date is accepted before the start date:** compare parsed values with `finish.Before(start)`, not the date strings. - **The UI prints `0001-01-01`:** a zero `time.Time` reached the label. Keep the stored date as text or check `IsZero` before formatting.


## Next

[Lesson 82 ,  Metadata editor](82-metadata-editor.md)

## Try it

Change one input or value in the example and re-run. Watch what changes and what stays the same.


## What can go wrong

- A typo in the code stops the build. Read the error message from top to bottom.
- A wrong file path makes the program read nothing. Print the path before you use it.
- A missing check leaves a bug hidden. Add a test for the edge case.
