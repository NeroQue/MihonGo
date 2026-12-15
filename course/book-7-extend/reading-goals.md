# Reading goals

**Time:** 30 min

This is an extra lesson. It shows how to track a daily or weekly reading goal and report progress without judging a partial day.

## What you build

A small store that keeps goals (daily or weekly, pages or minutes) and counts reading events into the current window.

## Type this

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
	Daily   Period = "daily"
	Weekly  Period = "weekly"
)

type Goal struct {
	ID       string `json:"id"`
	Period   Period `json:"period"`
	Target   int    `json:"target"`
	Unit     string `json:"unit"`
}

type Event struct {
	Pages   int       `json:"pages"`
	Minutes int       `json:"minutes"`
	At      time.Time `json:"at"`
}

type Report struct {
	Goal     Goal
	Done     int
	Window   string
	Complete bool
}

type Store struct {
	path   string
	goals  map[string]Goal
	events []Event
}

func New(path string) (*Store, error) {
	if path == "" {
		return nil, errors.New("empty path")
	}
	os.MkdirAll(filepath.Dir(path), 0755)
	s := &Store{path: path, goals: map[string]Goal{}}
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if err == nil {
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
	}
	return s, nil
}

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

func (s *Store) Add(g Goal) error {
	if g.ID == "" || g.Target <= 0 {
		return errors.New("invalid goal")
	}
	s.goals[g.ID] = g
	return s.save()
}

func (s *Store) Window(g Goal, now time.Time) (time.Time, time.Time) {
	loc := time.UTC
	if g.Period == Weekly {
		// Monday start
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

func (s *Store) Log(e Event) error {
	s.events = append(s.events, e)
	return s.save()
}

func main() {
	dir, _ := os.MkdirTemp("", "goals")
	s, _ := New(filepath.Join(dir, "goals.json"))
	s.Add(Goal{ID: "g1", Period: Daily, Target: 20, Unit: "pages"})
	now := time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC)
	s.Log(Event{Pages: 5, At: now})
	s.Log(Event{Pages: 7, At: now})
	done := s.Progress(s.goals["g1"], now)
	fmt.Printf("goal %s: %d/%d pages\n", "g1", done, 20)
	start, end := s.Window(s.goals["g1"], now)
	fmt.Printf("window: %s to %s\n", start.Format("2006-01-02"), end.Format("2006-01-02"))
}
```

## See this

```
goal g1: 12/20 pages
window: 2026-01-02 to 2026-01-03
```

## What you learned

- A goal needs a period and a target; events carry a timestamp.
- The window depends on the period: a day or a week starting Monday.
- Count only events inside the window.
- Judge the goal at the end of the day, not in the morning.
EOF
echo done