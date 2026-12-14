# 86. Bulk actions

**Time:** 75 min
**Builds on:** [Lesson 49 — The library screen](../book-5-product/49-library-screen.md). You need: the library rows, a selected series ID, and the difference between a local change and a saved change.

A bulk action is one command applied to many series. The hard part is not the loop. The hard part is the report. Three series can produce two successes and one failure, and the screen must show exactly that.

Do not store the selection as a list of rows. Store a set of series IDs. A set makes a second click remove the ID, and it makes "is this row selected?" a cheap question. Keep the set in the screen. Do not write it to the store.

A bulk operation also needs an undo record. An undo record is data, not a promise: it names the action and the IDs that succeeded. You can offer "Undo" only when that record exists.

## What you build

Selecting five series and marking them read is one command with five outcomes. The loop is easy. The report is the feature: two succeeded, one was locked, two were skipped for a reason the reader must see.

The selection is a set of IDs, not a list of rows. A set makes a second click remove the ID and makes "is this row selected" one lookup. The report holds the action, the IDs that worked, and the failures with their errors.

The app files are `internal/ui/library.go` and the store method that applies the action. The lab runs three IDs against a backend that locks one of them and prints the report.

## Type this

The lab applies a mark-read action to three series. The backend rejects one ID. Notice that the failed ID stays selected and the success IDs are cleared.

`Bulk` holds the selection. `Backend.Apply` is the one call the real store will provide, and here it returns an error for the locked id. `Report` counts what worked. `Undo` records the action and the ids that changed. You have the library state from Lesson 48 and the saved metadata from Lesson 81.

Read the `undo` and `still-selected` lines together. Undo holds only the two writes that worked, so pressing undo can never claim a write that failed.

```go
package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

type Action string

const (
	MarkRead Action = "mark-read"
	Download Action = "download"
	Remove   Action = "remove"
)

type Failure struct {
	ID  string
	Err error
}

type Report struct {
	Action Action
	Done   []string
	Failed []Failure
}

type Undo struct {
	Action Action
	IDs    []string
}

type Backend struct {
	locked string
}

func (b Backend) Apply(action Action, id string) error {
	if id == b.locked {
		return errors.New("database is locked")
	}
	return nil
}

type Bulk struct {
	selected map[string]bool
}

func NewBulk(ids ...string) *Bulk {
	b := &Bulk{selected: make(map[string]bool)}
	for _, id := range ids {
		b.selected[id] = true
	}
	return b
}

func (b *Bulk) Selected() []string {
	out := make([]string, 0, len(b.selected))
	for id := range b.selected {
		out = append(out, id)
	}
	slices.Sort(out)
	return out
}

func (b *Bulk) Apply(action Action, backend Backend) (Report, Undo) {
	report := Report{Action: action}
	undo := Undo{Action: action}
	for _, id := range b.Selected() {
		if err := backend.Apply(action, id); err != nil {
			report.Failed = append(report.Failed, Failure{ID: id, Err: err})
			continue
		}
		report.Done = append(report.Done, id)
		undo.IDs = append(undo.IDs, id)
		delete(b.selected, id)
	}
	return report, undo
}

func main() {
	bulk := NewBulk("blue-hour", "gray-tide", "locked-series")
	backend := Backend{locked: "locked-series"}
	initial := len(bulk.Selected())

	report, undo := bulk.Apply(MarkRead, backend)
	fmt.Printf("selected=%d\n", initial)
	fmt.Printf("mark: done=%d failed=%d\n", len(report.Done), len(report.Failed))
	for _, failure := range report.Failed {
		fmt.Printf("failed=%s: %v\n", failure.ID, failure.Err)
	}
	fmt.Printf("undo=%s %d items\n", undo.Action, len(undo.IDs))
	fmt.Printf("still-selected=%s\n", strings.Join(bulk.Selected(), ", "))
}
```

`Bulk.Apply` visits a sorted copy of the selection. The report holds only real successes and real failures. The selection keeps the failed IDs, so the user can retry them without selecting them again.

The loop is not atomic. Mark-read can succeed for two series and fail for one. For a remove action, that is dangerous: the user may expect all or nothing. Decide the rule before you write the button. A safe rule is: remove only after a full preflight, and save once at the end. If one remove fails, restore the previous library state.

## Run this

```bash
go run main.go
```

## See this

```text
selected=3
mark: done=2 failed=1
failed=locked-series: database is locked
undo=mark-read 2 items
still-selected=locked-series
```

## How it works

### Step 1: the set is the selection

`selected map[string]bool` toggles with one assignment. A slice needs a search and a delete, and a duplicate ID in a slice makes a row look selected twice. `Selected()` returns a sorted slice so the report reads in a fixed order.

### Step 2: one failure does not stop the batch

`Apply` returns an error per ID, and the loop records it in `Failed` and continues. Stopping at the first error leaves the remaining series untouched and the reader unsure which ones changed.

### Step 3: the report is the contract

`Report{Action, Done, Failed}` names the action, lists what worked and carries every error. The screen shows `2 done, 1 failed` and lists the failures under it. A single count loses the reason, and the reader has to try each series to find the locked one.

### Step 4: `Undo` holds the inverse

The inverse of `mark-read` is not always `mark-unread`, and a download cannot be undone by a second download. `Undo` stores the action and the IDs so the caller decides whether an inverse exists. A record with only IDs cannot say what to undo.

### Step 5: save once, after the batch

The store applies every change and saves once at the end, following the rule from Lesson 82. A save per series turns a 50-series batch into 50 writes, and a crash halfway leaves a library where half the batch is applied and the report was never written.

## Your turn

Add the model and the screen in small layers. Run the named check after each layer.

1. Add a `Selection` type in `internal/ui/library.go`. It holds `map[domain.SeriesID]bool`, and it has `Toggle`, `Has`, `Clear` and `IDs`. `IDs` returns a sorted slice. **Check:** a table test toggles one ID twice and sees an empty set both times; a test with three IDs sees them in a fixed order.
2. Add the action values and a small `BulkAction` interface. An interface is a contract: the screen passes one ID and gets one error, and it does not need to know how the store works. The interface has one method that applies an action to one ID and returns an error. Do not put store calls in the screen. **Check:** a fake action records each ID exactly once.
3. Add `Apply` to the screen. It returns a report with `Done` and `Failed`. A failed ID stays selected; a successful ID is removed from the selection. **Check:** a fake backend fails the middle ID, and the report has one failure while the selection still has that ID.
4. Add an `Undo` value that contains the action and only the successful IDs. Do not call it "rollback"; it is a new action that reverses the first one. **Check:** two successes produce an undo with two IDs, and a failure produces no undo entry for that ID.
5. Add a `RemovePlan` method to `LibraryScreen` in `internal/ui/library.go`. It returns the count, the first three titles and an `Allowed` flag. A window can show that plan in a dialog. If the count is zero, `Allowed` is false. **Check:** zero selected returns `Allowed: false`; three selected returns `Remove 3 series` as the plan text.
6. Add a `SelectionSummary` method to `LibraryScreen`. It returns the count, the visible flag and the enabled action names. A window draws a bar from that value. When the selection is empty, the summary is not visible. **Check:** selecting one row makes the summary visible; clearing the set hides it without reloading the library.
7. Save once after a successful bulk change. The save boundary is `internal/app/library.go`: the screen passes the changed IDs to the library owner, and that owner writes the store. If the save fails, put the failed IDs back in the selection and show the error. **Check:** a fake saver returns an error and the selection still contains the affected IDs.
8. Add an undo action that calls the opposite action for each ID in the undo record. Undo is a new action, not a rollback; if it fails partway, keep the remaining IDs in the record. After a successful undo, clear the record. **Check:** undo of two mark-read IDs calls the backend twice and then reports no undo available.

## Check your work

- [ ] Selection is a set of IDs, not a slice of rows.
- [ ] A partial failure names the failed ID and keeps it selected.
- [ ] Undo contains only the IDs that succeeded.
- [ ] Remove asks for confirmation and cannot run with an empty selection.
- [ ] The library saves once after the action, not once per row.
- [ ] A saver error leaves the screen able to retry.

## If it fails

- **The same row toggles on twice:** use the series ID as the map key; do not append to a slice on every click.
- **The report says three successes but one row is unchanged:** apply the action to the backend result, not to a copy of the row. Read the row back after saving.
- **Failed rows disappear from the selection:** delete from the set only inside the success branch.
- **Undo reverses a row that never changed:** build the undo record from `report.Done`, not from the original selection.
- **The app freezes during a bulk download:** start the work in a goroutine and send progress to the UI with `fyne.Do`; never block the button callback.
- **The save error leaves the library half changed:** save a snapshot before the action and restore it when the single save fails.

## Next

[Lesson 87 — Search history and suggestions](87-search-history.md)
