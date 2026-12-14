# 49. The library screen

**Time:** 75 min
**Builds on:** [Lesson 48 — Library state and filter](48-library-state.md). You need: `apply`, the full list and the shown list.

## What you build

Lesson 48 gave you a state model with a full list, a shown list and an `apply` function. The model is right and nothing draws it. This lesson turns the model into rows on a screen.

A screen that shows an empty grid while it loads looks broken, and a screen that shows the same empty grid when the folder has no images looks broken in a different way. The reader cannot tell the two apart. So the screen renders one of four states, and each state has its own sentence.

The function that decides the sentences is `render`. It takes a `State` and returns lines. No Fyne type appears in it, which means you can test all four states in a terminal before you open a window. The window code in `internal/ui/library.go` becomes a loop that turns each line into a row.

## Type this

One state goes in. A list of rows comes out. The function never fetches and never reads a widget.

In the app, this is `internal/ui/library.go`. The reference app keeps this file as a headless model; your Fyne app draws the same `State` with `widget.List`. A Fyne list asks `Len` for the row count, calls `CreateItem` for each visible row and needs `Refresh` after `Shown` changes.

```go
package main

import "fmt"

type Status int

const (
	Idle Status = iota
	Loading
	Ready
	Failed
)

type Series struct {
	Title  string
	Unread int
}

type State struct {
	Status Status
	Err    string
	Query  string
	All    []Series
	Shown  []Series
}

func render(s State) []string {
	switch s.Status {
	case Idle:
		return []string{"No series yet. Choose a folder."}
	case Loading:
		return []string{"Loading..."}
	case Failed:
		return []string{"Could not load: " + s.Err}
	}
	rows := make([]string, 0, len(s.Shown))
	for _, series := range s.Shown {
		rows = append(rows, fmt.Sprintf("%s (%d unread)", series.Title, series.Unread))
	}
	if len(rows) == 0 {
		return []string{"No match for " + s.Query}
	}
	return rows
}

func main() {
	s := State{Status: Idle}
	fmt.Println(render(s)[0])

	s = State{Status: Loading}
	fmt.Println(render(s)[0])

	s = State{Status: Failed, Err: "permission denied"}
	fmt.Println(render(s)[0])

	s = State{
		Status: Ready,
		All:    []Series{{Title: "Blue Hour", Unread: 3}, {Title: "Paper Moon"}},
		Shown:  []Series{{Title: "Blue Hour", Unread: 3}},
	}
	for _, row := range render(s) {
		fmt.Println(row)
	}

	s.Query = "zzz"
	s.Shown = nil
	fmt.Println(render(s)[0])
}
```

## Run this

```bash
go run main.go
```

## See this

```text
No series yet. Choose a folder.
Loading...
Could not load: permission denied
Blue Hour (3 unread)
No match for zzz
```

## How it works

### Step 1: `Status` is a small set, not a string

`Status` is an `int` with four named values. A string such as `"loading"` accepts any typo, and the compiler cannot help. The `switch` in `render` lists three states and then falls through to the ready case, so a new status value forces you to visit this function.

### Step 2: `Idle` and "no match" are different sentences

`Idle` means no folder has been added yet, and the screen asks for one. `No match` means folders exist and the query hid them, so the reader should clear the query. One sentence for both cases sends the reader looking for a setting that is not the problem.

### Step 3: the loading state replaces the list

`Loading` returns a single line, so the old rows leave the screen while a scan runs. A list that keeps stale rows under a spinner shows series that may already be gone. One line costs nothing and cannot lie.

### Step 4: the error carries the reason

`"Could not load: " + s.Err` puts the store's message on screen. `permission denied` tells the reader which folder to fix. `Could not load` alone tells them nothing, and they will restart the app and meet the same error.

### Step 5: rows are built from the shown list

The loop reads `s.Shown`, not `s.All`. Sorting and filtering already happened in `apply`, so the screen has one job. The `make` call reserves the exact length, and `(%d unread)` prints a count that comes from the same record as the title.

## Your turn

The model has four states: `Idle` means no folder yet, `Loading` means a scan is running, `Ready` means rows can show and `Failed` carries an error. The model already knows how to render each state.

1. In `internal/ui/library.go`, replace the text rows with a `widget.List`. The list length comes from `State.Shown`. **Check:** the window shows one row for each shown series, not a blank list.
2. Build each row from the series title and unread count. Add one button with the label `Open`. Its callback pushes the series route. **Check:** clicking Open on the second row opens that series, not the first one.
3. Show the empty state when there are no series, the loading state while a scan runs, and the error state when a scan fails. Do not show `No match` for an empty library; that is a different state. **Check:** each of the four states shows its own sentence.
4. Test the model with all four states before you open the window. Then open the window and check each state by hand. **Check:** the empty state appears before any folder is added, and the error state appears when the scan returns an error.

## Check your work

- [ ] The list length matches `State.Shown`.
- [ ] Open carries the selected series ID into the route.
- [ ] Empty, loading, error and ready are four different screens.
- [ ] A filter refresh updates the rows without reopening the window.

## If it fails

- **The list is blank:** return the row count from `Len`, and make `CreateItem` return a real widget.
- **The Open button opens the wrong series:** capture the row value inside the callback. Do not use the loop variable after the loop ends.
- **Every state says `No match`:** check `Status` before you check the length of `Shown`.
- **The list does not update after a filter:** call `Refresh` after you replace `Shown`.

## Next

[Lesson 50 — Continue reading and async load](50-continue-and-async.md)
