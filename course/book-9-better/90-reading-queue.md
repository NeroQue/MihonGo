# 90. Reading queue

**Time:** 60 min
**Builds on:** [Lesson 57 ,  Progress and history](../book-5-product/57-progress-history.md). You need: series IDs, chapter progress and the `Continue` list.


## What you build


![90-reading-queue](../images/90-reading-queue.png)

History answers "what did I read". A **queue** answers "what do I read next", and the order is the whole feature. A list rebuilt from timestamps is a second history with a different label.

`Queue` keeps a slice of series IDs, and the head of that slice is the next series to open. `Add` appends one ID and refuses a duplicate or a full queue. `Move` puts an ID at another position. `Remove` deletes one, `Next` returns the head with a boolean, and `List` returns a copy.

Moving an item changes its position and nothing else. Progress lives in the progress store and is never touched by a move, so a reordered queue cannot lose a page the reader is in the middle of.

The queue has a cap. An unbounded queue becomes a second library, and "next up" stops meaning anything after forty adds. Twenty is a reading plan; no limit is a list.

`Restore` loads a saved order and runs every ID through `Add`, so a saved duplicate or an over-long file is filtered by the same rules as a click. The app file is `internal/progress/store.go`.


## Type this

The lab adds three series, rejects a duplicate, moves the last item to the front, reads the next item, removes it, and restores an order from a saved list.

`Queue` is the value this lesson builds, and `New(5)` sets the cap. A cap below one becomes one, `Add` rejects an empty ID, a duplicate found with `slices.Contains`, and a full queue, then appends. `Move` checks both indexes before it touches the slice, because a stale index from an older screen is the normal case. `Next` returns the head and a boolean, so an empty queue cannot panic.

`Remove` returns whether it found the ID. `List` returns a copy, and `Restore` clears the queue and adds each saved ID through `Add`, which means the saved order cannot smuggle in a duplicate the live queue would have refused.

Read the printed order after each step. `moved` and `next` show that the front of the queue is the series that opens next, and the last line is the order the app loads after a restart.


```go
package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

type Queue struct {
	items []string
	max   int
}

func New(max int) *Queue {
	if max < 1 {
		max = 1
	}
	return &Queue{max: max}
}

func (q *Queue) Add(id string) bool {
	if id == "" || len(q.items) >= q.max || slices.Contains(q.items, id) {
		return false
	}
	q.items = append(q.items, id)
	return true
}

func (q *Queue) Remove(id string) bool {
	for i, old := range q.items {
		if old == id {
			q.items = append(q.items[:i], q.items[i+1:]...)
			return true
		}
	}
	return false
}

func (q *Queue) Move(from, to int) error {
	if from < 0 || from >= len(q.items) || to < 0 || to >= len(q.items) {
		return errors.New("queue index out of range")
	}
	if from == to {
		return nil
	}
	id := q.items[from]
	q.items = append(q.items[:from], q.items[from+1:]...)
	q.items = append(q.items, "")
	copy(q.items[to+1:], q.items[to:])
	q.items[to] = id
	return nil
}

func (q *Queue) Next() (string, bool) {
	if len(q.items) == 0 {
		return "", false
	}
	return q.items[0], true
}

func (q *Queue) List() []string {
	out := make([]string, len(q.items))
	copy(out, q.items)
	return out
}

func (q *Queue) Restore(ids []string) {
	q.items = nil
	for _, id := range ids {
		q.Add(id)
	}
}

func main() {
	q := New(5)
	q.Add("one")
	q.Add("two")
	q.Add("three")
	duplicate := q.Add("two")
	fmt.Printf("queue=%s\n", strings.Join(q.List(), ", "))
	fmt.Printf("duplicate=%t\n", duplicate)

if err := q.Move(2, 0); err != nil {
		fmt.Println("move:", err)
	}
	fmt.Printf("moved=%s\n", strings.Join(q.List(), ", "))

next, ok := q.Next()
	fmt.Printf("next=%s ok=%t\n", next, ok)
	q.Remove(next)
	fmt.Printf("after-remove=%s\n", strings.Join(q.List(), ", "))

q.Restore([]string{"one", "two", "three"})
	fmt.Printf("restored=%s\n", strings.Join(q.List(), ", "))
}
```

`Add` checks three things in one place: empty IDs, the cap and duplicates. `Restore` uses `Add`, so a damaged saved file cannot create duplicates either.

`Move` removes the item first, grows the slice by one, shifts the tail right and writes the item at the target. The extra empty slot is what makes the copy safe when the target is after the source.


## Run this


```bash
go run main.go
```


## See this


```text
queue=one, two, three
duplicate=false
moved=three, one, two
next=three ok=true
after-remove=one, two
restored=one, two, three
```


## How it works


### Step 1: the cap protects the feature

`len(q.items) >= q.max` refuses the add. An unbounded queue becomes a second library, and the next-up item stops meaning anything once the reader has added forty series. A cap of twenty is a reading plan; a cap of none is just another list.

The cap is checked before the append, not after. Trimming afterwards would silently drop the series the reader just chose, and the click would look like it worked.

### Step 2: `slices.Contains` is the duplicate check

One call answers "is it there" with the same loop a hand-written search would use. A duplicate ID shows the same series twice and makes `Remove` delete one copy, which looks like a bug to the reader who presses it twice.

The empty-ID check sits beside it. An empty string is not a series, and letting it in creates a head that `Next` returns and the screen cannot open.

### Step 3: `Move` validates both ends

`from` and `to` are both checked against the length before anything moves. A stale index from a screen built one refresh ago is the normal case, and an unchecked index panics with `index out of range`. The error names the problem, and the caller keeps the old order.

`from == to` returns early. The slice shuffle is correct for that case, but the early return says the intent: a move to the same place is not an edit.

### Step 4: `Move` removes, then inserts

The code takes the ID out, extends the slice by one, shifts the tail with `copy`, and writes the ID at the target. Removing first shortens the slice, so every later index moves down by one. An insert computed from the old index puts the ID one place off, which the demo prints.

The `copy` is on `q.items[to+1:]` and the source is `q.items[to:]`, so the shift runs from the back and does not overwrite the value it still has to copy.

### Step 5: the queue holds IDs only

A queue item with a title and a cover would go stale as soon as the title changed on a source. The ID is the stable key, and the screen reads the record when it draws the row.

`List` returns a copy for the same reason: a caller that sorted the internal slice would change the queue's order without calling `Move`.

### Step 6: `Restore` reuses the rules

`Restore` clears the slice and calls `Add` for each saved ID. A saved file with a duplicate, an empty string or too many IDs is then filtered by the same checks as a click, instead of needing a second validator that can drift.

Clearing first matters. Restoring on top of a live queue would keep the current head in front of the saved order, and the next series would be the one from the last session.


## Your turn

Build the queue as a model before you add drag handles. A wrong move is easier to see in a test than in a running window.

1. Add a `Queue` type next to the progress model in `internal/progress/store.go`. It holds an ordered slice of series IDs and a maximum length. Add an `Add` method with empty, duplicate and cap checks; return `false` for each rejection. **Check:** a new queue is empty, `Next` returns `false`, and adding the same ID twice leaves one entry.
2. Add `Move(from, to)`. Reject an index outside the slice, return nil for the same index, and keep every other item in order. **Check:** moving the last item to the front produces the expected order; moving index 9 in a three-item queue returns an error.
3. Add `Next` and `Remove`. `Next` returns the head and a boolean. `Remove` deletes one ID and reports whether it existed. **Check:** removing the head makes the second item next.
4. Add persistence under a versioned `queue` field in `internal/library/store.go`. A versioned field is a field added with a zero value; an old file without it loads as an empty queue. Save after every add, move and remove. **Check:** close and reopen the app; the queue order is unchanged.
5. Add a cleanup pass at load. Remove IDs that no longer exist in the library and series whose progress is finished. Keep the rest in order. **Check:** a missing ID and a finished series are both gone, and the third item becomes first.
6. Add a `QueueRows` method to `SeriesScreen` in `internal/ui/series.go`. Each row returns the title, its position and whether it can move up or down. A window can draw the buttons from those flags. **Check:** the first row cannot move up, the last cannot move down, and moving down swaps exactly two rows.
7. Add a "Read next" button that takes the head of the queue and opens its first unfinished chapter. If the queue is empty, disable the button. **Check:** one click opens the expected chapter; the empty state leaves the button disabled.
8. Run `go test ./...` and `go test -race ./...`. Then reorder two rows by hand, restart and check the order. **Check:** both commands exit 0 and the restart preserves the reordered list.


## Check your work

- [ ] The queue is an ordered list, not a timestamp sort.
- [ ] Duplicate, empty and over-limit adds are rejected.
- [ ] Move keeps every other item in order.
- [ ] The next item is the first unfinished series.
- [ ] Cleanup removes missing and finished series.
- [ ] The saved order survives a restart.


## If it fails

- **The queue reorders itself after a restart:** save the slice, not a map. A map has no stable order. - **The same series appears twice:** check `slices.Contains` before the append, and use `Add` in `Restore`. - **A move drops an item:** remove first, append an empty slot, shift the tail, then write.

Test both directions. - **The first item never changes:** after `Remove`, do not rebuild the queue from `Continue`; that list is sorted by time. - **A finished series stays at the head:** run cleanup before `Next`, and treat missing progress as unfinished only when the series exists. - **The app freezes while opening the next chapter:** start the load in a [goroutine](../reference/glossary.md#goroutine) and update the window with `fyne.Do`.


## Next

[Lesson 91 ,  Chapter read state](91-chapter-read-state.md)

## Try it

Change one input or value in the example and re-run. Watch what changes and what stays the same.


## What can go wrong

- A typo in the code stops the build. Read the error message from top to bottom.
- A wrong file path makes the program read nothing. Print the path before you use it.
- A missing check leaves a bug hidden. Add a test for the edge case.
