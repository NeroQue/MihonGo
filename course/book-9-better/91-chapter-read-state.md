# 91. Chapter read state

**Time:** 60 min
**Builds on:** [Lesson 90 — Reading queue](90-reading-queue.md). You need: the queue item shape, chapter page counts and a progress record.

A chapter can look read for three different reasons. The reader reached the last page. The reader marked it read by hand. Or an old import said it was read. If the app stores only a boolean, you cannot tell which reason won, and a later progress update can silently undo a manual choice.

This lesson separates the three inputs:

- `LastPage` records where the reader stopped.
- `Mark` records a manual choice: unset, unread or read.
- `FinishedAt` records when the chapter became read, if that time is known.

A derived function combines them. The manual mark is stronger than progress. Progress is stronger than the default. The default for a chapter with pages is unread. The default for a chapter with no pages is also unread, because there is no page that proves completion.

Page numbers here are one-based. A chapter with 20 pages is complete when `LastPage` is 20 or more. A value above the page count is clamped for the decision; it is not trusted as a new page. This protects the screen from a bad import that writes 999 into a 20-page chapter.

## What you build

A chapter can look read for three reasons: the reader reached the last page, the reader marked it read by hand, or a record says it was read. One boolean cannot tell them apart, and a progress save then silently undoes a manual choice.

So the chapter holds three inputs. `LastPage` says where the reader stopped, `Mark` says what the reader decided, and `FinishedAt` says when it happened. `Unset` is the zero value, so an old record loads as "no manual decision" instead of "read".

The app file is `internal/progress/store.go`. The lab prints the state of four chapters: manual read, manual unread, automatic and reading.

## Type this

The lab prints the state of five chapters. `Chapter` carries `LastPage`, `Mark` and `FinishedAt`. `Mark` is the reader's manual decision, and `Unset` is its zero value, so an old record means no decision rather than unread. `State` returns the reason as text. You have progress saving from Lesson 57 and page counts from Lesson 27.

Read `Complete` first: a manual mark wins over the page count. Then read the five lines. Chapter 3 is finished by page count, chapter 5 is still being read, and the last line shows that a saved finish time survives an automatic update.

```go
package main

import (
	"fmt"
	"time"
)

type Mark int

const (
	MarkUnset Mark = iota
	MarkUnread
	MarkRead
)

type Chapter struct {
	Pages      int
	LastPage   int
	Mark       Mark
	FinishedAt time.Time
}

func (c Chapter) Complete() bool {
	if c.Mark == MarkRead {
		return true
	}
	if c.Mark == MarkUnread {
		return false
	}
	if c.Pages <= 0 {
		return false
	}
	page := c.LastPage
	if page > c.Pages {
		page = c.Pages
	}
	return page >= c.Pages
}

func (c Chapter) State() string {
	if c.Mark == MarkRead {
		return "read (manual)"
	}
	if c.Mark == MarkUnread {
		return "unread (manual)"
	}
	if c.Complete() {
		return "read (automatic)"
	}
	if c.LastPage > 0 {
		return "reading"
	}
	return "unread"
}

func main() {
	finished := time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
	chapters := []Chapter{
		{Pages: 20, LastPage: 20, Mark: MarkUnread},
		{Pages: 20, LastPage: 3, Mark: MarkRead, FinishedAt: finished},
		{Pages: 20, LastPage: 20},
		{Pages: 0, LastPage: 0},
		{Pages: 20, LastPage: 7, Mark: MarkUnset},
	}

	for i, chapter := range chapters {
		fmt.Printf("%d %s complete=%t\n", i+1, chapter.State(), chapter.Complete())
	}
	fmt.Println("finish preserved:", chapters[1].FinishedAt.Format(time.RFC3339))
}
```

The first chapter has reached page 20 but the reader marked it unread. The manual mark wins. The second has only reached page 3 but the reader marked it read, so it is complete and keeps its finish time. The third is complete from progress alone. The fourth has no pages, so progress cannot complete it. The fifth is in progress.

## Run this

```bash
go run main.go
```

## See this

```text
1 unread (manual) complete=false
2 read (manual) complete=true
3 read (automatic) complete=true
4 unread complete=false
5 reading complete=false
finish preserved: 2026-01-02T00:00:00Z
```

## How it works

### Step 1: the manual mark wins

`Mark == MarkRead` returns `true` before `LastPage` is read, and `MarkUnread` returns `false`. A manual decision is the reader's word against the app's guess. A later page turn must not overrule it, which is why the check comes first.

### Step 2: automatic completion needs a real page count

`Pages <= 0` returns `false`. A chapter whose page count is not known yet cannot be complete, and treating it as complete hides the loading state from the reader.

### Step 3: a page past the end still counts

`if page > c.Pages { page = c.Pages }` clamps the saved page. A page number from an older chapter version can be larger than the current count, and an unclamped comparison then reports "not read" at the end of the chapter.

### Step 4: `State` names the reason

Four strings: `read (manual)`, `unread (manual)`, `read (automatic)`, `reading`, plus `unread`. The screen shows the reason, so a reader who marked a chapter unread knows why it stays that way after a page turn.

### Step 5: add the new field beside the old one

Task 1 keeps the old progress field until the reader uses the new decision. A migration in one edit removes the old data before the new code is proven. Add, switch, then remove, in that order.

## Your turn

Add this rule to the app one layer at a time. Do not replace the old progress field in one edit. Add the new state beside it, make the reader use the new decision, then remove the old decision.

1. In `internal/progress/store.go`, add a chapter state record with `LastPage`, `Mark` and `FinishedAt`. Keep `Unset` as the zero value so old records load as unset. **Check:** a test encodes an old progress record, loads it, and gets `Unset`, not `Read`.

2. Add one exported function that answers “is this chapter complete?”. Put it in the progress package, not in the UI and not in the reader. Both the series screen and the queue must call it. **Check:** a table test covers unset, manual read, manual unread, zero pages, last page equal to pages and last page above pages.

3. Add `MarkRead` and `MarkUnread` methods. Each method writes the manual mark and a timestamp. Marking unread clears the finish time; marking read sets it only when it is zero. **Check:** marking read twice keeps the first finish time, and marking unread removes it.

4. Change the automatic progress writer. It must never write `Read` over a manual mark. It may update `LastPage` while the manual mark is unread, because the reader still needs a place to return. **Check:** a chapter marked unread stays unread after the reader reaches its last page; reopening it starts at the saved page.

5. In `internal/ui/series.go`, show one state per chapter and one action that flips the manual mark. Do not show both a checkbox and a progress badge that can disagree. **Check:** a chapter at page 7 of 20 says “reading”, and the action changes it to “read (manual)”.

6. Add a bulk action for “mark previous read”. It must use the same completion function and must not change the current chapter unless the reader asks. **Check:** ten chapters with the first eight finished become eight read records and one current chapter.

7. Add a migration test with a record that has `Pages: 0`. The test must expect unread, not complete. **Check:** `go test ./...` and `go test -race ./...` pass, and the zero-page chapter remains unread after a reload.

8. Run the app with one local chapter. Mark it read, close the app, reopen it, and open the chapter. **Check:** the series screen still says read, and the reader opens at the saved page.

## Check your work

- [ ] A manual unread chapter stays unread after the last page is reached.
- [ ] A manual read chapter stays read when progress is reset.
- [ ] A chapter with zero pages is never complete by accident.
- [ ] The finish time is set once and cleared when the mark becomes unread.
- [ ] The series screen and the queue call one completion function.
- [ ] Old progress records load as unset.

## If it fails

- **Every old chapter appears read:** the zero value of your mark is `Read`. Put `Unset` first in the enum and test a record that has no mark field.
- **A manual choice flips back after one page turn:** the progress writer still sets the old boolean. Make it update `LastPage` only and leave `Mark` alone.
- **A 20-page chapter completes on page 19:** the comparison is off by one. Page numbers are one-based; use `page >= pages`, not `page > pages`.
- **The finish time changes on every save:** assign it only when the old value is zero. Do not rebuild the record from the current clock on each save.
- **The app shows two different states:** the UI has a second copy of the completion rule. Delete it and call the progress function.
- **A zero-page chapter completes:** the rule checks `LastPage >= Pages` before it checks `Pages > 0`. Return false first.

## Next

[Lesson 92 — Reading goals](92-reading-goals.md)
