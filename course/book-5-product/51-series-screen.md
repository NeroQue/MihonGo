# 51. The series screen

**Time:** 75 min
**Builds on:** [Lesson 49 ,  The library screen](49-library-screen.md). You need: the list rendering pattern and the route that carries a series ID.

## What you build

![51-series-screen](../images/51-series-screen.png)

The library screen opens a series. The series screen has one job: list the chapters of that series and offer the actions that make sense for it.

The actions differ by origin. Files on this disk belong to a local series, so Read is always available and Download has nothing to fetch. A series that lives on a remote source has no files yet, so Read must fetch pages and Download can save them for later. A single button list for both cases either offers a download that does nothing or hides a download the reader needs.

The lab builds one local series and one remote series and prints both screens. `Rows` and `Actions` are pure functions of `State`, so the window code stays a thin layer. The app file is `internal/ui/series.go`, and the reader route it opens comes from Lesson 47.

## Type this

The library screen opens a series. The series screen has one job: list the chapters of that series and offer the actions that make sense for it.

`State` holds the `Series` and the `Chapters` for that one series. `Series` is the record you opened: a `Title` and a `Remote` flag. `Chapter` is one row of the list: a number, a title and a page count.

`Rows` turns `State.Chapters` into strings, one per chapter. `Actions` reads `Series.Remote` and returns the choices for that origin. Neither method draws anything, so the output is the same on every run and the screen code has little to test.

The actions differ by origin. Files on this disk belong to a local series, so Read is always available and Download has nothing to fetch. A series that lives on a remote source has no files yet, so Read must fetch pages and Download can save them for later.

A single button list for both cases offers a download that does nothing, or hides a download the reader needs. That is the failure this lesson removes: two origins, two lists, decided in one function instead of three callbacks.

The app file is `internal/ui/series.go`. The reader route that Read opens comes from Lesson 47.

```go
package main

import "fmt"

type Series struct {
	Title  string
	Remote bool
}

type Chapter struct {
	Number string
	Title  string
	Pages  int
}

type State struct {
	Series   Series
	Chapters []Chapter
}

func (s State) Rows() []string {
	rows := make([]string, 0, len(s.Chapters))
	for _, ch := range s.Chapters {
		rows = append(rows, fmt.Sprintf("%s. %s (%d pages)", ch.Number, ch.Title, ch.Pages))
	}
	return rows
}

func (s State) Actions() []string {
	if s.Series.Remote {
		return []string{"Read", "Download"}
	}
	return []string{"Read"}
}

func main() {
	local := State{
		Series: Series{Title: "Blue Hour"},
		Chapters: []Chapter{
			{Number: "1", Title: "Arrival", Pages: 20},
			{Number: "2", Title: "Drift", Pages: 18},
		},
	}
	remote := State{
		Series: Series{Title: "One Piece", Remote: true},
		Chapters: []Chapter{
			{Number: "1", Title: "Romance Dawn", Pages: 50},
		},
	}

	fmt.Println(local.Series.Title)
	for _, row := range local.Rows() {
		fmt.Println(row)
	}
	fmt.Println("actions:", local.Actions())

	fmt.Println(remote.Series.Title)
	for _, row := range remote.Rows() {
		fmt.Println(row)
	}
	fmt.Println("actions:", remote.Actions())
}
```

## Run this

```bash
go run main.go
```

## See this

```text
Blue Hour
1. Arrival (20 pages)
2. Drift (18 pages)
actions: [Read]
One Piece
1. Romance Dawn (50 pages)
actions: [Read Download]
```

## How it works

### Step 1: `State` holds one series and its chapters

`State` has the series plus the chapter list for that one series. A screen that also held the whole library would re-render every card when one chapter list changes, and it would need a rule for which series the current list belongs to.

One screen, one series, one list. When the reader opens a different series, the screen is built again from that series. Store two series in one state and the rule breaks: the chapter list no longer says which series it belongs to. Lesson 54 avoids the same trap by keeping one index, not a map of every position.

### Step 2: the row format puts the number first

`fmt.Sprintf("%s. %s (%d pages)", ch.Number, ch.Title, ch.Pages)` prints `1. Arrival (20 pages)`. The chapter number leads because a reader scans for the next chapter, not for a title they have already read. The page count is in the row so the reader knows the length before opening it.

If you print the title first, a list of thirty chapters reads as a wall of words and the number is lost at the end of each line.

### Step 3: `Rows` builds a new slice every call

`Rows` starts with `make([]string, 0, len(s.Chapters))` and appends one formatted line per chapter. The capacity is the chapter count, so the slice does not grow and copy while it fills. The method returns a fresh slice each time, so the window cannot change the state by editing a row.

A method that appended to a slice stored on `State` would keep every old render in memory. Open the screen twice and the rows would double.

### Step 4: `Actions` reads one field

`if s.Series.Remote` returns two buttons, and the default returns one. The condition lives in a function, not in the widget code, so a test can prove both cases without a window. A remote check scattered across three callbacks drifts the first time a fourth action appears.

The zero value of `Remote` is `false`, which means local. That is the right default: a series the app cannot place is treated as files on this disk, and Read still works.

### Step 5: `fmt.Println` prints the slice as text

`fmt.Println("actions:", local.Actions())` prints `[Read]` because a slice prints as its values inside brackets, with a space between entries and no commas. That format is enough for the lab, and task 2 uses the same text as its check.

Do not format the slice by hand for the lab. The brackets are a property of `fmt`, and a hand-written `[Read, Download]` would not match the output the check expects.

### Step 6: Read starts at page zero for now

Task 3 wires Read with page `0`. Lesson 54 stores the last page, and Lesson 57 reads it. Starting at zero now keeps the route honest: the reader opens the chapter and shows the first page, instead of a screen that waits for data it does not have.

If you invent a saved page here, two lessons later there are two sources for the same number, and the screen shows a page the progress store never wrote.

## Your turn

Test the two kinds of series and the two actions separately.

1. Build the chapter rows from `State.Chapters`. Each row shows the chapter label and page count. **Check:** a series with two chapters shows two rows in number order.
2. Build the action list from `State.Series.Remote`. A local series shows only Read; a remote series shows Read and Download. **Check:** the local screen prints `[Read]`, and the remote screen prints `[Read Download]`.
3. Wire Read to the reader route. Pass the chapter ID and page 0 for now; Lesson 57 adds the saved page. **Check:** the reader opens the chapter at page 0, not at an empty screen.
4. Wire Download to the queue only. It must not fetch a page in the button callback. **Check:** the button changes the job state to queued, and the window stays responsive.

## Check your work

- [ ] Chapter rows come from the state, not from a hard-coded list.
- [ ] A local series has no Download action.
- [ ] Read opens at page 0 for now; Lesson 57 adds the saved page.
- [ ] Download queues work and does not block the UI.

## If it fails

- **A local series shows Download:** check the `Remote` flag before you append the action; an empty origin is local.
- **Read opens no chapter:** pass the chapter ID and page 0 into the reader route. Lesson 57 adds saved progress later.
- **Download freezes the window:** the callback is doing the network work. Put the page fetches in a worker and send progress back.
- **The chapter order is wrong:** parse the chapter number as a number and sort by that, not by the title string.

## Next

[Lesson 52 ,  Search debounce](52-search-debounce.md)
