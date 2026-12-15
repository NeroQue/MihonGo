# 86. Bulk actions

**Time:** 75 min
**Builds on:** [Lesson 49 ,  The library screen](../book-5-product/49-library-screen.md). You need: the library rows, a selected series ID, and the difference between a local change and a saved change.

A bulk action is one command applied to many series. The hard part is not the loop. The hard part is the report. Three series can produce two successes and one failure, and the screen must show exactly that.

Do not store the selection as a list of rows. Store a set of series IDs. A set makes a second click remove the ID, and it makes "is this row selected?" a cheap question. Keep the set in the screen. Do not write it to the store.

A bulk operation also needs an undo record. An undo record is data, not a promise: it names the action and the IDs that succeeded. You can offer "Undo" only when that record exists.


## What you build


![86-bulk-actions](../images/86-bulk-actions.png)

Selecting five series and marking them read is one command with five outcomes. The loop is the easy part. The report is the feature: two succeeded, one was locked, and the reader must see which one failed and why.

The selection is a set of IDs, not a list of rows. A set makes a second click remove the ID, and makes "is this row selected" one lookup. The screen owns the set. It is view state, so it never reaches the store.

A **bulk action** is one command applied to many series. `Action` names the command. `Backend` is the one call that does it for a single ID, and the real store provides that call in the app. `Bulk` holds the selection and runs the command. `Report` counts what worked and keeps each failure with its error, so the screen can print `2 done, 1 failed` and put the locked title under it.

`Undo` is data, not a promise. It carries the command and the IDs that changed, nothing else. The caller decides whether an opposite command exists: marking read can be undone, a download cannot.

The app files are `internal/ui/library.go` for the selection and the report, and `internal/app/library.go` for the single save at the end. The lab runs three IDs against a `Backend` that locks one of them.


## Type this

The lab applies a mark-read command to three series, and the backend rejects one. `NewBulk` takes the starting IDs, `Selected` returns them sorted, and `Bulk.Apply` walks that sorted list. Each success goes into `Report.Done` and into `Undo.IDs`. Each error goes into `Report.Failed`, and its ID stays selected so the reader can retry it.

`Action` is the command name. `Failure` pairs one ID with the error it produced. `Backend` stands in for the store, and it is the only thing that touches data. `Report` is the value the screen draws, and `Undo` holds the command with the IDs that changed.

Read the `undo` and `still-selected` lines together. Undo holds only the two writes that worked, so pressing undo can never claim a write that failed. The failed ID is still in the selection, which is what makes a retry possible without a second click on the row.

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


### Step 1: `Bulk` holds a set, not a slice

`selected map[string]bool` toggles with one assignment. A slice needs a search and a delete, and a duplicate ID in a slice makes one row look selected twice. The map cannot hold a duplicate key, so the bug is impossible rather than fixed.

`Selected()` copies the keys into a slice and sorts it with `slices.Sort`. Map order changes between runs, so an unsorted report would print the same three IDs in a different order on every launch, and the demo would fail when it compares output.

### Step 2: one failure does not stop the batch

`Bulk.Apply` calls `backend.Apply(action, id)` and checks the error inside the loop. A failure is recorded in `Report.Failed` and the loop continues with `continue`. Stopping at the first error would leave the remaining series untouched while the reader believes the whole batch ran.

The error is wrapped later by the store, but here it is kept as it arrives, because the screen shows the message the backend gave.

### Step 3: the report is the contract

`Report` holds the `Action`, the `Done` IDs and a `Failure` per error. The screen prints `2 done, 1 failed` and lists each failure with its ID and message. A single count loses the reason, and the reader has to open each series to find the locked one.

A count also hides a partial success. `Done: 2, Failed: 1` tells the truth about the library; `OK` does not.

### Step 4: `Undo` holds only what changed

`Undo{Action, IDs}` is built inside the success branch, so it can never name a row that failed. The inverse of `mark-read` is not always `mark-unread`, and a download has no inverse at all, so the value stores the original command and lets the caller decide.

An undo record built from the original selection would offer to reverse rows that were never touched, and the second undo would report success while changing nothing.

### Step 5: save once, after the batch

The store applies every change through `store.Save` once at the end, following the rule from Lesson 82. One save per series turns a 50-series batch into 50 writes, and a crash halfway leaves the library with half the batch applied and no report written.

If the single save fails, the store restores the snapshot it took before the batch, and the screen puts the affected IDs back into the selection.


## Your turn

Add the model and the screen in small layers. Run the named check after each layer.

1. Add a `Selection` type in `internal/ui/library.go`. It holds `map[domain.SeriesID]bool`, and it has `Toggle`, `Has`, `Clear` and `IDs`. `IDs` returns a sorted slice. **Check:** a table test toggles one ID twice and sees an empty set both times; a test with three IDs sees them in a fixed order.
2. Add the action values and a small `BulkAction` [interface](../reference/glossary.md#interface). An interface is a contract: the screen passes one ID and gets one error, and it does not need to know how the store works. The interface has one method that applies an action to one ID and returns an error. Do not put store calls in the screen. **Check:** a fake action records each ID exactly once.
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

- **The same row toggles on twice:** use the series ID as the map key; do not append to a slice on every click. - **The report says three successes but one row is unchanged:** apply the action to the backend result, not to a copy of the row. Read the row back after saving.

- **Failed rows disappear from the selection:** delete from the set only inside the success branch. - **Undo reverses a row that never changed:** build the undo record from `report.Done`, not from the original selection. - **The app freezes during a bulk download:** start the work in a [goroutine](../reference/glossary.md#goroutine) and send progress to the UI with `fyne.Do`; never block the button callback.

- **The save error leaves the library half changed:** save a snapshot before the action and restore it when the single save fails.


## Next

[Lesson 87 ,  Search history and suggestions](87-search-history.md)

## Try it

Change one input or value in the example and re-run. Watch what changes and what stays the same.


## What can go wrong

- A typo in the code stops the build. Read the error message from top to bottom.
- A wrong file path makes the program read nothing. Print the path before you use it.
- A missing check leaves a bug hidden. Add a test for the edge case.
