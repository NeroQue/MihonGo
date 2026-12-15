# 49. The library screen

**Time:** 75 min
**Builds on:** [Lesson 48 ,  Library state and filter](48-library-state.md). You need: `apply`, the full list and the shown list.

## What you build

![49-library-screen](../images/49-library-screen.png)

Lesson 48 gave you a state model with a full list, a shown list and an `apply` function. The model is right and nothing draws it. This lesson turns the model into rows on a screen.

A screen that shows an empty grid while it loads looks broken, and a screen that shows the same empty grid when the folder has no images looks broken in a different way. The reader cannot tell the two apart. So the screen renders one of four states, and each state has its own sentence.

The function that decides the sentences is `render`. It takes a `State` and returns lines. No Fyne type appears in it, which means you can test all four states in a terminal before you open a window. The window code in `internal/ui/library.go` becomes a loop that turns each line into a row.

## Type this

The screen has one input and one output. The input is a `State` value. The output is a list of lines. One function, `render`, makes the choice between them.

`State` holds the `Status`, the error text in `Err`, the query, the full list in `All`, and the list after filtering in `Shown`. `Series` is one row of the grid: a title and a count of unread chapters. `Status` is a number with four names, `Idle`, `Loading`, `Ready` and `Failed`.

`render` returns a slice of strings. It reads `Status` first and returns one sentence for each state that is not ready. In the ready state it walks `Shown` and formats one line per series with `fmt.Sprintf`.

Why this shape and not branches in the window code? A window has an event for every click. If each event decided what the grid should say, four sentences would live in four places, and the empty library would slowly start to look like an empty search. Here the four sentences sit in one function, and the window only turns a line into a row.

The lab prints one line for each state, then a row, then the no-match line. Nothing in it imports Fyne, so all five lines run in your terminal.

In the app, this is `internal/ui/library.go`. The reference app keeps the same headless model, and the Fyne layer draws it with `widget.List`: `Len` answers the row count, `CreateItem` builds one row, and `Refresh` is needed after `Shown` changes.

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

`Status` is an `int` with four named constants. A string such as `"loading"` accepts any spelling, and the compiler cannot tell you when you type `"loadign"`. With a named type, a misspelling is an undefined name and the build stops.

The `switch` in `render` lists `Idle`, `Loading` and `Failed`, then falls through to the ready case. If you add a fifth status later, this function is the first place that needs a new branch, and the missing case shows up as a row list where a message belongs.

### Step 2: `Idle` and no match are two different sentences

`Idle` means no folder has been added yet. The reader has nothing to look at, so the screen asks for a folder. A query that hides every row means folders exist and the filter did its job, so the reader should clear the query.

One sentence for both cases sends the reader looking for a missing folder that is already there. The two sentences cost one `case` and one `if`, and they remove a support question.

### Step 3: `Loading` replaces the list instead of covering it

`Loading` returns one line. The old rows leave the screen while a scan runs. A grid that keeps the previous rows under a spinner shows series that the scan may already have deleted, and a click on a stale card opens a series that is gone.

One line cannot lie about what the app knows. When the result arrives, `Status` becomes `Ready` and the rows come back from the new `Shown` list.

### Step 4: `Failed` carries the reason

`"Could not load: " + s.Err` prints the message the store returned, such as `permission denied`. That text tells the reader which folder to fix. A bare `Could not load` tells them nothing, so they restart the app and meet the same error.

The error stays in `Err` as a string because the screen has nothing to do with it except print it. The store keeps the wrapped error; the screen keeps the sentence.

### Step 5: rows come from `Shown`, not from `All`

The loop reads `s.Shown`. Sorting and filtering already happened in `apply` during Lesson 48, so the screen has one job. If `render` read `All` and filtered again, the two filters would drift apart, and a search would show rows the state model had already removed.

`make([]string, 0, len(s.Shown))` reserves room for every row, so the slice does not grow and copy while it is filled. `(%d unread)` prints a count from the same `Series` value as the title, so a row cannot show one series with another series' count.

### Step 6: `main` proves each state in five lines

`main` sets one `State` at a time and prints the first line `render` returns. The first three calls cover `Idle`, `Loading` and `Failed`. The fourth builds a ready state with two series in `All` and one in `Shown`, which shows that the screen follows the filtered list. The last call clears `Shown` and sets a query, which produces the no-match sentence.

Skip this and a wrong sentence reaches the window unseen. Run the four states once here, and the window becomes a drawing problem, not a wording problem.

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

[Lesson 50 ,  Continue reading and async load](50-continue-and-async.md)
