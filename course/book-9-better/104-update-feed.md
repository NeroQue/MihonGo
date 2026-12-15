# 104. Update feed

**Time:** 75 min
**Builds on:** [Lesson 60 ,  Library updates](../book-5-product/60-library-updates.md) and [Lesson 57 ,  Progress and history](../book-5-product/57-progress-history.md). You need: a chapter list, a way to save events and a clock.

A library update is a **new chapter event**. The event says which series changed, which chapter is new and when the app learned it. It is not a copy of the chapter. The chapter belongs to the series; the event is the notification that the chapter arrived.

Use the chapter ID as the identity. A chapter number can change when a source fixes a typo, but the ID should not. Store a key such as `seriesID/chapterID`. If that key is already seen, the event is a duplicate. Ignore it; do not add a second row and do not notify again.

A feed has an **unread** state. Opening the feed is not the same as reading every item. Mark an item read when the reader opens it, or when the user presses a clear button. Keep the read flag with the event so it survives a restart.

Notifications have a limit. If ten chapters arrive, do not show ten system notifications. Show the newest one, or a summary. The full list stays in the feed.

## What you build

![104-update-feed](../images/104-update-feed.png)

The library checks for new chapters. A chapter list is a fact; the reader wants an event: this series changed, this chapter arrived, and here is when the app learned it.

The **feed** is that list of events, newest first, with a read flag. Each event is keyed by the series and the chapter, so the same chapter does not appear twice when two checks see it. The chapter stays in the series record; the event is only the notification.

The app file is `internal/updates/updates.go` and the library screen that shows the badge. The lab adds three chapters twice and prints the feed.

## Type this

Three names carry the feed. `Chapter` is one chapter as a source reports it: an ID and a title. `Event` is one notification: the series, the chapter, the time the app learned about it, and whether the reader has seen it. `Feed` owns the events and the set of keys it has already accepted.

`Add` takes a list of chapters and returns only the new events, `Unread` counts the ones not read, `MarkRead` clears one, and `Notices` returns the newest few for the screen.

Without the seen set, a refresh that returns the same twenty chapters adds twenty notifications, and the reader cannot find the one that is new. The list is long enough to hide a chapter they waited a week for.

```go
package main

import (
	"fmt"
	"sort"
	"time"
)

type Chapter struct {
	ID    string
	Title string
}

type Event struct {
	Key      string
	SeriesID string
	Title    string
	At       time.Time
	Read     bool
}

type Feed struct {
	Events     []Event
	Seen       map[string]bool
	Duplicates int
}

func NewFeed() *Feed {
	return &Feed{Seen: make(map[string]bool)}
}

func (f *Feed) Add(series string, chapters []Chapter, at time.Time) []Event {
	var fresh []Event
	for _, chapter := range chapters {
		key := series + "/" + chapter.ID
		if f.Seen[key] {
			f.Duplicates++
			continue
		}
		f.Seen[key] = true
		event := Event{Key: key, SeriesID: series, Title: chapter.Title, At: at}
		f.Events = append(f.Events, event)
		fresh = append(fresh, event)
	}
	return fresh
}

func (f *Feed) Unread() int {
	count := 0
	for _, event := range f.Events {
		if !event.Read {
			count++
		}
	}
	return count
}

func (f *Feed) MarkRead(key string) bool {
	for i := range f.Events {
		if f.Events[i].Key == key {
			f.Events[i].Read = true
			return true
		}
	}
	return false
}

func (f *Feed) Notices(limit int) []Event {
	var unread []Event
	for _, event := range f.Events {
		if !event.Read {
			unread = append(unread, event)
		}
	}
	sort.SliceStable(unread, func(i, j int) bool {
		if unread[i].At.Equal(unread[j].At) {
			return unread[i].Key > unread[j].Key
		}
		return unread[i].At.After(unread[j].At)
	})
	if limit >= 0 && len(unread) > limit {
		unread = unread[:limit]
	}
	return unread
}

func main() {
	base := time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC)
	feed := NewFeed()
	for _, event := range feed.Add("blue", []Chapter{{"c1", "Page one"}, {"c2", "Page two"}}, base) {
		fmt.Println("new", event.Key)
	}
	for _, event := range feed.Add("blue", []Chapter{{"c2", "Page two"}, {"c3", "Page three"}}, base.Add(time.Minute)) {
		fmt.Println("new", event.Key)
	}
	feed.Add("blue", []Chapter{{"c1", "Page one"}, {"c2", "Page two"}, {"c3", "Page three"}}, base.Add(2*time.Minute))
	fmt.Printf("duplicates=%d\n", feed.Duplicates)
	fmt.Printf("unread=%d\n", feed.Unread())
	feed.MarkRead("blue/c2")
	fmt.Printf("unread=%d\n", feed.Unread())
	for _, event := range feed.Notices(1) {
		fmt.Println("notice", event.Key)
	}
}
```

The second pass adds only `c3`. The third pass adds nothing and counts three more duplicates. The run's duplicate count is four: one from the second pass and three from the third. The feed keeps one event per key, even when a source returns the same chapter with a changed title.

`Notices` sorts by time, newest first, then by key. The limit is applied after the sort, so the single notice is the newest unread chapter. A limit of `-1` means no limit; a limit of `0` means no notifications.

In the real app, the first chapter sync of a new series is not an update. Mark its chapters seen without creating events. Otherwise a new library shows a notification for every chapter the user just added.

## Run this

```bash
go run main.go
```

## See this

```text
new blue/c1
new blue/c2
new blue/c3
duplicates=4
unread=3
unread=2
notice blue/c3
```

## How it works

### Step 1: the key is series plus chapter

`key := series + "/" + chapter.ID` is unique across the library. A chapter ID alone repeats between a local and a remote series that both number chapters `1`. Two events for one chapter then look like two new chapters, and the badge counts a chapter that does not exist.

The series prefix also keeps the key stable when a chapter is renamed. The ID does not change, so a retitled chapter does not appear again as new.

### Step 2: `Seen` is the deduplication

`if f.Seen[key] { f.Duplicates++; continue }` keeps the second check from adding a row it already added. `Duplicates` is a counter, not a silent skip, so a test can prove the second pass found nothing new.

A skip without the counter hides a real problem. When a source starts returning new IDs for old chapters, the feed silently shows nothing, and the duplicate count is the only number that would have shown it.

### Step 3: the event carries its own time

`At` is when the app learned about the chapter, not when the source published it. Sources disagree about publication dates and some send none at all. The learned time is the one value the app can trust.

A missing `At` sorts to the top of the list and looks like the newest chapter. The feed then shows an old chapter every refresh, and the reader cannot tell why.

### Step 4: the feed is sorted newest first

A feed is read from the top. Sorting on read keeps the stored order from mattering, and a later event inserted in the middle does not need a reindex. The sort is stable on the key, so two events with one timestamp keep a fixed order.

An unstable sort with equal times gives two orders on two runs, and the row under the reader's cursor changes when they refresh. `Notices` sorts by the event key after the time, so the order is fixed. The key tiebreak costs one extra field in the comparison.

### Step 5: a read flag is per event

`Read` marks the notification, not the chapter. A reader who clears the feed still has the chapter, and a chapter marked read in the reader does not need to clear the event. Two facts, two flags, and no confusion about which one the badge follows.

`MarkRead` returns a boolean so the caller can tell a real change from a repeated click. A handler that always refreshes the badge cannot tell, and the badge flickers on every tap.

## Your turn

Keep events separate from the chapter table. A `Seen` map is the memory of chapter keys that already produced an event; it is not the event list. The list is what the reader sees, and the map is what stops a repeat.

1. `internal/updates/updates.go`: add `Event` with a stable key, series ID, title, time and read flag. Add a feed value with a `Seen` map. **Check:** `go build ./internal/updates` passes and a zero feed can add one event without panicking.
2. Change `Check` to return new events as well as the chapters. Build the key from the series ID and chapter ID. **Check:** two calls with the same chapter produce one event and one duplicate count.
3. `internal/library/store.go`: save the feed and its seen keys. On load, keep the read flags. **Check:** a save and reload does not add the same chapter again.
4. Mark the first sync of a new series as seen without events. A `bootstrap` flag means "this is the first look at a new series; record its chapters but do not announce them". **Check:** a newly added series with three chapters creates zero unread events.
5. `internal/ui/series.go`: show the unread count and mark one event read in the series screen state. **Check:** opening an event lowers the visible count by one.
6. Add a notification limit in the settings or update path. Default to one summary, not one notice per chapter. **Check:** five new chapters produce one notice and five feed rows.
7. Add tests with a fixed clock: duplicate, read, reload, notification limit and first sync. **Check:** `go test ./internal/updates ./internal/library ./internal/ui` passes without a network.
8. Run the demo update path twice with the same chapters. **Check:** the second run adds zero events and the duplicate count grows by the number of chapters.

Do not use the chapter title as the key. Titles get edited. Do not use only the chapter number; two sources can number a chapter differently. Store both values for display, but deduplicate on the ID.

## Check your work

- [ ] A repeated chapter creates no second event.
- [ ] A new chapter creates one event.
- [ ] Read state survives a reload.
- [ ] The unread count matches the rows.
- [ ] A notification limit caps system notices.
- [ ] The first sync of a series does not notify.
- [ ] The newest unread event is the one limited to one notice.

## If it fails

- **Every sync adds the whole chapter list:** the seen map is rebuilt on each call or is not saved. Load it with the feed and save it after new events.
- **The first sync floods the feed:** the bootstrap flag is missing. Mark the initial chapters seen before you compare.
- **Read count goes negative or never drops:** `MarkRead` updates a copy of the event. Iterate by index and write back to `f.Events[i]`.
- **Two chapters get one key:** the key uses only the series ID or only the chapter number. Include the chapter ID.
- **The limit shows the oldest items:** the list is not sorted before the slice, or it is sorted oldest first. Sort newest first, then cut.
- **Notifications repeat after restart:** the event is saved but the seen key is not. Persist both, or rebuild seen from events at load.
- **A title edit creates a new event:** the key contains the title. Remove the title from the key.

## Next

[Lesson 105 ,  Backup rotation and verified restore](105-backup-rotation.md)
