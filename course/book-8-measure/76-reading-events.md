# 76. Reading events

**Time:** 60 min
**Builds on:** [Lesson 31 — Save and queries](../book-3-core/31-store-save-and-query.md) and [Lesson 32 — Atomic saves and backup](../book-3-core/32-atomic-and-backup.md). You need: the library record file and its save path.

Progress says where you are now. It cannot tell you how much you read last week. For that you need small records: one event for each reading session.

An event is not a second library. It is a short log. The library stays the source of truth for series and chapters.

## Type this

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
