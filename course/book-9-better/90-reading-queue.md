# 90. Reading queue

**Time:** 60 min
**Builds on:** [Lesson 57 — Progress and history](../book-5-product/57-progress-history.md). You need: series IDs, chapter progress and the `Continue` list.

History answers "what did I read?" A queue answers "what do I read next?" The order is the whole feature. A queue that is rebuilt from timestamps is not a queue; it is a second history.

Keep one ordered slice of series IDs. Reject duplicates. Decide a maximum length, because an unbounded queue becomes a second library. Moving an item changes only its position, never its progress.

The next-up item is the first ID that still has an unfinished chapter. If that series was deleted or completed, remove it and try the next one. Do not leave a head that can never start.

## What you build

History answers "what did I read". A **queue** answers "what do I read next", and the order is the whole feature. A list rebuilt from timestamps is a second history with a different label.

The queue is one ordered slice of series IDs. Adding an ID appends it, adding a second copy is refused, and the length has a cap. Moving an item changes its position and nothing else. Progress lives in the progress store and is never touched by a move.

The app file is `internal/progress/store.go`. The lab adds three IDs, moves one and prints the order.

## Type this

The lab adds three series, rejects a duplicate, moves the last item to the front, reads the next item, removes it, and restores a saved order.

`Queue` has a maximum size. `Add` refuses a duplicate and refuses a full queue. `Move` reorders by index and returns an error for a bad index. `Next` returns the head and a boolean, so an empty queue cannot panic. You have the continue-reading row from Lesson 50.

Read the printed order after each step. `moved` and `next` show that the front of the queue is the one that reads next. The last line is the order the app loads after a restart.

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

`len(q.items) >= q.max` refuses the add. An unbounded queue becomes a second library, and the "next up" item stops meaning anything after the reader adds forty series. A cap of twenty is a reading plan; a cap of none is a list.

### Step 2: `slices.Contains` is the duplicate check

One call answers "is it there" with the same loop a hand-written search would use. A duplicate ID in a queue shows the same series twice and makes "remove" remove one copy, which looks like a bug to the reader.

### Step 3: `Move` validates both ends

`from` and `to` are both checked against the length before anything moves. A stale index from a screen built one refresh ago is the normal case, and an unchecked index panics. The error names the problem and the caller keeps the old order.

### Step 4: `Move` removes then inserts

The slice operation has three parts: take the ID out, then insert it at the target index. Getting the insert index wrong is the classic bug, because removing the item shifts every later index by one. The lab moves one item and prints the result, so the shift is visible.

### Step 5: the queue holds IDs only

A queue item with a title and a cover would go stale as soon as the series title changes. The ID is the stable key, and the screen reads the record from the store when it draws the row. One owner per value, again.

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

- **The queue reorders itself after a restart:** save the slice, not a map. A map has no stable order.
- **The same series appears twice:** check `slices.Contains` before the append, and use `Add` in `Restore`.
- **A move drops an item:** remove first, append an empty slot, shift the tail, then write. Test both directions.
- **The first item never changes:** after `Remove`, do not rebuild the queue from `Continue`; that list is sorted by time.
- **A finished series stays at the head:** run cleanup before `Next`, and treat missing progress as unfinished only when the series exists.
- **The app freezes while opening the next chapter:** start the load in a goroutine and update the window with `fyne.Do`.

## Next

[Lesson 91 — Chapter read state](91-chapter-read-state.md)
