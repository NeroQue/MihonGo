# 76. Reading events

**Time:** 60 min
**Builds on:** [Lesson 31 ,  Save and queries](../book-3-core/31-store-save-and-query.md) and [Lesson 32 ,  Atomic saves and backup](../book-3-core/32-atomic-and-backup.md). You need: the library record file and its save path.

Progress says where you are now. It cannot tell you how much you read last week. For that you need small records: one event for each reading session.

An event is not a second library. It is a short log. The library stays the source of truth for series and chapters.

## What you build

![76-reading-events](../images/76-reading-events.png)

Progress answers one question: where am I now. It cannot answer "how much did I read last week", because a save overwrites the previous page. The record that answers that question is a list of small events.

An **event** is one reading session: which series, which chapter, how many pages, how many seconds, and when. Events are added, never edited. A report is then a function over the list. That direction matters: a summary written at save time can be wrong after an import or a clock change, while events can be recounted at any time.

The lab creates three events, encodes them, and decodes them back with a fixed clock. The app file is `internal/domain/domain.go` for the type, and the library file gains one list.

## Type this

The program writes three reading events, encodes them, and decodes them back with a fixed clock. `Event` is the record that answers a question progress cannot: how many pages, how many seconds, and when. `now` is a fixed date, so the output does not change between machines.

Read the JSON tags first. Each tag is a stable name for the file, so a Go field can be renamed later without breaking a saved event. Then read the loop at the end. It sums `Pages` over the decoded list, which is the first small report in the book.

Lesson 31 saved the library file. These events travel in that same file, so one save path covers both. There is no `time.Now()` anywhere, and that is what makes the count exact.

```go
package main

import (
	"encoding/json"
	"fmt"
	"time"
)

type Event struct {
	SeriesID  string    `json:"seriesID"`
	ChapterID string    `json:"chapterID"`
	Pages     int       `json:"pages"`
	Seconds   int       `json:"seconds"`
	At        time.Time `json:"at"`
}

func main() {
	now := time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)
	events := []Event{
		{SeriesID: "local:blue", ChapterID: "local:blue#1", Pages: 2, Seconds: 60, At: now.AddDate(0, 0, -2)},
		{SeriesID: "local:blue", ChapterID: "local:blue#1", Pages: 2, Seconds: 60, At: now.AddDate(0, 0, -1)},
		{SeriesID: "local:blue", ChapterID: "local:blue#1", Pages: 2, Seconds: 60, At: now},
	}

	data, err := json.MarshalIndent(events, "", "  ")
	if err != nil {
		fmt.Println("encode:", err)
		return
	}
	fmt.Printf("saved %d events\n", len(events))

	var loaded []Event
	if err := json.Unmarshal(data, &loaded); err != nil {
		fmt.Println("decode:", err)
		return
	}
	pages := 0
	for _, event := range loaded {
		pages += event.Pages
	}
	fmt.Printf("loaded %d events, %d pages\n", len(loaded), pages)
}
```

The event has the series, the chapter, the pages, the seconds and the time. Keep the series and chapter IDs so a report can name the book and count distinct chapters.

## Run this

```bash
go run main.go
```

## See this

```text
saved 3 events
loaded 3 events, 6 pages
```

## How it works

### Step 1: one event per session, not per page

`Pages` and `Seconds` describe a session. An event per page turn would put thousands of rows in the file for one chapter and make every report read a large list. A session of two pages already answers both questions: how much was read and how long it took. Fewer rows also keep the save small, so the atomic write from Lesson 32 stays fast.

### Step 2: the JSON tags are stable names

`json:"seriesID"` and the rest mirror the field names. The file stays on disk for as long as the user keeps it, so a tag is a contract. Renaming a tag later makes old files decode with empty values and no error, and the reports then count events with no series. A tag you never change is cheaper than a migration you have to write.

### Step 3: validation runs at the boundary

`Validate` rejects an empty series ID, an empty chapter ID, negative pages, negative seconds and a zero time. A negative count subtracts from a total, and a zero time lands in the year 1 bucket of every report. Both are cheap to reject and expensive to debug later, because the wrong number appears in a chart long after the event was written.

### Step 4: an empty list is not `nil`

`Events` starts as an empty slice, and a missing list decodes to an empty slice. `nil` and empty print the same and marshal differently: `null` and `[]`. A file written with `null` makes the next reader ask whether the list is missing or empty, and the answer changes how a merge or a backup treats it. Normalise once, at decode time.

### Step 5: the clock is an argument

The lab passes a fixed time instead of calling `time.Now`. Every report in Lessons 77 to 80 takes the clock as an argument for the same reason: a test that depends on the real clock fails on the last day of a month, in another time zone, or on a slow machine. A function with a `now` parameter can be checked twice with the same answer, and a call to `time.Now` cannot. The clock becomes data, and data can be printed in `## See this`. A report that takes `now` can also be tested on a leap day without waiting four years.

## Your turn

Run the check after each step before you move on.

1. Add `domain.ReadingEvent` in `internal/domain/domain.go` with `SeriesID`, `ChapterID`, `Pages`, `Seconds` and `At`. **Check:** the domain package still builds and a zero event has empty IDs.
2. Add `Validate`. Reject an empty series ID, an empty chapter ID, negative pages, negative seconds and a zero time. **Check:** one test for each bad rule fails for the expected reason.
3. Add `Events []domain.ReadingEvent` to the library file shape. In `empty()`, use an empty slice, not nil. In `decode`, turn a missing list into an empty slice. **Check:** a library file written before this lesson still loads and reports zero events.
4. In `internal/library/store.go`, add `LogReading(event) error`. Validate first, then append under the write lock. Call `Save` after a completed session, not on every page turn. **Check:** log one event, save, and open a new store from the same path; the event is still there.
5. Add `ReadingEvents() []domain.ReadingEvent`. Return a copy sorted by time. **Check:** changing the returned slice does not change the store.
6. In `internal/library/store.go`, add `ReadingReport(now time.Time) stats.Report`. It reads the events and series through the store, then calls `stats.Compute` from `internal/stats/stats.go`. **Check:** a fixed clock and three known events give the expected total and streak.
7. Test `Delete` in `internal/library/store.go`. It must remove the series, its chapters, its progress and its reading events. **Check:** the event list is empty after the delete.

8. Add events to the backup export and import in `internal/backup/backup.go`. Import the same backup twice. **Check:** the second import adds zero events.

Do not use `time.Now` inside the store. A test with a fixed clock must get the same answer on every machine.

## Check your work

- [ ] A new event is on disk after `Save`, not only in memory.
- [ ] An old library file with no `events` key still opens.
- [ ] Deleting a series removes its reading events too.
- [ ] A second import of the same backup does not duplicate events.

## If it fails

- **The event count is zero after a restart:** call `Save` after `LogReading`; a memory append is not persistence.
- **An old library file fails to decode:** normalize a nil `Events` slice to an empty slice before you return.
- **Events remain after `Delete`:** filter the event list by `SeriesID` in the same delete operation.
- **The report changes between test runs:** remove `time.Now` from the store and pass a fixed `now` into `ReadingReport`.

## Next

[Lesson 77 ,  The statistics report](77-statistics-report.md)
