# 92. Reading goals

**Time:** 60 min
**Builds on:** [Lesson 77 ,  The statistics report](../book-8-measure/77-statistics-report.md) and [Lesson 91 ,  Chapter read state](../book-9-better/91-chapter-read-state.md). You need: page events with timestamps.

"Twenty pages a day" sounds like one number and hides three decisions: where a day starts, where a week starts, and what a partial day should say before noon. A goal that is judged at ten in the morning is a goal the reader learns to ignore, and then the feature is dead.

## What you build

![reading-goals](../images/reading-goals.png)

You build a store that keeps goals and reading events. Each goal has a period (daily or weekly), a target number and a unit (pages or minutes). Each event has a time and a page or minute count. The store computes how much of the target is done inside the current window.

The app file is `internal/goals/goals.go`. It defines `Goal`, `Event`, `Store`, `Window` and `Progress`. Later lessons add a screen that calls `Progress` and shows a bar.

Three decisions matter. First, the window depends on the period: a day runs from midnight to midnight, a week runs Monday to Monday. Second, the location is stored on the goal, not read from the computer, so a reader who travels keeps the same day boundary. Third, a partial day reports progress without calling the goal failed.

## Type this

Start with the data types. A goal is small. An event is one reading session.

```go
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"
)

type Period string

const (
	Daily  Period = "daily"
	Weekly Period = "weekly"
)

type Goal struct {
	ID     string    `json:"id"`
	Period Period    `json:"period"`
	Target int       `json:"target"`
	Unit   string    `json:"unit"`
	Loc    string    `json:"loc"` // IANA time zone name
}

type Event struct {
	Pages   int       `json:"pages"`
	Minutes int       `json:"minutes"`
	At      time.Time `json:"at"`
}
```

The store holds goals and events in one JSON file. Loading a missing file gives an empty store, not an error.

```go
type Store struct {
	path   string
	goals  map[string]Goal
	events []Event
}

func New(path string) (*Store, error) {
	if path == "" {
		return nil, errors.New("goals: empty path")
	}
	os.MkdirAll(filepath.Dir(path), 0755)
	s := &Store{path: path, goals: map[string]Goal{}}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	var f struct {
		Goals  []Goal  `json:"goals"`
		Events []Event `json:"events"`
	}
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, err
	}
	for _, g := range f.Goals {
		s.goals[g.ID] = g
	}
	s.events = f.Events
	return s, nil
}
```

Adding a goal validates the target. A zero or negative target is meaningless.

```go
func (s *Store) Add(g Goal) error {
	if g.ID == "" || g.Target <= 0 {
		return errors.New("goals: invalid goal")
	}
	s.goals[g.ID] = g
	return s.save()
}
```

Saving sorts goals by ID so the file is stable and diffs are small.

```go
func (s *Store) save() error {
	type f struct {
		Goals  []Goal  `json:"goals"`
		Events []Event `json:"events"`
	}
	out := f{Events: s.events}
	for _, g := range s.goals {
		out.Goals = append(out.Goals, g)
	}
	sort.Slice(out.Goals, func(i, j int) bool { return out.Goals[i].ID < out.Goals[j].ID })
	data, _ := json.MarshalIndent(out, "", "  ")
	tmp := s.path + ".tmp"
	os.WriteFile(tmp, data, 0644)
	return os.Rename(tmp, s.path)
}
```

The window is the core. For a daily goal the window is one calendar day. For a weekly goal it starts on Monday. Use the goal's stored location, not the computer's.

```go
func (s *Store) Window(g Goal, now time.Time) (time.Time, time.Time) {
	loc, _ := time.LoadLocation(g.Loc)
	if loc == nil {
		loc = time.UTC
	}
	if g.Period == Weekly {
		wd := now.In(loc).Weekday()
		days := int(wd - time.Monday)
		if days < 0 {
			days += 7
		}
		start := now.In(loc).AddDate(0, 0, -days)
		start = time.Date(start.Year(), start.Month(), start.Day(), 0, 0, 0, 0, loc)
		return start, start.AddDate(0, 0, 7)
	}
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	return start, start.AddDate(0, 0, 1)
}
```

Progress counts the events inside the window. Events outside the window do not count, even if they are recent.

```go
func (s *Store) Progress(g Goal, now time.Time) int {
	start, end := s.Window(g, now)
	total := 0
	for _, e := range s.events {
		if e.At.Before(start) || !e.At.Before(end) {
			continue
		}
		if g.Unit == "pages" {
			total += e.Pages
		} else {
			total += e.Minutes
		}
	}
	return total
}
```

Logging an event appends it and saves.

```go
func (s *Store) Log(e Event) error {
	s.events = append(s.events, e)
	return s.save()
}
```

## See this

```
goal g1: 12/20 pages
window: 2026-01-02 to 2026-01-03
```

## What you learned

- A goal is a target plus a period plus a unit.
- The window depends on the period: a day or a Monday-start week.
- Use the stored location, not the computer's, for day boundaries.
- Count only events inside the window.
- A partial day reports progress; it does not fail the goal.

## Your task

Create `internal/goals/goals.go` with `Goal`, `Event`, `Store`, `Window` and `Progress`. Implement `New`, `Add`, `Log`, `Progress` and `Window`. Write tests for: empty path rejected, round trip, missing file, corrupt file, window for daily and weekly, progress counts only in-window events, and partial day. Run `go test ./internal/goals/`.
EOF
echo done