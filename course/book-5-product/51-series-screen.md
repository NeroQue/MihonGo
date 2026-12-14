# 51. The series screen

**Time:** 75 min
**Builds on:** [Lesson 49 — The library screen](49-library-screen.md). You need: the list rendering pattern and the route that carries a series ID.

## Type this

One screen shows a local series and an online series. The state is the same. Only the actions differ. An **action** is one thing the reader can choose, such as Read or Download.

In the app, this is `internal/ui/series.go`.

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
- **The chapter order is wrong:** sort by the numeric sort key, not by the title string.
